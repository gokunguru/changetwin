// Package benchmark runs ChangeTwin across a frozen corpus of network change cases,
// computes confusion-matrix metrics, and emits resumable JSONL logs + Markdown scorecards.
package benchmark

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/nexus"
	"github.com/gokunguru/changetwin/internal/pipeline"
)

// CaseItem extends corpus.Case with optional category metadata for grouped reporting.
type CaseItem struct {
	ID       string        `json:"id"`
	Category string        `json:"category,omitempty"`
	Ticket   string        `json:"ticket"`
	Expected string        `json:"expected"` // "safe" or "unsafe"
	Edits    []corpus.Edit `json:"edits"`
}

// CaseRecord captures the scored outcome for one benchmark case.
type CaseRecord struct {
	ID                   string           `json:"id"`
	Category             string           `json:"category,omitempty"`
	Expected             string           `json:"expected"`
	Predicted            string           `json:"predicted"` // "safe", "unsafe", or "error"
	Correct              bool             `json:"correct"`
	Remediated           bool             `json:"remediated,omitempty"`
	RunError             bool             `json:"run_error,omitempty"`
	Outcome              pipeline.Outcome `json:"outcome"`
	KeptChecks           int              `json:"kept_checks"`
	RejectedChecks       int              `json:"rejected_checks"`
	SyntaxRejectedChecks int              `json:"syntax_rejected_checks,omitempty"`
	DurationSec          float64          `json:"duration_sec"`
	NexusCalls           int              `json:"nexus_calls,omitempty"`
	ResolvedModels       []string         `json:"resolved_models,omitempty"`
	PromptTokens         int              `json:"prompt_tokens,omitempty"`
	CompletionTokens     int              `json:"completion_tokens,omitempty"`
	CachedTokens         int              `json:"cached_tokens,omitempty"`
	TotalTokens          int              `json:"total_tokens,omitempty"`
	Error                string           `json:"error,omitempty"`
}

// Summary aggregates benchmark accuracy and confusion-matrix counts.
type Summary struct {
	Total                int      `json:"total"`
	Correct              int      `json:"correct"`
	AccuracyPct          float64  `json:"accuracy_pct"`
	TrueSafe             int      `json:"true_safe"`
	FalseBlocked         int      `json:"false_blocked"`
	CaughtUnsafe         int      `json:"caught_unsafe"`
	MissedUnsafe         int      `json:"missed_unsafe"`
	InconclusiveOrError  int      `json:"inconclusive_or_error"`
	Inconclusive         int      `json:"inconclusive"`
	NoValidChecks        int      `json:"no_valid_checks"`
	ExecutionErrors      int      `json:"execution_errors"`
	RemediatedCount      int      `json:"remediated_count"`
	SyntaxRejectedChecks int      `json:"syntax_rejected_checks,omitempty"`
	NexusCalls           int      `json:"nexus_calls,omitempty"`
	PromptTokens         int      `json:"prompt_tokens,omitempty"`
	CompletionTokens     int      `json:"completion_tokens,omitempty"`
	CachedTokens         int      `json:"cached_tokens,omitempty"`
	TotalTokens          int      `json:"total_tokens,omitempty"`
	ResolvedModels       []string `json:"resolved_models,omitempty"`
}

// PipelineRunner abstracts pipeline execution for deterministic unit tests.
type PipelineRunner interface {
	Run(ctx context.Context, req pipeline.Request) (pipeline.Result, error)
}

// Options configures a benchmark run.
type Options struct {
	BaseDir         string
	WorkRoot        string
	TopologySummary string
	OnlyIDs         map[string]bool
	Resume          bool
	OutJSONL        string
	Progress        io.Writer
	// Prefetch, when set, is called for up to PrefetchDepth upcoming cases before each
	// lab run so their Nexus planning overlaps the current lab execution.
	Prefetch      func(req pipeline.Request)
	PrefetchDepth int
}

