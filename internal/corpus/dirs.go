package corpus

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gokunguru/changetwin/internal/topo"
)

// EditsFromDirs derives the config change between two lab directories as corpus
// edits. Each directory holds topology.clab.yml and configs/*.conf. Topology
// changes are rejected (only router configs may change). Every changed config
// becomes minimal, unique replace edits (or a single append edit when the new
// file only appends to the old one), and ApplyEdits(before, edits) is verified
// to reproduce after byte-for-byte.
func EditsFromDirs(before, after string) ([]Edit, error) {
	bi, err := os.Stat(before)
	if err != nil || !bi.IsDir() {
		return nil, fmt.Errorf("before directory %q is not a readable directory", before)
	}
	ai, err := os.Stat(after)
	if err != nil || !ai.IsDir() {
		return nil, fmt.Errorf("after directory %q is not a readable directory", after)
	}

	beforeTopo, beforeTopoErr := readRegularFile(filepath.Join(before, "topology.clab.yml"))
	afterTopo, afterTopoErr := readRegularFile(filepath.Join(after, "topology.clab.yml"))
	switch {
	case beforeTopoErr == nil && afterTopoErr == nil:
		if !bytes.Equal(beforeTopo, afterTopo) {
			return nil, fmt.Errorf("topology file differs between before and after: only configs/*.conf may change")
		}
	case beforeTopoErr == nil && os.IsNotExist(afterTopoErr):
		return nil, fmt.Errorf("after directory is missing topology.clab.yml")
	case os.IsNotExist(beforeTopoErr) && afterTopoErr == nil:
		return nil, fmt.Errorf("before directory is missing topology.clab.yml")
	}

	// When the topology is available, only config files of declared nodes may change.
	nodeNames := map[string]bool{}
	if beforeTopoErr == nil {
		if t, err := topo.ParseTopologyBytes(beforeTopo); err == nil {
			for _, n := range t.Nodes {
				nodeNames[n] = true
			}
		}
	}

	beforeFiles, err := listFiles(before)
	if err != nil {
		return nil, err
	}
	afterFiles, err := listFiles(after)
	if err != nil {
		return nil, err
	}
	all := map[string]bool{}
	for rel := range beforeFiles {
		all[rel] = true
	}
	for rel := range afterFiles {
		all[rel] = true
	}
	rels := make([]string, 0, len(all))
	for rel := range all {
		rels = append(rels, rel)
	}
	sort.Strings(rels)

	var edits []Edit
	for _, rel := range rels {
		if rel == "topology.clab.yml" {
			continue
		}
		_, inBefore := beforeFiles[rel]
		_, inAfter := afterFiles[rel]
		if !isConfigPath(rel) {
			if !inBefore || !inAfter || !bytes.Equal(beforeFiles[rel], afterFiles[rel]) {
				return nil, fmt.Errorf("only configs/<node>.conf may change: %s differs", filepath.ToSlash(rel))
			}
			continue
		}
		node := strings.TrimSuffix(filepath.Base(rel), ".conf")
		knownNode := len(nodeNames) == 0 || nodeNames[node]
		switch {
		case inBefore && !inAfter:
			if !knownNode {
				return nil, fmt.Errorf("only configs/<node>.conf may change: %s was removed", filepath.ToSlash(rel))
			}
			return nil, fmt.Errorf("removed config file configs/%s.conf cannot be represented as edits", node)
		case !inBefore && inAfter:
			if len(bytes.TrimSpace(afterFiles[rel])) == 0 {
				continue // trivial empty new file
			}
			return nil, fmt.Errorf("new config file configs/%s.conf cannot be represented as edits", node)
		case bytes.Equal(beforeFiles[rel], afterFiles[rel]):
			continue
		case !knownNode:
			return nil, fmt.Errorf("only configs/<node>.conf may change: %s differs", filepath.ToSlash(rel))
		default:
			fileEdits, err := editsForConfig(node, string(beforeFiles[rel]), string(afterFiles[rel]))
			if err != nil {
				return nil, fmt.Errorf("configs/%s.conf: %w", node, err)
			}
			edits = append(edits, fileEdits...)
		}
	}
	return edits, nil
}

