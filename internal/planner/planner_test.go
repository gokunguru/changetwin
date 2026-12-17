package planner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/schema"
)

type fakeCompleter struct {
	reply      string
	err        error
	lastSystem string
	lastUser   string
}

type fakeUsageCompleter struct {
	fakeCompleter
	usage schema.NexusUsage
}

func (f *fakeUsageCompleter) CompleteWithUsage(_ context.Context, sys, usr string) (string, schema.NexusUsage, error) {
	_, _ = f.Complete(context.Background(), sys, usr)
	return f.reply, f.usage, f.err
}

func (f *fakeCompleter) Complete(_ context.Context, sys, usr string) (string, error) {
	f.lastSystem = sys
	f.lastUser = usr
	if f.err != nil {
		return "", f.err
	}
	return f.reply, nil
}

func TestPlanner_PlanAndAssembleSpec(t *testing.T) {
	mockJSON := "Here is the plan:\n```json\n" + `{
  "intent": {
    "ticket_id": "CHG-06",
    "summary": "Allow additional customer /24 prefix 10.100.1.0/24",
    "protected_flows": ["no default route leak", "peer1 filter intact"],
    "desired_effects": ["10.100.1.0/24 learned by up1 and peer1"],
    "ambiguities": ["Clarify whether max-prefix should stay at 100"],
    "target_devices_hint": ["ce1", "pe1", "up1"]
  },
  "items": [
    {
      "id": "customer-new-prefix",
      "kind": "desired_effect",
      "description": "up1 learns 10.100.1.0/24 via BGP",
      "rationale": "ticket adds second customer /24",
      "check": {
        "type": "route",
        "name": "up1 learns 10.100.1.0/24",
        "node": "up1",
        "prefix": "10.100.1.0/24",
        "protocol": "bgp",
        "present": true
      }
    },
    {
      "id": "peer-import-guard",
      "kind": "protection",
      "description": "peer1 cannot inject unauthorized 8.8.8.0/24",
      "scenario": {
        "name": "peer1 unauthorized route injection",
        "inject_routes": {
          "node": "peer1",
          "prefixes": ["10.100.0.0/25", "8.8.8.0/24"],
          "as_path": [65400]
        },
        "checks": [
          {
            "type": "route",
            "name": "pe2 rejects 8.8.8.0/24 from peer1",
            "node": "pe2",
            "prefix": "8.8.8.0/24",
            "protocol": "bgp",
            "present": false
          }
        ]
      }
    }
  ]
}` + "\n```\n"

	fc := &fakeCompleter{reply: mockJSON}
	p := New(fc)

	plan, err := p.Plan(context.Background(), PlanInput{
		TicketID:        "CHG-06",
		Ticket:          "Customer ce1 adds 10.100.1.0/24",
		TopologySummary: "ce1 -- pe1 == pe2 -- peer1; pe1 -- up1",
		Diff:            "[ce1] + network 10.100.1.0/24",
	})
	if err != nil {
		t.Fatalf("Plan failed: %v", err)
	}
	if plan.Intent.TicketID != "CHG-06" {
		t.Fatalf("unexpected TicketID %q", plan.Intent.TicketID)
	}
	if len(plan.Intent.Ambiguities) != 1 {
		t.Fatalf("expected ambiguity preserved, got %v", plan.Intent.Ambiguities)
	}
	if len(plan.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(plan.Items))
	}

	cand, _, err := plan.Items[0].ToCandidate(plan.LabFile, plan.Timeout)
	if err != nil {
		t.Fatalf("ToCandidate failed: %v", err)
	}
	if cand.Kind != schema.KindDesiredEffect || !strings.Contains(cand.YAMLBlock, "10.100.1.0/24") {
		t.Fatalf("unexpected candidate YAML:\n%s", cand.YAMLBlock)
	}

	assembled, err := AssembleSpec(plan.LabFile, plan.Timeout, plan.Items)
	if err != nil {
		t.Fatalf("AssembleSpec failed: %v", err)
	}
	if len(assembled.Checks) != 1 || len(assembled.Scenarios) != 1 {
		t.Fatalf("unexpected assembled counts: checks=%d scenarios=%d", len(assembled.Checks), len(assembled.Scenarios))
	}
}

