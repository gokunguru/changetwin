package planner

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/schema"
)

// DefaultEnsembleMaxScenarios caps the merged scenario count: each scenario costs a
// dedicated lab deployment on the baseline, so the union of several samples is bounded.
const DefaultEnsembleMaxScenarios = 4

// EnsembleMember is one planner in a parallel ensemble, labelled by its model name.
type EnsembleMember struct {
	Label   string
	Planner *Planner
}

// Ensemble queries several Nexus models in parallel with the same inputs and merges
// their candidate checks. More candidates do not weaken anything: every merged item
// still goes through the deterministic schema gate and the baseline "test the tests"
// filter. The first member is the primary: it supplies the intent and all config fixes.
type Ensemble struct {
	Members      []EnsembleMember
	MaxScenarios int
}

// NewEnsemble builds an ensemble; the first member is the primary.
func NewEnsemble(members ...EnsembleMember) *Ensemble {
	return &Ensemble{Members: members, MaxScenarios: DefaultEnsembleMaxScenarios}
}

type memberResult struct {
	plan Plan
	err  error
}

// Plan runs every member concurrently and merges the valid plans. It fails only when
// no member produced a valid plan.
func (e *Ensemble) Plan(ctx context.Context, in PlanInput) (Plan, error) {
	if e == nil || len(e.Members) == 0 {
		return Plan{}, fmt.Errorf("planner ensemble has no members")
	}
	results := make([]memberResult, len(e.Members))
	var wg sync.WaitGroup
	for i, m := range e.Members {
		wg.Add(1)
		go func(i int, m EnsembleMember) {
			defer wg.Done()
			plan, err := m.Planner.Plan(ctx, in)
			results[i] = memberResult{plan: plan, err: err}
		}(i, m)
	}
	wg.Wait()
	return e.merge(results)
}

func (e *Ensemble) merge(results []memberResult) (Plan, error) {
	var merged Plan
	var usages []schema.NexusUsage
	var errs []string
	seen := map[string]int{} // signature -> index in merged.Items
	ids := map[string]bool{}
	scenarioNames := map[string]bool{}
	scenarios := 0
	maxScen := e.MaxScenarios
	if maxScen <= 0 {
		maxScen = DefaultEnsembleMaxScenarios
	}
	primarySet := false
	for i, r := range results {
		label := e.Members[i].Label
		if r.plan.Usage != nil {
			usages = append(usages, *r.plan.Usage)
		}
		usages = append(usages, r.plan.ExtraUsage...)
		if r.err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", label, r.err))
			continue
		}
		if !primarySet {
			merged.LabFile = r.plan.LabFile
			merged.Timeout = r.plan.Timeout
			merged.Intent = r.plan.Intent
			primarySet = true
		} else {
			merged.Intent.Ambiguities = appendUnique(merged.Intent.Ambiguities, r.plan.Intent.Ambiguities...)
		}
		for _, rej := range r.plan.Rejected {
			rej.Reason = label + " " + rej.Reason
			merged.Rejected = append(merged.Rejected, rej)
		}
		for _, item := range r.plan.Items {
			sig := ItemSignature(item)
			if at, dup := seen[sig]; dup {
				KeepStrongerHold(&merged.Items[at], item)
				continue
			}
			if item.Scenario != nil {
				if scenarios >= maxScen {
					merged.Rejected = append(merged.Rejected, RejectedItem{Item: item, Reason: fmt.Sprintf("%s: ensemble scenario cap (%d) reached", label, maxScen)})
					continue
				}
				scenarios++
			}
			seen[sig] = len(merged.Items)
			if item.Scenario != nil {
				// Differential guards are matched by scenario name: names must stay unique.
				sc := *item.Scenario
				base := sc.Name
				for n := 2; scenarioNames[sc.Name]; n++ {
					sc.Name = fmt.Sprintf("%s (%s %d)", base, sanitizeLabel(label), n)
				}
				scenarioNames[sc.Name] = true
				item.Scenario = &sc
			}
			if ids[item.ID] {
				item.ID = fmt.Sprintf("%s-%s", sanitizeLabel(label), item.ID)
			}
			for n := 2; ids[item.ID]; n++ {
				item.ID = fmt.Sprintf("%s-%d", item.ID, n)
			}
			ids[item.ID] = true
			merged.Items = append(merged.Items, item)
		}
	}
	if len(usages) > 0 {
		merged.Usage = &usages[0]
		merged.ExtraUsage = usages[1:]
	}
	if !primarySet {
		return merged, fmt.Errorf("every ensemble member failed: %s", strings.Join(errs, "; "))
	}
	return merged, nil
}

