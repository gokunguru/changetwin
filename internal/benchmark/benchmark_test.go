package benchmark

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/filter"
	"github.com/gokunguru/changetwin/internal/nexus"
	"github.com/gokunguru/changetwin/internal/pipeline"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
)

type mockPipeline struct {
	results map[string]pipeline.Result
	errs    map[string]error
	calls   []string
}

func (m *mockPipeline) Run(_ context.Context, req pipeline.Request) (pipeline.Result, error) {
	m.calls = append(m.calls, req.Case.ID)
	return m.results[req.Case.ID], m.errs[req.Case.ID]
}

func TestBenchmark_RunResumeAndSummarize(t *testing.T) {
	cases := []CaseItem{
		{ID: "06-customer-adds-prefix", Expected: "safe", Ticket: "Add prefix"},
		{ID: "23-fat-finger-third-party-origin", Expected: "unsafe", Ticket: "Originate prefix"},
		{ID: "30-peer-import-filter-removed", Expected: "unsafe", Ticket: "Switch peer policy"},
	}

	mp := &mockPipeline{
		results: map[string]pipeline.Result{
			"06-customer-adds-prefix": {
				CaseID:     "06-customer-adds-prefix",
				Outcome:    pipeline.OutcomeReadyForApproval,
				Safe:       true,
				KeptChecks: []planner.PlannedCheck{{ID: "k1"}},
			},
			"23-fat-finger-third-party-origin": {
				CaseID:     "23-fat-finger-third-party-origin",
				Outcome:    pipeline.OutcomeEscalateHumanReview,
				Safe:       false,
				KeptChecks: []planner.PlannedCheck{{ID: "k1"}},
			},
			"30-peer-import-filter-removed": {
				CaseID:         "30-peer-import-filter-removed",
				Outcome:        pipeline.OutcomeFixedReadyForApproval,
				Safe:           true,
				KeptChecks:     []planner.PlannedCheck{{ID: "k1"}, {ID: "k2"}},
				BaselineAudits: []pipeline.BaselineAudit{{}, {}, {Decision: filter.Decision{Reason: "netdryrun validate rejected syntax: test"}}},
				NexusCalls: []schema.NexusUsage{
					{ResolvedModel: "model-a", PromptTokens: 100, CompletionTokens: 20, CachedTokens: 50, TotalTokens: 120},
					{ResolvedModel: "model-a", PromptTokens: 40, CompletionTokens: 10, CachedTokens: 20, TotalTokens: 50},
				},
			},
		},
	}

	outPath := filepath.Join(t.TempDir(), "results.jsonl")
	workRoot := filepath.Join(t.TempDir(), "work")
	records, sum, err := Run(context.Background(), mp, cases, Options{
		BaseDir:  "/tmp/base",
		WorkRoot: workRoot,
		OnlyIDs:  map[string]bool{"06-customer-adds-prefix": true, "30-peer-import-filter-removed": true},
		OutJSONL: outPath,
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if len(records) != 2 || sum.Correct != 2 || sum.CaughtUnsafe != 1 || sum.TrueSafe != 1 || sum.RemediatedCount != 1 {
		t.Fatalf("unexpected summary %+v records=%+v", sum, records)
	}
	if sum.NexusCalls != 2 || sum.PromptTokens != 140 || sum.CompletionTokens != 30 || sum.CachedTokens != 70 || sum.TotalTokens != 170 {
		t.Fatalf("unexpected Nexus summary: %+v", sum)
	}
	if sum.SyntaxRejectedChecks != 1 {
		t.Fatalf("expected one syntax rejection, got %+v", sum)
	}
	if data, err := os.ReadFile(filepath.Join(workRoot, "30-peer-import-filter-removed", "result.json")); err != nil || !strings.Contains(string(data), "model-a") {
		t.Fatalf("expected full result artifact with telemetry, data=%s err=%v", data, err)
	}

	// Second run with --resume across ALL 3 cases should execute ONLY case 23!
	mp.calls = nil
	records2, sum2, err := Run(context.Background(), mp, cases, Options{
		BaseDir:  "/tmp/base",
		WorkRoot: filepath.Join(t.TempDir(), "work"),
		Resume:   true,
		OutJSONL: outPath,
	})
	if err != nil {
		t.Fatalf("Resume Run failed: %v", err)
	}
	if len(mp.calls) != 1 || mp.calls[0] != "23-fat-finger-third-party-origin" {
		t.Fatalf("expected only case 23 called on resume, got %v", mp.calls)
	}
	if sum2.Total != 3 || sum2.Correct != 3 || sum2.AccuracyPct != 100.0 || len(records2) != 3 {
		t.Fatalf("unexpected resumed summary %+v", sum2)
	}

	md := FormatScorecardMarkdown("ChangeTwin v1", sum2, records2)
	if !strings.Contains(md, "3/3 (100.0%)") || !strings.Contains(md, "OutcomeFixedReadyForApproval") && !strings.Contains(md, "fixed_ready_for_human_approval") {
		t.Fatalf("unexpected markdown:\n%s", md)
	}
	if !strings.Contains(md, "170 total tokens") || !strings.Contains(md, "model-a") {
		t.Fatalf("scorecard missing Nexus telemetry:\n%s", md)
	}
}

func TestSummarizeFailureTaxonomy(t *testing.T) {
	s := Summarize([]CaseRecord{
		{Predicted: "error", Outcome: pipeline.OutcomeInconclusive},
		{Predicted: "error", Outcome: pipeline.OutcomeEscalateNoValidChecks},
		{Predicted: "error", Outcome: pipeline.OutcomeInconclusive, RunError: true},
	})
	if s.InconclusiveOrError != 3 || s.Inconclusive != 1 || s.NoValidChecks != 1 || s.ExecutionErrors != 1 {
		t.Fatalf("unexpected failure taxonomy: %+v", s)
	}
}

func TestBenchmark_ErrorRetainsProviderUsage(t *testing.T) {
	mp := &mockPipeline{
		results: map[string]pipeline.Result{"01-one": {NexusCalls: []schema.NexusUsage{{ResolvedModel: "model-a", TotalTokens: 9}}}},
		errs:    map[string]error{"01-one": errors.New("malformed plan")},
	}
	records, sum, err := Run(context.Background(), mp, []CaseItem{{ID: "01-one", Expected: "safe"}}, Options{
		BaseDir: "/tmp/base", WorkRoot: filepath.Join(t.TempDir(), "work"), OutJSONL: filepath.Join(t.TempDir(), "results.jsonl"),
	})
	if err != nil || len(records) != 1 || records[0].Predicted != "error" || records[0].TotalTokens != 9 || sum.TotalTokens != 9 {
		t.Fatalf("error usage not retained: records=%+v sum=%+v err=%v", records, sum, err)
	}
}

func TestBenchmark_RateLimitDoesNotWriteCaseRecord(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "results.jsonl")
	mp := &mockPipeline{errs: map[string]error{
		"01-one": &nexus.APIError{StatusCode: 429, Message: "session limit"},
	}}
	records, _, err := Run(context.Background(), mp, []CaseItem{{ID: "01-one", Expected: "safe"}}, Options{
		BaseDir: "/tmp/base", WorkRoot: filepath.Join(t.TempDir(), "work"), OutJSONL: outPath,
	})
	if err == nil || !nexus.IsRateLimit(err) || len(records) != 0 {
		t.Fatalf("expected resumable rate-limit error without record, records=%+v err=%v", records, err)
	}
	data, readErr := os.ReadFile(outPath)
	if readErr != nil || len(data) != 0 {
		t.Fatalf("rate-limited case was written: %q err=%v", data, readErr)
	}
}
