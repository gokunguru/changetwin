package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/gitsnap"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/pipeline"
	"github.com/gokunguru/changetwin/internal/topo"
)

// check-diff exit codes (documented in README).
const (
	checkDiffExitApproved     = 0
	checkDiffExitBlocked      = 1
	checkDiffExitInconclusive = 2
	checkDiffExitError        = 3
)

// runCheckDiff is the PR gate: validate the config diff between two lab
// directories against a change ticket and return the process exit code.
func runCheckDiff(args []string) int {
	fs := flag.NewFlagSet("check-diff", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	beforeDir := fs.String("before", "", "Pre-change lab directory (topology.clab.yml + configs/*.conf)")
	afterDir := fs.String("after", "", "Post-change lab directory (topology.clab.yml + configs/*.conf)")
	topologyPath := fs.String("topology", "", "Optional shared topology file to use instead of <dir>/topology.clab.yml")
	ticket := fs.String("ticket", "", "Change ticket text")
	ticketFile := fs.String("ticket-file", "", "Path to a file containing the change ticket text")
	policyPath := fs.String("policy", "", "Optional standing-policy JSON (neighbor roles)")
	maxFix := fs.Int("max-fix", 2, "Maximum bounded config-fix attempts (0-2)")
	rawMode := fs.Bool("raw", false, "Disable baseline test-the-tests filter (ablation mode)")
	planFile := fs.String("plan", "", "Optional static plan JSON file (runs offline without Nexus API)")
	ensemble := fs.String("ensemble", "", "Comma-separated Nexus models queried in parallel and merged")
	htmlOut := fs.String("html", "", "Optional path for a self-contained HTML human-review card")
	prCommentOut := fs.String("pr-comment", "", "Optional path for a Markdown PR comment")
	jsonOut := fs.Bool("json", false, "Print the full Result JSON to stdout")
	workDir := fs.String("work", "", "Scratch directory for baseline/candidate labs (default: fresh temporary directory)")
	topoOverride := fs.String("topo", "", "Optional compact topology summary override (default: derived from topology + configs)")
	gitRef := fs.String("git-ref", "", "Git revision range BASE..HEAD (or BASE...HEAD) to diff instead of --before/--after")
	staged := fs.Bool("staged", false, "Diff HEAD against the git index instead of --before/--after")
	repoDir := fs.String("repo", ".", "Git repository directory used with --git-ref/--staged")
	subdir := fs.String("subdir", "", "Lab directory inside the repository (contains topology.clab.yml + configs/)")

	if err := fs.Parse(args); err != nil {
		return checkDiffExitError
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "error: unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		return checkDiffExitError
	}

	fail := func(format string, a ...any) int {
		fmt.Fprintf(os.Stderr, "error: "+format+"\n", a...)
		return checkDiffExitError
	}

	gitMode := strings.TrimSpace(*gitRef) != "" || *staged
	if strings.TrimSpace(*gitRef) != "" && *staged {
		return fail("--git-ref and --staged are mutually exclusive")
	}
	if gitMode && (strings.TrimSpace(*beforeDir) != "" || strings.TrimSpace(*afterDir) != "") {
		return fail("--git-ref/--staged are mutually exclusive with --before/--after")
	}
	if !gitMode && (strings.TrimSpace(*beforeDir) == "" || strings.TrimSpace(*afterDir) == "") {
		return fail("--before and --after are required (or use --git-ref/--staged)")
	}
	if *maxFix < 0 || *maxFix > 2 {
		return fail("--max-fix must be between 0 and 2 (got %d)", *maxFix)
	}
	if strings.TrimSpace(*ticket) != "" && strings.TrimSpace(*ticketFile) != "" {
		return fail("specify either --ticket or --ticket-file, not both")
	}
	if strings.TrimSpace(*ticket) == "" && strings.TrimSpace(*ticketFile) == "" {
		return fail("--ticket or --ticket-file is required")
	}
	ticketText := *ticket
	if strings.TrimSpace(*ticketFile) != "" {
		data, err := os.ReadFile(*ticketFile)
		if err != nil {
			return fail("read ticket file: %v", err)
		}
		ticketText = string(data)
	}
	if strings.TrimSpace(ticketText) == "" {
		return fail("change ticket is empty")
	}
	if gitMode {
		snap, err := gitsnap.Prepare(gitsnap.Options{
			Repo:   *repoDir,
			Subdir: *subdir,
			GitRef: *gitRef,
			Staged: *staged,
		})
		if err != nil {
			return fail("git snapshot: %v", err)
		}
		defer snap.Close()
		*beforeDir = snap.BaseDir
		*afterDir = snap.HeadDir
	}
	if strings.TrimSpace(*workDir) == "" {
		freshWork, err := os.MkdirTemp("", "changetwin-check-diff-")
		if err != nil {
			return fail("create temporary work directory: %v", err)
		}
		*workDir = freshWork
		defer os.RemoveAll(freshWork)
	}
	if err := validateCheckDiffPaths(*beforeDir, *afterDir, *workDir); err != nil {
		return fail("unsafe directory layout: %v", err)
	}

	edits, err := corpus.EditsFromDirs(*beforeDir, *afterDir)
	if err != nil {
		return fail("derive config diff: %v", err)
	}
	if gitMode && len(edits) == 0 {
		fmt.Println("No config change between base and head; nothing to check.")
		return checkDiffExitApproved
	}

	// Stage the pre-change lab as the pipeline base. If --topology is given and the
	// before directory lacks topology.clab.yml (or has a different one), stage a copy
	// with the supplied topology without mutating the user's directory.
	baseDir := *beforeDir
	effectiveTopology := filepath.Join(*beforeDir, "topology.clab.yml")
	if strings.TrimSpace(*topologyPath) != "" {
		absTopo, err := filepath.Abs(*topologyPath)
		if err != nil {
			return fail("resolve --topology: %v", err)
		}
		if _, err := os.Stat(absTopo); err != nil {
			return fail("--topology %s: %v", *topologyPath, err)
		}
		effectiveTopology = absTopo
		baseDir = filepath.Join(*workDir, "input-base")
		if err := corpus.PrepareWorkdir(*beforeDir, baseDir); err != nil {
			return fail("stage base lab: %v", err)
		}
		if err := copyFile(absTopo, filepath.Join(baseDir, "topology.clab.yml")); err != nil {
			return fail("stage topology: %v", err)
		}
	} else if _, err := os.Stat(effectiveTopology); err != nil {
		return fail("before directory has no topology.clab.yml (use --topology): %v", err)
	}

	summary := strings.TrimSpace(*topoOverride)
	if summary == "" {
		summary, err = topo.SummaryFrom(effectiveTopology, filepath.Join(*beforeDir, "configs"))
		if err != nil {
			return fail("derive topology summary: %v", err)
		}
	}

	pl, err := buildPlanner(*planFile, *ensemble)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return checkDiffExitError
	}
	standing, origins, err := loadStanding(*policyPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return checkDiffExitError
	}

	orch := pipeline.New(
		pl,
		netdryrun.NewRunner(netdryrun.OSExecutor{}),
		pipeline.Config{
			StrictTestTheTests: !*rawMode,
			BatchBaseline:      true,
			MaxFixAttempts:     *maxFix,
			Standing:           standing,
			Origins:            origins,
		},
	)

	res, err := orch.Run(context.Background(), pipeline.Request{
		BaseDir:         baseDir,
		WorkDir:         *workDir,
		Case:            corpus.Case{ID: "check-diff", Ticket: ticketText, Edits: edits},
		TopologySummary: summary,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "pipeline failed: %v\n", err)
		return checkDiffExitError
	}

	if strings.TrimSpace(*htmlOut) != "" {
		if err := writeHTMLReport(*htmlOut, res); err != nil {
			fmt.Fprintf(os.Stderr, "write HTML report: %v\n", err)
			return checkDiffExitError
		}
	}
	if strings.TrimSpace(*prCommentOut) != "" {
		if err := writeFileEnsuringDir(*prCommentOut, pipeline.FormatPRComment(res)); err != nil {
			fmt.Fprintf(os.Stderr, "write PR comment: %v\n", err)
			return checkDiffExitError
		}
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(os.Stderr, "encode JSON: %v\n", err)
			return checkDiffExitError
		}
	} else {
		fmt.Print(pipeline.FormatReportMarkdown(res))
	}

	switch res.Outcome {
	case pipeline.OutcomeReadyForApproval, pipeline.OutcomeFixedReadyForApproval:
		return checkDiffExitApproved
	case pipeline.OutcomeInconclusive:
		return checkDiffExitInconclusive
	default:
		return checkDiffExitBlocked
	}
}

