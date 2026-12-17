package netdryrun

import (
	"context"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/schema"
)

func intPtr(v int) *int    { return &v }
func boolPtr(v bool) *bool { return &v }

type mockExecutor struct {
	wantArgs []string
	output   string
	exitCode int
	err      error
}

func (m *mockExecutor) Run(_ context.Context, _ string, args ...string) (string, int, error) {
	m.wantArgs = args
	return m.output, m.exitCode, m.err
}

func TestRenderYAML_AndValidateSpec(t *testing.T) {
	spec := schema.Spec{
		Lab:     "topology.clab.yml",
		Timeout: 90,
		Checks: []schema.CheckSpec{
			{
				Type:     "bgp_prefixes",
				Name:     "up1 max 2 prefixes",
				Node:     "up1",
				Neighbor: "10.0.2.1",
				AFI:      "ipv4-unicast",
				Min:      intPtr(2),
				Max:      intPtr(2),
				Only:     []string{"10.100.0.0/24", "192.0.2.0/24"},
			},
			{
				Type:     "route",
				Name:     "no default leak to peer1",
				Node:     "peer1",
				Prefix:   "0.0.0.0/0",
				Protocol: "bgp",
				Present:  boolPtr(false),
			},
			{
				Type:   "ping",
				Node:   "ce1",
				Source: "10.100.0.1",
				Target: "203.0.113.1",
			},
		},
		Scenarios: []schema.ScenarioSpec{
			{
				Name: "customer prefix flood tests max-prefix",
				InjectRoutes: &schema.InjectRoutesSpec{
					Node:  "ce1",
					Count: 200,
					From:  "10.100.16.0/24",
				},
				Checks: []schema.CheckSpec{
					{
						Type:     "bgp_prefixes",
						Node:     "pe1",
						Neighbor: "10.0.1.2",
						Max:      intPtr(100),
						Hold:     20,
					},
				},
			},
			{
				Name: "peer sends third-party prefix",
				InjectRoutes: &schema.InjectRoutesSpec{
					Node:     "peer1",
					Prefixes: []string{"10.100.0.0/25", "8.8.8.0/24"},
					ASPath:   []int{65400},
				},
				Checks: []schema.CheckSpec{
					{
						Type:     "route",
						Node:     "pe2",
						Prefix:   "8.8.8.0/24",
						Protocol: "bgp",
						Present:  boolPtr(false),
					},
				},
			},
		},
	}

	yml, err := RenderYAML(spec)
	if err != nil {
		t.Fatalf("RenderYAML returned error: %v", err)
	}

	mustContain := []string{
		"lab: topology.clab.yml",
		"timeout: 90",
		"type: bgp_prefixes",
		"- 10.100.0.0/24",
		"present: false",
		"hold: 20",
		`inject_routes: {node: ce1, count: 200, from: 10.100.16.0/24}`,
		`inject_routes: {node: peer1, prefixes: [10.100.0.0/25, 8.8.8.0/24], as_path: [65400]}`,
	}
	for _, want := range mustContain {
		if !strings.Contains(yml, want) {
			t.Fatalf("rendered YAML missing %q:\n%s", want, yml)
		}
	}
}

func TestValidateSpec_RejectsInvalidSpecs(t *testing.T) {
	bad := []schema.Spec{
		{},                         // missing lab
		{Lab: "topology.clab.yml"}, // no checks/scenarios
		{
			Lab:    "topology.clab.yml",
			Checks: []schema.CheckSpec{{Type: "unknown_check", Node: "r1"}},
		},
		{
			Lab:    "topology.clab.yml",
			Checks: []schema.CheckSpec{{Type: "ping", Node: "r1", Source: "10.0.0.1"}}, // missing target
		},
		{
			Lab:    "topology.clab.yml",
			Checks: []schema.CheckSpec{{Type: "bgp_session", Node: "r1", Neighbor: "10.0.0.1", Hold: -1}}, // negative hold
		},
		{
			Lab: "topology.clab.yml",
			Scenarios: []schema.ScenarioSpec{
				{
					Name:         "scenario without top-level checks",
					InjectRoutes: &schema.InjectRoutesSpec{Node: "ce1", Count: 50, From: "10.100.16.0/24"},
					Checks:       []schema.CheckSpec{{Type: "bgp_session", Node: "pe1", Neighbor: "10.0.1.2"}},
				},
			},
		},
		{
			Lab:    "topology.clab.yml",
			Checks: []schema.CheckSpec{{Type: "bgp_session", Node: "pe1", Neighbor: "10.0.1.2"}},
			Scenarios: []schema.ScenarioSpec{
				{
					Name:         "bad inject",
					InjectRoutes: &schema.InjectRoutesSpec{Node: "ce1", Count: 50}, // missing from
					Checks:       []schema.CheckSpec{{Type: "bgp_session", Node: "pe1", Neighbor: "10.0.1.2"}},
				},
			},
		},
	}
	for i, s := range bad {
		if err := ValidateSpec(s); err == nil {
			t.Fatalf("case %d: expected validation error, got nil", i)
		}
	}
}

