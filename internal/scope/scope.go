// Package scope is a deterministic gate over new BGP originations. When a
// change makes a router originate a prefix into BGP that the network never
// originated before, the gate decides — from the configurations and the
// ticket text alone, with zero LLM and zero lab — whether that origination is
// provably inside the network's authorized scope. If it is not, the LLM is
// not allowed to call it a requested desired effect: the change is escalated
// to a human instead.
//
// A new origination of prefix P on router R is in scope when any of:
//
//	(a) the ticket mentions P or a covering supernet literally;
//	(b) P is covered by a prefix R or one of R's AS-mates already originates
//	    or aggregates in the baseline configs (growth inside owned space);
//	(c) every external BGP session of R's AS either filters P inbound on the
//	    remote side (the leak is contained by existing filters, so the normal
//	    checks can watch it) or explicitly permits P inbound through a
//	    prefix-list (the remote provider has already authorized that space).
//
// Nothing in this package knows any router name, address, prefix or ASN: all
// of it is read from the parsed configs and the ticket.
package scope

import (
	"fmt"
	"net/netip"
	"regexp"
	"sort"
	"strings"

	"github.com/gokunguru/changetwin/internal/frrconf"
)

// Finding is one new origination the gate could not prove in scope.
type Finding struct {
	Node   string `json:"node"`
	Prefix string `json:"prefix"`
	Reason string `json:"reason"`
}

var prefixInText = regexp.MustCompile(`([0-9]{1,3}(?:\.[0-9]{1,3}){3}|[0-9A-Fa-f:]*:[0-9A-Fa-f:]+)/[0-9]{1,3}`)

// Evaluate compares the pre-change (baseline) and post-change (candidate)
// per-node FRR configs and returns one Finding per prefix a router newly
// originates into BGP outside the authorized scope. An empty slice means the
// gate does not fire and the change may be trusted to the normal pipeline.
func Evaluate(ticket string, baseline, candidate map[string]frrconf.Config) []Finding {
	ticketPrefixes := prefixesInText(ticket)
	var findings []Finding
	for _, node := range sortedNodes(candidate) {
		cand := candidate[node]
		base := baseline[node]
		baseSet := prefixSet(base.OriginatedPrefixes())
		for _, p := range cand.OriginatedPrefixes() {
			if baseSet[p] {
				continue // not new
			}
			reason, ok := inScope(node, p, ticketPrefixes, baseline, candidate)
			if ok {
				continue
			}
			findings = append(findings, Finding{Node: node, Prefix: p.String(), Reason: reason})
		}
	}
	return findings
}

