package schema

// Spec mirrors a netdryrun.yml v0.4.3 declarative validation suite.
type Spec struct {
	Lab       string         `json:"lab,omitempty"`
	Timeout   int            `json:"timeout,omitempty"`
	Checks    []CheckSpec    `json:"checks,omitempty"`
	Scenarios []ScenarioSpec `json:"scenarios,omitempty"`
}

// CheckSpec describes a single steady-state or scenario check in netdryrun.yml.
type CheckSpec struct {
	Type     string   `json:"type"`
	Name     string   `json:"name,omitempty"`
	Node     string   `json:"node"`
	Neighbor string   `json:"neighbor,omitempty"`
	AFI      string   `json:"afi,omitempty"`
	Min      *int     `json:"min,omitempty"`
	Max      *int     `json:"max,omitempty"`
	Hold     int      `json:"hold,omitempty"`
	Only     []string `json:"only,omitempty"`
	Prefix   string   `json:"prefix,omitempty"`
	Protocol string   `json:"protocol,omitempty"`
	Present  *bool    `json:"present,omitempty"`
	Active   *bool    `json:"active,omitempty"`
	Source   string   `json:"source,omitempty"`
	Target   string   `json:"target,omitempty"`
	ASPath   string   `json:"as_path,omitempty"`
	NextHop  string   `json:"next_hop,omitempty"`
	// Communities / WithoutCommunities apply to bgp_route only (best-path attributes).
	Communities        []string `json:"communities,omitempty"`
	WithoutCommunities []string `json:"without_communities,omitempty"`
	State              string   `json:"state,omitempty"`
}

// ScenarioSpec defines a fault-injection scenario (link_down or FRR inject_routes)
// paired with assertions evaluated while the fault is active.
type ScenarioSpec struct {
	Name         string            `json:"name"`
	LinkDown     *LinkDownSpec     `json:"link_down,omitempty"`
	InjectRoutes *InjectRoutesSpec `json:"inject_routes,omitempty"`
	Checks       []CheckSpec       `json:"checks"`
}

// LinkDownSpec disables an interface on a node during a scenario.
type LinkDownSpec struct {
	Node      string `json:"node"`
	Interface string `json:"interface"`
}

// InjectRoutesSpec injects extra BGP routes from an FRR node during a scenario.
type InjectRoutesSpec struct {
	Node     string   `json:"node"`
	Count    int      `json:"count,omitempty"`
	From     string   `json:"from,omitempty"`
	Prefixes []string `json:"prefixes,omitempty"`
	ASPath   []int    `json:"as_path,omitempty"`
}
