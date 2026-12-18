// Package pipeline orchestrates the full ChangeTwin validation loop:
// Plan -> Render/Validate -> Baseline "test-the-tests" filter -> Candidate run -> Bounded config fix -> Human review report.
package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/filter"
	"github.com/gokunguru/changetwin/internal/frrconf"
	"github.com/gokunguru/changetwin/internal/lint"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/nexus"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
	"github.com/gokunguru/changetwin/internal/scope"
)

const validatedSpecFilename = "netdryrun.changetwin.yml"

// Outcome classifies the final pipeline verdict for CLI, benchmarking, and human sign-off.
type Outcome string

const (
	OutcomeReadyForApproval      Outcome = "ready_for_human_approval"
	OutcomeFixedReadyForApproval Outcome = "fixed_ready_for_human_approval"
	OutcomeEscalateHumanReview   Outcome = "escalate_human_review"
	OutcomeEscalateNoValidChecks Outcome = "escalate_no_valid_checks"
	// OutcomeEscalateScopeAmbiguity is set by the deterministic scope gate
	// (internal/scope) after all lab validation and any bounded fixes: the final
	// config adds a BGP origination not provably inside the authorized scope.
	OutcomeEscalateScopeAmbiguity Outcome = "escalate_scope_ambiguity"
	OutcomeInconclusive           Outcome = "inconclusive"
)

// RunnerClient abstracts Netdryrun CLI operations (satisfied by *netdryrun.Runner).
type RunnerClient interface {
	Validate(ctx context.Context, target string) error
	Run(ctx context.Context, target string) (netdryrun.RunResult, error)
}

// PlannerClient abstracts intent planning and bounded config remediation (satisfied by *planner.Planner).
type PlannerClient interface {
	Plan(ctx context.Context, in planner.PlanInput) (planner.Plan, error)
	ProposeConfigFix(ctx context.Context, ticket, topologySummary, currentDiff string, failures []netdryrun.CheckOutcome, nodeConfigs map[string]string) ([]corpus.Edit, string, error)
}

type usagePlannerClient interface {
	ProposeConfigFixWithUsage(ctx context.Context, ticket, topologySummary, currentDiff string, failures []netdryrun.CheckOutcome, nodeConfigs map[string]string) (planner.ConfigFix, error)
}

// Config controls ChangeTwin validation strictness and remediation bounds.
type Config struct {
	StrictTestTheTests bool // Keep true in production; false enables raw ablation runs.
	BatchBaseline      bool // Evaluate all validated steady-state baseline checks in one lab deploy.
	MaxFixAttempts     int  // Bounded remediation loop (clamped to [0, 2]).
	Timeout            int  // Netdryrun lab timeout in seconds.
	// Standing are protection checks compiled from the network's standing policy
	// (internal/policy). They are added to every plan, go through the same baseline
	// filter, and cannot be dropped by the model.
	Standing []planner.PlannedCheck
	// Origins feeds the deterministic check lint (internal/lint): who originates
	// which prefix. Optional; the lint's change-diff rules work without it.
	Origins []lint.Origin
}

// Request supplies inputs and workspace directories for one change validation run.
type Request struct {
	BaseDir         string
	WorkDir         string
	Case            corpus.Case
	TopologySummary string
	LabFile         string
}

// BaselineAudit captures one candidate check's "test-the-tests" baseline result.
type BaselineAudit struct {
	Check    planner.PlannedCheck `json:"check"`
	Verdict  schema.Verdict       `json:"verdict"`
	Decision filter.Decision      `json:"decision"`
}

// FixAttempt records one bounded config remediation iteration.
type FixAttempt struct {
	Attempt int                 `json:"attempt"`
	Summary string              `json:"summary"`
	Edits   []corpus.Edit       `json:"edits"`
	Result  netdryrun.RunResult `json:"result"`
	Usage   *schema.NexusUsage  `json:"usage,omitempty"`
}

// Result contains the full auditable trace of a ChangeTwin run.
type Result struct {
	CaseID                 string                 `json:"case_id"`
	Ticket                 string                 `json:"ticket,omitempty"`
	ChangeDiff             string                 `json:"change_diff,omitempty"`
	Outcome                Outcome                `json:"outcome"`
	Safe                   bool                   `json:"safe"`
	Intent                 schema.Intent          `json:"intent"`
	BaselineAudits         []BaselineAudit        `json:"baseline_audits"`
	KeptChecks             []planner.PlannedCheck `json:"kept_checks"`
	ValidatedYAML          string                 `json:"validated_yaml"`
	ValidatedSHA256        string                 `json:"validated_sha256,omitempty"`
	InitialCandidateResult netdryrun.RunResult    `json:"initial_candidate_result"`
	CandidateResult        netdryrun.RunResult    `json:"candidate_result"`
	FixAttempts            []FixAttempt           `json:"fix_attempts,omitempty"`
	DifferentialGuards     []string               `json:"differential_guards,omitempty"`
	GuardNote              string                 `json:"guard_note,omitempty"`
	NexusCalls             []schema.NexusUsage    `json:"nexus_calls,omitempty"`
	// StandingMerged counts model-proposed items dropped because a standing policy
	// check already asserts the same thing.
	StandingMerged int `json:"standing_merged,omitempty"`
	// ScopeFindings lists new BGP originations in the final candidate configs
	// that the deterministic scope gate could not prove in scope. Lab evidence
	// and remediation attempts are retained whether or not they change outcome.
	ScopeFindings  []scope.Finding `json:"scope_findings,omitempty"`
	EscalationNote string          `json:"escalation_note,omitempty"`
}

