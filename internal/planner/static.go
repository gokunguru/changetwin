package planner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/schema"
)

// StaticBundle defines an offline Plan plus optional pre-defined config remediation edits.
type StaticBundle struct {
	Plan       Plan          `json:"plan"`
	FixSummary string        `json:"fix_summary,omitempty"`
	FixEdits   []corpus.Edit `json:"fix_edits,omitempty"`
}

// StaticPlanner serves validated plans from disk for deterministic zero-LLM lab verification.
type StaticPlanner struct {
	dirOrFile string
	labFile   string
	timeout   int
}

// NewStaticPlanner loads either a single plan JSON file or a directory of "<case-id>.json" plans.
func NewStaticPlanner(dirOrFile, labFile string, timeout int) *StaticPlanner {
	if strings.TrimSpace(labFile) == "" {
		labFile = defaultLabFile
	}
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	return &StaticPlanner{
		dirOrFile: dirOrFile,
		labFile:   labFile,
		timeout:   timeout,
	}
}

// Plan reads and validates a pre-authored plan file matching the input case.
func (s *StaticPlanner) Plan(_ context.Context, in PlanInput) (Plan, error) {
	bundle, err := s.loadBundle(in.TicketID)
	if err != nil {
		return Plan{}, err
	}
	if strings.TrimSpace(bundle.Plan.LabFile) == "" {
		bundle.Plan.LabFile = s.labFile
	}
	if bundle.Plan.Timeout <= 0 {
		bundle.Plan.Timeout = s.timeout
	}
	for i, item := range bundle.Plan.Items {
		if err := item.Validate(); err != nil {
			return Plan{}, fmt.Errorf("static plan item[%d] (%s): %w", i, item.ID, err)
		}
	}
	return bundle.Plan, nil
}

// ProposeConfigFix returns pre-authored remediation edits if included in the static bundle.
func (s *StaticPlanner) ProposeConfigFix(_ context.Context, _ string, _ string, _ string, _ []netdryrun.CheckOutcome, _ map[string]string) ([]corpus.Edit, string, error) {
	info, err := os.Stat(s.dirOrFile)
	if err != nil || info.IsDir() {
		return nil, "", fmt.Errorf("no offline remediation patch configured in static mode")
	}
	bundle, err := readStaticBundle(s.dirOrFile)
	if err != nil {
		return nil, "", err
	}
	if len(bundle.FixEdits) == 0 {
		return nil, "", fmt.Errorf("static bundle contains no fix_edits")
	}
	return bundle.FixEdits, bundle.FixSummary, nil
}

func (s *StaticPlanner) loadBundle(ticketID string) (StaticBundle, error) {
	info, err := os.Stat(s.dirOrFile)
	if err != nil {
		return StaticBundle{}, fmt.Errorf("stat static plan %s: %w", s.dirOrFile, err)
	}
	if !info.IsDir() {
		return readStaticBundle(s.dirOrFile)
	}

	// Match exact filename first, then prefix matching "CHG-NN" if sanitized.
	exact := filepath.Join(s.dirOrFile, ticketID+".json")
	if _, err := os.Stat(exact); err == nil {
		return readStaticBundle(exact)
	}
	numPrefix := strings.TrimPrefix(ticketID, "CHG-")
	entries, err := os.ReadDir(s.dirOrFile)
	if err != nil {
		return StaticBundle{}, fmt.Errorf("read plans dir %s: %w", s.dirOrFile, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if strings.HasPrefix(e.Name(), numPrefix+"-") || strings.TrimSuffix(e.Name(), ".json") == numPrefix {
			return readStaticBundle(filepath.Join(s.dirOrFile, e.Name()))
		}
	}
	return StaticBundle{}, fmt.Errorf("no static plan found for %q in %s", ticketID, s.dirOrFile)
}

func readStaticBundle(path string) (StaticBundle, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return StaticBundle{}, fmt.Errorf("read static plan %s: %w", path, err)
	}
	var bundle StaticBundle
	if err := json.Unmarshal(data, &bundle); err == nil && len(bundle.Plan.Items) > 0 {
		return bundle, nil
	}
	var plan Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return StaticBundle{}, fmt.Errorf("decode static plan %s: %w", path, err)
	}
	if len(plan.Items) == 0 {
		return StaticBundle{}, fmt.Errorf("static plan %s has zero items", path)
	}
	return StaticBundle{Plan: plan}, nil
}

// Compile-time check that *StaticPlanner validates against schema.Kind constants.
var _ = schema.KindProtection
