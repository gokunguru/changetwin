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

func requireGitCLI(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git CLI not available")
	}
}

func gitCLI(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_CONFIG_NOSYSTEM=1",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeRepoFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// writeGitLabRepo creates a temp git repository with a lab/ subdirectory,
// baseline commit, and a change commit on top. It returns the repo path, the
// static plan path and a scratch work directory.
func writeGitLabRepo(t *testing.T) (repo, planPath, work string) {
	t.Helper()
	repo = t.TempDir()
	gitCLI(t, repo, "init", "-q", "-b", "main")
	topo := "name: t\ntopology:\n  nodes:\n    r1:\n      binds: []\n    r2:\n      binds: []\n  links:\n    - endpoints: [\"r1:eth1\", \"r2:eth1\"]\n"
	writeRepoFile(t, repo, "lab/topology.clab.yml", topo)
	writeRepoFile(t, repo, "lab/configs/r1.conf", "hostname r1\n!\nrouter bgp 100\n neighbor 10.0.0.2 remote-as 200\n")
	writeRepoFile(t, repo, "lab/configs/r2.conf", "hostname r2\nrouter bgp 200\n")
	gitCLI(t, repo, "add", "-A")
	gitCLI(t, repo, "commit", "-q", "-m", "baseline")

	writeRepoFile(t, repo, "lab/configs/r1.conf", "hostname r1\n!\nrouter bgp 100\n neighbor 10.0.0.2 remote-as 200\n neighbor 10.0.0.2 route-map SAFE in\n")
	gitCLI(t, repo, "add", "-A")
	gitCLI(t, repo, "commit", "-q", "-m", "change")

	planPath = filepath.Join(t.TempDir(), "plan.json")
	plan := `{"plan":{"lab_file":"topology.clab.yml","timeout":30,"intent":{"ticket_id":"CHG-00","summary":"test change","protected_flows":["session"],"desired_effects":[],"ambiguities":[],"target_devices_hint":["r1"]},"items":[{"id":"sess","kind":"protection","description":"session up","check":{"type":"bgp_session","name":"session up","node":"r1","neighbor":"10.0.0.2"}}]}}`
	if err := os.WriteFile(planPath, []byte(plan), 0o644); err != nil {
		t.Fatal(err)
	}
	work = filepath.Join(t.TempDir(), "work")
	return repo, planPath, work
}

func decodeResultJSON(t *testing.T, out string) pipeline.Result {
	t.Helper()
	start, end := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if start < 0 || end < start {
		t.Fatalf("no JSON in output: %s", out)
	}
	var res pipeline.Result
	if err := json.Unmarshal([]byte(out[start:end+1]), &res); err != nil {
		t.Fatalf("decode JSON output: %v\n%s", err, out)
	}
	return res
}

func TestCLICheckDiffGitFlagValidation(t *testing.T) {
	requireGitCLI(t)
	repo, _, _ := writeGitLabRepo(t)
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"git-ref with before", []string{"--git-ref", "HEAD~1..HEAD", "--before", "x", "--ticket", "t"}, "mutually exclusive"},
		{"staged with after", []string{"--staged", "--after", "y", "--ticket", "t"}, "mutually exclusive"},
		{"git-ref and staged", []string{"--git-ref", "HEAD~1..HEAD", "--staged", "--ticket", "t"}, "mutually exclusive"},
		{"malformed range", []string{"--git-ref", "HEAD", "--repo", repo, "--ticket", "t"}, "expected BASE..HEAD"},
		{"rev starting dash", []string{"--git-ref=-bad..HEAD", "--repo", repo, "--ticket", "t"}, "must not start with '-'"},
		{"missing subdir", []string{"--git-ref", "HEAD~1..HEAD", "--repo", repo, "--subdir", "nope", "--ticket", "t"}, "not found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, code := runCheckDiffCLI(t, "", tc.args...)
			if code != 3 {
				t.Fatalf("expected exit 3, got %d: %s", code, out)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("output %q does not contain %q", out, tc.want)
			}
		})
	}
}

