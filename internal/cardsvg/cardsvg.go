// Package cardsvg renders a static, self-contained SVG summary card from a
// ChangeTwin Result. It is presentation-only: zero LLM, zero lab, and every
// dynamic string is XML-escaped with no external references.
package cardsvg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/gokunguru/changetwin/internal/pipeline"
)

const (
	// Width and Height are the fixed SVG canvas dimensions.
	Width  = 900
	Height = 420
)

const (
	colorInk     = "#172033"
	colorMuted   = "#5c667a"
	colorLine    = "#dbe1eb"
	colorPaper   = "#f5f7fb"
	colorCard    = "#ffffff"
	colorAccent  = "#3157d5"
	colorGood    = "#146c43"
	colorBad     = "#a61b1b"
	colorAddBg   = "#e6f7ec"
	colorDelBg   = "#fdeaea"
	colorAddText = "#0b5a34"
	colorDelText = "#8b1111"
	colorHunk    = "#3157d5"
)

func verdictPresentation(o pipeline.Outcome) (title, color string) {
	switch o {
	case pipeline.OutcomeReadyForApproval:
		return "READY FOR HUMAN APPROVAL", "#146c43"
	case pipeline.OutcomeFixedReadyForApproval:
		return "AUTO-REMEDIATED — READY FOR REVIEW", "#0b6e75"
	case pipeline.OutcomeEscalateHumanReview:
		return "UNSAFE — BLOCKED", "#a61b1b"
	case pipeline.OutcomeEscalateScopeAmbiguity:
		return "SCOPE AMBIGUITY — ESCALATED", "#a35a00"
	default:
		return "INCONCLUSIVE", "#5c667a"
	}
}

