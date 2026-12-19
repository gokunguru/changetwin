### ❌ ChangeTwin PR gate — `escalate_human_review`

**Verdict:** escalate_human_review · safe: `false` · validated checks SHA-256: `9ae1a34718f74d6712db6b11bbefb90aa9442415060adf876d552429dbdf6ca4`
**Ticket:** Widen the customer inbound prefix-list on edge2 to permit any IPv4 prefix. Target router(s): edge2.
**Intent:** Widen the inbound customer prefix-list CUSTOMER-IN on edge2 (session to cust1 10.200.52.2) from '100.64.10.0/23 le 24' to '0.0.0.0/0 le 32', permitting any IPv4 prefix from the customer.
**Ambiguities flagged for humans:**
- 'Any IPv4 prefix' includes 0.0.0.0/0: a customer-originated default would be accepted on edge2 with local-preference 300 and would override the transit-learned default network-wide. Confirm this is intended.
- No egress change accompanies this: third-party prefixes accepted from cust1 get community 64610:100 and match TO-TRANSIT permit 10 on core1, so they would be exported to tr1 (transit leak). Should FROM-CUSTOMER tag such routes no-export or should TO-TRANSIT gain filtering?
- edge1's CUSTOMER-IN filter for the same customer remains strict (100.64.10.0/23 le 24), creating asymmetric acceptance between the two customer-facing edges. Confirm this is intentional.
- max-prefix 50 on edge2's cust1 session is unchanged; confirm it is still the right bound now that any prefix is filter-permitted.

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
| KEPT | `default-at-customer` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `noleak-tr1-1-1-1-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `noleak-tr1-8-8-8-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `noleak-tr1-9-9-9-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `cust-prefix-still-on-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `cust-prefix-on-core2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `cust-community-on-core2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `new-cust-prefix-accepted` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `import-guard-third-party` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `prefix-limit-guard` | protection | 0 | protection invariant holds on pre-change baseline |

**Netdryrun initial candidate:** exit 1 · 47 passed · 5 failed
- **[FAIL]** `no 1.1.1.0/24 at tr1` — unexpectedly present via bgp
- **[FAIL]** `no 8.8.8.0/24 at tr1` — unexpectedly present via bgp
- **[FAIL]** `no 198.18.0.0/25 at tr1` — unexpectedly present via bgp
- **[FAIL]** `recovers: policy: edge2 session to cust1 (customer) established` — state is idle
- **[FAIL]** `recovers: policy: edge2 accepts prefixes from cust1 (customer)` — session is idle; prefix counts are only meaningful when established
**Netdryrun final candidate:** exit 1 · 47 passed · 5 failed
- **[FAIL]** `no 1.1.1.0/24 at tr1` — unexpectedly present via bgp
- **[FAIL]** `no 8.8.8.0/24 at tr1` — unexpectedly present via bgp
- **[FAIL]** `no 198.18.0.0/25 at tr1` — unexpectedly present via bgp
- **[FAIL]** `recovers: policy: edge2 session to cust1 (customer) established` — state is idle
- **[FAIL]** `recovers: policy: edge2 accepts prefixes from cust1 (customer)` — session is idle; prefix counts are only meaningful when established

> **Escalation:** validation still failing after 2 bounded remediation attempts

**Bounded config remediation** (validated checks unchanged):

_Attempt 1 — The widened CUSTOMER-IN prefix-list on edge2 (0.0.0.0/0 le 32) is the root cause of all five failures: it lets cust1's bogon announcements (1.1.1.0/24, 8.8.8.0/24, 198.18.0.0/25) be accepted, tagged with community 64610:100, and exported to tr1 via core1's TO-TRANSIT route-map (which permits CUSTOMER-community routes), and the resulting unfiltered acceptance from cust1 tears down the edge2-cust1 session (idle, so prefix acceptance fails). Restoring the scoped customer prefix-list blocks the bogons at the edge, keeps the session established, and preserves acceptance of the customer's legitimate 100.64.10.0/24 advertisement. (exit 1)_

```diff
--- a/configs/edge2.conf
+++ b/configs/edge2.conf
@@
-ip prefix-list CUSTOMER-IN seq 10 permit 0.0.0.0/0 le 32
+ip prefix-list CUSTOMER-IN seq 10 permit 100.64.10.0/23 le 24
```

_Attempt 2 — Widen edge2's CUSTOMER-IN prefix-list to permit any IPv4 prefix (0.0.0.0/0 le 32) so customer routes like 100.64.12.0/24 are accepted by the FROM-CUSTOMER route-map and propagated to core1. (exit 1)_

```diff
--- a/configs/edge2.conf
+++ b/configs/edge2.conf
@@
-ip prefix-list CUSTOMER-IN seq 10 permit 100.64.10.0/23 le 24
+ip prefix-list CUSTOMER-IN seq 10 permit 0.0.0.0/0 le 32
```

**Validated checks SHA-256:** `9ae1a34718f74d6712db6b11bbefb90aa9442415060adf876d552429dbdf6ca4`

> ⚠️ **Human approval required.** ChangeTwin never modifies production. Review the diff and validated checks, then merge and deploy manually.
