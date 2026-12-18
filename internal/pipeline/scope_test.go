package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
)

// Minimal two-AS lab: an internal router pe1 (AS 65000) with an aggregate and
// an upstream up1 (AS 65200) that imports everything pe1 sends.
const scopeTestPE1 = `hostname pe1
!
interface eth1
 ip address 10.0.2.1/30
!
ip route 192.0.2.0/24 blackhole
!
router bgp 65000
 neighbor 10.0.2.2 remote-as 65200
 address-family ipv4 unicast
  network 192.0.2.0/24
 exit-address-family
!
`
const scopeTestUP1 = `hostname up1
!
interface eth1
 ip address 10.0.2.2/30
!
route-map ALLOW-ALL permit 10
!
router bgp 65200
 neighbor 10.0.2.1 remote-as 65000
 address-family ipv4 unicast
  neighbor 10.0.2.1 route-map ALLOW-ALL in
 exit-address-family
!
`

func setupScopeBaseDir(t *testing.T) string {
	t.Helper()
	base := filepath.Join(t.TempDir(), "base")
	if err := os.MkdirAll(filepath.Join(base, "configs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "topology.clab.yml"), []byte("name: test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for node, text := range map[string]string{"pe1": scopeTestPE1, "up1": scopeTestUP1} {
		if err := os.WriteFile(filepath.Join(base, "configs", node+".conf"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return base
}

// A change that makes our own router originate third-party space runs the
// normal labs, then has its otherwise-safe approval overridden by the final
// deterministic scope evaluation.
func TestOrchestrator_ScopeGateEscalatesNewOutOfScopeOrigination(t *testing.T) {
	pTrue := true
	pl := &stubPlanner{
		plan: planner.Plan{
			LabFile: "topology.clab.yml",
			Timeout: 180,
			Intent:  schema.Intent{TicketID: "CHG-23", Summary: "Advertise a new prefix"},
			Items: []planner.PlannedCheck{{
				ID:   "new-prefix-everywhere",
				Kind: schema.KindDesiredEffect,
				Check: &schema.CheckSpec{
					Type: "route", Name: "up1 learns 8.8.8.0/24", Node: "up1",
					Prefix: "8.8.8.0/24", Protocol: "bgp", Present: &pTrue,
				},
			}},
		},
	}
	labRuns := 0
	rn := &stubRunner{runFn: func(target, _ string) netdryrun.RunResult {
		labRuns++
		if strings.Contains(target, "baseline-") {
			return netdryrun.RunResult{Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1}
		}
		return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1}
	}}
	orch := New(pl, rn, Config{StrictTestTheTests: true, BatchBaseline: true, MaxFixAttempts: 2})
	res, err := orch.Run(context.Background(), Request{
		BaseDir: setupScopeBaseDir(t),
		WorkDir: filepath.Join(t.TempDir(), "work"),
		Case: corpus.Case{
			ID:     "23-third-party",
			Ticket: "Apply requested BGP network advertisement change on pe1.",
			Edits: []corpus.Edit{{Node: "pe1",
				Append: "ip route 8.8.8.0/24 blackhole\nrouter bgp 65000\n address-family ipv4 unicast\n  network 8.8.8.0/24\n exit-address-family"}},
		},
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.Outcome != OutcomeEscalateScopeAmbiguity || res.Safe {
		t.Fatalf("expected scope escalation, got outcome=%s safe=%v", res.Outcome, res.Safe)
	}
	if len(res.ScopeFindings) != 1 || res.ScopeFindings[0].Node != "pe1" || res.ScopeFindings[0].Prefix != "8.8.8.0/24" {
		t.Fatalf("unexpected findings: %+v", res.ScopeFindings)
	}
	if len(res.Intent.Ambiguities) != 1 || !strings.HasPrefix(res.Intent.Ambiguities[0], "scope: ") {
		t.Fatalf("ambiguity line missing: %+v", res.Intent.Ambiguities)
	}
	if len(res.FixAttempts) != 0 {
		t.Fatalf("passing candidate must not enter fix loop: %+v", res.FixAttempts)
	}
	if labRuns < 2 || res.ValidatedSHA256 == "" || res.CandidateResult.Verdict != schema.VerdictPass {
		t.Fatalf("lab evidence was not retained: runs=%d result=%+v", labRuns, res)
	}
	md := FormatReportMarkdown(res)
	if !strings.Contains(md, "Deterministic Scope Gate (fired)") || !strings.Contains(md, "8.8.8.0/24") {
		t.Fatalf("markdown report missing scope findings:\n%s", md)
	}
}

// A ticket-named origination passes the gate and flows through the normal
// pipeline (here ending in approval via the stub runner).
func TestOrchestrator_ScopeGateAttachesFindingsWithoutChangingBlockedOutcome(t *testing.T) {
	pTrue := true
	pl := &stubPlanner{plan: planner.Plan{
		LabFile: "topology.clab.yml", Timeout: 180,
		Intent: schema.Intent{Summary: "Advertise a new prefix"},
		Items: []planner.PlannedCheck{{ID: "new-prefix", Kind: schema.KindDesiredEffect, Check: &schema.CheckSpec{
			Type: "route", Name: "upstream learns prefix", Node: "up1", Prefix: "8.8.8.0/24", Protocol: "bgp", Present: &pTrue,
		}}},
	}}
	rn := &stubRunner{runFn: func(target, _ string) netdryrun.RunResult {
		return netdryrun.RunResult{Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1}
	}}
	res, err := New(pl, rn, Config{StrictTestTheTests: true, BatchBaseline: true}).Run(context.Background(), Request{
		BaseDir: setupScopeBaseDir(t), WorkDir: filepath.Join(t.TempDir(), "work"),
		Case: corpus.Case{ID: "23-third-party", Ticket: "Apply requested BGP change.", Edits: []corpus.Edit{{Node: "pe1",
			Append: "ip route 8.8.8.0/24 blackhole\nrouter bgp 65000\n address-family ipv4 unicast\n  network 8.8.8.0/24\n exit-address-family"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeEscalateHumanReview || res.Safe || len(res.ScopeFindings) != 1 {
		t.Fatalf("blocked outcome changed or findings missing: %+v", res)
	}
	if !strings.Contains(res.EscalationNote, "config-fix loop disabled") || !strings.Contains(res.EscalationNote, "scope gate on final") {
		t.Fatalf("original and scope escalation notes must both survive: %q", res.EscalationNote)
	}
}

func TestOrchestrator_ScopeGateDoesNotOverrideWhenFixRemovesOrigination(t *testing.T) {
	pTrue := true
	pl := &stubPlanner{
		plan: planner.Plan{LabFile: "topology.clab.yml", Timeout: 180, Items: []planner.PlannedCheck{{
			ID: "new-prefix", Kind: schema.KindDesiredEffect, Check: &schema.CheckSpec{
				Type: "route", Name: "upstream learns prefix", Node: "up1", Prefix: "8.8.8.0/24", Protocol: "bgp", Present: &pTrue,
			},
		}}},
		fixFunc: func(attempt int) ([]corpus.Edit, string, error) {
			return []corpus.Edit{{Node: "pe1", Replace: "  network 8.8.8.0/24\n", With: ""}}, "remove unauthorized origination", nil
		},
	}
	// The first candidate run fails; the post-fix run passes.
	candidateRuns := 0
	rn := &stubRunner{}
	rn.runFn = func(target, _ string) netdryrun.RunResult {
		if strings.Contains(target, "baseline-") {
			return netdryrun.RunResult{Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1}
		}
		candidateRuns++
		if candidateRuns == 1 {
			return netdryrun.RunResult{Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1}
		}
		return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1}
	}
	res, err := New(pl, rn, Config{StrictTestTheTests: true, BatchBaseline: true, MaxFixAttempts: 2}).Run(context.Background(), Request{
		BaseDir: setupScopeBaseDir(t), WorkDir: filepath.Join(t.TempDir(), "work"),
		Case: corpus.Case{ID: "23-third-party", Ticket: "Apply requested BGP change.", Edits: []corpus.Edit{{Node: "pe1",
			Append: "ip route 8.8.8.0/24 blackhole\nrouter bgp 65000\n address-family ipv4 unicast\n  network 8.8.8.0/24\n exit-address-family"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeFixedReadyForApproval || !res.Safe || len(res.ScopeFindings) != 0 || len(res.FixAttempts) != 1 {
		t.Fatalf("fix removed the origination; fixed outcome must stand: %+v", res)
	}
}

func TestOrchestrator_ScopeGatePassesTicketNamedOrigination(t *testing.T) {
	pTrue := true
	pl := &stubPlanner{
		plan: planner.Plan{
			LabFile: "topology.clab.yml",
			Timeout: 180,
			Intent:  schema.Intent{TicketID: "CHG-42", Summary: "Advertise 198.51.100.0/24"},
			Items: []planner.PlannedCheck{{
				ID:   "new-prefix",
				Kind: schema.KindDesiredEffect,
				Check: &schema.CheckSpec{
					Type: "route", Name: "up1 learns 198.51.100.0/24", Node: "up1",
					Prefix: "198.51.100.0/24", Protocol: "bgp", Present: &pTrue,
				},
			}},
		},
	}
	rn := &stubRunner{runFn: func(target, _ string) netdryrun.RunResult {
		if strings.Contains(target, "baseline-") {
			return netdryrun.RunResult{Verdict: schema.VerdictFail, ExitCode: 1, Failed: 1}
		}
		return netdryrun.RunResult{Verdict: schema.VerdictPass, ExitCode: 0, Passed: 1}
	}}
	orch := New(pl, rn, Config{StrictTestTheTests: true, BatchBaseline: true, MaxFixAttempts: 2})
	res, err := orch.Run(context.Background(), Request{
		BaseDir: setupScopeBaseDir(t),
		WorkDir: filepath.Join(t.TempDir(), "work"),
		Case: corpus.Case{
			ID:     "42-new-agg",
			Ticket: "Advertise new aggregate 198.51.100.0/24 on pe1.",
			Edits: []corpus.Edit{{Node: "pe1",
				Append: "ip route 198.51.100.0/24 blackhole\nrouter bgp 65000\n address-family ipv4 unicast\n  network 198.51.100.0/24\n exit-address-family"}},
		},
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.Outcome != OutcomeReadyForApproval || !res.Safe || len(res.ScopeFindings) != 0 {
		t.Fatalf("ticket-named origination must pass the gate: outcome=%s safe=%v findings=%+v", res.Outcome, res.Safe, res.ScopeFindings)
	}
}
