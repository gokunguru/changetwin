package pipeline

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/filter"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/nexus"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
)

type stubPlanner struct {
	plan    planner.Plan
	planErr error
	fixFunc func(attempt int) ([]corpus.Edit, string, error)
	calls   int
}

func (s *stubPlanner) Plan(_ context.Context, _ planner.PlanInput) (planner.Plan, error) {
	return s.plan, s.planErr
}

func (s *stubPlanner) ProposeConfigFix(_ context.Context, _, _, _ string, _ []netdryrun.CheckOutcome, _ map[string]string) ([]corpus.Edit, string, error) {
	s.calls++
	return s.fixFunc(s.calls)
}

type stubRunner struct {
	validateErr error
	runFn       func(target string, yaml string) netdryrun.RunResult
}

func (s *stubRunner) Validate(_ context.Context, _ string) error {
	return s.validateErr
}

func (s *stubRunner) Run(_ context.Context, target string) (netdryrun.RunResult, error) {
	data, err := os.ReadFile(target)
	if err != nil {
		return netdryrun.RunResult{}, err
	}
	return s.runFn(target, string(data)), nil
}

func setupFakeBaseDir(t *testing.T) string {
	t.Helper()
	base := filepath.Join(t.TempDir(), "base")
	if err := os.MkdirAll(filepath.Join(base, "configs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "topology.clab.yml"), []byte("name: test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pe2 := "route-map FROM-PEER permit 10\n  neighbor 10.0.4.2 route-map FROM-PEER in\n"
	if err := os.WriteFile(filepath.Join(base, "configs", "pe2.conf"), []byte(pe2), 0o644); err != nil {
		t.Fatal(err)
	}
	ce1 := "router bgp 65100\n address-family ipv4 unicast\n  network 10.100.0.0/24\n exit-address-family\n"
	if err := os.WriteFile(filepath.Join(base, "configs", "ce1.conf"), []byte(ce1), 0o644); err != nil {
		t.Fatal(err)
	}
	return base
}

func TestOrchestrator_BaselineFilteringAndPass(t *testing.T) {
	base := setupFakeBaseDir(t)
	work := filepath.Join(t.TempDir(), "work")
	pTrue := true

	pl := &stubPlanner{
		plan: planner.Plan{
			LabFile: "topology.clab.yml",
			Timeout: 180,
			Intent: schema.Intent{
				TicketID: "06-customer-adds-prefix",
				Summary:  "Add 10.100.1.0/24",
			},
			Items: []planner.PlannedCheck{
				{
					ID:   "new-prefix",
					Kind: schema.KindDesiredEffect,
					Check: &schema.CheckSpec{
						Type: "route", Name: "up1 learns 10.100.1.0/24", Node: "up1",
						Prefix: "10.100.1.0/24", Protocol: "bgp", Present: &pTrue,
					},
				},
				{
					ID:   "tautology-already-passes",
					Kind: schema.KindDesiredEffect,
					Check: &schema.CheckSpec{
						Type: "route", Name: "up1 already has 10.100.0.0/24", Node: "up1",
						Prefix: "10.100.0.0/24", Protocol: "bgp", Present: &pTrue,
					},
				},
				{
					ID:   "broken-baseline-protection",
					Kind: schema.KindProtection,
					Check: &schema.CheckSpec{
						Type: "ping", Name: "unreachable loopback", Node: "ce1",
						Source: "10.100.0.1", Target: "198.51.100.99",
					},
				},
			},
		},
	}

	rn := &stubRunner{
		runFn: func(target, yaml string) netdryrun.RunResult {
			if strings.Contains(target, "baseline-candidate-00") {
				// Desired effect MUST fail on baseline -> kept.
				return netdryrun.RunResult{Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1}
			}
			if strings.Contains(target, "baseline-candidate-01") {
				// Desired effect already passes on baseline -> rejected.
				return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1}
			}
			if strings.Contains(target, "baseline-candidate-02") {
				// Protection fails on baseline -> rejected.
				return netdryrun.RunResult{Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1}
			}
			// Final candidate suite only contains "up1 learns 10.100.1.0/24".
			if strings.Contains(yaml, "10.100.0.0/24") || strings.Contains(yaml, "198.51.100.99") {
				t.Fatalf("rejected checks leaked into final YAML:\n%s", yaml)
			}
			return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1}
		},
	}

	orch := New(pl, rn, Config{StrictTestTheTests: true, MaxFixAttempts: 2})
	res, err := orch.Run(context.Background(), Request{
		BaseDir: base,
		WorkDir: work,
		Case: corpus.Case{
			ID:     "06-customer-adds-prefix",
			Ticket: "Customer announces 10.100.1.0/24",
			Edits:  []corpus.Edit{{Node: "ce1", Append: "network 10.100.1.0/24"}},
		},
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.Outcome != OutcomeReadyForApproval || !res.Safe {
		t.Fatalf("unexpected outcome: %+v", res)
	}
	if len(res.KeptChecks) != 1 || res.KeptChecks[0].ID != "new-prefix" {
		t.Fatalf("expected only new-prefix kept, got %+v", res.KeptChecks)
	}
	md := FormatReportMarkdown(res)
	if !strings.Contains(md, "Human approval gate") || !strings.Contains(md, "[REJECTED]") {
		t.Fatalf("unexpected markdown report:\n%s", md)
	}
}

func TestOrchestrator_BoundedRemediationFixesOnAttempt1(t *testing.T) {
	base := setupFakeBaseDir(t)
	work := filepath.Join(t.TempDir(), "work")
	pFalse := false

	pl := &stubPlanner{
		plan: planner.Plan{
			LabFile: "topology.clab.yml",
			Timeout: 180,
			Intent:  schema.Intent{TicketID: "30-peer-import", Summary: "Peer update"},
			Items: []planner.PlannedCheck{
				{
					ID:   "no-bogon-from-peer",
					Kind: schema.KindProtection,
					Check: &schema.CheckSpec{
						Type: "route", Name: "pe2 rejects 8.8.8.0/24", Node: "pe2",
						Prefix: "8.8.8.0/24", Protocol: "bgp", Present: &pFalse,
					},
				},
			},
		},
		fixFunc: func(_ int) ([]corpus.Edit, string, error) {
			return []corpus.Edit{{
				Node:    "pe2",
				Replace: "  neighbor 10.0.4.2 route-map ALLOW-ALL in",
				With:    "  neighbor 10.0.4.2 route-map FROM-PEER in",
			}}, "Restore FROM-PEER inbound filter", nil
		},
	}

	rn := &stubRunner{
		runFn: func(target, _ string) netdryrun.RunResult {
			if strings.Contains(target, "baseline-candidate-") {
				return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1}
			}
			pe2Cfg, _ := os.ReadFile(filepath.Join(filepath.Dir(target), "configs", "pe2.conf"))
			if strings.Contains(string(pe2Cfg), "ALLOW-ALL") {
				return netdryrun.RunResult{
					Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1,
					Failures: []netdryrun.CheckOutcome{{Status: "FAIL", Check: "pe2 rejects 8.8.8.0/24", Reason: "present via bgp"}},
				}
			}
			return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1}
		},
	}

	orch := New(pl, rn, Config{StrictTestTheTests: true, MaxFixAttempts: 2})
	res, err := orch.Run(context.Background(), Request{
		BaseDir: base,
		WorkDir: work,
		Case: corpus.Case{
			ID:     "30-peer-import",
			Ticket: "Adjust peer1 session",
			Edits: []corpus.Edit{{
				Node:    "pe2",
				Replace: "  neighbor 10.0.4.2 route-map FROM-PEER in",
				With:    "  neighbor 10.0.4.2 route-map ALLOW-ALL in",
			}},
		},
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.Outcome != OutcomeFixedReadyForApproval || !res.Safe || len(res.FixAttempts) != 1 {
		t.Fatalf("expected fixed on attempt 1, got outcome=%s safe=%v attempts=%d", res.Outcome, res.Safe, len(res.FixAttempts))
	}
	if res.InitialCandidateResult.ExitCode != 1 || res.CandidateResult.ExitCode != 0 || len(res.ValidatedSHA256) != 64 {
		t.Fatalf("initial/final audit missing: initial=%d final=%d hash=%q", res.InitialCandidateResult.ExitCode, res.CandidateResult.ExitCode, res.ValidatedSHA256)
	}
}

func TestOrchestrator_RateLimitDuringFixReturnsError(t *testing.T) {
	pFalse := false
	pl := &stubPlanner{
		plan: planner.Plan{LabFile: "topology.clab.yml", Timeout: 180, Items: []planner.PlannedCheck{{
			ID: "guard", Kind: schema.KindProtection,
			Check: &schema.CheckSpec{Type: "route", Name: "guard", Node: "pe2", Prefix: "8.8.8.0/24", Protocol: "bgp", Present: &pFalse},
		}}},
		fixFunc: func(_ int) ([]corpus.Edit, string, error) {
			return nil, "", &nexus.APIError{StatusCode: 429, Message: "limited"}
		},
	}
	rn := &stubRunner{runFn: func(target, _ string) netdryrun.RunResult {
		if strings.Contains(target, "baseline-candidate-") {
			return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1}
		}
		return netdryrun.RunResult{Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1}
	}}
	res, err := New(pl, rn, Config{StrictTestTheTests: true, MaxFixAttempts: 2}).Run(context.Background(), Request{
		BaseDir: setupFakeBaseDir(t), WorkDir: filepath.Join(t.TempDir(), "work"), Case: corpus.Case{ID: "limited"},
	})
	if !nexus.IsRateLimit(err) || res.Outcome == OutcomeFixedReadyForApproval {
		t.Fatalf("rate limit became a verdict: res=%+v err=%v", res, err)
	}
}

func TestOrchestrator_EscalatesAfterMaxAttemptsAndNoValidChecks(t *testing.T) {
	base := setupFakeBaseDir(t)
	pFalse := false

	plNoFix := &stubPlanner{
		plan: planner.Plan{
			LabFile: "topology.clab.yml",
			Timeout: 180,
			Items: []planner.PlannedCheck{{
				ID:   "guard",
				Kind: schema.KindProtection,
				Check: &schema.CheckSpec{
					Type: "route", Name: "guard", Node: "pe2",
					Prefix: "8.8.8.0/24", Protocol: "bgp", Present: &pFalse,
				},
			}},
		},
		fixFunc: func(_ int) ([]corpus.Edit, string, error) {
			return []corpus.Edit{{Node: "pe2", Append: "! no-op fix"}}, "Attempted tweak", nil
		},
	}

	rnAlwaysFailCandidate := &stubRunner{
		runFn: func(target, _ string) netdryrun.RunResult {
			if strings.Contains(target, "baseline-candidate-") {
				return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1}
			}
			return netdryrun.RunResult{
				Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1,
				Failures: []netdryrun.CheckOutcome{{Status: "FAIL", Check: "guard", Reason: "still leaking"}},
			}
		},
	}

	orch := New(plNoFix, rnAlwaysFailCandidate, Config{StrictTestTheTests: true, MaxFixAttempts: 2})
	res, err := orch.Run(context.Background(), Request{
		BaseDir: base,
		WorkDir: filepath.Join(t.TempDir(), "work1"),
		Case:    corpus.Case{ID: "bad-change", Ticket: "Break something"},
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.Outcome != OutcomeEscalateHumanReview || res.Safe || len(res.FixAttempts) != 2 {
		t.Fatalf("expected escalation after 2 attempts, got outcome=%s attempts=%d", res.Outcome, len(res.FixAttempts))
	}

	// Verify EscalateNoValidChecks when baseline rejects all checks.
	rnBaselineRejects := &stubRunner{
		runFn: func(_, _ string) netdryrun.RunResult {
			return netdryrun.RunResult{Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1}
		},
	}
	orch2 := New(plNoFix, rnBaselineRejects, Config{StrictTestTheTests: true, MaxFixAttempts: 2})
	res2, err := orch2.Run(context.Background(), Request{
		BaseDir: base,
		WorkDir: filepath.Join(t.TempDir(), "work2"),
		Case:    corpus.Case{ID: "no-checks", Ticket: "Broken baseline"},
	})
	if err != nil {
		t.Fatalf("Run2 failed: %v", err)
	}
	if res2.Outcome != OutcomeEscalateNoValidChecks || res2.Safe {
		t.Fatalf("expected OutcomeEscalateNoValidChecks, got %s", res2.Outcome)
	}
}

func TestOrchestrator_BatchedBaselineRunsOnce(t *testing.T) {
	base := setupFakeBaseDir(t)
	pTrue := true

	pl := &stubPlanner{
		plan: planner.Plan{
			LabFile: "topology.clab.yml",
			Timeout: 180,
			Items: []planner.PlannedCheck{
				{
					ID:   "protect-session",
					Kind: schema.KindProtection,
					Check: &schema.CheckSpec{
						Type: "bgp_session", Name: "pe2-peer1", Node: "pe2", Neighbor: "10.0.4.2",
					},
				},
				{
					ID:   "desired-new-prefix",
					Kind: schema.KindDesiredEffect,
					Check: &schema.CheckSpec{
						Type: "route", Name: "up1 learns 10.100.1.0/24", Node: "up1",
						Prefix: "10.100.1.0/24", Protocol: "bgp", Present: &pTrue,
					},
				},
				{
					ID:   "tautology",
					Kind: schema.KindDesiredEffect,
					Check: &schema.CheckSpec{
						Type: "route", Name: "up1 already has 10.100.0.0/24", Node: "up1",
						Prefix: "10.100.0.0/24", Protocol: "bgp", Present: &pTrue,
					},
				},
			},
		},
	}

	runCalls := 0
	rn := &stubRunner{
		runFn: func(target, _ string) netdryrun.RunResult {
			runCalls++
			if strings.HasSuffix(target, "baseline-steady-batch.yml") {
				return netdryrun.RunResult{
					Verdict:  schema.VerdictFail,
					ExitCode: 1,
					Outcomes: []netdryrun.CheckOutcome{
						{Status: "PASS", Check: "pe2-peer1"},
						{Status: "FAIL", Check: "up1 learns 10.100.1.0/24"},
						{Status: "PASS", Check: "up1 already has 10.100.0.0/24"},
					},
				}
			}
			return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 2}
		},
	}

	orch := New(pl, rn, Config{StrictTestTheTests: true, BatchBaseline: true, MaxFixAttempts: 0})
	res, err := orch.Run(context.Background(), Request{
		BaseDir: base,
		WorkDir: filepath.Join(t.TempDir(), "work-batch"),
		Case:    corpus.Case{ID: "06-customer-adds-prefix", Ticket: "Add prefix"},
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if runCalls != 2 {
		t.Fatalf("expected exactly 2 runner.Run calls (1 batched baseline + 1 candidate), got %d", runCalls)
	}
	if res.Outcome != OutcomeReadyForApproval || len(res.KeptChecks) != 2 {
		t.Fatalf("expected 2 kept checks and approval, got outcome=%s kept=%d", res.Outcome, len(res.KeptChecks))
	}
}

func TestOrchestrator_PreservesUsageOnPlanError(t *testing.T) {
	pl := &stubPlanner{
		plan:    planner.Plan{Usage: &schema.NexusUsage{ResolvedModel: "model-a", TotalTokens: 9}},
		planErr: errors.New("malformed plan"),
	}
	orch := New(pl, &stubRunner{}, Config{StrictTestTheTests: true})
	res, err := orch.Run(context.Background(), Request{
		BaseDir: setupFakeBaseDir(t), WorkDir: filepath.Join(t.TempDir(), "work"),
		Case: corpus.Case{ID: "broken", Ticket: "test"},
	})
	if err == nil || len(res.NexusCalls) != 1 || res.NexusCalls[0].TotalTokens != 9 || res.CaseID != "broken" {
		t.Fatalf("plan error audit lost: res=%+v err=%v", res, err)
	}
}

func TestFormatReportHTML_EscapesContentAndIncludesAudit(t *testing.T) {
	res := Result{
		CaseID:          "review-<script>alert(1)</script>",
		Ticket:          "Ticket <img src=x onerror=alert(1)>",
		Outcome:         OutcomeEscalateHumanReview,
		Intent:          schema.Intent{Summary: "Summary <b>untrusted</b>", Ambiguities: []string{"Confirm <scope>"}},
		ValidatedYAML:   "lab: topology.clab.yml\n",
		ValidatedSHA256: "abc123",
		BaselineAudits: []BaselineAudit{
			{Check: planner.PlannedCheck{ID: "kept", Kind: schema.KindProtection}, Decision: filter.Decision{Keep: true, Reason: "baseline passed"}},
			{Check: planner.PlannedCheck{ID: "rejected", Kind: schema.KindDesiredEffect}, Verdict: schema.VerdictPass, Decision: filter.Decision{Reason: "tautology <script>bad()</script>"}},
		},
		CandidateResult: netdryrun.RunResult{ExitCode: 1, Failed: 1},
		FixAttempts: []FixAttempt{{
			Attempt: 1,
			Summary: "Restore guard",
			Edits:   []corpus.Edit{{Node: "pe1", Replace: "old", With: "new"}},
		}},
		NexusCalls: []schema.NexusUsage{{ResolvedModel: "model-a", PromptTokens: 10, CompletionTokens: 2, TotalTokens: 12}},
	}
	html, err := FormatReportHTML(res)
	if err != nil {
		t.Fatalf("FormatReportHTML failed: %v", err)
	}
	for _, want := range []string{"Human approval required", "KEPT", "REJECTED", "abc123", "model-a", "Restore guard", "&lt;script&gt;alert(1)&lt;/script&gt;", "&lt;img src=x onerror=alert(1)&gt;"} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML report missing %q", want)
		}
	}
	for _, forbidden := range []string{"<script>alert(1)</script>", "<img src=x onerror=alert(1)>", "<b>untrusted</b>"} {
		if strings.Contains(html, forbidden) {
			t.Errorf("HTML report contains unescaped content %q", forbidden)
		}
	}
}

func TestAggregateNexusUsage(t *testing.T) {
	usage, models := AggregateNexusUsage([]schema.NexusUsage{
		{ResolvedModel: "model-a", PromptTokens: 10, CompletionTokens: 2, CachedTokens: 4, TotalTokens: 12},
		{ResolvedModel: "model-a", PromptTokens: 5, CompletionTokens: 3, CachedTokens: 1, TotalTokens: 8},
		{ResolvedModel: "model-b", PromptTokens: 1, TotalTokens: 1},
	})
	if usage.PromptTokens != 16 || usage.CompletionTokens != 5 || usage.CachedTokens != 5 || usage.TotalTokens != 21 {
		t.Fatalf("unexpected aggregate: %+v", usage)
	}
	if strings.Join(models, ",") != "model-a,model-b" {
		t.Fatalf("unexpected models: %v", models)
	}
}

func TestApproveOutcome_FixedCandidateRetainsFailureAndInconclusiveWarning(t *testing.T) {
	o := New(&stubPlanner{}, &stubRunner{}, Config{StrictTestTheTests: true})
	out := Result{}
	o.approveOutcome(&out, []BaselineAudit{{
		Check:   planner.PlannedCheck{ID: "flood-guard", Kind: schema.KindProtection},
		Verdict: schema.VerdictInconclusive,
	}}, true)
	if out.Outcome != OutcomeEscalateHumanReview || out.Safe || !strings.Contains(out.EscalationNote, "exit 3") {
		t.Fatalf("unexpected fixed+inconclusive outcome: %+v", out)
	}
}

func TestOrchestrator_BlocksApprovalWhenProtectionBaselineInconclusive(t *testing.T) {
	base := setupFakeBaseDir(t)
	max51 := 51

	pl := &stubPlanner{
		plan: planner.Plan{
			LabFile: "topology.clab.yml",
			Timeout: 180,
			Items: []planner.PlannedCheck{
				{
					ID:   "pe1-ce1-session",
					Kind: schema.KindProtection,
					Check: &schema.CheckSpec{
						Type: "bgp_session", Name: "pe1-ce1", Node: "pe1", Neighbor: "10.0.1.2",
					},
				},
				{
					ID:   "customer-prefix-flood-guard",
					Kind: schema.KindProtection,
					Scenario: &schema.ScenarioSpec{
						Name:         "ce1 flood",
						InjectRoutes: &schema.InjectRoutesSpec{Node: "ce1", Count: 200, From: "10.100.16.0/24"},
						Checks: []schema.CheckSpec{{
							Type: "bgp_prefixes", Name: "up1 max 51", Node: "up1", Neighbor: "10.0.2.1", Max: &max51, Hold: 20,
						}},
					},
				},
			},
		},
	}

	rn := &stubRunner{
		runFn: func(target, _ string) netdryrun.RunResult {
			// Baseline flood scenario fails session teardown -> exit 3 (VerdictInconclusive).
			if strings.HasSuffix(target, "baseline-candidate-01.yml") {
				return netdryrun.RunResult{Verdict: schema.VerdictInconclusive, ExitCode: 3}
			}
			// Steady baseline and kept steady candidate check both pass.
			return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1}
		},
	}

	orch := New(pl, rn, Config{StrictTestTheTests: true, BatchBaseline: true, MaxFixAttempts: 1})
	res, err := orch.Run(context.Background(), Request{
		BaseDir: base,
		WorkDir: filepath.Join(t.TempDir(), "work-inconclusive"),
		Case:    corpus.Case{ID: "05-customer-max-prefix-removed", Ticket: "Remove max-prefix"},
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.Outcome != OutcomeInconclusive || res.Safe {
		t.Fatalf("expected OutcomeInconclusive with Safe=false, got outcome=%s safe=%v", res.Outcome, res.Safe)
	}
	if !strings.Contains(res.EscalationNote, "customer-prefix-flood-guard") {
		t.Fatalf("expected escalation note to name inconclusive check, got %q", res.EscalationNote)
	}
}

func floodGuardPlan() planner.Plan {
	max50 := 50
	return planner.Plan{
		LabFile: "topology.clab.yml",
		Timeout: 180,
		Items: []planner.PlannedCheck{
			{
				ID: "pe1-ce1-session", Kind: schema.KindProtection,
				Check: &schema.CheckSpec{Type: "bgp_session", Name: "pe1-ce1", Node: "pe1", Neighbor: "10.0.1.2"},
			},
			{
				ID: "flood-guard", Kind: schema.KindProtection,
				Scenario: &schema.ScenarioSpec{
					Name:         "ce1 flood",
					InjectRoutes: &schema.InjectRoutesSpec{Node: "ce1", Count: 120, From: "10.100.16.0/24"},
					Checks: []schema.CheckSpec{{
						Type: "bgp_prefixes", Name: "pe1 max 50 from ce1", Node: "pe1", Neighbor: "10.0.1.2", Max: &max50, Hold: 20,
					}},
				},
			},
		},
	}
}

// guardRunner: the baseline flood trips the limit (scenario INCONCLUSIVE), steady checks pass,
// and the candidate run returns candidateRes.
func guardRunner(candidate func() netdryrun.RunResult) *stubRunner {
	return &stubRunner{runFn: func(target, _ string) netdryrun.RunResult {
		switch {
		case strings.HasSuffix(target, "baseline-candidate-01.yml"):
			return netdryrun.RunResult{Verdict: schema.VerdictInconclusive, ExitCode: 3, Passed: 1, Outcomes: []netdryrun.CheckOutcome{
				{Status: "PASS", Check: "pe1-ce1"},
				{Status: "INCONCLUSIVE", Scenario: "ce1 flood", Check: "pe1 max 50 from ce1"},
			}}
		case strings.HasSuffix(target, validatedSpecFilename):
			return candidate()
		default:
			return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1,
				Outcomes: []netdryrun.CheckOutcome{{Status: "PASS", Check: "pe1-ce1"}}}
		}
	}}
}

func TestOrchestrator_DifferentialGuardCatchesRemovedLimit(t *testing.T) {
	fail := netdryrun.CheckOutcome{Status: "FAIL", Scenario: "ce1 flood", Check: "pe1 max 50 from ce1", Reason: "121 prefixes accepted, max 50"}
	rn := guardRunner(func() netdryrun.RunResult {
		return netdryrun.RunResult{Verdict: schema.VerdictFail, ExitCode: 1, Passed: 1, Failed: 1,
			Outcomes: []netdryrun.CheckOutcome{{Status: "PASS", Check: "pe1-ce1"}, fail}, Failures: []netdryrun.CheckOutcome{fail}}
	})
	orch := New(&stubPlanner{plan: floodGuardPlan()}, rn, Config{StrictTestTheTests: true, BatchBaseline: true, MaxFixAttempts: 0})
	res, err := orch.Run(context.Background(), Request{BaseDir: setupFakeBaseDir(t), WorkDir: filepath.Join(t.TempDir(), "w"),
		Case: corpus.Case{ID: "05", Ticket: "Update customer neighbor options"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeEscalateHumanReview || res.Safe {
		t.Fatalf("removed limit must be caught, got %s safe=%v", res.Outcome, res.Safe)
	}
	if len(res.DifferentialGuards) != 1 || !strings.Contains(res.ValidatedYAML, "inject_routes") {
		t.Fatalf("guard must be kept in the validated spec: guards=%v yaml=%s", res.DifferentialGuards, res.ValidatedYAML)
	}
}

func TestOrchestrator_DifferentialGuardApprovesWhenLimitStillTrips(t *testing.T) {
	rn := guardRunner(func() netdryrun.RunResult {
		return netdryrun.RunResult{Verdict: schema.VerdictInconclusive, ExitCode: 3, Passed: 1, Outcomes: []netdryrun.CheckOutcome{
			{Status: "PASS", Check: "pe1-ce1"},
			{Status: "INCONCLUSIVE", Scenario: "ce1 flood", Check: "pe1 max 50 from ce1"},
		}}
	})
	orch := New(&stubPlanner{plan: floodGuardPlan()}, rn, Config{StrictTestTheTests: true, BatchBaseline: true})
	res, err := orch.Run(context.Background(), Request{BaseDir: setupFakeBaseDir(t), WorkDir: filepath.Join(t.TempDir(), "w"),
		Case: corpus.Case{ID: "07", Ticket: "Lower the customer limit"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeReadyForApproval || !res.Safe || res.GuardNote == "" {
		t.Fatalf("same exit 3 as baseline should approve with a guard note, got %s safe=%v note=%q", res.Outcome, res.Safe, res.GuardNote)
	}
}

func TestOrchestrator_DifferentialGuardDoesNotCoverOtherInconclusive(t *testing.T) {
	rn := guardRunner(func() netdryrun.RunResult {
		return netdryrun.RunResult{Verdict: schema.VerdictInconclusive, ExitCode: 3, Outcomes: []netdryrun.CheckOutcome{
			{Status: "INCONCLUSIVE", Check: "pe1-ce1"},
			{Status: "INCONCLUSIVE", Scenario: "ce1 flood", Check: "pe1 max 50 from ce1"},
		}}
	})
	orch := New(&stubPlanner{plan: floodGuardPlan()}, rn, Config{StrictTestTheTests: true, BatchBaseline: true})
	res, err := orch.Run(context.Background(), Request{BaseDir: setupFakeBaseDir(t), WorkDir: filepath.Join(t.TempDir(), "w"),
		Case: corpus.Case{ID: "07", Ticket: "x"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeInconclusive || res.Safe {
		t.Fatalf("inconclusive outside the guard must not be approved, got %s", res.Outcome)
	}
	// A run-level exit 3 with every listed check passing (e.g. an environment gap) is not a guard either.
	if _, ok := guardsHeld(netdryrun.RunResult{Verdict: schema.VerdictInconclusive, Outcomes: []netdryrun.CheckOutcome{{Status: "PASS"}}},
		map[string]bool{"ce1 flood": true}); ok {
		t.Fatal("exit 3 with no inconclusive guard line must not count as held")
	}
}

func TestOrchestrator_RejectsSelfObservingInjection(t *testing.T) {
	pFalse := false
	plan := planner.Plan{LabFile: "topology.clab.yml", Timeout: 180, Items: []planner.PlannedCheck{
		{ID: "s", Kind: schema.KindProtection, Check: &schema.CheckSpec{Type: "bgp_session", Name: "s", Node: "pe2", Neighbor: "10.0.4.2"}},
		{ID: "self", Kind: schema.KindProtection, Scenario: &schema.ScenarioSpec{
			Name:         "pe2 injects",
			InjectRoutes: &schema.InjectRoutesSpec{Node: "pe2", Prefixes: []string{"198.18.0.0/24"}},
			Checks:       []schema.CheckSpec{{Type: "route", Name: "absent", Node: "pe2", Prefix: "198.18.0.0/24", Protocol: "bgp", Present: &pFalse}},
		}},
	}}
	rn := &stubRunner{runFn: func(_, _ string) netdryrun.RunResult {
		return netdryrun.RunResult{Verdict: schema.VerdictPass, Passed: 1, Outcomes: []netdryrun.CheckOutcome{{Status: "PASS", Check: "s"}}}
	}}
	orch := New(&stubPlanner{plan: plan}, rn, Config{StrictTestTheTests: true, BatchBaseline: true})
	res, err := orch.Run(context.Background(), Request{BaseDir: setupFakeBaseDir(t), WorkDir: filepath.Join(t.TempDir(), "w"),
		Case: corpus.Case{ID: "30", Ticket: "x"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range res.BaselineAudits {
		if a.Check.ID == "self" && (a.Decision.Keep || !strings.Contains(a.Decision.Reason, "injects the routes itself")) {
			t.Fatalf("self-observing injection must be rejected: %+v", a.Decision)
		}
	}
}
