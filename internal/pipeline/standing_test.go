package pipeline

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
)

func TestMergeStandingPutsPolicyFirstAndDropsDuplicates(t *testing.T) {
	no := false
	standing := []planner.PlannedCheck{
		{ID: "policy-a", Kind: schema.KindProtection, Check: &schema.CheckSpec{Type: "route", Node: "peer1", Prefix: "0.0.0.0/0", Protocol: "bgp", Present: &no, Hold: 20}},
	}
	items := []planner.PlannedCheck{
		{ID: "dup", Kind: schema.KindProtection, Check: &schema.CheckSpec{Type: "route", Name: "other words", Node: "peer1", Prefix: "0.0.0.0/0", Protocol: "bgp", Present: &no}},
		// The opposite desired effect is kept: the conflict surfaces in the lab, not silently.
		{ID: "want-default", Kind: schema.KindDesiredEffect, Check: &schema.CheckSpec{Type: "route", Node: "peer1", Prefix: "0.0.0.0/0", Protocol: "bgp"}},
		{ID: "policy-a", Kind: schema.KindProtection, Check: &schema.CheckSpec{Type: "bgp_session", Node: "pe1", Neighbor: "10.0.1.2"}},
	}
	merged, dropped := mergeStanding(standing, items)
	if dropped != 1 || len(merged) != 3 {
		t.Fatalf("dropped=%d merged=%d", dropped, len(merged))
	}
	if merged[0].ID != "policy-a" || merged[1].ID != "want-default" || merged[2].ID != "model-policy-a" {
		t.Fatalf("unexpected order/ids: %s %s %s", merged[0].ID, merged[1].ID, merged[2].ID)
	}
	if same, n := mergeStanding(nil, items); n != 0 || len(same) != len(items) {
		t.Fatal("no standing policy must leave items untouched")
	}
}

type countingPlanner struct {
	calls int32
	plan  planner.Plan
}

func (c *countingPlanner) Plan(_ context.Context, in planner.PlanInput) (planner.Plan, error) {
	atomic.AddInt32(&c.calls, 1)
	p := c.plan
	p.Intent.TicketID = in.TicketID
	return p, nil
}

func (c *countingPlanner) ProposeConfigFix(context.Context, string, string, string, []netdryrun.CheckOutcome, map[string]string) ([]corpus.Edit, string, error) {
	return nil, "", nil
}

func TestPrefetchPlannerUsesEachPrefetchOnce(t *testing.T) {
	inner := &countingPlanner{}
	pre := NewPrefetchPlanner(inner)
	o := New(pre, &stubRunner{}, Config{})
	req := Request{Case: corpus.Case{ID: "06-x", Ticket: "t", Edits: []corpus.Edit{{Node: "pe1", Append: "x"}}}, TopologySummary: "topo"}
	in := o.PlanInputFor(req)

	pre.Prefetch(context.Background(), in)
	pre.Prefetch(context.Background(), in) // idempotent
	got, err := pre.Plan(context.Background(), in)
	if err != nil || got.Intent.TicketID != in.TicketID {
		t.Fatalf("plan=%+v err=%v", got, err)
	}
	if atomic.LoadInt32(&inner.calls) != 1 {
		t.Fatalf("expected a single planning call, got %d", inner.calls)
	}
	// Consumed: the next request plans again.
	if _, err := pre.Plan(context.Background(), in); err != nil || atomic.LoadInt32(&inner.calls) != 2 {
		t.Fatalf("expected fall-through planning, calls=%d", inner.calls)
	}
	if in.TicketID == "06-x" || in.Diff == "" {
		t.Fatalf("plan input must use the opaque ticket id and the diff: %+v", in)
	}
}
