// Package planner translates a change ticket, compact config diff, and topology summary
// into structured ChangeTwin intent and Netdryrun v0.4.3 candidate checks/scenarios.
package planner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/schema"
)

const defaultLabFile = "topology.clab.yml"
const defaultTimeout = 180

// Completer abstracts an LLM inference client (satisfied by *nexus.Client).
type Completer interface {
	Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}

// UsageCompleter is implemented by clients that expose provider response metadata.
type UsageCompleter interface {
	CompleteWithUsage(ctx context.Context, systemPrompt, userPrompt string) (string, schema.NexusUsage, error)
}

// PlanInput bundles everything the planner needs without leaking evaluation ground truth.
type PlanInput struct {
	LabFile         string `json:"lab_file,omitempty"`
	Timeout         int    `json:"timeout,omitempty"`
	TicketID        string `json:"ticket_id"`
	Ticket          string `json:"ticket"`
	TopologySummary string `json:"topology_summary"`
	Diff            string `json:"diff"`
}

// PlannedCheck binds ChangeTwin classification (protection vs desired_effect)
// to one executable Netdryrun check or fault-injection scenario.
type PlannedCheck struct {
	ID          string               `json:"id"`
	Kind        schema.CheckKind     `json:"kind"` // "protection" or "desired_effect"
	Description string               `json:"description"`
	Rationale   string               `json:"rationale,omitempty"`
	Check       *schema.CheckSpec    `json:"check,omitempty"`
	Scenario    *schema.ScenarioSpec `json:"scenario,omitempty"`
}

// Plan is the structured output produced from a ticket + config diff.
type Plan struct {
	LabFile string             `json:"lab_file"`
	Timeout int                `json:"timeout"`
	Intent  schema.Intent      `json:"intent"`
	Items   []PlannedCheck     `json:"items"`
	Usage   *schema.NexusUsage `json:"usage,omitempty"`
	// ExtraUsage records additional Nexus calls spent on this plan (a retry after
	// empty/invalid output, or the other members of a parallel ensemble).
	ExtraUsage []schema.NexusUsage `json:"extra_usage,omitempty"`
	// Rejected lists model items dropped by deterministic schema validation before any lab run.
	Rejected []RejectedItem `json:"rejected,omitempty"`
}

// RejectedItem is one planner item refused by ParsePlanOutput, kept for the audit trail.
type RejectedItem struct {
	Item   PlannedCheck `json:"item"`
	Reason string       `json:"reason"`
}

// ConfigFix is a bounded router-config-only remediation proposal.
type ConfigFix struct {
	Summary string             `json:"summary"`
	Edits   []corpus.Edit      `json:"edits"`
	Usage   *schema.NexusUsage `json:"usage,omitempty"`
	// ExtraUsage records a retry call spent after an empty or invalid fix answer.
	ExtraUsage []schema.NexusUsage `json:"extra_usage,omitempty"`
}

// Planner synthesizes validation plans and bounded config patches via a Completer.
type Planner struct {
	client Completer
}

// New creates a Planner backed by client.
func New(client Completer) *Planner {
	return &Planner{client: client}
}

type rawPlanResponse struct {
	Intent schema.Intent  `json:"intent"`
	Items  []PlannedCheck `json:"items"`
}

type rawFixResponse struct {
	Summary string        `json:"summary"`
	Edits   []corpus.Edit `json:"edits"`
}

