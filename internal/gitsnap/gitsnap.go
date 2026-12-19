// Package gitsnap extracts two lab snapshots (base and head) from a git
// repository into a temporary directory so the existing check-diff flow can
// run on them unchanged. It shells out to the git CLI and adds no module
// dependencies.
package gitsnap

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Options selects the repository, lab subdirectory and snapshots to extract.
// Exactly one of GitRef or Staged must be set.
type Options struct {
	Repo   string
	Subdir string
	GitRef string
	Staged bool
}

// Snapshot holds the extracted base and head lab directories. Call Close to
// remove the temporary directory.
type Snapshot struct {
	Root    string
	BaseDir string
	HeadDir string
	BaseRev string
	HeadRev string
}

// Close removes the temporary snapshot directory.
func (s *Snapshot) Close() error {
	if s == nil || s.Root == "" {
		return nil
	}
	return os.RemoveAll(s.Root)
}

// ParseRange splits a git range into base and head revisions. Both BASE..HEAD
// and BASE...HEAD are accepted; threeDot reports whether the base must be
// replaced by merge-base(BASE, HEAD).
func ParseRange(spec string) (base, head string, threeDot bool, err error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return "", "", false, errors.New("empty git ref range")
	}
	if strings.Contains(spec, "...") {
		parts := strings.SplitN(spec, "...", 2)
		base, head, threeDot = parts[0], parts[1], true
	} else if strings.Contains(spec, "..") {
		parts := strings.SplitN(spec, "..", 2)
		base, head, threeDot = parts[0], parts[1], false
	} else {
		return "", "", false, fmt.Errorf("invalid git ref range %q: expected BASE..HEAD or BASE...HEAD", spec)
	}
	if err := validateRevName("base", base); err != nil {
		return "", "", false, err
	}
	if err := validateRevName("head", head); err != nil {
		return "", "", false, err
	}
	return base, head, threeDot, nil
}

func validateRevName(label, rev string) error {
	rev = strings.TrimSpace(rev)
	if rev == "" {
		return fmt.Errorf("git ref range has an empty %s revision", label)
	}
	if strings.HasPrefix(rev, "-") {
		return fmt.Errorf("invalid %s revision %q: revisions must not start with '-'", label, rev)
	}
	if strings.ContainsAny(rev, " \t\r\n") {
		return fmt.Errorf("invalid %s revision %q: whitespace is not allowed", label, rev)
	}
	return nil
}

