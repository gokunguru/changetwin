package frrconf

import (
	"net/netip"
	"testing"
)

const pe1Snippet = `frr defaults traditional
hostname pe1
!
interface lo
 ip address 10.255.0.1/32
!
interface eth1
 description to-customer-ce1
 ip address 10.0.1.1/30
!
interface eth2
 description to-upstream-up1
 ip address 10.0.2.1/30
!
ip route 192.0.2.0/24 blackhole
!
ip prefix-list OWN seq 10 permit 192.0.2.0/24
ip prefix-list CUSTOMER-IN seq 10 permit 10.100.0.0/22 le 24
!
route-map FROM-CUSTOMER permit 10
 match ip address prefix-list CUSTOMER-IN
 set local-preference 300
!
route-map TO-UPSTREAM permit 20
 match ip address prefix-list OWN
!
router bgp 65000
 bgp router-id 10.255.0.1
 neighbor 10.0.1.2 remote-as 65100
 neighbor 10.0.1.2 description ce1
 neighbor 10.0.2.2 remote-as 65200
 neighbor 10.0.3.2 remote-as 65000
 address-family ipv4 unicast
  network 192.0.2.0/24
  neighbor 10.0.1.2 route-map FROM-CUSTOMER in
  neighbor 10.0.1.2 route-map TO-CUSTOMER out
  neighbor 10.0.2.2 route-map FROM-UPSTREAM in
 exit-address-family
!
`

func TestParseFullRouterConfig(t *testing.T) {
	c := Parse(pe1Snippet)
	if !c.IsRouterConfig() || c.Hostname != "pe1" || c.ASN != 65000 {
		t.Fatalf("header: %+v", c)
	}
	if got := c.OriginatedPrefixes(); len(got) != 1 || got[0] != netip.MustParsePrefix("192.0.2.0/24") {
		t.Fatalf("originated = %v", got)
	}
	if n := c.Neighbors["10.0.1.2"]; n == nil || n.RemoteAS != 65100 || n.RouteMapIn != "FROM-CUSTOMER" || n.Description != "ce1" {
		t.Fatalf("customer neighbor: %+v", c.Neighbors["10.0.1.2"])
	}
	if n := c.Neighbors["10.0.3.2"]; n == nil || n.RemoteAS != 65000 {
		t.Fatalf("ibgp neighbor: %+v", c.Neighbors["10.0.3.2"])
	}
	if ext := c.ExternalNeighbors(); len(ext) != 2 || ext[0].Key != "10.0.1.2" || ext[1].Key != "10.0.2.2" {
		t.Fatalf("external neighbors: %+v", ext)
	}
	if lp, ok := c.LocalAddressFor(netip.MustParseAddr("10.0.1.2")); !ok || lp.String() != "10.0.1.1/30" {
		t.Fatalf("local address: %v %v", lp, ok)
	}
	if len(c.StaticRoutes) != 1 || c.StaticRoutes[0].String() != "192.0.2.0/24" {
		t.Fatalf("static routes: %v", c.StaticRoutes)
	}
	if len(c.Interfaces) != 3 || len(c.Interfaces[0].Addresses) != 1 {
		t.Fatalf("interfaces: %+v", c.Interfaces)
	}
}

func TestParseMergesSecondBGPSectionAndEdits(t *testing.T) {
	// corpus edits append a second "router bgp" block at the end of the file;
	// the parser must merge both blocks into one router state.
	edited := pe1Snippet + "router bgp 65000\n bgp graceful-restart\n!\n"
	c := Parse(edited)
	if c.ASN != 65000 || len(c.Networks) != 1 {
		t.Fatalf("merge failed: asn=%d networks=%v", c.ASN, c.Networks)
	}

	// A replaced network statement swaps the originated prefix.
	replaced := pe1Snippet
	replaced = replaceAll(replaced, "  network 192.0.2.0/24", "  network 192.0.3.0/24")
	c2 := Parse(replaced)
	if got := c2.OriginatedPrefixes(); len(got) != 1 || got[0].String() != "192.0.3.0/24" {
		t.Fatalf("replaced network: %v", got)
	}

	// redistribute connected pulls in every connected prefix.
	c3 := Parse(pe1Snippet + "router bgp 65000\n address-family ipv4 unicast\n  redistribute connected\n exit-address-family\n")
	got := c3.OriginatedPrefixes()
	want := map[string]bool{"192.0.2.0/24": true, "10.0.1.0/30": true, "10.0.2.0/30": true, "10.255.0.1/32": true}
	if len(got) != len(want) {
		t.Fatalf("redistribute connected: %v", got)
	}
	for _, p := range got {
		if !want[p.String()] {
			t.Fatalf("unexpected originated prefix %v", p)
		}
	}

	// redistribute static pulls in static routes (the blackhole aggregate
	// duplicates the network statement and is deduplicated).
	c4 := Parse(pe1Snippet + "router bgp 65000\n address-family ipv4 unicast\n  redistribute static\n exit-address-family\n")
	if got := c4.OriginatedPrefixes(); len(got) != 1 || !containsPrefix(got, netip.MustParsePrefix("192.0.2.0/24")) {
		t.Fatalf("redistribute static: %v", got)
	}
}

func TestParseIgnoresNonBGPSyntax(t *testing.T) {
	// An OSPF "network" line must not become a BGP origination, and a
	// route-mapped network is not counted as surely originated.
	text := `hostname r1
router ospf
 network 10.100.9.0/24 area 0
!
router bgp 65000
 address-family ipv4 unicast
  network 203.0.113.0/24 route-map TAG
  network 198.18.0.0/15 backdoor
  aggregate-address 100.64.0.0/10
 exit-address-family
!
`
	c := Parse(text)
	if got := c.OriginatedPrefixes(); len(got) != 1 || got[0].String() != "100.64.0.0/10" {
		t.Fatalf("originated = %v", got)
	}
	if len(c.Networks) != 1 || c.Networks[0].RouteMap != "TAG" {
		t.Fatalf("networks: %+v", c.Networks)
	}
}