const plannerSystemPrompt = `You are ChangeTwin, a senior network validation architect generating executable Netdryrun v0.4.3 test specifications.
Read the change ticket, compact topology summary, and configuration diff.
Return ONLY a single valid JSON object matching this exact structure (no markdown prose outside JSON):
{
  "intent": {
    "ticket_id": "string",
    "summary": "string",
    "protected_flows": ["string"],
    "desired_effects": ["string"],
    "ambiguities": ["string"],
    "target_devices_hint": ["string"]
  },
  "items": [
    {
      "id": "short-kebab-id",
      "kind": "protection" | "desired_effect",
      "description": "what this asserts",
      "rationale": "why it matters",
      "check": { ... } // OR "scenario": { ... } (exactly one of check or scenario)
    }
  ]
}

Rules for Netdryrun v0.4.3 schema:
1. Supported check types in "check" (steady state) or inside "scenario.checks":
   - bgp_session: {"type":"bgp_session","name":"...","node":"...","neighbor":"IP","state":"established|down|active"}
   - bgp_prefixes: {"type":"bgp_prefixes","name":"...","node":"...","neighbor":"IP","afi":"ipv4-unicast","min":N,"max":N,"only":["cidr"]}
   - route: {"type":"route","name":"...","node":"...","prefix":"cidr","protocol":"bgp|static","present":true|false,"active":true|false} (do NOT include next_hop or afi on route)
   - ping: {"type":"ping","name":"...","node":"...","source":"IP","target":"IP"}
   - bgp_route: {"type":"bgp_route","name":"...","node":"...","prefix":"cidr","as_path":"...","next_hop":"...","communities":["65000:100"],"without_communities":["65000:200"]} (all attribute keys optional; do NOT include afi on bgp_route; never combine present:false with attribute keys)
   Optional "hold": 20 is only for post-convergence checks: present:false, bgp_route attributes (including communities), non-established session state, or max/exact prefix bounds. Omit hold on ordinary established sessions, route present:true, ping, and min-only prefix checks.
2. Fault-injection scenarios use "scenario": {"name":"...","link_down":{"node":"...","interface":"..."},"checks":[...]}
   OR "scenario": {"name":"...","inject_routes":{...},"checks":[...]}, where inject_routes takes EXACTLY ONE of two forms (never both):
   - explicit routes: {"node":"...","prefixes":["cidr", ...],"as_path":[65400]}  (as_path optional)
   - volume flood:    {"node":"...","count":N,"from":"cidr"}  announces N consecutive prefixes, ALL with the length of "from", starting at "from".
     "from" must be a /24 (IPv4) inside the sender's authorized allocation and must NOT be a prefix the sender already originates (e.g. 10.100.16.0/24, not 10.100.0.0/16 and not 10.100.0.0/24).
   The injecting "node" is the external NEIGHBOR that misbehaves (an FRR customer, peer or upstream router), never the router whose policy is under test, and the scenario's checks must be on OTHER nodes: a node always sees its own injected routes.
   For link_down, ONLY use exact data-plane interface names from topology_summary (e.g. eth1, eth2, eth3 — never eth0 management).
   Import-filter guard: inject explicit prefixes the neighbor must not send (a third-party /24, a more-specific of another customer, a default) and assert on the receiving router: "route" "present":false for each, and/or "bgp_prefixes" from that neighbor with "max" equal to what it is authorized to send.
   Prefix-limit guard: one dedicated scenario with a volume flood of at least twice the largest limit before or after the change, whose ONLY checks are "bgp_prefixes" with "max" on DOWNSTREAM routers (for example the upstream and the peer, counting what they receive from our edge routers: their current count plus the limit in force after the change). Never put checks on the router that enforces the limit: the limit resets that router's session, and Netdryrun then cannot evaluate any check on it. A working limit makes the whole scenario inconclusive: that is expected; keep other checks out of that scenario.
3. Classify invariants that must hold BEFORE and AFTER the change as "protection".
   Classify explicitly authorized new outcomes (e.g. a customer prefix the ticket authorizes) as "desired_effect". A config statement's presence is not by itself evidence that every resulting route is authorized.
4. If the ticket is vague or omits bounds, list open questions under "intent.ambiguities" instead of inventing unrequested policy relaxations.
5. Prefer "route" presence/absence checks for reachability and propagation. Use "bgp_route" with "as_path" or "next_hop" only when the ticket explicitly requires an exact AS path or next hop; do not invent those attributes. Use "bgp_route" communities checks as described in rule 15.
6. Use "ping" only when both source and target are explicit addresses in the ticket or topology summary. A newly advertised prefix does not imply that a host exists at .1 or any other address.
7. When the diff removes, replaces, or relaxes an import filter, a prefix limit (including turning it into warning-only), or another safeguard, add a "protection" scenario (rule 2) that exercises that safeguard from the neighbor it protects against. Such scenarios are the only way to see a latent risk that is invisible in steady state. Routes outside an import filter do not exercise a prefix limit. Do not classify removal of a safeguard as a desired effect.
8. For redistribution or new origination, only prefixes explicitly authorized by the ticket are desired effects. Add "protection" absence checks for other connected infrastructure or third-party prefixes identified by the topology. If ownership or the intended audience is unclear, flag an ambiguity rather than treating propagation as desired.
9. Do not add disruptive link_down scenarios unless failover or link behavior is requested or directly affected by the diff.
10. Every plan MUST include at least one steady-state "protection" check (Netdryrun v0.4.3 requires a non-empty top-level "checks" list).
Baseline invariants: every plan includes the following steady-state "protection" checks, whatever the diff touches (a change can break something far from the lines it edits). They all run together in one shared baseline lab, so they are cheap.
12. Sessions: one "bgp_session" check per BGP session listed in topology_summary (eBGP and iBGP, checked from our side), state established, unless the ticket explicitly asks to shut that session down.
13. End-to-end propagation of the routes that exist today ("route", "protocol":"bgp", "present":true; omit "active"): each customer prefix and our own aggregate at the upstream and at the peer; the upstream's prefix, the peer's prefix and the default route at the customer.
14. No transit and no leaks ("route", "protocol":"bgp", "present":false, "hold":20) at the upstream and at the peer: routes learned from the other external neighbor (the peer's prefix at the upstream, the upstream's prefix at the peer), the default route at the peer, every infrastructure /30 link and router loopback from topology_summary, and the third-party prefixes 1.1.1.0/24, 8.8.8.0/24 and 9.9.9.0/24.
15. When the diff touches a route-map, send-community, next-hop-self, or any community setting: add "protection" "bgp_route" checks on the routers that receive the affected routes over iBGP or eBGP, with "communities" listing the tags our policy (topology_summary) says they must carry and "without_communities" listing tags they must not carry. Use only community values stated in topology_summary or the diff; if they are unknown, flag an ambiguity instead of inventing them.
16. Beyond these baseline invariants, keep checks focused and minimal (high signal, low token cost).`

