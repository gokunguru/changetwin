package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/pipeline"
)

func TestCLIRequiredArguments(t *testing.T) {
	for _, command := range []string{"run-case", "benchmark"} {
		t.Run(command, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=TestCLIHelperProcess", "--", command)
			cmd.Env = append(os.Environ(), "CHANGETWIN_CLI_HELPER=1")
			output, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 {
				t.Fatalf("expected exit 2, output=%s err=%v", output, err)
			}
			if !strings.Contains(string(output), "required") {
				t.Fatalf("expected required-argument error, got %s", output)
			}
		})
	}
}

func TestCLIHelperProcess(t *testing.T) {
	if os.Getenv("CHANGETWIN_CLI_HELPER") != "1" {
		return
	}
	sep := 0
	for i, arg := range os.Args {
		if arg == "--" {
			sep = i + 1
			break
		}
	}
	os.Args = append([]string{"changetwin"}, os.Args[sep:]...)
	main()
}

func TestWriteHTMLReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "review.html")
	res := pipeline.Result{CaseID: "case-1", Ticket: "<script>alert(1)</script>", Outcome: pipeline.OutcomeReadyForApproval, Safe: true}
	if err := writeHTMLReport(path, res); err != nil {
		t.Fatalf("writeHTMLReport failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "&lt;script&gt;alert(1)&lt;/script&gt;") || strings.Contains(string(data), "<script>alert(1)</script>") {
		t.Fatalf("HTML was not safely escaped: %s", data)
	}
}

func TestDefaultCorpusTopo(t *testing.T) {
	for _, want := range []string{"ce1:eth1", "pe1:eth1", "pe1:eth2", "pe1:eth3", "pe2:eth2", "peer1:eth1", "AS65000", "AS65100", "AS65200", "AS65300"} {
		if !strings.Contains(defaultCorpusTopo, want) {
			t.Errorf("default topology missing %q", want)
		}
	}
}

func TestLoadSingleCase(t *testing.T) {
	if _, err := loadSingleCase([]byte(`[{"id":"01-one"}]`), ""); err == nil || !strings.Contains(err.Error(), "--case-id") {
		t.Fatalf("expected --case-id error, got %v", err)
	}
	c, err := loadSingleCase([]byte(`[{"id":"01-one","ticket":"first"},{"id":"02-two","ticket":"second"}]`), "02")
	if err != nil || c.ID != "02-two" || c.Ticket != "second" {
		t.Fatalf("unexpected case=%+v err=%v", c, err)
	}
}

func TestCLICheckDiffUsageErrors(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=TestCLIHelperProcess", "--", "check-diff")
	cmd.Env = append(os.Environ(), "CHANGETWIN_CLI_HELPER=1")
	output, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 3 {
		t.Fatalf("expected exit 3, output=%s err=%v", output, err)
	}
	if !strings.Contains(string(output), "required") {
		t.Fatalf("expected required-argument error, got %s", output)
	}
}

