package topo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseTopologyInlineAndBlockEndpoints(t *testing.T) {
	path := filepath.Join(t.TempDir(), "topology.clab.yml")
	writeFile(t, path, `name: fixture
topology:
  defaults:
    kind: linux
  nodes:
    alpha:
      binds: []
    beta:
      binds: []
    gamma:
      binds: []
  links:
    - endpoints: ["alpha:eth1", "beta:eth1"]  # comment
    - endpoints:
        - beta:eth2
        - gamma:eth1
`)
	topo, err := ParseTopology(path)
	if err != nil {
		t.Fatalf("ParseTopology: %v", err)
	}
	if strings.Join(topo.Nodes, ",") != "alpha,beta,gamma" {
		t.Fatalf("unexpected nodes: %v", topo.Nodes)
	}
	if len(topo.Links) != 2 {
		t.Fatalf("unexpected links: %+v", topo.Links)
	}
	if strings.Join(topo.Links[0].Endpoints, ",") != "alpha:eth1,beta:eth1" {
		t.Fatalf("unexpected link[0]: %+v", topo.Links[0])
	}
	if strings.Join(topo.Links[1].Endpoints, ",") != "beta:eth2,gamma:eth1" {
		t.Fatalf("unexpected link[1]: %+v", topo.Links[1])
	}
}

func TestSummaryFromFixtureWithDifferentNamesAndASNs(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "topology.clab.yml"), `name: fixture
topology:
  nodes:
    cust-z:
      binds: []
    edge-a:
      binds: []
    core-b:
      binds: []
  links:
    - endpoints: ["cust-z:eth1", "edge-a:eth1"]
    - endpoints: ["edge-a:eth2", "core-b:eth1"]
`)
	writeFile(t, filepath.Join(dir, "configs", "cust-z.conf"), `frr defaults traditional
hostname cust-z
!
interface lo
 ip address 172.20.0.1/24
!
interface eth1
 ip address 172.31.1.2/30
!
router bgp 4200000200
 neighbor 172.31.1.1 remote-as 4200000100
 address-family ipv4 unicast
  network 172.20.0.0/24
 exit-address-family
!
`)
	writeFile(t, filepath.Join(dir, "configs", "edge-a.conf"), `frr defaults traditional
hostname edge-a
!
interface lo
 ip address 10.9.9.1/32
!
interface eth1
 description to-cust-z
 ip address 172.31.1.1/30
!
interface eth2
 description to-core-b
 ip address 172.31.2.1/30
!
ip prefix-list CUST-IN seq 10 permit 172.20.0.0/16 le 24
!
route-map FROM-CUST permit 10
 match ip address prefix-list CUST-IN
 set community 4200000100:50
 set local-preference 250
!
route-map TO-CORE permit 10
!
router ospf
 ospf router-id 10.9.9.1
!
router bgp 4200000100
 bgp router-id 10.9.9.1
 neighbor 172.31.1.2 remote-as 4200000200
 neighbor 172.31.1.2 description cust-z
 neighbor 172.31.2.2 remote-as 4200000100
 neighbor 172.31.2.2 description core-b
 address-family ipv4 unicast
  network 192.0.2.0/24
  aggregate-address 198.18.0.0/24
  neighbor 172.31.1.2 route-map FROM-CUST in
  neighbor 172.31.1.2 maximum-prefix 40
  neighbor 172.31.2.2 route-map TO-CORE out
 exit-address-family
!
`)
	writeFile(t, filepath.Join(dir, "configs", "core-b.conf"), `frr defaults traditional
hostname core-b
!
interface lo
 ip address 10.9.9.2/32
!
interface eth1
 ip address 172.31.2.2/30
!
route-map TO-CORE permit 10
!
router bgp 4200000100
 neighbor 172.31.2.1 remote-as 4200000100
 address-family ipv4 unicast
  neighbor 172.31.2.1 route-map TO-CORE in
 exit-address-family
!
`)

	got, err := SummaryFrom(filepath.Join(dir, "topology.clab.yml"), filepath.Join(dir, "configs"))
	if err != nil {
		t.Fatalf("SummaryFrom: %v", err)
	}
	wants := []string{
		"cust-z:eth1 (AS4200000200, 172.31.1.2) -- edge-a:eth1 (AS4200000100, 172.31.1.1)",
		"edge-a:eth2 (AS4200000100, 172.31.2.1) ==iBGP== core-b:eth1 (AS4200000100, 172.31.2.2)",
		"cust-z originates 172.20.0.0/24",
		"edge-a originates 192.0.2.0/24, 198.18.0.0/24",
		"links 172.31.1.0/30, 172.31.2.0/30",
		"loopbacks cust-z 172.20.0.1/24, edge-a 10.9.9.1/32, core-b 10.9.9.2/32",
		"edge-a: AS4200000100",
		"neighbors 172.31.1.2 (cust-z, eBGP AS4200000200, in FROM-CUST, max-prefix 40)",
		"172.31.2.2 (core-b, iBGP AS4200000100, out TO-CORE)",
		"edge-a neighbor 172.31.1.2 in route-map FROM-CUST",
		"match prefix-list CUST-IN",
		"set community 4200000100:50",
		"set local-preference 250",
		"edge-a neighbor 172.31.2.2 out route-map TO-CORE (permit 10; permit all)",
		"Routing: OSPF on edge-a",
	}
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("summary missing %q\nsummary: %s", want, got)
		}
	}
	for _, forbidden := range []string{"65000", "ce1", "pe1", "peer1", "up1"} {
		if strings.Contains(got, forbidden) {
			t.Errorf("summary leaked hardcoded corpus token %q: %s", forbidden, got)
		}
	}
}

