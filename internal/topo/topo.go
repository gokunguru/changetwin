// Package topo derives a compact topology summary from a containerlab topology
// file and FRR configuration files. Nothing here is specific to any lab: node
// names, ASNs, prefixes and policies are all read from the inputs.
package topo

import (
	"fmt"
	"os"
	"strings"
)

// Link is one containerlab link between two node:interface endpoints.
type Link struct {
	Endpoints []string
}

// Topology is the subset of containerlab topology metadata ChangeTwin needs.
type Topology struct {
	Nodes []string
	Links []Link
}

// ParseTopology reads topology.nodes and topology.links from a containerlab YAML
// file. It understands the standard block layout plus inline or block endpoints.
func ParseTopology(path string) (Topology, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return Topology{}, fmt.Errorf("read topology %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return Topology{}, fmt.Errorf("read topology %s: not a regular file", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Topology{}, fmt.Errorf("read topology %s: %w", path, err)
	}
	return ParseTopologyBytes(data)
}

// ParseTopologyBytes parses containerlab topology YAML bytes.
func ParseTopologyBytes(data []byte) (Topology, error) {
	lines := strings.Split(string(data), "\n")
	topoIdx := -1
	for i, l := range lines {
		clean := stripYAMLComment(l)
		if strings.TrimSpace(clean) == "" {
			continue
		}
		if indentOf(clean) == 0 && strings.HasPrefix(strings.TrimSpace(clean), "topology:") {
			topoIdx = i
			break
		}
	}
	if topoIdx < 0 {
		return Topology{}, fmt.Errorf("topology file has no top-level topology: section")
	}

	var out Topology
	section := ""
	sectionIndent := -1
	nodeKeyIndent := -1
	linkItemIndent := -1
	var nodeSeen map[string]bool
	var linkBlocks [][]string
	var currentLink []string

	flushLink := func() {
		if len(currentLink) > 0 {
			linkBlocks = append(linkBlocks, currentLink)
			currentLink = nil
		}
	}

	for i := topoIdx + 1; i < len(lines); i++ {
		raw := stripYAMLComment(lines[i])
		if strings.TrimSpace(raw) == "" {
			continue
		}
		ind := indentOf(raw)
		trimmed := strings.TrimSpace(raw)
		if ind == 0 {
			break
		}
		if section == "" || ind <= sectionIndent {
			switch {
			case trimmed == "nodes:" || strings.HasPrefix(trimmed, "nodes:"):
				section = "nodes"
				sectionIndent = ind
				nodeKeyIndent = -1
				nodeSeen = map[string]bool{}
				continue
			case trimmed == "links:" || strings.HasPrefix(trimmed, "links:"):
				flushLink()
				section = "links"
				sectionIndent = ind
				linkItemIndent = -1
				continue
			default:
				// Sibling topology section (defaults, kinds, ...): skip it.
				section = "other"
				sectionIndent = ind
				continue
			}
		}

		switch section {
		case "nodes":
			if nodeKeyIndent < 0 {
				nodeKeyIndent = ind
			}
			if ind == nodeKeyIndent {
				if name := yamlKey(trimmed); name != "" && !nodeSeen[name] {
					nodeSeen[name] = true
					out.Nodes = append(out.Nodes, name)
				}
			}
		case "links":
			if strings.HasPrefix(trimmed, "- ") || trimmed == "-" {
				if linkItemIndent < 0 {
					linkItemIndent = ind
				}
				rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
				if ind == linkItemIndent {
					// A new link item starts; endpoints may be on this line or below.
					flushLink()
					currentLink = append(currentLink, rest)
				} else if len(currentLink) > 0 {
					// Nested list item, e.g. block-form endpoints.
					currentLink = append(currentLink, trimmed)
				}
			} else if len(currentLink) > 0 {
				currentLink = append(currentLink, trimmed)
			}
		}
	}
	flushLink()

	for _, block := range linkBlocks {
		eps := parseEndpoints(block)
		if len(eps) > 0 {
			out.Links = append(out.Links, Link{Endpoints: eps})
		}
	}
	if len(out.Nodes) == 0 {
		return Topology{}, fmt.Errorf("topology file lists no nodes under topology.nodes")
	}
	return out, nil
}

func parseEndpoints(block []string) []string {
	for i, line := range block {
		idx := strings.Index(line, "endpoints:")
		if idx < 0 {
			continue
		}
		rest := strings.TrimSpace(line[idx+len("endpoints:"):])
		if rest != "" {
			if open := strings.IndexByte(rest, '['); open >= 0 {
				if close := strings.LastIndexByte(rest, ']'); close > open {
					return splitFlowItems(rest[open+1 : close])
				}
			}
			// Inline scalar (unusual) - keep as single endpoint.
			if rest != "" && rest != "[]" {
				return []string{unquoteYAML(rest)}
			}
			continue
		}
		// Block list form: following "- item" lines.
		var eps []string
		for j := i + 1; j < len(block); j++ {
			t := strings.TrimSpace(block[j])
			if !strings.HasPrefix(t, "- ") && t != "-" {
				break
			}
			item := strings.TrimSpace(strings.TrimPrefix(t, "-"))
			if item != "" {
				eps = append(eps, unquoteYAML(item))
			}
		}
		return eps
	}
	return nil
}

func splitFlowItems(s string) []string {
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		p = unquoteYAML(strings.TrimSpace(p))
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func yamlKey(trimmed string) string {
	idx := strings.IndexByte(trimmed, ':')
	if idx <= 0 {
		return ""
	}
	return unquoteYAML(strings.TrimSpace(trimmed[:idx]))
}

func unquoteYAML(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func stripYAMLComment(line string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble {
				return line[:i]
			}
		}
	}
	return line
}

func indentOf(line string) int {
	n := 0
	for n < len(line) && (line[n] == ' ' || line[n] == '\t') {
		n++
	}
	return n
}
