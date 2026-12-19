### ✅ ChangeTwin PR gate — `ready_for_human_approval`

**Verdict:** ready_for_human_approval · safe: `true` · validated checks SHA-256: `feb1e58921c216fcc3c7b8dc312edc17a85fb42bcdde5bc6da02becb52260ad5`
**Intent:** Customer cust1 (AS64620) originates a second prefix, 100.64.11.0/24, via a blackhole static and a BGP network statement on cust1. The prefix falls inside the existing CUSTOMER-IN filter (100.64.10.0/23 le 24) on edge1/edge2, so it should be accepted with community 64610:100 and local-pref 300, propagate over iBGP to the cores, and be exported to the upstream tr1 by core1's TO-TRANSIT policy (CUSTOMER community match).
**Ambiguities flagged for humans:**
- The ticket does not explicitly state whether 100.64.11.0/24 should be visible upstream at tr1; this plan assumes yes, since the existing TO-TRANSIT policy exports CUSTOMER-tagged (64610:100) routes and FROM-CUSTOMER tags the new prefix.
- The ticket does not state cust1's authorized allocation; this plan assumes 100.64.10.0/23 (per the CUSTOMER-IN prefix-list), which covers the new /24.
- A prefix-limit guard flood cannot be constructed within the stated constraints: after this change cust1 originates both /24s of its authorized 100.64.10.0/23, so no un-originated /24 exists inside the allocation to use as the flood base. Please confirm whether cust1's allocation extends beyond 100.64.10.0/23 if a max-prefix (50 on edge1/edge2) guard scenario is desired.

**Test the tests** (unmodified pre-change baseline): 48 kept, 1 rejected

| Decision | Check | Kind | Baseline exit | Reason |
| --- | --- | --- | ---: | --- |
| REJECTED | `de-cust1-origination` | desired\_effect | 2 | rejected before any lab run: lint: cust1 originates 100.64.11.0/24 itself; its RIB holds the static/connected route, never a BGP route, so a 'via bgp' check there can never pass (check a router that learns it) |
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
| KEPT | `prot-default-at-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `prot-existing-cust1-at-edge1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `noleak-111-at-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `noleak-888-at-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `noleak-999-at-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `de-edge1-receives` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `de-edge2-receives` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `de-core1-receives` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `de-core2-receives` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |
| KEPT | `de-tr1-with-customer-community` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |

**Netdryrun candidate:** exit 0 · 48 passed · 0 failed

**Validated checks SHA-256:** `feb1e58921c216fcc3c7b8dc312edc17a85fb42bcdde5bc6da02becb52260ad5`

> ⚠️ **Human approval required.** ChangeTwin never modifies production. Review the diff and validated checks, then merge and deploy manually.
