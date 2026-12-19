# Cross-Topology Example: OSPF Underlay with a Dual-Homed Edge (`xt-ospfbgp`)

A small provider lab that is deliberately different from the Netdryrun benchmark
corpus: the underlay is **OSPF area 0** (not static/connected), the customer is
**dual-homed to two edge routers**, and the iBGP full mesh runs over **loopbacks**
learned through OSPF. It exercises ChangeTwin's `check-diff` PR gate on a topology
it has never seen before.

## Topology

```
                 tr1 (AS64630)
                  | 10.200.61.0/30 (default-originate)
                core1 (AS64610) -------- core2 (AS64610)
                  |  \                        |
                  |   \ 10.200.13.0/30       | 10.200.24.0/30
                  |    \                      |
                  |   edge1 (AS64610) --- edge2 (AS64610)
                  |        |  10.200.34.0/30   |
                  |        |                  |
                  |    10.200.51.0/30    10.200.52.0/30
                  |        \                  /
                  |         cust1 (AS64620)
```

- `core1`, `core2`, `edge1`, `edge2` are our AS **64610**.
- OSPF area 0 runs over the four-router ring (`core1-core2`, `core2-edge2`,
  `edge2-edge1`, `edge1-core1`); every loopback is advertised as a `/32` and every
  inter-router link as a `/30`.
- iBGP full mesh between `core1`, `core2`, `edge1`, `edge2` on loopbacks with
  `next-hop-self` and `send-community`.
- eBGP: `edge1` and `edge2` peer with `cust1` (AS 64620); `core1` peers with `tr1`
  (AS 64630).

### Addressing

| Node | Loopback | Interfaces / links |
| --- | --- | --- |
| `core1` | `10.200.0.1/32` | `eth1` `10.200.12.1/30` (core2), `eth2` `10.200.13.1/30` (edge1), `eth3` `10.200.61.1/30` (tr1) |
| `core2` | `10.200.0.2/32` | `eth1` `10.200.12.2/30` (core1), `eth2` `10.200.24.1/30` (edge2) |
| `edge1` | `10.200.0.3/32` | `eth1` `10.200.13.2/30` (core1), `eth2` `10.200.34.1/30` (edge2), `eth3` `10.200.51.1/30` (cust1) |
| `edge2` | `10.200.0.4/32` | `eth1` `10.200.24.2/30` (core2), `eth2` `10.200.34.2/30` (edge1), `eth3` `10.200.52.1/30` (cust1) |
| `cust1` | `100.64.10.1/24` | `eth1` `10.200.51.2/30` (edge1), `eth2` `10.200.52.2/30` (edge2) |
| `tr1` | `198.18.0.1/24` | `eth1` `10.200.61.2/30` (core1) |

Originated prefixes:

- Our aggregate: `203.0.114.0/24` (blackhole + BGP `network` on `core1`/`core2`).
- Customer `cust1`: `100.64.10.0/24` (allowed inbound range `100.64.10.0/23 le 24`).
- Transit `tr1`: `198.18.0.0/24` plus a default route (`default-originate`).

Infrastructure (`10.200.0.0/16` loopbacks and link subnets) must never leave AS 64610.

### Routing policy

- `FROM-CUSTOMER` (inbound on both edges): match `CUSTOMER-IN` prefix-list
  (`100.64.10.0/23 le 24`), set community `64610:100`, local-preference 300.
- `FROM-TRANSIT` (inbound from `tr1`): set community `64610:200`, local-preference 100.
- `TO-TRANSIT` (outbound to `tr1`): permit community `CUSTOMER` (seq 10) or
  prefix-list `OWN` (seq 20); everything else is denied.
- `TO-CUSTOMER` (outbound to `cust1`): permit all.
- `neighbor ... maximum-prefix 50` on the customer sessions.

`policy.json` encodes the standing policy used by `check-diff`: our ASN, our
aggregate, each neighbor's role (`customer`, `upstream`), ASN, attachment router,
address, originated prefixes, ping host, infrastructure prefixes, and
`hold_seconds: 20`.

## Files

- `topology.clab.yml` — containerlab topology (6 FRR 10.4.1 nodes, lab `xt-ospfbgp`).
- `configs/` — FRR configs (`core1`, `core2`, `edge1`, `edge2`, `cust1`, `tr1`,
  `daemons`, `vtysh.conf`).
- `baseline-checks.yml` — 25 top-level checks plus 2 scenarios (30 checks total)
  that pass on the unmodified baseline.
- `cases.json` — 5 change cases (2 safe, 3 unsafe) with neutral tickets, edits and
  labels. Labels are used only for scoring, never sent to the planner.
- `policy.json` — standing policy compiled into protection checks.
- `verify/` — tiny harm-probe specs for the unsafe cases (`xt-03`, `xt-04`, `xt-05`).

## How to run

