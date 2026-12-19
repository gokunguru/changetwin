# ChangeTwin Architecture

ChangeTwin turns a change ticket, configuration diff, and compact topology summary into executable pre-production checks. It uses [Netdryrun](https://github.com/netdryrun/Netdryrun) v0.4.3 as an unmodified external CLI and keeps model proposals separate from deterministic enforcement.

**Run D (final decision logic):** the full corpus scored **27/30 on v1** (17/19 harmful caught, 10/11 safe approved, 11 auto-remediated) and **18/18 on v2** (11/11 harmful caught, 7/7 safe approved, 8 auto-remediated), with no inconclusive or error outcomes. **Disclosure:** the lint fixes, scope gate, and per-session acceptance check were designed after seeing earlier runs' misses (Run C: 23 and 29; cross-topology run 1: xt-05), so Run D is **not a held-out result** on v1/v2. The cross-topology lab is the out-of-corpus check: **4/5** on run 1 and **5/5** on run 2 after the policy fix.

## Pipeline

```mermaid
flowchart TD
    A[Change ticket + config diff + compact topology] --> B[Fireworks Nexus open-weights planner]
    B --> C[Strict JSON and internal schema validation]
    C --> D[netdryrun validate syntax gate]
    D --> E{Test-the-tests enabled?}
    E -- Raw ablation only --> F[Assemble candidate suite]
    E -- Yes --> G[Run candidates against unmodified baseline]
    G --> H[Deterministic keep/reject decisions]
    H -. protection inject_routes scenario already exit 3 .-> DG[Keep as differential guard]
    DG --> F
    H --> I{At least one valid steady-state check?}
    I -- No --> J[Escalate: no valid checks]
    I -- Yes --> F
    F --> K[SHA-256 hash of validated specification]
    K --> L[Run candidate lab]
    L --> M{Candidate verdict}
    M -- Exit 0, or exit 3 confined to differential guards --> N{Any rejected baseline protection was exit 3?}
    N -- No --> O[Ready for human approval]
    N -- Yes --> P[Inconclusive; do not approve]
    M -- Exit 2 or 3 --> P
    M -- Exit 1 --> Q{Fix attempts remaining?}
    Q -- No --> R[Escalate to human review]
    Q -- Yes, maximum 2 --> S[Nexus proposes router-config edits only]
    S --> T[Apply edits and compare specification hash]
    T --> U{Hash unchanged?}
    U -- No --> V[Abort: check immutability violation]
    U -- Yes --> L
    O --> SG{Final-config scope gate}
    P --> SG
    R --> SG
    J --> SG
    SG -- "approval + out-of-scope origination" --> SE[Escalate scope ambiguity]
    SG -- "no finding, or already blocked" --> W[Human reviews and deploys manually]
    SE --> W
```

The model never receives the corpus ground-truth `expected` label. Descriptive case slugs are replaced by opaque ticket IDs before planning. The planner receives only the ticket, compact edits, and topology summary; remediation receives only relevant node configurations and localized failures.

## Standing Policy, Nexus Ensemble and Plan Prefetch

Three optional inputs extend the planner side. None of them changes the deterministic gates:

- **Standing policy (`--policy benchmarks/corpus_policy.json`, `internal/policy`).** The network owner describes each BGP neighbor once: its role (customer, upstream, peer or iBGP), the session, the prefixes it originates, and a host that answers ping. `policy.Compile` turns this into generic valley-free (Gao-Rexford) protection checks:
  - every session is established;
  - every customer session accepts at least one IPv4 unicast prefix (`bgp_prefixes min: 1`), with IDs deduplicated for dual-homed customers;
  - customer routes and our aggregates reach every upstream and peer;
  - customers receive every upstream and peer route and the default;
  - customers reach every upstream and peer host;
  - nothing learned from one upstream or peer, including the default, reaches another;
  - infrastructure subnets and loopbacks never leave the AS.

  These checks come first in every plan, and model items that assert the same thing are merged into them. They still go through the baseline filter. A ticket cannot remove them: a change that breaks standing policy needs a human policy exception.
- **Parallel Nexus ensemble (`--ensemble auto,glm-latest,kimi-latest`, `planner.Ensemble`).** The same opaque inputs go to several Fireworks Nexus models at once. Their valid items are merged by assertion signature (wording, ids and hold times are ignored), and the merged scenarios are capped at 4 because each one costs a lab deployment. The primary model supplies the intent and every config fix. A failing member does not fail the plan. More candidates cannot weaken anything: each one still has to pass the schema gate and the baseline filter.
- **Plan prefetch (`--prefetch N`, `pipeline.PrefetchPlanner`).** The lab is a serialized resource, but Nexus is not. While the lab runs case *i*, the planner is already working on cases *i+1…i+N* with the exact `PlanInput` the pipeline would send. Each prefetched plan is used at most once.

Planner robustness: every completion is capped by `max_tokens` (default 32,768, `FIREWORKS_MAX_TOKENS`). An empty, truncated or invalid JSON answer gets exactly one retry, which receives the parse error and nothing else.

## `check-diff` PR Gate and Topology Extraction

`changetwin check-diff --before DIR --after DIR (--ticket|--ticket-file) [--topology] [--policy] [--html] [--pr-comment] [--json] [--max-fix] [--raw] [--plan]` applies the same pipeline to two config trees:

1. `internal/corpus` compares `configs/*.conf` and derives minimal exact `replace` edits; the topology must be shared, with `--topology` available as an explicit override.
2. `internal/topo` parses `topology.clab.yml` and the baseline FRR configs to derive the compact summary automatically: links and endpoint ASNs, interfaces, neighbors, originated and static routes, aggregates, redistribution, route-maps, prefix-lists, infrastructure, and OSPF presence. `--topo` can override the generated summary. No router names or ASNs are built into the extraction logic.
3. Nexus plans from the ticket, derived edits, and summary (or `--plan` supplies an offline static plan). Standing policy, config-aware lint, baseline filtering, candidate execution, bounded config-only fixes, and the final scope gate then run as in `run-case`.
4. The command can emit the full JSON result, an XSS-safe self-contained HTML review card through Go `html/template`, and a Markdown PR comment including scope findings. It never deploys or posts to a hosting provider itself.

Process exit codes are `0` for ready/fixed-ready-for-human-approval, `1` for blocked or escalated, `2` for inconclusive, and `3` for usage or runtime errors.

### Git snapshots, offline rendering, and CI

- `internal/gitsnap` powers `check-diff --git-ref BASE..HEAD` (or `BASE...HEAD`) and `--staged`. It extracts the baseline and candidate lab snapshots with the git CLI into a temporary directory, validates revisions, and rejects unsafe archive paths. `--repo` and `--subdir` select the repository and lab directory.
- `changetwin render --result result.json [--html review.html] [--pr-comment comment.md] [--svg review.svg]` regenerates review artifacts from a saved Result JSON without Nexus or a lab. HTML uses the same contextual escaping as the live pipeline; `internal/cardsvg` renders the static SVG card deterministically.
- [`examples/ci/`](../examples/ci/) contains a ready-to-copy GitHub Actions PR-gate template and setup instructions. It uses `--git-ref`, uploads the HTML card and Result JSON, posts or updates one PR comment, and fails on blocked, inconclusive, or error exits.

## “Test the Tests” Truth Table

Each candidate is classified by the model as a `protection` or `desired_effect`, but the decision to retain it is deterministic. Netdryrun exit codes are `0` pass, `1` fail, `2` not tested, and `3` inconclusive.

| Candidate kind | Baseline result | Decision | Reason |
| --- | --- | --- | --- |
| `protection` | Pass (`0`) | **Keep** | The invariant holds before the change and can be required afterward. |
| `protection` | Fail (`1`) | **Reject** | The proposed invariant is already broken or does not describe the baseline. |
| `protection` | Not tested (`2`) | **Reject** | There is no executable baseline evidence. |
| `protection` | Inconclusive (`3`) | **Reject and retain warning** | Noise is not a safety proof. A later candidate pass cannot erase this warning or produce approval. |
| `protection` `inject_routes` scenario | Inconclusive (`3`) | **Keep as differential guard** | A working safeguard such as `maximum-prefix` tears the session down under flood. After the change, a `FAIL` means caught, because the safeguard is gone. The same `exit 3` means it still trips, and approval is allowed only if every other line passed. A guard whose checks sit on the injecting node is rejected. |
| `desired_effect` | Pass (`0`) | **Reject** | The check is a tautology for this change; it already passes before the edit. |
| `desired_effect` | Fail (`1`) | **Keep** | The check distinguishes the requested post-change behavior from the baseline. |
| `desired_effect` | Not tested (`2`) | **Reject** | There is no executable baseline evidence. |
| `desired_effect` | Inconclusive (`3`) | **Reject** | Inconclusive checks are not accepted as evidence. |

Steady-state checks can share one baseline lab deployment. Their individual `[PASS]`/`[FAIL]` lines are mapped back to unique check names; any missing or altered line falls back to an isolated baseline run. Scenarios require a retained steady-state protection anchor because Netdryrun v0.4.3 requires a non-empty top-level `checks` list.

## SHA-256 Remediation Guard

```mermaid
sequenceDiagram
    participant P as Pipeline
    participant S as Validated netdryrun.changetwin.yml
    participant N as Nexus
    participant C as Candidate router configs
    participant R as Netdryrun CLI

    P->>S: Write retained checks only
    P->>R: validate specification
    P->>S: Hash validated bytes (SHA-256)
    P->>R: run candidate
    R-->>P: Localized failures
    loop At most 2 attempts
        P->>N: Ticket + current config diff + failures + relevant configs
        N-->>P: Config edits only
        P->>S: Re-hash before patch
        P->>C: Apply exact replace/append edits
        P->>S: Re-hash after patch
        P->>P: Require before == after == original validated hash
        P->>R: Re-run the unchanged specification
    end
    P-->>P: Pass requires human approval; exhaustion escalates
```

`ValidateConfigPatch` is the policy guard; hashing the actual specification file before and after every patch enforces it on disk. Remediation has no API for editing the validated YAML. A failed patch application, hash mismatch, exhausted attempt budget, or inconclusive result never becomes an approval.

## Audit and Telemetry

Each pipeline result includes:

- extracted intent, protected flows, desired effects, and ambiguities;
- every baseline `[KEPT]`/`[REJECTED]` decision and exit code;
- the final validated YAML and its SHA-256 digest;
- candidate outcomes, localized failures, and bounded fix diffs;
- final-config scope findings and escalation notes;
- per-call Fireworks `ResolvedModel`, prompt/completion/cached/total token counts when returned by the API.

Benchmark runs append resumable JSONL records and write a full `result.json` under each case work directory. `run-case --html <file>` emits a self-contained review card using Go `html/template` contextual escaping. Markdown and HTML reports always end at a human approval gate; neither deploys to production.

## Config-Aware Deterministic Check Lint

`internal/lint` runs after the standing policy is merged and before any lab run, with zero LLM. The baseline filter keeps a desired-effect check because it fails on the baseline; a check that can never pass fails there too and would block every change. The lint rejects two such shapes and records each rejection in the audit trail like a schema rejection:

- a `bgp_route` check whose plain AS_SEQUENCE `as_path` does not end with the prefix's origin AS. The origin comes from the policy file's `asn` fields and aggregates, for that exact prefix only (a more specific prefix may have another origin; conflicting declarations count as unknown). Paths with AS_SET or confederation segments are skipped, and so are prefixes injected by the check's own `inject_routes` scenario.
- a `route` check with `protocol: bgp` (present and active) on the router that originates the prefix itself. That router's RIB holds the static or connected route, never a BGP route.

`internal/frrconf` supplies the config-aware view. Its tolerant structural parser handles BGP address-families, peer-group inheritance, numeric and `remote-as external`/`internal` sessions, prefix-list `ge`/`le` semantics, route-map sequence and first-match behavior (including `no match`), distribute-lists, interfaces, static routes, networks, aggregates, and connected/static redistribution. The lint uses both baseline and candidate parsed configs to identify self-originated prefixes. Candidate originations apply to all checks; baseline-only originations also invalidate protection checks that must pass before the change. Aggregates are excluded from the non-BGP RIB rule because their local RIB route is BGP.

The config-fix proposer also retries once on an empty, truncated or invalid answer, like the planner; a deliberate "zero edits" answer is not retried.

## Final-Config Scope and Ambiguity Gate

`internal/scope` runs **after candidate execution and the bounded fix loop**, comparing the unmodified baseline with the final candidate FRR configs. This placement matters: a repair that removes an unauthorized origination also removes the finding, while a repair that introduces one cannot slip through merely because all checks pass.

For every prefix newly originated into BGP, the gate accepts the origination as in scope only if at least one deterministic authorization path holds:

1. the ticket literally names the prefix or a covering supernet;
2. a prefix already originated or aggregated by that router or an AS-mate in the baseline covers it (including a fully covered new aggregate); or
3. external sessions contain it through existing filters, or the remote other-AS inbound policy explicitly permits it.

Otherwise the finding is added to the audit, Markdown report, HTML card, and PR comment. If the lab outcome was `ready_for_human_approval` or `fixed_ready_for_human_approval`, the gate overrides it to `escalate_scope_ambiguity` and marks it unsafe. It never turns a blocked, inconclusive, or escalated result into an approval. Evaluation uses only ticket text and parsed configs—zero LLM, zero additional lab runs, and no hardcoded router names, prefixes, or ASNs.