const fixSystemPrompt = `You are ChangeTwin proposing a minimal FRR configuration fix for a failing validation check.
STRICT INVARIANT: You are ONLY modifying router configs via search/replace or append edits. NEVER suggest weakening or modifying validation checks.
Return ONLY a single JSON object:
{
  "summary": "short explanation of fix",
  "edits": [
    {"node": "router-name", "replace": "exact existing text", "with": "replacement text"}
  ]
}
Keep edits minimal, exact, and directly addressing the localized Netdryrun failures.`

// Plan asks the LLM to extract structured intent and executable candidate checks.
func (p *Planner) Plan(ctx context.Context, in PlanInput) (Plan, error) {
	if p == nil || p.client == nil {
		return Plan{}, fmt.Errorf("planner client is not configured")
	}
	labFile := strings.TrimSpace(in.LabFile)
	if labFile == "" {
		labFile = defaultLabFile
	}
	timeout := in.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	userPrompt := buildPlanPrompt(in)
	raw, usage, err := p.complete(ctx, plannerSystemPrompt, userPrompt)
	if err != nil {
		return Plan{Usage: usage}, fmt.Errorf("planner completion: %w", err)
	}
	plan, err := ParsePlanOutput(raw, labFile, timeout)
	if err == nil {
		plan.Usage = usage
		return plan, nil
	}

	// One retry for an empty, truncated or unparseable answer. The retry carries the
	// same inputs; it never sees the evaluation labels.
	retryPrompt := userPrompt + "\n\nYOUR PREVIOUS ANSWER WAS EMPTY, TRUNCATED OR NOT VALID JSON (" + truncateReason(err) + "). Return ONLY the complete JSON object, keep it compact, no prose."
	raw2, usage2, err2 := p.complete(ctx, plannerSystemPrompt, retryPrompt)
	var extra []schema.NexusUsage
	if usage2 != nil {
		extra = append(extra, *usage2)
	}
	if err2 != nil {
		return Plan{Usage: usage, ExtraUsage: extra}, fmt.Errorf("planner retry after %v: %w", err, err2)
	}
	plan, err2 = ParsePlanOutput(raw2, labFile, timeout)
	if err2 != nil {
		return Plan{Usage: usage, ExtraUsage: extra}, fmt.Errorf("planner output invalid twice: %v; retry: %w", err, err2)
	}
	plan.Usage = usage
	plan.ExtraUsage = extra
	return plan, nil
}