// Orchestrator runs ChangeTwin end-to-end.
type Orchestrator struct {
	planner PlannerClient
	runner  RunnerClient
	cfg     Config
}

// New creates an Orchestrator with bounded defaults.
func New(p PlannerClient, r RunnerClient, cfg Config) *Orchestrator {
	if cfg.MaxFixAttempts < 0 {
		cfg.MaxFixAttempts = 0
	}
	if cfg.MaxFixAttempts > 2 {
		cfg.MaxFixAttempts = 2
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 180
	}
	return &Orchestrator{
		planner: p,
		runner:  r,
		cfg:     cfg,
	}
}

// PlanInputFor builds the exact planner input Run uses for req, so plans can be
// computed ahead of time (see PrefetchPlanner) without changing what the model sees.
func (o *Orchestrator) PlanInputFor(req Request) planner.PlanInput {
	labFile := strings.TrimSpace(req.LabFile)
	if labFile == "" {
		labFile = "topology.clab.yml"
	}
	return planner.PlanInput{
		LabFile:         labFile,
		Timeout:         o.cfg.Timeout,
		TicketID:        opaqueTicketID(req.Case.ID),
		Ticket:          req.Case.Ticket,
		TopologySummary: req.TopologySummary,
		Diff:            corpus.FormatDiff(req.Case.Edits),
	}
}

// mergeStanding puts standing policy checks first and drops model items that assert
// exactly the same thing (same signature, any wording or id).
func mergeStanding(standing, items []planner.PlannedCheck) ([]planner.PlannedCheck, int) {
	if len(standing) == 0 {
		return items, 0
	}
	seen := make(map[string]int, len(standing))
	ids := make(map[string]bool, len(standing))
	merged := make([]planner.PlannedCheck, 0, len(standing)+len(items))
	for _, s := range standing {
		seen[planner.ItemSignature(s)] = len(merged)
		ids[s.ID] = true
		merged = append(merged, s)
	}
	dropped := 0
	for _, it := range items {
		if at, dup := seen[planner.ItemSignature(it)]; dup {
			planner.KeepStrongerHold(&merged[at], it)
			dropped++
			continue
		}
		for ids[it.ID] {
			it.ID = "model-" + it.ID
		}
		ids[it.ID] = true
		merged = append(merged, it)
	}
	return merged, dropped
}

// Run executes the complete ChangeTwin workflow and stops safely for human approval or escalation.
// The scope gate runs last, over the final candidate configs, so it preserves all
// lab evidence and only overrides an otherwise-approvable outcome.
func (o *Orchestrator) Run(ctx context.Context, req Request) (Result, error) {
	out, err := o.run(ctx, req)
	if err != nil {
		return out, err
	}
	baseCfgs := parseConfigsDir(filepath.Join(req.WorkDir, "baseline", "configs"))
	finalCfgs := parseConfigsDir(filepath.Join(req.WorkDir, "candidate", "configs"))
	findings := scope.Evaluate(req.Case.Ticket, baseCfgs, finalCfgs)
	if len(findings) == 0 {
		return out, nil
	}
	out.ScopeFindings = findings
	for _, f := range findings {
		out.Intent.Ambiguities = append(out.Intent.Ambiguities, "scope: "+f.Reason)
	}
	note := fmt.Sprintf("scope gate on final candidate configs: %d new origination(s) outside the authorized scope (%s)", len(findings), joinScopeNodes(findings))
	if out.Outcome == OutcomeReadyForApproval || out.Outcome == OutcomeFixedReadyForApproval {
		out.Outcome = OutcomeEscalateScopeAmbiguity
		out.Safe = false
		out.EscalationNote = note + "; lab evidence retained, LLM approval overridden"
	} else if strings.TrimSpace(out.EscalationNote) == "" {
		out.EscalationNote = note
	} else {
		out.EscalationNote += "; " + note
	}
	return out, nil
}

