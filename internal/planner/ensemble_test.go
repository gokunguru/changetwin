package planner

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/gokunguru/changetwin/internal/schema"
)

// seqCompleter returns its replies in order (one per call), safe for concurrent use.
type seqCompleter struct {
	mu      sync.Mutex
	replies []string
	errs    []error
	calls   int
	users   []string
}

func (s *seqCompleter) Complete(_ context.Context, _, usr string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.calls
	s.calls++
	s.users = append(s.users, usr)
	var err error
	if i < len(s.errs) {
		err = s.errs[i]
	}
	if i < len(s.replies) {
		return s.replies[i], err
	}
	return "", err
}

const planA = `{"intent":{"summary":"a","ambiguities":["qa"]},"items":[
 {"id":"sess","kind":"protection","description":"d","check":{"type":"bgp_session","node":"pe1","neighbor":"10.0.1.2","name":"x"}},
 {"id":"leak","kind":"protection","description":"d","check":{"type":"route","node":"peer1","prefix":"0.0.0.0/0","protocol":"bgp","present":false,"hold":20}}]}`

const planB = `{"intent":{"summary":"b","ambiguities":["qb","qa"]},"items":[
 {"id":"sess","kind":"protection","description":"same check other wording","check":{"type":"bgp_session","node":"pe1","neighbor":"10.0.1.2","state":"established","name":"y"}},
 {"id":"sess","kind":"protection","description":"d","check":{"type":"bgp_session","node":"pe2","neighbor":"10.0.4.2"}},
 {"id":"new","kind":"desired_effect","description":"d","check":{"type":"route","node":"up1","prefix":"10.100.1.0/24","protocol":"bgp"}}]}`

func TestPlannerRetriesOnceAfterInvalidOutput(t *testing.T) {
	c := &seqCompleter{replies: []string{"", planA}}
	plan, err := New(c).Plan(context.Background(), PlanInput{TicketID: "CHG-1", Ticket: "t", Diff: "d"})
	if err != nil {
		t.Fatalf("retry should recover: %v", err)
	}
	if c.calls != 2 || len(plan.Items) != 2 {
		t.Fatalf("calls=%d items=%d", c.calls, len(plan.Items))
	}
	if !strings.Contains(c.users[1], "NOT VALID JSON") || strings.Contains(c.users[1], "expected") {
		t.Fatalf("retry prompt should explain the failure only: %q", c.users[1][len(c.users[1])-200:])
	}

	c2 := &seqCompleter{replies: []string{"nope", "still nope"}}
	if _, err := New(c2).Plan(context.Background(), PlanInput{TicketID: "CHG-1"}); err == nil || c2.calls != 2 {
		t.Fatalf("expected failure after exactly one retry, calls=%d err=%v", c2.calls, err)
	}
}

func TestEnsembleMergesDedupesAndKeepsPrimaryIntent(t *testing.T) {
	e := NewEnsemble(
		EnsembleMember{Label: "auto", Planner: New(&seqCompleter{replies: []string{planA}})},
		EnsembleMember{Label: "accounts/fireworks/models/glm-5p3", Planner: New(&seqCompleter{replies: []string{planB}})},
		EnsembleMember{Label: "kimi", Planner: New(&seqCompleter{errs: []error{errors.New("down"), errors.New("down")}})},
	)
	plan, err := e.Plan(context.Background(), PlanInput{TicketID: "CHG-1"})
	if err != nil {
		t.Fatalf("one failing member must not fail the ensemble: %v", err)
	}
	if plan.Intent.Summary != "a" {
		t.Fatalf("primary intent expected, got %q", plan.Intent.Summary)
	}
	if strings.Join(plan.Intent.Ambiguities, ",") != "qa,qb" {
		t.Fatalf("ambiguities should be unioned: %v", plan.Intent.Ambiguities)
	}
	// planA: sess, leak. planB: duplicate session dropped, 2nd "sess" id is rejected by
	// the schema gate (duplicate id inside planB), "new" kept.
	var ids []string
	for _, it := range plan.Items {
		ids = append(ids, it.ID)
	}
	if strings.Join(ids, ",") != "sess,leak,new" {
		t.Fatalf("unexpected merged ids: %v", ids)
	}
}

func TestEnsembleRenamesCollidingIDsAndCapsScenarios(t *testing.T) {
	scen := func(id, node string) string {
		return `{"id":"` + id + `","kind":"protection","description":"d","scenario":{"name":"s-` + id + `","inject_routes":{"node":"` + node + `","count":100,"from":"10.100.16.0/24"},"checks":[{"type":"bgp_prefixes","node":"up1","neighbor":"10.0.2.1","max":10}]}}`
	}
	p1 := `{"intent":{},"items":[{"id":"x","kind":"protection","description":"d","check":{"type":"bgp_session","node":"pe1","neighbor":"10.0.1.2"}},` + scen("f1", "ce1") + `]}`
	p2 := `{"intent":{},"items":[{"id":"x","kind":"protection","description":"d","check":{"type":"bgp_session","node":"pe1","neighbor":"10.0.2.2"}},` + scen("f2", "peer1") + `]}`
	e := NewEnsemble(
		EnsembleMember{Label: "auto", Planner: New(&seqCompleter{replies: []string{p1}})},
		EnsembleMember{Label: "glm-latest", Planner: New(&seqCompleter{replies: []string{p2}})},
	)
	e.MaxScenarios = 1
	plan, err := e.Plan(context.Background(), PlanInput{})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, it := range plan.Items {
		ids = append(ids, it.ID)
	}
	if strings.Join(ids, ",") != "x,f1,glm-latest-x" {
		t.Fatalf("unexpected ids: %v", ids)
	}
	if len(plan.Rejected) != 1 || !strings.Contains(plan.Rejected[0].Reason, "scenario cap") {
		t.Fatalf("expected one capped scenario, got %+v", plan.Rejected)
	}
}

