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
	Diff string
}

type htmlReportData struct {
	Result
	Fixes       []htmlFixAttempt
	Usage       schema.NexusUsage
	Models      string
	StatusClass string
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
:root{color-scheme:light;--ink:#172033;--muted:#5c667a;--line:#dbe1eb;--paper:#f5f7fb;--card:#fff;--accent:#3157d5;--good:#146c43;--bad:#a61b1b;--warn:#8a5200}
*{box-sizing:border-box}body{margin:0;background:var(--paper);color:var(--ink);font:15px/1.55 system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}main{max-width:1050px;margin:0 auto;padding:36px 22px 64px}header{border-bottom:3px solid var(--accent);padding-bottom:20px;margin-bottom:22px}h1{font-size:28px;margin:0 0 6px}h2{font-size:19px;margin:0 0 14px}h3{font-size:15px;margin:18px 0 6px}.eyebrow{color:var(--accent);font-weight:750;letter-spacing:.08em;text-transform:uppercase;font-size:12px}.muted{color:var(--muted)}.card{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:20px;margin:16px 0;box-shadow:0 2px 8px #17203308}.banner{border-left:5px solid var(--warn);background:#fff8e8;padding:14px 18px;border-radius:8px;font-weight:650}.banner.safe{border-color:var(--good);background:#edf9f2}.meta{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:12px}.meta div{padding:10px 0}.label{display:block;color:var(--muted);font-size:12px;text-transform:uppercase;letter-spacing:.04em}code,pre{font-family:ui-monospace,SFMono-Regular,Consolas,monospace}code{overflow-wrap:anywhere}pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#111827;color:#e5edf9;padding:14px;border-radius:8px;overflow:auto}table{width:100%;border-collapse:collapse}th,td{text-align:left;vertical-align:top;border-bottom:1px solid var(--line);padding:10px 8px}th{color:var(--muted);font-size:12px;text-transform:uppercase}.tag{display:inline-block;border-radius:999px;padding:2px 9px;font-size:12px;font-weight:750}.kept{background:#e6f5ec;color:var(--good)}.rejected{background:#fdecec;color:var(--bad)}ul{margin:6px 0;padding-left:22px}.ticket{white-space:pre-wrap}.hash{font-size:12px}.footer{color:var(--muted);font-size:13px;margin-top:24px}@media(max-width:650px){main{padding:22px 12px}.card{padding:14px}table{display:block;overflow-x:auto}}
</style>
</head>
<body><main>
<header><div class="eyebrow">ChangeTwin · pre-production review</div><h1>{{.CaseID}}</h1><div class="muted">Executable checks proposed by Fireworks Nexus and enforced by Netdryrun.</div></header>
<div class="banner {{if .Safe}}safe{{end}}">Human approval required. ChangeTwin never modifies production; review and deploy manually.</div>
<section class="card"><h2>Decision</h2><div class="meta"><div><span class="label">Outcome</span><strong>{{.Outcome}}</strong></div><div><span class="label">Candidate verdict</span>Exit {{.CandidateResult.ExitCode}} · {{.CandidateResult.Passed}} passed · {{.CandidateResult.Failed}} failed</div><div><span class="label">Validated checks SHA-256</span><code class="hash">{{.ValidatedSHA256}}</code></div></div>{{if .EscalationNote}}<p><strong>Escalation:</strong> {{.EscalationNote}}</p>{{end}}</section>
<section class="card"><h2>Change ticket</h2><div class="ticket">{{.Ticket}}</div></section>
{{if .ChangeDiff}}<section class="card"><h2>Proposed configuration diff (before → after)</h2><pre>{{.ChangeDiff}}</pre></section>{{end}}
{{if .ScopeFindings}}<section class="card"><h2>Deterministic scope gate (fired)</h2><p>New BGP originations in the final candidate configs that the gate could not prove inside the network's authorized scope. Lab evidence is retained; an otherwise-approvable outcome is overridden for human review.</p><table><thead><tr><th>Node</th><th>New origination</th><th>Why it is out of scope</th></tr></thead><tbody>{{range .ScopeFindings}}<tr><td><code>{{.Node}}</code></td><td><code>{{.Prefix}}</code></td><td>{{.Reason}}</td></tr>{{end}}</tbody></table></section>{{end}}
<section class="card"><h2>Extracted intent</h2><p>{{.Intent.Summary}}</p><div class="meta"><div><h3>Protected flows</h3><ul>{{range .Intent.ProtectedFlows}}<li>{{.}}</li>{{else}}<li class="muted">None reported</li>{{end}}</ul></div><div><h3>Desired effects</h3><ul>{{range .Intent.DesiredEffects}}<li>{{.}}</li>{{else}}<li class="muted">None reported</li>{{end}}</ul></div></div><h3>Ambiguities requiring human clarification</h3><ul>{{range .Intent.Ambiguities}}<li>{{.}}</li>{{else}}<li class="muted">None reported</li>{{end}}</ul></section>
<section class="card"><h2>Baseline “test-the-tests” audit</h2><table><thead><tr><th>Decision</th><th>Check</th><th>Kind</th><th>Baseline exit</th><th>Reason</th></tr></thead><tbody>{{range .BaselineAudits}}<tr><td>{{if .Decision.Keep}}<span class="tag kept">KEPT</span>{{else}}<span class="tag rejected">REJECTED</span>{{end}}</td><td><code>{{.Check.ID}}</code><br>{{.Check.Description}}</td><td>{{.Check.Kind}}</td><td>{{.Verdict}}</td><td>{{.Decision.Reason}}</td></tr>{{else}}<tr><td colspan="5">No baseline audits recorded.</td></tr>{{end}}</tbody></table></section>
<section class="card"><h2>Candidate lab outcome</h2>{{if .FixAttempts}}<h3>Initial candidate</h3><p>Exit {{.InitialCandidateResult.ExitCode}} · {{.InitialCandidateResult.Passed}} passed · {{.InitialCandidateResult.Failed}} failed</p>{{if .InitialCandidateResult.Failures}}<ul>{{range .InitialCandidateResult.Failures}}<li><strong>[{{.Status}}] {{.Check}}</strong> — {{.Reason}}</li>{{end}}</ul>{{end}}<h3>Final candidate after remediation</h3>{{end}}<p>Exit {{.CandidateResult.ExitCode}} · {{.CandidateResult.Passed}} passed · {{.CandidateResult.Failed}} failed</p>{{if not .FixAttempts}}{{if .CandidateResult.Failures}}<h3>Localized failures</h3><ul>{{range .CandidateResult.Failures}}<li><strong>[{{.Status}}] {{.Check}}</strong> — {{.Reason}}</li>{{end}}</ul>{{end}}{{end}}{{if .ValidatedYAML}}<details><summary>Immutable validated Netdryrun specification</summary><pre>{{.ValidatedYAML}}</pre></details>{{end}}</section>
{{if .Fixes}}<section class="card"><h2>Bounded config remediation</h2>{{range .Fixes}}<h3>Attempt {{.Attempt}} · exit {{.Result.ExitCode}}</h3><p>{{.Summary}}</p><pre>{{.Diff}}</pre>{{end}}</section>{{end}}
{{if .NexusCalls}}<section class="card"><h2>Fireworks Nexus telemetry</h2><div class="meta"><div><span class="label">Resolved model(s)</span>{{.Models}}</div><div><span class="label">API calls</span>{{len .NexusCalls}}</div><div><span class="label">Tokens</span>{{.Usage.TotalTokens}} total · {{.Usage.PromptTokens}} prompt · {{.Usage.CompletionTokens}} completion · {{.Usage.CachedTokens}} cached</div></div><table><thead><tr><th>Call</th><th>Resolved model</th><th>Prompt</th><th>Completion</th><th>Cached</th><th>Total</th></tr></thead><tbody>{{range $i, $u := .NexusCalls}}<tr><td>{{inc $i}}</td><td>{{$u.ResolvedModel}}</td><td>{{$u.PromptTokens}}</td><td>{{$u.CompletionTokens}}</td><td>{{$u.CachedTokens}}</td><td>{{$u.TotalTokens}}</td></tr>{{end}}</tbody></table></section>{{end}}
<p class="footer">Generated by ChangeTwin. Netdryrun is used as an unmodified external CLI.</p>
</main></body></html>`))

// FormatReportHTML renders a self-contained, XSS-safe human review card. All
// model- and lab-derived strings pass through html/template contextual escaping.
func FormatReportHTML(res Result) (string, error) {
	usage, models := AggregateNexusUsage(res.NexusCalls)
	data := htmlReportData{
		Result: res,
		Usage:  usage,
		Models: strings.Join(models, ", "),
	}
	for _, fix := range res.FixAttempts {
		data.Fixes = append(data.Fixes, htmlFixAttempt{FixAttempt: fix, Diff: corpus.FormatUnifiedDiff(fix.Edits)})
	}
	var out bytes.Buffer
	if err := reportHTMLTemplate.Execute(&out, data); err != nil {
		return "", fmt.Errorf("render HTML report: %w", err)
	}
	return out.String(), nil
}
