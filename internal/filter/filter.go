// Package filter implements deterministic "test-the-tests" validation and loop guardrails
// without any LLM involvement.
package filter

import (
	"fmt"

	"github.com/gokunguru/changetwin/internal/schema"
)

// BaselineResult captures whether a candidate check passed or failed on the pre-change baseline.
type BaselineResult struct {
	Check           schema.CandidateCheck
	BaselineVerdict schema.Verdict
}

// Decision records why a candidate check was kept or rejected before running on the proposed config.
type Decision struct {
	CheckID string
	Keep    bool
	Reason  string
}

// EvaluateBaseline enforces the core ChangeTwin invariant:
// - Protection checks must already PASS on the pre-change baseline.
// - Desired-effect checks must FAIL on the pre-change baseline (otherwise they test nothing new).
func EvaluateBaseline(res BaselineResult) Decision {
	switch res.Check.Kind {
	case schema.KindProtection:
		if res.BaselineVerdict == schema.VerdictPass {
			return Decision{
				CheckID: res.Check.ID,
				Keep:    true,
				Reason:  "protection invariant holds on pre-change baseline",
			}
		}
		return Decision{
			CheckID: res.Check.ID,
			Keep:    false,
			Reason:  fmt.Sprintf("rejected protection check: expected PASS on baseline, got exit %d", res.BaselineVerdict),
		}

	case schema.KindDesiredEffect:
		if res.BaselineVerdict == schema.VerdictFail {
			return Decision{
				CheckID: res.Check.ID,
				Keep:    true,
				Reason:  "desired-effect check fails on pre-change baseline, proving discriminative power",
			}
		}
		if res.BaselineVerdict == schema.VerdictPass {
			return Decision{
				CheckID: res.Check.ID,
				Keep:    false,
				Reason:  "rejected non-discriminating check: already PASSES on pre-change baseline",
			}
		}
		return Decision{
			CheckID: res.Check.ID,
			Keep:    false,
			Reason:  fmt.Sprintf("rejected inconclusive/untested desired-effect check: baseline exit %d", res.BaselineVerdict),
		}

	default:
		return Decision{
			CheckID: res.Check.ID,
			Keep:    false,
			Reason:  fmt.Sprintf("rejected check with unknown kind %q", res.Check.Kind),
		}
	}
}

// ValidateConfigPatch ensures the bounded remediation loop only modifies router configs
// and never weakens or edits validated Netdryrun checks.
func ValidateConfigPatch(checkFileModified bool, attempt, maxAttempts int) error {
	if checkFileModified {
		return fmt.Errorf("policy violation: remediation loop attempted to modify validated checks")
	}
	if attempt > maxAttempts {
		return fmt.Errorf("bounded loop limit reached (%d/%d): escalate to human engineer", attempt, maxAttempts)
	}
	return nil
}