func TestCLICheckDiffGitRefOfflinePlan(t *testing.T) {
	requireGitCLI(t)
	repo, planPath, work := writeGitLabRepo(t)
	root := filepath.Dir(planPath)
	htmlPath := filepath.Join(root, "review.html")
	prPath := filepath.Join(root, "comment.md")

	out, code := runCheckDiffCLI(t, "",
		"--git-ref", "HEAD~1..HEAD", "--repo", repo, "--subdir", "lab",
		"--ticket", "Apply route-map to r1", "--plan", planPath, "--max-fix", "0",
		"--work", work, "--json", "--html", htmlPath, "--pr-comment", prPath)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d: %s", code, out)
	}
	res := decodeResultJSON(t, out)
	if res.Outcome != pipeline.OutcomeReadyForApproval || !res.Safe {
		t.Fatalf("unexpected result: %+v", res)
	}
	if !strings.Contains(res.ChangeDiff, "route-map SAFE") {
		t.Fatalf("expected derived change diff, got %q", res.ChangeDiff)
	}
	if _, err := os.Stat(htmlPath); err != nil {
		t.Fatalf("HTML report not written: %v", err)
	}
	if _, err := os.Stat(prPath); err != nil {
		t.Fatalf("PR comment not written: %v", err)
	}
}

func TestCLICheckDiffGitThreeDotOfflinePlan(t *testing.T) {
	requireGitCLI(t)
	repo, planPath, work := writeGitLabRepo(t)
	gitCLI(t, repo, "checkout", "-q", "-b", "feature")
	gitCLI(t, repo, "checkout", "-q", "main")
	gitCLI(t, repo, "reset", "-q", "--hard", "HEAD~1")
	writeRepoFile(t, repo, "README.md", "unrelated\n")
	gitCLI(t, repo, "add", "-A")
	gitCLI(t, repo, "commit", "-q", "-m", "unrelated")

	out, code := runCheckDiffCLI(t, "",
		"--git-ref", "main...feature", "--repo", repo, "--subdir", "lab",
		"--ticket", "Apply route-map to r1", "--plan", planPath, "--max-fix", "0",
		"--work", work, "--json")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d: %s", code, out)
	}
	res := decodeResultJSON(t, out)
	if res.Outcome != pipeline.OutcomeReadyForApproval {
		t.Fatalf("unexpected outcome: %+v", res)
	}
}

func TestCLICheckDiffStagedOfflinePlan(t *testing.T) {
	requireGitCLI(t)
	repo, planPath, work := writeGitLabRepo(t)
	gitCLI(t, repo, "reset", "-q", "--hard", "HEAD~1")
	writeRepoFile(t, repo, "lab/configs/r1.conf", "hostname r1\n!\nrouter bgp 100\n neighbor 10.0.0.2 remote-as 200\n")
	writeRepoFile(t, repo, "lab/configs/r1.conf", "hostname r1\n!\nrouter bgp 100\n neighbor 10.0.0.2 remote-as 200\n neighbor 10.0.0.2 route-map STAGED in\n")
	gitCLI(t, repo, "add", "lab/configs/r1.conf")

	out, code := runCheckDiffCLI(t, "",
		"--staged", "--repo", repo, "--subdir", "lab",
		"--ticket", "Apply route-map to r1", "--plan", planPath, "--max-fix", "0",
		"--work", work, "--json")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d: %s", code, out)
	}
	res := decodeResultJSON(t, out)
	if !strings.Contains(res.ChangeDiff, "route-map STAGED") {
		t.Fatalf("expected staged change in diff, got %q", res.ChangeDiff)
	}
}

func TestCLICheckDiffGitNoChangeSkipsPlanner(t *testing.T) {
	requireGitCLI(t)
	repo := t.TempDir()
	gitCLI(t, repo, "init", "-q", "-b", "main")
	writeRepoFile(t, repo, "lab/topology.clab.yml", "name: t\n")
	writeRepoFile(t, repo, "lab/configs/r1.conf", "hostname r1\n")
	gitCLI(t, repo, "add", "-A")
	gitCLI(t, repo, "commit", "-q", "-m", "baseline")
	writeRepoFile(t, repo, "README.md", "docs only\n")
	gitCLI(t, repo, "add", "-A")
	gitCLI(t, repo, "commit", "-q", "-m", "docs")

	work := filepath.Join(t.TempDir(), "work")
	cmd := exec.Command(os.Args[0], "-test.run=TestCLIHelperProcess", "--", "check-diff",
		"--git-ref", "HEAD~1..HEAD", "--repo", repo, "--subdir", "lab",
		"--ticket", "docs only", "--work", work)
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "FIREWORKS_API_KEY=") || strings.HasPrefix(kv, "FIREWORKS_MODEL=") {
			continue
		}
		env = append(env, kv)
	}
	cmd.Env = append(env, "CHANGETWIN_CLI_HELPER=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 0 {
			t.Fatalf("expected exit 0, got %v: %s", err, out)
		}
	}
	if !strings.Contains(string(out), "No config change") {
		t.Fatalf("expected no-change message, got %s", out)
	}
	if _, err := os.Stat(work); !os.IsNotExist(err) {
		t.Fatalf("work directory should not be created on no-change path: %v", err)
	}
}
