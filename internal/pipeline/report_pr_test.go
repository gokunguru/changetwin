package pipeline

import (
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/filter"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
	"github.com/gokunguru/changetwin/internal/scope"
)

func TestFormatPRComment(t *testing.T) {
	res := Result{
		CaseID:          "check-diff",
		Ticket:          "Change <b>peer</b> policy",
		Outcome:         OutcomeFixedReadyForApproval,
		Safe:            true,
		ValidatedSHA256: "deadbeef",
		Intent: schema.Intent{
			Summary:     "Allow one prefix\nacross two lines",
			Ambiguities: []string{"Is 10.0.0.0/8 | 192.0.2.0/24 intended?"},
		},
		BaselineAudits: []BaselineAudit{
			{
				Check:    planner.PlannedCheck{ID: "keep-me", Kind: schema.KindProtection},
				Verdict:  schema.VerdictPass,
				Decision: filter.Decision{Keep: true, Reason: "protection invariant holds"},
			},
			{
				Check:    planner.PlannedCheck{ID: "bad|id", Kind: schema.KindDesiredEffect},
				Verdict:  schema.VerdictPass,
				Decision: filter.Decision{Keep: false, Reason: "already passes | weak\ncheck"},
			},
		},
		InitialCandidateResult: netdryrun.RunResult{
			ExitCode: 1, Passed: 1, Failed: 1,
			Failures: []netdryrun.CheckOutcome{{Status: "FAIL", Check: "reject | bogon", Reason: "unexpectedly present\nvia bgp"}},
		},
		CandidateResult: netdryrun.RunResult{ExitCode: 0, Passed: 2, Failed: 0},
		FixAttempts: []FixAttempt{{
			Attempt: 1,
			Summary: "Restore filter",
			Edits:   []corpus.Edit{{Node: "r1", Replace: "old\n", With: "new\n"}},
			Result:  netdryrun.RunResult{ExitCode: 0, Passed: 2},
		}},
	}
	got := FormatPRComment(res)
	wants := []string{
		"### 🛠️ ChangeTwin PR gate — `fixed_ready_for_human_approval`",
		"**Verdict:** fixed_ready_for_human_approval · safe: `true` · validated checks SHA-256: `deadbeef`",
		"**Intent:** Allow one prefix across two lines",
		"Is 10.0.0.0/8 \\| 192.0.2.0/24 intended?",
		"**Test the tests** (unmodified pre-change baseline): 1 kept, 1 rejected",
		"| KEPT | `keep-me` | protection | 0 | protection invariant holds |",
		"| REJECTED | `bad\\|id` | desired\\_effect | 0 | already passes \\| weak check |",
		"**Netdryrun initial candidate:** exit 1 · 1 passed · 1 failed",
		"**[FAIL]** `reject \\| bogon` — unexpectedly present via bgp",
		"**Netdryrun final candidate:** exit 0 · 2 passed · 0 failed",
		"**Bounded config remediation** (validated checks unchanged):",
		"```diff\n--- a/configs/r1.conf\n+++ b/configs/r1.conf\n@@\n-old\n+new\n```",
		"**Validated checks SHA-256:** `deadbeef`",
		"**Human approval required.**",
	}
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("PR comment missing %q\n---\n%s", want, got)
		}
	}
	for _, bad := range []string{"bad|id", "already passes | weak", "reject | bogon", "unexpectedly present\nvia bgp"} {
		if strings.Contains(got, bad) {
			t.Errorf("PR comment contains unescaped table content %q", bad)
		}
	}
}