// ProposeConfigFix delegates remediation to the primary member.
func (e *Ensemble) ProposeConfigFix(ctx context.Context, ticket, topologySummary, currentDiff string, failures []netdryrun.CheckOutcome, nodeConfigs map[string]string) ([]corpus.Edit, string, error) {
	return e.Members[0].Planner.ProposeConfigFix(ctx, ticket, topologySummary, currentDiff, failures, nodeConfigs)
}

// ProposeConfigFixWithUsage delegates remediation to the primary member.
func (e *Ensemble) ProposeConfigFixWithUsage(ctx context.Context, ticket, topologySummary, currentDiff string, failures []netdryrun.CheckOutcome, nodeConfigs map[string]string) (ConfigFix, error) {
	return e.Members[0].Planner.ProposeConfigFixWithUsage(ctx, ticket, topologySummary, currentDiff, failures, nodeConfigs)
}

// KeepStrongerHold copies dup's longer hold onto kept when both assert the same thing,
// so merging never shortens how long an absence or attribute must hold.
func KeepStrongerHold(kept *PlannedCheck, dup PlannedCheck) {
	if kept.Check != nil && dup.Check != nil && dup.Check.Hold > kept.Check.Hold {
		c := *kept.Check
		c.Hold = dup.Check.Hold
		kept.Check = &c
	}
	if kept.Scenario != nil && dup.Scenario != nil && len(kept.Scenario.Checks) == len(dup.Scenario.Checks) {
		sc := *kept.Scenario
		sc.Checks = append([]schema.CheckSpec(nil), sc.Checks...)
		for i := range sc.Checks {
			if dup.Scenario.Checks[i].Hold > sc.Checks[i].Hold {
				sc.Checks[i].Hold = dup.Scenario.Checks[i].Hold
			}
		}
		kept.Scenario = &sc
	}
}

// ItemSignature identifies what a candidate asserts, ignoring its id, name, wording
// and hold time, so equivalent checks from different sources are merged (callers keep
// the longest hold with KeepStrongerHold).
func ItemSignature(item PlannedCheck) string {
	if item.Check != nil {
		return string(item.Kind) + "|check|" + checkSignature(*item.Check)
	}
	if item.Scenario != nil {
		sc := *item.Scenario
		sc.Name = ""
		checks := make([]string, len(sc.Checks))
		for i, c := range sc.Checks {
			checks[i] = checkSignature(c)
		}
		sc.Checks = nil
		head, _ := json.Marshal(sc)
		return string(item.Kind) + "|scenario|" + string(head) + "|" + strings.Join(checks, ";")
	}
	return string(item.Kind) + "|empty|" + item.ID
}

func checkSignature(c schema.CheckSpec) string {
	c.Name = ""
	c.Hold = 0
	if c.Type == "route" && c.Present != nil && *c.Present {
		c.Present = nil // present: true is the default
	}
	if c.Type == "bgp_session" && c.State == "established" {
		c.State = ""
	}
	b, _ := json.Marshal(c)
	return string(b)
}

func appendUnique(list []string, more ...string) []string {
	have := make(map[string]bool, len(list))
	for _, s := range list {
		have[s] = true
	}
	for _, s := range more {
		if !have[s] {
			have[s] = true
			list = append(list, s)
		}
	}
	return list
}

func sanitizeLabel(label string) string {
	label = strings.ToLower(label)
	if i := strings.LastIndex(label, "/"); i >= 0 {
		label = label[i+1:]
	}
	var b strings.Builder
	for _, r := range label {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}