// LoadCases reads a JSON array of frozen CaseItem benchmarks.
func LoadCases(path string) ([]CaseItem, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read cases %s: %w", path, err)
	}
	var items []CaseItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("decode cases %s: %w", path, err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("cases file %s is empty", path)
	}
	return items, nil
}

// PredictedVerdict maps an orchestrator Result back to whether the proposed
// (unremediated) change was "safe", "unsafe", or "error".
func PredictedVerdict(res pipeline.Result) string {
	switch res.Outcome {
	case pipeline.OutcomeReadyForApproval:
		return "safe"
	case pipeline.OutcomeFixedReadyForApproval, pipeline.OutcomeEscalateHumanReview,
		pipeline.OutcomeEscalateScopeAmbiguity:
		// Fixed/escalated mean the proposed change failed validated checks
		// before any fix; the scope gate escalates deterministically without
		// trusting the LLM, so its verdict is also "unsafe".
		return "unsafe"
	default:
		return "error"
	}
}

// Run executes matching cases sequentially, writing incremental JSONL records so runs can resume cleanly.
func Run(ctx context.Context, runner PipelineRunner, cases []CaseItem, opts Options) ([]CaseRecord, Summary, error) {
	if runner == nil {
		return nil, Summary{}, fmt.Errorf("benchmark runner must not be nil")
	}
	if strings.TrimSpace(opts.BaseDir) == "" || strings.TrimSpace(opts.WorkRoot) == "" {
		return nil, Summary{}, fmt.Errorf("BaseDir and WorkRoot are required")
	}

	existing := make(map[string]CaseRecord)
	if opts.Resume && strings.TrimSpace(opts.OutJSONL) != "" {
		loaded, err := readExistingJSONL(opts.OutJSONL)
		if err != nil {
			return nil, Summary{}, err
		}
		for _, rec := range loaded {
			existing[rec.ID] = rec
		}
	}

	var outFile *os.File
	if strings.TrimSpace(opts.OutJSONL) != "" {
		if err := os.MkdirAll(filepath.Dir(opts.OutJSONL), 0o755); err != nil {
			return nil, Summary{}, fmt.Errorf("create output dir: %w", err)
		}
		flags := os.O_CREATE | os.O_WRONLY
		if opts.Resume {
			flags |= os.O_APPEND
		} else {
			flags |= os.O_TRUNC
		}
		f, err := os.OpenFile(opts.OutJSONL, flags, 0o644)
		if err != nil {
			return nil, Summary{}, fmt.Errorf("open jsonl %s: %w", opts.OutJSONL, err)
		}
		defer f.Close()
		outFile = f
	}

	var selected []CaseItem
	for _, c := range cases {
		if len(opts.OnlyIDs) > 0 && !opts.OnlyIDs[c.ID] {
			continue
		}
		selected = append(selected, c)
	}

	reqFor := func(c CaseItem) pipeline.Request {
		return pipeline.Request{
			BaseDir:         opts.BaseDir,
			WorkDir:         filepath.Join(opts.WorkRoot, c.ID),
			TopologySummary: opts.TopologySummary,
			Case: corpus.Case{
				ID:       c.ID,
				Ticket:   c.Ticket,
				Expected: c.Expected,
				Edits:    c.Edits,
			},
		}
	}

	records := make([]CaseRecord, 0, len(selected))
	for idx, c := range selected {
		if opts.Prefetch != nil && opts.PrefetchDepth > 0 {
			queued := 0
			for j := idx; j < len(selected) && queued < opts.PrefetchDepth; j++ {
				if _, done := existing[selected[j].ID]; done {
					continue
				}
				opts.Prefetch(reqFor(selected[j]))
				queued++
			}
		}
		if prev, ok := existing[c.ID]; ok {
			if opts.Progress != nil {
				fmt.Fprintf(opts.Progress, "[%d/%d] %s (resumed: %s)\n", idx+1, len(selected), c.ID, prev.Predicted)
			}
			records = append(records, prev)
			continue
		}

		if opts.Progress != nil {
			fmt.Fprintf(opts.Progress, "[%d/%d] running %s...\n", idx+1, len(selected), c.ID)
		}
		start := time.Now()
		res, err := runner.Run(ctx, reqFor(c))
		dur := time.Since(start).Seconds()
		if nexus.IsRateLimit(err) {
			return records, Summarize(records), fmt.Errorf("case %s paused by Fireworks rate limit: %w", c.ID, err)
		}
		if data, marshalErr := json.MarshalIndent(res, "", "  "); marshalErr == nil {
			artifactDir := filepath.Join(opts.WorkRoot, c.ID)
			if mkdirErr := os.MkdirAll(artifactDir, 0o755); mkdirErr != nil {
				return records, Summarize(records), fmt.Errorf("create result artifact dir for %s: %w", c.ID, mkdirErr)
			}
			artifactPath := filepath.Join(artifactDir, "result.json")
			if writeErr := os.WriteFile(artifactPath, append(data, '\n'), 0o644); writeErr != nil {
				return records, Summarize(records), fmt.Errorf("write result artifact for %s: %w", c.ID, writeErr)
			}
		}

		rec := CaseRecord{
			ID:          c.ID,
			Category:    c.Category,
			Expected:    c.Expected,
			DurationSec: dur,
		}
		if err != nil {
			rec.Predicted = "error"
			rec.RunError = true
			rec.Outcome = pipeline.OutcomeInconclusive
			rec.Error = err.Error()
		} else {
			rec.Outcome = res.Outcome
			rec.Predicted = PredictedVerdict(res)
			rec.Correct = rec.Predicted == c.Expected
			rec.Remediated = res.Outcome == pipeline.OutcomeFixedReadyForApproval
			rec.Error = res.EscalationNote
		}
		rec.KeptChecks = len(res.KeptChecks)
		rec.RejectedChecks = len(res.BaselineAudits) - len(res.KeptChecks)
		for _, audit := range res.BaselineAudits {
			if strings.Contains(audit.Decision.Reason, "netdryrun validate rejected syntax") ||
				strings.Contains(audit.Decision.Reason, "planner schema validation rejected") {
				rec.SyntaxRejectedChecks++
			}
		}
		usage, models := pipeline.AggregateNexusUsage(res.NexusCalls)
		rec.NexusCalls = len(res.NexusCalls)
		rec.ResolvedModels = models
		rec.PromptTokens = usage.PromptTokens
		rec.CompletionTokens = usage.CompletionTokens
		rec.CachedTokens = usage.CachedTokens
		rec.TotalTokens = usage.TotalTokens
		records = append(records, rec)
		if opts.Progress != nil {
			mark := "FAIL"
			if rec.Correct {
				mark = "PASS"
			}
			fmt.Fprintf(opts.Progress, "  -> %s (%s) [kept=%d rej=%d] in %.1fs\n",
				rec.Predicted, mark, rec.KeptChecks, rec.RejectedChecks, rec.DurationSec)
		}

		if outFile != nil {
			line, _ := json.Marshal(rec)
			if _, werr := outFile.Write(append(line, '\n')); werr != nil {
				return records, Summarize(records), fmt.Errorf("write jsonl record %s: %w", c.ID, werr)
			}
		}
	}

	return records, Summarize(records), nil
}