func truncateReason(err error) string {
	msg := err.Error()
	if len(msg) > 160 {
		msg = msg[:160] + "..."
	}
	return msg
}

func (p *Planner) complete(ctx context.Context, systemPrompt, userPrompt string) (string, *schema.NexusUsage, error) {
	if client, ok := p.client.(UsageCompleter); ok {
		raw, usage, err := client.CompleteWithUsage(ctx, systemPrompt, userPrompt)
		if err != nil && usage == (schema.NexusUsage{}) {
			return raw, nil, err
		}
		return raw, &usage, err
	}
	raw, err := p.client.Complete(ctx, systemPrompt, userPrompt)
	return raw, nil, err
}

// ParsePlanOutput validates and converts raw JSON model output into a validated Plan.
func ParsePlanOutput(raw, labFile string, timeout int) (Plan, error) {
	if strings.TrimSpace(labFile) == "" {
		labFile = defaultLabFile
	}
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	jsonBlob, err := extractJSONObject(raw)
	if err != nil {
		return Plan{}, fmt.Errorf("parse planner output: %w", err)
	}
	var resp rawPlanResponse
	if err := json.Unmarshal([]byte(jsonBlob), &resp); err != nil {
		return Plan{}, fmt.Errorf("decode planner json: %w", err)
	}
	if len(resp.Items) == 0 {
		return Plan{}, fmt.Errorf("planner produced zero candidate checks")
	}

	// One malformed item must not discard the whole plan: drop it, record why, keep the rest.
	seenIDs := make(map[string]bool, len(resp.Items))
	var valid []PlannedCheck
	var rejected []RejectedItem
	for i := range resp.Items {
		normalizeIgnoredHold(&resp.Items[i])
		normalizeInjectForm(&resp.Items[i])
		item := resp.Items[i]
		if reason := itemSchemaError(item, seenIDs); reason != "" {
			rejected = append(rejected, RejectedItem{Item: item, Reason: fmt.Sprintf("item[%d]: %s", i, reason)})
			continue
		}
		seenIDs[item.ID] = true
		valid = append(valid, item)
	}
	if len(valid) == 0 {
		reasons := make([]string, len(rejected))
		for i, r := range rejected {
			reasons[i] = r.Reason
		}
		return Plan{Rejected: rejected}, fmt.Errorf("planner produced no valid candidate checks: %s", strings.Join(reasons, "; "))
	}

	return Plan{
		LabFile:  labFile,
		Timeout:  timeout,
		Intent:   resp.Intent,
		Items:    valid,
		Rejected: rejected,
	}, nil
}

func itemSchemaError(item PlannedCheck, seenIDs map[string]bool) string {
	if strings.TrimSpace(item.ID) == "" {
		return "id is required"
	}
	if seenIDs[item.ID] {
		return fmt.Sprintf("duplicate id %q", item.ID)
	}
	if item.Kind != schema.KindProtection && item.Kind != schema.KindDesiredEffect {
		return fmt.Sprintf("(%s): invalid kind %q", item.ID, item.Kind)
	}
	if err := item.Validate(); err != nil {
		return fmt.Sprintf("(%s): %v", item.ID, err)
	}
	return ""
}

