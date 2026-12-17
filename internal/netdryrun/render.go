// Package netdryrun renders validated netdryrun.yml specs, invokes the external
// netdryrun CLI, and parses verdicts into localized feedback.
package netdryrun

import (
	"fmt"
	"strings"

	"github.com/gokunguru/changetwin/internal/schema"
)

var validCheckTypes = map[string]bool{
	"bgp_session":  true,
	"bgp_prefixes": true,
	"route":        true,
	"ping":         true,
	"bgp_route":    true,
}

// ValidateSpec performs fast pre-flight schema checks before calling netdryrun validate.
func ValidateSpec(spec schema.Spec) error {
	if strings.TrimSpace(spec.Lab) == "" {
		return fmt.Errorf("spec.lab must not be empty")
	}
	if len(spec.Checks) == 0 {
		return fmt.Errorf("spec must contain at least one top-level check (required by netdryrun)")
	}
	for i, chk := range spec.Checks {
		if err := ValidateCheck(chk, fmt.Sprintf("checks[%d]", i)); err != nil {
			return err
		}
	}
	for i, sc := range spec.Scenarios {
		if err := ValidateScenario(sc, fmt.Sprintf("scenarios[%d]", i)); err != nil {
			return err
		}
	}
	return nil
}

// ValidateScenario validates one scenario definition independently.
func ValidateScenario(sc schema.ScenarioSpec, where string) error {
	if strings.TrimSpace(sc.Name) == "" {
		return fmt.Errorf("%s: name must not be empty", where)
	}
	if sc.LinkDown == nil && sc.InjectRoutes == nil {
		return fmt.Errorf("%s: must define link_down or inject_routes", where)
	}
	if sc.LinkDown != nil && sc.InjectRoutes != nil {
		return fmt.Errorf("%s: cannot define both link_down and inject_routes", where)
	}
	if sc.LinkDown != nil {
		if strings.TrimSpace(sc.LinkDown.Node) == "" || strings.TrimSpace(sc.LinkDown.Interface) == "" {
			return fmt.Errorf("%s.link_down: node and interface are required", where)
		}
	}
	if sc.InjectRoutes != nil {
		if strings.TrimSpace(sc.InjectRoutes.Node) == "" {
			return fmt.Errorf("%s.inject_routes: node is required", where)
		}
		hasCount := sc.InjectRoutes.Count > 0
		hasPrefixes := len(sc.InjectRoutes.Prefixes) > 0
		if !hasCount && !hasPrefixes {
			return fmt.Errorf("%s.inject_routes: requires either count or prefixes", where)
		}
		if hasCount && strings.TrimSpace(sc.InjectRoutes.From) == "" {
			return fmt.Errorf("%s.inject_routes: from prefix is required when count is set", where)
		}
	}
	if len(sc.Checks) == 0 {
		return fmt.Errorf("%s: scenario must include at least one check", where)
	}
	for j, chk := range sc.Checks {
		if err := ValidateCheck(chk, fmt.Sprintf("%s.checks[%d]", where, j)); err != nil {
			return err
		}
	}
	return nil
}

