// Package policy compiles a network's standing routing policy (who is a customer,
// an upstream, a peer, and what each originates) into protection checks that apply to
// every change. The rules are the generic valley-free (Gao-Rexford) export policy of an
// edge network; nothing here is specific to one change or one benchmark case.
//
// Standing checks are candidates like any other: they are still run against the
// unmodified baseline and dropped if they do not pass there. Unlike model-proposed
// checks, a ticket cannot remove them: a change that breaks standing policy needs an
// explicit human policy exception.
package policy

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"strings"

	"github.com/gokunguru/changetwin/internal/lint"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
)

// Role is a neighbor's business relationship with our AS.
type Role string

const (
	RoleCustomer Role = "customer"
	RoleUpstream Role = "upstream"
	RolePeer     Role = "peer"
	RoleInternal Role = "ibgp"
)

// Neighbor is one BGP session from one of our routers.
type Neighbor struct {
	Name     string   `json:"name"`          // neighbor router name in the lab (e.g. up1)
	Role     Role     `json:"role"`          // customer, upstream, peer or ibgp
	Router   string   `json:"router"`        // our router holding the session
	Address  string   `json:"address"`       // neighbor address as configured on Router
	Prefixes []string `json:"prefixes"`      // prefixes the neighbor originates
	Host     string   `json:"host"`          // an address inside Prefixes that answers ping
	Default  bool     `json:"default"`       // the neighbor sends us a default route
	ASN      int      `json:"asn,omitempty"` // neighbor AS (origin AS of Prefixes); optional
}

// Topology is the standing description of our edge network.
type Topology struct {
	ASN        int        `json:"asn"`
	Aggregates []string   `json:"aggregates"` // prefixes we originate ourselves
	Neighbors  []Neighbor `json:"neighbors"`
	Infra      []string   `json:"infrastructure"` // link subnets and loopbacks that must never leave the AS
	// HoldSeconds applies to absence checks so a late leak still shows (default 20).
	HoldSeconds int `json:"hold_seconds,omitempty"`
}

// Load reads a topology policy file.
func Load(path string) (Topology, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Topology{}, fmt.Errorf("read policy %s: %w", path, err)
	}
	var t Topology
	if err := json.Unmarshal(data, &t); err != nil {
		return Topology{}, fmt.Errorf("decode policy %s: %w", path, err)
	}
	if err := t.Validate(); err != nil {
		return Topology{}, fmt.Errorf("policy %s: %w", path, err)
	}
	return t, nil
}

// Validate checks the description is usable.
func (t Topology) Validate() error {
	if len(t.Neighbors) == 0 {
		return fmt.Errorf("no neighbors")
	}
	for i, n := range t.Neighbors {
		if n.Name == "" || n.Router == "" || n.Address == "" {
			return fmt.Errorf("neighbor[%d]: name, router and address are required", i)
		}
		switch n.Role {
		case RoleCustomer, RoleUpstream, RolePeer, RoleInternal:
		default:
			return fmt.Errorf("neighbor %s: unknown role %q", n.Name, n.Role)
		}
	}
	return nil
}

// Origins lists who originates which prefix, for the deterministic check lint:
// our aggregates come from our own AS, and each external neighbor originates its
// Prefixes from its own node (and AS, when the policy file gives it).
func (t Topology) Origins() []lint.Origin {
	var out []lint.Origin
	for _, a := range t.Aggregates {
		if p, err := netip.ParsePrefix(a); err == nil {
			out = append(out, lint.Origin{Prefix: p.Masked(), ASN: t.ASN})
		}
	}
	for _, n := range t.Neighbors {
		if n.Role == RoleInternal {
			continue
		}
		for _, raw := range n.Prefixes {
			if p, err := netip.ParsePrefix(raw); err == nil {
				out = append(out, lint.Origin{Prefix: p.Masked(), ASN: n.ASN, Node: n.Name})
			}
		}
	}
	return out
}