func isConfigPath(rel string) bool {
	return filepath.Dir(rel) == "configs" && strings.HasSuffix(rel, ".conf")
}

func readRegularFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	return os.ReadFile(path)
}

func listFiles(root string) (map[string][]byte, error) {
	out := map[string][]byte{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("lab contains non-regular file %s", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = data
		return nil
	})
	return out, err
}

func editsForConfig(node, before, after string) ([]Edit, error) {
	if edit, ok := appendEdit(node, before, after); ok {
		if err := verifyEdits(before, []Edit{edit}, after); err == nil {
			return []Edit{edit}, nil
		}
	}
	edits, err := replaceEdits(node, before, after)
	if err != nil {
		return nil, err
	}
	if err := verifyEdits(before, edits, after); err != nil {
		return nil, err
	}
	return edits, nil
}

// appendEdit detects the case where after is exactly before plus appended lines
// using ApplyEdits' append semantics (a trailing "!" terminator is added).
func appendEdit(node, before, after string) (Edit, bool) {
	if before == "" {
		return Edit{Node: node, Append: after}, after != ""
	}
	trimmedBefore := strings.TrimRight(before, "\n")
	prefix := trimmedBefore + "\n"
	if !strings.HasPrefix(after, prefix) || len(after) < len(prefix)+len("\n!\n") {
		return Edit{}, false
	}
	if !strings.HasSuffix(after, "\n!\n") {
		return Edit{}, false
	}
	body := strings.TrimRight(after[len(prefix):len(after)-len("\n!\n")], "\n")
	if body == "" {
		return Edit{}, false
	}
	return Edit{Node: node, Append: body}, true
}

type hunk struct {
	oldStart, oldEnd int
	newStart, newEnd int
}

// replaceEdits computes line-level LCS diff hunks and turns each into a Replace
// edit whose anchor is expanded with context until it occurs exactly once.
func replaceEdits(node, before, after string) ([]Edit, error) {
	oldLines := splitLinesKeep(before)
	newLines := splitLinesKeep(after)
	matches := lcsMatches(oldLines, newLines)

	var hunks []hunk
	oi, ni := 0, 0
	for _, m := range matches {
		if m[0] > oi || m[1] > ni {
			hunks = append(hunks, hunk{oldStart: oi, oldEnd: m[0], newStart: ni, newEnd: m[1]})
		}
		oi, ni = m[0]+1, m[1]+1
	}
	if oi < len(oldLines) || ni < len(newLines) {
		hunks = append(hunks, hunk{oldStart: oi, oldEnd: len(oldLines), newStart: ni, newEnd: len(newLines)})
	}
	if len(hunks) == 0 {
		return nil, nil
	}

	// Merge hunks separated by fewer than 3 unchanged lines so context expansion
	// stays local and does not overlap a neighboring edit.
	merged := []hunk{hunks[0]}
	for _, h := range hunks[1:] {
		last := &merged[len(merged)-1]
		if h.oldStart-last.oldEnd < 3 {
			last.oldEnd = h.oldEnd
			last.newEnd = h.newEnd
		} else {
			merged = append(merged, h)
		}
	}

	cur := before
	var edits []Edit
	for _, h := range merged {
		up, down := 0, 0
		var anchorOld, anchorNew string
		found := false
		for {
			if h.oldStart-up < 0 || h.oldEnd+down > len(oldLines) || h.newStart-up < 0 || h.newEnd+down > len(newLines) {
				return nil, fmt.Errorf("cannot build a unique replace anchor for a change near line %d", h.oldStart+1)
			}
			anchorOld = strings.Join(oldLines[h.oldStart-up:h.oldEnd+down], "")
			anchorNew = strings.Join(newLines[h.newStart-up:h.newEnd+down], "")
			if anchorOld != "" && countOverlapping(cur, anchorOld) == 1 {
				found = true
				break
			}
			canUp := h.oldStart-up > 0
			canDown := h.oldEnd+down < len(oldLines)
			if !canUp && !canDown {
				break
			}
			if canUp && (!canDown || up <= down) {
				up++
			} else {
				down++
			}
		}
		if !found {
			return nil, fmt.Errorf("cannot build a unique replace anchor near line %d", h.oldStart+1)
		}
		edits = append(edits, Edit{Node: node, Replace: anchorOld, With: anchorNew})
		cur = strings.Replace(cur, anchorOld, anchorNew, 1)
	}
	return edits, nil
}

