package lint

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/frrconf"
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

// Regression tests for false rejections found in review.
func TestLintNeverRejectsChecksThatCanPass(t *testing.T) {
	inj := &schema.InjectRoutesSpec{Node: "peer1", Prefixes: []string{"198.51.100.0/25"}, ASPath: []int{65300}}
	items := []planner.PlannedCheck{
		// a more specific prefix may have another origin
		item("specific", schema.CheckSpec{Type: "bgp_route", Node: "peer1", Prefix: "10.100.0.0/25", ASPath: "65000 64999"}),
		// aggregate with an AS_SET
		item("asset", schema.CheckSpec{Type: "bgp_route", Node: "up1", Prefix: "192.0.2.0/24", ASPath: "65000 {65100,65101}"}),
		// OSPF network line does not make ce1 a BGP originator
		item("ospf", schema.CheckSpec{Type: "route", Node: "ce1", Prefix: "10.100.9.0/24", Protocol: "bgp"}),
		// the change removes ce1's own network statement
		item("removed", schema.CheckSpec{Type: "route", Node: "ce1", Prefix: "10.100.0.0/24", Protocol: "bgp"}),
	}
	edits := []corpus.Edit{
		{Node: "ce1", Append: "router ospf\n network 10.100.9.0/24 area 0"},
		{Node: "ce1", Replace: "  network 10.100.0.0/24\n", With: ""},
	}
	kept, rej := Checks(items, corpusOrigins, edits)
	if len(rej) != 0 || len(kept) != len(items) {
		t.Fatalf("unexpected rejections: %+v", rej)
	}
	// an injection scenario only exempts the prefixes it injects
	scen := planner.PlannedCheck{ID: "s", Kind: schema.KindProtection, Scenario: &schema.ScenarioSpec{
		Name: "inj", InjectRoutes: inj,
		Checks: []schema.CheckSpec{{Type: "bgp_route", Name: "u", Node: "peer1", Prefix: "10.100.0.0/24", ASPath: "65000"}},
	}}
	if _, rej := Checks([]planner.PlannedCheck{scen}, corpusOrigins, nil); len(rej) != 1 {
		t.Fatalf("unrelated impossible check inside an injection scenario was kept")
	}
}

func TestBareNetworkDoesNotProveNonBGPRIBRoute(t *testing.T) {
	cfg := frrconf.Parse(`router bgp 65000
 neighbor 10.0.0.2 remote-as 65200
 address-family ipv4 unicast
  network 198.18.0.0/24
`)
	items := []planner.PlannedCheck{item("learned", schema.CheckSpec{
		Type: "route", Node: "r1", Prefix: "198.18.0.0/24", Protocol: "bgp",
	})}
	kept, rejected := ChecksWithConfigs(items, nil, nil, NodeConfigs{Candidate: map[string]frrconf.Config{"r1": cfg}})
	if len(rejected) != 0 || len(kept) != 1 {
		t.Fatalf("bare network does not prove a static/connected RIB route: kept=%v rejected=%+v", kept, rejected)
	}

	// The edit-only path must apply the same rule, while the v1-06 shape with
	// a customer static blackhole plus network remains rejected.
	edits := []corpus.Edit{{Node: "r1", Append: "router bgp 65000\n address-family ipv4 unicast\n  network 198.18.0.0/24\n"}}
	if _, rejected := Checks(items, nil, edits); len(rejected) != 0 {
		t.Fatalf("bare network edit must not be rejected: %+v", rejected)
	}
	edits[0].Append = "ip route 198.18.0.0/24 blackhole\n" + edits[0].Append
	if _, rejected := Checks(items, nil, edits); len(rejected) != 1 {
		t.Fatalf("static blackhole plus network must still be rejected: %+v", rejected)
	}
}

func TestAggregateOnlyOriginatorCanHaveBGPRIBRoute(t *testing.T) {
	cfg := frrconf.Parse(`hostname r1
router bgp 65000
 address-family ipv4 unicast
  aggregate-address 192.0.2.0/24 summary-only
 exit-address-family
`)
	items := []planner.PlannedCheck{item("aggregate", schema.CheckSpec{
		Type: "route", Node: "r1", Prefix: "192.0.2.0/24", Protocol: "bgp",
	})}
	kept, rejected := ChecksWithConfigs(items, nil, nil, NodeConfigs{Candidate: map[string]frrconf.Config{"r1": cfg}})
	if len(rejected) != 0 || len(kept) != 1 {
		t.Fatalf("aggregate is a local BGP RIB route, not necessarily static/connected: kept=%v rejected=%+v", kept, rejected)
	}
}