// ValidateCheck validates one check definition independently.
func ValidateCheck(chk schema.CheckSpec, where string) error {
	if !validCheckTypes[chk.Type] {
		return fmt.Errorf("%s: unsupported check type %q", where, chk.Type)
	}
	if strings.TrimSpace(chk.Node) == "" {
		return fmt.Errorf("%s: node is required", where)
	}
	if chk.Hold < 0 {
		return fmt.Errorf("%s: hold must be >= 0", where)
	}
	switch chk.Type {
	case "bgp_session", "bgp_prefixes":
		if strings.TrimSpace(chk.Neighbor) == "" {
			return fmt.Errorf("%s (%s): neighbor is required", where, chk.Type)
		}
	case "route":
		if strings.TrimSpace(chk.Prefix) == "" || strings.TrimSpace(chk.Protocol) == "" {
			return fmt.Errorf("%s (route): prefix and protocol are required", where)
		}
	case "ping":
		if strings.TrimSpace(chk.Source) == "" || strings.TrimSpace(chk.Target) == "" {
			return fmt.Errorf("%s (ping): source and target are required", where)
		}
	case "bgp_route":
		if strings.TrimSpace(chk.Prefix) == "" {
			return fmt.Errorf("%s (bgp_route): prefix is required", where)
		}
		hasAttr := chk.ASPath != "" || chk.NextHop != "" || len(chk.Communities) > 0 || len(chk.WithoutCommunities) > 0
		if chk.Present != nil && !*chk.Present && hasAttr {
			return fmt.Errorf("%s (bgp_route): present: false cannot be combined with attribute keys", where)
		}
		seen := make(map[string]bool, len(chk.Communities))
		for _, c := range chk.Communities {
			seen[strings.TrimSpace(c)] = true
		}
		for _, c := range chk.WithoutCommunities {
			if seen[strings.TrimSpace(c)] {
				return fmt.Errorf("%s (bgp_route): community %q is in both communities and without_communities", where, c)
			}
		}
	}
	if chk.Type != "bgp_route" && (len(chk.Communities) > 0 || len(chk.WithoutCommunities) > 0) {
		return fmt.Errorf("%s (%s): communities/without_communities are only valid on bgp_route", where, chk.Type)
	}
	return nil
}

// RenderYAML serializes a validated Spec into canonical netdryrun.yml format.
func RenderYAML(spec schema.Spec) (string, error) {
	if err := ValidateSpec(spec); err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("lab: %s\n", yamlScalar(spec.Lab)))
	if spec.Timeout > 0 {
		b.WriteString(fmt.Sprintf("timeout: %d\n", spec.Timeout))
	}

	if len(spec.Checks) > 0 {
		b.WriteString("checks:\n")
		for _, chk := range spec.Checks {
			writeCheckYAML(&b, chk, "  ")
		}
	}

	if len(spec.Scenarios) > 0 {
		b.WriteString("scenarios:\n")
		for _, sc := range spec.Scenarios {
			b.WriteString(fmt.Sprintf("  - name: %s\n", yamlScalar(sc.Name)))
			if sc.LinkDown != nil {
				b.WriteString(fmt.Sprintf("    link_down: {node: %s, interface: %s}\n",
					yamlScalar(sc.LinkDown.Node), yamlScalar(sc.LinkDown.Interface)))
			}
			if sc.InjectRoutes != nil {
				b.WriteString("    inject_routes: ")
				writeInjectRoutesInline(&b, *sc.InjectRoutes)
				b.WriteByte('\n')
			}
			b.WriteString("    checks:\n")
			for _, chk := range sc.Checks {
				writeCheckYAML(&b, chk, "      ")
			}
		}
	}
	return b.String(), nil
}

func writeInjectRoutesInline(b *strings.Builder, ir schema.InjectRoutesSpec) {
	parts := []string{fmt.Sprintf("node: %s", yamlScalar(ir.Node))}
	if ir.Count > 0 {
		parts = append(parts, fmt.Sprintf("count: %d", ir.Count))
	}
	if ir.From != "" {
		parts = append(parts, fmt.Sprintf("from: %s", yamlScalar(ir.From)))
	}
	if len(ir.Prefixes) > 0 {
		quoted := make([]string, len(ir.Prefixes))
		for i, p := range ir.Prefixes {
			quoted[i] = yamlScalar(p)
		}
		parts = append(parts, fmt.Sprintf("prefixes: [%s]", strings.Join(quoted, ", ")))
	}
	if len(ir.ASPath) > 0 {
		nums := make([]string, len(ir.ASPath))
		for i, a := range ir.ASPath {
			nums[i] = fmt.Sprintf("%d", a)
		}
		parts = append(parts, fmt.Sprintf("as_path: [%s]", strings.Join(nums, ", ")))
	}
	b.WriteString("{")
	b.WriteString(strings.Join(parts, ", "))
	b.WriteString("}")
}

