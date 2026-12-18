// Package frrconf parses FRR (FRRouting) daemon configuration text into a
// small structural model: the router's hostname and BGP ASN, its BGP neighbors
// (with peer-group inheritance), network and aggregate-address statements,
// redistributes, ip prefix-lists, route-maps, interface addresses and static
// routes. It is a pure, tolerant parser: unknown syntax is ignored, never an
// error, and nothing here knows any router name, address or ASN — every value
// is read from the configuration text itself.
package frrconf

import (
	"net/netip"
	"sort"
	"strconv"
	"strings"
)

// Network is one BGP "network" statement.
type Network struct {
	Prefix   netip.Prefix
	RouteMap string // non-empty when "network P route-map RM"; the map may deny it
}

// Neighbor is one BGP neighbor, keyed by its address or, for peer-group
// definitions, by the peer-group name.
type Neighbor struct {
	Key           string
	IsPeerGroup   bool
	RemoteAS      int
	PeerGroup     string // peer-group this neighbor is assigned to
	RouteMapIn    string
	RouteMapOut   string
	PrefixListIn  string
	PrefixListOut string
	Description   string
}

// PrefixEntry is one "ip prefix-list" line.
type PrefixEntry struct {
	Seq    int
	Deny   bool
	Prefix netip.Prefix
	Ge     int // 0 = unset (defaults to the base prefix length)
	Le     int // 0 = unset (defaults to the base prefix length)
}

// PrefixList is a named prefix-list with entries sorted by sequence number.
type PrefixList struct {
	Entries []PrefixEntry
}

// RouteMapEntry is one route-map clause.
type RouteMapEntry struct {
	Seq              int
	Deny             bool
	MatchPrefixLists []string
	HasOtherMatch    bool // a match clause this parser cannot evaluate (community, ACL, ...)
}

// RouteMap is a named route-map with entries sorted by sequence number.
type RouteMap struct {
	Entries []RouteMapEntry
}

// Interface is one configured interface and its addresses.
type Interface struct {
	Name      string
	Addresses []netip.Prefix
}

// Config is a parsed FRR configuration file.
type Config struct {
	Hostname      string
	ASN           int // local AS from "router bgp <asn>"; 0 if absent
	Neighbors     map[string]*Neighbor
	Networks      []Network
	Aggregates    []netip.Prefix
	Redistributes []string
	PrefixLists   map[string]*PrefixList
	RouteMaps     map[string]*RouteMap
	Interfaces    []Interface
	StaticRoutes  []netip.Prefix
}

// IsRouterConfig reports whether the parsed text looks like an FRR router
// configuration (has a hostname or a BGP section) rather than a supporting
// file (vtysh.conf, daemons, ...).
func (c Config) IsRouterConfig() bool {
	return c.Hostname != "" || c.ASN != 0
}

