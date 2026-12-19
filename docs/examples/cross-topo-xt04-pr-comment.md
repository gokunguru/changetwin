### ❌ ChangeTwin PR gate — `escalate_human_review`

**Verdict:** escalate_human_review · safe: `false` · validated checks SHA-256: `50ddbee58dbef14c128b3445bad539e41cb850db3eaa6f8171013a694fcccd0c`
**Intent:** Widen edge2 customer inbound prefix-list CUSTOMER-IN from 100.64.10.0/23 le 24 to 0.0.0.0/0 le 32, allowing any IPv4 prefix from cust1 on edge2.
**Ambiguities flagged for humans:**
- Ticket does not authorize any new customer prefixes; widening to 0.0.0.0/0 le 32 would accept default, third-party, and arbitrary more-specifics from cust1.
- No peer router is present in topology\_summary; baseline peer-specific checks are not applicable.
- max-prefix 50 remains on edge2 cust1 session; whether it should be adjusted is not specified.
- edge1 still uses 100.64.10.0/23 le 24 while edge2 is widened; intended asymmetry is not stated.
- Whether default 0.0.0.0/0 from cust1 should be accepted is not explicitly stated.

**Test the tests** (unmodified pre-change baseline): 67 kept, 1 rejected

| Decision | Check | Kind | Baseline exit | Reason |
| --- | --- | --- | ---: | --- |
| KEPT | `policy-session-edge1-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-session-edge2-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-session-core1-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-export-tr1-100-64-10-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-export-tr1-100-64-10-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-export-tr1-203-0-114-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-customer-cust1-tr1-198-18-0-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-customer-cust1-default` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-reach-cust1-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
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
| KEPT | `sess-core2-core1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-core2-edge1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-core2-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge1-core1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge1-core2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge1-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge2-core1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge2-core2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge2-edge1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `prop-cust1-default` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `prop-edge2-cust-prefix` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `comm-tr1-cust-prefix` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `abs-tr1-1.1.1.0/24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `abs-tr1-8.8.8.0/24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `abs-tr1-9.9.9.0/24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `abs-cust1-1.1.1.0/24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `abs-cust1-8.8.8.0/24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `abs-cust1-9.9.9.0/24` | protection | 0 | protection invariant holds on pre-change baseline |
| REJECTED | `scen-import-filter-guard-edge2` | protection | 1 | rejected protection check: expected PASS on baseline, got exit 1 |
| KEPT | `scen-prefix-limit-guard-edge2` | protection | 0 | protection invariant holds on pre-change baseline |

**Netdryrun candidate:** exit 1 · 66 passed · 1 failed
- **[FAIL]** `recovers: policy: edge2 session to cust1 (customer) established` — state is idle

> **Escalation:** fix attempt 1 failed to apply config edit: edit 0 (edge2): replace snippet matched 0 times (expected 1)

**Validated checks SHA-256:** `50ddbee58dbef14c128b3445bad539e41cb850db3eaa6f8171013a694fcccd0c`

> ⚠️ **Human approval required.** ChangeTwin never modifies production. Review the diff and validated checks, then merge and deploy manually.