// inScope applies rules (a)-(c). It returns the human-readable reason the
// origination is out of scope, or ok=true when it is in scope.
func inScope(node string, p netip.Prefix, ticketPrefixes []netip.Prefix, baseline, candidate map[string]frrconf.Config) (string, bool) {
	// (a) The ticket authorizes the exact prefix or a covering supernet.
	for _, q := range ticketPrefixes {
		if covers(q, p) {
			return "", true
		}
	}

	// (b) Growth inside space the router (or its AS) already originates.
	asn := candidate[node].ASN
	if asn == 0 {
		asn = baseline[node].ASN
	}
	var owned []string
	var ownedPrefixes []netip.Prefix
	for _, mate := range sortedNodes(baseline) {
		if mate != node && (asn == 0 || baseline[mate].ASN == 0 || baseline[mate].ASN != asn) {
			continue
		}
		for _, q := range baseline[mate].OriginatedPrefixes() {
			if covers(q, p) {
				return "", true
			}
			owned = append(owned, q.String())
			ownedPrefixes = append(ownedPrefixes, q)
		}
	}
	if containsAggregate(candidate[node], p) && coveredByUnion(p, ownedPrefixes) {
		return "", true
	}
	sort.Strings(owned)
	ownedNote := "none"
	if len(owned) > 0 {
		ownedNote = strings.Join(limit(owned, 4), ", ")
	}

	// (c) The AS's external sessions either contain or explicitly authorize it.
	var leaks []string
	for _, s := range sortedNodes(candidate) {
		sASN := candidate[s].ASN
		if asn != 0 && sASN != 0 && sASN != asn {
			continue // not an AS-mate
		}
		if asn == 0 && s != node {
			continue // local AS unknown: only the node itself can be checked
		}
		for _, nb := range candidate[s].ExternalNeighbors() {
			addr, err := netip.ParseAddr(nb.Key)
			if err == nil && addr.Is6() != p.Addr().Is6() {
				continue // IPv4 prefixes cannot leak over an IPv6 BGP session, or vice versa.
			}
			if detail, leak := sessionLeak(candidate, s, nb, p); leak {
				leaks = append(leaks, detail)
			}
		}
	}
	if len(leaks) == 0 {
		return "", true
	}

	asNote := "its AS"
	if asn != 0 {
		asNote = fmt.Sprintf("AS%d", asn)
	}
	return fmt.Sprintf("%s starts originating %s, which is outside the network's authorized scope: the ticket does not mention this prefix or a covering supernet; it is not covered by any prefix %s or %s already originates in the baseline configs (%s); and it would reach external neighbors without an explicit inbound authorization (%s). Scope gate: deterministically escalated for human review; never auto-approved.",
		node, p, node, asNote, ownedNote, strings.Join(leaks, "; ")), false
}

// sessionLeak decides whether prefix p would leave the AS through the
// external session s↔neighbor nb. It returns a description of the leak path
// when the remote side neither filters nor explicitly authorizes p.
func sessionLeak(candidate map[string]frrconf.Config, s string, nb frrconf.Neighbor, p netip.Prefix) (string, bool) {
	remoteAddr, err := netip.ParseAddr(nb.Key)
	if err != nil {
		return fmt.Sprintf("session %s→%s uses a non-address neighbor key that cannot be verified", s, nb.Key), true
	}
	local, ok := candidate[s].LocalAddressFor(remoteAddr)
	if !ok {
		return fmt.Sprintf("%s's session to %s is not on a shared link subnet, so the remote filter cannot be located", s, nb.Key), true
	}
	// A local outbound filter can contain the route before it reaches the
	// remote session. Explicit permits do not authorize the space by themselves;
	// the remote side still has to contain or authorize it below.
	outRM, outPL, outFound := candidate[s].SessionOutboundFilterForPrefix(nb.Key, p)
	if outFound {
		if outPL != "" {
			if matched, permitted := candidate[s].PrefixListMatch(outPL, p); !matched || !permitted {
				return "", false
			}
		}
		if outRM != "" {
			switch candidate[s].RouteMapActionFor(outRM, p) {
			case frrconf.RouteMapDeny, frrconf.RouteMapNoMatch:
				return "", false
			}
		}
		if outDL, found := candidate[s].SessionDistributeListForPrefix(nb.Key, p, false); found && outDL != "" {
			if matched, permitted := candidate[s].AccessListMatch(outDL, p); !matched || !permitted {
				return "", false
			}
		}
	}
	remoteNode := ""
	for _, m := range sortedNodes(candidate) {
		if m == s {
			continue
		}
		if n := candidate[m].Neighbors[local.Addr().String()]; n != nil && !n.IsPeerGroup {
			remoteNode = m
			break
		}
	}
	session := fmt.Sprintf("%s's session %s↔%s", s, local.Addr(), nb.Key)
	if remoteNode == "" {
		// No neighbor statement on the remote side: the session does not
		// exist, so nothing leaks through it.
		return "", false
	}
	peer := fmt.Sprintf("neighbor %s (AS%d)", remoteNode, nb.RemoteAS)
	rm, pl, found := candidate[remoteNode].SessionInboundFilterForPrefix(local.Addr().String(), p)
	if !found {
		return "", false // session absent on the remote side
	}
	if dl, dlFound := candidate[remoteNode].SessionDistributeListForPrefix(local.Addr().String(), p, true); dlFound && dl != "" {
		// A deny/no-match contains the route; an explicit permit authorizes it,
		// exactly as for the remote prefix-list case.
		return "", false
	}
	if pl != "" {
		// Either the remote prefix-list explicitly permits p (authorized) or
		// it denies / does not match it (the route is filtered: contained).
		return "", false
	}
	if rm == "" {
		return fmt.Sprintf("%s toward %s accepts it without any inbound filter", session, peer), true
	}
	switch candidate[remoteNode].RouteMapActionFor(rm, p) {
	case frrconf.RouteMapDeny, frrconf.RouteMapNoMatch:
		return "", false // contained by the remote inbound filter
	case frrconf.RouteMapPermitExplicit:
		return "", false // explicitly authorized by the remote provider
	case frrconf.RouteMapPermitAll:
		return fmt.Sprintf("%s toward %s accepts it through permit-all route-map %s with no explicit permit for this space", session, peer, rm), true
	default: // RouteMapUnverifiable
		return fmt.Sprintf("%s toward %s applies route-map %s whose match clause cannot be verified deterministically", session, peer, rm), true
	}
}

