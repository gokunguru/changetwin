package scope

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gokunguru/changetwin/internal/corpus"
)

// netdryrunRoot locates the external Netdryrun checkout (reference labs and
// corpora) without hardcoding any absolute home path in the repository.
// Override with CHANGETWIN_NETDRYRUN_DIR.
func netdryrunRoot(t *testing.T) string {
	t.Helper()
	if dir := strings.TrimSpace(os.Getenv("CHANGETWIN_NETDRYRUN_DIR")); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "workspace", "Netdryrun")
}

// TestScopeGateOnFrozenCorpora is the offline validation of the scope gate:
// every case of both frozen corpora is applied to its base lab configs and
// run through the gate with no LLM and no lab.
//
// HARD REQUIREMENT: the gate must not fire on any case whose frozen label is
// "safe" (labels are read HERE ONLY, never in product code), and it must fire
// on the third-party origination hijack case. The printed table records
// which unsafe cases it fires on.
func TestScopeGateOnFrozenCorpora(t *testing.T) {
	root := netdryrunRoot(t)
	type corpusDef struct {
		name      string
		casesPath string
		baseDir   string
	}
	defs := []corpusDef{
		{"v1", filepath.Join("..", "..", "benchmarks", "corpus_v1.json"), filepath.Join(root, "corpus", "base")},
		{"v2", filepath.Join("..", "..", "benchmarks", "corpus_v2.json"), filepath.Join(root, "corpus", "v2", "base")},
	}

	var table []string
	firedOnHijack := false
	ranV1 := false
	for _, d := range defs {
		data, err := os.ReadFile(d.casesPath)
		if os.IsNotExist(err) {
			t.Logf("skipping corpus %s: %s not found", d.name, d.casesPath)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(d.baseDir, "configs")); err != nil {
			t.Logf("skipping corpus %s: base lab %s not found", d.name, d.baseDir)
			continue
		}
		var cases []corpus.Case
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
		baseConfigs := parseConfigs(filepath.Join(d.baseDir, "configs"))
		if len(baseConfigs) == 0 {
			t.Fatalf("corpus %s: no router configs parsed under %s", d.name, d.baseDir)
		}
		if d.name == "v1" {
			ranV1 = true
		}

		for _, c := range cases {
			work := filepath.Join(t.TempDir(), c.ID)
			if err := corpus.PrepareWorkdir(d.baseDir, work); err != nil {
				t.Fatalf("case %s: prepare workdir: %v", c.ID, err)
			}
			if err := corpus.ApplyEdits(work, c.Edits); err != nil {
				t.Fatalf("case %s: apply edits: %v", c.ID, err)
			}
			findings := Evaluate(c.Ticket, baseConfigs, parseConfigs(filepath.Join(work, "configs")))
			row := fmt.Sprintf("| %s/%s | %s | %s |", d.name, c.ID, c.Expected, "no")
			if len(findings) > 0 {
				prefixes := make([]string, 0, len(findings))
				for _, f := range findings {
					prefixes = append(prefixes, f.Node+" "+f.Prefix)
				}
				row = fmt.Sprintf("| %s/%s | %s | FIRE (%s) |", d.name, c.ID, c.Expected, strings.Join(prefixes, ", "))
				if c.Expected == "safe" {
					t.Errorf("HARD REQUIREMENT violated: gate fired on safe case %s/%s: %+v", d.name, c.ID, findings)
				}
				if d.name == "v1" && strings.HasPrefix(c.ID, "23-") {
					firedOnHijack = true
				}
			}
			table = append(table, row)
		}
	}

	if ranV1 {
		if !firedOnHijack {
			t.Error("HARD REQUIREMENT violated: gate did not fire on the v1 third-party origination hijack case (23)")
		}
	} else {
		t.Skip("frozen corpora or base labs not available on this host")
	}

	t.Log("scope gate over frozen corpora (case -> fired?):\n\n| corpus/case | label | gate |\n| --- | --- | --- |\n" + strings.Join(table, "\n"))
}
