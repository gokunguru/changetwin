package planner

import (
	"context"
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

func TestParsePlanOutput_RejectsInvalidPlans(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"no json", "sorry I cannot do that"},
		{"empty items", `{"intent":{"summary":"x"},"items":[]}`},
		{"duplicate id", `{"intent":{},"items":[{"id":"a","kind":"protection","check":{"type":"route","node":"pe1","prefix":"10.0.0.0/8","protocol":"bgp"}},{"id":"a","kind":"protection","check":{"type":"route","node":"pe1","prefix":"10.0.0.0/8","protocol":"bgp"}}]}`},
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
		map[string]string{"pe2": "neighbor 10.0.4.2 route-map ALLOW-ALL in"},
	)
	if err != nil {
		t.Fatalf("ProposeConfigFix failed: %v", err)
	}
	if len(edits) != 1 || edits[0].Node != "pe2" || summary == "" {
		t.Fatalf("unexpected edits: %+v summary=%q", edits, summary)
	}
}
