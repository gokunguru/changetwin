// Package lint rejects candidate checks that can never pass, whatever the change does,
// before any lab run. It is deterministic (zero LLM) and complements the baseline
// filter: the filter keeps a desired_effect check because it FAILS on the baseline,
// but a check that is structurally impossible also fails on the baseline, and would
// then block every change, safe or not. Lint catches the two such shapes seen in
// practice:
//
//   - a bgp_route as_path that does not end with the AS that originates the prefix
//     (the origin AS is always the last AS of a BGP path);
//   - a "via bgp" route check on the router that originates the prefix itself
//     (its RIB holds the static or connected route; the locally originated BGP route
//     is never installed there as a BGP route).
package lint

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/frrconf"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
)

// Origin says which AS (and, when known, which lab node) originates a prefix.
type Origin struct {
	Prefix netip.Prefix
	ASN    int    // origin AS; 0 if unknown
	Node   string // lab node that originates it; empty if several or unknown
}

// NodeConfigs supplies per-node parsed FRR configs (pre-change baseline and
// post-change candidate) so the lint can derive self-origination from the
// configurations themselves, not only from the policy file and the diff.
type NodeConfigs struct {
	Baseline  map[string]frrconf.Config
	Candidate map[string]frrconf.Config
}

// Checks splits items into those that can pass and those rejected with a reason.
// origins usually comes from the standing policy; edits are the change under review
// (lines it adds with "network P" make that node an originator of P).
func Checks(items []planner.PlannedCheck, origins []Origin, edits []corpus.Edit) ([]planner.PlannedCheck, []planner.RejectedItem) {
	return ChecksWithConfigs(items, origins, edits, NodeConfigs{})
}

// ChecksWithConfigs is Checks with per-node FRR configs (baseline and
// candidate). Every network/redistributed prefix a node originates in its
// candidate config is self-originated there (aggregates are excluded because
// their local RIB route is BGP); prefixes originated only on the baseline are
// additionally self-originated for protection checks, which must pass on the
// pre-change baseline.
func ChecksWithConfigs(items []planner.PlannedCheck, origins []Origin, edits []corpus.Edit, cfgs NodeConfigs) ([]planner.PlannedCheck, []planner.RejectedItem) {
	self, selfBaseline := selfOriginated(origins, edits, cfgs)
	var kept []planner.PlannedCheck
	var rejected []planner.RejectedItem
	for _, item := range items {
		protection := item.Kind == schema.KindProtection
		reason := ""
		if item.Check != nil {
			reason = checkError(*item.Check, origins, self, selfBaseline, protection, false)
		}
		if reason == "" && item.Scenario != nil {
			for _, c := range item.Scenario.Checks {
				if reason = checkError(c, origins, self, selfBaseline, protection, injectedBy(item.Scenario.InjectRoutes, c.Prefix)); reason != "" {
					reason = fmt.Sprintf("scenario check %q: %s", c.Name, reason)
					break
				}
			}
		}
		if reason != "" {
			rejected = append(rejected, planner.RejectedItem{Item: item, Reason: "lint: " + reason})
			continue
		}
		kept = append(kept, item)
	}
	return kept, rejected
}

type nodePrefix struct {
	node   string
	prefix netip.Prefix
}

// selfOriginated returns two views: prefixes each node originates after the
// change (any check there can never pass "via bgp"), and prefixes it
// originates only on the pre-change baseline (a protection check asserting
// them "via bgp" can never pass on the baseline, where protection checks must
// hold; a desired-effect check may legitimately pass once the change removes
// the origination, so those are not blocked).
func selfOriginated(origins []Origin, edits []corpus.Edit, cfgs NodeConfigs) (map[nodePrefix]bool, map[nodePrefix]bool) {
	out := map[nodePrefix]bool{}
	for _, o := range origins {
		if o.Node != "" {
			out[nodePrefix{o.Node, o.Prefix.Masked()}] = true
		}
	}
	for _, e := range edits {
		// A network statement the change removes no longer marks an originator.
		added := nonBGPEditNetworks(e.With + "\n" + e.Append)
		for p := range bgpNetworks(e.Replace) {
			if !added[p] {
				delete(out, nodePrefix{e.Node, p})
			}
		}
		for p := range added {
			out[nodePrefix{e.Node, p}] = true
		}
	}
	candidateSet := map[string]map[netip.Prefix]bool{}
	for node, cfg := range cfgs.Candidate {
		if candidateSet[node] == nil {
			candidateSet[node] = map[netip.Prefix]bool{}
		}
		for _, p := range cfg.NonBGPOriginatedPrefixes() {
			out[nodePrefix{node, p}] = true
			candidateSet[node][p] = true
		}
	}
	baselineOnly := map[nodePrefix]bool{}
	for node, cfg := range cfgs.Baseline {
		for _, p := range cfg.NonBGPOriginatedPrefixes() {
			if candidateSet[node][p] {
				continue // still originated after the change
			}
			np := nodePrefix{node, p}
			if !out[np] {
				baselineOnly[np] = true
			}
		}
	}
	return out, baselineOnly
}