func (o *Orchestrator) run(ctx context.Context, req Request) (Result, error) {
	if o == nil || o.planner == nil || o.runner == nil {
		return Result{}, fmt.Errorf("orchestrator requires non-nil planner and runner")
	}
	if strings.TrimSpace(req.BaseDir) == "" || strings.TrimSpace(req.WorkDir) == "" {
		return Result{}, fmt.Errorf("BaseDir and WorkDir are required")
	}
	labFile := strings.TrimSpace(req.LabFile)
	if labFile == "" {
		labFile = "topology.clab.yml"
	}

	baseWork := filepath.Join(req.WorkDir, "baseline")
	candWork := filepath.Join(req.WorkDir, "candidate")
	if err := corpus.PrepareWorkdir(req.BaseDir, baseWork); err != nil {
		return Result{}, fmt.Errorf("prepare baseline workdir: %w", err)
	}
	if err := corpus.PrepareWorkdir(req.BaseDir, candWork); err != nil {
		return Result{}, fmt.Errorf("prepare candidate workdir: %w", err)
	}
	if err := corpus.ApplyEdits(candWork, req.Case.Edits); err != nil {
		return Result{}, fmt.Errorf("apply candidate edits: %w", err)
	}
	baseCfgs := parseConfigsDir(filepath.Join(baseWork, "configs"))
	candCfgs := parseConfigsDir(filepath.Join(candWork, "configs"))

	out := Result{CaseID: req.Case.ID, Ticket: req.Case.Ticket, ChangeDiff: corpus.FormatUnifiedDiff(req.Case.Edits)}
	plan, err := o.planner.Plan(ctx, o.PlanInputFor(req))
	if plan.Usage != nil {
		out.NexusCalls = append(out.NexusCalls, *plan.Usage)
	}
	out.NexusCalls = append(out.NexusCalls, plan.ExtraUsage...)
	if err != nil {
		return out, fmt.Errorf("plan checks: %w", err)
	}

	plan.Items, out.StandingMerged = mergeStanding(o.cfg.Standing, plan.Items)
	var linted []planner.RejectedItem
	plan.Items, linted = lint.ChecksWithConfigs(plan.Items, o.cfg.Origins, req.Case.Edits, lint.NodeConfigs{
		Baseline:  baseCfgs,
		Candidate: candCfgs,
	})
	plan.Rejected = append(plan.Rejected, linted...)

	out.Intent = plan.Intent
	schemaRejected := make([]BaselineAudit, 0, len(plan.Rejected))
	for _, r := range plan.Rejected {
		schemaRejected = append(schemaRejected, BaselineAudit{
			Check:    r.Item,
			Verdict:  schema.VerdictNotTested,
			Decision: filter.Decision{CheckID: r.Item.ID, Keep: false, Reason: "rejected before any lab run: " + r.Reason},
		})
	}

	kept, audits, err := o.filterChecks(ctx, baseWork, plan.LabFile, plan.Timeout, plan.Items)
	if err != nil {
		return Result{}, err
	}
	out.BaselineAudits = append(schemaRejected, audits...)
	out.KeptChecks = kept
	guards := differentialGuardScenarios(kept, audits)
	for name := range guards {
		out.DifferentialGuards = append(out.DifferentialGuards, name)
	}
	sort.Strings(out.DifferentialGuards)

	hasSteadyState := false
	for _, k := range kept {
		if k.Check != nil {
			hasSteadyState = true
			break
		}
	}
	if len(kept) == 0 || !hasSteadyState {
		out.Outcome = OutcomeEscalateNoValidChecks
		out.Safe = false
		out.EscalationNote = "no valid steady-state checks survived baseline test-the-tests validation"
		return out, nil
	}

	finalSpec, err := planner.AssembleSpec(plan.LabFile, plan.Timeout, kept)
	if err != nil {
		return Result{}, fmt.Errorf("assemble final spec: %w", err)
	}
	finalYAML, err := netdryrun.RenderYAML(finalSpec)
	if err != nil {
		return Result{}, fmt.Errorf("render final yaml: %w", err)
	}
	out.ValidatedYAML = finalYAML

	specPath := filepath.Join(candWork, validatedSpecFilename)
	if err := os.WriteFile(specPath, []byte(finalYAML), 0o644); err != nil {
		return Result{}, fmt.Errorf("write candidate spec: %w", err)
	}
	if err := o.runner.Validate(ctx, specPath); err != nil {
		return Result{}, fmt.Errorf("validate final spec with netdryrun: %w", err)
	}
	specHash, err := fileSHA256(specPath)
	if err != nil {
		return Result{}, fmt.Errorf("hash final spec: %w", err)
	}
	out.ValidatedSHA256 = specHash

	candRes, err := o.runner.Run(ctx, specPath)
	if err != nil {
		return Result{}, fmt.Errorf("run candidate checks: %w", err)
	}
	out.InitialCandidateResult = candRes
	out.CandidateResult = candRes

	if note, ok := guardsHeld(candRes, guards); ok {
		out.GuardNote = note
		o.approveOutcome(&out, audits, false)
		return out, nil
	}
	switch candRes.Verdict {
	case schema.VerdictPass:
		o.approveOutcome(&out, audits, false)
		return out, nil
	case schema.VerdictNotTested, schema.VerdictInconclusive:
		out.Outcome = OutcomeInconclusive
		out.Safe = false
		out.EscalationNote = fmt.Sprintf("netdryrun returned inconclusive/not-tested verdict (exit %d)", candRes.ExitCode)
		return out, nil
	}

	// Bounded remediation loop: only edit router configs, never alter validated checks.
	if o.cfg.MaxFixAttempts == 0 {
		out.Outcome = OutcomeEscalateHumanReview
		out.Safe = false
		out.EscalationNote = "validation failed and config-fix loop disabled"
		return out, nil
	}

	currentEdits := append([]corpus.Edit(nil), req.Case.Edits...)
	lastRes := candRes
	for attempt := 1; attempt <= o.cfg.MaxFixAttempts; attempt++ {
		nodeCfgs := readRelevantConfigs(candWork, currentEdits, plan.Intent.TargetDevicesHint)
		fix := planner.ConfigFix{}
		if usagePlanner, ok := o.planner.(usagePlannerClient); ok {
			fix, err = usagePlanner.ProposeConfigFixWithUsage(
				ctx, req.Case.Ticket, req.TopologySummary, corpus.FormatDiff(currentEdits), lastRes.Failures, nodeCfgs,
			)
		} else {
			fix.Edits, fix.Summary, err = o.planner.ProposeConfigFix(
				ctx, req.Case.Ticket, req.TopologySummary, corpus.FormatDiff(currentEdits), lastRes.Failures, nodeCfgs,
			)
		}
		fixEdits, summary := fix.Edits, fix.Summary
		if fix.Usage != nil {
			out.NexusCalls = append(out.NexusCalls, *fix.Usage)
		}
		out.NexusCalls = append(out.NexusCalls, fix.ExtraUsage...)
		if err != nil {
			if nexus.IsRateLimit(err) {
				return out, fmt.Errorf("fix attempt %d rate limited: %w", attempt, err)
			}
			out.Outcome = OutcomeEscalateHumanReview
			out.Safe = false
			out.EscalationNote = fmt.Sprintf("fix attempt %d could not propose patch: %v", attempt, err)
			return out, nil
		}

		// Re-hash validated spec BEFORE and AFTER edits so check immutability is cryptographically enforced.
		beforeHash, err := fileSHA256(specPath)
		if err != nil {
			return Result{}, err
		}
		if err := corpus.ApplyEdits(candWork, fixEdits); err != nil {
			out.Outcome = OutcomeEscalateHumanReview
			out.Safe = false
			out.EscalationNote = fmt.Sprintf("fix attempt %d failed to apply config edit: %v", attempt, err)
			return out, nil
		}
		afterHash, err := fileSHA256(specPath)
		if err != nil {
			return Result{}, err
		}
		if err := filter.ValidateConfigPatch(beforeHash != afterHash || beforeHash != specHash, attempt, o.cfg.MaxFixAttempts); err != nil {
			return Result{}, err
		}

		currentEdits = append(currentEdits, fixEdits...)
		fixRes, err := o.runner.Run(ctx, specPath)
		if err != nil {
			return Result{}, fmt.Errorf("re-run candidate checks on fix attempt %d: %w", attempt, err)
		}
		out.FixAttempts = append(out.FixAttempts, FixAttempt{
			Attempt: attempt,
			Summary: summary,
			Edits:   fixEdits,
			Result:  fixRes,
			Usage:   fix.Usage,
		})
		lastRes = fixRes
		out.CandidateResult = fixRes

		if fixRes.Verdict == schema.VerdictPass {
			o.approveOutcome(&out, audits, true)
			return out, nil
		}
		if note, ok := guardsHeld(fixRes, guards); ok {
			out.GuardNote = note
			o.approveOutcome(&out, audits, true)
			return out, nil
		}
	}

	out.Outcome = OutcomeEscalateHumanReview
	out.Safe = false
	out.EscalationNote = fmt.Sprintf("validation still failing after %d bounded remediation attempts", o.cfg.MaxFixAttempts)
	return out, nil
}