func TestFormatPRCommentEscapesMarkdownInjection(t *testing.T) {
	payload := "![status](https://example.invalid/x)"
	res := Result{
		Outcome:        OutcomeEscalateHumanReview,
		Intent:         schema.Intent{Summary: payload, Ambiguities: []string{"<!-- hide following content"}},
		GuardNote:      payload,
		EscalationNote: payload,
		BaselineAudits: []BaselineAudit{{
			Check:    planner.PlannedCheck{ID: `bad\|id`, Kind: schema.KindProtection},
			Decision: filter.Decision{Reason: payload},
		}},
		CandidateResult: netdryrun.RunResult{Failures: []netdryrun.CheckOutcome{{Status: "FAIL", Check: "check", Reason: payload}}},
		FixAttempts:     []FixAttempt{{Attempt: 1, Summary: payload}},
	}
	got := FormatPRComment(res)
	if strings.Contains(got, payload) || strings.Contains(got, "<!--") {
		t.Fatalf("PR comment contains active Markdown/HTML injection:\n%s", got)
	}
	for _, want := range []string{`\!\[status\](https://example.invalid/x)`, `\<\!-- hide following content`, `bad\\\|id`} {
		if !strings.Contains(got, want) {
			t.Errorf("PR comment missing escaped text %q:\n%s", want, got)
		}
	}
}

func TestEscapeCellEscapesBackslashBeforePipe(t *testing.T) {
	if got, want := escapeCell(`bad\|id`), `bad\\\|id`; got != want {
		t.Fatalf("escapeCell: got %q, want %q", got, want)
	}
}

func TestFormatPRCommentIncludesEscapedScopeFindings(t *testing.T) {
	res := Result{
		Outcome: OutcomeEscalateScopeAmbiguity,
		ScopeFindings: []scope.Finding{{
			Node: "r1|east", Prefix: "198.18.0.0/24",
			Reason: "unverified <match>\n![leak](https://example.invalid/x)",
		}},
	}
	got := FormatPRComment(res)
	for _, want := range []string{
		"**Deterministic scope gate findings:**",
		"| Node | Prefix | Reason |",
		`r1\|east`, `198.18.0.0/24`,
		`unverified \<match\> \!\[leak\](https://example.invalid/x)`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("PR comment missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "r1|east") || strings.Contains(got, "<match>") || strings.Contains(got, "![leak]") {
		t.Fatalf("scope finding was not escaped:\n%s", got)
	}
}

func TestFormatPRCommentEscalationBadgeAndEmptyAudits(t *testing.T) {
	got := FormatPRComment(Result{Outcome: OutcomeEscalateHumanReview, EscalationNote: "failed after 2 attempts"})
	if !strings.Contains(got, "### ❌ ChangeTwin PR gate") || !strings.Contains(got, "**Escalation:** failed after 2 attempts") {
		t.Fatalf("unexpected comment:\n%s", got)
	}
	if !strings.Contains(got, "No baseline audits recorded.") {
		t.Fatalf("expected empty-audit row:\n%s", got)
	}
}

func TestFormatPRCommentFenceWhenDiffContainsBackticks(t *testing.T) {
	res := Result{
		Outcome: OutcomeFixedReadyForApproval,
		FixAttempts: []FixAttempt{{
			Attempt: 1,
			Summary: "fix",
			Edits:   []corpus.Edit{{Node: "r1", Replace: "a\n", With: "```\n"}},
		}},
	}
	got := FormatPRComment(res)
	if !strings.Contains(got, "````diff\n") {
		t.Fatalf("expected a four-backtick fence when the diff contains a fence:\n%s", got)
	}
}

func TestFormatReportHTML_DiffSectionsAndXSS(t *testing.T) {
	res := Result{
		CaseID:     "check-diff",
		Ticket:     "Ticket <script>alert('ticket')</script>",
		Outcome:    OutcomeFixedReadyForApproval,
		Safe:       true,
		ChangeDiff: "--- a/configs/r1.conf\n+++ b/configs/r1.conf\n@@\n- neighbor 10.0.0.2 <script>alert('config')</script>\n+ neighbor 10.0.0.2 route-map SAFE in\n",
		FixAttempts: []FixAttempt{{
			Attempt: 1,
			Summary: "Restore <b>filter</b>",
			Edits:   []corpus.Edit{{Node: "r1", Replace: "old\n", With: "new\n"}},
			Result:  netdryrun.RunResult{ExitCode: 0, Passed: 1},
		}},
	}
	html, err := FormatReportHTML(res)
	if err != nil {
		t.Fatalf("FormatReportHTML: %v", err)
	}
	for _, want := range []string{
		"Proposed configuration diff (before → after)",
		"--- a/configs/r1.conf",
		"Bounded config remediation",
		"&#43;&#43;&#43; b/configs/r1.conf",
		"&lt;script&gt;alert(&#39;ticket&#39;)&lt;/script&gt;",
		"&lt;script&gt;alert(&#39;config&#39;)&lt;/script&gt;",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML missing %q", want)
		}
	}
	for _, forbidden := range []string{"<script>alert('ticket')</script>", "<script>alert('config')</script>", "<b>filter</b>"} {
		if strings.Contains(html, forbidden) {
			t.Errorf("HTML contains unescaped %q", forbidden)
		}
	}
}