// Render returns a static ~900x420 SVG summary of a Result.
func Render(res pipeline.Result) string {
	title, bannerColor := verdictPresentation(res.Outcome)
	usage, _ := pipeline.AggregateNexusUsage(res.NexusCalls)

	kept, rejected := 0, 0
	for _, a := range res.BaselineAudits {
		if a.Decision.Keep {
			kept++
		} else {
			rejected++
		}
	}

	initial := res.InitialCandidateResult
	if len(res.FixAttempts) == 0 && initial.ExitCode == 0 && initial.Passed == 0 && initial.Failed == 0 && len(initial.Failures) == 0 &&
		(res.CandidateResult.Passed > 0 || res.CandidateResult.Failed > 0 || res.CandidateResult.ExitCode != 0) {
		initial = res.CandidateResult
	}

	subtitle := oneLine(res.Ticket)
	if s := oneLine(res.Intent.Summary); s != "" {
		if subtitle != "" {
			subtitle += " · "
		}
		subtitle += s
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="ChangeTwin review summary">`, Width, Height, Width, Height)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="%s"/>`, Width, Height, colorPaper)

	// Eyebrow + verdict banner.
	fmt.Fprintf(&b, `<text x="28" y="30" font-family="system-ui, -apple-system, 'Segoe UI', sans-serif" font-size="11" font-weight="700" letter-spacing="1" fill="%s">CHANGETWIN · PRE-PRODUCTION REVIEW</text>`, colorAccent)
	fmt.Fprintf(&b, `<rect x="20" y="42" width="860" height="64" rx="12" fill="%s"/>`, bannerColor)
	fmt.Fprintf(&b, `<text x="40" y="82" font-family="system-ui, -apple-system, 'Segoe UI', sans-serif" font-size="25" font-weight="800" fill="#ffffff">%s</text>`, esc(truncate(title, 54)))
	fmt.Fprintf(&b, `<text x="28" y="127" font-family="system-ui, -apple-system, 'Segoe UI', sans-serif" font-size="13" fill="%s">%s</text>`, colorMuted, esc(truncate(subtitle, 118)))

	// Key-figure tiles.
	tileW := 164
	tileGap := 10
	tileY := 140
	tileH := 66
	initialColor := colorGood
	if initial.Failed > 0 {
		initialColor = colorBad
	}
	fixColor := colorGood
	if len(res.FixAttempts) > 0 {
		fixColor = colorAccent
	}
	tiles := []struct {
		value, valueColor, label, sub string
	}{
		{fmt.Sprintf("%d", kept), colorGood, "CHECKS KEPT", "baseline filter"},
		{fmt.Sprintf("%d", rejected), colorBad, "CHECKS REJECTED", "baseline filter"},
		{fmt.Sprintf("%d / %d", initial.Passed, initial.Failed), initialColor, "INITIAL PASS / FAIL", fmt.Sprintf("exit %d", initial.ExitCode)},
		{fmt.Sprintf("%d", len(res.FixAttempts)), fixColor, "FIX ATTEMPTS", "config-only"},
		{fmt.Sprintf("%d", len(res.NexusCalls)), colorAccent, "NEXUS CALLS", fmt.Sprintf("%d tokens", usage.TotalTokens)},
	}
	for i, t := range tiles {
		x := 20 + i*(tileW+tileGap)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="10" fill="%s" stroke="%s"/>`, x, tileY, tileW, tileH, colorCard, colorLine)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="system-ui, -apple-system, 'Segoe UI', sans-serif" font-size="20" font-weight="800" fill="%s">%s</text>`, x+12, tileY+26, t.valueColor, esc(truncate(t.value, 16)))
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="system-ui, -apple-system, 'Segoe UI', sans-serif" font-size="9.5" font-weight="700" letter-spacing="0.4" fill="%s">%s</text>`, x+12, tileY+42, colorInk, esc(t.label))
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="system-ui, -apple-system, 'Segoe UI', sans-serif" font-size="10" fill="%s">%s</text>`, x+12, tileY+56, colorMuted, esc(truncate(t.sub, 24)))
	}

	// First six diff lines, coloured.
	diffY := 218
	diffH := 130
	fmt.Fprintf(&b, `<rect x="20" y="%d" width="860" height="%d" rx="10" fill="%s" stroke="%s"/>`, diffY, diffH, colorCard, colorLine)
	fmt.Fprintf(&b, `<text x="34" y="%d" font-family="system-ui, -apple-system, 'Segoe UI', sans-serif" font-size="11" font-weight="700" letter-spacing="0.5" fill="%s">CONFIG DIFF · FIRST 6 LINES</text>`, diffY+20, colorMuted)
	diffLines := classifyDiff(res.ChangeDiff)
	if len(diffLines) == 0 {
		diffLines = []diffLine{{class: "ctx", text: "(no configuration diff)"}}
	}
	if len(diffLines) > 6 {
		diffLines = diffLines[:6]
	}
	for i, line := range diffLines {
		y := diffY + 40 + i*14
		fill := colorInk
		switch line.class {
		case "add":
			fmt.Fprintf(&b, `<rect x="28" y="%d" width="844" height="13" rx="2" fill="%s"/>`, y-10, colorAddBg)
			fill = colorAddText
		case "del":
			fmt.Fprintf(&b, `<rect x="28" y="%d" width="844" height="13" rx="2" fill="%s"/>`, y-10, colorDelBg)
			fill = colorDelText
		case "meta":
			fill = colorMuted
		case "hunk":
			fill = colorHunk
		}
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="ui-monospace, SFMono-Regular, Consolas, monospace" font-size="11" fill="%s" xml:space="preserve">%s</text>`, y, fill, esc(truncate(line.text, 108)))
	}

	// Triggering failure + SHA-256 short hash.
	boxY := 360
	boxH := 46
	failure := triggeringFailure(res)
	failFill := colorCard
	failStroke := colorLine
	if failure != "" && failure != "none — all validated checks passed" {
		failFill = colorDelBg
		failStroke = colorBad
	}
	fmt.Fprintf(&b, `<rect x="20" y="%d" width="596" height="%d" rx="10" fill="%s" stroke="%s"/>`, boxY, boxH, failFill, failStroke)
	fmt.Fprintf(&b, `<text x="32" y="%d" font-family="system-ui, -apple-system, 'Segoe UI', sans-serif" font-size="9.5" font-weight="700" letter-spacing="0.4" fill="%s">TRIGGERING FAILURE</text>`, boxY+16, colorMuted)
	fmt.Fprintf(&b, `<text x="32" y="%d" font-family="system-ui, -apple-system, 'Segoe UI', sans-serif" font-size="11" fill="%s">%s</text>`, boxY+33, colorInk, esc(truncate(failure, 92)))

	fmt.Fprintf(&b, `<rect x="628" y="%d" width="252" height="%d" rx="10" fill="%s" stroke="%s"/>`, boxY, boxH, colorCard, colorLine)
	fmt.Fprintf(&b, `<text x="640" y="%d" font-family="system-ui, -apple-system, 'Segoe UI', sans-serif" font-size="9.5" font-weight="700" letter-spacing="0.4" fill="%s">SHA-256 CHECK LOCK</text>`, boxY+16, colorMuted)
	fmt.Fprintf(&b, `<text x="640" y="%d" font-family="ui-monospace, SFMono-Regular, Consolas, monospace" font-size="11" fill="%s">%s</text>`, boxY+33, colorInk, esc(shortHash(res.ValidatedSHA256)))

	b.WriteString(`</svg>`)
	return b.String()
}

type diffLine struct {
	class string
	text  string
}

func classifyDiff(diff string) []diffLine {
	diff = strings.TrimRight(diff, "\n")
	if diff == "" {
		return nil
	}
	raw := strings.Split(diff, "\n")
	out := make([]diffLine, 0, len(raw))
	for _, line := range raw {
		class := "ctx"
		switch {
		case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"):
			class = "meta"
		case strings.HasPrefix(line, "@@"):
			class = "hunk"
		case strings.HasPrefix(line, "+"):
			class = "add"
		case strings.HasPrefix(line, "-"):
			class = "del"
		}
		out = append(out, diffLine{class: class, text: line})
	}
	return out
}

func triggeringFailure(res pipeline.Result) string {
	var f string
	if len(res.CandidateResult.Failures) > 0 {
		c := res.CandidateResult.Failures[0]
		f = formatFailure(c.Status, c.Scenario, c.Check, c.Reason)
	} else if len(res.InitialCandidateResult.Failures) > 0 {
		c := res.InitialCandidateResult.Failures[0]
		f = formatFailure(c.Status, c.Scenario, c.Check, c.Reason)
	} else if strings.TrimSpace(res.EscalationNote) != "" {
		f = oneLine(res.EscalationNote)
	}
	if f == "" {
		return "none — all validated checks passed"
	}
	return f
}

func formatFailure(status, scenario, check, reason string) string {
	var b strings.Builder
	if status != "" {
		fmt.Fprintf(&b, "[%s] ", status)
	}
	if scenario != "" {
		fmt.Fprintf(&b, "[%s] ", scenario)
	}
	b.WriteString(check)
	if reason != "" {
		fmt.Fprintf(&b, " — %s", reason)
	}
	return oneLine(b.String())
}

func shortHash(hash string) string {
	hash = strings.TrimSpace(hash)
	if hash == "" {
		return "none"
	}
	if len(hash) > 16 {
		return hash[:16] + "…"
	}
	return hash
}

func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.TrimSpace(s)
}

// esc XML-escapes dynamic text and drops control characters that are illegal in XML.
func esc(s string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r < 0x20 && r != '\t' {
			return ' '
		}
		return r
	}, s)
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(cleaned))
	return buf.String()
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 1 {
		return string(runes[:max])
	}
	return string(runes[:max-1]) + "…"
}
