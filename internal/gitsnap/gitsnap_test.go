package gitsnap

import (
	"archive/tar"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const testTopology = `name: t
topology:
  nodes:
    r1:
      binds: []
    r2:
      binds: []
  links:
    - endpoints: ["r1:eth1", "r2:eth1"]
`

const baselineConfig = "hostname r1\n!\nrouter bgp 100\n neighbor 10.0.0.2 remote-as 200\n"

const changedConfig = "hostname r1\n!\nrouter bgp 100\n neighbor 10.0.0.2 remote-as 200\n neighbor 10.0.0.2 route-map SAFE in\n"

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git CLI not available")
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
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

func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func initRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "main")
	writeFile(t, dir, "lab/topology.clab.yml", testTopology)
	writeFile(t, dir, "lab/configs/r1.conf", baselineConfig)
	writeFile(t, dir, "lab/configs/r2.conf", "hostname r2\nrouter bgp 200\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "baseline")
	return dir
}

func commitChange(t *testing.T, dir, config string) {
	t.Helper()
	writeFile(t, dir, "lab/configs/r1.conf", config)
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "change")
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPrepareRefRange(t *testing.T) {
	requireGit(t)
	repo := initRepo(t)
	commitChange(t, repo, changedConfig)

	snap, err := Prepare(Options{Repo: repo, Subdir: "lab", GitRef: "HEAD~1..HEAD"})
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	defer snap.Close()

	if got := readFile(t, filepath.Join(snap.BaseDir, "configs", "r1.conf")); got != baselineConfig {
		t.Errorf("base config mismatch:\n%s", got)
	}
	if got := readFile(t, filepath.Join(snap.HeadDir, "configs", "r1.conf")); got != changedConfig {
		t.Errorf("head config mismatch:\n%s", got)
	}
	if got := readFile(t, filepath.Join(snap.HeadDir, "topology.clab.yml")); got != testTopology {
		t.Errorf("topology mismatch:\n%s", got)
	}
	if snap.BaseRev == snap.HeadRev {
		t.Errorf("expected distinct revisions, both %s", snap.BaseRev)
	}
	root := snap.Root
	if err := snap.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("snapshot root still exists after Close: %v", err)
	}
}

func TestPrepareThreeDotUsesMergeBase(t *testing.T) {
	requireGit(t)
	repo := initRepo(t)
	runGit(t, repo, "checkout", "-q", "-b", "feature")
	commitChange(t, repo, changedConfig)
	featureTip := runGit(t, repo, "rev-parse", "HEAD")

	runGit(t, repo, "checkout", "-q", "main")
	writeFile(t, repo, "README.md", "unrelated\n")
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "unrelated")

	snap, err := Prepare(Options{Repo: repo, Subdir: "lab", GitRef: "main...feature"})
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	defer snap.Close()

	if got := readFile(t, filepath.Join(snap.BaseDir, "configs", "r1.conf")); got != baselineConfig {
		t.Errorf("base should be merge-base baseline config:\n%s", got)
	}
	if got := readFile(t, filepath.Join(snap.HeadDir, "configs", "r1.conf")); got != changedConfig {
		t.Errorf("head should be feature config:\n%s", got)
	}
	if snap.HeadRev != featureTip {
		t.Errorf("head rev = %s, want %s", snap.HeadRev, featureTip)
	}
}

func TestPrepareStagedUsesIndex(t *testing.T) {
	requireGit(t)
	repo := initRepo(t)
	writeFile(t, repo, "lab/configs/r1.conf", changedConfig)
	runGit(t, repo, "add", "lab/configs/r1.conf")

	snap, err := Prepare(Options{Repo: repo, Subdir: "lab", Staged: true})
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	defer snap.Close()

	if got := readFile(t, filepath.Join(snap.BaseDir, "configs", "r1.conf")); got != baselineConfig {
		t.Errorf("base should be HEAD config:\n%s", got)
	}
	if got := readFile(t, filepath.Join(snap.HeadDir, "configs", "r1.conf")); got != changedConfig {
		t.Errorf("head should be staged config:\n%s", got)
	}
}

func TestPrepareNoChange(t *testing.T) {
	requireGit(t)
	repo := initRepo(t)
	writeFile(t, repo, "README.md", "docs only\n")
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "docs")

	snap, err := Prepare(Options{Repo: repo, Subdir: "lab", GitRef: "HEAD~1..HEAD"})
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	defer snap.Close()
	if got := readFile(t, filepath.Join(snap.BaseDir, "configs", "r1.conf")); got != readFile(t, filepath.Join(snap.HeadDir, "configs", "r1.conf")) {
		t.Errorf("expected identical configs across docs-only commit")
	}
}