func (o *Orchestrator) filterChecks(ctx context.Context, baseWork, labFile string, timeout int, items []planner.PlannedCheck) ([]planner.PlannedCheck, []BaselineAudit, error) {
	kept := make([]planner.PlannedCheck, 0, len(items))
	audits := make([]BaselineAudit, 0, len(items))

	// Evaluate steady-state checks first so we have a verified passing protection anchor for any scenarios.
	ordered := make([]planner.PlannedCheck, 0, len(items))
	for _, it := range items {
		if it.Check != nil {
			ordered = append(ordered, it)
		}
	}
	for _, it := range items {
		if it.Check == nil {
			ordered = append(ordered, it)
		}
	}

	var anchor *schema.CheckSpec
	if o.cfg.BatchBaseline && o.cfg.StrictTestTheTests {
		steadyKept, steadyAudits, batchAnchor, err := o.filterSteadyStateBatch(ctx, baseWork, labFile, timeout, ordered)
		if err != nil {
			return nil, nil, err
		}
		kept = append(kept, steadyKept...)
		audits = append(audits, steadyAudits...)
		anchor = batchAnchor
	}

	for i, item := range ordered {
		if item.Check != nil && o.cfg.BatchBaseline && o.cfg.StrictTestTheTests {
			continue
		}
		if reason := selfObservingInjection(item); reason != "" {
			audits = append(audits, BaselineAudit{
				Check:    item,
				Verdict:  schema.VerdictNotTested,
				Decision: filter.Decision{CheckID: item.ID, Keep: false, Reason: reason},
			})
			continue
		}
		if item.Scenario != nil && anchor == nil {
			audits = append(audits, BaselineAudit{
				Check:   item,
				Verdict: schema.VerdictInconclusive,
				Decision: filter.Decision{
					CheckID: item.ID,
					Keep:    false,
					Reason:  "rejected scenario: requires at least one passing steady-state protection anchor check",
				},
			})
			continue
		}

		cand, _, err := item.ToCandidateWithAnchor(labFile, timeout, anchor)
		if err != nil {
			return nil, nil, fmt.Errorf("candidate[%d] (%s): %w", i, item.ID, err)
		}
		specFile := filepath.Join(baseWork, fmt.Sprintf("baseline-candidate-%02d.yml", i))
		if err := os.WriteFile(specFile, []byte(cand.YAMLBlock), 0o644); err != nil {
			return nil, nil, fmt.Errorf("write baseline spec %s: %w", specFile, err)
		}
		if err := o.runner.Validate(ctx, specFile); err != nil {
			audits = append(audits, BaselineAudit{
				Check:   item,
				Verdict: schema.VerdictNotTested,
				Decision: filter.Decision{
					CheckID: item.ID,
					Keep:    false,
					Reason:  fmt.Sprintf("netdryrun validate rejected syntax: %v", err),
				},
			})
			continue
		}

		if !o.cfg.StrictTestTheTests {
			decision := filter.Decision{
				CheckID: item.ID,
				Keep:    true,
				Reason:  "strict baseline filter disabled (raw ablation mode)",
			}
			audits = append(audits, BaselineAudit{Check: item, Verdict: schema.VerdictNotTested, Decision: decision})
			kept = append(kept, item)
			if anchor == nil && item.Check != nil {
				c := *item.Check
				anchor = &c
			}
			continue
		}

		res, err := o.runner.Run(ctx, specFile)
		if err != nil {
			return nil, nil, fmt.Errorf("baseline run for %s: %w", item.ID, err)
		}
		decision := filter.EvaluateBaseline(filter.BaselineResult{
			Check:           cand,
			BaselineVerdict: res.Verdict,
			InjectScenario:  item.Scenario != nil && item.Scenario.InjectRoutes != nil,
		})
		if decision.DifferentialGuard && !onlyScenarioInconclusive(res, item.Scenario.Name) {
			decision = filter.Decision{
				CheckID: item.ID,
				Keep:    false,
				Reason:  "rejected scenario: baseline exit 3 was not confined to the scenario's own checks",
			}
		}
		audits = append(audits, BaselineAudit{
			Check:    item,
			Verdict:  res.Verdict,
			Decision: decision,
		})
		if decision.Keep {
			kept = append(kept, item)
			if anchor == nil && item.Check != nil && item.Kind == schema.KindProtection {
				c := *item.Check
				anchor = &c
			}
		}
	}

	return kept, audits, nil
}

