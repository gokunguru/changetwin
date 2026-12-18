// Package corpus clones Netdryrun base topologies and applies change edits
// identically to Netdryrun's corpus harness.
package corpus

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Edit represents one router config mutation (replace or append), matching corpus/cases/*.yml.
type Edit struct {
	Node    string `json:"node" yaml:"node"`
	Replace string `json:"replace,omitempty" yaml:"replace,omitempty"`
	With    string `json:"with,omitempty" yaml:"with,omitempty"`
	Append  string `json:"append,omitempty" yaml:"append,omitempty"`
}

// Case defines a network change benchmark case with its frozen neutral ticket.
type Case struct {
	ID       string `json:"id"`
	Ticket   string `json:"ticket"`
	Expected string `json:"expected"` // "safe" or "unsafe" (ground truth, never sent to LLM)
	Edits    []Edit `json:"edits"`
}

// PrepareWorkdir copies baseDir into workDir and returns workDir.
func PrepareWorkdir(baseDir, workDir string) error {
	if err := os.RemoveAll(workDir); err != nil {
		return fmt.Errorf("clean workdir %s: %w", workDir, err)
	}
	return filepath.WalkDir(baseDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(baseDir, path)
		if err != nil {
			return err
		}
		dst := filepath.Join(workDir, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, info.Mode().Perm())
	})
}

// ApplyEdits mutates configs/<node>.conf inside workDir matching Netdryrun's exact semantics:
// every replace snippet must appear exactly once.
func ApplyEdits(workDir string, edits []Edit) error {
	for i, edit := range edits {
		if strings.TrimSpace(edit.Node) == "" {
			return fmt.Errorf("edit %d: missing node", i)
		}
		cfgPath := filepath.Join(workDir, "configs", edit.Node+".conf")
		raw, err := os.ReadFile(cfgPath)
		if err != nil {
			return fmt.Errorf("edit %d: read %s: %w", i, cfgPath, err)
		}
		text, err := applyEditText(string(raw), edit)
		if err != nil {
			return fmt.Errorf("edit %d (%s): %w", i, edit.Node, err)
		}

		if err := os.WriteFile(cfgPath, []byte(text), 0o644); err != nil {
			return fmt.Errorf("edit %d: write %s: %w", i, cfgPath, err)
		}
	}
	return nil
}

// applyEditText applies one edit to a config string using Netdryrun's exact semantics.
func applyEditText(text string, edit Edit) (string, error) {
	switch {
	case edit.Replace != "":
		count := countOverlapping(text, edit.Replace)
		if count != 1 {
			return "", fmt.Errorf("replace snippet matched %d times (expected 1)", count)
		}
		return strings.Replace(text, edit.Replace, edit.With, 1), nil
	case edit.Append != "":
		if text == "" {
			// An append to an empty file creates its exact contents; there is no
			// existing line to terminate and no implicit "!" terminator.
			return edit.Append, nil
		}
		return strings.TrimRight(text, "\n") + "\n" + strings.TrimRight(edit.Append, "\n") + "\n!\n", nil
	default:
		return "", fmt.Errorf("must specify replace or append")
	}
}

// FormatDiff renders edits into a compact token-lean unified-like diff for LLM prompts.
func FormatDiff(edits []Edit) string {
	if len(edits) == 0 {
		return "(no configuration changes)"
	}
	var b strings.Builder
	for _, e := range edits {
		b.WriteString(fmt.Sprintf("--- configs/%s.conf\n", e.Node))
		if e.Replace != "" {
			for _, line := range strings.Split(strings.TrimRight(e.Replace, "\n"), "\n") {
				b.WriteString("- " + line + "\n")
			}
			if e.With != "" {
				for _, line := range strings.Split(strings.TrimRight(e.With, "\n"), "\n") {
					b.WriteString("+ " + line + "\n")
				}
			}
		} else if e.Append != "" {
			for _, line := range strings.Split(strings.TrimRight(e.Append, "\n"), "\n") {
				b.WriteString("+ " + line + "\n")
			}
		}
	}
	return b.String()
}
