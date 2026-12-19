package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/filter"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/pipeline"
	"github.com/gokunguru/changetwin/internal/planner"
	"github.com/gokunguru/changetwin/internal/schema"
)

func sampleResultJSON(t *testing.T) string {
	t.Helper()
	res := pipeline.Result{
		CaseID:          "check-diff",
		Ticket:          "Change <script>alert(1)</script> on r1",
		ChangeDiff:      "--- a/configs/r1.conf\n+++ b/configs/r1.conf\n@@\n-old\n+new\n",
		Outcome:         pipeline.OutcomeFixedReadyForApproval,
		Safe:            true,
		ValidatedSHA256: "0123456789abcdef0123456789abcdef",
		Intent:          schema.Intent{Summary: "Replace the filter", Ambiguities: []string{"Confirm scope"}},
		BaselineAudits: []pipeline.BaselineAudit{{
			Check:    planner.PlannedCheck{ID: "guard", Kind: schema.KindProtection},
			Decision: filter.Decision{Keep: true, Reason: "holds"},
		}},
		InitialCandidateResult: netdryrun.RunResult{ExitCode: 1, Passed: 1, Failed: 1},
		CandidateResult:        netdryrun.RunResult{ExitCode: 0, Passed: 2},
		FixAttempts: []pipeline.FixAttempt{{
			Attempt: 1, Summary: "Restore filter",
			Edits:  []corpus.Edit{{Node: "r1", Replace: "old", With: "new"}},
			Result: netdryrun.RunResult{ExitCode: 0, Passed: 2},
		}},
		NexusCalls: []schema.NexusUsage{{ResolvedModel: "m1", PromptTokens: 5, CompletionTokens: 7, TotalTokens: 12}},
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "result.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func runCLICommand(t *testing.T, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], append([]string{"-test.run=TestCLIHelperProcess", "--"}, args...)...)
	cmd.Env = append(os.Environ(), "CHANGETWIN_CLI_HELPER=1")
	output, err := cmd.CombinedOutput()
	if err == nil {
		return string(output), 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(output), exitErr.ExitCode()
	}
	t.Fatalf("run CLI: %v", err)
	return "", -1
}

func TestCLIRenderOfflineArtifacts(t *testing.T) {
	resultPath := sampleResultJSON(t)
	outDir := filepath.Join(t.TempDir(), "out", "nested")
	htmlPath := filepath.Join(outDir, "review.html")
	prPath := filepath.Join(outDir, "comment.md")
	svgPath := filepath.Join(outDir, "card.svg")

	out, code := runCLICommand(t, "render", "--result", resultPath, "--html", htmlPath, "--pr-comment", prPath, "--svg", svgPath)
	if code != 0 {
		t.Fatalf("render exit %d: %s", code, out)
	}

	html, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"AUTO-REMEDIATED — READY FOR REVIEW",
		"&#43;&#43;&#43; b/configs/r1.conf",
		"&lt;script&gt;alert(1)&lt;/script&gt;",
		"SHA-256 LOCK",
		"0123456789abcdef0123456789abcdef",
	} {
		if !strings.Contains(string(html), want) {
			t.Errorf("HTML missing %q", want)
		}
	}
	if strings.Contains(string(html), "<script>alert(1)</script>") {
		t.Errorf("HTML contains unescaped script")
	}

	pr, err := os.ReadFile(prPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"### 🛠️ ChangeTwin PR gate — `fixed_ready_for_human_approval`",
		"**Ticket:** Change \\<script\\>alert(1)\\</script\\> on r1",
		"**Validated checks SHA-256:** `0123456789abcdef0123456789abcdef`",
		"**Human approval required.**",
	} {
		if !strings.Contains(string(pr), want) {
			t.Errorf("PR comment missing %q:\n%s", want, pr)
		}
	}
	if strings.Contains(string(pr), "<script>") || strings.Contains(string(pr), "</script>") {
		t.Errorf("PR comment contains raw script tag")
	}

	svg, err := os.ReadFile(svgPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<svg", "AUTO-REMEDIATED — READY FOR REVIEW", "&lt;script&gt;", "0123456789abcdef…"} {
		if !strings.Contains(string(svg), want) {
			t.Errorf("SVG missing %q", want)
		}
	}
	if strings.Contains(string(svg), "<script") {
		t.Errorf("SVG contains raw script tag")
	}
}

func TestCLIRenderDefaultsToPRCommentOnStdout(t *testing.T) {
	resultPath := sampleResultJSON(t)
	out, code := runCLICommand(t, "render", "--result", resultPath)
	if code != 0 {
		t.Fatalf("render exit %d: %s", code, out)
	}
	if !strings.Contains(out, "ChangeTwin PR gate") {
		t.Fatalf("expected PR comment on stdout, got: %s", out)
	}
}

func TestCLIRenderUsageAndDecodeErrors(t *testing.T) {
	if out, code := runCLICommand(t, "render"); code != 2 || !strings.Contains(out, "--result is required") {
		t.Fatalf("expected exit 2 with required error, got %d: %s", code, out)
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, code := runCLICommand(t, "render", "--result", bad); code != 1 || !strings.Contains(out, "decode result") {
		t.Fatalf("expected exit 1 decode error, got %d: %s", code, out)
	}
	if out, code := runCLICommand(t, "render", "--result", filepath.Join(t.TempDir(), "missing.json")); code != 1 || !strings.Contains(out, "read result") {
		t.Fatalf("expected exit 1 read error, got %d: %s", code, out)
	}
}