func writeCheckDiffFixture(t *testing.T) (before, after, planPath, work string) {
	t.Helper()
	root := t.TempDir()
	before = filepath.Join(root, "before")
	after = filepath.Join(root, "after")
	for _, dir := range []string{before, after} {
		if err := os.MkdirAll(filepath.Join(dir, "configs"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	topo := "name: t\ntopology:\n  nodes:\n    r1:\n      binds: []\n    r2:\n      binds: []\n  links:\n    - endpoints: [\"r1:eth1\", \"r2:eth1\"]\n"
	if err := os.WriteFile(filepath.Join(before, "topology.clab.yml"), []byte(topo), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(after, "topology.clab.yml"), []byte(topo), 0o644); err != nil {
		t.Fatal(err)
	}
	beforeCfg := "hostname r1\n!\nrouter bgp 100\n neighbor 10.0.0.2 remote-as 200\n"
	afterCfg := "hostname r1\n!\nrouter bgp 100\n neighbor 10.0.0.2 remote-as 200\n neighbor 10.0.0.2 route-map SAFE in\n"
	if err := os.WriteFile(filepath.Join(before, "configs", "r1.conf"), []byte(beforeCfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(after, "configs", "r1.conf"), []byte(afterCfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(before, "configs", "r2.conf"), []byte("hostname r2\nrouter bgp 200\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(after, "configs", "r2.conf"), []byte("hostname r2\nrouter bgp 200\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	planPath = filepath.Join(root, "plan.json")
	plan := `{"plan":{"lab_file":"topology.clab.yml","timeout":30,"intent":{"ticket_id":"CHG-00","summary":"test change","protected_flows":["session"],"desired_effects":[],"ambiguities":[],"target_devices_hint":["r1"]},"items":[{"id":"sess","kind":"protection","description":"session up","check":{"type":"bgp_session","name":"session up","node":"r1","neighbor":"10.0.0.2"}}]}}`
	if err := os.WriteFile(planPath, []byte(plan), 0o644); err != nil {
		t.Fatal(err)
	}
	work = filepath.Join(root, "work")
	return before, after, planPath, work
}

func installFakeNetdryrun(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	script := `#!/bin/sh
if [ "$1" = "validate" ]; then exit 0; fi
target="$2"
case "$CHANGETWIN_FAKE_MODE" in
  block)
    case "$target" in
      */candidate/*) echo "[FAIL] fake-check -- broken (0.01s)"; exit 1;;
    esac
    ;;
  inconclusive)
    case "$target" in
      */candidate/*) echo "[FAIL] fake-check -- inconclusive: could not prove (0.01s)"; exit 3;;
    esac
    ;;
esac
echo "[PASS] fake-check (0.01s)"
exit 0
`
	path := filepath.Join(bin, "netdryrun")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func runCheckDiffCLI(t *testing.T, mode string, args ...string) (string, int) {
	t.Helper()
	fakeBin := installFakeNetdryrun(t)
	cmd := exec.Command(os.Args[0], append([]string{"-test.run=TestCLIHelperProcess", "--", "check-diff"}, args...)...)
	env := append(os.Environ(), "CHANGETWIN_CLI_HELPER=1", "PATH="+fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if mode != "" {
		env = append(env, "CHANGETWIN_FAKE_MODE="+mode)
	}
	cmd.Env = env
	output, err := cmd.CombinedOutput()
	if err == nil {
		return string(output), 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(output), exitErr.ExitCode()
	}
	t.Fatalf("run check-diff: %v", err)
	return "", -1
}

func TestCLICheckDiffRejectsWorkContainingInputs(t *testing.T) {
	root := t.TempDir()
	before := filepath.Join(root, "baseline")
	after := filepath.Join(root, "after")
	for _, dir := range []string{before, after} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	marker := filepath.Join(before, "keep.conf")
	if err := os.WriteFile(marker, []byte("do not delete"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := runCheckDiffCLI(t, "",
		"--work", root, "--before", before, "--after", after, "--ticket", "change")
	if code != 3 || !strings.Contains(out, "overlaps") {
		t.Fatalf("expected overlap error exit 3, got %d: %s", code, out)
	}
	if data, err := os.ReadFile(marker); err != nil || string(data) != "do not delete" {
		t.Fatalf("input lab was modified: data=%q err=%v", data, err)
	}
}

func TestValidateCheckDiffPathsRejectsNestedAndAliasedPaths(t *testing.T) {
	root := t.TempDir()
	before := filepath.Join(root, "before")
	after := filepath.Join(root, "after")
	for _, dir := range []string{before, after} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := validateCheckDiffPaths(before, after, filepath.Join(before, "work")); err == nil {
		t.Fatal("expected work-inside-before overlap to be rejected")
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(before, alias); err != nil {
		t.Fatal(err)
	}
	if err := validateCheckDiffPaths(before, alias, filepath.Join(root, "work")); err == nil {
		t.Fatal("expected symlinked before/after alias overlap to be rejected")
	}
}

func TestCLICheckDiffOfflinePlanExitCodes(t *testing.T) {
	before, after, planPath, work := writeCheckDiffFixture(t)
	root := filepath.Dir(planPath)
	htmlPath := filepath.Join(root, "review.html")
	prPath := filepath.Join(root, "comment.md")

	out, code := runCheckDiffCLI(t, "",
		"--before", before, "--after", after, "--ticket", "Apply <script>x</script> filter change",
		"--plan", planPath, "--max-fix", "0", "--work", work,
		"--json", "--html", htmlPath, "--pr-comment", prPath)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d: %s", code, out)
	}
	start, end := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if start < 0 || end < start {
		t.Fatalf("no JSON in output: %s", out)
	}
	var res pipeline.Result
	if err := json.Unmarshal([]byte(out[start:end+1]), &res); err != nil {
		t.Fatalf("decode JSON output: %v\n%s", err, out)
	}
	if res.Outcome != pipeline.OutcomeReadyForApproval || !res.Safe || res.ChangeDiff == "" {
		t.Fatalf("unexpected result: %+v", res)
	}
	pr, err := os.ReadFile(prPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Human approval required", "KEPT", "validated checks SHA-256"} {
		if !strings.Contains(string(pr), want) {
			t.Errorf("PR comment missing %q", want)
		}
	}
	html, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), "Proposed configuration diff") || strings.Contains(string(html), "<script>x</script>") {
		t.Fatalf("unexpected HTML output")
	}

	if out, code := runCheckDiffCLI(t, "block",
		"--before", before, "--after", after, "--ticket", "change", "--plan", planPath,
		"--max-fix", "0", "--work", work); code != 1 {
		t.Fatalf("expected blocked exit 1, got %d: %s", code, out)
	}
	if out, code := runCheckDiffCLI(t, "inconclusive",
		"--before", before, "--after", after, "--ticket", "change", "--plan", planPath,
		"--max-fix", "0", "--work", work); code != 2 {
		t.Fatalf("expected inconclusive exit 2, got %d: %s", code, out)
	}

	// Topology differences are rejected as a usage/runtime error (exit 3).
	if err := os.WriteFile(filepath.Join(after, "topology.clab.yml"), []byte("name: other\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, code := runCheckDiffCLI(t, "",
		"--before", before, "--after", after, "--ticket", "change", "--plan", planPath,
		"--work", work); code != 3 || !strings.Contains(out, "topology file differs") {
		t.Fatalf("expected topology error exit 3, got %d: %s", code, out)
	}
}