// Parse reads FRR configuration text. It never fails: anything it does not
// understand is skipped, so partial or unusual files still yield the parts
// that are understood.
func Parse(text string) Config {
	c := Config{
		Neighbors:   map[string]*Neighbor{},
		PrefixLists: map[string]*PrefixList{},
		RouteMaps:   map[string]*RouteMap{},
	}
	getNeighbor := func(key string) *Neighbor {
		if n, ok := c.Neighbors[key]; ok {
			return n
		}
		n := &Neighbor{Key: key}
		c.Neighbors[key] = n
		return n
	}

	section := "" // "bgp", "router" (non-BGP), "interface", "routemap"
	ifaceIdx := -1
	curRouteMap := ""
	curRouteMapSeq := 0

	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || trimmed == "!" {
			continue
		}
		f := strings.Fields(trimmed)
		if len(f) == 0 {
			continue
		}
		if line[0] != ' ' && line[0] != '\t' {
			// Top-level line: starts or ends a section.
			switch {
			case f[0] == "hostname" && len(f) >= 2:
				c.Hostname = f[1]
				section = ""
			case f[0] == "router" && len(f) >= 2:
				if f[1] == "bgp" {
					section = "bgp"
					if len(f) >= 3 {
						if asn, err := strconv.Atoi(f[2]); err == nil {
							c.ASN = asn
						}
					}
				} else {
					section = "router"
				}
			case f[0] == "interface" && len(f) >= 2:
				section = "interface"
				c.Interfaces = append(c.Interfaces, Interface{Name: f[1]})
				ifaceIdx = len(c.Interfaces) - 1
			case f[0] == "route-map" && len(f) >= 4:
				section = "routemap"
				curRouteMap = f[1]
				curRouteMapSeq = 0
				if seq, err := strconv.Atoi(f[3]); err == nil {
					curRouteMapSeq = seq
				}
				c.mergeRouteMapEntry(f[1], parseRouteMapHeader(f))
			case f[0] == "ip" && len(f) >= 2 && f[1] == "prefix-list":
				c.parsePrefixListLine(f)
				section = ""
			case f[0] == "ip" && len(f) >= 2 && f[1] == "route" && len(f) >= 3:
				if p, err := netip.ParsePrefix(f[2]); err == nil {
					c.StaticRoutes = append(c.StaticRoutes, p.Masked())
				}
				section = ""
			default:
				section = ""
			}
			continue
		}

		// Indented line: belongs to the current section.
		negate := false
		if f[0] == "no" && len(f) >= 2 {
			negate = true
			f = f[1:]
		}
		switch section {
		case "bgp":
			c.parseBGPLine(f, negate, getNeighbor)
		case "interface":
			if ifaceIdx >= 0 && len(f) >= 3 && f[0] == "ip" && f[1] == "address" && !negate {
				if p, err := netip.ParsePrefix(f[2]); err == nil {
					c.Interfaces[ifaceIdx].Addresses = append(c.Interfaces[ifaceIdx].Addresses, p)
				}
			}
		case "routemap":
			c.parseRouteMapBodyLine(curRouteMap, curRouteMapSeq, f)
		}
	}

	for _, pl := range c.PrefixLists {
		sort.SliceStable(pl.Entries, func(i, j int) bool { return pl.Entries[i].Seq < pl.Entries[j].Seq })
	}
	for _, rm := range c.RouteMaps {
		sort.SliceStable(rm.Entries, func(i, j int) bool { return rm.Entries[i].Seq < rm.Entries[j].Seq })
	}
	return c
}

func parseRouteMapHeader(f []string) RouteMapEntry {
	e := RouteMapEntry{Seq: 0}
	if len(f) >= 4 {
		if seq, err := strconv.Atoi(f[3]); err == nil {
			e.Seq = seq
		}
	}
	if len(f) >= 3 && f[2] == "deny" {
		e.Deny = true
	}
	return e
}

// mergeRouteMapEntry adds a clause, merging into an existing clause with the
// same sequence number the way FRR merges re-entered route-map lines.
func (c *Config) mergeRouteMapEntry(name string, e RouteMapEntry) {
	rm := c.RouteMaps[name]
	if rm == nil {
		rm = &RouteMap{}
		c.RouteMaps[name] = rm
	}
	for i := range rm.Entries {
		if rm.Entries[i].Seq == e.Seq {
			if e.Deny {
				rm.Entries[i].Deny = true
			}
			rm.Entries[i].MatchPrefixLists = appendUnique(rm.Entries[i].MatchPrefixLists, e.MatchPrefixLists...)
			rm.Entries[i].HasOtherMatch = rm.Entries[i].HasOtherMatch || e.HasOtherMatch
			return
		}
	}
	rm.Entries = append(rm.Entries, e)
}

func (c *Config) parseRouteMapBodyLine(name string, seq int, f []string) {
	if len(f) < 2 || f[0] != "match" {
		return // set clauses and others do not change prefix matching
	}
	e := RouteMapEntry{Seq: seq, HasOtherMatch: true}
	if f[1] == "ip" && len(f) >= 5 && f[2] == "address" && f[3] == "prefix-list" {
		e = RouteMapEntry{Seq: seq, MatchPrefixLists: appendUnique(nil, f[4:]...)}
	}
	c.mergeRouteMapEntry(name, e)
}