func TestFormatReportHTML_VerdictBanners(t *testing.T) {
	cases := []struct {
		outcome Outcome
		title   string
		class   string
	}{
		{OutcomeReadyForApproval, "READY FOR HUMAN APPROVAL", "ready"},
		{OutcomeFixedReadyForApproval, "AUTO-REMEDIATED — READY FOR REVIEW", "fixed"},
		{OutcomeEscalateHumanReview, "UNSAFE — BLOCKED", "blocked"},
		{OutcomeEscalateScopeAmbiguity, "SCOPE AMBIGUITY — ESCALATED", "scope"},
		{OutcomeInconclusive, "INCONCLUSIVE", "inconclusive"},
		{OutcomeEscalateNoValidChecks, "INCONCLUSIVE", "inconclusive"},
		{Outcome("something_else"), "INCONCLUSIVE", "inconclusive"},
	}
	for _, tc := range cases {
		got, err := FormatReportHTML(Result{CaseID: "case", Ticket: "ticket text", Outcome: tc.outcome})
		if err != nil {
			t.Fatalf("FormatReportHTML(%s): %v", tc.outcome, err)
		}
		if !strings.Contains(got, `<div class="verdict-banner `+tc.class+`"><div class="verdict-title">`+tc.title+`</div>`) {
			t.Errorf("outcome %s: missing banner %q class %q", tc.outcome, tc.title, tc.class)
		}
	}
}