func countOverlapping(s, substr string) int {
	if substr == "" {
		return 0
	}
	count := 0
	for offset := 0; offset <= len(s)-len(substr); {
		idx := strings.Index(s[offset:], substr)
		if idx < 0 {
			break
		}
		count++
		offset += idx + 1
	}
	return count
}

func splitLinesKeep(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	for len(s) > 0 {
		idx := strings.IndexByte(s, '\n')
		if idx < 0 {
			out = append(out, s)
			break
		}
		out = append(out, s[:idx+1])
		s = s[idx+1:]
	}
	return out
}

// lcsMatches returns the matched line index pairs (oldIdx, newIdx) in order.
func lcsMatches(a, b []string) [][2]int {
	n, m := len(a), len(b)
	if n == 0 || m == 0 {
		return nil
	}
	// Trim common prefix/suffix to keep the DP small on long configs.
	prefix := 0
	for prefix < n && prefix < m && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < n-prefix && suffix < m-prefix && a[n-1-suffix] == b[m-1-suffix] {
		suffix++
	}
	var out [][2]int
	for i := 0; i < prefix; i++ {
		out = append(out, [2]int{i, i})
	}
	ma, mb := a[prefix:n-suffix], b[prefix:m-suffix]
	if len(ma) > 0 && len(mb) > 0 {
		dp := make([][]int, len(ma)+1)
		for i := range dp {
			dp[i] = make([]int, len(mb)+1)
		}
		for i := len(ma) - 1; i >= 0; i-- {
			for j := len(mb) - 1; j >= 0; j-- {
				if ma[i] == mb[j] {
					dp[i][j] = dp[i+1][j+1] + 1
				} else if dp[i+1][j] >= dp[i][j+1] {
					dp[i][j] = dp[i+1][j]
				} else {
					dp[i][j] = dp[i][j+1]
				}
			}
		}
		i, j := 0, 0
		for i < len(ma) && j < len(mb) {
			switch {
			case ma[i] == mb[j]:
				out = append(out, [2]int{prefix + i, prefix + j})
				i++
				j++
			case dp[i+1][j] >= dp[i][j+1]:
				i++
			default:
				j++
			}
		}
	}
	for s := suffix - 1; s >= 0; s-- {
		out = append(out, [2]int{n - 1 - s, m - 1 - s})
	}
	return out
}

func verifyEdits(before string, edits []Edit, after string) error {
	cur := before
	for i, e := range edits {
		next, err := applyEditText(cur, e)
		if err != nil {
			return fmt.Errorf("edit %d does not apply: %w", i, err)
		}
		cur = next
	}
	if cur != after {
		return fmt.Errorf("derived edits do not reproduce the after config byte-for-byte")
	}
	return nil
}

// FormatUnifiedDiff renders edits with a/ and b/ file headers for human review
// cards, PR comments and remediation patches.
func FormatUnifiedDiff(edits []Edit) string {
	if len(edits) == 0 {
		return ""
	}
	var b strings.Builder
	for _, e := range edits {
		b.WriteString(fmt.Sprintf("--- a/configs/%s.conf\n", e.Node))
		b.WriteString(fmt.Sprintf("+++ b/configs/%s.conf\n", e.Node))
		b.WriteString("@@\n")
		if e.Replace != "" {
			for _, line := range strings.Split(strings.TrimSuffix(e.Replace, "\n"), "\n") {
				b.WriteString("-" + line + "\n")
			}
		}
		added := e.With
		if e.Append != "" {
			added = e.Append
		}
		if added != "" {
			for _, line := range strings.Split(strings.TrimSuffix(added, "\n"), "\n") {
				b.WriteString("+" + line + "\n")
			}
		}
	}
	return b.String()
}