func (c *Config) parsePrefixListLine(f []string) {
	// ip prefix-list NAME [seq N] permit|deny PREFIX [ge X] [le Y]
	if len(f) < 4 {
		return
	}
	name := f[2]
	i := 3
	seq := 0
	if f[i] == "seq" {
		if i+1 < len(f) {
			seq, _ = strconv.Atoi(f[i+1])
		}
		i += 2
	}
	if i >= len(f) {
		return
	}
	e := PrefixEntry{}
	switch f[i] {
	case "permit":
	case "deny":
		e.Deny = true
	default:
		return // description and other non-matching lines
	}
	i++
	if i >= len(f) {
		return
	}
	p, err := netip.ParsePrefix(f[i])
	if err != nil {
		return
	}
	e.Prefix = p.Masked()
	e.Seq = seq
	i++
	for i+1 < len(f) {
		switch f[i] {
		case "ge":
			e.Ge, _ = strconv.Atoi(f[i+1])
			i += 2
		case "le":
			e.Le, _ = strconv.Atoi(f[i+1])
			i += 2
		default:
			i++
		}
	}
	pl := c.PrefixLists[name]
	if pl == nil {
		pl = &PrefixList{}
		c.PrefixLists[name] = pl
	}
	for j := range pl.Entries {
		if pl.Entries[j].Seq == e.Seq && e.Seq != 0 {
			pl.Entries[j] = e
			return
		}
	}
	if e.Seq == 0 {
		e.Seq = len(pl.Entries) * 10
	}
	pl.Entries = append(pl.Entries, e)
}

func (c *Config) parseBGPLine(f []string, negate bool, getNeighbor func(string) *Neighbor) {
	if len(f) < 2 {
		return
	}
	switch f[0] {
	case "address-family", "exit-address-family", "exit":
		return
	case "network":
		p, err := netip.ParsePrefix(f[1])
		if err != nil {
			return
		}
		if negate {
			c.removeNetwork(p)
			return
		}
		if len(f) >= 3 && f[2] == "backdoor" {
			return
		}
		rm := ""
		if len(f) >= 4 && f[2] == "route-map" {
			rm = f[3]
		}
		c.removeNetwork(p) // a re-entered network line replaces the previous one
		c.Networks = append(c.Networks, Network{Prefix: p.Masked(), RouteMap: rm})
	case "aggregate-address":
		p, err := netip.ParsePrefix(f[1])
		if err != nil {
			return
		}
		p = p.Masked()
		if negate {
			c.Aggregates = removePrefix(c.Aggregates, p)
			return
		}
		if !containsPrefix(c.Aggregates, p) {
			c.Aggregates = append(c.Aggregates, p)
		}
	case "redistribute":
		proto := f[1]
		if negate {
			c.Redistributes = removeString(c.Redistributes, proto)
			return
		}
		if !containsString(c.Redistributes, proto) {
			c.Redistributes = append(c.Redistributes, proto)
		}
	case "neighbor":
		c.parseNeighborLine(f, negate, getNeighbor)
	}
}

