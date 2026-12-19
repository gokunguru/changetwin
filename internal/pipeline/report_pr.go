package pipeline

import (
	"fmt"
	"strings"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/scope"
)

// FormatPRComment renders a compact GitHub/GitLab pull-request comment: verdict
// badge line, intent and ambiguities, the test-the-tests audit table, the
// Netdryrun outcome, any bounded remediation patch, the SHA-256 of the
// validated checks, and the mandatory human approval gate.
func FormatPRComment(res Result) string {
	var b strings.Builder

	badge := prBadge(res.Outcome)
	fmt.Fprintf(&b, "### %s ChangeTwin PR gate — `%s`\n\n", badge, res.Outcome)
	fmt.Fprintf(&b, "**Verdict:** %s · safe: `%v`", res.Outcome, res.Safe)
	if res.ValidatedSHA256 != "" {
		fmt.Fprintf(&b, " · validated checks SHA-256: `%s`", res.ValidatedSHA256)
	}
	b.WriteString("\n")

	if ticket := oneLine(res.Ticket); ticket != "" {
		fmt.Fprintf(&b, "**Ticket:** %s\n", ticket)
	}
	if summary := oneLine(res.Intent.Summary); summary != "" {
		fmt.Fprintf(&b, "**Intent:** %s\n", summary)
	}
	if len(res.Intent.Ambiguities) > 0 {
		b.WriteString("**Ambiguities flagged for humans:**\n")
		for _, a := range res.Intent.Ambiguities {
			fmt.Fprintf(&b, "- %s\n", oneLine(a))
		}
	}
	b.WriteString("\n")

	kept, rejected := 0, 0
	for _, a := range res.BaselineAudits {
		if a.Decision.Keep {
			kept++
		} else {
			rejected++
		}
	}
	fmt.Fprintf(&b, "**Test the tests** (unmodified pre-change baseline): %d kept, %d rejected\n\n", kept, rejected)
	b.WriteString("| Decision | Check | Kind | Baseline exit | Reason |\n")
	b.WriteString("| --- | --- | --- | ---: | --- |\n")
	for _, a := range res.BaselineAudits {
		decision := "REJECTED"
		if a.Decision.Keep {
			decision = "KEPT"
		}
		fmt.Fprintf(&b, "| %s | `%s` | %s | %d | %s |\n",
			decision, escapeCell(a.Check.ID), escapeCell(string(a.Check.Kind)), int(a.Verdict), escapeCell(a.Decision.Reason))
	}
	if len(res.BaselineAudits) == 0 {
		b.WriteString("| — | — | — | — | No baseline audits recorded. |\n")
	}

	b.WriteString("\n")
	if len(res.FixAttempts) > 0 {
		initial := res.InitialCandidateResult
		fmt.Fprintf(&b, "**Netdryrun initial candidate:** exit %d · %d passed · %d failed\n",
			initial.ExitCode, initial.Passed, initial.Failed)
		writePRFailures(&b, initial.Failures)
		final := res.CandidateResult
		fmt.Fprintf(&b, "**Netdryrun final candidate:** exit %d · %d passed · %d failed\n",
			final.ExitCode, final.Passed, final.Failed)
		writePRFailures(&b, final.Failures)
	} else {
		cand := res.CandidateResult
		fmt.Fprintf(&b, "**Netdryrun candidate:** exit %d · %d passed · %d failed\n",
			cand.ExitCode, cand.Passed, cand.Failed)
		writePRFailures(&b, cand.Failures)
	}
	if res.GuardNote != "" {
		fmt.Fprintf(&b, "\n> **Differential guard:** %s\n", oneLine(res.GuardNote))
	}
	if res.EscalationNote != "" {
		fmt.Fprintf(&b, "\n> **Escalation:** %s\n", oneLine(res.EscalationNote))
	}
	writePRScopeFindings(&b, res.ScopeFindings)

	if len(res.FixAttempts) > 0 {
		b.WriteString("\n**Bounded config remediation** (validated checks unchanged):\n")
		for _, fa := range res.FixAttempts {
			fmt.Fprintf(&b, "\n_Attempt %d — %s (exit %d)_\n\n", fa.Attempt, oneLine(fa.Summary), fa.Result.ExitCode)
			writePRDiff(&b, corpus.FormatUnifiedDiff(fa.Edits))
		}
	}

	if res.ValidatedSHA256 != "" {
		fmt.Fprintf(&b, "\n**Validated checks SHA-256:** `%s`\n", res.ValidatedSHA256)
	}
	b.WriteString("\n> ⚠️ **Human approval required.** ChangeTwin never modifies production. Review the diff and validated checks, then merge and deploy manually.\n")
	return b.String()
}

func prBadge(o Outcome) string {
	switch o {
	case OutcomeReadyForApproval:
		return "✅"
	case OutcomeFixedReadyForApproval:
		return "🛠️"
	case OutcomeInconclusive:
		return "⚠️"
	default:
		return "❌"
	}
}

func writePRScopeFindings(b *strings.Builder, findings []scope.Finding) {
	if len(findings) == 0 {
		return
	}
	b.WriteString("\n**Deterministic scope gate findings:**\n\n")
	b.WriteString("| Node | Prefix | Reason |\n| --- | --- | --- |\n")
	for _, f := range findings {
		fmt.Fprintf(b, "| %s | %s | %s |\n", escapeCell(f.Node), escapeCell(f.Prefix), escapeCell(f.Reason))
	}
}

func writePRFailures(b *strings.Builder, failures []netdryrun.CheckOutcome) {
	for _, f := range failures {
		fmt.Fprintf(b, "- **[%s]** `%s` — %s\n", f.Status, escapeCell(f.Check), oneLine(f.Reason))
	}
}

// escapeCell makes arbitrary text safe inside a Markdown table cell.
func escapeCell(s string) string {
	s = normalizeOneLine(s)
	s = strings.ReplaceAll(s, "`", "'")
	s = escapeMarkdownText(s)
	if s == "" {
		return "—"
	}
	return s
}

func oneLine(s string) string {
	return escapeMarkdownText(normalizeOneLine(s))
}

func normalizeOneLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.TrimSpace(s)
}

// escapeMarkdownText prevents model- and runner-supplied text from becoming
// links, images, raw HTML, or other markup in a security-gate comment.
func escapeMarkdownText(s string) string {
	return strings.NewReplacer(
		`\`, `\\`,
		"`", "\\`",
		"*", `\*`,
		"_", `\_`,
		"[", `\[`,
		"]", `\]`,
		"<", `\<`,
		">", `\>`,
		"!", `\!`,
		"|", `\|`,
	).Replace(s)
}

func writePRDiff(b *strings.Builder, diff string) {
	diff = strings.TrimRight(diff, "\n")
	fence := "```"
	if strings.Contains(diff, "```") {
		fence = "````"
	}
	fmt.Fprintf(b, "%sdiff\n%s\n%s\n", fence, diff, fence)
}
