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
	Prefix        netip.Prefix
	RouteMap      string // non-empty when "network P route-map RM"; the map may deny it
	AddressFamily string // "ipv4" (the default) or "ipv6"
}

// Neighbor is one BGP neighbor, keyed by its address or, for peer-group
// definitions, by the peer-group name.
type Neighbor struct {
	Key                string
	IsPeerGroup        bool
	RemoteAS           int
	RemoteASExternal   bool   // "remote-as external": eBGP without a numeric ASN
	RemoteASInternal   bool   // "remote-as internal": iBGP without a numeric ASN
	PeerGroup          string // peer-group this neighbor is assigned to
	RouteMapIn         string
	RouteMapOut        string
	PrefixListIn       string
	PrefixListOut      string
	DistributeListIn   string
	DistributeListOut  string
	RouteMapIn6        string
	RouteMapOut6       string
	PrefixListIn6      string
	PrefixListOut6     string
	DistributeListIn6  string
	DistributeListOut6 string
	Description        string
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

// AccessListEntry is one standard access-list rule. Address and Wildcard
// retain Cisco/FRR wildcard semantics; Any matches every address.
type AccessListEntry struct {
	Seq      int
	Deny     bool
	Any      bool
	Address  netip.Addr
	Wildcard netip.Addr
}

// AccessList is a named standard access-list sorted by sequence number.
type AccessList struct {
	Entries []AccessListEntry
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
	AccessLists   map[string]*AccessList
	RouteMaps     map[string]*RouteMap
	Interfaces    []Interface
	StaticRoutes  []netip.Prefix

	redistributeAF map[string]string
	redistributeRM map[string]string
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
		Neighbors:      map[string]*Neighbor{},
		PrefixLists:    map[string]*PrefixList{},
		AccessLists:    map[string]*AccessList{},
		RouteMaps:      map[string]*RouteMap{},
		redistributeAF: map[string]string{},
		redistributeRM: map[string]string{},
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
	curRouteMapSeq := 10
	bgpAF := "ipv4"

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
					bgpAF = "ipv4"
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
			case f[0] == "no" && len(f) >= 2 && f[1] == "route-map":
				c.removeRouteMap(f)
				section = ""
			case f[0] == "access-list" && len(f) >= 4:
				c.parseAccessListLine(f)
				section = ""
			case f[0] == "route-map" && len(f) >= 3:
				section = "routemap"
				curRouteMap = f[1]
				curRouteMapSeq = 10
				if len(f) >= 4 {
					if seq, err := strconv.Atoi(f[3]); err == nil {
						curRouteMapSeq = seq
					}
				}
				c.mergeRouteMapHeader(f[1], parseRouteMapHeader(f))
			case (f[0] == "ip" || f[0] == "ipv6") && len(f) >= 2 && f[1] == "prefix-list":
				c.parsePrefixListLine(f)
				section = ""
			case (f[0] == "ip" || f[0] == "ipv6") && len(f) >= 2 && f[1] == "route" && len(f) >= 3:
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
			bgpAF = c.parseBGPLine(f, negate, getNeighbor, bgpAF)
		case "interface":
			if ifaceIdx >= 0 && len(f) >= 3 && (f[0] == "ip" || f[0] == "ipv6") && f[1] == "address" && !negate {
				if p, err := netip.ParsePrefix(f[2]); err == nil {
					c.Interfaces[ifaceIdx].Addresses = append(c.Interfaces[ifaceIdx].Addresses, p)
				}
			}
		case "routemap":
			c.parseRouteMapBodyLine(curRouteMap, curRouteMapSeq, f, negate)
		}
	}

	for _, pl := range c.PrefixLists {
		sort.SliceStable(pl.Entries, func(i, j int) bool { return pl.Entries[i].Seq < pl.Entries[j].Seq })
	}
	for _, acl := range c.AccessLists {
		sort.SliceStable(acl.Entries, func(i, j int) bool { return acl.Entries[i].Seq < acl.Entries[j].Seq })
	}
	for _, rm := range c.RouteMaps {
		sort.SliceStable(rm.Entries, func(i, j int) bool { return rm.Entries[i].Seq < rm.Entries[j].Seq })
	}
	return c
}

