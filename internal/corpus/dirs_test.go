package corpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeLab(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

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

func roundTrip(t *testing.T, beforeFiles, afterFiles map[string]string) []Edit {
	t.Helper()
	root := t.TempDir()
	before := filepath.Join(root, "before")
	after := filepath.Join(root, "after")
	writeLab(t, before, beforeFiles)
	writeLab(t, after, afterFiles)

	edits, err := EditsFromDirs(before, after)
	if err != nil {
		t.Fatalf("EditsFromDirs: %v", err)
	}
	work := filepath.Join(root, "work")
	if err := PrepareWorkdir(before, work); err != nil {
		t.Fatal(err)
	}
	if err := ApplyEdits(work, edits); err != nil {
		t.Fatalf("ApplyEdits: %v", err)
	}
	for rel, want := range afterFiles {
		got, err := os.ReadFile(filepath.Join(work, rel))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("round trip mismatch for %s:\ngot:\n%s\nwant:\n%s", rel, got, want)
		}
	}
	return edits
}

func TestEditsFromDirsReplaceAndAppendRoundTrip(t *testing.T) {
	beforeCfg := "hostname r1\n!\ninterface eth1\n ip address 10.0.0.1/30\n!\nrouter bgp 100\n neighbor 10.0.0.2 remote-as 200\n"
	afterCfg := "hostname r1\n!\ninterface eth1\n ip address 10.0.0.1/30\n!\nrouter bgp 100\n neighbor 10.0.0.2 remote-as 200\n neighbor 10.0.0.2 maximum-prefix 50\n"
	beforeFiles := map[string]string{
		"topology.clab.yml":  testTopology,
		"configs/r1.conf":    beforeCfg,
		"configs/r2.conf":    "hostname r2\nrouter bgp 200\n",
		"configs/vtysh.conf": "service integrated-vtysh-config\n",
	}
	afterFiles := map[string]string{
		"topology.clab.yml":  testTopology,
		"configs/r1.conf":    afterCfg,
		"configs/r2.conf":    "hostname r2\nrouter bgp 200\n",
		"configs/vtysh.conf": "service integrated-vtysh-config\n",
	}
	edits := roundTrip(t, beforeFiles, afterFiles)
	if len(edits) != 1 || edits[0].Node != "r1" || edits[0].Replace == "" || !strings.Contains(edits[0].With, "maximum-prefix 50") {
		t.Fatalf("unexpected edits: %+v", edits)
	}
}

func TestEditsFromDirsPureAppendUsesAppendEdit(t *testing.T) {
	beforeCfg := "hostname r1\nrouter bgp 100\n!\n"
	afterCfg := "hostname r1\nrouter bgp 100\n!\nroute-map ALLOW-ALL permit 10\n!\n"
	files := map[string]string{
		"topology.clab.yml": testTopology,
		"configs/r1.conf":   beforeCfg,
		"configs/r2.conf":   "hostname r2\n",
	}
	after := map[string]string{}
	for k, v := range files {
		after[k] = v
	}
	after["configs/r1.conf"] = afterCfg
	edits := roundTrip(t, files, after)
	if len(edits) != 1 || edits[0].Append != "route-map ALLOW-ALL permit 10" {
		t.Fatalf("expected a single append edit, got %+v", edits)
	}
}

func TestEditsFromDirsMultipleHunksAndRepeatedLines(t *testing.T) {
	beforeCfg := strings.Join([]string{
		"hostname r1",
		"!",
		"interface eth1",
		" description to-r2",
		" ip address 10.0.0.1/30",
		"!",
		"interface eth2",
		" description to-r2",
		" ip address 10.0.0.5/30",
		"!",
		"router bgp 100",
		" neighbor 10.0.0.2 remote-as 200",
		" neighbor 10.0.0.2 maximum-prefix 100",
		" neighbor 10.0.0.6 remote-as 300",
		" neighbor 10.0.0.6 maximum-prefix 100",
		"!",
		"",
	}, "\n")
	afterCfg := strings.Join([]string{
		"hostname r1",
		"!",
		"interface eth1",
		" description to-r2",
		" ip address 10.0.0.1/30",
		"!",
		"interface eth2",
		" description to-r2",
		" ip address 10.0.0.5/30",
		"!",
		"router bgp 100",
		" neighbor 10.0.0.2 remote-as 200",
		" neighbor 10.0.0.2 maximum-prefix 150",
		" neighbor 10.0.0.6 remote-as 300",
		" neighbor 10.0.0.6 maximum-prefix 150",
		"!",
		"",
	}, "\n")
	files := map[string]string{
		"topology.clab.yml": testTopology,
		"configs/r1.conf":   beforeCfg,
		"configs/r2.conf":   "hostname r2\n",
	}
	after := map[string]string{}
	for k, v := range files {
		after[k] = v
	}
	after["configs/r1.conf"] = afterCfg
	edits := roundTrip(t, files, after)
	if len(edits) == 0 {
		t.Fatal("expected edits")
	}
	for _, e := range edits {
		if e.Replace == "" || strings.Count(beforeCfg, e.Replace) != 1 {
			t.Fatalf("anchor must be unique in the original config: %+v", e)
		}
	}
}