func TestPrepareErrors(t *testing.T) {
	requireGit(t)
	repo := initRepo(t)
	commitChange(t, repo, changedConfig)

	cases := []struct {
		name string
		opts Options
		want string
	}{
		{"bad rev", Options{Repo: repo, Subdir: "lab", GitRef: "does-not-exist..HEAD"}, "resolve base"},
		{"rev starting dash", Options{Repo: repo, Subdir: "lab", GitRef: "--output=/tmp/x..HEAD"}, "must not start with '-'"},
		{"head starting dash", Options{Repo: repo, Subdir: "lab", GitRef: "HEAD..-x"}, "must not start with '-'"},
		{"missing separator", Options{Repo: repo, Subdir: "lab", GitRef: "HEAD"}, "expected BASE..HEAD"},
		{"missing subdir", Options{Repo: repo, Subdir: "no-such-lab", GitRef: "HEAD~1..HEAD"}, "not found"},
		{"subdir traversal", Options{Repo: repo, Subdir: "../outside", GitRef: "HEAD~1..HEAD"}, "must stay inside"},
		{"absolute subdir", Options{Repo: repo, Subdir: "/etc", GitRef: "HEAD~1..HEAD"}, "must be relative"},
		{"both ref and staged", Options{Repo: repo, Subdir: "lab", GitRef: "HEAD~1..HEAD", Staged: true}, "either"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snap, err := Prepare(tc.opts)
			if err == nil {
				snap.Close()
				t.Fatalf("expected error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err, tc.want)
			}
		})
	}
}

func TestPrepareStagedMissingSubdir(t *testing.T) {
	requireGit(t)
	repo := initRepo(t)
	if _, err := Prepare(Options{Repo: repo, Subdir: "missing", Staged: true}); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected missing subdir error, got %v", err)
	}
}

func TestSafeArchivePath(t *testing.T) {
	for _, bad := range []string{"", "/abs/path", "../escape", "a/../../escape", `..\escape`, "."} {
		if _, err := safeArchivePath(bad); err == nil {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
	if got, err := safeArchivePath("lab/configs/r1.conf"); err != nil || got != "lab/configs/r1.conf" {
		t.Errorf("unexpected result %q err=%v", got, err)
	}
}

func TestNormalizeSubdir(t *testing.T) {
	if got, err := NormalizeSubdir(""); err != nil || got != "" {
		t.Errorf("empty subdir = %q err=%v", got, err)
	}
	if got, err := NormalizeSubdir("./lab//sub/"); err != nil || got != "lab/sub" {
		t.Errorf("normalized subdir = %q err=%v", got, err)
	}
	if _, err := NormalizeSubdir("lab/../.."); err == nil {
		t.Error("expected traversal rejection")
	}
}

func makeTar(t *testing.T, headers []tar.Header, body string) *bytes.Reader {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, h := range headers {
		hdr := h
		if hdr.Typeflag == tar.TypeReg {
			hdr.Size = int64(len(body))
		}
		if err := tw.WriteHeader(&hdr); err != nil {
			t.Fatal(err)
		}
		if hdr.Typeflag == tar.TypeReg {
			if _, err := tw.Write([]byte(body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func TestExtractTarSkipsSymlinksAndRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	r := makeTar(t, []tar.Header{
		{Name: "lab/configs/r1.conf", Typeflag: tar.TypeReg, Mode: 0o644},
		{Name: "lab/configs/link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"},
	}, "ok\n")
	if err := extractTar(r, dir); err != nil {
		t.Fatalf("extractTar: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "lab", "configs", "r1.conf")); err != nil || string(data) != "ok\n" {
		t.Fatalf("regular file not extracted: data=%q err=%v", data, err)
	}
	if _, err := os.Lstat(filepath.Join(dir, "lab", "configs", "link")); !os.IsNotExist(err) {
		t.Errorf("symlink should have been skipped, lstat err=%v", err)
	}

	bad := makeTar(t, []tar.Header{{Name: "../escape.txt", Typeflag: tar.TypeReg, Mode: 0o644}}, "bad\n")
	if err := extractTar(bad, dir); err == nil || !strings.Contains(err.Error(), "traversal") {
		t.Fatalf("expected traversal rejection, got %v", err)
	}
}
