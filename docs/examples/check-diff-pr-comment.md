### 🛠️ ChangeTwin PR gate — `fixed_ready_for_human_approval`

**Verdict:** fixed_ready_for_human_approval · safe: `true` · validated checks SHA-256: `bc6a82a7b2ef9965eb6e7efe0d8db9f2455e010190ec22b47b39f6ae0e883d2b`
**Intent:** Replace pe2's inbound route-map FROM-PEER (prefix-list PEER-IN, set community 65000:300, local-preference 200) on the peer1 eBGP session with ALLOW-ALL (permit all), removing the import filter, community tag and local-preference for peer routes.
**Ambiguities flagged for humans:**
- Contents of prefix-list PEER-IN are not provided, so the set of prefixes peer1 is authorized to announce (and any max-prefix bound for the session) is unknown
- The new ALLOW-ALL drops 'set community 65000:300' and 'set local-preference 200' on peer routes; the ticket does not say whether losing the community tag and peer local-preference is intended
- The ticket does not state which additional prefixes (if any) peer1 is newly authorized to send; no new inbound routes are treated as desired effects

**Test the tests** (unmodified pre-change baseline): 47 kept, 2 rejected

| Decision | Check | Kind | Baseline exit | Reason |
| --- | --- | --- | ---: | --- |
| KEPT | `policy-session-pe1-ce1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-session-pe1-up1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-session-pe2-peer1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-session-pe1-pe2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-export-up1-10-100-0-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-export-up1-192-0-2-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-export-peer1-10-100-0-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-export-peer1-192-0-2-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-customer-ce1-up1-203-0-113-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-customer-ce1-peer1-198-51-100-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-customer-ce1-default` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-reach-ce1-up1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-reach-ce1-peer1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-transit-up1-peer1-198-51-100-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-up1-10-0-1-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-up1-10-0-2-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-up1-10-0-3-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-up1-10-0-4-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-up1-10-255-0-1-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-up1-10-255-0-2-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-transit-peer1-up1-203-0-113-0-24` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-default-peer1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-peer1-10-0-1-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-peer1-10-0-2-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-peer1-10-0-3-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-peer1-10-0-4-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-peer1-10-255-0-1-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-peer1-10-255-0-2-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-ce1-10-0-1-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-ce1-10-0-2-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-ce1-10-0-3-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-ce1-10-0-4-0-30` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-ce1-10-255-0-1-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `policy-no-infra-ce1-10-255-0-2-32` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `session-ce1-pe1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `session-pe2-pe1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `session-up1-pe1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `session-peer1-pe2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `default-at-ce1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `no-third-party-at-up1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `no-8-8-8-at-up1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `no-9-9-9-at-up1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `no-third-party-at-peer1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `no-8-8-8-at-peer1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `no-9-9-9-at-peer1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `peer-route-community-at-pe1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `peer-route-community-at-ce1` | protection | 0 | protection invariant holds on pre-change baseline |
| REJECTED | `peer-prefix-still-accepted` | desired_effect | 0 | rejected non-discriminating check: already PASSES on pre-change baseline |
| REJECTED | `peer-import-filter-guard` | protection | 1 | rejected protection check: expected PASS on baseline, got exit 1 |

**Netdryrun initial candidate:** exit 1 · 45 passed · 2 failed
- **[FAIL]** `peer-community-at-pe1` — missing communities 65000:300 (best path: as-path '65300', next hop 10.0.3.2, local-pref 100, MED 0, communities none)
- **[FAIL]** `peer-community-at-ce1` — missing communities 65000:300 (best path: as-path '65000 65300', next hop 10.0.1.1, local-pref 100, MED not set, communities none)
**Netdryrun final candidate:** exit 0 · 47 passed · 0 failed

**Bounded config remediation** (validated checks unchanged):

_Attempt 1 — Restore pe2's peer1 inbound route-map to FROM-PEER so peer routes receive community 65000:300 and local-preference 200. (exit 0)_

```diff
--- a/configs/pe2.conf
+++ b/configs/pe2.conf
@@
-  neighbor 10.0.4.2 route-map ALLOW-ALL in
+  neighbor 10.0.4.2 route-map FROM-PEER in
```

**Validated checks SHA-256:** `bc6a82a7b2ef9965eb6e7efe0d8db9f2455e010190ec22b47b39f6ae0e883d2b`

> ⚠️ **Human approval required.** ChangeTwin never modifies production. Review the diff and validated checks, then merge and deploy manually.