// Summarize computes accuracy and confusion-matrix statistics across records.
func Summarize(records []CaseRecord) Summary {
	s := Summary{Total: len(records)}
	seenModels := make(map[string]bool)
	for _, r := range records {
		s.NexusCalls += r.NexusCalls
		s.SyntaxRejectedChecks += r.SyntaxRejectedChecks
		s.PromptTokens += r.PromptTokens
		s.CompletionTokens += r.CompletionTokens
		s.CachedTokens += r.CachedTokens
		s.TotalTokens += r.TotalTokens
		for _, model := range r.ResolvedModels {
			if model != "" && !seenModels[model] {
				seenModels[model] = true
				s.ResolvedModels = append(s.ResolvedModels, model)
			}
		}
		if r.Correct {
			s.Correct++
		}
		if r.Remediated {
			s.RemediatedCount++
		}
		switch {
		case r.Predicted == "error":
			s.InconclusiveOrError++
			switch {
			case r.RunError:
				s.ExecutionErrors++
			case r.Outcome == pipeline.OutcomeEscalateNoValidChecks:
				s.NoValidChecks++
			case r.Outcome == pipeline.OutcomeInconclusive:
				s.Inconclusive++
			}
		case r.Expected == "safe" && r.Predicted == "safe":
			s.TrueSafe++
		case r.Expected == "safe" && r.Predicted == "unsafe":
			s.FalseBlocked++
		case r.Expected == "unsafe" && r.Predicted == "unsafe":
			s.CaughtUnsafe++
		case r.Expected == "unsafe" && r.Predicted == "safe":
			s.MissedUnsafe++
		}
	}
	if s.Total > 0 {
		s.AccuracyPct = (float64(s.Correct) / float64(s.Total)) * 100.0
	}
	return s
}