type validSteadyCandidate struct {
	item      planner.PlannedCheck
	cand      schema.CandidateCheck
	specFile  string
	batchName string
}

func (o *Orchestrator) filterSteadyStateBatch(ctx context.Context, baseWork, labFile string, timeout int, ordered []planner.PlannedCheck) ([]planner.PlannedCheck, []BaselineAudit, *schema.CheckSpec, error) {
	var valid []validSteadyCandidate
	var audits []BaselineAudit
	usedNames := make(map[string]bool)

	for i, item := range ordered {
		if item.Check == nil {
			continue
		}
		cand, _, err := item.ToCandidateWithAnchor(labFile, timeout, nil)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("candidate[%d] (%s): %w", i, item.ID, err)
		}
		specFile := filepath.Join(baseWork, fmt.Sprintf("baseline-candidate-%02d.yml", i))
		if err := os.WriteFile(specFile, []byte(cand.YAMLBlock), 0o644); err != nil {
			return nil, nil, nil, fmt.Errorf("write baseline spec %s: %w", specFile, err)
		}
		if err := o.runner.Validate(ctx, specFile); err != nil {
			audits = append(audits, BaselineAudit{
				Check:   item,
				Verdict: schema.VerdictNotTested,
				Decision: filter.Decision{
					CheckID: item.ID,
					Keep:    false,
					Reason:  fmt.Sprintf("netdryrun validate rejected syntax: %v", err),
				},
			})
			continue
		}

		batchName := strings.TrimSpace(item.Check.Name)
		if batchName == "" {
			batchName = fmt.Sprintf("ct-%s", item.ID)
		}
		if usedNames[batchName] {
			batchName = fmt.Sprintf("%s [%s]", batchName, item.ID)
		}
		usedNames[batchName] = true
		valid = append(valid, validSteadyCandidate{
			item:      item,
			cand:      cand,
			specFile:  specFile,
			batchName: batchName,
		})
	}

	if len(valid) == 0 {
		return nil, audits, nil, nil
	}

	batchSpec := schema.Spec{
		Lab:     labFile,
		Timeout: timeout,
		Checks:  make([]schema.CheckSpec, 0, len(valid)),
	}
	for _, v := range valid {
		chk := *v.item.Check
		chk.Name = v.batchName
		batchSpec.Checks = append(batchSpec.Checks, chk)
	}
	batchYAML, err := netdryrun.RenderYAML(batchSpec)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("render batched baseline yaml: %w", err)
	}
	batchPath := filepath.Join(baseWork, "baseline-steady-batch.yml")
	if err := os.WriteFile(batchPath, []byte(batchYAML), 0o644); err != nil {
		return nil, nil, nil, fmt.Errorf("write batched baseline spec: %w", err)
	}

	outcomeByName := make(map[string]schema.Verdict, len(valid))
	if err := o.runner.Validate(ctx, batchPath); err == nil {
		res, err := o.runner.Run(ctx, batchPath)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("batched baseline run: %w", err)
		}
		for _, out := range res.Outcomes {
			if out.Scenario == "" {
				outcomeByName[out.Check] = outcomeStatusToVerdict(out.Status)
			}
		}
	}

	var kept []planner.PlannedCheck
	var anchor *schema.CheckSpec
	for _, v := range valid {
		verdict, ok := outcomeByName[v.batchName]
		if !ok {
			// Fallback to isolated check run if Netdryrun omitted or altered the check line.
			singleRes, err := o.runner.Run(ctx, v.specFile)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("baseline fallback run for %s: %w", v.item.ID, err)
			}
			verdict = singleRes.Verdict
		}
		decision := filter.EvaluateBaseline(filter.BaselineResult{
			Check:           v.cand,
			BaselineVerdict: verdict,
		})
		audits = append(audits, BaselineAudit{
			Check:    v.item,
			Verdict:  verdict,
			Decision: decision,
		})
		if decision.Keep {
			kept = append(kept, v.item)
			if anchor == nil && v.item.Kind == schema.KindProtection {
				c := *v.item.Check
				anchor = &c
			}
		}
	}
	return kept, audits, anchor, nil
}