// covers reports whether supernet q contains p (q equals p or is shorter and
// contains it).
func covers(q, p netip.Prefix) bool {
	return q.Bits() <= p.Bits() && q.Masked().Contains(p.Addr())
}

func containsAggregate(cfg frrconf.Config, p netip.Prefix) bool {
	for _, aggregate := range cfg.Aggregates {
		if aggregate == p {
			return true
		}
	}
	return false
}

// coveredByUnion reports whether existing prefixes cover every address in p.
// It is used only for new aggregate-address statements, never to authorize a
// new network statement or an aggregate with unoriginated holes.
func coveredByUnion(p netip.Prefix, existing []netip.Prefix) bool {
	p = p.Masked()
	end := lastAddress(p)
	components := make([]netip.Prefix, 0, len(existing))
	for _, q := range existing {
		if q.Addr().Is6() == p.Addr().Is6() && covers(p, q) {
			components = append(components, q.Masked())
		}
	}
	sort.Slice(components, func(i, j int) bool { return components[i].Addr().Compare(components[j].Addr()) < 0 })
	cursor := p.Addr()
	for _, q := range components {
		if q.Addr().Compare(cursor) > 0 {
			return false // a gap before the next component
		}
		qEnd := lastAddress(q)
		if qEnd.Compare(cursor) < 0 {
			continue
		}
		if qEnd.Compare(end) >= 0 {
			return true
		}
		cursor = qEnd.Next()
		if !cursor.IsValid() {
			return false
		}
	}
	return false
}

func lastAddress(p netip.Prefix) netip.Addr {
	p = p.Masked()
	if p.Addr().Is4() {
		out := p.Addr().As4()
		for bit := p.Bits(); bit < 32; bit++ {
			out[bit/8] |= 1 << (7 - bit%8)
		}
		return netip.AddrFrom4(out)
	}
	out := p.Addr().As16()
	for bit := p.Bits(); bit < 128; bit++ {
		out[bit/8] |= 1 << (7 - bit%8)
	}
	return netip.AddrFrom16(out)
}

func prefixesInText(text string) []netip.Prefix {
	var out []netip.Prefix
	for _, m := range prefixInText.FindAllString(text, -1) {
		if p, err := netip.ParsePrefix(m); err == nil {
			out = append(out, p.Masked())
		}
	}
	return out
}

func prefixSet(ps []netip.Prefix) map[netip.Prefix]bool {
	out := make(map[netip.Prefix]bool, len(ps))
	for _, p := range ps {
		out[p] = true
	}
	return out
}

func sortedNodes(m map[string]frrconf.Config) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func limit(list []string, n int) []string {
	if len(list) <= n {
		return list
	}
	return append(append([]string{}, list[:n]...), "…")
}