// FormatScorecardMarkdown formats a summary and per-case results table for README/reporting.
func FormatScorecardMarkdown(title string, s Summary, records []CaseRecord) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Benchmark Scorecard: %s\n\n", title)
	fmt.Fprintf(&b, "- **Accuracy**: %d/%d (%.1f%%)\n", s.Correct, s.Total, s.AccuracyPct)
	fmt.Fprintf(&b, "- **Harmful changes caught**: %d (missed: %d)\n", s.CaughtUnsafe, s.MissedUnsafe)
	fmt.Fprintf(&b, "- **Safe changes approved**: %d (false-blocked: %d)\n", s.TrueSafe, s.FalseBlocked)
	fmt.Fprintf(&b, "- **Inconclusive / Error**: %d\n", s.InconclusiveOrError)
	fmt.Fprintf(&b, "- **Breakdown**: %d inconclusive, %d no-valid-checks, %d execution errors\n", s.Inconclusive, s.NoValidChecks, s.ExecutionErrors)
	fmt.Fprintf(&b, "- **Candidate checks rejected by schema/syntax gates**: %d\n", s.SyntaxRejectedChecks)
	if s.RemediatedCount > 0 {
		fmt.Fprintf(&b, "- **Caught & auto-remediated within 2 attempts**: %d\n", s.RemediatedCount)
	}
	if s.NexusCalls > 0 {
		fmt.Fprintf(&b, "- **Nexus resolved model(s)**: `%s`\n", strings.Join(s.ResolvedModels, ", "))
		fmt.Fprintf(&b, "- **Nexus usage**: %d calls; %d prompt + %d completion = %d total tokens (%d cached)\n",
			s.NexusCalls, s.PromptTokens, s.CompletionTokens, s.TotalTokens, s.CachedTokens)
	}

	b.WriteString("\n| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |\n")
	b.WriteString("| --- | --- | --- | --- | --- | ---: | --- | ---: |\n")
	for _, r := range records {
		mark := "FAIL"
		if r.Correct {
			mark = "PASS"
		}
		model := strings.Join(r.ResolvedModels, ", ")
		tokens := "—"
		if r.NexusCalls > 0 {
			tokens = fmt.Sprintf("%d/%d/%d", r.PromptTokens, r.CompletionTokens, r.CachedTokens)
		}
		if model == "" {
			model = "—"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s (%s) | %d/%d | `%s` | %.1f | %s | %s |\n",
			r.ID, r.Expected, r.Predicted, mark, r.KeptChecks, r.RejectedChecks, r.Outcome, r.DurationSec, model, tokens)
	}
	return b.String()
}

func readExistingJSONL(path string) ([]CaseRecord, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open existing jsonl %s: %w", path, err)
	}
	defer f.Close()

	var out []CaseRecord
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var rec CaseRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return nil, fmt.Errorf("decode existing jsonl line: %w", err)
		}
		out = append(out, rec)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("scan existing jsonl %s: %w", path, err)
	}
	return out, nil
}