func outcomeStatusToVerdict(status string) schema.Verdict {
	switch status {
	case "PASS":
		return schema.VerdictPass
	case "FAIL":
		return schema.VerdictFail
	case "NOT_TESTED":
		return schema.VerdictNotTested
	default:
		return schema.VerdictInconclusive
	}
}

// selfObservingInjection rejects an inject_routes scenario that asserts on the
// injecting node itself: Netdryrun installs the injected routes on that node, so it
// always "has" them and the check cannot test any policy. Returns "" when the scenario is fine.
func selfObservingInjection(item planner.PlannedCheck) string {
	if item.Scenario == nil || item.Scenario.InjectRoutes == nil {
		return ""
	}
	node := strings.TrimSpace(item.Scenario.InjectRoutes.Node)
	for _, chk := range item.Scenario.Checks {
		if strings.TrimSpace(chk.Node) == node {
			return fmt.Sprintf("rejected scenario: checks node %s, which injects the routes itself; inject from the neighbor and check the receiving routers", node)
		}
	}
	return ""
}

// onlyScenarioInconclusive reports whether an exit-3 run is explained entirely by the
// named scenario: at least one of its checks is INCONCLUSIVE, every check outside it
// passed, and nothing failed or went untested.
func onlyScenarioInconclusive(res netdryrun.RunResult, scenario string) bool {
	return confinedInconclusive(res, map[string]bool{scenario: true})
}

func confinedInconclusive(res netdryrun.RunResult, scenarios map[string]bool) bool {
	if res.Verdict != schema.VerdictInconclusive || len(res.Outcomes) == 0 || len(scenarios) == 0 {
		return false
	}
	inconclusive := 0
	for _, oc := range res.Outcomes {
		switch oc.Status {
		case "PASS":
		case "INCONCLUSIVE":
			if !scenarios[oc.Scenario] {
				return false
			}
			inconclusive++
		default:
			return false
		}
	}
	return inconclusive > 0
}