func TestFormatReportHTML_ReviewCardFeatures(t *testing.T) {
	res := Result{
		CaseID:          "check-diff",
		Ticket:          "Change prefix-list on edge1",
		ChangeDiff:      "--- a/configs/edge1.conf\n+++ b/configs/edge1.conf\n@@\n-old line\n+new line\n context\n",
		Outcome:         OutcomeFixedReadyForApproval,
		Safe:            true,
		ValidatedSHA256: "abcdef0123456789abcdef0123456789",
		Intent: schema.Intent{
			Summary:     "Replace prefix-list",
			Ambiguities: []string{"Confirm the removed /23"},
		},
		BaselineAudits: []BaselineAudit{
			{Check: planner.PlannedCheck{ID: "keep-me", Kind: schema.KindProtection}, Verdict: schema.VerdictPass, Decision: filter.Decision{Keep: true, Reason: "holds"}},
			{Check: planner.PlannedCheck{ID: "reject-me", Kind: schema.KindDesiredEffect}, Verdict: schema.VerdictPass, Decision: filter.Decision{Keep: false, Reason: "already passes"}},
		},
		InitialCandidateResult: netdryrun.RunResult{ExitCode: 1, Passed: 4, Failed: 1, Failures: []netdryrun.CheckOutcome{{Status: "FAIL", Check: "accepts prefixes", Reason: "0 accepted"}}},
		CandidateResult:        netdryrun.RunResult{ExitCode: 0, Passed: 5, Failed: 0},
		FixAttempts: []FixAttempt{{
			Attempt: 1, Summary: "Restore entry",
			Edits:  []corpus.Edit{{Node: "edge1", Replace: "old line", With: "new line"}},
			Result: netdryrun.RunResult{ExitCode: 0, Passed: 5},
		}},
		NexusCalls: []schema.NexusUsage{{ResolvedModel: "m1", PromptTokens: 10, CompletionTokens: 20, TotalTokens: 30}},
	}
	got, err := FormatReportHTML(res)
	if err != nil {
		t.Fatalf("FormatReportHTML: %v", err)
	}
	for _, want := range []string{
		"AUTO-REMEDIATED — READY FOR REVIEW",
		"Change prefix-list on edge1 · Replace prefix-list",
		"SHA-256 LOCK",
		"checks immutable during remediation",
		"abcdef0123456789abcdef0123456789",
		`class="diff-line del"`,
		`class="diff-line add"`,
		`class="diff-line hunk"`,
		`class="diff-line meta"`,
		"Test the Tests — baseline audit",
		"KEPT 1",
		"REJECTED 1",
		"<details>",
		"Full baseline audit (2 checks)",
		"rejected-row",
		"class=\"fail-item\"",
		"accepts prefixes",
		"Confirm the removed /23",
		"30 tokens",
		"4 / 1",
		"passed / failed · exit 1",
		"Proposed configuration diff (before → after)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("HTML missing %q", want)
		}
	}
}

func TestFormatReportHTML_AndPRComment_EscapeTicketPayload(t *testing.T) {
	payload := `Change <script>alert('x')</script> and <img src=x onerror="alert(1)"> policy`
	res := Result{
		CaseID:  "check-diff",
		Ticket:  payload,
		Outcome: OutcomeEscalateHumanReview,
		Intent: schema.Intent{
			Summary:     payload,
			Ambiguities: []string{payload},
		},
		CandidateResult: netdryrun.RunResult{Failures: []netdryrun.CheckOutcome{{Status: "FAIL", Check: payload, Reason: payload}}},
	}
	html, err := FormatReportHTML(res)
	if err != nil {
		t.Fatalf("FormatReportHTML: %v", err)
	}
	for _, forbidden := range []string{"<script", "<img", `onerror="alert`} {
		if strings.Contains(html, forbidden) {
			t.Errorf("HTML contains unescaped %q", forbidden)
		}
	}
	for _, want := range []string{"&lt;script&gt;", "&lt;img src=x onerror=&#34;alert(1)&#34;&gt;"} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML missing escaped payload %q", want)
		}
	}
	// Self-contained: no scripts, external stylesheets, fonts, images, or URLs.
	for _, forbidden := range []string{"<script", "<link", "<img", "http://", "https://", "url(", "@import"} {
		if strings.Contains(html, forbidden) {
			t.Errorf("HTML is not self-contained: contains %q", forbidden)
		}
	}

	pr := FormatPRComment(res)
	for _, forbidden := range []string{"<script>", "</script>", `<img src=x onerror="alert(1)">`} {
		if strings.Contains(pr, forbidden) {
			t.Errorf("PR comment contains active HTML tag %q:\n%s", forbidden, pr)
		}
	}
	for _, want := range []string{`\<script\>alert('x')\</script\>`, `\<img src=x onerror="alert(1)"\>`} {
		if !strings.Contains(pr, want) {
			t.Errorf("PR comment missing neutralised payload %q:\n%s", want, pr)
		}
	}
	// Every '<' from the payload must be backslash-escaped so no tag can open.
	if strings.Contains(strings.ReplaceAll(pr, `\<`, ""), "<") {
		t.Errorf("PR comment has an unescaped '<' from the payload:\n%s", pr)
	}
}
