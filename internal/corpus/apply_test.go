package corpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareWorkdirAndApplyEdits(t *testing.T) {
	tmp := t.TempDir()
	base := filepath.Join(tmp, "base")
	work := filepath.Join(tmp, "work")

	if err := os.MkdirAll(filepath.Join(base, "configs"), 0o755); err != nil {
		t.Fatal(err)
	}
	origConf := "router bgp 65000\n  neighbor 10.0.1.2 maximum-prefix 100\n!\n"
	if err := os.WriteFile(filepath.Join(base, "configs", "pe1.conf"), []byte(origConf), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "topology.clab.yml"), []byte("name: corpus\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := PrepareWorkdir(base, work); err != nil {
		t.Fatalf("PrepareWorkdir: %v", err)
	}

	edits := []Edit{
		{
			Node:    "pe1",
			Replace: "  neighbor 10.0.1.2 maximum-prefix 100\n",
			With:    "",
		},
		{
			Node:   "pe1",
			Append: "  redistribute connected",
		},
	}
	if err := ApplyEdits(work, edits); err != nil {
		t.Fatalf("ApplyEdits: %v", err)
	}

	gotBytes, err := os.ReadFile(filepath.Join(work, "configs", "pe1.conf"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)
	if strings.Contains(got, "maximum-prefix 100") {
		t.Fatalf("expected maximum-prefix line removed, got:\n%s", got)
	}
	if !strings.Contains(got, "redistribute connected") {
		t.Fatalf("expected appended line, got:\n%s", got)
	}

	// Applying the same replace again must fail since match count is now 0 != 1.
	if err := ApplyEdits(work, edits[:1]); err == nil {
		t.Fatalf("expected error when replace snippet is missing")
	}
}

func TestFormatDiff(t *testing.T) {
	diff := FormatDiff([]Edit{
		{
			Node:    "pe1",
			Replace: "  neighbor 10.0.1.2 maximum-prefix 100",
			With:    "",
		},
	})
	if !strings.Contains(diff, "--- configs/pe1.conf") || !strings.Contains(diff, "-   neighbor 10.0.1.2 maximum-prefix 100") {
		t.Fatalf("unexpected diff:\n%s", diff)
	}
}