// Compile turns the topology into standing protection checks:
//   - every BGP session is established;
//   - every border router accepts at least one prefix from each customer session;
//   - customer routes and our aggregates reach every upstream and peer;
//   - customers receive every upstream and peer route, plus the default if one is learned;
//   - customers reach every upstream and peer host (data plane);
//   - valley-free: routes learned from an upstream or peer (including the default)
//     are never announced to another upstream or peer;
//   - infrastructure subnets and loopbacks never leave the AS (no upstream, peer
//     or customer learns them over BGP).
func Compile(t Topology) []planner.PlannedCheck {
	hold := t.HoldSeconds
	if hold <= 0 {
		hold = 20
	}
	var out []planner.PlannedCheck
	seen := map[string]bool{}
	add := func(id, desc string, c schema.CheckSpec) {
		if seen[id] {
			return
		}
		seen[id] = true
		c.Name = "policy: " + desc
		out = append(out, planner.PlannedCheck{
			ID:          "policy-" + id,
			Kind:        schema.KindProtection,
			Description: desc,
			Rationale:   "standing policy compiled from neighbor roles (valley-free export); applies to every change",
			Check:       &c,
		})
	}
	no := false

	var customers, external []Neighbor
	var customerPrefixes []string
	defaultFrom := false
	defaultSources := map[string]bool{}
	for _, n := range t.Neighbors {
		switch n.Role {
		case RoleCustomer:
			customers = append(customers, n)
			customerPrefixes = append(customerPrefixes, n.Prefixes...)
		case RoleUpstream, RolePeer:
			external = append(external, n)
			if n.Default {
				defaultFrom = true
				defaultSources[n.Name] = true
			}
		}
	}

	for _, n := range t.Neighbors {
		add(fmt.Sprintf("session-%s-%s", n.Router, n.Name), fmt.Sprintf("%s session to %s (%s) established", n.Router, n.Name, n.Role),
			schema.CheckSpec{Type: "bgp_session", Node: n.Router, Neighbor: n.Address})
	}
	for _, n := range t.Neighbors {
		if n.Role != RoleCustomer || len(n.Prefixes) == 0 {
			continue
		}
		min := 1
		add(fmt.Sprintf("accept-%s-%s", n.Router, n.Name), fmt.Sprintf("%s accepts prefixes from %s (customer)", n.Router, n.Name),
			schema.CheckSpec{Type: "bgp_prefixes", Node: n.Router, Neighbor: n.Address, AFI: "ipv4-unicast", Min: &min})
	}

	ours := append(append([]string{}, customerPrefixes...), t.Aggregates...)
	seenPrefixes := map[string]bool{}
	unique := ours[:0]
	for _, p := range ours {
		if seenPrefixes[p] {
			continue
		}
		seenPrefixes[p] = true
		unique = append(unique, p)
	}
	ours = unique
	for _, x := range external {
		for _, p := range ours {
			add(fmt.Sprintf("export-%s-%s", x.Name, slug(p)), fmt.Sprintf("%s receives our %s", x.Name, p),
				schema.CheckSpec{Type: "route", Node: x.Name, Prefix: p, Protocol: "bgp"})
		}
	}

	for _, c := range customers {
		for _, x := range external {
			for _, p := range x.Prefixes {
				add(fmt.Sprintf("customer-%s-%s-%s", c.Name, x.Name, slug(p)), fmt.Sprintf("%s receives %s route %s", c.Name, x.Role, p),
					schema.CheckSpec{Type: "route", Node: c.Name, Prefix: p, Protocol: "bgp"})
			}
		}
		if defaultFrom {
			// Received, not necessarily active: a lab management default may outrank it.
			add(fmt.Sprintf("customer-%s-default", c.Name), fmt.Sprintf("%s receives the default route", c.Name),
				schema.CheckSpec{Type: "route", Node: c.Name, Prefix: "0.0.0.0/0", Protocol: "bgp", Active: &no})
		}
		if c.Host == "" {
			continue
		}
		for _, x := range external {
			if x.Host == "" {
				continue
			}
			add(fmt.Sprintf("reach-%s-%s", c.Name, x.Name), fmt.Sprintf("%s reaches %s host %s", c.Name, x.Name, x.Host),
				schema.CheckSpec{Type: "ping", Node: c.Name, Source: c.Host, Target: x.Host})
		}
	}

	for _, x := range external {
		for _, other := range external {
			if other.Name == x.Name {
				continue
			}
			for _, p := range other.Prefixes {
				add(fmt.Sprintf("no-transit-%s-%s-%s", x.Name, other.Name, slug(p)), fmt.Sprintf("%s does not receive %s route %s (no transit)", x.Name, other.Role, p),
					schema.CheckSpec{Type: "route", Node: x.Name, Prefix: p, Protocol: "bgp", Present: &no, Hold: hold})
			}
		}
		// The default is transit too: it must not reach any external neighbor other
		// than the ones that send it to us.
		if defaultFrom && !defaultSources[x.Name] {
			add(fmt.Sprintf("no-default-%s", x.Name), fmt.Sprintf("%s does not receive a default route from us", x.Name),
				schema.CheckSpec{Type: "route", Node: x.Name, Prefix: "0.0.0.0/0", Protocol: "bgp", Present: &no, Hold: hold})
		}
		for _, p := range t.Infra {
			add(fmt.Sprintf("no-infra-%s-%s", x.Name, slug(p)), fmt.Sprintf("%s does not receive infrastructure prefix %s", x.Name, p),
				schema.CheckSpec{Type: "route", Node: x.Name, Prefix: p, Protocol: "bgp", Present: &no, Hold: hold})
		}
	}
	// Customers are outside the AS too: infrastructure must not reach them over BGP
	// (their directly connected link subnet stays connected, never BGP-learned).
	for _, c := range customers {
		for _, p := range t.Infra {
			add(fmt.Sprintf("no-infra-%s-%s", c.Name, slug(p)), fmt.Sprintf("%s does not receive infrastructure prefix %s", c.Name, p),
				schema.CheckSpec{Type: "route", Node: c.Name, Prefix: p, Protocol: "bgp", Present: &no, Hold: hold})
		}
	}
	return out
}

func slug(prefix string) string {
	r := strings.NewReplacer(".", "-", "/", "-", ":", "-")
	return r.Replace(prefix)
}