// Regression test for v1 29 (safe graceful-restart change false-blocked):
// the planner wrote a desired-effect check that pe1 sees its own aggregate
// "via bgp". pe1 originates the aggregate (static blackhole + network
// statement), so its RIB shows the static route, never a BGP one. The policy
// file does not say which router originates the aggregate; the per-node
// configs do. The check on pe1 must be rejected; the same check on routers
// that learn the aggregate must be kept.
func TestRejectsViaBGPRouteOnAggregateOriginatorFromConfigs(t *testing.T) {
	pe1 := `frr defaults traditional
hostname pe1
!
interface lo
 ip address 10.255.0.1/32
!
interface eth1
 ip address 10.0.1.1/30
!
interface eth2
 ip address 10.0.2.1/30
!
ip route 192.0.2.0/24 blackhole
!
router bgp 65000
 bgp router-id 10.255.0.1
 neighbor 10.0.1.2 remote-as 65100
 address-family ipv4 unicast
  network 192.0.2.0/24
 exit-address-family
!
router bgp 65000
 bgp graceful-restart
`
	pe2 := `hostname pe2
!
router bgp 65000
 bgp router-id 10.255.0.2
 neighbor 10.0.3.1 remote-as 65000
!
`
	up1 := `hostname up1
!
interface lo
 ip address 203.0.113.1/24
!
router bgp 65200
 neighbor 10.0.2.1 remote-as 65000
 address-family ipv4 unicast
  network 203.0.113.0/24
 exit-address-family
!
`
	parseAll := func(texts map[string]string) map[string]frrconf.Config {
		out := map[string]frrconf.Config{}
		for node, text := range texts {
			out[node] = frrconf.Parse(text)
		}
		return out
	}
	gracefulRestartBlock := "router bgp 65000\n bgp graceful-restart\n"
	pe1Baseline := strings.TrimSuffix(pe1, gracefulRestartBlock)
	cfgs := NodeConfigs{
		Baseline:  parseAll(map[string]string{"pe1": pe1Baseline, "pe2": pe2, "up1": up1}),
		Candidate: parseAll(map[string]string{"pe1": pe1, "pe2": pe2, "up1": up1}),
	}
	// The graceful-restart change only appends; the aggregate origination is
	// identical on baseline and candidate.
	items := []planner.PlannedCheck{
		item("on-originator", schema.CheckSpec{Type: "route", Node: "pe1", Prefix: "192.0.2.0/24", Protocol: "bgp"}),
		item("on-learner-pe2", schema.CheckSpec{Type: "route", Node: "pe2", Prefix: "192.0.2.0/24", Protocol: "bgp"}),
		item("on-learner-up1", schema.CheckSpec{Type: "route", Node: "up1", Prefix: "192.0.2.0/24", Protocol: "bgp"}),
	}
	kept, rej := ChecksWithConfigs(items, corpusOrigins, nil, cfgs)
	if got := ids(kept); got != "on-learner-pe2,on-learner-up1" {
		t.Fatalf("kept = %s", got)
	}
	if len(rej) != 1 || rej[0].Item.ID != "on-originator" || !strings.Contains(rej[0].Reason, "originates 192.0.2.0/24") {
		t.Fatalf("rejected = %+v", rej)
	}

	// A protection check that can never pass on the baseline (the node
	// originates the prefix there) is rejected too, while the desired-effect
	// twin on a baseline-only origination is kept: removing the origination
	// may make it pass after the change.
	removed := NodeConfigs{
		Baseline:  parseAll(map[string]string{"pe1": pe1, "pe2": pe2, "up1": up1}),
		Candidate: parseAll(map[string]string{"pe2": pe2, "up1": up1}),
	}
	mixed := []planner.PlannedCheck{
		item("desired-after-removal", schema.CheckSpec{Type: "route", Node: "pe1", Prefix: "192.0.2.0/24", Protocol: "bgp"}),
		{ID: "protection-on-baseline", Kind: schema.KindProtection, Description: "x",
			Check: &schema.CheckSpec{Type: "route", Node: "pe1", Prefix: "192.0.2.0/24", Protocol: "bgp"}},
	}
	kept2, rej2 := ChecksWithConfigs(mixed, corpusOrigins, nil, removed)
	if got := ids(kept2); got != "desired-after-removal" {
		t.Fatalf("kept2 = %s (rej=%+v)", got, rej2)
	}
	if len(rej2) != 1 || !strings.Contains(rej2[0].Reason, "pre-change baseline") {
		t.Fatalf("rejected2 = %+v", rej2)
	}
}
