package cardsvg

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/filter"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/pipeline"
	"github.com/gokunguru/changetwin/internal/schema"
)

func sampleResult() pipeline.Result {
	return pipeline.Result{
		CaseID:          "check-diff",
		Ticket:          `Change <script>alert(1)</script> policy & "onerror=" check`,
		ChangeDiff:      "--- a/configs/edge1.conf\n+++ b/configs/edge1.conf\n@@\n-ip prefix-list A permit 10.0.0.0/8\n+ip prefix-list A permit 0.0.0.0/0 le 32\n",
		Outcome:         pipeline.OutcomeFixedReadyForApproval,
		Safe:            true,
		ValidatedSHA256: "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
		Intent:          schema.Intent{Summary: "Widen the filter"},
		BaselineAudits: []pipeline.BaselineAudit{
			{Decision: filter.Decision{Keep: true}},
		},
		InitialCandidateResult: netdryrun.RunResult{ExitCode: 1, Passed: 4, Failed: 1},
		CandidateResult:        netdryrun.RunResult{ExitCode: 0, Passed: 5, Failed: 0},
		FixAttempts: []pipeline.FixAttempt{{
			Attempt: 1,
			Summary: "Restore filter",
			Edits:   []corpus.Edit{{Node: "edge1", Replace: "a", With: "b"}},
			Result:  netdryrun.RunResult{ExitCode: 0, Passed: 5},
		}},
		NexusCalls: []schema.NexusUsage{},
	}
}

func TestRenderWellFormedAndSelfContained(t *testing.T) {
	res := sampleResult()
	res.Outcome = pipeline.OutcomeEscalateHumanReview
	res.Safe = false
	res.CandidateResult = netdryrun.RunResult{
		ExitCode: 1, Passed: 3, Failed: 2,
		Failures: []netdryrun.CheckOutcome{{
			Status: "FAIL", Scenario: "customer flood", Check: "no leak at transit",
			Reason: "unexpectedly present via bgp",
		}},
	}
	res.NexusCalls = []schema.NexusUsage{{ResolvedModel: "m1", TotalTokens: 1234}}

	svg := Render(res)

	// Must be well-formed XML.
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("SVG is not well-formed XML: %v\n%s", err, svg)
		}
	}
	if !strings.Contains(svg, `width="900" height="420"`) {
		t.Errorf("unexpected dimensions")
	}
	if !strings.Contains(svg, "UNSAFE — BLOCKED") {
		t.Errorf("SVG missing blocked banner")
	}
	if strings.Contains(svg, "AUTO-REMEDIATED") {
		t.Errorf("blocked SVG should not show remediated banner")
	}
	for _, want := range []string{
		"CHECKS KEPT",
		"CHECKS REJECTED",
		"INITIAL PASS / FAIL",
		"FIX ATTEMPTS",
		"NEXUS CALLS",
		"1234 tokens",
		"TRIGGERING FAILURE",
		"no leak at transit",
		"abcdef0123456789…",
		"ip prefix-list A permit 0.0.0.0/0 le 32",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q", want)
		}
	}
	for _, forbidden := range []string{"<script", "<image", "href=", "url(", "@import"} {
		if strings.Contains(svg, forbidden) {
			t.Errorf("SVG contains forbidden or unescaped content %q", forbidden)
		}
	}
	if !strings.Contains(svg, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Errorf("ticket was not XML-escaped: %s", svg)
	}
	if !strings.Contains(svg, "&amp;") || !strings.Contains(svg, "&#34;") {
		t.Errorf("special characters were not XML-escaped")
	}
}

func TestRenderVerdictBannersAndSafeState(t *testing.T) {
	cases := []struct {
		outcome pipeline.Outcome
		title   string
		color   string
	}{
		{pipeline.OutcomeReadyForApproval, "READY FOR HUMAN APPROVAL", "#146c43"},
		{pipeline.OutcomeFixedReadyForApproval, "AUTO-REMEDIATED — READY FOR REVIEW", "#0b6e75"},
		{pipeline.OutcomeEscalateHumanReview, "UNSAFE — BLOCKED", "#a61b1b"},
		{pipeline.OutcomeEscalateScopeAmbiguity, "SCOPE AMBIGUITY — ESCALATED", "#a35a00"},
		{pipeline.OutcomeInconclusive, "INCONCLUSIVE", "#5c667a"},
		{pipeline.OutcomeEscalateNoValidChecks, "INCONCLUSIVE", "#5c667a"},
	}
	for _, tc := range cases {
		svg := Render(pipeline.Result{Outcome: tc.outcome, Ticket: "t", ValidatedSHA256: "deadbeef"})
		if !strings.Contains(svg, tc.title) || !strings.Contains(svg, `fill="`+tc.color+`"`) {
			t.Errorf("outcome %s: missing title %q or color %q", tc.outcome, tc.title, tc.color)
		}
	}
	safe := Render(pipeline.Result{Outcome: pipeline.OutcomeReadyForApproval, CandidateResult: netdryrun.RunResult{Passed: 10}})
	if !strings.Contains(safe, "none — all validated checks passed") {
		t.Errorf("safe card should show no triggering failure")
	}
	if !strings.Contains(safe, "none") || !strings.Contains(safe, "SHA-256 CHECK LOCK") {
		t.Errorf("missing lock box fallback")
	}
}