func TestEnsembleFailsWhenAllMembersFail(t *testing.T) {
	e := NewEnsemble(EnsembleMember{Label: "a", Planner: New(&seqCompleter{replies: []string{"x", "y"}})})
	if _, err := e.Plan(context.Background(), PlanInput{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestItemSignatureIgnoresWordingAndHold(t *testing.T) {
	yes, no := true, false
	a := PlannedCheck{ID: "a", Kind: schema.KindProtection, Check: &schema.CheckSpec{Type: "route", Name: "n1", Node: "up1", Prefix: "p", Present: &yes}}
	b := PlannedCheck{ID: "b", Kind: schema.KindProtection, Check: &schema.CheckSpec{Type: "route", Name: "n2", Node: "up1", Prefix: "p"}}
	c := PlannedCheck{ID: "c", Kind: schema.KindProtection, Check: &schema.CheckSpec{Type: "route", Node: "up1", Prefix: "p", Present: &no, Hold: 20}}
	d := PlannedCheck{ID: "d", Kind: schema.KindDesiredEffect, Check: &schema.CheckSpec{Type: "route", Node: "up1", Prefix: "p"}}
	if ItemSignature(a) != ItemSignature(b) {
		t.Fatal("present:true is the default and names are ignored")
	}
	if ItemSignature(a) == ItemSignature(c) || ItemSignature(b) == ItemSignature(d) {
		t.Fatal("presence and kind must distinguish checks")
	}
}

func TestEnsembleKeepsLongestHoldAndUniqueScenarioNames(t *testing.T) {
	p1 := `{"intent":{},"items":[
 {"id":"leak","kind":"protection","description":"d","check":{"type":"route","node":"peer1","prefix":"0.0.0.0/0","protocol":"bgp","present":false}},
 {"id":"f","kind":"protection","description":"d","scenario":{"name":"flood","inject_routes":{"node":"ce1","count":100,"from":"10.100.16.0/24"},"checks":[{"type":"bgp_prefixes","node":"up1","neighbor":"10.0.2.1","max":10}]}}]}`
	p2 := `{"intent":{},"items":[
 {"id":"leak2","kind":"protection","description":"d","check":{"type":"route","node":"peer1","prefix":"0.0.0.0/0","protocol":"bgp","present":false,"hold":30}},
 {"id":"g","kind":"protection","description":"d","scenario":{"name":"flood","inject_routes":{"node":"peer1","count":100,"from":"198.51.100.0/24"},"checks":[{"type":"bgp_prefixes","node":"up1","neighbor":"10.0.2.1","max":10}]}}]}`
	e := NewEnsemble(
		EnsembleMember{Label: "auto", Planner: New(&seqCompleter{replies: []string{p1}})},
		EnsembleMember{Label: "glm-latest", Planner: New(&seqCompleter{replies: []string{p2}})},
	)
	plan, err := e.Plan(context.Background(), PlanInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) != 3 {
		t.Fatalf("expected leak + two scenarios, got %d", len(plan.Items))
	}
	if plan.Items[0].Check.Hold != 30 {
		t.Fatalf("merged duplicate must keep the longest hold, got %d", plan.Items[0].Check.Hold)
	}
	if plan.Items[1].Scenario.Name == plan.Items[2].Scenario.Name {
		t.Fatalf("scenario names must stay unique: %q", plan.Items[1].Scenario.Name)
	}
}

func TestConfigFixRetriesOnceAfterEmptyOutput(t *testing.T) {
	sc := &seqCompleter{replies: []string{"", `{"summary":"s","edits":[{"node":"pe1","replace":"a","with":"b"}]}`}}
	fix, err := New(sc).ProposeConfigFixWithUsage(context.Background(), "t", "", "", nil, nil)
	if err != nil || len(fix.Edits) != 1 || sc.calls != 2 {
		t.Fatalf("fix=%+v err=%v calls=%d", fix, err, sc.calls)
	}
	if !strings.Contains(sc.users[1], "YOUR PREVIOUS ANSWER WAS EMPTY") {
		t.Fatalf("retry prompt missing notice: %q", sc.users[1])
	}
}

func TestConfigFixDoesNotRetryDeliberateZeroEdits(t *testing.T) {
	sc := &seqCompleter{replies: []string{`{"summary":"no config fix can satisfy this","edits":[]}`}}
	fix, err := New(sc).ProposeConfigFixWithUsage(context.Background(), "t", "", "", nil, nil)
	if err == nil || sc.calls != 1 || fix.Summary == "" {
		t.Fatalf("fix=%+v err=%v calls=%d", fix, err, sc.calls)
	}
}
