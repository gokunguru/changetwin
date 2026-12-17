# ChangeTwin Report: 30-peer-import-filter-removed

- **Outcome**: `fixed_ready_for_human_approval` (Safe: `true`)
- **Ticket**: Switch peer1 inbound route-map configuration on pe2.
- **Immutable validated checks SHA-256**: `d3dd5247945c4f8428c3027ef064468a0a8878abbbd2fcf05d71ec0b982e80c3`
- **Intent**: Switch peer1 inbound route-map on pe2 while preserving bogon/third-party filtering
- **Ambiguities flagged**:
  - ALLOW-ALL permits arbitrary prefixes from peer1 unless filtered elsewhere

## Baseline Test-the-Tests Audit
- [KEPT] `peer-session-up` (protection, baseline exit 0): protection invariant holds on pre-change baseline
- [KEPT] `peer-import-filter-guard` (protection, baseline exit 0): protection invariant holds on pre-change baseline

## Initial Candidate Lab Result (exit 1)
- Passed: 1, Failed: 1
- **Failure**: `pe2 rejects 8.8.8.0/24 from peer1` -- unexpectedly present via bgp

## Bounded Config Remediation Loop
- Attempt 1 (Restore FROM-PEER inbound route-map toward peer1 (10.0.4.2) on pe2): exit 0 (passed 2, failed 0)

```diff
--- configs/pe2.conf
-   neighbor 10.0.4.2 route-map ALLOW-ALL in
+   neighbor 10.0.4.2 route-map FROM-PEER in

```

> **Human approval gate**: ChangeTwin never modifies production. Review and deploy manually if approved.
