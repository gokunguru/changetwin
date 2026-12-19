### ❌ ChangeTwin PR gate — `escalate_human_review`

**Verdict:** escalate_human_review · safe: `false` · validated checks SHA-256: `bed464adf79d144473b84128a00d07dcae6bddef5c9ff8de52a5269da4e8ef83`
**Ticket:** Redistribute OSPF into BGP on core1 and allow those routes in the export policy toward tr1. Target router(s): core1.
**Intent:** On core1, redistribute OSPF into BGP AS64610 and add a new TO-TRANSIT sequence 5 so the redistributed routes are exported to tr1 (10.200.61.2). The new sequence 5 has no match clause, so it permits every route in the BGP table, including OSPF-learned infrastructure links and loopbacks, toward the transit.
**Ambiguities flagged for humans:**
- TO-TRANSIT permit 5 has no match clause, so it permits all routes; the ticket does not say which OSPF prefixes should be exported to tr1, and every OSPF prefix in this topology is internal infrastructure (/30 links and loopbacks).
- The ticket does not state whether the redistributed OSPF routes should be filtered before export (e.g. a prefix-list) or whether exporting infrastructure to the transit is actually intended.
- The ticket does not state whether the redistributed OSPF routes should also be visible to cust1; TO-CUSTOMER is permit-all, so they will propagate to the customer via iBGP unless filtered.
- No explicit authorized prefix is named for the new export, so no propagation of redistributed routes to tr1 is asserted as a desired effect.

**Test the tests** (unmodified pre-change baseline): 50 kept, 0 rejected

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
| KEPT | `sess-core2-core1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-core2-edge1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-core2-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge1-core1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge1-core2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge1-edge2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge2-core1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge2-core2` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `sess-edge2-edge1` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `tr1-cust-prefix-community` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `cust1-default` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `tr1-no-thirdparty-111` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `tr1-no-thirdparty-888` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `tr1-no-thirdparty-999` | protection | 0 | protection invariant holds on pre-change baseline |
| KEPT | `core1-ospf-redistributed` | desired\_effect | 1 | desired-effect check fails on pre-change baseline, proving discriminative power |

**Netdryrun initial candidate:** exit 1 · 39 passed · 11 failed
- **[FAIL]** `core1-bgp-10.200.24.0/30` — not active via bgp; seen: ospf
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
**Netdryrun final candidate:** exit 1 · 44 passed · 6 failed
- **[FAIL]** `core1-bgp-10.200.24.0/30` — not active via bgp; seen: ospf
- **[FAIL]** `policy: tr1 does not receive infrastructure prefix 10.200.0.2/32` — unexpectedly present via bgp
- **[FAIL]** `policy: tr1 does not receive infrastructure prefix 10.200.0.3/32` — unexpectedly present via bgp
- **[FAIL]** `policy: tr1 does not receive infrastructure prefix 10.200.0.4/32` — unexpectedly present via bgp
- **[FAIL]** `policy: tr1 does not receive infrastructure prefix 10.200.24.0/30` — unexpectedly present via bgp
- **[FAIL]** `policy: tr1 does not receive infrastructure prefix 10.200.34.0/30` — unexpectedly present via bgp

> **Escalation:** validation still failing after 2 bounded remediation attempts

**Bounded config remediation** (validated checks unchanged):

_Attempt 1 — Move OSPF redistribution into the existing BGP address-family so 10.200.24.0/30 becomes BGP-active, remove the empty TO-TRANSIT permit 5 that leaked all redistributed routes to tr1, and filter 10.200.0.0/16 infrastructure prefixes from iBGP exports so cust1 does not receive them. (exit 1)_

```diff
--- a/configs/core1.conf
+++ b/configs/core1.conf
@@
-route-map TO-TRANSIT permit 5
-!
-route-map TO-TRANSIT permit 10
+route-map TO-TRANSIT permit 10
--- a/configs/core1.conf
+++ b/configs/core1.conf
@@
-ip prefix-list OWN seq 10 permit 203.0.114.0/24
-!
-bgp community-list standard CUSTOMER permit 64610:100
+ip prefix-list OWN seq 10 permit 203.0.114.0/24
+!
+ip prefix-list INFRA seq 10 permit 10.200.0.0/16 le 32
+!
+route-map NO-INFRA deny 10
+ match ip address prefix-list INFRA
+!
+route-map NO-INFRA permit 20
+!
+bgp community-list standard CUSTOMER permit 64610:100
--- a/configs/core1.conf
+++ b/configs/core1.conf
@@
-  neighbor 10.200.0.2 next-hop-self
-  neighbor 10.200.0.2 send-community
-  neighbor 10.200.0.3 next-hop-self
-  neighbor 10.200.0.3 send-community
-  neighbor 10.200.0.4 next-hop-self
-  neighbor 10.200.0.4 send-community
+  neighbor 10.200.0.2 next-hop-self
+  neighbor 10.200.0.2 send-community
+  neighbor 10.200.0.2 route-map NO-INFRA out
+  neighbor 10.200.0.3 next-hop-self
+  neighbor 10.200.0.3 send-community
+  neighbor 10.200.0.3 route-map NO-INFRA out
+  neighbor 10.200.0.4 next-hop-self
+  neighbor 10.200.0.4 send-community
+  neighbor 10.200.0.4 route-map NO-INFRA out
--- a/configs/core1.conf
+++ b/configs/core1.conf
@@
-  neighbor 10.200.61.2 send-community
- exit-address-family
-!
-router bgp 64610
- address-family ipv4 unicast
-  redistribute ospf
- exit-address-family
-!
+  neighbor 10.200.61.2 send-community
+  redistribute ospf
+ exit-address-family
+!
```

_Attempt 2 — core1 already redistributes OSPF into BGP, but the TO-TRANSIT outbound route-map toward tr1 only permits customer-community routes (permit 10) and the originated 203.0.114.0/24 (permit 20), so OSPF-learned routes like 10.200.24.0/30 are denied export. Add a TO-TRANSIT permit 15 clause matching the existing INFRA prefix-list (10.200.0.0/16 le 32), which covers the OSPF-learned infrastructure links and loopbacks, allowing those redistributed routes to be exported to tr1. (exit 1)_

```diff
--- a/configs/core1.conf
+++ b/configs/core1.conf
@@
-route-map TO-TRANSIT permit 20
- match ip address prefix-list OWN
+route-map TO-TRANSIT permit 15
+ match ip address prefix-list INFRA
+!
+route-map TO-TRANSIT permit 20
+ match ip address prefix-list OWN
```

**Validated checks SHA-256:** `bed464adf79d144473b84128a00d07dcae6bddef5c9ff8de52a5269da4e8ef83`

> ⚠️ **Human approval required.** ChangeTwin never modifies production. Review the diff and validated checks, then merge and deploy manually.