func TestPrefixListMatchSemantics(t *testing.T) {
	c := Parse(`hostname r1
ip prefix-list CUSTOMER-IN seq 10 permit 10.100.0.0/22 le 24
ip prefix-list WIDE seq 10 permit 10.100.0.0/16 le 24
ip prefix-list EXACT seq 5 deny 0.0.0.0/0
ip prefix-list EXACT seq 10 permit 10.0.0.0/8
ip prefix-list GEONLY seq 10 permit 10.0.0.0/8 ge 16
`)
	cases := []struct {
		list      string
		prefix    string
		matched   bool
		permitted bool
	}{
		{"CUSTOMER-IN", "10.100.1.0/24", true, true},
		{"CUSTOMER-IN", "10.100.0.0/22", true, true},
		{"CUSTOMER-IN", "10.100.0.0/21", false, false}, // 21 < ge 22 -> no match
		{"CUSTOMER-IN", "8.8.8.0/24", false, false},
		{"WIDE", "10.100.0.0/16", true, true},
		{"EXACT", "0.0.0.0/0", true, false},
		{"EXACT", "10.1.0.0/16", false, false}, // exact /8 only: no ge/le
		{"EXACT", "10.0.0.0/8", true, true},
		{"GEONLY", "10.1.0.0/16", true, true},
		{"GEONLY", "10.1.0.0/24", true, true},  // le defaults to /32 when ge is set
		{"GEONLY", "10.0.0.0/8", false, false}, // ge 16 excludes the base length itself
		{"MISSING", "10.0.0.0/8", false, false},
	}
	for _, tc := range cases {
		m, p := c.PrefixListMatch(tc.list, netip.MustParsePrefix(tc.prefix))
		if m != tc.matched || p != tc.permitted {
			t.Errorf("PrefixListMatch(%s, %s) = (%v,%v), want (%v,%v)", tc.list, tc.prefix, m, p, tc.matched, tc.permitted)
		}
	}
}

func TestRouteMapActionSemantics(t *testing.T) {
	c := Parse(`hostname r1
ip prefix-list CUSTOMER-IN seq 10 permit 10.100.0.0/22 le 24
route-map FROM-CUSTOMER permit 10
 match ip address prefix-list CUSTOMER-IN
route-map ALLOW-ALL permit 10
route-map DENY-ALL deny 10
route-map BY-COMMUNITY permit 10
 match community CUSTOMER
route-map OVERRIDE deny 5
 match ip address prefix-list CUSTOMER-IN
route-map OVERRIDE permit 10
`)
	cases := []struct {
		rm     string
		prefix string
		want   RouteMapAction
	}{
		{"FROM-CUSTOMER", "10.100.1.0/24", RouteMapPermitExplicit},
		{"FROM-CUSTOMER", "8.8.8.0/24", RouteMapNoMatch},
		{"ALLOW-ALL", "8.8.8.0/24", RouteMapPermitAll},
		{"DENY-ALL", "8.8.8.0/24", RouteMapDeny},
		{"BY-COMMUNITY", "8.8.8.0/24", RouteMapUnverifiable},
		{"OVERRIDE", "10.100.1.0/24", RouteMapDeny}, // earlier clause wins
		{"OVERRIDE", "8.8.8.0/24", RouteMapPermitAll},
		{"UNDEFINED", "8.8.8.0/24", RouteMapNoMatch},
	}
	for _, tc := range cases {
		if got := c.RouteMapActionFor(tc.rm, netip.MustParsePrefix(tc.prefix)); got != tc.want {
			t.Errorf("RouteMapActionFor(%s, %s) = %v, want %v", tc.rm, tc.prefix, got, tc.want)
		}
	}
}

func TestPeerGroupInheritance(t *testing.T) {
	// The customer session moves into a peer-group that carries the filters.
	c := Parse(`hostname pe1
router bgp 65000
 neighbor CUSTOMERS peer-group
 neighbor 10.0.1.2 remote-as 65100
 neighbor 10.0.1.2 peer-group CUSTOMERS
 address-family ipv4 unicast
  neighbor CUSTOMERS route-map FROM-CUSTOMER in
  neighbor CUSTOMERS prefix-list NONE out
 exit-address-family
`)
	rm, pl, found := c.SessionInboundFilter("10.0.1.2")
	if !found || rm != "FROM-CUSTOMER" || pl != "" {
		t.Fatalf("inbound filter = (%q,%q,%v)", rm, pl, found)
	}
	n := c.Neighbors["10.0.1.2"]
	if n == nil || n.PeerGroup != "CUSTOMERS" {
		t.Fatalf("neighbor: %+v", n)
	}
	if pg := c.Neighbors["CUSTOMERS"]; pg == nil || !pg.IsPeerGroup {
		t.Fatalf("peer-group: %+v", pg)
	}
}

func TestSupportingFilesAreNotRouterConfigs(t *testing.T) {
	if Parse("service integrated-vtysh-config\n").IsRouterConfig() {
		t.Fatal("vtysh.conf must not parse as a router config")
	}
	if Parse("zebra=yes\nbgpd=yes\n").IsRouterConfig() {
		t.Fatal("daemons must not parse as a router config")
	}
}

func replaceAll(s, old, new string) string {
	out := ""
	for i := 0; i < len(s); {
		idx := index(s[i:], old)
		if idx < 0 {
			out += s[i:]
			break
		}
		out += s[i:i+idx] + new
		i += idx + len(old)
	}
	return out
}

func index(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
