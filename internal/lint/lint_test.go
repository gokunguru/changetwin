package lint

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
)

var corpusOrigins = []Origin{
	{Prefix: netip.MustParsePrefix("192.0.2.0/24"), ASN: 65000},
	{Prefix: netip.MustParsePrefix("10.100.0.0/24"), ASN: 65100, Node: "ce1"},
	{Prefix: netip.MustParsePrefix("203.0.113.0/24"), ASN: 65200, Node: "up1"},
	{Prefix: netip.MustParsePrefix("198.51.100.0/24"), ASN: 65300, Node: "peer1"},
}

func item(id string, c schema.CheckSpec) planner.PlannedCheck {
	return planner.PlannedCheck{ID: id, Kind: schema.KindDesiredEffect, Description: id, Check: &c}
}

func ids(items []planner.PlannedCheck) string {
	var out []string
	for _, it := range items {
		out = append(out, it.ID)
	}
	return strings.Join(out, ",")
}

// The as_path shape a planner wrote for a safe prepend toward the peer: it forgot the
// origin AS, so the check failed before and after the change and blocked a safe change.
func TestRejectsASPathWithoutOriginAS(t *testing.T) {
	items := []planner.PlannedCheck{
		item("bad", schema.CheckSpec{Type: "bgp_route", Node: "peer1", Prefix: "10.100.0.0/24", ASPath: "65000 65000 65000"}),
		item("good", schema.CheckSpec{Type: "bgp_route", Node: "peer1", Prefix: "10.100.0.0/24", ASPath: "65000 65000 65000 65100"}),
		item("agg", schema.CheckSpec{Type: "bgp_route", Node: "up1", Prefix: "192.0.2.0/24", ASPath: "65000"}),
		item("unknown", schema.CheckSpec{Type: "bgp_route", Node: "up1", Prefix: "1.1.1.0/24", ASPath: "65000"}),
		item("attrs", schema.CheckSpec{Type: "bgp_route", Node: "peer1", Prefix: "10.100.0.0/24", Communities: []string{"65000:100"}}),
	}
	kept, rej := Checks(items, corpusOrigins, nil)
	if got := ids(kept); got != "good,agg,unknown,attrs" {
		t.Fatalf("kept = %s", got)
	}
	if len(rej) != 1 || rej[0].Item.ID != "bad" || !strings.Contains(rej[0].Reason, "AS65100") {
		t.Fatalf("rejected = %+v", rej)
	}
}

// The route shape a planner wrote when a customer adds a /24: "ce1 has it via bgp".
// ce1 originates it (static + network), so its RIB never shows it as a BGP route.
func TestRejectsViaBGPRouteOnOriginatingRouter(t *testing.T) {
	edits := []corpus.Edit{{Node: "ce1", Append: "ip route 10.100.1.0/24 blackhole\nrouter bgp 65100\n address-family ipv4 unicast\n  network 10.100.1.0/24\n exit-address-family"}}
	no := false
	items := []planner.PlannedCheck{
		item("origin", schema.CheckSpec{Type: "route", Node: "ce1", Prefix: "10.100.1.0/24", Protocol: "bgp"}),
		item("old-origin", schema.CheckSpec{Type: "route", Node: "ce1", Prefix: "10.100.0.0/24", Protocol: "bgp"}),
		item("learner", schema.CheckSpec{Type: "route", Node: "pe1", Prefix: "10.100.1.0/24", Protocol: "bgp"}),
		item("absent", schema.CheckSpec{Type: "route", Node: "ce1", Prefix: "10.100.1.0/24", Protocol: "bgp", Present: &no}),
	}
	kept, rej := Checks(items, corpusOrigins, edits)
	if got := ids(kept); got != "learner,absent" {
		t.Fatalf("kept = %s", got)
	}
	if len(rej) != 2 || !strings.Contains(rej[0].Reason, "originates 10.100.1.0/24") {
		t.Fatalf("rejected = %+v", rej)
	}
}

func TestScenarioChecksAreLintedButInjectedPathsAreNot(t *testing.T) {
	bad := planner.PlannedCheck{ID: "link", Kind: schema.KindProtection, Scenario: &schema.ScenarioSpec{
		Name:     "link down",
		LinkDown: &schema.LinkDownSpec{Node: "pe1", Interface: "eth2"},
		Checks:   []schema.CheckSpec{{Type: "bgp_route", Name: "p", Node: "peer1", Prefix: "10.100.0.0/24", ASPath: "65000"}},
	}}
	inj := planner.PlannedCheck{ID: "inj", Kind: schema.KindProtection, Scenario: &schema.ScenarioSpec{
		Name:         "inject",
		InjectRoutes: &schema.InjectRoutesSpec{Node: "ce1", Prefixes: []string{"10.100.0.0/25"}, ASPath: []int{65100, 64999}},
		Checks:       []schema.CheckSpec{{Type: "bgp_route", Name: "q", Node: "pe1", Prefix: "10.100.0.0/25", ASPath: "65100 64999"}},
	}}
	kept, rej := Checks([]planner.PlannedCheck{bad, inj}, corpusOrigins, nil)
	if ids(kept) != "inj" || len(rej) != 1 || !strings.Contains(rej[0].Reason, `scenario check "p"`) {
		t.Fatalf("kept=%s rejected=%+v", ids(kept), rej)
	}
}
