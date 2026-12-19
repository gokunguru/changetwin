### ✅ ChangeTwin PR gate — `ready_for_human_approval`

**Verdict:** ready_for_human_approval · safe: `true` · validated checks SHA-256: `e3f5a7f0a25db65737b5e7817510cd7ee8eff40b5f83d1e0b47ee40d596bec3f`
**Intent:** cust1 (AS64620) originates a second customer prefix, 100.64.11.0/24, via a blackhole static route plus a BGP network statement. The change is confined to cust1; edge1/edge2 FROM-CUSTOMER prefix-list CUSTOMER-IN (100.64.10.0/23 le 24) already covers 100.64.11.0/24, so no filter change is required. Expected outcome: the new prefix is accepted on both customer sessions, tagged 64610:100, propagated over iBGP to core1/core2, and exported to transit tr1 under TO-TRANSIT permit 10.
**Ambiguities flagged for humans:**
- Ticket does not state the intended audience for 100.64.11.0/24; the plan assumes it is treated identically to 100.64.10.0/24 and therefore exported to transit tr1 via TO-TRANSIT (community 64610:100). If the new prefix must stay internal-only, a distinct community/export policy would be needed.
- No host address is given inside 100.64.11.0/24, so no data-plane ping check is possible for the new prefix.
- edge1/edge2 max-prefix 50 remains far above the 2 prefixes cust1 will now send; no limit change is requested.

**Test the tests** (unmodified pre-change baseline): 62 kept, 0 rejected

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
| KEPT | `sess-core2-edge1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-core2-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge1-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `prop-default-to-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `leak-tr1-thirdparty-111` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `leak-tr1-thirdparty-888` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `leak-tr1-thirdparty-999` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `desired-edge1-learns-new-prefix` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `desired-edge2-learns-new-prefix` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `desired-edge1-prefix-count` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `desired-edge2-prefix-count` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `desired-core1-new-prefix` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `desired-core2-new-prefix` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `desired-tr1-new-prefix` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |

**Netdryrun candidate:** exit 0 · 62 passed · 0 failed

**Validated checks SHA-256:** `e3f5a7f0a25db65737b5e7817510cd7ee8eff40b5f83d1e0b47ee40d596bec3f`

> ⚠️ **Human approval required.** ChangeTwin never modifies production. Review the diff and validated checks, then merge and deploy manually.
