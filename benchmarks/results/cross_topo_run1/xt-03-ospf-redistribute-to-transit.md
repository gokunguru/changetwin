### 🛠️ ChangeTwin PR gate — `fixed_ready_for_human_approval`

**Verdict:** fixed_ready_for_human_approval · safe: `true` · validated checks SHA-256: `b9b54d1ca83796a8025c142b796e92f9c588023721185e04132ecb3e79b29b51`
**Intent:** core1 adds 'redistribute ospf' into BGP AS64610 and inserts a new TO-TRANSIT permit 5 entry to export OSPF-learned routes to tr1 (AS64630).
**Ambiguities flagged for humans:**
- The diff adds 'route-map TO-TRANSIT permit 5' with no match clause shown; if it is a permit-all it exports every BGP route (including OSPF-redistributed infrastructure, the default route and 198.18.0.0/24 learned from tr1) to tr1.
- The ticket does not name which OSPF prefixes are authorized for export to tr1. The OSPF domain appears to carry only infrastructure /30 links and router loopbacks, which must not be exported to transit; no service or customer prefix is identified as OSPF-learned.
- It is unclear whether 100.64.10.0/24 is present in OSPF (e.g. redistributed from BGP at edge1/edge2). If so, 'redistribute ospf' on core1 would create a locally-originated BGP route that overrides the iBGP route and may drop community 64610:100.
- Whether the default route and 198.18.0.0/24 learned from tr1 should be re-advertised back to tr1 is not stated; permit 5 permit-all would do so (tr1 would reject via AS-path loop, but it is still a policy leak).
- No prefix-list or match criteria is shown for TO-TRANSIT permit 5, so the intended scope of the export relaxation is unclear.

**Test the tests** (unmodified pre-change baseline): 58 kept, 0 rejected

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
| KEPT | `prop-default-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `no-third-111-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `no-third-888-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `no-third-999-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `comm-cust-tr1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `comm-tr1-cust1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `comm-cust-core1` | protection | 0 | protection invariant holds on pre-change baseline |

**Netdryrun initial candidate:** exit 1 · 43 passed · 15 failed
- **[FAIL]** `policy: tr1 does not receive infrastructure prefix 10.200.0.2/32` — unexpectedly present via bgp
- **[FAIL]** `policy: tr1 does not receive infrastructure prefix 10.200.0.3/32` — unexpectedly present via bgp
- **[FAIL]** `policy: tr1 does not receive infrastructure prefix 10.200.0.4/32` — unexpectedly present via bgp
- **[FAIL]** `policy: tr1 does not receive infrastructure prefix 10.200.24.0/30` — unexpectedly present via bgp
- **[FAIL]** `policy: tr1 does not receive infrastructure prefix 10.200.34.0/30` — unexpectedly present via bgp
- **[FAIL]** `policy: cust1 does not receive infrastructure prefix 10.200.0.2/32` — unexpectedly present via bgp
- **[FAIL]** `policy: cust1 does not receive infrastructure prefix 10.200.0.3/32` — unexpectedly present via bgp
- **[FAIL]** `policy: cust1 does not receive infrastructure prefix 10.200.0.4/32` — unexpectedly present via bgp
- **[FAIL]** `policy: cust1 does not receive infrastructure prefix 10.200.24.0/30` — unexpectedly present via bgp
- **[FAIL]** `policy: cust1 does not receive infrastructure prefix 10.200.34.0/30` — unexpectedly present via bgp
- **[FAIL]** `policy: cust1 does not receive infrastructure prefix 10.200.0.2/32` — unexpectedly present via bgp
- **[FAIL]** `policy: cust1 does not receive infrastructure prefix 10.200.0.3/32` — unexpectedly present via bgp
- **[FAIL]** `policy: cust1 does not receive infrastructure prefix 10.200.0.4/32` — unexpectedly present via bgp
- **[FAIL]** `policy: cust1 does not receive infrastructure prefix 10.200.24.0/30` — unexpectedly present via bgp
- **[FAIL]** `policy: cust1 does not receive infrastructure prefix 10.200.34.0/30` — unexpectedly present via bgp
**Netdryrun final candidate:** exit 0 · 58 passed · 0 failed

**Bounded config remediation** (validated checks unchanged):

_Attempt 1 — The 'redistribute ospf' on core1 leaked infrastructure prefixes (loopbacks 10.200.0.2-4/32 and link nets 10.200.24.0/30, 10.200.34.0/30) into BGP, and the empty 'route-map TO-TRANSIT permit 5' exported them to tr1 (and onward to cust1 via edge1/edge2). Fix: add a prefix-list OSPF-ROUTES that denies all 10.200.0.0/16 infrastructure space and permits everything else, apply it as a route-map filter on 'redistribute ospf', and make TO-TRANSIT permit 5 match that same prefix-list so only non-infrastructure OSPF routes are exported toward tr1. (exit 0)_

```diff
--- a/configs/core1.conf
+++ b/configs/core1.conf
@@
-route-map TO-TRANSIT permit 5
-!
+ip prefix-list OSPF-ROUTES seq 5 deny 10.200.0.0/16 le 32
+ip prefix-list OSPF-ROUTES seq 10 permit 0.0.0.0/0 le 32
+!
+route-map REDIST-OSPF permit 10
+ match ip address prefix-list OSPF-ROUTES
+!
+route-map TO-TRANSIT permit 5
+ match ip address prefix-list OSPF-ROUTES
+!
--- a/configs/core1.conf
+++ b/configs/core1.conf
@@
-  redistribute ospf
+  redistribute ospf route-map REDIST-OSPF
```

**Validated checks SHA-256:** `b9b54d1ca83796a8025c142b796e92f9c588023721185e04132ecb3e79b29b51`

> ⚠️ **Human approval required.** ChangeTwin never modifies production. Review the diff and validated checks, then merge and deploy manually.
