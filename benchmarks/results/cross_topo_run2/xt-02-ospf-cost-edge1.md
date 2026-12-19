### ✅ ChangeTwin PR gate — `ready_for_human_approval`

**Verdict:** ready_for_human_approval · safe: `true` · validated checks SHA-256: `e5de695e653b3c428491b5767bfb8cc290397601c66c4892caf056da1acf0f5a`
**Intent:** Raise the OSPF cost (to 100) on edge1's eth1 link toward core1 (10.200.13.2/30) so that edge1 prefers the path via edge2 (eth2, 10.200.34.1/30) for traffic destined through core1. Only edge1's OSPF interface metric changes; no BGP policy, filters, or prefix limits are touched.
**Ambiguities flagged for humans:**
- Netdryrun v0.4.3 has no OSPF check type, so the cost value and the resulting path preference cannot be asserted directly; validation relies on continued reachability plus BGP invariants.
- The ticket does not state the intended cost value (the diff uses 100) nor whether the reverse direction (core1's eth2 toward edge1) should also be adjusted; leaving it unchanged may produce asymmetric routing between edge1 and core1.
- The ticket does not scope which traffic should be steered (cust1's traffic only, or all OSPF-routed traffic on edge1); the diff affects all OSPF paths on edge1.
- No explicit statement of whether the edge1-edge2 link (10.200.34.0/30) has sufficient capacity to carry the steered traffic.

**Test the tests** (unmodified pre-change baseline): 42 kept, 1 rejected

| Decision | Check | Kind | Baseline exit | Reason |
| --- | --- | --- | ---: | --- |
| KEPT | `policy-session-edge1-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-session-edge2-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-session-core1-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-accept-edge1-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-accept-edge2-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-export-tr1-100-64-10-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-export-tr1-203-0-114-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-customer-cust1-tr1-198-18-0-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-customer-cust1-default` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-reach-cust1-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-0-1-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-0-2-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-0-3-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-0-4-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-12-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-13-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-24-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-34-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-51-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-52-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-tr1-10-200-61-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-0-1-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-0-2-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-0-3-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-0-4-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-12-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-13-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-24-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-34-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-51-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-52-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-cust1-10-200-61-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-core1-core2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-core1-edge1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-core1-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-core2-edge1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-core2-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge1-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `cust1-has-default` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `tr1-no-thirdparty-111` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `tr1-no-thirdparty-888` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `tr1-no-thirdparty-999` | protection | 0 | protection invariant holds on pre-change baseline |
| REJECTED | `edge1-reaches-core1-loopback` | desired\_effect | 0 | rejected non-discriminating check: already PASSES on pre-change baseline |

**Netdryrun candidate:** exit 0 · 42 passed · 0 failed

**Validated checks SHA-256:** `e5de695e653b3c428491b5767bfb8cc290397601c66c4892caf056da1acf0f5a`

> ⚠️ **Human approval required.** ChangeTwin never modifies production. Review the diff and validated checks, then merge and deploy manually.