func (c Config) parseNeighborLine(f []string, negate bool, getNeighbor func(string) *Neighbor) {
	// neighbor KEY <subcommand> [args...]
	if len(f) < 3 {
		return
	}
	n := getNeighbor(f[1])
	switch {
	case f[2] == "remote-as" && len(f) >= 4:
		if asn, err := strconv.Atoi(f[3]); err == nil {
			n.RemoteAS = asn
		}
	case f[2] == "peer-group" && len(f) == 3:
		n.IsPeerGroup = !negate
	case f[2] == "peer-group" && len(f) >= 4:
		if negate {
			n.PeerGroup = ""
		} else {
			n.PeerGroup = f[3]
		}
	case f[2] == "route-map" && len(f) >= 5 && f[4] == "in":
		if negate && n.RouteMapIn == f[3] {
			n.RouteMapIn = ""
		} else if !negate {
			n.RouteMapIn = f[3]
		}
	case f[2] == "route-map" && len(f) >= 5 && f[4] == "out":
		if negate && n.RouteMapOut == f[3] {
			n.RouteMapOut = ""
		} else if !negate {
			n.RouteMapOut = f[3]
		}
	case f[2] == "prefix-list" && len(f) >= 5 && f[4] == "in":
		if negate && n.PrefixListIn == f[3] {
			n.PrefixListIn = ""
		} else if !negate {
			n.PrefixListIn = f[3]
		}
	case f[2] == "prefix-list" && len(f) >= 5 && f[4] == "out":
		if negate && n.PrefixListOut == f[3] {
			n.PrefixListOut = ""
		} else if !negate {
			n.PrefixListOut = f[3]
		}
	case f[2] == "description" && len(f) >= 4:
		n.Description = strings.Join(f[3:], " ")
	}
}

func (c *Config) removeNetwork(p netip.Prefix) {
	out := c.Networks[:0]
	for _, n := range c.Networks {
		if n.Prefix != p.Masked() {
			out = append(out, n)
		}
	}
	c.Networks = out
}