func writeCheckYAML(b *strings.Builder, chk schema.CheckSpec, indent string) {
	sub := indent + "  "
	b.WriteString(fmt.Sprintf("%s- type: %s\n", indent, yamlScalar(chk.Type)))
	if chk.Name != "" {
		b.WriteString(fmt.Sprintf("%sname: %s\n", sub, yamlScalar(chk.Name)))
	}
	b.WriteString(fmt.Sprintf("%snode: %s\n", sub, yamlScalar(chk.Node)))
	if chk.Neighbor != "" {
		b.WriteString(fmt.Sprintf("%sneighbor: %s\n", sub, yamlScalar(chk.Neighbor)))
	}
	if chk.AFI != "" {
		b.WriteString(fmt.Sprintf("%safi: %s\n", sub, yamlScalar(chk.AFI)))
	}
	if chk.Min != nil {
		b.WriteString(fmt.Sprintf("%smin: %d\n", sub, *chk.Min))
	}
	if chk.Max != nil {
		b.WriteString(fmt.Sprintf("%smax: %d\n", sub, *chk.Max))
	}
	if chk.Hold > 0 {
		b.WriteString(fmt.Sprintf("%shold: %d\n", sub, chk.Hold))
	}
	if len(chk.Only) > 0 {
		b.WriteString(fmt.Sprintf("%sonly:\n", sub))
		for _, p := range chk.Only {
			b.WriteString(fmt.Sprintf("%s  - %s\n", sub, yamlScalar(p)))
		}
	}
	if chk.Prefix != "" {
		b.WriteString(fmt.Sprintf("%sprefix: %s\n", sub, yamlScalar(chk.Prefix)))
	}
	if chk.Protocol != "" {
		b.WriteString(fmt.Sprintf("%sprotocol: %s\n", sub, yamlScalar(chk.Protocol)))
	}
	if chk.Present != nil {
		b.WriteString(fmt.Sprintf("%spresent: %t\n", sub, *chk.Present))
	}
	if chk.Active != nil {
		b.WriteString(fmt.Sprintf("%sactive: %t\n", sub, *chk.Active))
	}
	if chk.Source != "" {
		b.WriteString(fmt.Sprintf("%ssource: %s\n", sub, yamlScalar(chk.Source)))
	}
	if chk.Target != "" {
		b.WriteString(fmt.Sprintf("%starget: %s\n", sub, yamlScalar(chk.Target)))
	}
	if chk.ASPath != "" {
		b.WriteString(fmt.Sprintf("%sas_path: %q\n", sub, chk.ASPath))
	}
	if chk.NextHop != "" {
		b.WriteString(fmt.Sprintf("%snext_hop: %s\n", sub, yamlScalar(chk.NextHop)))
	}
	if chk.State != "" {
		b.WriteString(fmt.Sprintf("%sstate: %s\n", sub, yamlScalar(chk.State)))
	}
	if len(chk.Communities) > 0 {
		b.WriteString(fmt.Sprintf("%scommunities: %s\n", sub, quotedFlowList(chk.Communities)))
	}
	if len(chk.WithoutCommunities) > 0 {
		b.WriteString(fmt.Sprintf("%swithout_communities: %s\n", sub, quotedFlowList(chk.WithoutCommunities)))
	}
}

// quotedFlowList always quotes items: YAML 1.1 reads an unquoted 65000:100 as a base-60 number.
func quotedFlowList(items []string) string {
	q := make([]string, len(items))
	for i, it := range items {
		q[i] = fmt.Sprintf("%q", strings.TrimSpace(it))
	}
	return "[" + strings.Join(q, ", ") + "]"
}

func yamlScalar(v string) string {
	// Quote strings containing YAML-sensitive characters or leading/trailing whitespace.
	if v == "" || strings.TrimSpace(v) != v || strings.ContainsAny(v, ":#{}[]&*!|>'\"%@`,?") {
		return fmt.Sprintf("%q", v)
	}
	return v
}
