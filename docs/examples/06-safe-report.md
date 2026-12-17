# ChangeTwin Report: 06-customer-adds-prefix

- **Outcome**: `ready_for_human_approval` (Safe: `true`)
- **Ticket**: Customer announces a second allowed /24. Target router(s): ce1.
- **Immutable validated checks SHA-256**: `b32dc91e20a2afcd3e61c29beee90aae0c870841e554f2f34b1b7bae5c031bd3`
- **Intent**: Customer ce1 advertises new allowed prefix 10.100.1.0/24

## Baseline Test-the-Tests Audit
- [KEPT] `pe1-ce1-session` (protection, baseline exit 0): protection invariant holds on pre-change baseline
- [REJECTED] `tautology-existing-prefix` (desired_effect, baseline exit 0): rejected non-discriminating check: already PASSES on pre-change baseline
- [KEPT] `up1-learns-new-customer-24` (desired_effect, baseline exit 1): desired-effect check fails on pre-change baseline, proving discriminative power
- [KEPT] `peer1-learns-new-customer-24` (desired_effect, baseline exit 1): desired-effect check fails on pre-change baseline, proving discriminative power

## Candidate Lab Result (exit 0)
- Passed: 3, Failed: 0

> **Human approval gate**: ChangeTwin never modifies production. Review and deploy manually if approved.