// nonBGPEditNetworks intersects added BGP network statements with local static
// or connected routes in the same edit. A bare network statement does not prove
// that the RIB route is non-BGP.
func nonBGPEditNetworks(text string) map[netip.Prefix]bool {
	networks := bgpNetworks(text)
	cfg := frrconf.Parse(text)
	local := map[netip.Prefix]bool{}
	for _, p := range cfg.StaticRoutes {
		local[p.Masked()] = true
	}
	for _, ifc := range cfg.Interfaces {
		for _, p := range ifc.Addresses {
			local[p.Masked()] = true
		}
	}
	for p := range networks {
		if !local[p] {
			delete(networks, p)
		}
	}
	return networks
}

// bgpNetworks returns the prefixes of plain "network P" lines that belong to BGP:
// inside a "router bgp" block, or in a fragment with no router header at all.
// Lines under another router (e.g. OSPF "network P area X"), "network P route-map"
// (which a route-map may deny) and "network P backdoor" are ignored.
func bgpNetworks(text string) map[netip.Prefix]bool {
	out := map[netip.Prefix]bool{}
	inBGP := !strings.Contains(text, "router ")
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(line, "router ") {
			inBGP = strings.HasPrefix(line, "router bgp")
			continue
		}
		if !inBGP {
			continue
		}
		f := strings.Fields(trimmed)
		if len(f) != 2 || f[0] != "network" {
			continue
		}
		if p, err := netip.ParsePrefix(f[1]); err == nil {
			out[p.Masked()] = true
		}
	}
	return out
}

// injectedBy reports whether a scenario's injected routes may include prefix, so a
// check on it carries the scenario's own AS path. The count form generates prefixes
// from a base, so it covers every check of the scenario.
func injectedBy(inj *schema.InjectRoutesSpec, prefix string) bool {
	if inj == nil {
		return false
	}
	if len(inj.Prefixes) == 0 {
		return true
	}
	p, err := netip.ParsePrefix(strings.TrimSpace(prefix))
	if err != nil {
		return true
	}
	for _, raw := range inj.Prefixes {
		if q, err := netip.ParsePrefix(raw); err == nil && q.Overlaps(p) {
			return true
		}
	}
	return false
}

func checkError(c schema.CheckSpec, origins []Origin, self, selfBaseline map[nodePrefix]bool, protection, injected bool) string {
	prefix, err := netip.ParsePrefix(strings.TrimSpace(c.Prefix))
	if err != nil {
		return ""
	}
	prefix = prefix.Masked()
	switch c.Type {
	case "bgp_route":
		// Injected routes carry the scenario's own AS path; leave them alone.
		if injected || strings.TrimSpace(c.ASPath) == "" {
			return ""
		}
		o, ok := originOf(prefix, origins)
		if !ok || o.ASN == 0 || o.Node == c.Node {
			return ""
		}
		if strings.ContainsAny(c.ASPath, "{}()[],") {
			return "" // AS_SET or confederation segments: not a plain sequence
		}
		fields := strings.Fields(c.ASPath)
		if fields[len(fields)-1] != strconv.Itoa(o.ASN) {
			return fmt.Sprintf("as_path %q at %s can never match: %s is originated by AS%d, and the origin AS is always the last AS of the path", c.ASPath, c.Node, prefix, o.ASN)
		}
	case "route":
		if c.Protocol != "bgp" || (c.Present != nil && !*c.Present) || (c.Active != nil && !*c.Active) {
			return ""
		}
		if self[nodePrefix{c.Node, prefix}] {
			return fmt.Sprintf("%s originates %s itself; its RIB holds the static/connected route, never a BGP route, so a 'via bgp' check there can never pass (check a router that learns it)", c.Node, prefix)
		}
		if protection && selfBaseline[nodePrefix{c.Node, prefix}] {
			return fmt.Sprintf("%s originates %s itself on the pre-change baseline; a protection check asserting it 'via bgp' there can never pass on the baseline (check a router that learns it)", c.Node, prefix)
		}
	}
	return ""
}

// originOf returns the origin declared for exactly this prefix. A more specific
// prefix may be originated by someone else, and conflicting declarations (anycast,
// multi-origin) are treated as unknown.
func originOf(prefix netip.Prefix, origins []Origin) (Origin, bool) {
	best, found := Origin{}, false
	for _, o := range origins {
		if o.Prefix.Masked() != prefix {
			continue
		}
		if found && o.ASN != best.ASN {
			return Origin{}, false
		}
		best, found = o, true
	}
	return best, found
}