// NormalizeSubdir validates and normalizes a repository-relative subdirectory.
// An empty result means the repository root.
func NormalizeSubdir(subdir string) (string, error) {
	subdir = strings.TrimSpace(subdir)
	if subdir == "" || subdir == "." {
		return "", nil
	}
	if strings.HasPrefix(subdir, "/") || strings.HasPrefix(subdir, `\`) || filepath.IsAbs(subdir) {
		return "", fmt.Errorf("invalid subdir %q: must be relative to the repository root", subdir)
	}
	slashed := filepath.ToSlash(subdir)
	cleaned := path.Clean(slashed)
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") || cleaned == "." || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("invalid subdir %q: must stay inside the repository", subdir)
	}
	for _, part := range strings.Split(cleaned, "/") {
		if part == ".." || part == "" {
			return "", fmt.Errorf("invalid subdir %q: must stay inside the repository", subdir)
		}
	}
	return cleaned, nil
}

// Prepare extracts the base and head snapshots into a fresh temporary
// directory. On error the temporary directory is removed before returning.
func Prepare(opts Options) (*Snapshot, error) {
	repo := strings.TrimSpace(opts.Repo)
	if repo == "" {
		repo = "."
	}
	absRepo, err := filepath.Abs(repo)
	if err != nil {
		return nil, fmt.Errorf("resolve repo %q: %w", repo, err)
	}
	if info, err := os.Stat(absRepo); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("repo directory %q is not a readable directory", opts.Repo)
	}
	if opts.Staged && strings.TrimSpace(opts.GitRef) != "" {
		return nil, errors.New("specify either --git-ref or --staged, not both")
	}
	if !opts.Staged && strings.TrimSpace(opts.GitRef) == "" {
		return nil, errors.New("either --git-ref or --staged is required")
	}
	subdir, err := NormalizeSubdir(opts.Subdir)
	if err != nil {
		return nil, err
	}

	root, err := os.MkdirTemp("", "changetwin-gitsnap-")
	if err != nil {
		return nil, fmt.Errorf("create snapshot directory: %w", err)
	}
	snap := &Snapshot{
		Root:    root,
		BaseDir: filepath.Join(root, "base", filepath.FromSlash(subdir)),
		HeadDir: filepath.Join(root, "head", filepath.FromSlash(subdir)),
	}
	ok := false
	defer func() {
		if !ok {
			_ = snap.Close()
		}
	}()

	baseRoot := filepath.Join(root, "base")
	headRoot := filepath.Join(root, "head")
	if err := os.MkdirAll(baseRoot, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(headRoot, 0o755); err != nil {
		return nil, err
	}

	if opts.Staged {
		headCommit, err := resolveCommit(absRepo, "HEAD")
		if err != nil {
			return nil, fmt.Errorf("resolve HEAD: %w", err)
		}
		snap.BaseRev = headCommit
		snap.HeadRev = "INDEX"
		if err := extractCommit(absRepo, headCommit, subdir, baseRoot); err != nil {
			return nil, fmt.Errorf("base (HEAD): %w", err)
		}
		if err := extractIndex(absRepo, subdir, headRoot); err != nil {
			return nil, fmt.Errorf("head (index): %w", err)
		}
	} else {
		baseRef, headRef, threeDot, err := ParseRange(opts.GitRef)
		if err != nil {
			return nil, err
		}
		headCommit, err := resolveCommit(absRepo, headRef)
		if err != nil {
			return nil, fmt.Errorf("resolve head revision %q: %w", headRef, err)
		}
		var baseCommit string
		if threeDot {
			baseCommit, err = resolveCommit(absRepo, baseRef)
			if err != nil {
				return nil, fmt.Errorf("resolve base revision %q: %w", baseRef, err)
			}
			baseCommit, err = mergeBase(absRepo, baseCommit, headCommit)
			if err != nil {
				return nil, fmt.Errorf("merge-base %q %q: %w", baseRef, headRef, err)
			}
		} else {
			baseCommit, err = resolveCommit(absRepo, baseRef)
			if err != nil {
				return nil, fmt.Errorf("resolve base revision %q: %w", baseRef, err)
			}
		}
		snap.BaseRev = baseCommit
		snap.HeadRev = headCommit
		if err := extractCommit(absRepo, baseCommit, subdir, baseRoot); err != nil {
			return nil, fmt.Errorf("base revision %q: %w", baseRef, err)
		}
		if err := extractCommit(absRepo, headCommit, subdir, headRoot); err != nil {
			return nil, fmt.Errorf("head revision %q: %w", headRef, err)
		}
	}

	for _, side := range []struct{ label, dir string }{{"base", snap.BaseDir}, {"head", snap.HeadDir}} {
		info, err := os.Stat(side.dir)
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("subdir %q not found in %s snapshot", opts.Subdir, side.label)
		}
	}
	ok = true
	return snap, nil
}

func gitCommand(repo string, args ...string) *exec.Cmd {
	full := append([]string{"-C", repo}, args...)
	cmd := exec.Command("git", full...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	return cmd
}

func resolveCommit(repo, rev string) (string, error) {
	if strings.TrimSpace(rev) == "" {
		return "", errors.New("empty revision")
	}
	if strings.HasPrefix(rev, "-") {
		return "", fmt.Errorf("invalid revision %q: must not start with '-'", rev)
	}
	cmd := gitCommand(repo, "rev-parse", "--verify", "--end-of-options", rev+"^{commit}")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s", msg)
	}
	sha := strings.TrimSpace(string(out))
	if sha == "" {
		return "", fmt.Errorf("revision %q did not resolve to a commit", rev)
	}
	return sha, nil
}

func mergeBase(repo, a, b string) (string, error) {
	cmd := gitCommand(repo, "merge-base", "--", a, b)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s", msg)
	}
	sha := strings.TrimSpace(string(out))
	if sha == "" {
		return "", errors.New("no merge base found")
	}
	return sha, nil
}

// extractCommit pipes `git archive` for one commit into an in-process tar
// reader and writes regular files under destRoot.
func extractCommit(repo, commit, subdir, destRoot string) error {
	if subdir != "" {
		check := gitCommand(repo, "cat-file", "-e", commit+":"+subdir)
		if err := check.Run(); err != nil {
			return fmt.Errorf("subdir %q not found in revision %s", subdir, commit)
		}
	}
	args := []string{"archive", "--format=tar", commit}
	if subdir != "" {
		args = append(args, "--", subdir)
	}
	cmd := gitCommand(repo, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("git archive stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("git archive: %w", err)
	}
	extractErr := extractTar(stdout, destRoot)
	if extractErr != nil {
		_ = stdout.Close()
	}
	waitErr := cmd.Wait()
	if extractErr != nil {
		return extractErr
	}
	if waitErr != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = waitErr.Error()
		}
		return fmt.Errorf("git archive: %s", msg)
	}
	return nil
}

func extractTar(r io.Reader, destRoot string) error {
	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read archive: %w", err)
		}
		switch hdr.Typeflag {
		case tar.TypeDir, tar.TypeReg, tar.TypeRegA:
		default:
			// Skip symlinks, hardlinks, devices, etc.
			continue
		}
		rel, err := safeArchivePath(hdr.Name)
		if err != nil {
			return err
		}
		target := filepath.Join(destRoot, filepath.FromSlash(rel))
		if !withinRoot(destRoot, target) {
			return fmt.Errorf("archive entry %q escapes destination", hdr.Name)
		}
		if hdr.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if hdr.Mode&0o111 != 0 {
			mode = 0o755
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, tr); err != nil {
			out.Close()
			return err
		}
		if err := out.Close(); err != nil {
			return err
		}
	}
}

func safeArchivePath(name string) (string, error) {
	if name == "" {
		return "", errors.New("archive contains an entry with an empty name")
	}
	if strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`) || filepath.IsAbs(name) {
		return "", fmt.Errorf("archive entry %q has an absolute path", name)
	}
	slashed := strings.ReplaceAll(name, `\`, "/")
	for _, part := range strings.Split(slashed, "/") {
		if part == ".." {
			return "", fmt.Errorf("archive entry %q contains path traversal", name)
		}
	}
	cleaned := path.Clean(slashed)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("archive entry %q is not a safe relative path", name)
	}
	return cleaned, nil
}

func withinRoot(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

type indexEntry struct {
	mode string
	sha  string
	path string
}

// extractIndex reads the git index with `ls-files -s` and writes regular
// staged blobs under destRoot. Symlinks and submodules are skipped.
func extractIndex(repo, subdir, destRoot string) error {
	args := []string{"ls-files", "-s", "-z"}
	if subdir != "" {
		args = append(args, "--", subdir)
	}
	cmd := gitCommand(repo, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("git ls-files: %s", msg)
	}
	var entries []indexEntry
	for _, record := range bytes.Split(out, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		tab := bytes.IndexByte(record, '\t')
		if tab < 0 {
			return fmt.Errorf("unexpected git ls-files entry %q", string(record))
		}
		meta := strings.Fields(string(record[:tab]))
		if len(meta) < 3 {
			return fmt.Errorf("unexpected git ls-files entry %q", string(record))
		}
		stage, err := strconv.Atoi(meta[2])
		if err != nil {
			return fmt.Errorf("unexpected git ls-files stage %q", meta[2])
		}
		if stage != 0 {
			continue
		}
		entries = append(entries, indexEntry{
			mode: meta[0],
			sha:  meta[1],
			path: string(record[tab+1:]),
		})
	}

	for _, entry := range entries {
		if entry.mode != "100644" && entry.mode != "100755" {
			// Skip symlinks (120000) and gitlinks (160000).
			continue
		}
		rel, err := safeArchivePath(entry.path)
		if err != nil {
			return err
		}
		target := filepath.Join(destRoot, filepath.FromSlash(rel))
		if !withinRoot(destRoot, target) {
			return fmt.Errorf("index entry %q escapes destination", entry.path)
		}
		blobCmd := gitCommand(repo, "cat-file", "blob", entry.sha)
		var blobStderr bytes.Buffer
		blobCmd.Stderr = &blobStderr
		data, err := blobCmd.Output()
		if err != nil {
			msg := strings.TrimSpace(blobStderr.String())
			if msg == "" {
				msg = err.Error()
			}
			return fmt.Errorf("read index blob for %s: %s", entry.path, msg)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if entry.mode == "100755" {
			mode = 0o755
		}
		if err := os.WriteFile(target, data, mode); err != nil {
			return err
		}
	}
	return nil
}