func TestParseOutput_RealObservedLogs(t *testing.T) {
	// Observed verbatim from netdryrun 0.4.3 runs on examples/frr-bgp-broken and examples/frr-bgp.
	brokenOut := `Netdryrun 0.4.3: 6 checks from examples/frr-bgp-broken/netdryrun.yml
  [PASS] r1: BGP session to 10.0.12.2 is established -- state is established (7.8s)
  [PASS] r1: route 192.168.3.0/24 via bgp is present -- active via bgp (7.8s)
  [FAIL] r1: route 0.0.0.0/0 via bgp is absent -- unexpectedly present via bgp (0.1s)
FAILED: 5 passed, 1 failed (6 checks)`

	res := ParseOutput(brokenOut, 1)
	if res.Verdict != schema.VerdictFail {
		t.Fatalf("got verdict %d, want %d", res.Verdict, schema.VerdictFail)
	}
	if res.Passed != 2 || res.Failed != 1 || len(res.Failures) != 1 {
		t.Fatalf("unexpected counts: passed=%d failed=%d failures=%d", res.Passed, res.Failed, len(res.Failures))
	}
	if res.Failures[0].Check != "r1: route 0.0.0.0/0 via bgp is absent" {
		t.Fatalf("unexpected failing check: %q", res.Failures[0].Check)
	}
	if res.Failures[0].Reason != "unexpectedly present via bgp" {
		t.Fatalf("unexpected failing reason: %q", res.Failures[0].Reason)
	}

	scenarioOut := `  [PASS] [r1-r2 link fails] r1: route 192.168.2.0/24 via bgp is present -- active via bgp (held 12s, 3 samples) (19.9s)`
	sRes := ParseOutput(scenarioOut, 0)
	if sRes.Verdict != schema.VerdictPass || len(sRes.Outcomes) != 1 || sRes.Outcomes[0].Scenario != "r1-r2 link fails" {
		t.Fatalf("failed to parse scenario outcome: %+v", sRes)
	}
}

func TestRunner_ValidateAndRun(t *testing.T) {
	mock := &mockExecutor{
		output:   "OK: examples/frr-bgp/netdryrun.yml (7 checks)",
		exitCode: 0,
	}
	r := NewRunner(mock)
	if err := r.Validate(context.Background(), "examples/frr-bgp"); err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	if len(mock.wantArgs) != 2 || mock.wantArgs[0] != "validate" {
		t.Fatalf("unexpected args: %v", mock.wantArgs)
	}

	mock.output = "  [FAIL] r1: route 0.0.0.0/0 via bgp is absent -- unexpectedly present via bgp (0.1s)"
	mock.exitCode = 1
	res, err := r.Run(context.Background(), "examples/frr-bgp-broken")
	if err != nil {
		t.Fatalf("Run failed on exit 1 verdict: %v", err)
	}
	if res.Verdict != schema.VerdictFail || len(res.Failures) != 1 {
		t.Fatalf("unexpected RunResult: %+v", res)
	}
}

func TestParseOutput_InconclusiveFailLines(t *testing.T) {
	// Captured from netdryrun 0.4.3 on the corpus v2 base lab (ce1 flood trips maximum-prefix).
	out := `  [PASS] pe1-ce1 up -- state is established (3.2s)
Scenario: ce1 flood
  [FAIL] [ce1 flood] up1 receives at most 51 -- inconclusive: the injected routes on ce1 did not all reach its BGP peers: 10.0.1.1 was not sent 10.100.16.0/24 (20.1s)
  [FAIL] [ce1 flood] peer1 receives at most 51 -- 122 ipv4-unicast prefixes accepted (0.1s)
`
	res := ParseOutput(out, 1)
	if len(res.Outcomes) != 3 {
		t.Fatalf("want 3 outcomes, got %+v", res.Outcomes)
	}
	if res.Outcomes[1].Status != "INCONCLUSIVE" || res.Outcomes[1].Scenario != "ce1 flood" {
		t.Fatalf("inconclusive line misparsed: %+v", res.Outcomes[1])
	}
	if res.Outcomes[2].Status != "FAIL" || res.Failed != 1 || len(res.Failures) != 1 || res.Passed != 1 {
		t.Fatalf("real failure must stay a failure: %+v", res)
	}
}

func TestRenderYAML_BGPRouteCommunitiesQuoted(t *testing.T) {
	spec := schema.Spec{Lab: "topology.clab.yml", Timeout: 90, Checks: []schema.CheckSpec{{
		Type: "bgp_route", Name: "pe2 customer route tagged", Node: "pe2", Prefix: "10.100.0.0/24",
		Communities: []string{"65000:100"}, WithoutCommunities: []string{"65000:200", "no-export"},
	}}}
	out, err := RenderYAML(spec)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`communities: ["65000:100"]`, `without_communities: ["65000:200", "no-export"]`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s in:\n%s", want, out)
		}
	}
	pFalse := false
	bad := []schema.CheckSpec{
		{Type: "bgp_route", Node: "pe2", Prefix: "10.100.0.0/24", Present: &pFalse, Communities: []string{"65000:100"}},
		{Type: "bgp_route", Node: "pe2", Prefix: "10.100.0.0/24", Communities: []string{"65000:100"}, WithoutCommunities: []string{"65000:100"}},
		{Type: "route", Node: "pe2", Prefix: "10.100.0.0/24", Protocol: "bgp", Communities: []string{"65000:100"}},
	}
	for i, chk := range bad {
		if err := ValidateCheck(chk, "check"); err == nil {
			t.Errorf("bad[%d] should be rejected: %+v", i, chk)
		}
	}
}
