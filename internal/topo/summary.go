package topo

import (
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Summary builds the compact topology summary from labDir/topology.clab.yml and
// labDir/configs/*.conf.
func Summary(labDir string) (string, error) {
	return SummaryFrom(filepath.Join(labDir, "topology.clab.yml"), filepath.Join(labDir, "configs"))
}

// SummaryFrom builds the summary from an explicit topology file and configs dir.
func SummaryFrom(topologyPath, configsDir string) (string, error) {
	topo, err := ParseTopology(topologyPath)
	if err != nil {
		return "", err
	}
	configs := make(map[string]*nodeConfig, len(topo.Nodes))
	for _, name := range topo.Nodes {
		if !validNodeName(name) {
			return "", fmt.Errorf("invalid topology node name %q", name)
		}
		path := filepath.Join(configsDir, name+".conf")
		info, err := os.Lstat(path)
		if err != nil {
			if os.IsNotExist(err) {
				configs[name] = &nodeConfig{name: name}
				continue
			}
			return "", fmt.Errorf("read config for %s: %w", name, err)
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("config for %s is not a regular file", name)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read config for %s: %w", name, err)
		}
		configs[name] = parseFRR(name, string(data))
	}

	var parts []string

	// Links with endpoint ASNs and interface IPs.
	var linkParts []string
	for _, link := range topo.Links {
		if len(link.Endpoints) < 2 {
			continue
		}
		left := endpointLabel(link.Endpoints[0], configs)
		right := endpointLabel(link.Endpoints[1], configs)
		conn := " -- "
		asnL := endpointASN(link.Endpoints[0], configs)
		asnR := endpointASN(link.Endpoints[1], configs)
		if asnL != 0 && asnL == asnR {
			conn = " ==iBGP== "
		}
		linkParts = append(linkParts, left+conn+right)
	}
	if len(linkParts) > 0 {
		parts = append(parts, strings.Join(linkParts, "; "))
	}

	// Originated routes per node.
	var routeParts []string
	for _, name := range topo.Nodes {
		cfg := configs[name]
		originated := cfg.originatedPrefixes()
		var bits []string
		if len(originated) > 0 {
			bits = append(bits, "originates "+strings.Join(originated, ", "))
		}
		if cfg.defaultOriginate {
			bits = append(bits, "announces a default route")
		}
		for _, sr := range cfg.staticRoutes {
			if sr.blackhole {
				continue
			}
			bits = append(bits, fmt.Sprintf("static route %s via %s", sr.prefix, sr.via))
		}
		if len(bits) > 0 {
			routeParts = append(routeParts, fmt.Sprintf("%s %s", name, strings.Join(bits, " and ")))
		}
	}
	if len(routeParts) > 0 {
		parts = append(parts, "Existing routes: "+strings.Join(routeParts, "; "))
	} else {
		parts = append(parts, "Existing routes: none originated")
	}

	// Infrastructure: link subnets and loopbacks.
	var linkSubnets []string
	seenSubnet := map[string]bool{}
	var loopbacks []string
	for _, name := range topo.Nodes {
		cfg := configs[name]
		for _, iface := range cfg.interfaces {
			p, err := netip.ParsePrefix(iface.ip)
			if err != nil {
				continue
			}
			if iface.name == "lo" || p.Bits() == 32 {
				loopbacks = append(loopbacks, fmt.Sprintf("%s %s", name, iface.ip))
				continue
			}
			subnet := p.Masked().String()
			if !seenSubnet[subnet] {
				seenSubnet[subnet] = true
				linkSubnets = append(linkSubnets, subnet)
			}
		}
	}
	sort.Strings(linkSubnets)
	var infra []string
	if len(linkSubnets) > 0 {
		infra = append(infra, "links "+strings.Join(linkSubnets, ", "))
	}
	if len(loopbacks) > 0 {
		infra = append(infra, "loopbacks "+strings.Join(loopbacks, ", "))
	}
	if len(infra) > 0 {
		parts = append(parts, "Infrastructure: "+strings.Join(infra, "; "))
	}

	// Per-node AS, interfaces, neighbors.
	var nodeParts []string
	for _, name := range topo.Nodes {
		cfg := configs[name]
		bits := []string{name}
		if cfg.asn != 0 {
			bits = append(bits, fmt.Sprintf("AS%d", cfg.asn))
		}
		if len(cfg.interfaces) > 0 {
			var ifs []string
			for _, iface := range cfg.interfaces {
				label := iface.name
				if iface.ip != "" {
					label += " " + iface.ip
				}
				if iface.description != "" {
					label += " (" + iface.description + ")"
				}
				ifs = append(ifs, label)
			}
			bits = append(bits, "interfaces "+strings.Join(ifs, ", "))
		}
		if len(cfg.neighbors) > 0 {
			var ns []string
			for _, n := range cfg.neighbors {
				kind := "eBGP"
				if n.remoteAS != "" && cfg.asn != 0 && n.remoteAS == fmt.Sprintf("%d", cfg.asn) {
					kind = "iBGP"
				}
				label := n.ip
				var details []string
				if n.description != "" {
					details = append(details, n.description)
				}
				if n.remoteAS != "" {
					details = append(details, fmt.Sprintf("%s AS%s", kind, n.remoteAS))
				} else {
					details = append(details, kind)
				}
				if n.routeMapIn != "" {
					details = append(details, "in "+n.routeMapIn)
				}
				if n.routeMapOut != "" {
					details = append(details, "out "+n.routeMapOut)
				}
				if n.maxPrefix != "" {
					details = append(details, "max-prefix "+n.maxPrefix)
				}
				if n.defaultOriginate {
					details = append(details, "default-originate")
				}
				ns = append(ns, fmt.Sprintf("%s (%s)", label, strings.Join(details, ", ")))
			}
			bits = append(bits, "neighbors "+strings.Join(ns, "; "))
		}
		if len(cfg.aggregates) > 0 {
			bits = append(bits, "aggregates "+strings.Join(cfg.aggregates, ", "))
		}
		if len(cfg.redistribute) > 0 {
			bits = append(bits, "redistributes "+strings.Join(cfg.redistribute, ", "))
		}
		nodeParts = append(nodeParts, strings.Join(bits, ": "))
	}
	if len(nodeParts) > 0 {
		parts = append(parts, "Nodes: "+strings.Join(nodeParts, " | "))
	}

	// Policy: route-maps applied per neighbor, with their entries.
	var policyParts []string
	communitySeen := map[string]bool{}
	for _, name := range topo.Nodes {
		cfg := configs[name]
		for _, n := range cfg.neighbors {
			if n.routeMapIn != "" {
				policyParts = append(policyParts, fmt.Sprintf("%s neighbor %s in route-map %s (%s)",
					name, n.ip, n.routeMapIn, cfg.describeRouteMap(n.routeMapIn, communitySeen)))
			}
			if n.routeMapOut != "" {
				policyParts = append(policyParts, fmt.Sprintf("%s neighbor %s out route-map %s (%s)",
					name, n.ip, n.routeMapOut, cfg.describeRouteMap(n.routeMapOut, communitySeen)))
			}
		}
	}
	if len(policyParts) > 0 {
		parts = append(parts, "Policy: "+strings.Join(policyParts, "; "))
	} else {
		parts = append(parts, "Policy: no neighbor route-maps configured")
	}

	// Routing protocols.
	var ospfNodes []string
	for _, name := range topo.Nodes {
		if configs[name].ospf {
			ospfNodes = append(ospfNodes, name)
		}
	}
	if len(ospfNodes) > 0 {
		parts = append(parts, "Routing: OSPF on "+strings.Join(ospfNodes, ", "))
	} else {
		parts = append(parts, "Routing: no OSPF configured")
	}

	return strings.Join(parts, ". ") + ".", nil
}

func validNodeName(name string) bool {
	return name != "" && name != "." && name != ".." &&
		!strings.ContainsAny(name, `/\`) && !filepath.IsAbs(name)
}

func endpointNode(endpoint string) string {
	if idx := strings.LastIndexByte(endpoint, ':'); idx >= 0 {
		return endpoint[:idx]
	}
	return endpoint
}

func endpointIface(endpoint string) string {
	if idx := strings.LastIndexByte(endpoint, ':'); idx >= 0 {
		return endpoint[idx+1:]
	}
	return ""
}

func endpointASN(endpoint string, configs map[string]*nodeConfig) int {
	cfg := configs[endpointNode(endpoint)]
	if cfg == nil {
		return 0
	}
	return cfg.asn
}

func endpointLabel(endpoint string, configs map[string]*nodeConfig) string {
	node := endpointNode(endpoint)
	iface := endpointIface(endpoint)
	var details []string
	cfg := configs[node]
	if cfg != nil {
		if cfg.asn != 0 {
			details = append(details, fmt.Sprintf("AS%d", cfg.asn))
		}
		if ip := cfg.interfaceIP(iface); ip != "" {
			if p, err := netip.ParsePrefix(ip); err == nil {
				details = append(details, p.Addr().String())
			} else {
				details = append(details, ip)
			}
		}
	}
	if len(details) > 0 {
		return fmt.Sprintf("%s (%s)", endpoint, strings.Join(details, ", "))
	}
	return endpoint
}

type ifaceConfig struct {
	name        string
	ip          string
	description string
}

type neighborConfig struct {
	ip               string
	remoteAS         string
	description      string
	routeMapIn       string
	routeMapOut      string
	maxPrefix        string
	nextHopSelf      bool
	sendCommunity    bool
	defaultOriginate bool
}

type prefixListEntry struct {
	seq    string
	action string
	prefix string
	ge     string
	le     string
}

func (e prefixListEntry) String() string {
	parts := []string{"seq", e.seq, e.action, e.prefix}
	if e.ge != "" {
		parts = append(parts, "ge", e.ge)
	}
	if e.le != "" {
		parts = append(parts, "le", e.le)
	}
	return strings.Join(parts, " ")
}

type routeMapEntry struct {
	action           string
	seq              string
	matchPrefixLists []string
	matchCommunities []string
	setCommunities   []string
	setLocalPref     string
}

type staticRoute struct {
	prefix    string
	via       string
	blackhole bool
}

type nodeConfig struct {
	name             string
	hostname         string
	asn              int
	interfaces       []ifaceConfig
	neighbors        []neighborConfig
	networks         []string
	aggregates       []string
	staticRoutes     []staticRoute
	routeMaps        map[string][]routeMapEntry
	routeMapOrder    []string
	prefixLists      map[string][]prefixListEntry
	communityLists   map[string][]string
	redistribute     []string
	defaultOriginate bool
	ospf             bool
}

func (c *nodeConfig) interfaceIP(name string) string {
	for _, iface := range c.interfaces {
		if iface.name == name {
			return iface.ip
		}
	}
	return ""
}

func (c *nodeConfig) originatedPrefixes() []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, n := range c.networks {
		add(n)
	}
	for _, a := range c.aggregates {
		add(a)
	}
	for _, sr := range c.staticRoutes {
		if sr.blackhole {
			add(sr.prefix)
		}
	}
	return out
}

func (c *nodeConfig) describeRouteMap(name string, communitySeen map[string]bool) string {
	entries := c.routeMaps[name]
	if len(entries) == 0 {
		return "undefined"
	}
	var parts []string
	for _, e := range entries {
		var bits []string
		head := strings.TrimSpace(e.action + " " + e.seq)
		if head != "" {
			bits = append(bits, head)
		}
		for _, pl := range e.matchPrefixLists {
			if entries := c.prefixLists[pl]; len(entries) > 0 {
				rendered := make([]string, 0, len(entries))
				for _, entry := range entries {
					rendered = append(rendered, entry.String())
				}
				bits = append(bits, fmt.Sprintf("match prefix-list %s[%s]", pl, strings.Join(rendered, "; ")))
			} else {
				bits = append(bits, "match prefix-list "+pl)
			}
		}
		for _, cl := range e.matchCommunities {
			if vals := c.communityLists[cl]; len(vals) > 0 && !communitySeen[cl] {
				communitySeen[cl] = true
				bits = append(bits, fmt.Sprintf("match community %s[%s]", cl, strings.Join(vals, " ")))
			} else {
				bits = append(bits, "match community "+cl)
			}
		}
		for _, sc := range e.setCommunities {
			bits = append(bits, "set community "+sc)
		}
		if e.setLocalPref != "" {
			bits = append(bits, "set local-preference "+e.setLocalPref)
		}
		if len(bits) == 0 || (len(bits) == 1 && head != "") {
			bits = append(bits, "permit all")
		}
		parts = append(parts, strings.Join(bits, "; "))
	}
	return strings.Join(parts, " | ")
}

func parseFRR(name, text string) *nodeConfig {
	cfg := &nodeConfig{
		name:           name,
		routeMaps:      map[string][]routeMapEntry{},
		prefixLists:    map[string][]prefixListEntry{},
		communityLists: map[string][]string{},
	}
	section := ""
	sectionName := ""
	currentRM := -1

	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimRight(rawLine, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || trimmed == "!" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		topLevel := indentOf(line) == 0
		fields := strings.Fields(trimmed)

		if topLevel {
			currentRM = -1
			section = ""
			sectionName = ""
			switch {
			case fields[0] == "hostname" && len(fields) >= 2:
				cfg.hostname = fields[1]
			case fields[0] == "interface" && len(fields) >= 2:
				section = "interface"
				sectionName = fields[1]
				cfg.interfaces = append(cfg.interfaces, ifaceConfig{name: fields[1]})
			case len(fields) >= 3 && fields[0] == "router" && fields[1] == "bgp":
				section = "bgp"
				cfg.asn = atoiSafe(fields[2])
			case len(fields) >= 2 && fields[0] == "router" && strings.HasPrefix(fields[1], "ospf"):
				cfg.ospf = true
				section = "ospf"
			case len(fields) >= 3 && fields[0] == "route-map":
				section = "route-map"
				sectionName = fields[1]
				seq := ""
				if len(fields) >= 4 {
					seq = fields[3]
				}
				if _, ok := cfg.routeMaps[sectionName]; !ok {
					cfg.routeMapOrder = append(cfg.routeMapOrder, sectionName)
				}
				cfg.routeMaps[sectionName] = append(cfg.routeMaps[sectionName], routeMapEntry{action: fields[2], seq: seq})
				currentRM = len(cfg.routeMaps[sectionName]) - 1
			case len(fields) >= 7 && fields[0] == "ip" && fields[1] == "prefix-list" && fields[3] == "seq":
				// ip prefix-list NAME seq N permit PREFIX [ge N] [le N]
				entry := prefixListEntry{seq: fields[4], action: fields[5], prefix: fields[6]}
				for i := 7; i+1 < len(fields); i += 2 {
					switch fields[i] {
					case "ge":
						entry.ge = fields[i+1]
					case "le":
						entry.le = fields[i+1]
					}
				}
				cfg.prefixLists[fields[2]] = append(cfg.prefixLists[fields[2]], entry)
				section = "prefix-list"
				sectionName = fields[2]
			case len(fields) >= 5 && fields[0] == "bgp" && fields[1] == "community-list":
				// bgp community-list standard NAME permit VALUE
				cfg.communityLists[fields[3]] = append(cfg.communityLists[fields[3]], fields[5:]...)
				section = "other"
			case fields[0] == "ip" && len(fields) >= 3 && fields[1] == "route":
				sr := staticRoute{prefix: fields[2]}
				if len(fields) >= 4 {
					if fields[3] == "blackhole" {
						sr.blackhole = true
					} else {
						sr.via = fields[3]
					}
				}
				cfg.staticRoutes = append(cfg.staticRoutes, sr)
			default:
				section = "other"
			}
			continue
		}

		switch section {
		case "interface":
			if cfg.interfaces == nil {
				continue
			}
			iface := &cfg.interfaces[len(cfg.interfaces)-1]
			switch {
			case fields[0] == "ip" && len(fields) >= 3 && fields[1] == "address":
				iface.ip = fields[2]
			case fields[0] == "description":
				iface.description = strings.TrimSpace(strings.TrimPrefix(trimmed, "description"))
			}
		case "bgp":
			switch {
			case len(fields) >= 4 && fields[0] == "neighbor" && fields[2] == "remote-as":
				n := cfg.neighbor(fields[1])
				n.remoteAS = fields[3]
			case len(fields) >= 3 && fields[0] == "neighbor" && fields[2] == "description":
				n := cfg.neighbor(fields[1])
				n.description = strings.TrimSpace(strings.TrimPrefix(trimmed, "neighbor "+fields[1]+" description"))
			case len(fields) >= 5 && fields[0] == "neighbor" && fields[2] == "route-map":
				n := cfg.neighbor(fields[1])
				if fields[4] == "in" {
					n.routeMapIn = fields[3]
				} else if fields[4] == "out" {
					n.routeMapOut = fields[3]
				}
			case len(fields) >= 4 && fields[0] == "neighbor" && fields[2] == "maximum-prefix":
				n := cfg.neighbor(fields[1])
				n.maxPrefix = fields[3]
			case len(fields) >= 3 && fields[0] == "neighbor" && fields[2] == "next-hop-self":
				n := cfg.neighbor(fields[1])
				n.nextHopSelf = true
			case len(fields) >= 3 && fields[0] == "neighbor" && fields[2] == "send-community":
				n := cfg.neighbor(fields[1])
				n.sendCommunity = true
			case len(fields) >= 3 && fields[0] == "neighbor" && fields[2] == "default-originate":
				n := cfg.neighbor(fields[1])
				n.defaultOriginate = true
				cfg.defaultOriginate = true
			case fields[0] == "network" && len(fields) >= 2:
				cfg.networks = appendUnique(cfg.networks, fields[1])
			case fields[0] == "aggregate-address" && len(fields) >= 2:
				cfg.aggregates = appendUnique(cfg.aggregates, fields[1])
			case fields[0] == "redistribute" && len(fields) >= 2:
				cfg.redistribute = appendUnique(cfg.redistribute, strings.Join(fields[1:], " "))
			}
		case "route-map":
			if currentRM < 0 {
				continue
			}
			entries := cfg.routeMaps[sectionName]
			e := &entries[currentRM]
			switch {
			case len(fields) >= 5 && fields[0] == "match" && fields[1] == "ip" && fields[2] == "address" && fields[3] == "prefix-list":
				e.matchPrefixLists = append(e.matchPrefixLists, fields[4:]...)
			case len(fields) >= 3 && fields[0] == "match" && fields[1] == "community":
				e.matchCommunities = append(e.matchCommunities, fields[2:]...)
			case len(fields) >= 3 && fields[0] == "set" && fields[1] == "community":
				e.setCommunities = append(e.setCommunities, strings.Join(fields[2:], " "))
			case len(fields) >= 3 && fields[0] == "set" && fields[1] == "local-preference":
				e.setLocalPref = fields[2]
			}
		}
	}
	return cfg
}

func (c *nodeConfig) neighbor(ip string) *neighborConfig {
	for i := range c.neighbors {
		if c.neighbors[i].ip == ip {
			return &c.neighbors[i]
		}
	}
	c.neighbors = append(c.neighbors, neighborConfig{ip: ip})
	return &c.neighbors[len(c.neighbors)-1]
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func atoiSafe(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + int(s[i]-'0')
	}
	return n
}