func TestSummaryIncludesMatchedPrefixListDefinitions(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "topology.clab.yml"), `name: fixture
topology:
  nodes:
    edge:
      binds: []
`)
	writeFile(t, filepath.Join(dir, "configs", "edge.conf"), `ip prefix-list CUST-IN seq 5 permit 10.100.0.0/16 le 24
route-map FROM-CUST permit 10
 match ip address prefix-list CUST-IN
router bgp 100
 neighbor 192.0.2.1 remote-as 200
 neighbor 192.0.2.1 route-map FROM-CUST in
`)
	got, err := SummaryFrom(filepath.Join(dir, "topology.clab.yml"), filepath.Join(dir, "configs"))
	if err != nil {
		t.Fatalf("SummaryFrom: %v", err)
	}
	want := "match prefix-list CUST-IN[seq 5 permit 10.100.0.0/16 le 24]"
	if !strings.Contains(got, want) {
		t.Fatalf("summary missing %q:\n%s", want, got)
	}
}

func TestSummaryRejectsTopologyNodePathTraversal(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "topology.clab.yml"), `name: fixture
topology:
  nodes:
    ../outside:
      binds: []
`)
	_, err := SummaryFrom(filepath.Join(dir, "topology.clab.yml"), filepath.Join(dir, "configs"))
	if err == nil || !strings.Contains(err.Error(), "invalid topology node name") {
		t.Fatalf("expected node-name traversal rejection, got %v", err)
	}
}

func TestSummaryRejectsSymlinkedConfig(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "topology.clab.yml"), `name: fixture
topology:
  nodes:
    edge:
      binds: []
`)
	outside := filepath.Join(dir, "outside.conf")
	writeFile(t, outside, "router bgp 100\n")
	if err := os.MkdirAll(filepath.Join(dir, "configs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "configs", "edge.conf")); err != nil {
		t.Fatal(err)
	}
	_, err := SummaryFrom(filepath.Join(dir, "topology.clab.yml"), filepath.Join(dir, "configs"))
	if err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("expected symlink rejection, got %v", err)
	}
}

func TestSummaryCorpusBaseLab(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	base := filepath.Join(home, "workspace", "Netdryrun", "corpus", "base")
	if _, err := os.Stat(filepath.Join(base, "topology.clab.yml")); err != nil {
		t.Skip("corpus base lab not present")
	}
	got, err := Summary(base)
	if err != nil {
		t.Fatalf("Summary(base): %v", err)
	}
	wants := []string{
		"ce1:eth1 (AS65100, 10.0.1.2) -- pe1:eth1 (AS65000, 10.0.1.1)",
		"pe1:eth3 (AS65000, 10.0.3.1) ==iBGP== pe2:eth1 (AS65000, 10.0.3.2)",
		"pe2:eth2 (AS65000, 10.0.4.1) -- peer1:eth1 (AS65300, 10.0.4.2)",
		"pe1 originates 192.0.2.0/24",
		"up1 originates 203.0.113.0/24 and announces a default route",
		"links 10.0.1.0/30, 10.0.2.0/30, 10.0.3.0/30, 10.0.4.0/30",
		"loopbacks ce1 10.100.0.1/24, pe1 10.255.0.1/32, pe2 10.255.0.2/32, up1 203.0.113.1/24, peer1 198.51.100.1/24",
		"pe2 neighbor 10.0.4.2 in route-map FROM-PEER",
		"match prefix-list PEER-IN",
		"set community 65000:300",
		"Routing: no OSPF configured",
	}
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("summary missing %q\nsummary: %s", want, got)
		}
	}
}