func TestPlannerPrompt_GeneralSafetyGuidance(t *testing.T) {
	for _, want := range []string{"not by itself evidence", "authorized allocation", "do not invent those attributes", "does not imply that a host exists"} {
		if !strings.Contains(plannerSystemPrompt, want) {
			t.Errorf("planner prompt missing general guidance %q", want)
		}
	}
}

func TestPlanner_CapturesUsage(t *testing.T) {
	fc := &fakeUsageCompleter{usage: schema.NexusUsage{ResolvedModel: "resolved-model", PromptTokens: 12, CompletionTokens: 3, TotalTokens: 15}}
	fc.reply = `{"intent":{},"items":[{"id":"guard","kind":"protection","check":{"type":"route","node":"pe1","prefix":"10.0.0.0/8","protocol":"bgp"}}]}`
	plan, err := New(fc).Plan(context.Background(), PlanInput{Ticket: "change"})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Usage == nil || plan.Usage.ResolvedModel != "resolved-model" || plan.Usage.TotalTokens != 15 {
		t.Fatalf("usage not captured: %+v", plan.Usage)
	}
	fc.reply = `not json`
	plan, err = New(fc).Plan(context.Background(), PlanInput{Ticket: "change"})
	if err == nil || plan.Usage == nil || plan.Usage.TotalTokens != 15 {
		t.Fatalf("usage lost on parse failure: plan=%+v err=%v", plan, err)
	}
}

func TestParsePlanOutput_NormalizesOnlyIgnoredHold(t *testing.T) {
	raw := `{"intent":{},"items":[
		{"id":"session","kind":"protection","check":{"type":"bgp_session","node":"pe2","neighbor":"10.0.4.2","state":"established","hold":20}},
		{"id":"minimum","kind":"protection","check":{"type":"bgp_prefixes","node":"pe2","neighbor":"10.0.4.2","min":1,"hold":20}},
		{"id":"absent","kind":"protection","check":{"type":"route","node":"pe2","prefix":"8.8.8.0/24","protocol":"bgp","present":false,"hold":20}},
		{"id":"bgp-prefix-only","kind":"protection","check":{"type":"bgp_route","node":"pe2","prefix":"10.100.0.0/24","hold":20}},
		{"id":"bgp-next-hop","kind":"protection","check":{"type":"bgp_route","node":"pe2","prefix":"10.100.0.0/24","next_hop":"10.0.3.1","hold":20}},
		{"id":"scenario","kind":"protection","scenario":{"name":"fault","link_down":{"node":"pe2","interface":"eth2"},"checks":[{"type":"ping","node":"pe2","source":"10.0.4.1","target":"10.0.4.2","hold":20}]}}
	]}`
	plan, err := ParsePlanOutput(raw, "topology.clab.yml", 180)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Items[0].Check.Hold != 0 || plan.Items[1].Check.Hold != 0 || plan.Items[2].Check.Hold != 20 ||
		plan.Items[3].Check.Hold != 0 || plan.Items[4].Check.Hold != 20 || plan.Items[5].Scenario.Checks[0].Hold != 0 {
		t.Fatalf("unexpected hold normalization: %+v", plan.Items)
	}
}