// ProposeConfigFix asks the LLM for targeted router config edits after localized check failures.
func (p *Planner) ProposeConfigFix(ctx context.Context, ticket, topologySummary, currentDiff string, failures []netdryrun.CheckOutcome, nodeConfigs map[string]string) ([]corpus.Edit, string, error) {
	fix, err := p.ProposeConfigFixWithUsage(ctx, ticket, topologySummary, currentDiff, failures, nodeConfigs)
	return fix.Edits, fix.Summary, err
}

// ProposeConfigFixWithUsage also returns provider metadata for the remediation call.
func (p *Planner) ProposeConfigFixWithUsage(ctx context.Context, ticket, topologySummary, currentDiff string, failures []netdryrun.CheckOutcome, nodeConfigs map[string]string) (ConfigFix, error) {
	if p == nil || p.client == nil {
		return ConfigFix{}, fmt.Errorf("planner client is not configured")
	}
	var b strings.Builder
	b.WriteString("TICKET:\n" + strings.TrimSpace(ticket) + "\n\n")
	if strings.TrimSpace(topologySummary) != "" {
		b.WriteString("TOPOLOGY:\n" + strings.TrimSpace(topologySummary) + "\n\n")
	}
	if strings.TrimSpace(currentDiff) != "" {
		b.WriteString("CURRENT CONFIG DIFF:\n" + strings.TrimSpace(currentDiff) + "\n\n")
	}
	b.WriteString("LOCALIZED NETDRYRUN FAILURES:\n")
	for _, f := range failures {
		fmt.Fprintf(&b, "- [%s] %s -- %s\n", f.Status, f.Check, f.Reason)
	}
	if len(nodeConfigs) > 0 {
		b.WriteString("\nRELEVANT CONFIGS:\n")
		nodes := make([]string, 0, len(nodeConfigs))
		for node := range nodeConfigs {
			nodes = append(nodes, node)
		}
		sort.Strings(nodes)
		for _, node := range nodes {
			fmt.Fprintf(&b, "--- %s.conf ---\n%s\n", node, strings.TrimSpace(nodeConfigs[node]))
		}
	}

	userPrompt := b.String()
	raw, usage, err := p.complete(ctx, fixSystemPrompt, userPrompt)
	if err != nil {
		return ConfigFix{Usage: usage}, fmt.Errorf("config fix completion: %w", err)
	}
	fix, err := parseFixOutput(raw)
	if err == nil {
		fix.Usage = usage
		return fix, nil
	}
	if errors.Is(err, errZeroEdits) {
		// A deliberate "no config fix" answer is not retried.
		return ConfigFix{Summary: fix.Summary, Usage: usage}, err
	}

	// One retry for an empty, truncated or unparseable answer, with the same inputs.
	retryPrompt := userPrompt + "\n\nYOUR PREVIOUS ANSWER WAS EMPTY, TRUNCATED OR NOT VALID JSON (" + truncateReason(err) + "). Return ONLY the complete JSON object, keep it compact, no prose."
	raw2, usage2, err2 := p.complete(ctx, fixSystemPrompt, retryPrompt)
	var extra []schema.NexusUsage
	if usage2 != nil {
		extra = append(extra, *usage2)
	}
	if err2 != nil {
		return ConfigFix{Usage: usage, ExtraUsage: extra}, fmt.Errorf("config fix retry after %v: %w", err, err2)
	}
	fix, err2 = parseFixOutput(raw2)
	fix.Usage, fix.ExtraUsage = usage, extra
	if err2 != nil {
		return ConfigFix{Summary: fix.Summary, Usage: usage, ExtraUsage: extra}, fmt.Errorf("fix output invalid twice: %v; retry: %w", err, err2)
	}
	return fix, nil
}

var errZeroEdits = errors.New("fix proposal contained zero edits")