func validateCheckDiffPaths(before, after, work string) error {
	paths := make(map[string]string, 4)
	for name, path := range map[string]string{
		"before":     before,
		"after":      after,
		"work":       work,
		"input-base": filepath.Join(work, "input-base"),
	} {
		canonical, err := canonicalPath(path)
		if err != nil {
			return fmt.Errorf("resolve %s path: %w", name, err)
		}
		paths[name] = canonical
	}
	for _, pair := range [][2]string{
		{"before", "after"},
		{"before", "work"},
		{"after", "work"},
		{"before", "input-base"},
		{"after", "input-base"},
	} {
		left, right := paths[pair[0]], paths[pair[1]]
		if pathsOverlap(left, right) {
			return fmt.Errorf("%s (%s) overlaps %s (%s)", pair[0], left, pair[1], right)
		}
	}
	return nil
}

func canonicalPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err == nil {
		return filepath.Clean(resolved), nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}

	// EvalSymlinks requires the whole path to exist. Resolve the nearest
	// existing ancestor, then reattach the non-existent suffix.
	var suffix []string
	current := abs
	for {
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		suffix = append([]string{filepath.Base(current)}, suffix...)
		current = parent
		resolved, parentErr := filepath.EvalSymlinks(current)
		if parentErr == nil {
			parts := append([]string{resolved}, suffix...)
			return filepath.Clean(filepath.Join(parts...)), nil
		}
		if !os.IsNotExist(parentErr) {
			return "", parentErr
		}
	}
}

func pathsOverlap(a, b string) bool {
	contains := func(parent, child string) bool {
		rel, err := filepath.Rel(parent, child)
		return err == nil && (rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)))
	}
	return contains(a, b) || contains(b, a)
}

func writeFileEnsuringDir(path, content string) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
