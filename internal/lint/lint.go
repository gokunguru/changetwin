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
	"regexp"
	"strconv"
	"strings"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
)

// Origin says which AS (and, when known, which lab node) originates a prefix.
type Origin struct {
	Prefix netip.Prefix
	ASN    int    // origin AS; 0 if unknown
	Node   string // lab node that originates it; empty if several or unknown
}

var networkLine = regexp.MustCompile(`(?m)^\s*network\s+(\S+)`)

// Checks splits items into those that can pass and those rejected with a reason.
// origins usually comes from the standing policy; edits are the change under review
// (lines it adds with "network P" make that node an originator of P).
func Checks(items []planner.PlannedCheck, origins []Origin, edits []corpus.Edit) ([]planner.PlannedCheck, []planner.RejectedItem) {
	self := selfOriginated(origins, edits)
	var kept []planner.PlannedCheck
	var rejected []planner.RejectedItem
	for _, item := range items {
		reason := ""
		if item.Check != nil {
			reason = checkError(*item.Check, origins, self, false)
		}
		if reason == "" && item.Scenario != nil {
			injects := item.Scenario.InjectRoutes != nil
			for _, c := range item.Scenario.Checks {
				if reason = checkError(c, origins, self, injects); reason != "" {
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

func selfOriginated(origins []Origin, edits []corpus.Edit) map[nodePrefix]bool {
	out := map[nodePrefix]bool{}
	for _, o := range origins {
		if o.Node != "" {
			out[nodePrefix{o.Node, o.Prefix.Masked()}] = true
		}
	}
	for _, e := range edits {
		for _, m := range networkLine.FindAllStringSubmatch(e.With+"\n"+e.Append, -1) {
			if p, err := netip.ParsePrefix(m[1]); err == nil {
				out[nodePrefix{e.Node, p.Masked()}] = true
			}
		}
	}
	return out
}

func checkError(c schema.CheckSpec, origins []Origin, self map[nodePrefix]bool, injected bool) string {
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
		fields := strings.Fields(c.ASPath)
		last := strings.Trim(fields[len(fields)-1], "{}()[],")
		if last != strconv.Itoa(o.ASN) {
			return fmt.Sprintf("as_path %q at %s can never match: %s is originated by AS%d, and the origin AS is always the last AS of the path", c.ASPath, c.Node, prefix, o.ASN)
		}
	case "route":
		if c.Protocol != "bgp" || (c.Present != nil && !*c.Present) || (c.Active != nil && !*c.Active) {
			return ""
		}
		if self[nodePrefix{c.Node, prefix}] {
			return fmt.Sprintf("%s originates %s itself; its RIB holds the static/connected route, never a BGP route, so a 'via bgp' check there can never pass (check a router that learns it)", c.Node, prefix)
		}
	}
	return ""
}

// originOf returns the most specific origin covering prefix.
func originOf(prefix netip.Prefix, origins []Origin) (Origin, bool) {
	best, found := Origin{}, false
	for _, o := range origins {
		if o.Prefix.Bits() <= prefix.Bits() && o.Prefix.Contains(prefix.Addr()) {
			if !found || o.Prefix.Bits() > best.Prefix.Bits() {
				best, found = o, true
			}
		}
	}
	return best, found
}