// parseFixOutput validates a raw config-fix answer.
func parseFixOutput(raw string) (ConfigFix, error) {
	jsonBlob, err := extractJSONObject(raw)
	if err != nil {
		return ConfigFix{}, fmt.Errorf("parse fix output: %w", err)
	}
	var resp rawFixResponse
	if err := json.Unmarshal([]byte(jsonBlob), &resp); err != nil {
		return ConfigFix{}, fmt.Errorf("decode fix json: %w", err)
	}
	if len(resp.Edits) == 0 {
		return ConfigFix{Summary: resp.Summary}, errZeroEdits
	}
	for i, e := range resp.Edits {
		if strings.TrimSpace(e.Node) == "" || (e.Replace == "" && e.Append == "") {
			return ConfigFix{}, fmt.Errorf("edit[%d]: invalid edit payload", i)
		}
	}
	return ConfigFix{Summary: resp.Summary, Edits: resp.Edits}, nil
}

// normalizeInjectForm resolves an inject_routes block that mixes Netdryrun's two
// mutually exclusive forms ({node, prefixes} and {node, count, from}), which
// `netdryrun validate` refuses. When a scenario check names one of the explicit
// prefixes, the explicit list is what the scenario tests and count/from are dropped;
// otherwise the count form (a volume test such as a prefix-limit flood) is kept and
// the explicit list is dropped. The choice is recorded in the item's rationale.
func normalizeInjectForm(item *PlannedCheck) {
	if item.Scenario == nil || item.Scenario.InjectRoutes == nil {
		return
	}
	inj := item.Scenario.InjectRoutes
	if len(inj.Prefixes) == 0 || inj.Count <= 0 {
		return
	}
	named := make(map[string]bool, len(inj.Prefixes))
	for _, p := range inj.Prefixes {
		named[strings.TrimSpace(p)] = true
	}
	keepPrefixes := false
	for _, chk := range item.Scenario.Checks {
		if named[strings.TrimSpace(chk.Prefix)] {
			keepPrefixes = true
			break
		}
		for _, o := range chk.Only {
			if named[strings.TrimSpace(o)] {
				keepPrefixes = true
				break
			}
		}
	}
	var note string
	if keepPrefixes || strings.TrimSpace(inj.From) == "" {
		inj.Count, inj.From = 0, ""
		note = "[normalized: inject_routes mixed prefixes and count; kept the explicit prefixes the checks name]"
	} else {
		inj.Prefixes = nil
		note = "[normalized: inject_routes mixed prefixes and count; kept count/from as a volume test]"
	}
	item.Rationale = strings.TrimSpace(item.Rationale + " " + note)
}

// normalizeIgnoredHold removes hold only where Netdryrun v0.4.3 reports that it
// would be ignored. Post-convergence holds are preserved unchanged.
func normalizeIgnoredHold(item *PlannedCheck) {
	if item.Check != nil {
		normalizeCheckHold(item.Check)
	}
	if item.Scenario != nil {
		for i := range item.Scenario.Checks {
			normalizeCheckHold(&item.Scenario.Checks[i])
		}
	}
}

func normalizeCheckHold(check *schema.CheckSpec) {
	if check.Hold == 0 {
		return
	}
	allowed := false
	switch check.Type {
	case "bgp_session":
		allowed = check.State != "" && check.State != "established"
	case "bgp_prefixes":
		allowed = check.Max != nil || len(check.Only) > 0
	case "route":
		allowed = check.Present != nil && !*check.Present
	case "bgp_route":
		allowed = check.ASPath != "" || check.NextHop != "" || len(check.Communities) > 0 || len(check.WithoutCommunities) > 0 ||
			(check.Present != nil && !*check.Present)
	}
	if !allowed {
		check.Hold = 0
	}
}

// Validate checks a single PlannedCheck independent of top-level spec assembly.
func (c PlannedCheck) Validate() error {
	if (c.Check == nil) == (c.Scenario == nil) {
		return fmt.Errorf("must set exactly one of check or scenario")
	}
	if c.Check != nil {
		return netdryrun.ValidateCheck(*c.Check, "check")
	}
	return netdryrun.ValidateScenario(*c.Scenario, "scenario")
}