func TestEditsFromDirsRejectsTopologyAndNonConfigChanges(t *testing.T) {
	cases := []struct {
		name    string
		after   map[string]string
		wantErr string
	}{
		{
			name: "topology diff",
			after: map[string]string{
				"topology.clab.yml": strings.Replace(testTopology, "r2:eth1", "r2:eth2", 1),
				"configs/r1.conf":   "hostname r1\n",
				"configs/r2.conf":   "hostname r2\n",
			},
			wantErr: "topology file differs",
		},
		{
			name: "non-node file changed",
			after: map[string]string{
				"topology.clab.yml": testTopology,
				"configs/r1.conf":   "hostname r1\n",
				"configs/r2.conf":   "hostname r2\n",
				"configs/daemons":   "zebra=yes\n",
			},
			wantErr: "only configs/<node>.conf may change",
		},
		{
			name: "new config file",
			after: map[string]string{
				"topology.clab.yml": testTopology,
				"configs/r1.conf":   "hostname r1\n",
				"configs/r2.conf":   "hostname r2\n",
				"configs/r3.conf":   "hostname r3\n",
			},
			wantErr: "new config file",
		},
		{
			name: "removed config file",
			after: map[string]string{
				"topology.clab.yml": testTopology,
				"configs/r1.conf":   "hostname r1\n",
			},
			wantErr: "removed config file",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			before := filepath.Join(root, "before")
			after := filepath.Join(root, "after")
			base := map[string]string{
				"topology.clab.yml": testTopology,
				"configs/r1.conf":   "hostname r1\n",
				"configs/r2.conf":   "hostname r2\n",
			}
			writeLab(t, before, base)
			writeLab(t, after, tc.after)
			_, err := EditsFromDirs(before, after)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestEditsFromDirsIgnoresEmptyNewConfigFile(t *testing.T) {
	base := map[string]string{
		"topology.clab.yml": testTopology,
		"configs/r1.conf":   "hostname r1\n",
		"configs/r2.conf":   "hostname r2\n",
	}
	after := map[string]string{}
	for k, v := range base {
		after[k] = v
	}
	after["configs/r3.conf"] = "\n"
	root := t.TempDir()
	beforeDir := filepath.Join(root, "before")
	afterDir := filepath.Join(root, "after")
	writeLab(t, beforeDir, base)
	writeLab(t, afterDir, after)
	edits, err := EditsFromDirs(beforeDir, afterDir)
	if err != nil {
		t.Fatalf("EditsFromDirs: %v", err)
	}
	if len(edits) != 0 {
		t.Fatalf("expected no edits for an empty new file, got %+v", edits)
	}
}

func TestEditsFromDirsOneLineTerminatorAppendDoesNotPanic(t *testing.T) {
	beforeFiles := map[string]string{
		"topology.clab.yml": testTopology,
		"configs/r1.conf":   "B\n A\n",
	}
	afterFiles := map[string]string{
		"topology.clab.yml": testTopology,
		"configs/r1.conf":   "B\n A\n!\n",
	}
	edits := roundTrip(t, beforeFiles, afterFiles)
	if len(edits) != 1 || edits[0].Replace == "" {
		t.Fatalf("expected replace fallback for overlapping append prefix/suffix, got %+v", edits)
	}
}

func TestEditsFromDirsOverlappingRepeatedAnchorsRoundTrip(t *testing.T) {
	beforeFiles := map[string]string{
		"topology.clab.yml": testTopology,
		"configs/r1.conf":   "\n\n\n",
	}
	afterFiles := map[string]string{
		"topology.clab.yml": testTopology,
		"configs/r1.conf":   "\nB\n",
	}
	edits := roundTrip(t, beforeFiles, afterFiles)
	if len(edits) == 0 {
		t.Fatal("expected edits")
	}
}

func TestEditsFromDirsEmptyConfigBecomesNonEmpty(t *testing.T) {
	beforeFiles := map[string]string{
		"topology.clab.yml": testTopology,
		"configs/r1.conf":   "",
	}
	afterFiles := map[string]string{
		"topology.clab.yml": testTopology,
		"configs/r1.conf":   "router bgp 100\n",
	}
	edits := roundTrip(t, beforeFiles, afterFiles)
	if len(edits) != 1 || edits[0].Append != "router bgp 100\n" {
		t.Fatalf("expected byte-exact append to empty config, got %+v", edits)
	}
}

func TestEditsFromDirsRejectsSymlinkedConfigs(t *testing.T) {
	root := t.TempDir()
	before := filepath.Join(root, "before")
	after := filepath.Join(root, "after")
	for _, dir := range []string{before, after} {
		writeLab(t, dir, map[string]string{"topology.clab.yml": testTopology})
		if err := os.MkdirAll(filepath.Join(dir, "configs"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	outsideBefore := filepath.Join(root, "outside-before.conf")
	outsideAfter := filepath.Join(root, "outside-after.conf")
	if err := os.WriteFile(outsideBefore, []byte("router bgp 100\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outsideAfter, []byte("router bgp 200\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideBefore, filepath.Join(before, "configs", "r1.conf")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideAfter, filepath.Join(after, "configs", "r1.conf")); err != nil {
		t.Fatal(err)
	}
	_, err := EditsFromDirs(before, after)
	if err == nil || !strings.Contains(err.Error(), "non-regular file") {
		t.Fatalf("expected symlink rejection, got %v", err)
	}
}

func TestFormatUnifiedDiff(t *testing.T) {
	diff := FormatUnifiedDiff([]Edit{
		{Node: "r1", Replace: "old line\n", With: "new line\n"},
		{Node: "r2", Append: "route-map X permit 10"},
	})
	want := "--- a/configs/r1.conf\n+++ b/configs/r1.conf\n@@\n-old line\n+new line\n--- a/configs/r2.conf\n+++ b/configs/r2.conf\n@@\n+route-map X permit 10\n"
	if diff != want {
		t.Fatalf("unexpected unified diff:\ngot:\n%s\nwant:\n%s", diff, want)
	}
	if FormatUnifiedDiff(nil) != "" {
		t.Fatal("expected empty diff for nil edits")
	}
}
