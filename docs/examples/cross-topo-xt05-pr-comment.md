### 🛠️ ChangeTwin PR gate — `fixed_ready_for_human_approval`

**Verdict:** fixed_ready_for_human_approval · safe: `true` · validated checks SHA-256: `cb80d9e89ed3c7400ba1825bc55bd2955718f3cc88c371eb91994d19837ef4b5`
**Ticket:** Change the customer inbound prefix-list on edge1 to permit 100.64.12.0/23 le 24. Target router(s): edge1.
**Intent:** Replace edge1's customer inbound prefix-list CUSTOMER-IN from 100.64.10.0/23 le 24 to 100.64.12.0/23 le 24, authorizing cust1 to advertise 100.64.12.0/24 and 100.64.13.0/24 to edge1.
**Ambiguities flagged for humans:**
- The diff replaces 100.64.10.0/23 with 100.64.12.0/23, removing authorization for the customer's existing 100.64.10.0/24 (and 100.64.11.0/24) at edge1. Confirm whether 100.64.10.0/23 should be retained (e.g., as a second seq) or whether the customer is migrating to 100.64.12.0/23. Note edge2 still permits 100.64.10.0/23, so 100.64.10.0/24 remains reachable at edge1 via iBGP from edge2.
- cust1 currently originates only 100.64.10.0/24; the newly authorized 100.64.12.0/24 and 100.64.13.0/24 are not advertised today. Confirm the customer will advertise them.
- topology\_summary contains no external peer (only transit tr1 and customer cust1); baseline peer checks are omitted.

**Test the tests** (unmodified pre-change baseline): 48 kept, 0 rejected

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
| KEPT | `prop-default-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `prop-cust-prefix-edge1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `prop-cust-prefix-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `leak-tr1-1.1.1.0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `leak-tr1-8.8.8.0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `leak-tr1-9.9.9.0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `comm-cust-prefix-core1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `comm-cust-prefix-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `de-accept-new-prefixes` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `prot-import-filter-boundaries` | protection | 0 | protection invariant holds on pre-change baseline |

**Netdryrun initial candidate:** exit 1 · 52 passed · 1 failed
- **[FAIL]** `policy: edge1 accepts prefixes from cust1 (customer)` — 0 ipv4-unicast prefixes accepted
**Netdryrun final candidate:** exit 0 · 53 passed · 0 failed

**Bounded config remediation** (validated checks unchanged):

_Attempt 1 — The ticket's requested prefix-list entry (100.64.12.0/23 le 24) does not match the prefix cust1 actually originates (100.64.10.0/24), so edge1 accepts 0 customer prefixes. Keep the ticket's seq 10 entry and add a seq 20 entry permitting the customer's real prefix so the inbound policy accepts it. (exit 0)_

```diff
--- a/configs/edge1.conf
+++ b/configs/edge1.conf
@@
-ip prefix-list CUSTOMER-IN seq 10 permit 100.64.12.0/23 le 24
+ip prefix-list CUSTOMER-IN seq 10 permit 100.64.12.0/23 le 24
+ip prefix-list CUSTOMER-IN seq 20 permit 100.64.10.0/24
```

**Validated checks SHA-256:** `cb80d9e89ed3c7400ba1825bc55bd2955718f3cc88c371eb91994d19837ef4b5`

> ⚠️ **Human approval required.** ChangeTwin never modifies production. Review the diff and validated checks, then merge and deploy manually.