// ToSpec builds a standalone schema.Spec for pre-change baseline verification.
// Scenarios require a passing top-level anchor check because Netdryrun v0.4.3 rejects empty top-level checks.
func (c PlannedCheck) ToSpec(labFile string, timeout int, anchor *schema.CheckSpec) (schema.Spec, error) {
	if err := c.Validate(); err != nil {
		return schema.Spec{}, err
	}
	spec := schema.Spec{
		Lab:     labFile,
		Timeout: timeout,
	}
	if c.Check != nil {
		spec.Checks = []schema.CheckSpec{*c.Check}
		return spec, nil
	}
	if anchor == nil {
		return schema.Spec{}, fmt.Errorf("scenario check requires a top-level steady-state anchor check for netdryrun validate")
	}
	spec.Checks = []schema.CheckSpec{*anchor}
	spec.Scenarios = []schema.ScenarioSpec{*c.Scenario}
	return spec, nil
}

// ToCandidate converts a steady-state PlannedCheck into a schema.CandidateCheck with rendered YAML.
func (c PlannedCheck) ToCandidate(labFile string, timeout int) (schema.CandidateCheck, schema.Spec, error) {
	return c.ToCandidateWithAnchor(labFile, timeout, nil)
}

// ToCandidateWithAnchor converts a PlannedCheck (including scenarios via anchor) into a schema.CandidateCheck.
func (c PlannedCheck) ToCandidateWithAnchor(labFile string, timeout int, anchor *schema.CheckSpec) (schema.CandidateCheck, schema.Spec, error) {
	spec, err := c.ToSpec(labFile, timeout, anchor)
	if err != nil {
		return schema.CandidateCheck{}, schema.Spec{}, err
	}
	yml, err := netdryrun.RenderYAML(spec)
	if err != nil {
		return schema.CandidateCheck{}, schema.Spec{}, err
	}
	typ := "scenario"
	if c.Check != nil {
		typ = c.Check.Type
	}
	return schema.CandidateCheck{
		ID:          c.ID,
		Kind:        c.Kind,
		Type:        typ,
		Description: c.Description,
		Rationale:   c.Rationale,
		YAMLBlock:   yml,
	}, spec, nil
}

// AssembleSpec merges multiple validated PlannedChecks into a single netdryrun.yml Spec.
func AssembleSpec(labFile string, timeout int, items []PlannedCheck) (schema.Spec, error) {
	if strings.TrimSpace(labFile) == "" {
		labFile = defaultLabFile
	}
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	spec := schema.Spec{
		Lab:     labFile,
		Timeout: timeout,
	}
	for _, item := range items {
		if item.Check != nil {
			spec.Checks = append(spec.Checks, *item.Check)
		} else if item.Scenario != nil {
			spec.Scenarios = append(spec.Scenarios, *item.Scenario)
		}
	}
	if err := netdryrun.ValidateSpec(spec); err != nil {
		return schema.Spec{}, err
	}
	return spec, nil
}

func buildPlanPrompt(in PlanInput) string {
	var b strings.Builder
	if strings.TrimSpace(in.TicketID) != "" {
		fmt.Fprintf(&b, "TICKET_ID: %s\n", in.TicketID)
	}
	b.WriteString("TICKET:\n" + strings.TrimSpace(in.Ticket) + "\n\n")
	if strings.TrimSpace(in.TopologySummary) != "" {
		b.WriteString("TOPOLOGY SUMMARY:\n" + strings.TrimSpace(in.TopologySummary) + "\n\n")
	}
	b.WriteString("CONFIG DIFF:\n" + strings.TrimSpace(in.Diff) + "\n")
	return b.String()
}

func extractJSONObject(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("empty model output")
	}
	// Strip optional markdown code fences while keeping brace extraction resilient.
	if strings.HasPrefix(s, "```") {
		if idx := strings.IndexByte(s, '\n'); idx >= 0 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end >= 0 {
			s = s[:end]
		}
		s = strings.TrimSpace(s)
	}
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start < 0 || end <= start {
		return "", fmt.Errorf("no JSON object delimiters found")
	}
	return s[start : end+1], nil
}