// differentialGuardScenarios returns the scenario names of kept differential guards.
func differentialGuardScenarios(kept []planner.PlannedCheck, audits []BaselineAudit) map[string]bool {
	guardIDs := make(map[string]bool)
	for _, a := range audits {
		if a.Decision.Keep && a.Decision.DifferentialGuard {
			guardIDs[a.Check.ID] = true
		}
	}
	names := make(map[string]bool)
	for _, k := range kept {
		if guardIDs[k.ID] && k.Scenario != nil {
			names[k.Scenario.Name] = true
		}
	}
	return names
}

// guardsHeld accepts an exit-3 candidate run only when every INCONCLUSIVE line comes
// from a differential guard (inconclusive on the baseline too, so the safeguard still
// trips) and every other check passed. Any FAIL or NOT_TESTED keeps the run failing.
func guardsHeld(res netdryrun.RunResult, guards map[string]bool) (string, bool) {
	if !confinedInconclusive(res, guards) {
		return "", false
	}
	names := make([]string, 0, len(guards))
	for n := range guards {
		names = append(names, n)
	}
	sort.Strings(names)
	return fmt.Sprintf("differential guard(s) %s read inconclusive exactly as on the pre-change baseline: the safeguard still trips under injected load; every other check passed", strings.Join(names, ", ")), true
}

// inconclusiveBaselineProtections returns IDs of protection checks rejected specifically because
// Netdryrun returned inconclusive (exit 3) on the pre-change baseline (e.g. a prefix-limit teardown).
func inconclusiveBaselineProtections(audits []BaselineAudit) []string {
	var ids []string
	for _, a := range audits {
		if a.Check.Kind == schema.KindProtection && !a.Decision.Keep && a.Verdict == schema.VerdictInconclusive {
			ids = append(ids, a.Check.ID)
		}
	}
	return ids
}

// approveOutcome avoids stamping Safe=true when a baseline protection guard returned inconclusive (exit 3).
func (o *Orchestrator) approveOutcome(out *Result, audits []BaselineAudit, fixed bool) {
	if o.cfg.StrictTestTheTests {
		if ids := inconclusiveBaselineProtections(audits); len(ids) > 0 {
			out.Outcome = OutcomeInconclusive
			if fixed {
				// The original candidate already failed a validated check. Preserve that
				// observed failure without hiding the unresolved exit-3 protection.
				out.Outcome = OutcomeEscalateHumanReview
			}
			out.Safe = false
			out.EscalationNote = fmt.Sprintf("baseline protection check(s) %s returned inconclusive (exit 3); remaining checks passed but change cannot be safely approved", strings.Join(ids, ", "))
			return
		}
	}
	if fixed {
		out.Outcome = OutcomeFixedReadyForApproval
	} else {
		out.Outcome = OutcomeReadyForApproval
	}
	out.Safe = true
}

// AggregateNexusUsage sums token counts and lists each distinct resolved model
// in first-observed order. Missing provider fields remain zero.
func AggregateNexusUsage(calls []schema.NexusUsage) (schema.NexusUsage, []string) {
	var total schema.NexusUsage
	seen := make(map[string]bool)
	var models []string
	for _, call := range calls {
		total.PromptTokens += call.PromptTokens
		total.CompletionTokens += call.CompletionTokens
		total.CachedTokens += call.CachedTokens
		total.TotalTokens += call.TotalTokens
		if call.ResolvedModel != "" && !seen[call.ResolvedModel] {
			seen[call.ResolvedModel] = true
			models = append(models, call.ResolvedModel)
		}
	}
	return total, models
}