// OriginatedPrefixes lists the prefixes this router injects into BGP on its
// own: plain network statements (a route-mapped network may be denied by its
// map, so it is not counted), aggregate-address aggregates, and connected or
// static prefixes while the matching redistribute is configured.
func (c Config) OriginatedPrefixes() []netip.Prefix {
	red := map[string]bool{}
	for _, p := range c.Redistributes {
		red[p] = true
	}
	var out []netip.Prefix
	seen := map[netip.Prefix]bool{}
	add := func(p netip.Prefix) {
		p = p.Masked()
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, n := range c.Networks {
		if n.RouteMap == "" {
			add(n.Prefix)
		}
	}
	for _, a := range c.Aggregates {
		add(a)
	}
	if red["connected"] {
		for _, ifc := range c.Interfaces {
			for _, a := range ifc.Addresses {
				add(a)
			}
		}
	}
	if red["static"] {
		for _, s := range c.StaticRoutes {
			add(s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Addr().Less(out[j].Addr()) })
	return out
}

// Originates reports whether the router originates exactly this prefix.
func (c Config) Originates(p netip.Prefix) bool {
	for _, q := range c.OriginatedPrefixes() {
		if q == p.Masked() {
			return true
		}
	}
	return false
}

// ExternalNeighbors lists the BGP neighbors in a different AS than this
// router's own AS (peer-group definitions and same-AS neighbors excluded).
func (c Config) ExternalNeighbors() []Neighbor {
	var out []Neighbor
	for _, n := range c.Neighbors {
		if n.IsPeerGroup {
			continue
		}
		if c.ASN != 0 && n.RemoteAS == c.ASN {
			continue
		}
		out = append(out, *n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// LocalAddressFor returns this router's interface address on the link that
// contains remote (a neighbor's address), i.e. the address the neighbor peers
// with.
func (c Config) LocalAddressFor(remote netip.Addr) (netip.Prefix, bool) {
	for _, ifc := range c.Interfaces {
		for _, a := range ifc.Addresses {
			if a.Masked().Contains(remote) {
				return a, true
			}
		}
	}
	return netip.Prefix{}, false
}

// SessionInboundFilter reports the inbound filter applied on this router's
// BGP session with the neighbor at addr, resolving peer-group inheritance.
// found is false when no such neighbor session is configured.
func (c Config) SessionInboundFilter(addr string) (routeMap, prefixList string, found bool) {
	n := c.Neighbors[addr]
	if n == nil || n.IsPeerGroup {
		return "", "", false
	}
	routeMap, prefixList = n.RouteMapIn, n.PrefixListIn
	if routeMap == "" && prefixList == "" && n.PeerGroup != "" {
		if pg := c.Neighbors[n.PeerGroup]; pg != nil {
			routeMap, prefixList = pg.RouteMapIn, pg.PrefixListIn
		}
	}
	return routeMap, prefixList, true
}

// PrefixListMatch reports whether prefix p is matched by the named
// prefix-list, and whether the matching entry permits it. An unmatched prefix
// is implicitly denied by the list.
func (c Config) PrefixListMatch(name string, p netip.Prefix) (matched, permitted bool) {
	pl := c.PrefixLists[name]
	if pl == nil {
		return false, false
	}
	for _, e := range pl.Entries {
		if e.Matches(p) {
			return true, !e.Deny
		}
	}
	return false, false
}

// Matches reports whether prefix p falls under prefix-list entry e, applying
// FRR ge/le semantics: with neither bound set the entry matches the base
// prefix exactly; with only le set the lower bound is the base length; with
// ge set the upper bound defaults to the address family's maximum length.
func (e PrefixEntry) Matches(p netip.Prefix) bool {
	base := e.Prefix.Masked()
	maxBits := 32
	if !base.Addr().Is4() {
		maxBits = 128
	}
	ge, le := base.Bits(), base.Bits()
	if e.Le > 0 {
		le = e.Le
	}
	if e.Ge > 0 {
		ge = e.Ge
		if e.Le <= 0 {
			le = maxBits
		}
	}
	return base.Contains(p.Addr()) && p.Bits() >= ge && p.Bits() <= le
}

// RouteMapAction classifies what a route-map does with a given prefix.
type RouteMapAction int

const (
	// RouteMapNoMatch: no clause matches; FRR implicitly denies.
	RouteMapNoMatch RouteMapAction = iota
	// RouteMapDeny: a matching clause denies the prefix.
	RouteMapDeny
	// RouteMapPermitExplicit: a clause permits the prefix via a prefix-list match.
	RouteMapPermitExplicit
	// RouteMapPermitAll: a clause with no match condition permits everything.
	RouteMapPermitAll
	// RouteMapUnverifiable: a match clause this parser cannot evaluate decides.
	RouteMapUnverifiable
)

// RouteMapActionFor evaluates the named route-map against prefix p, walking
// clauses in sequence order with FRR first-match semantics.
func (c Config) RouteMapActionFor(name string, p netip.Prefix) RouteMapAction {
	rm := c.RouteMaps[name]
	if rm == nil {
		return RouteMapNoMatch
	}
	for _, e := range rm.Entries {
		if len(e.MatchPrefixLists) == 0 {
			if e.HasOtherMatch {
				return RouteMapUnverifiable
			}
			if e.Deny {
				return RouteMapDeny
			}
			return RouteMapPermitAll
		}
		if e.HasOtherMatch {
			return RouteMapUnverifiable
		}
		for _, plName := range e.MatchPrefixLists {
			// A match clause is satisfied only when the prefix-list permits p.
			if matched, permitted := c.PrefixListMatch(plName, p); matched && permitted {
				if e.Deny {
					return RouteMapDeny
				}
				return RouteMapPermitExplicit
			}
		}
	}
	return RouteMapNoMatch
}

func appendUnique(dst []string, src ...string) []string {
	for _, s := range src {
		if !containsString(dst, s) {
			dst = append(dst, s)
		}
	}
	return dst
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func removeString(list []string, s string) []string {
	var out []string
	for _, x := range list {
		if x != s {
			out = append(out, x)
		}
	}
	return out
}

func containsPrefix(list []netip.Prefix, p netip.Prefix) bool {
	for _, x := range list {
		if x == p {
			return true
		}
	}
	return false
}

func removePrefix(list []netip.Prefix, p netip.Prefix) []netip.Prefix {
	var out []netip.Prefix
	for _, x := range list {
		if x != p {
			out = append(out, x)
		}
	}
	return out
}
