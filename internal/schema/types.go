// Package schema defines ChangeTwin's structured change intent, candidate
// Netdryrun checks, and Netdryrun verdict codes.
package schema

// CheckKind distinguishes existing safety invariants from new intended effects.
type CheckKind string

const (
	// KindProtection checks an invariant that must hold both before and after the change.
	KindProtection CheckKind = "protection"
	// KindDesiredEffect checks an intended change outcome that should fail before and pass after.
	KindDesiredEffect CheckKind = "desired_effect"
)

// Verdict maps Netdryrun's documented CLI exit codes.
type Verdict int

const (
	VerdictPass         Verdict = 0
	VerdictFail         Verdict = 1
	VerdictNotTested    Verdict = 2
	VerdictInconclusive Verdict = 3
)

// Intent captures structured requirements extracted from a change ticket and diff.
type Intent struct {
	TicketID          string   `json:"ticket_id"`
	Summary           string   `json:"summary"`
	ProtectedFlows    []string `json:"protected_flows"`
	DesiredEffects    []string `json:"desired_effects"`
	Ambiguities       []string `json:"ambiguities"`
	TargetDevicesHint []string `json:"target_devices_hint"`
}

// NexusUsage records the resolved model and token accounting returned by one
// Fireworks chat completion. Zero values mean the provider omitted that field.
type NexusUsage struct {
	ResolvedModel    string `json:"resolved_model,omitempty"`
	PromptTokens     int    `json:"prompt_tokens,omitempty"`
	CompletionTokens int    `json:"completion_tokens,omitempty"`
	CachedTokens     int    `json:"cached_tokens,omitempty"`
	TotalTokens      int    `json:"total_tokens,omitempty"`
}

// CandidateCheck represents one executable validation candidate proposed for Netdryrun.
type CandidateCheck struct {
	ID          string    `json:"id"`
	Kind        CheckKind `json:"kind"`
	Type        string    `json:"type"` // e.g. ping, route, bgp_prefixes, inject_routes
	Description string    `json:"description"`
	Rationale   string    `json:"rationale"`
	YAMLBlock   string    `json:"yaml_block"`
}
