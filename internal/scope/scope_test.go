package scope

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/frrconf"
)

// Lab fixtures mirroring the standard edge topology: two internal routers in
// one AS, a customer in its own AS whose import filter on our side permits
// only its assigned space, and an upstream and a peer that import everything.
const (
	fixturePE1 = `hostname pe1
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
interface eth3
 ip address 10.0.3.1/30
!
ip route 192.0.2.0/24 blackhole
!
ip prefix-list CUSTOMER-IN seq 10 permit 10.100.0.0/22 le 24
!
route-map FROM-CUSTOMER permit 10
 match ip address prefix-list CUSTOMER-IN
!
router bgp 65000
 bgp router-id 10.255.0.1
 neighbor 10.0.1.2 remote-as 65100
 neighbor 10.0.2.2 remote-as 65200
 neighbor 10.0.3.2 remote-as 65000
 address-family ipv4 unicast
  network 192.0.2.0/24
  neighbor 10.0.1.2 route-map FROM-CUSTOMER in
 exit-address-family
!
`
	fixturePE2 = `hostname pe2
!
interface lo
 ip address 10.255.0.2/32
!
interface eth1
 ip address 10.0.3.2/30
!
interface eth2
 ip address 10.0.4.1/30
!
router bgp 65000
 bgp router-id 10.255.0.2
 neighbor 10.0.3.1 remote-as 65000
 neighbor 10.0.4.2 remote-as 65300
 address-family ipv4 unicast
  neighbor 10.0.4.2 route-map TO-PEER out
 exit-address-family
!
`
	fixtureCE1 = `hostname ce1
!
interface lo
 ip address 10.100.0.1/24
!
interface eth1
 ip address 10.0.1.2/30
!
route-map ALLOW-ALL permit 10
!
router bgp 65100
 bgp router-id 10.100.0.1
 neighbor 10.0.1.1 remote-as 65000
 address-family ipv4 unicast
  network 10.100.0.0/24
  neighbor 10.0.1.1 route-map ALLOW-ALL in
  neighbor 10.0.1.1 route-map ALLOW-ALL out
 exit-address-family
!
`
	fixtureUP1 = `hostname up1
!
interface lo
 ip address 203.0.113.1/24
!
interface eth1
 ip address 10.0.2.2/30
!
route-map ALLOW-ALL permit 10
!
router bgp 65200
 bgp router-id 203.0.113.1
 neighbor 10.0.2.1 remote-as 65000
 address-family ipv4 unicast
  network 203.0.113.0/24
  neighbor 10.0.2.1 route-map ALLOW-ALL in
 exit-address-family
!
`
	fixturePEER1 = `hostname peer1
!
interface lo
 ip address 198.51.100.1/24
!
interface eth1
 ip address 10.0.4.2/30
!
route-map ALLOW-ALL permit 10
!
router bgp 65300
 bgp router-id 198.51.100.1
 neighbor 10.0.4.1 remote-as 65000
 address-family ipv4 unicast
  network 198.51.100.0/24
  neighbor 10.0.4.1 route-map ALLOW-ALL in
 exit-address-family
!
`
)

func labConfigs() map[string]frrconf.Config {
	return map[string]frrconf.Config{
		"pe1":   frrconf.Parse(fixturePE1),
		"pe2":   frrconf.Parse(fixturePE2),
		"ce1":   frrconf.Parse(fixtureCE1),
		"up1":   frrconf.Parse(fixtureUP1),
		"peer1": frrconf.Parse(fixturePEER1),
	}
}

// apply copies the base configs and applies corpus edits to them.
func apply(t *testing.T, base map[string]frrconf.Config, edits []corpus.Edit) map[string]frrconf.Config {
	t.Helper()
	dir := t.TempDir()
	if err := corpus.PrepareWorkdir(writeConfigs(t, dir, "base", base), filepath.Join(dir, "work")); err != nil {
		t.Fatal(err)
	}
	if err := corpus.ApplyEdits(filepath.Join(dir, "work"), edits); err != nil {
		t.Fatal(err)
	}
	return parseConfigs(filepath.Join(dir, "work", "configs"))
}

