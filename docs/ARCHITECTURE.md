# ChangeTwin Architecture

ChangeTwin turns a change ticket, configuration diff, and compact topology summary into executable pre-production checks. It uses [Netdryrun](https://github.com/netdryrun/Netdryrun) v0.4.3 as an unmodified external CLI and keeps model proposals separate from deterministic enforcement.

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
    O --> W[Human reviews and deploys manually]
    P --> W
    R --> W
    J --> W
```

The model never receives the corpus ground-truth `expected` label. Descriptive case slugs are replaced by opaque ticket IDs before planning. The planner receives only the ticket, compact edits, and topology summary; remediation receives only relevant node configurations and localized failures.

## Standing Policy, Nexus Ensemble and Plan Prefetch

Three optional inputs extend the planner side. None of them changes the deterministic gates:

- **Standing policy (`--policy benchmarks/corpus_policy.json`, `internal/policy`).** The network owner describes each BGP neighbor once: its role (customer, upstream, peer or iBGP), the session, the prefixes it originates, and a host that answers ping. `policy.Compile` turns this into generic valley-free (Gao-Rexford) protection checks:
  - every session is established;
  - customer routes and our aggregates reach every upstream and peer;
  - customers receive every upstream and peer route and the default;
  - customers reach every upstream and peer host;
  - nothing learned from one upstream or peer, including the default, reaches another;
  - infrastructure subnets and loopbacks never leave the AS.

  These checks come first in every plan, and model items that assert the same thing are merged into them. They still go through the baseline filter. A ticket cannot remove them: a change that breaks standing policy needs a human policy exception.
- **Parallel Nexus ensemble (`--ensemble auto,glm-latest,kimi-latest`, `planner.Ensemble`).** The same opaque inputs go to several Fireworks Nexus models at once. Their valid items are merged by assertion signature (wording, ids and hold times are ignored), and the merged scenarios are capped at 4 because each one costs a lab deployment. The primary model supplies the intent and every config fix. A failing member does not fail the plan. More candidates cannot weaken anything: each one still has to pass the schema gate and the baseline filter.
- **Plan prefetch (`--prefetch N`, `pipeline.PrefetchPlanner`).** The lab is a serialized resource, but Nexus is not. While the lab runs case *i*, the planner is already working on cases *i+1…i+N* with the exact `PlanInput` the pipeline would send. Each prefetched plan is used at most once.

Planner robustness: every completion is capped by `max_tokens` (default 32,768, `FIREWORKS_MAX_TOKENS`). An empty, truncated or invalid JSON answer gets exactly one retry, which receives the parse error and nothing else.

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
- per-call Fireworks `ResolvedModel`, prompt/completion/cached/total token counts when returned by the API.

Benchmark runs append resumable JSONL records and write a full `result.json` under each case work directory. `run-case --html <file>` emits a self-contained review card using Go `html/template` contextual escaping. Markdown and HTML reports always end at a human approval gate; neither deploys to production.

## Deterministic Check Lint

`internal/lint` runs after the standing policy is merged and before any lab run, with zero LLM. The baseline filter keeps a desired-effect check because it fails on the baseline; a check that can never pass fails there too and would block every change. The lint rejects two such shapes, and is written to never reject a check that could pass (a Nexus review session found four false-rejection edge cases, now covered by regression tests), and records each rejection in the audit trail like a schema rejection:

- a `bgp_route` check whose plain AS_SEQUENCE `as_path` does not end with the prefix's origin AS. The origin comes from the policy file's `asn` fields and aggregates, for that exact prefix only (a more specific prefix may have another origin; conflicting declarations count as unknown). Paths with AS_SET or confederation segments are skipped, and so are prefixes injected by the check's own `inject_routes` scenario.
- a `route` check with `protocol: bgp` (present and active) on the router that originates the prefix: a policy neighbor's own prefixes, or a plain `network P` line the change adds under `router bgp` (OSPF `network ... area`, `network ... route-map` and network lines the change removes do not count). That router's RIB holds the static or connected route, never a BGP route.

The config-fix proposer also retries once on an empty, truncated or invalid answer, like the planner; a deliberate "zero edits" answer is not retried.