func parseRouteMapHeader(f []string) RouteMapEntry {
	e := RouteMapEntry{Seq: 10}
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

func (c *Config) mergeRouteMapHeader(name string, e RouteMapEntry) {
	c.mergeRouteMapEntry(name, e)
	for i := range c.RouteMaps[name].Entries {
		if c.RouteMaps[name].Entries[i].Seq == e.Seq {
			c.RouteMaps[name].Entries[i].Deny = e.Deny
			return
		}
	}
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

func (c *Config) removeRouteMap(f []string) {
	// no route-map NAME [permit|deny [SEQ]]
	if len(f) < 3 {
		return
	}
	name := f[2]
	if len(f) == 3 {
		delete(c.RouteMaps, name)
		return
	}
	seq := 10
	if len(f) >= 5 {
		if parsed, err := strconv.Atoi(f[4]); err == nil {
			seq = parsed
		}
	}
	rm := c.RouteMaps[name]
	if rm == nil {
		return
	}
	entries := rm.Entries[:0]
	for _, e := range rm.Entries {
		if e.Seq != seq {
			entries = append(entries, e)
		}
	}
	rm.Entries = entries
	if len(rm.Entries) == 0 {
		delete(c.RouteMaps, name)
	}
}

func (c *Config) parseRouteMapBodyLine(name string, seq int, f []string, negate bool) {
	if len(f) < 2 || f[0] != "match" {
		return // set clauses and others do not change prefix matching
	}
	prefixListMatch := (f[1] == "ip" || f[1] == "ipv6") && len(f) >= 4 && f[2] == "address" && f[3] == "prefix-list"
	if negate {
		rm := c.RouteMaps[name]
		if rm == nil {
			return
		}
		for i := range rm.Entries {
			if rm.Entries[i].Seq != seq {
				continue
			}
			if prefixListMatch {
				if len(f) == 4 {
					rm.Entries[i].MatchPrefixLists = nil
				} else {
					for _, list := range f[4:] {
						rm.Entries[i].MatchPrefixLists = removeString(rm.Entries[i].MatchPrefixLists, list)
					}
				}
			} else {
				rm.Entries[i].HasOtherMatch = false
			}
		}
		return
	}
	e := RouteMapEntry{Seq: seq, HasOtherMatch: true}
	if prefixListMatch && len(f) >= 5 {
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
	explicitSeq := seq != 0 || (len(f) >= 5 && f[3] == "seq" && f[4] == "0")
	if explicitSeq {
		for j := range pl.Entries {
			if pl.Entries[j].Seq == e.Seq {
				pl.Entries[j] = e
				return
			}
		}
	} else {
		// FRR starts automatic sequence numbers at 5 and increments by 5.
		e.Seq = 5
		if len(pl.Entries) > 0 {
			e.Seq = pl.Entries[len(pl.Entries)-1].Seq + 5
		}
	}
	pl.Entries = append(pl.Entries, e)
}

func (c *Config) parseAccessListLine(f []string) {
	// access-list NAME [seq N] permit|deny ADDRESS [WILDCARD] | any
	name := f[1]
	i := 2
	seq := 0
	explicitSeq := false
	if i+1 < len(f) && f[i] == "seq" {
		seq, _ = strconv.Atoi(f[i+1])
		explicitSeq = true
		i += 2
	}
	if i >= len(f) || (f[i] != "permit" && f[i] != "deny") {
		return
	}
	e := AccessListEntry{Seq: seq, Deny: f[i] == "deny"}
	i++
	if i >= len(f) {
		return
	}
	if f[i] == "any" {
		e.Any = true
	} else {
		if i+1 < len(f) && f[i] == "host" {
			i++
		}
		if i >= len(f) {
			return
		}
		if p, err := netip.ParsePrefix(f[i]); err == nil {
			e.Address = p.Addr()
			e.Wildcard = wildcardForPrefixLength(p.Bits(), p.Addr().Is6())
		} else {
			addr, err := netip.ParseAddr(f[i])
			if err != nil {
				return
			}
			e.Address = addr
			e.Wildcard = netip.AddrFrom4([4]byte{})
			if addr.Is6() {
				e.Wildcard = netip.AddrFrom16([16]byte{})
			}
			if i+1 < len(f) {
				wildcard, err := netip.ParseAddr(f[i+1])
				if err != nil || wildcard.Is6() != addr.Is6() {
					return
				}
				e.Wildcard = wildcard
			}
		}
	}
	acl := c.AccessLists[name]
	if acl == nil {
		acl = &AccessList{}
		c.AccessLists[name] = acl
	}
	if !explicitSeq {
		e.Seq = 5
		if len(acl.Entries) > 0 {
			e.Seq = acl.Entries[len(acl.Entries)-1].Seq + 5
		}
	} else {
		for j := range acl.Entries {
			if acl.Entries[j].Seq == seq {
				acl.Entries[j] = e
				return
			}
		}
	}
	acl.Entries = append(acl.Entries, e)
}

func wildcardForPrefixLength(bits int, ipv6 bool) netip.Addr {
	if ipv6 {
		var out [16]byte
		for bit := bits; bit < 128; bit++ {
			out[bit/8] |= 1 << (7 - bit%8)
		}
		return netip.AddrFrom16(out)
	}
	var out [4]byte
	for bit := bits; bit < 32; bit++ {
		out[bit/8] |= 1 << (7 - bit%8)
	}
	return netip.AddrFrom4(out)
}

func (c *Config) parseBGPLine(f []string, negate bool, getNeighbor func(string) *Neighbor, af string) string {
	if len(f) == 1 && (f[0] == "exit-address-family" || f[0] == "exit") {
		return "ipv4"
	}
	if len(f) < 2 {
		return af
	}
	switch f[0] {
	case "address-family":
		return f[1]
	case "network":
		p, err := netip.ParsePrefix(f[1])
		if err != nil {
			return af
		}
		if negate {
			c.removeNetwork(p)
			return af
		}
		if len(f) >= 3 && f[2] == "backdoor" {
			return af
		}
		rm := ""
		if len(f) >= 4 && f[2] == "route-map" {
			rm = f[3]
		}
		c.removeNetwork(p) // a re-entered network line replaces the previous one
		c.Networks = append(c.Networks, Network{Prefix: p.Masked(), RouteMap: rm, AddressFamily: af})
	case "aggregate-address":
		p, err := netip.ParsePrefix(f[1])
		if err != nil {
			return af
		}
		p = p.Masked()
		if negate {
			c.Aggregates = removePrefix(c.Aggregates, p)
			return af
		}
		if !containsPrefix(c.Aggregates, p) {
			c.Aggregates = append(c.Aggregates, p)
		}
	case "redistribute":
		proto := f[1]
		key := af + "\x00" + proto
		if negate {
			delete(c.redistributeAF, key)
			delete(c.redistributeRM, key)
			c.Redistributes = removeString(c.Redistributes, proto)
			return af
		}
		if !containsString(c.Redistributes, proto) {
			c.Redistributes = append(c.Redistributes, proto)
		}
		c.redistributeAF[key] = proto
		for i := 2; i+1 < len(f); i++ {
			if f[i] == "route-map" {
				c.redistributeRM[key] = f[i+1]
			}
		}
	case "neighbor":
		c.parseNeighborLine(f, negate, getNeighbor, af)
	}
	return af
}

func (c Config) parseNeighborLine(f []string, negate bool, getNeighbor func(string) *Neighbor, af string) {
	// neighbor KEY <subcommand> [args...]
	if len(f) < 3 {
		return
	}
	n := getNeighbor(f[1])
	switch {
	case f[2] == "remote-as" && len(f) >= 4:
		if negate {
			n.RemoteAS = 0
			n.RemoteASExternal = false
			n.RemoteASInternal = false
		} else {
			n.RemoteAS = 0
			n.RemoteASExternal = f[3] == "external"
			n.RemoteASInternal = f[3] == "internal"
			if asn, err := strconv.Atoi(f[3]); err == nil {
				n.RemoteAS = asn
			}
		}
	case f[2] == "peer-group" && len(f) == 3:
		n.IsPeerGroup = !negate
	case f[2] == "peer-group" && len(f) >= 4:
		if negate {
			n.PeerGroup = ""
		} else {
			n.PeerGroup = f[3]
		}
	case f[2] == "route-map" && len(f) >= 5 && (f[4] == "in" || f[4] == "out"):
		setNeighborFilter(n, af, f[2], f[4], f[3], negate)
	case f[2] == "prefix-list" && len(f) >= 5 && (f[4] == "in" || f[4] == "out"):
		setNeighborFilter(n, af, f[2], f[4], f[3], negate)
	case f[2] == "distribute-list" && len(f) >= 5 && (f[4] == "in" || f[4] == "out"):
		setNeighborFilter(n, af, f[2], f[4], f[3], negate)
	case f[2] == "description" && len(f) >= 4:
		n.Description = strings.Join(f[3:], " ")
	}
}

func setNeighborFilter(n *Neighbor, af, kind, direction, value string, negate bool) {
	field := &n.RouteMapIn
	switch {
	case af == "ipv6" && kind == "route-map" && direction == "in":
		field = &n.RouteMapIn6
	case af == "ipv6" && kind == "route-map":
		field = &n.RouteMapOut6
	case af == "ipv6" && kind == "prefix-list" && direction == "in":
		field = &n.PrefixListIn6
	case af == "ipv6" && kind == "prefix-list":
		field = &n.PrefixListOut6
	case af == "ipv6" && direction == "in":
		field = &n.DistributeListIn6
	case af == "ipv6":
		field = &n.DistributeListOut6
	case kind == "route-map" && direction == "out":
		field = &n.RouteMapOut
	case kind == "prefix-list" && direction == "in":
		field = &n.PrefixListIn
	case kind == "prefix-list":
		field = &n.PrefixListOut
	case kind == "distribute-list" && direction == "in":
		field = &n.DistributeListIn
	case kind == "distribute-list":
		field = &n.DistributeListOut
	}
	if negate {
		if *field == value {
			*field = ""
		}
	} else {
		*field = value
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
// own: network statements permitted by their route-map, aggregate-address
// aggregates (including summary-only), and connected/static prefixes while the
// matching address-family redistribute is configured and permitted.
func (c Config) OriginatedPrefixes() []netip.Prefix {
	return c.originatedPrefixes(true, true)
}

// NonBGPOriginatedPrefixes lists local network/redistributed prefixes whose
// RIB entries are definitely connected or static rather than BGP. A network
// statement alone is insufficient: the prefix may have been learned via BGP.
// Unverifiable route-maps are excluded from this definite view. Unlike an
// aggregate, these make a positive "via bgp" RIB check on the router impossible.
func (c Config) NonBGPOriginatedPrefixes() []netip.Prefix {
	return c.originatedPrefixes(false, false)
}

func (c Config) originatedPrefixes(includeAggregates, includeUnverifiable bool) []netip.Prefix {
	var out []netip.Prefix
	seen := map[netip.Prefix]bool{}
	add := func(p netip.Prefix) {
		p = p.Masked()
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	permitted := func(rm string, p netip.Prefix) bool {
		if rm == "" {
			return true
		}
		action := c.RouteMapActionFor(rm, p)
		return action == RouteMapPermitExplicit || action == RouteMapPermitAll || (includeUnverifiable && action == RouteMapUnverifiable)
	}
	for _, n := range c.Networks {
		if permitted(n.RouteMap, n.Prefix) && (includeAggregates || c.hasNonBGPRIBRoute(n.Prefix)) {
			add(n.Prefix)
		}
	}
	if includeAggregates {
		for _, a := range c.Aggregates {
			add(a)
		}
	}
	redistributes := c.redistributeAF
	if len(redistributes) == 0 {
		// Preserve useful behavior for manually constructed Config values.
		redistributes = map[string]string{}
		for _, proto := range c.Redistributes {
			redistributes["ipv4\x00"+proto] = proto
		}
	}
	for key, proto := range redistributes {
		af := strings.SplitN(key, "\x00", 2)[0]
		forEachRoutablePrefix := func(addPrefix func(netip.Prefix)) {}
		switch proto {
		case "connected":
			forEachRoutablePrefix = func(addPrefix func(netip.Prefix)) {
				for _, ifc := range c.Interfaces {
					for _, a := range ifc.Addresses {
						addPrefix(a)
					}
				}
			}
		case "static":
			forEachRoutablePrefix = func(addPrefix func(netip.Prefix)) {
				for _, p := range c.StaticRoutes {
					addPrefix(p)
				}
			}
		default:
			continue
		}
		forEachRoutablePrefix(func(p netip.Prefix) {
			if (af == "ipv6") == p.Addr().Is6() && permitted(c.redistributeRM[key], p) {
				add(p)
			}
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Addr().Is4() != out[j].Addr().Is4() {
			return out[i].Addr().Is4()
		}
		if out[i].Addr() != out[j].Addr() {
			return out[i].Addr().Less(out[j].Addr())
		}
		return out[i].Bits() < out[j].Bits()
	})
	return out
}

func (c Config) hasNonBGPRIBRoute(p netip.Prefix) bool {
	p = p.Masked()
	if containsPrefix(c.StaticRoutes, p) {
		return true
	}
	for _, ifc := range c.Interfaces {
		for _, address := range ifc.Addresses {
			if address.Masked() == p {
				return true
			}
		}
	}
	return false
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
		remoteAS, external, internal := c.effectiveRemoteAS(n, map[string]bool{})
		if internal || (!external && remoteAS == 0) || (c.ASN != 0 && remoteAS == c.ASN) {
			continue
		}
		copy := *n
		copy.RemoteAS = remoteAS
		copy.RemoteASExternal = external
		copy.RemoteASInternal = internal
		out = append(out, copy)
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

func (c Config) effectiveRemoteAS(n *Neighbor, seen map[string]bool) (asn int, external, internal bool) {
	if n.RemoteAS != 0 || n.RemoteASExternal || n.RemoteASInternal || n.PeerGroup == "" || seen[n.Key] {
		return n.RemoteAS, n.RemoteASExternal, n.RemoteASInternal
	}
	seen[n.Key] = true
	if pg := c.Neighbors[n.PeerGroup]; pg != nil {
		return c.effectiveRemoteAS(pg, seen)
	}
	return 0, false, false
}

// SessionInboundFilter reports the IPv4 inbound filter applied on this router's
// BGP session with the neighbor at addr, resolving peer-group inheritance.
// found is false when no such neighbor session is configured.
func (c Config) SessionInboundFilter(addr string) (routeMap, prefixList string, found bool) {
	return c.sessionFilter(addr, false, true)
}

// SessionInboundFilterForPrefix is SessionInboundFilter for the address family
// of p. IPv4 and IPv6 sessions may intentionally carry different filters.
func (c Config) SessionInboundFilterForPrefix(addr string, p netip.Prefix) (routeMap, prefixList string, found bool) {
	return c.sessionFilter(addr, p.Addr().Is6(), true)
}

// SessionOutboundFilterForPrefix returns the outbound filter for p's family.
func (c Config) SessionOutboundFilterForPrefix(addr string, p netip.Prefix) (routeMap, prefixList string, found bool) {
	return c.sessionFilter(addr, p.Addr().Is6(), false)
}

// SessionDistributeListForPrefix returns the distribute-list for p's family,
// resolving peer-group inheritance. found is false when the session is absent.
func (c Config) SessionDistributeListForPrefix(addr string, p netip.Prefix, inbound bool) (name string, found bool) {
	n := c.Neighbors[addr]
	if n == nil || n.IsPeerGroup {
		return "", false
	}
	name = neighborDistributeList(n, p.Addr().Is6(), inbound)
	if name == "" && n.PeerGroup != "" {
		if pg := c.Neighbors[n.PeerGroup]; pg != nil {
			name = neighborDistributeList(pg, p.Addr().Is6(), inbound)
		}
	}
	return name, true
}

func neighborDistributeList(n *Neighbor, ipv6, inbound bool) string {
	if ipv6 {
		if inbound {
			return n.DistributeListIn6
		}
		return n.DistributeListOut6
	}
	if inbound {
		return n.DistributeListIn
	}
	return n.DistributeListOut
}

func (c Config) sessionFilter(addr string, ipv6, inbound bool) (routeMap, prefixList string, found bool) {
	n := c.Neighbors[addr]
	if n == nil || n.IsPeerGroup {
		return "", "", false
	}
	routeMap, prefixList = neighborFilters(n, ipv6, inbound)
	// A directly configured filter of one kind does not suppress inheritance
	// of the other kind from the peer-group.
	if (routeMap == "" || prefixList == "") && n.PeerGroup != "" {
		if pg := c.Neighbors[n.PeerGroup]; pg != nil {
			pgRM, pgPL := neighborFilters(pg, ipv6, inbound)
			if routeMap == "" {
				routeMap = pgRM
			}
			if prefixList == "" {
				prefixList = pgPL
			}
		}
	}
	return routeMap, prefixList, true
}

func neighborFilters(n *Neighbor, ipv6, inbound bool) (routeMap, prefixList string) {
	if ipv6 {
		if inbound {
			return n.RouteMapIn6, n.PrefixListIn6
		}
		return n.RouteMapOut6, n.PrefixListOut6
	}
	if inbound {
		return n.RouteMapIn, n.PrefixListIn
	}
	return n.RouteMapOut, n.PrefixListOut
}

// AccessListMatch reports whether p's network address matches the named
// standard access-list, and whether the first matching entry permits it.
func (c Config) AccessListMatch(name string, p netip.Prefix) (matched, permitted bool) {
	acl := c.AccessLists[name]
	if acl == nil {
		return false, false
	}
	for _, e := range acl.Entries {
		if e.Any || accessListAddressMatch(e, p.Masked().Addr()) {
			return true, !e.Deny
		}
	}
	return false, false
}

func accessListAddressMatch(e AccessListEntry, addr netip.Addr) bool {
	if !e.Address.IsValid() || !e.Wildcard.IsValid() || addr.Is6() != e.Address.Is6() {
		return false
	}
	if addr.Is4() {
		a, network, wildcard := addr.As4(), e.Address.As4(), e.Wildcard.As4()
		for i := range a {
			if a[i]&^wildcard[i] != network[i]&^wildcard[i] {
				return false
			}
		}
		return true
	}
	a, network, wildcard := addr.As16(), e.Address.As16(), e.Wildcard.As16()
	for i := range a {
		if a[i]&^wildcard[i] != network[i]&^wildcard[i] {
			return false
		}
	}
	return true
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
		prefixListMatched := false
		for _, plName := range e.MatchPrefixLists {
			// A match clause is satisfied only when the prefix-list permits p.
			if matched, permitted := c.PrefixListMatch(plName, p); matched && permitted {
				prefixListMatched = true
				break
			}
		}
		if !prefixListMatched {
			continue // all match conditions are conjunctive: this clause cannot match
		}
		if e.HasOtherMatch {
			return RouteMapUnverifiable
		}
		if e.Deny {
			return RouteMapDeny
		}
		return RouteMapPermitExplicit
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
