package policy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/schema"
)

func corpusTopology(t *testing.T) Topology {
	t.Helper()
	topo, err := Load(filepath.Join("..", "..", "benchmarks", "corpus_policy.json"))
	if err != nil {
		t.Fatal(err)
	}
	return topo
}

func find(checks map[string]schema.CheckSpec, id string, t *testing.T) schema.CheckSpec {
	t.Helper()
	c, ok := checks[id]
	if !ok {
		var ids []string
		for k := range checks {
			ids = append(ids, k)
		}
		t.Fatalf("missing %s in %v", id, ids)
	}
	return c
}

func TestCompileCorpusPolicy(t *testing.T) {
	items := Compile(corpusTopology(t))
	byID := map[string]schema.CheckSpec{}
	for _, it := range items {
		if it.Kind != schema.KindProtection || it.Check == nil {
			t.Fatalf("standing items must be protection checks: %+v", it)
		}
		if err := it.Validate(); err != nil {
			t.Fatalf("%s invalid: %v", it.ID, err)
		}
		if _, dup := byID[it.ID]; dup {
			t.Fatalf("duplicate id %s", it.ID)
		}
		byID[it.ID] = *it.Check
	}
	if c := find(byID, "policy-session-pe1-pe2", t); c.Type != "bgp_session" || c.Neighbor != "10.0.3.2" {
		t.Fatalf("ibgp session: %+v", c)
	}
	find(byID, "policy-session-pe2-peer1", t)
	find(byID, "policy-export-up1-10-100-0-0-24", t)
	find(byID, "policy-export-peer1-192-0-2-0-24", t)
	find(byID, "policy-customer-ce1-peer1-198-51-100-0-24", t)
	if c := find(byID, "policy-customer-ce1-default", t); c.Active == nil || *c.Active {
		t.Fatalf("customer default must be active:false: %+v", c)
	}
	if c := find(byID, "policy-reach-ce1-peer1", t); c.Type != "ping" || c.Source != "10.100.0.1" || c.Target != "198.51.100.1" {
		t.Fatalf("ping: %+v", c)
	}
	if c := find(byID, "policy-no-transit-up1-peer1-198-51-100-0-24", t); c.Present == nil || *c.Present || c.Hold != 20 {
		t.Fatalf("no transit: %+v", c)
	}
	find(byID, "policy-no-transit-peer1-up1-203-0-113-0-24", t)
	find(byID, "policy-no-default-peer1", t)
	find(byID, "policy-no-infra-up1-10-255-0-2-32", t)
	find(byID, "policy-no-infra-ce1-10-0-2-0-30", t)
	if _, ok := byID["policy-no-default-up1"]; ok {
		t.Fatal("the upstream sends the default; no absence check there")
	}
	if len(items) != 4+4+3+2+2+1+6*3 {
		t.Fatalf("unexpected standing check count %d", len(items))
	}
}

func TestLoadRejectsBadPolicy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.json")
	_ = os.WriteFile(path, []byte(`{"neighbors":[{"name":"x","role":"friend","router":"r","address":"a"}]}`), 0o644)
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "unknown role") {
		t.Fatalf("expected role error, got %v", err)
	}
}

func TestCompileDefaultNeverTransitsToOtherExternals(t *testing.T) {
	topo := Topology{Neighbors: []Neighbor{
		{Name: "up1", Role: RoleUpstream, Router: "pe1", Address: "a", Prefixes: []string{"203.0.113.0/24"}, Default: true},
		{Name: "up2", Role: RoleUpstream, Router: "pe1", Address: "b", Prefixes: []string{"203.0.113.0/24"}},
		{Name: "c", Role: RoleCustomer, Router: "pe1", Address: "c", Prefixes: []string{"10.0.0.0/24"}},
	}}
	ids := map[string]bool{}
	for _, it := range Compile(topo) {
		if ids[it.ID] {
			t.Fatalf("duplicate id %s", it.ID)
		}
		ids[it.ID] = true
	}
	if !ids["policy-no-default-up2"] || ids["policy-no-default-up1"] {
		t.Fatalf("default absence expected at up2 only: %v", ids)
	}
	if !ids["policy-customer-c-up1-203-0-113-0-24"] || !ids["policy-customer-c-up2-203-0-113-0-24"] {
		t.Fatalf("per-neighbor customer ids expected: %v", ids)
	}
}

func TestOriginsFromCorpusPolicy(t *testing.T) {
	topo, err := Load("../../benchmarks/corpus_policy.json")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, o := range topo.Origins() {
		got[o.Prefix.String()] = fmt.Sprintf("%d/%s", o.ASN, o.Node)
	}
	want := map[string]string{"192.0.2.0/24": "65000/", "10.100.0.0/24": "65100/ce1", "203.0.113.0/24": "65200/up1", "198.51.100.0/24": "65300/peer1"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("origins = %v, want %v", got, want)
	}
}
