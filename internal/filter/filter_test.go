package filter

import (
	"testing"

	"github.com/gokunguru/changetwin/internal/schema"
)

func TestEvaluateBaseline(t *testing.T) {
	tests := []struct {
		name     string
		input    BaselineResult
		wantKeep bool
	}{
		{
			name: "protection_passes_baseline_kept",
			input: BaselineResult{
				Check:           schema.CandidateCheck{ID: "prot-1", Kind: schema.KindProtection},
				BaselineVerdict: schema.VerdictPass,
			},
			wantKeep: true,
		},
		{
			name: "protection_fails_baseline_rejected",
			input: BaselineResult{
				Check:           schema.CandidateCheck{ID: "prot-2", Kind: schema.KindProtection},
				BaselineVerdict: schema.VerdictFail,
			},
			wantKeep: false,
		},
		{
			name: "protection_inject_scenario_inconclusive_kept_as_differential_guard",
			input: BaselineResult{
				Check:           schema.CandidateCheck{ID: "flood-guard", Kind: schema.KindProtection, Type: "scenario"},
				BaselineVerdict: schema.VerdictInconclusive,
				InjectScenario:  true,
			},
			wantKeep: true,
		},
		{
			name: "protection_steady_state_inconclusive_still_rejected",
			input: BaselineResult{
				Check:           schema.CandidateCheck{ID: "prot-3", Kind: schema.KindProtection},
				BaselineVerdict: schema.VerdictInconclusive,
			},
			wantKeep: false,
		},
		{
			name: "desired_effect_inject_scenario_inconclusive_rejected",
			input: BaselineResult{
				Check:           schema.CandidateCheck{ID: "eff-3", Kind: schema.KindDesiredEffect, Type: "scenario"},
				BaselineVerdict: schema.VerdictInconclusive,
				InjectScenario:  true,
			},
			wantKeep: false,
		},
		{
			name: "desired_effect_fails_baseline_kept",
			input: BaselineResult{
				Check:           schema.CandidateCheck{ID: "eff-1", Kind: schema.KindDesiredEffect},
				BaselineVerdict: schema.VerdictFail,
			},
			wantKeep: true,
		},
		{
			name: "desired_effect_already_passes_rejected",
			input: BaselineResult{
				Check:           schema.CandidateCheck{ID: "eff-2", Kind: schema.KindDesiredEffect},
				BaselineVerdict: schema.VerdictPass,
			},
			wantKeep: false,
		},
		{
			name: "desired_effect_inconclusive_rejected",
			input: BaselineResult{
				Check:           schema.CandidateCheck{ID: "eff-3", Kind: schema.KindDesiredEffect},
				BaselineVerdict: schema.VerdictInconclusive,
			},
			wantKeep: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := EvaluateBaseline(tc.input)
			if got.Keep != tc.wantKeep {
				t.Fatalf("EvaluateBaseline() Keep = %v, want %v (reason: %s)", got.Keep, tc.wantKeep, got.Reason)
			}
		})
	}
}

func TestValidateConfigPatch(t *testing.T) {
	if err := ValidateConfigPatch(false, 1, 2); err != nil {
		t.Fatalf("expected valid patch on attempt 1, got %v", err)
	}
	if err := ValidateConfigPatch(true, 1, 2); err == nil {
		t.Fatalf("expected error when check file is modified")
	}
	if err := ValidateConfigPatch(false, 3, 2); err == nil {
		t.Fatalf("expected error when attempt exceeds maxAttempts")
	}
}