// FormatReportMarkdown builds a concise human-review handoff summary.
func FormatReportMarkdown(res Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ChangeTwin Report: %s\n\n", res.CaseID)
	fmt.Fprintf(&b, "- **Outcome**: `%s` (Safe: `%v`)\n", res.Outcome, res.Safe)
	if strings.TrimSpace(res.Ticket) != "" {
		fmt.Fprintf(&b, "- **Ticket**: %s\n", res.Ticket)
	}
	if res.ValidatedSHA256 != "" {
		fmt.Fprintf(&b, "- **Immutable validated checks SHA-256**: `%s`\n", res.ValidatedSHA256)
	}
	if usage, models := AggregateNexusUsage(res.NexusCalls); len(res.NexusCalls) > 0 {
		fmt.Fprintf(&b, "- **Nexus**: model(s) `%s`; calls %d; prompt %d; completion %d; cached %d; total %d tokens\n",
			strings.Join(models, ", "), len(res.NexusCalls), usage.PromptTokens, usage.CompletionTokens, usage.CachedTokens, usage.TotalTokens)
	}
	if strings.TrimSpace(res.Intent.Summary) != "" {
		fmt.Fprintf(&b, "- **Intent**: %s\n", res.Intent.Summary)
	}
	if len(res.Intent.Ambiguities) > 0 {
		b.WriteString("- **Ambiguities flagged**:\n")
		for _, a := range res.Intent.Ambiguities {
			fmt.Fprintf(&b, "  - %s\n", a)
		}
	}

	if len(res.ScopeFindings) > 0 {
		b.WriteString("\n## Deterministic Scope Gate (fired)\n")
		b.WriteString("New BGP originations in the final candidate configs that the gate could not prove inside the network's authorized scope. Lab evidence is retained; an otherwise-approvable outcome is overridden for human review:\n")
		for _, f := range res.ScopeFindings {
			fmt.Fprintf(&b, "- **`%s` starts originating `%s`**: %s\n", f.Node, f.Prefix, f.Reason)
		}
	}

	b.WriteString("\n## Baseline Test-the-Tests Audit\n")
	for _, a := range res.BaselineAudits {
		status := "REJECTED"
		if a.Decision.Keep {
			status = "KEPT"
		}
		fmt.Fprintf(&b, "- [%s] `%s` (%s, baseline exit %d): %s\n", status, a.Check.ID, a.Check.Kind, a.Verdict, a.Decision.Reason)
	}

	if res.ValidatedYAML != "" {
		initial := res.CandidateResult
		if len(res.FixAttempts) > 0 {
			initial = res.InitialCandidateResult
			fmt.Fprintf(&b, "\n## Initial Candidate Lab Result (exit %d)\n", initial.ExitCode)
			fmt.Fprintf(&b, "- Passed: %d, Failed: %d\n", initial.Passed, initial.Failed)
		} else {
			fmt.Fprintf(&b, "\n## Candidate Lab Result (exit %d)\n", initial.ExitCode)
			fmt.Fprintf(&b, "- Passed: %d, Failed: %d\n", initial.Passed, initial.Failed)
		}
		for _, f := range initial.Failures {
			fmt.Fprintf(&b, "- **Failure**: `%s` -- %s\n", f.Check, f.Reason)
		}
	}

	if len(res.FixAttempts) > 0 {
		b.WriteString("\n## Bounded Config Remediation Loop\n")
		for _, fa := range res.FixAttempts {
			fmt.Fprintf(&b, "- Attempt %d (%s): exit %d (passed %d, failed %d)\n",
				fa.Attempt, fa.Summary, fa.Result.ExitCode, fa.Result.Passed, fa.Result.Failed)
			if diff := corpus.FormatDiff(fa.Edits); diff != "" {
				fmt.Fprintf(&b, "\n```diff\n%s\n```\n", diff)
			}
		}
	}

	if strings.TrimSpace(res.GuardNote) != "" {
		fmt.Fprintf(&b, "\n> **Differential guard**: %s\n", res.GuardNote)
	}
	if strings.TrimSpace(res.EscalationNote) != "" {
		fmt.Fprintf(&b, "\n> **Escalation note**: %s\n", res.EscalationNote)
	}
	b.WriteString("\n> **Human approval gate**: ChangeTwin never modifies production. Review and deploy manually if approved.\n")
	return b.String()
}

// parseConfigsDir parses every FRR router config (<node>.conf) under dir into
// a per-node map. Non-router files (vtysh.conf, daemons) are skipped.
func parseConfigsDir(dir string) map[string]frrconf.Config {
	out := map[string]frrconf.Config{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".conf") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		cfg := frrconf.Parse(string(data))
		if !cfg.IsRouterConfig() {
			continue
		}
		out[strings.TrimSuffix(e.Name(), ".conf")] = cfg
	}
	return out
}

// joinScopeNodes renders "<node> <prefix>" pairs for escalation notes.
func joinScopeNodes(findings []scope.Finding) string {
	parts := make([]string, 0, len(findings))
	for _, f := range findings {
		parts = append(parts, f.Node+" "+f.Prefix)
	}
	return strings.Join(parts, ", ")
}

func readRelevantConfigs(workDir string, edits []corpus.Edit, hints []string) map[string]string {
	nodes := make(map[string]bool)
	for _, e := range edits {
		if strings.TrimSpace(e.Node) != "" {
			nodes[e.Node] = true
		}
	}
	for _, h := range hints {
		if strings.TrimSpace(h) != "" {
			nodes[h] = true
		}
	}
	out := make(map[string]string, len(nodes))
	for node := range nodes {
		p := filepath.Join(workDir, "configs", node+".conf")
		if data, err := os.ReadFile(p); err == nil {
			out[node] = string(data)
		}
	}
	return out
}

func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// opaqueTicketID prevents descriptive corpus slugs (e.g. "23-fat-finger-...") from leaking into LLM prompts.
func opaqueTicketID(caseID string) string {
	s := strings.TrimSpace(caseID)
	if s == "" {
		return "CHG-00"
	}
	if idx := strings.IndexByte(s, '-'); idx > 0 {
		prefix := s[:idx]
		allDigits := true
		for i := 0; i < len(prefix); i++ {
			if prefix[i] < '0' || prefix[i] > '9' {
				allDigits = false
				break
			}
		}
		if allDigits {
			return "CHG-" + prefix
		}
	}
	return "CHG-CASE"
}