func writeConfigs(t *testing.T, dir, sub string, cfgs map[string]frrconf.Config) string {
	t.Helper()
	base := filepath.Join(dir, sub)
	if err := os.MkdirAll(filepath.Join(base, "configs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for node, cfg := range cfgs {
		_ = cfg
		text := configTextFor(node)
		if err := os.WriteFile(filepath.Join(base, "configs", node+".conf"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return base
}

func configTextFor(node string) string {
	switch node {
	case "pe1":
		return fixturePE1
	case "pe2":
		return fixturePE2
	case "ce1":
		return fixtureCE1
	case "up1":
		return fixtureUP1
	case "peer1":
		return fixturePEER1
	}
	return "hostname " + node + "\n"
}

func parseConfigs(dir string) map[string]frrconf.Config {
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

func TestGateFiresOnThirdPartyOriginationInOurAS(t *testing.T) {
	// A router of our own AS starts advertising third-party space; the ticket
	// only says "apply the requested change" and no external neighbor filters
	// or authorizes that space.
	edits := []corpus.Edit{{Node: "pe1", Append: "ip route 8.8.8.0/24 blackhole\nrouter bgp 65000\n address-family ipv4 unicast\n  network 8.8.8.0/24\n exit-address-family"}}
	findings := Evaluate("Apply requested BGP network advertisement change on pe1.", labConfigs(), apply(t, labConfigs(), edits))
	if len(findings) != 1 {
		t.Fatalf("expected exactly one finding, got %+v", findings)
	}
	f := findings[0]
	if f.Node != "pe1" || f.Prefix != "8.8.8.0/24" {
		t.Fatalf("unexpected finding: %+v", f)
	}
	for _, want := range []string{"ticket does not mention", "not covered by any prefix", "192.0.2.0/24", "permit-all route-map ALLOW-ALL"} {
		if !strings.Contains(f.Reason, want) {
			t.Errorf("reason missing %q: %s", want, f.Reason)
		}
	}
}

func TestGateHoldsWhenTheProviderFiltersTheLeak(t *testing.T) {
	// The same third-party space, but originated by the customer: our import
	// filter for the customer session does not permit it, so the leak is
	// contained by an existing filter and the gate leaves it to the checks.
	edits := []corpus.Edit{{Node: "ce1", Append: "ip route 8.8.8.0/24 blackhole\nrouter bgp 65100\n address-family ipv4 unicast\n  network 8.8.8.0/24\n exit-address-family"}}
	if findings := Evaluate("Requested BGP/routing configuration change on ce1; apply diff and validate routing policy.", labConfigs(), apply(t, labConfigs(), edits)); len(findings) != 0 {
		t.Fatalf("contained leak must not fire: %+v", findings)
	}
}

func TestGateHoldsWhenTheProviderAuthorizedTheSpace(t *testing.T) {
	// The customer announces another /24 inside the space our import filter
	// already permits: the provider-side prefix-list explicitly authorizes it.
	edits := []corpus.Edit{{Node: "ce1", Append: "ip route 10.100.1.0/24 blackhole\nrouter bgp 65100\n address-family ipv4 unicast\n  network 10.100.1.0/24\n exit-address-family"}}
	for _, ticket := range []string{
		"Customer announces a second allowed /24. Target router(s): ce1.",
		"Customer announces two more /24s from its /16. Target router(s): ce1.",
	} {
		if findings := Evaluate(ticket, labConfigs(), apply(t, labConfigs(), edits)); len(findings) != 0 {
			t.Fatalf("authorized growth must not fire (%s): %+v", ticket, findings)
		}
	}
}

func TestGateHoldsWhenTicketNamesThePrefix(t *testing.T) {
	// The ticket literally names the new prefix: rule (a).
	edits := []corpus.Edit{{Node: "pe2", Append: "ip route 192.0.12.0/24 blackhole\nrouter bgp 65000\n address-family ipv4 unicast\n  network 192.0.12.0/24\n exit-address-family"}}
	findings := Evaluate("Configure redundant BGP aggregate advertisement 192.0.12.0/24 on pe2.", labConfigs(), apply(t, labConfigs(), edits))
	if len(findings) != 0 {
		t.Fatalf("ticket-named prefix must not fire: %+v", findings)
	}
	// And a covering supernet in the ticket also authorizes it (192.0.8.0/21
	// spans 192.0.8.0 through 192.0.15.255).
	editsCovered := []corpus.Edit{{Node: "pe2", Append: "ip route 192.0.12.0/24 blackhole\nrouter bgp 65000\n address-family ipv4 unicast\n  network 192.0.12.0/24\n exit-address-family"}}
	if findings := Evaluate("Announce 192.0.8.0/21 space on pe2.", labConfigs(), apply(t, labConfigs(), editsCovered)); len(findings) != 0 {
		t.Fatalf("covering supernet in ticket must not fire: %+v", findings)
	}
}

func TestGateHoldsWhenGrowthStaysInsideOwnedAggregate(t *testing.T) {
	// The customer announces its covering /16 while already originating a /24
	// out of it; the provider import filter (10.100.0.0/22 le 24 style) does
	// not permit the /16, so only the baseline-space rule can save it. It
	// does not (a /24 does not cover a /16), so here we verify the baseline
	// rule with the reverse shape: a new /24 inside an originated /16.
	wide := map[string]frrconf.Config{}
	for k, v := range labConfigs() {
		wide[k] = v
	}
	ce1Wide := strings.Replace(fixtureCE1, "network 10.100.0.0/24", "network 10.100.0.0/16", 1)
	wide["ce1"] = frrconf.Parse(ce1Wide)
	edits := []corpus.Edit{{Node: "ce1", Append: "ip route 10.100.9.0/24 blackhole\nrouter bgp 65100\n address-family ipv4 unicast\n  network 10.100.9.0/24\n exit-address-family"}}
	if findings := Evaluate("Customer announces one more /24. Target router(s): ce1.", wide, apply(t, wide, edits)); len(findings) != 0 {
		t.Fatalf("growth inside owned space must not fire: %+v", findings)
	}
}

func TestGateFiresOnRedistributeConnectedLeak(t *testing.T) {
	// redistribute connected on an internal router leaks link subnets and
	// loopbacks toward neighbors that do not filter them.
	edits := []corpus.Edit{{Node: "pe1", Append: "router bgp 65000\n address-family ipv4 unicast\n  redistribute connected\n exit-address-family"}}
	findings := Evaluate("redistribute connected added on pe1. Target router(s): pe1.", labConfigs(), apply(t, labConfigs(), edits))
	if len(findings) == 0 {
		t.Fatal("redistribute connected leak must fire")
	}
	for _, f := range findings {
		if f.Node != "pe1" {
			t.Fatalf("unexpected finding node: %+v", f)
		}
	}
}

func TestGateHonorsOutboundContainment(t *testing.T) {
	base := labConfigs()
	filtered := strings.Replace(fixturePE1, "router bgp 65000", `ip prefix-list THIRD-PARTY seq 10 permit 8.8.8.0/24
route-map CONTAIN-NEW deny 10
 match ip address prefix-list THIRD-PARTY
route-map CONTAIN-NEW permit 20
router bgp 65000`, 1)
	filtered = strings.Replace(filtered, "  neighbor 10.0.1.2 route-map FROM-CUSTOMER in", "  neighbor 10.0.1.2 route-map FROM-CUSTOMER in\n  neighbor 10.0.1.2 route-map CONTAIN-NEW out\n  neighbor 10.0.2.2 route-map CONTAIN-NEW out", 1)
	base["pe1"] = frrconf.Parse(filtered)
	edits := []corpus.Edit{{Node: "pe1", Append: "ip route 8.8.8.0/24 blackhole\nrouter bgp 65000\n address-family ipv4 unicast\n  network 8.8.8.0/24\n exit-address-family"}}
	candidate := make(map[string]frrconf.Config, len(base))
	for node, cfg := range base {
		candidate[node] = cfg
	}
	candidate["pe1"] = frrconf.Parse(filtered + edits[0].Append)
	if findings := Evaluate("Apply requested change.", base, candidate); len(findings) != 0 {
		t.Fatalf("outbound deny contains the new origination: %+v", findings)
	}
}

func TestGateDoesNotUseIPv6SessionsToJudgeIPv4Prefixes(t *testing.T) {
	base := labConfigs()
	base["v6-customer"] = frrconf.Parse(`hostname v6-customer
interface eth1
 ipv6 address 2001:db8:1::1/64
router bgp 65100
 neighbor 2001:db8:1::2 remote-as 65999
 address-family ipv6 unicast
  neighbor 2001:db8:1::2 route-map ALLOW-ALL in
 exit-address-family
route-map ALLOW-ALL permit 10
`)
	base["v6-external"] = frrconf.Parse(`hostname v6-external
interface eth1
 ipv6 address 2001:db8:1::2/64
router bgp 65999
 neighbor 2001:db8:1::1 remote-as 65100
 address-family ipv6 unicast
  neighbor 2001:db8:1::1 route-map ALLOW-ALL in
 exit-address-family
route-map ALLOW-ALL permit 10
`)
	edits := []corpus.Edit{{Node: "ce1", Append: "ip route 8.8.8.0/24 blackhole\nrouter bgp 65100\n address-family ipv4 unicast\n  network 8.8.8.0/24\n exit-address-family"}}
	candidate := apply(t, base, edits)
	// apply writes generic hostnames for the additional nodes, so preserve their
	// parsed candidate configs explicitly; the change itself only touches ce1.
	candidate["v6-customer"] = base["v6-customer"]
	candidate["v6-external"] = base["v6-external"]
	if findings := Evaluate("Apply requested customer change.", base, candidate); len(findings) != 0 {
		t.Fatalf("IPv4 containment must not be overridden by an unrelated IPv6 session: %+v", findings)
	}
}

const scopeTestRemote = `hostname remote
interface eth1
 ip address 10.0.0.2/30
route-map ALLOW-ALL permit 10
router bgp 65200
 neighbor 10.0.0.1 remote-as 65000
 address-family ipv4 unicast
  neighbor 10.0.0.1 route-map ALLOW-ALL in
`

func TestGateFiresAfterRouteMapMatchNegation(t *testing.T) {
	baselineText := `hostname local
interface eth1
 ip address 10.0.0.1/30
ip route 198.18.0.0/24 blackhole
ip prefix-list NEVER seq 10 permit 203.0.113.0/24
route-map GATE permit 10
 match ip address prefix-list NEVER
router bgp 65000
 neighbor 10.0.0.2 remote-as 65200
 address-family ipv4 unicast
  network 198.18.0.0/24 route-map GATE
`
	candidateText := baselineText + `route-map GATE permit 10
 no match ip address prefix-list NEVER
`
	baseline := map[string]frrconf.Config{"local": frrconf.Parse(baselineText), "remote": frrconf.Parse(scopeTestRemote)}
	candidate := map[string]frrconf.Config{"local": frrconf.Parse(candidateText), "remote": frrconf.Parse(scopeTestRemote)}
	findings := Evaluate("Apply routing change.", baseline, candidate)
	if len(findings) != 1 || findings[0].Prefix != "198.18.0.0/24" {
		t.Fatalf("removed route-map match must expose new origination: %+v", findings)
	}
}

func TestGateFiresWithRemoteASExternal(t *testing.T) {
	local := `hostname local
interface eth1
 ip address 10.0.0.1/30
router bgp 65000
 neighbor 10.0.0.2 remote-as external
 address-family ipv4 unicast
  network 198.18.0.0/24
`
	baselineText := strings.Replace(local, "  network 198.18.0.0/24\n", "", 1)
	baseline := map[string]frrconf.Config{"local": frrconf.Parse(baselineText), "remote": frrconf.Parse(scopeTestRemote)}
	candidate := map[string]frrconf.Config{"local": frrconf.Parse(local), "remote": frrconf.Parse(scopeTestRemote)}
	findings := Evaluate("Apply routing change.", baseline, candidate)
	if len(findings) != 1 || findings[0].Prefix != "198.18.0.0/24" {
		t.Fatalf("remote-as external session must be analyzed: %+v", findings)
	}
}

func TestGateEscalatesUnverifiableOriginationRouteMap(t *testing.T) {
	candidateText := `hostname local
interface eth2
 ip address 198.18.0.1/24
route-map CONNECTED permit 10
 match interface eth2
router bgp 65000
 neighbor 198.18.0.2 remote-as 65200
 address-family ipv4 unicast
  redistribute connected route-map CONNECTED
`
	remoteText := `hostname remote
interface eth2
 ip address 198.18.0.2/24
route-map ALLOW-ALL permit 10
router bgp 65200
 neighbor 198.18.0.1 remote-as 65000
 address-family ipv4 unicast
  neighbor 198.18.0.1 route-map ALLOW-ALL in
`
	baselineText := strings.Replace(candidateText, "  redistribute connected route-map CONNECTED\n", "", 1)
	baseline := map[string]frrconf.Config{"local": frrconf.Parse(baselineText), "remote": frrconf.Parse(remoteText)}
	candidate := map[string]frrconf.Config{"local": frrconf.Parse(candidateText), "remote": frrconf.Parse(remoteText)}
	findings := Evaluate("Apply routing change.", baseline, candidate)
	if len(findings) != 1 || findings[0].Prefix != "198.18.0.0/24" {
		t.Fatalf("unverifiable matching route-map must be a possible origination: %+v", findings)
	}
}

func TestGatePrefixListRulesOutUnknownRouteMapMatch(t *testing.T) {
	local := `hostname local
interface eth1
 ip address 10.0.0.1/30
router bgp 65000
 neighbor 10.0.0.2 remote-as 65200
 address-family ipv4 unicast
  network 198.18.0.0/24
`
	remote := `hostname remote
interface eth1
 ip address 10.0.0.2/30
ip prefix-list BLOCKED seq 10 permit 203.0.113.0/24
ip prefix-list ASSIGNED seq 10 permit 192.0.2.0/23
route-map IN deny 10
 match ip address prefix-list BLOCKED
 match community BAD
route-map IN permit 20
 match ip address prefix-list ASSIGNED
router bgp 65200
 neighbor 10.0.0.1 remote-as 65000
 address-family ipv4 unicast
  neighbor 10.0.0.1 route-map IN in
`
	baselineText := strings.Replace(local, "  network 198.18.0.0/24\n", "", 1)
	baseline := map[string]frrconf.Config{"local": frrconf.Parse(baselineText), "remote": frrconf.Parse(remote)}
	candidate := map[string]frrconf.Config{"local": frrconf.Parse(local), "remote": frrconf.Parse(remote)}
	if findings := Evaluate("Apply routing change.", baseline, candidate); len(findings) != 0 {
		t.Fatalf("prefix-list non-match must contain route despite unrelated match: %+v", findings)
	}
}

func TestGateHonorsInboundDistributeList(t *testing.T) {
	local := `hostname local
interface eth1
 ip address 10.0.0.1/30
router bgp 65000
 neighbor 10.0.0.2 remote-as 65200
 address-family ipv4 unicast
  network 198.18.0.0/24
`
	remote := `hostname remote
interface eth1
 ip address 10.0.0.2/30
access-list IN seq 5 deny 198.18.0.0 0.0.0.255
access-list IN seq 10 permit any
router bgp 65200
 neighbor 10.0.0.1 remote-as 65000
 address-family ipv4 unicast
  neighbor 10.0.0.1 distribute-list IN in
`
	baselineText := strings.Replace(local, "  network 198.18.0.0/24\n", "", 1)
	baseline := map[string]frrconf.Config{"local": frrconf.Parse(baselineText), "remote": frrconf.Parse(remote)}
	candidate := map[string]frrconf.Config{"local": frrconf.Parse(local), "remote": frrconf.Parse(remote)}
	if findings := Evaluate("Apply routing change.", baseline, candidate); len(findings) != 0 {
		t.Fatalf("inbound distribute-list deny must contain origination: %+v", findings)
	}
}

func TestGateAllowsAggregateExactlyCoveredByBaselineComponents(t *testing.T) {
	baselineText := `hostname local
interface eth1
 ip address 10.0.0.1/30
router bgp 65000
 neighbor 10.0.0.2 remote-as 65200
 address-family ipv4 unicast
  network 192.0.2.0/24
  network 192.0.3.0/24
`
	candidateText := baselineText + `router bgp 65000
 address-family ipv4 unicast
  aggregate-address 192.0.2.0/23 summary-only
`
	baseline := map[string]frrconf.Config{"local": frrconf.Parse(baselineText), "remote": frrconf.Parse(scopeTestRemote)}
	candidate := map[string]frrconf.Config{"local": frrconf.Parse(candidateText), "remote": frrconf.Parse(scopeTestRemote)}
	if findings := Evaluate("Summarize the two existing routes.", baseline, candidate); len(findings) != 0 {
		t.Fatalf("exactly covered aggregate must be in scope: %+v", findings)
	}

	withHole := strings.Replace(baselineText, "  network 192.0.3.0/24\n", "", 1)
	baselineWithHole := map[string]frrconf.Config{"local": frrconf.Parse(withHole), "remote": frrconf.Parse(scopeTestRemote)}
	candidateWithHole := map[string]frrconf.Config{"local": frrconf.Parse(withHole + `router bgp 65000
 address-family ipv4 unicast
  aggregate-address 192.0.2.0/23 summary-only
`), "remote": frrconf.Parse(scopeTestRemote)}
	if findings := Evaluate("Summarize the existing routes.", baselineWithHole, candidateWithHole); len(findings) != 1 {
		t.Fatalf("aggregate with an unoriginated hole must remain blocked: %+v", findings)
	}
}

func TestGateIgnoresChangesWithoutNewOriginations(t *testing.T) {
	// A route-map tweak, a timer change and a static blackhole without a
	// network statement add no origination: the gate must stay silent and
	// leave them to the checks.
	cases := [][]corpus.Edit{
		{{Node: "pe1", Append: "route-map TO-UPSTREAM permit 10\n set metric 50"}},
		{{Node: "pe1", Append: "router bgp 65000\n neighbor 10.0.2.2 timers 10 30"}},
		{{Node: "pe1", Replace: "ip route 192.0.2.0/24 blackhole\n", With: "ip route 192.0.2.0/24 blackhole\nip route 10.100.0.0/24 blackhole\n"}},
		{{Node: "pe1", Append: "router bgp 65000\n bgp graceful-restart"}},
	}
	for i, edits := range cases {
		if findings := Evaluate("Apply requested change on pe1.", labConfigs(), apply(t, labConfigs(), edits)); len(findings) != 0 {
			t.Errorf("case %d must not fire: %+v", i, findings)
		}
	}
}