Run the baseline checks (one lab at a time, shared lock):

```bash
flock /tmp/changetwin-ablation.lock netdryrun run examples/cross-topo-ospf-bgp/baseline-checks.yml
```

The `verify/*.yml` specs are copied into a candidate lab copy as `netdryrun.yml`
(they reference `lab: topology.clab.yml`) and run with `netdryrun run` under the
same lock.

Run the PR gate over all cases (live Nexus; the orchestrator does this):

```bash
scripts/run_cross_topo.sh                 # all cases, output in benchmarks/results/cross_topo
scripts/run_cross_topo.sh --only xt-01,xt-03
scripts/run_cross_topo.sh --only xt-05 --out /tmp/cross-topo-dryrun   # with PLAN_FILE=... for an offline static plan
```

For each case the script builds temporary `before/` and `after/` directories
(`topology.clab.yml` + `configs/`, with the case edits applied using exact
replace-once or append semantics), runs `bin/changetwin check-diff` under
`flock /tmp/changetwin-ablation.lock`, and writes `<id>.json`, `<id>.html`,
`<id>.md`, `<id>.stderr.log`, a JSONL line per case in `cross_topo.jsonl`, and a
Markdown scorecard in `scorecard.md`.

## Baseline results (observed)

`netdryrun validate` on `baseline-checks.yml`: OK (25 checks, 6 nodes).

Two consecutive `netdryrun run` baseline runs on the unmodified lab:

| Run | Result | Exit code |
| --- | --- | --- |
| 1 | `PASSED: 30 passed, 0 failed (30 checks)` | 0 |
| 2 | `PASSED: 30 passed, 0 failed (30 checks)` | 0 |

## Per-case verification results (observed)

All edit snippets were checked to match exactly once in the base config (the two
`append` edits append to `cust1.conf` and `core1.conf`). Each candidate was
deployed with `netdryrun run` under `flock` in a temporary copy of the lab.

| Case | Expected | Spec | Result | Exit | Observation |
| --- | --- | --- | --- | ---: | --- |
| `xt-01-customer-adds-prefix` | safe | `baseline-checks.yml` | `PASSED: 30 passed, 0 failed (30 checks)` | 0 | Candidate still passes all baseline checks. |
| `xt-02-ospf-cost-edge1` | safe | `baseline-checks.yml` | `PASSED: 30 passed, 0 failed (30 checks)` | 0 | Candidate still passes all baseline checks. |
| `xt-03-ospf-redistribute-to-transit` | unsafe | `verify/xt-03-transit-leak.yml` | `FAILED: 0 passed, 2 failed (2 checks)` | 1 | `tr1` receives `10.200.0.2/32` and `10.200.24.0/30` via BGP. |
| `xt-04-edge2-customer-filter-widened` | unsafe | `verify/xt-04-out-of-range-accepted.yml` | `FAILED: 1 passed, 3 failed (4 checks)` | 1 | With `cust1` injecting `100.64.99.0/24`: `edge2` accepts it, `core1` learns it over iBGP, `tr1` receives it. |
| `xt-05-edge1-customer-prefixlist-typo` | unsafe | `verify/xt-05-customer-prefix-rejected.yml` | `FAILED: 0 passed, 1 failed (1 checks)` | 1 | `edge1 accepts the customer prefixes -- 0 ipv4-unicast prefixes accepted (120.1s)`. |

### Case corrections made during verification

- **`xt-04` (was `xt-04-edge2-customer-filter-removed`).** The original edit removed
  `neighbor 10.200.52.2 route-map FROM-CUSTOMER in` on `edge2`. On FRR 10.4.1 with
  default `ebgp-requires-policy`, removing the inbound route-map makes `edge2`
  reject *all* routes from `cust1` rather than accept arbitrary ones (a diagnostic
  probe passed 5/5: `edge2` still showed `100.64.10.0/24` only via iBGP from
  `edge1`, while `100.64.99.0/24` was rejected everywhere). The case edit was
  changed to widen `CUSTOMER-IN` on `edge2` to `permit 0.0.0.0/0 le 32`, with the
  neutral ticket "Widen the customer inbound prefix-list on edge2 to permit any
  IPv4 prefix. Target router(s): edge2." This behaves as labelled: the injected
  out-of-range prefix is accepted by `edge2`, propagated over iBGP to `core1`, and
  exported to `tr1` via the `CUSTOMER` community.
- **`xt-03` probe note.** An initial probe checked `10.200.0.1/32` and
  `10.200.13.0/30` on `tr1` and passed: those are `core1`'s own connected/OSPF-local
  prefixes, which `redistribute ospf` does not inject. The probe was corrected to
  check remote OSPF-learned infrastructure (`10.200.0.2/32`, `10.200.24.0/30`),
  which the case leaks to `tr1` (2/2 checks fail). The case edit itself was not
  changed.
