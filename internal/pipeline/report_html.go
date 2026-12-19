package pipeline

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/schema"
)

type htmlFixAttempt struct {
	FixAttempt
	Diff      string
	DiffLines []htmlDiffLine
}

// htmlDiffLine is one line of a unified diff with its presentation class.
type htmlDiffLine struct {
	Class string
	Text  string
}

type htmlReportData struct {
	Result
	Fixes            []htmlFixAttempt
	Usage            schema.NexusUsage
	Models           string
	VerdictTitle     string
	VerdictClass     string
	Subtitle         string
	KeptCount        int
	RejectedCount    int
	Initial          InitialTile
	ChangeDiffLines  []htmlDiffLine
	InitialFailures  []htmlFailure
	FinalFailures    []htmlFailure
	HasValidatedHash bool
}

// InitialTile holds the initial-candidate figures shown in the key-figure tiles.
type InitialTile struct {
	ExitCode int
	Passed   int
	Failed   int
}

type htmlFailure struct {
	Status   string
	Scenario string
	Check    string
	Reason   string
}

var reportHTMLTemplate = template.Must(template.New("changetwin-report").Funcs(template.FuncMap{
	"inc": func(i int) int { return i + 1 },
}).Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ChangeTwin review — {{.CaseID}}</title>
<style>
:root{color-scheme:light;--ink:#172033;--muted:#5c667a;--line:#dbe1eb;--paper:#f5f7fb;--card:#fff;--accent:#3157d5;--good:#146c43;--bad:#a61b1b;--warn:#8a5200;--teal:#0b6e75}
*{box-sizing:border-box}body{margin:0;background:var(--paper);color:var(--ink);font:15px/1.55 system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}main{max-width:1050px;margin:0 auto;padding:32px 22px 64px}.eyebrow{color:var(--accent);font-weight:750;letter-spacing:.08em;text-transform:uppercase;font-size:12px;margin-bottom:10px}.muted{color:var(--muted)}
.verdict-banner{border-radius:14px;padding:22px 26px;color:#fff;margin:0 0 12px;box-shadow:0 4px 16px #1720331f}
.verdict-banner .verdict-title{font-size:30px;font-weight:800;letter-spacing:.01em;line-height:1.12}
.verdict-banner .verdict-sub{margin-top:9px;font-size:14px;line-height:1.45;opacity:.96;white-space:pre-wrap}
.verdict-banner.ready{background:#146c43}
.verdict-banner.fixed{background:#0b6e75}
.verdict-banner.blocked{background:#a61b1b}
.verdict-banner.scope{background:#a35a00}
.verdict-banner.inconclusive{background:#5c667a}
.lock{display:flex;flex-wrap:wrap;align-items:center;gap:8px;background:#fff;border:1px solid var(--line);border-radius:10px;padding:10px 14px;margin:0 0 18px;font-size:13px;color:var(--muted)}
.lock .lock-label{display:inline-block;background:#e8f1ff;color:#1d3f9e;border-radius:999px;padding:2px 10px;font-weight:800;font-size:11px;letter-spacing:.05em}
.lock code{color:var(--ink);font-size:12px}
.tiles{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin:0 0 18px}
.tile{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:14px 16px;box-shadow:0 2px 8px #17203308}
.tile-num{font-size:26px;font-weight:800;line-height:1.15}
.tile-num.good{color:var(--good)}.tile-num.bad{color:var(--bad)}.tile-num.warn{color:var(--warn)}.tile-num.accent{color:var(--accent)}
.tile-label{font-size:12px;font-weight:750;text-transform:uppercase;letter-spacing:.04em;margin-top:3px}
.tile-sub{font-size:12px;color:var(--muted);margin-top:2px}
.card{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:20px;margin:16px 0;box-shadow:0 2px 8px #17203308}
h2{font-size:19px;margin:0 0 14px}h3{font-size:15px;margin:18px 0 6px}
.callout{border-left:5px solid var(--warn);background:#fff8e8;padding:12px 16px;border-radius:8px;margin:12px 0}
.callout.danger{border-color:var(--bad);background:#fdecec}
.callout.info{border-color:var(--accent);background:#eef3fd}
.callout.scope{border-color:#a35a00;background:#fff4e2}
.callout.warn{border-color:#b36b00;background:#fff8e8}
.callout ul{margin:4px 0 0;padding-left:20px}
.diff{font-family:ui-monospace,SFMono-Regular,Consolas,monospace;font-size:13px;line-height:1.45;background:#fbfcfe;border:1px solid var(--line);border-radius:8px;padding:10px 0;overflow-x:auto;white-space:pre}
.diff-line{padding:1px 14px;min-height:1.45em;white-space:pre}
.diff-line.add{background:#e6f7ec;color:#0b5a34}
.diff-line.del{background:#fdeaea;color:#8b1111}
.diff-line.meta{color:var(--muted);font-weight:650}
.diff-line.hunk{background:#eef3fd;color:var(--accent)}
code,pre{font-family:ui-monospace,SFMono-Regular,Consolas,monospace}code{overflow-wrap:anywhere}
pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#111827;color:#e5edf9;padding:14px;border-radius:8px;overflow:auto}
table{width:100%;border-collapse:collapse}th,td{text-align:left;vertical-align:top;border-bottom:1px solid var(--line);padding:9px 8px}th{color:var(--muted);font-size:12px;text-transform:uppercase;letter-spacing:.03em}
.tag{display:inline-block;border-radius:999px;padding:2px 9px;font-size:12px;font-weight:750}.kept{background:#e6f5ec;color:var(--good)}.rejected{background:#fdecec;color:var(--bad)}
.audit-summary{display:flex;gap:10px;align-items:center;flex-wrap:wrap;margin-bottom:12px}
details{margin-top:12px}details summary{cursor:pointer;font-weight:700;color:var(--accent);padding:6px 0}
tr.rejected-row{background:#fff5f5}
ul{margin:6px 0;padding-left:22px}
ul.fail-list{list-style:none;padding-left:0;margin:8px 0}
.fail-item{border-left:4px solid var(--bad);background:#fdecec;border-radius:6px;padding:8px 12px;margin:6px 0;overflow-wrap:anywhere}
.fail-item .fail-check{font-weight:750}
.ticket{white-space:pre-wrap}
.meta{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:12px}
.label{display:block;color:var(--muted);font-size:12px;text-transform:uppercase;letter-spacing:.04em}
.footer{color:var(--muted);font-size:13px;margin-top:24px}
@media(max-width:650px){main{padding:20px 12px}.card{padding:14px}.verdict-banner{padding:16px 18px}.verdict-banner .verdict-title{font-size:23px}table{display:block;overflow-x:auto}}
@media print{body{background:#fff}main{max-width:none;padding:0}.card,.tile{box-shadow:none;break-inside:avoid}.verdict-banner{-webkit-print-color-adjust:exact;print-color-adjust:exact}.diff-line{-webkit-print-color-adjust:exact;print-color-adjust:exact}}
</style>
</head>
<body><main>
<header>
<div class="eyebrow">ChangeTwin · pre-production review</div>
<div class="verdict-banner {{.VerdictClass}}"><div class="verdict-title">{{.VerdictTitle}}</div><div class="verdict-sub">{{.Subtitle}}</div></div>
<div class="lock"><span class="lock-label">SHA-256 LOCK</span>{{if .HasValidatedHash}}<span>checks immutable during remediation</span><code>{{.ValidatedSHA256}}</code>{{else}}<span>no validated checks recorded</span>{{end}}</div>
</header>
<section class="tiles">
<div class="tile"><div class="tile-num good">{{.KeptCount}}</div><div class="tile-label">Checks kept</div><div class="tile-sub">Test the Tests · baseline</div></div>
<div class="tile"><div class="tile-num bad">{{.RejectedCount}}</div><div class="tile-label">Checks rejected</div><div class="tile-sub">Test the Tests · baseline</div></div>
<div class="tile"><div class="tile-num {{if .Initial.Failed}}bad{{else}}good{{end}}">{{.Initial.Passed}} / {{.Initial.Failed}}</div><div class="tile-label">Initial candidate</div><div class="tile-sub">passed / failed · exit {{.Initial.ExitCode}}</div></div>
<div class="tile"><div class="tile-num {{if .FixAttempts}}accent{{else}}good{{end}}">{{len .FixAttempts}}</div><div class="tile-label">Fix attempts</div><div class="tile-sub">bounded config-only remediation</div></div>
<div class="tile"><div class="tile-num accent">{{len .NexusCalls}}</div><div class="tile-label">Nexus calls</div><div class="tile-sub">{{.Usage.TotalTokens}} tokens · {{.Usage.PromptTokens}} prompt · {{.Usage.CompletionTokens}} completion</div></div>
</section>
{{if .EscalationNote}}<div class="callout danger"><strong>Escalation:</strong> {{.EscalationNote}}</div>{{end}}
{{if .GuardNote}}<div class="callout info"><strong>Differential guard:</strong> {{.GuardNote}}</div>{{end}}
{{if .ScopeFindings}}<section class="card"><h2>Deterministic scope gate (fired)</h2><div class="callout scope"><p>New BGP originations in the final candidate configs that the gate could not prove inside the network's authorized scope. Lab evidence is retained; an otherwise-approvable outcome is overridden for human review.</p></div><table><thead><tr><th>Node</th><th>New origination</th><th>Why it is out of scope</th></tr></thead><tbody>{{range .ScopeFindings}}<tr><td><code>{{.Node}}</code></td><td><code>{{.Prefix}}</code></td><td>{{.Reason}}</td></tr>{{end}}</tbody></table></section>{{end}}
<section class="card"><h2>Change ticket</h2><div class="ticket">{{.Ticket}}</div></section>
{{if .ChangeDiff}}<section class="card"><h2>Proposed configuration diff (before → after)</h2><div class="diff">{{range .ChangeDiffLines}}<div class="diff-line {{.Class}}">{{.Text}}</div>{{end}}</div></section>{{end}}
{{if .Intent.Ambiguities}}<section class="card"><h2>Ambiguities requiring human clarification</h2><div class="callout warn"><ul>{{range .Intent.Ambiguities}}<li>{{.}}</li>{{end}}</ul></div></section>{{end}}
<section class="card"><h2>Extracted intent</h2><p>{{.Intent.Summary}}</p><div class="meta"><div><h3>Protected flows</h3><ul>{{range .Intent.ProtectedFlows}}<li>{{.}}</li>{{else}}<li class="muted">None reported</li>{{end}}</ul></div><div><h3>Desired effects</h3><ul>{{range .Intent.DesiredEffects}}<li>{{.}}</li>{{else}}<li class="muted">None reported</li>{{end}}</ul></div></div></section>
<section class="card"><h2>Test the Tests — baseline audit</h2>
<div class="audit-summary"><span class="tag kept">KEPT {{.KeptCount}}</span><span class="tag rejected">REJECTED {{.RejectedCount}}</span><span class="muted">unmodified pre-change baseline · zero LLM</span></div>
<table class="compact"><thead><tr><th>Decision</th><th>Checks</th><th>Rule</th></tr></thead><tbody>
<tr><td><span class="tag kept">KEPT</span></td><td><strong>{{.KeptCount}}</strong></td><td>protection checks PASS and desired-effect checks FAIL on the baseline, proving each check tests something real.</td></tr>
<tr><td><span class="tag rejected">REJECTED</span></td><td><strong>{{.RejectedCount}}</strong></td><td>weak, already-passing, or inconclusive (exit 3) noise on the baseline.</td></tr>
</tbody></table>
<details><summary>Full baseline audit ({{len .BaselineAudits}} checks)</summary>
<table><thead><tr><th>Decision</th><th>Check</th><th>Kind</th><th>Baseline exit</th><th>Reason</th></tr></thead><tbody>{{range .BaselineAudits}}<tr{{if not .Decision.Keep}} class="rejected-row"{{end}}><td>{{if .Decision.Keep}}<span class="tag kept">KEPT</span>{{else}}<span class="tag rejected">REJECTED</span>{{end}}</td><td><code>{{.Check.ID}}</code><br>{{.Check.Description}}</td><td>{{.Check.Kind}}</td><td>{{.Verdict}}</td><td>{{.Decision.Reason}}</td></tr>{{else}}<tr><td colspan="5">No baseline audits recorded.</td></tr>{{end}}</tbody></table>
</details></section>
<section class="card"><h2>Candidate lab outcome</h2>{{if .FixAttempts}}<h3>Initial candidate</h3><p>Exit {{.InitialCandidateResult.ExitCode}} · {{.InitialCandidateResult.Passed}} passed · {{.InitialCandidateResult.Failed}} failed</p>{{if .InitialFailures}}<ul class="fail-list">{{range .InitialFailures}}<li class="fail-item"><strong>[{{.Status}}]{{if .Scenario}} [{{.Scenario}}]{{end}} <span class="fail-check">{{.Check}}</span></strong> — {{.Reason}}</li>{{end}}</ul>{{end}}<h3>Final candidate after remediation</h3>{{end}}<p>Exit {{.CandidateResult.ExitCode}} · {{.CandidateResult.Passed}} passed · {{.CandidateResult.Failed}} failed</p>{{if .FinalFailures}}<ul class="fail-list">{{range .FinalFailures}}<li class="fail-item"><strong>[{{.Status}}]{{if .Scenario}} [{{.Scenario}}]{{end}} <span class="fail-check">{{.Check}}</span></strong> — {{.Reason}}</li>{{end}}</ul>{{end}}{{if .ValidatedYAML}}<details><summary>Immutable validated Netdryrun specification</summary><pre>{{.ValidatedYAML}}</pre></details>{{end}}</section>
{{if .Fixes}}<section class="card"><h2>Bounded config remediation</h2>{{range .Fixes}}<h3>Attempt {{.Attempt}} · exit {{.Result.ExitCode}}</h3><p>{{.Summary}}</p><div class="diff">{{range .DiffLines}}<div class="diff-line {{.Class}}">{{.Text}}</div>{{end}}</div>{{end}}</section>{{end}}
{{if .NexusCalls}}<section class="card"><h2>Fireworks Nexus telemetry</h2><div class="meta"><div><span class="label">Resolved model(s)</span>{{.Models}}</div><div><span class="label">API calls</span>{{len .NexusCalls}}</div><div><span class="label">Tokens</span>{{.Usage.TotalTokens}} total · {{.Usage.PromptTokens}} prompt · {{.Usage.CompletionTokens}} completion · {{.Usage.CachedTokens}} cached</div></div><table><thead><tr><th>Call</th><th>Resolved model</th><th>Prompt</th><th>Completion</th><th>Cached</th><th>Total</th></tr></thead><tbody>{{range $i, $u := .NexusCalls}}<tr><td>{{inc $i}}</td><td>{{$u.ResolvedModel}}</td><td>{{$u.PromptTokens}}</td><td>{{$u.CompletionTokens}}</td><td>{{$u.CachedTokens}}</td><td>{{$u.TotalTokens}}</td></tr>{{end}}</tbody></table></section>{{end}}
<p class="footer">Human approval required. ChangeTwin never modifies production; review the diff and validated checks, then deploy manually. Generated by ChangeTwin; Netdryrun is used as an unmodified external CLI.</p>
</main></body></html>`))

// verdictPresentation maps a pipeline outcome to the jury-facing banner title
// and CSS class. Unknown or error outcomes fall back to the grey inconclusive state.
func verdictPresentation(o Outcome) (title, class string) {
	switch o {
	case OutcomeReadyForApproval:
		return "READY FOR HUMAN APPROVAL", "ready"
	case OutcomeFixedReadyForApproval:
		return "AUTO-REMEDIATED — READY FOR REVIEW", "fixed"
	case OutcomeEscalateHumanReview:
		return "UNSAFE — BLOCKED", "blocked"
	case OutcomeEscalateScopeAmbiguity:
		return "SCOPE AMBIGUITY — ESCALATED", "scope"
	default:
		return "INCONCLUSIVE", "inconclusive"
	}
}

// classifyDiff splits a unified diff into lines with presentation classes.
func classifyDiff(diff string) []htmlDiffLine {
	diff = strings.TrimRight(diff, "\n")
	if diff == "" {
		return nil
	}
	raw := strings.Split(diff, "\n")
	out := make([]htmlDiffLine, 0, len(raw))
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
		out = append(out, htmlDiffLine{Class: class, Text: line})
	}
	return out
}

// FormatReportHTML renders a self-contained, XSS-safe human review card. All
// model- and lab-derived strings pass through html/template contextual escaping.
func FormatReportHTML(res Result) (string, error) {
	usage, models := AggregateNexusUsage(res.NexusCalls)
	title, class := verdictPresentation(res.Outcome)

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

	ticketLine := normalizeOneLine(res.Ticket)
	intentLine := normalizeOneLine(res.Intent.Summary)
	subtitle := ticketLine
	if intentLine != "" {
		if subtitle != "" {
			subtitle += " · "
		}
		subtitle += intentLine
	}

	data := htmlReportData{
		Result:           res,
		Usage:            usage,
		Models:           strings.Join(models, ", "),
		VerdictTitle:     title,
		VerdictClass:     class,
		Subtitle:         subtitle,
		KeptCount:        kept,
		RejectedCount:    rejected,
		Initial:          InitialTile{ExitCode: initial.ExitCode, Passed: initial.Passed, Failed: initial.Failed},
		ChangeDiffLines:  classifyDiff(res.ChangeDiff),
		HasValidatedHash: strings.TrimSpace(res.ValidatedSHA256) != "",
	}
	for _, f := range res.InitialCandidateResult.Failures {
		data.InitialFailures = append(data.InitialFailures, htmlFailure{Status: f.Status, Scenario: f.Scenario, Check: f.Check, Reason: f.Reason})
	}
	for _, f := range res.CandidateResult.Failures {
		data.FinalFailures = append(data.FinalFailures, htmlFailure{Status: f.Status, Scenario: f.Scenario, Check: f.Check, Reason: f.Reason})
	}
	for _, fix := range res.FixAttempts {
		diff := corpus.FormatUnifiedDiff(fix.Edits)
		data.Fixes = append(data.Fixes, htmlFixAttempt{FixAttempt: fix, Diff: diff, DiffLines: classifyDiff(diff)})
	}
	var out bytes.Buffer
	if err := reportHTMLTemplate.Execute(&out, data); err != nil {
		return "", fmt.Errorf("render HTML report: %w", err)
	}
	return out.String(), nil
}