func TestParsePlanOutput_RejectsInvalidPlans(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"no json", "sorry I cannot do that"},
		{"empty items", `{"intent":{"summary":"x"},"items":[]}`},
		{"bad kind", `{"intent":{},"items":[{"id":"a","kind":"guess","check":{"type":"route","node":"pe1","prefix":"10.0.0.0/8","protocol":"bgp"}}]}`},
		{"invalid check missing prefix", `{"intent":{},"items":[{"id":"a","kind":"protection","check":{"type":"route","node":"pe1","protocol":"bgp"}}]}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParsePlanOutput(tc.raw, "topology.clab.yml", 180); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestPlanner_ProposeConfigFix(t *testing.T) {
	fc := &fakeCompleter{
		reply: `{"summary":"Restore inbound filter FROM-PEER on pe2","edits":[{"node":"pe2","replace":"neighbor 10.0.4.2 route-map ALLOW-ALL in","with":"neighbor 10.0.4.2 route-map FROM-PEER in"}]}`,
	}
	p := New(fc)
	edits, summary, err := p.ProposeConfigFix(
		context.Background(),
		"Allow peer1 traffic",
		"pe2 -- peer1",
		"- neighbor 10.0.4.2 route-map ALLOW-ALL in",
		[]netdryrun.CheckOutcome{{Status: "FAIL", Check: "pe2 rejects 8.8.8.0/24", Reason: "present via bgp"}},
		map[string]string{"pe2": "neighbor 10.0.4.2 route-map ALLOW-ALL in", "ce1": "router bgp 65100"},
	)
	if err != nil {
		t.Fatalf("ProposeConfigFix failed: %v", err)
	}
	if len(edits) != 1 || edits[0].Node != "pe2" || summary == "" {
		t.Fatalf("unexpected edits: %+v summary=%q", edits, summary)
	}
	ce1Pos := strings.Index(fc.lastUser, "--- ce1.conf ---")
	pe2Pos := strings.Index(fc.lastUser, "--- pe2.conf ---")
	if ce1Pos < 0 || pe2Pos < 0 || ce1Pos > pe2Pos {
		t.Fatalf("node configs are not sorted:\n%s", fc.lastUser)
	}
}

func TestStaticPlanner_DirAndBundle(t *testing.T) {
	dir := t.TempDir()
	planJSON := `{
  "plan": {
    "intent": {"ticket_id": "CHG-30", "summary": "Protect peer1 filter"},
    "items": [
      {
        "id": "peer-session-up",
        "kind": "protection",
        "check": {"type": "bgp_session", "name": "pe2-peer1", "node": "pe2", "neighbor": "10.0.4.2"}
      }
    ]
  },
  "fix_summary": "Restore FROM-PEER",
  "fix_edits": [{"node": "pe2", "replace": "ALLOW-ALL", "with": "FROM-PEER"}]
}`
	path := filepath.Join(dir, "30-peer-import-filter-removed.json")
	if err := os.WriteFile(path, []byte(planJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	// Directory lookup via sanitized TicketID "CHG-30"
	spDir := NewStaticPlanner(dir, "", 0)
	plan, err := spDir.Plan(context.Background(), PlanInput{TicketID: "CHG-30"})
	if err != nil {
		t.Fatalf("dir Plan failed: %v", err)
	}
	if len(plan.Items) != 1 || plan.LabFile != defaultLabFile {
		t.Fatalf("unexpected static plan: %+v", plan)
	}

	// Single-file bundle lookup also serves offline ProposeConfigFix
	spFile := NewStaticPlanner(path, "", 0)
	edits, summary, err := spFile.ProposeConfigFix(context.Background(), "", "", "", nil, nil)
	if err != nil || len(edits) != 1 || summary == "" {
		t.Fatalf("ProposeConfigFix failed: edits=%+v summary=%q err=%v", edits, summary, err)
	}
}

func TestSmokePlans_ValidateAll(t *testing.T) {
	smokeDir := filepath.Join("..", "..", "benchmarks", "smoke_plans")
	entries, err := os.ReadDir(smokeDir)
	if err != nil {
		t.Fatalf("read smoke_plans dir: %v", err)
	}
	if len(entries) != 5 {
		t.Fatalf("expected 5 smoke plans, got %d", len(entries))
	}
	sp := NewStaticPlanner(smokeDir, "topology.clab.yml", 180)
	for _, e := range entries {
		caseID := strings.TrimSuffix(e.Name(), ".json")
		plan, err := sp.Plan(context.Background(), PlanInput{TicketID: caseID})
		if err != nil {
			t.Fatalf("smoke plan %s failed validation: %v", e.Name(), err)
		}
		if len(plan.Items) < 2 {
			t.Fatalf("smoke plan %s expected >= 2 items, got %d", e.Name(), len(plan.Items))
		}
	}
}

func TestParsePlanOutput_NormalizesMixedInjectForm(t *testing.T) {
	// Shapes taken from real Nexus plans that `netdryrun validate` refused
	// ("inject_routes needs either prefixes or count").
	raw := `{"intent":{},"items":[
		{"id":"session","kind":"protection","check":{"type":"bgp_session","node":"pe2","neighbor":"10.0.4.2"}},
		{"id":"filter-guard","kind":"protection","scenario":{"name":"peer leaks","inject_routes":{"node":"peer1","count":3,"from":"198.18.0.0/24","prefixes":["198.18.0.0/24","8.8.8.0/24"],"as_path":[65300]},
		 "checks":[{"type":"route","node":"pe2","prefix":"8.8.8.0/24","protocol":"bgp","present":false,"hold":20}]}},
		{"id":"flood-guard","kind":"protection","scenario":{"name":"ce1 flood","inject_routes":{"node":"ce1","count":120,"from":"10.100.16.0/24","prefixes":["10.100.1.0/24"]},
		 "checks":[{"type":"bgp_prefixes","node":"pe1","neighbor":"10.0.1.2","max":50,"hold":20}]}}
	]}`
	plan, err := ParsePlanOutput(raw, "topology.clab.yml", 180)
	if err != nil {
		t.Fatal(err)
	}
	filterInj := plan.Items[1].Scenario.InjectRoutes
	if filterInj.Count != 0 || filterInj.From != "" || len(filterInj.Prefixes) != 2 || len(filterInj.ASPath) != 1 {
		t.Fatalf("filter guard should keep explicit prefixes only: %+v", filterInj)
	}
	floodInj := plan.Items[2].Scenario.InjectRoutes
	if floodInj.Count != 120 || floodInj.From != "10.100.16.0/24" || len(floodInj.Prefixes) != 0 {
		t.Fatalf("flood guard should keep count/from only: %+v", floodInj)
	}
	if !strings.Contains(plan.Items[1].Rationale, "normalized") || !strings.Contains(plan.Items[2].Rationale, "normalized") {
		t.Fatalf("normalization must be recorded in rationale: %q / %q", plan.Items[1].Rationale, plan.Items[2].Rationale)
	}
	if strings.Contains(plan.Items[0].Rationale, "normalized") {
		t.Fatalf("steady-state item must not be touched")
	}
}

func TestPlannerPrompt_InjectRoutesGuidance(t *testing.T) {
	for _, want := range []string{"EXACTLY ONE of two forms", "must NOT be a prefix the sender already originates", "never the router whose policy is under test", "warning-only", "Never put checks on the router that enforces the limit", "Sessions: one \"bgp_session\" check per BGP session", "No transit and no leaks", "without_communities"} {
		if !strings.Contains(plannerSystemPrompt, want) {
			t.Errorf("planner prompt missing inject_routes guidance %q", want)
		}
	}
	if strings.Contains(plannerSystemPrompt, `"count":N,"from":"cidr","prefixes"`) {
		t.Errorf("planner prompt still shows count and prefixes in one inject_routes object")
	}
}

func TestParsePlanOutput_DropsOnlyInvalidItems(t *testing.T) {
	// Item 2 reproduces a real Nexus output: inject_routes with neither count nor prefixes.
	raw := `{"intent":{},"items":[
		{"id":"a","kind":"protection","check":{"type":"bgp_session","node":"pe1","neighbor":"10.0.1.2"}},
		{"id":"a","kind":"protection","check":{"type":"route","node":"pe1","prefix":"10.0.0.0/8","protocol":"bgp"}},
		{"id":"growth","kind":"desired_effect","scenario":{"name":"g","inject_routes":{"node":"ce1"},"checks":[{"type":"route","node":"pe1","prefix":"10.100.10.0/24","protocol":"bgp"}]}},
		{"id":"guess","kind":"maybe","check":{"type":"route","node":"pe1","prefix":"10.0.0.0/8","protocol":"bgp"}},
		{"id":"tags","kind":"protection","check":{"type":"bgp_route","node":"pe2","prefix":"10.100.0.0/24","communities":["65000:100"],"without_communities":["65000:200"]}}
	]}`
	plan, err := ParsePlanOutput(raw, "topology.clab.yml", 180)
	if err != nil {
		t.Fatalf("valid items must survive: %v", err)
	}
	if len(plan.Items) != 2 || plan.Items[0].ID != "a" || plan.Items[1].ID != "tags" {
		t.Fatalf("unexpected kept items: %+v", plan.Items)
	}
	if len(plan.Rejected) != 3 {
		t.Fatalf("want 3 rejected items, got %+v", plan.Rejected)
	}
	for _, want := range []string{"duplicate id", "requires either count or prefixes", "invalid kind"} {
		found := false
		for _, r := range plan.Rejected {
			if strings.Contains(r.Reason, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("no rejection reason mentions %q: %+v", want, plan.Rejected)
		}
	}
	if _, err := ParsePlanOutput(`{"intent":{},"items":[{"id":"x","kind":"guess","check":{"type":"route","node":"pe1","prefix":"10.0.0.0/8","protocol":"bgp"}}]}`, "", 0); err == nil {
		t.Fatal("a plan with no valid item must still be an error")
	}
}
