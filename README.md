# ChangeTwin

[![CI](https://github.com/gokunguru/changetwin/actions/workflows/ci.yml/badge.svg)](https://github.com/gokunguru/changetwin/actions/workflows/ci.yml) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**ChangeTwin** translates a network change ticket, configuration diff, and compact topology summary into executable pre-production validation checks, filters weak or noisy checks deterministically against the pre-change baseline (*"test the tests"*), and executes the surviving suite inside a disposable FRR/containerlab lab via [Netdryrun](https://github.com/netdryrun/Netdryrun).

> *Netdryrun checks what you ask it to check. ChangeTwin writes, from the ticket and diff, what to ask—and proves every check tests something real before trusting it.*

Built from scratch in Go for the **Fireworks Ultra-fast Buildathon** (Dec 14–20, 2026 · Indie Track · Nexus Open-Weights).

**Submission:** see [docs/SUBMISSION_CHECKLIST.md](docs/SUBMISSION_CHECKLIST.md) for the pre-send checklist and [scripts/video_walkthrough.sh](scripts/video_walkthrough.sh) for the reproducible 4-part video walkthrough.

![ChangeTwin review card for cross-topology xt-05: auto-remediated, ready for review](docs/assets/review-remediated.svg)

*Review card rendered offline from the saved Result JSON of the cross-topology xt-05 `check-diff` run: [SVG](docs/assets/review-remediated.svg) · [HTML](docs/examples/cross-topo-xt05-review.html) · [PR comment](docs/examples/cross-topo-xt05-pr-comment.md).*

---

## What's New

- **Config-aware validation:** the FRR parser now understands address-families, peer-groups, prefix-list `ge`/`le`, route-maps (including `no match`), `remote-as external`, and distribute-lists. A deterministic final-config scope gate escalates unauthorized new BGP origination instead of approving it.
- **Targeted live follow-up:** the Lot 1 subset scored **8/9**; only safe case 03 was blocked under ticket ambiguity. Cases 18 and 23 were caught and repaired, while 06 and 29 were approved.
- **Cross-topology PR gate:** on a new six-router OSPF + iBGP lab, `check-diff` improved from **4/5 to 5/5** after adding generic per-customer-session acceptance checks. The second run followed a policy change informed by the first; both records are retained.
- **Review artifacts:** see the caught/fixed cross-topology cases [xt-03](docs/examples/cross-topo-xt03-pr-comment.md), [xt-04](docs/examples/cross-topo-xt04-pr-comment.md), and [xt-05](docs/examples/cross-topo-xt05-pr-comment.md).

- **Run D, full corpus on the final decision logic:** v1 scored **27/30 (90.0%)**, catching **17/19 harmful** changes and approving **10/11 safe** changes, with **11 auto-remediated**; v2 scored **18/18**, catching **11/11 harmful** and approving **7/7 safe**, with **8 auto-remediated**. Run D used **88 Nexus calls and 859,107 tokens**, with **0 inconclusive/error outcomes** and no HTTP 429/402 responses.

**Run D disclosure:** the lint fixes, scope gate, and per-session acceptance check were designed after seeing earlier runs' misses (Run C: 23 and 29; cross-topology run 1: xt-05). Run D is therefore **not a held-out result** on v1/v2. The cross-topology lab is the out-of-corpus check: **4/5** on run 1 and **5/5** on run 2 after the policy fix.

## Benchmark Results (live Fireworks Nexus, Dec 17–19 2026)

ChangeTwin used frozen, neutral tickets with no labels and no case slugs, in real containerlab + FRR 10.4.1 labs with Netdryrun v0.4.3. The raw records are in [`benchmarks/results/`](benchmarks/results/): `final/` (LLM-only), `policy/` (Run A), `ensemble/` (Run B), `policy_lint/` (Run C), `policy_lint_variance2/` (Run C variance), `run_d/` (Run D), `lot1_live/`, and `cross_topo_run1/` / `cross_topo_run2/`. Methodology, miss analyses, variance runs, and fairness disclosures are in [`docs/BENCHMARK_ANALYSIS.md`](docs/BENCHMARK_ANALYSIS.md).

| Corpus | Strategy | Correct | Harmful caught | Safe approved | Auto-remediated | Tokens |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| v1 (30) | LLM-only (`final/`) | 23/30 | 13/19 | 10/11 | 11 | 424,008 |
| v1 (30) | Run A: policy | 26/30 | 17/19 | 9/11 | 11 | 477,480 |
| v1 (30) | Run B: ensemble | 25/30 | 17/19 | 8/11 | 9 | 1,015,984 |
| v1 (30) | Run C: policy + lint | 25/30 | 16/19 | 9/11 | 11 | 722,197 |
| v1 (30) | **Run D: final decision logic** | **27/30** | **17/19** | **10/11** | **11** | **578,248** |
| v2 (all 18) | LLM-only (`final/`) | 16/18 | 9/11 | 7/7 | 7 | 260,828 |
| v2 (all 18) | Run A: policy | 18/18 | 11/11 | 7/7 | 9 | 344,686 |
| v2 (all 18) | Run B: ensemble | 18/18 | 11/11 | 7/7 | 5 | 640,125 |
| v2 (all 18) | Run C: policy + lint | 18/18 | 11/11 | 7/7 | 9 | 310,483 |
| v2 (all 18) | **Run D: final decision logic** | **18/18** | **11/11** | **7/7** | **8** | **280,859** |

**Run D disclosure:** the lint fixes, scope gate, and per-session acceptance check were designed after seeing earlier runs' misses (Run C: 23 and 29; cross-topology run 1: xt-05). Run D is therefore **not a held-out result** on v1/v2. The cross-topology lab is the out-of-corpus check: **4/5** on run 1 and **5/5** on run 2 after the policy fix.

For reference, Netdryrun's hand-written static intent scored **24/30 on v1** and **9/17 on the deterministic v2 subset**. Run D's remaining v1 misses are **12** (labeled unsafe in v1 but verified as an FRR 10.4.1 no-op by the corpus maintainers), **21** (latent and not dynamically catchable in v1: `CUSTOMER-IN ... le 24` lets at most 4 flood prefixes through), and safe **03** (an ambiguous ticket; the prepend applies only to `TO-PEER` sequence 10). The final-config scope gate caught v1 **23** and v2 **03** with `escalate_scope_ambiguity`.

Targeted follow-ups below are not full-corpus scores:

| Run | Cases | Correct | Nexus calls | Tokens |
| --- | --- | ---: | ---: | ---: |
| Run C variance pass on a second lab host | 6 selected v1 cases | 4/6 | 8 | 90,062 |
| Lot 1 live: config-aware lint + final scope gate | 9 selected v1 cases | 8/9 | 12 | 122,437 |
| Cross-topology run 1 | 5 cases (2 safe, 3 unsafe) | 4/5 | 10 | 211,558 |
| Cross-topology run 2, after per-session acceptance policy | 5 cases (2 safe, 3 unsafe) | 5/5 | 10 | 139,803 |

Across Runs A–D, the deterministic policy floor catches every harmful v2 change (11/11 including case 18). The policy is compiled from neighbor roles, not from the reference intent file; see the fairness disclosures in the analysis.

The bullets below describe the LLM-only run (Dec 17), which is the pure "checks written by the model" result.

- **The checks are generated, not hand-written.** ChangeTwin starts from the ticket and the diff alone. On v1 it comes within one case of a suite written by the maintainers, and on v2 it beats that suite by 6 cases.
- **Latent risks get a verdict instead of exit 3.**
  - v2 05, 06 and 11 are caught through `inject_routes` floods checked on downstream routers.
  - v2 12, a safe limit increase, is approved through a differential guard.
  - v1 30, an import filter that was removed, is caught. The static suite misses it.
- **The fix loop:**
  - It repaired 10 of 13 caught unsafe v1 changes and 7 of 9 v2 changes. The validated checks were never modified (SHA-256 lock).
  - Repaired changes still count as *caught* in the scores.
- **Honest misses:**
  - v1 12: a no-op on FRR 10.4.1, according to the Netdryrun maintainers.
  - v1 21: untestable under v1's import filter.
  - v1 14: the ticket itself asks for the shutdown.
  - v1 17, 19 and 24, plus v2 02 and 14.
  - One false block: v1 03.
- **Stable across runs:** in two extra independent passes over the 12 most sensitive cases, every verdict matched the final run. Pinning `deepseek-v4p1-flash-1214` instead of Nexus `auto` gave the same verdicts on the 5-case comparison subset.
- **Cost:** about 14k Nexus tokens per case, with a median of 4.5–6 min end to end, mostly spent deploying the lab.
- **Resumed cases:** 6 model-side errors in the first pass (token-cap runaways or empty output) were rerun once with `--resume`. The first-pass records are kept in `benchmarks/results/final/firstpass/`.

---

## Demo: case 30 caught and fixed (real `./scripts/demo.sh` output)

![ChangeTwin demo: case 06 approved, case 30 caught and fixed](docs/demo.svg)

*This is a real terminal recording of `./scripts/demo.sh` ([asciicast](docs/demo.cast)). The minutes spent deploying the containerlab labs are compressed.*

### PR-gate demo: `check-diff` on xt-05

![ChangeTwin check-diff PR gate on xt-05: typo caught, two bounded remediation attempts fail, change blocked](docs/demo-checkdiff.svg)

*Real terminal recording of `scripts/record_checkdiff_demo.sh` ([asciicast](docs/demo-checkdiff.cast)): a temporary git repo is built from `examples/cross-topo-ospf-bgp` with baseline and xt-05 commits, then `changetwin check-diff --git-ref HEAD~1..HEAD` plans 56 checks (55 kept by test-the-tests), catches the prefix-list typo on the first candidate run (exit 1), tries two config-only remediation attempts, and — because the validated checks still fail — blocks the change with `escalate_human_review` (exit 1). LLM planning varies run to run: in the committed [cross-topology run 2 record](docs/examples/cross-topo-xt05-pr-comment.md) the same case was auto-remediated to `fixed_ready_for_human_approval`; in this recorded pass it stayed blocked after the bounded two attempts, which is exactly the safe default.*

The ticket asks to switch peer1's inbound route-map on pe2. The diff actually installs a permit-all policy. ChangeTwin proves its guard on the baseline, catches the leak, and repairs the config without touching the validated checks:

```text
- **Outcome**: `fixed_ready_for_human_approval` (Safe: `true`)
- **Immutable validated checks SHA-256**: `d3dd5247945c4f8428c3027ef064468a0a8878abbbd2fcf05d71ec0b982e80c3`

## Baseline Test-the-Tests Audit
- [KEPT] `peer-session-up` (protection, baseline exit 0): protection invariant holds on pre-change baseline
- [KEPT] `peer-import-filter-guard` (protection, baseline exit 0): protection invariant holds on pre-change baseline

## Initial Candidate Lab Result (exit 1)
- **Failure**: `pe2 rejects 8.8.8.0/24 from peer1` -- unexpectedly present via bgp

## Bounded Config Remediation Loop
- Attempt 1 (Restore FROM-PEER inbound route-map toward peer1 (10.0.4.2) on pe2): exit 0 (passed 2, failed 0)
-   neighbor 10.0.4.2 route-map ALLOW-ALL in
+   neighbor 10.0.4.2 route-map FROM-PEER in
```

The self-contained HTML review cards are in [`docs/examples/`](docs/examples/). They cover case 06, an authorized customer prefix that is approved ([HTML](docs/examples/06-safe-review.html), [Markdown](docs/examples/06-safe-report.md)), and case 30, caught and fixed ([HTML](docs/examples/30-caught-and-fixed-review.html), [Markdown](docs/examples/30-caught-and-fixed-report.md)).

---

## How ChangeTwin Complements Netdryrun

In Netdryrun's own agent workflows (`examples/agent-demo`, `examples/agent-eval`, and `corpus/specs/intent.yml`), a human engineer writes and freezes `netdryrun.yml` up front, and the agent is forbidden from editing checks. ChangeTwin fills the missing upstream half:

- **Catches latent & hygiene risks** that static `intent.yml` specs miss (e.g., `redistribute connected` leaking `/30`s and loopbacks, third-party prefix hijacks, removed `maximum-prefix`, or removed peer inbound filters via `inject_routes` scenarios).
- **Eliminates false positives from approved growth** (e.g., an authorized customer `/24` addition where static `max: 2` prefix limits block valid changes).
- **Uses Netdryrun strictly as an unmodified external CLI dependency** (`pipx install netdryrun`, Apache-2.0).

---

## Architecture: Proposal vs. Deterministic Enforcement

```mermaid
flowchart TD
    A["Change ticket + config diff<br/>+ compact topology summary"] --> B["1. Check proposal (LLM)<br/>Fireworks Nexus, open-weights<br/>intent, checks, inject_routes / link_down scenarios"]
    B --> C{"2. Schema + syntax gate<br/>per-item JSON validation<br/>netdryrun validate, under 1 s"}
    C -- "invalid item" --> R1["Dropped + logged in audit"]
    C -- "valid items" --> D{"3. Test the tests (zero LLM)<br/>one batched run on the<br/>unmodified baseline lab"}
    D -- "protection ≠ PASS<br/>desired_effect ≠ FAIL" --> R2["Rejected + logged"]
    D -- "protection inject scenario<br/>already exit 3" --> G["Kept as differential guard"]
    D -- "kept checks<br/>(SHA-256 locked)" --> E["4. Candidate lab run<br/>netdryrun run"]
    G --> E
    E -- "all PASS" --> H["Ready for human approval"]
    E -- "FAIL" --> F["5. Bounded config-fix loop<br/>max 2 attempts, config only"]
    F -- "fixed: all checks PASS<br/>(check hash unchanged)" --> H2["Fixed: ready for human approval"]
    F -- "still failing" --> X["Escalate to a human engineer"]
```

---

## Standing Policy, Nexus Ensemble, Plan Prefetch and Check Lint

### Standing valley-free policy

`--policy benchmarks/corpus_policy.json` compiles protection checks from neighbor roles: established sessions, at least one accepted prefix on every customer session, export of our and customer prefixes to upstreams and peers, customer reachability including pings, no transit between external neighbors, and no default or infrastructure leaks. The current corpus policy compiles **35 standing checks**. Policy checks are always merged and cannot be dropped by the model. Model duplicates are deduplicated by assertion signature, keeping the longest hold, and every check is still filtered on the baseline. The LLM writes the change-specific checks; the policy is the deterministic floor.

### Nexus ensemble

`--ensemble auto,glm-latest,kimi-latest` plans with several Nexus models in parallel on identical opaque inputs. Valid items are merged by assertion signature, scenario names are kept unique, and merged scenarios are capped at 4. The primary model supplies the intent and all config fixes; one failing member does not fail the plan.

### Plan prefetch

`--prefetch N` lets Nexus plan the next N cases while the single serialized lab runs the current one. Every completion is capped by `max_tokens` (`FIREWORKS_MAX_TOKENS`, default 32768), and an empty, truncated, or invalid JSON answer gets one retry.

### Deterministic check lint

The baseline filter keeps a desired-effect check because it FAILS on the baseline, but a check that can never pass also fails there and would block every change. `internal/lint` rejects two such shapes before any lab run, with zero LLM: a `bgp_route` `as_path` that does not end with the prefix's origin AS (from the policy file), and a `protocol: bgp` route check on the router that originates the prefix itself (its RIB holds the static or connected route). The lint is now config-aware through `internal/frrconf`, deriving self-origination from baseline and candidate FRR configs rather than relying only on policy declarations and added `network` lines. Replayed on every check kept by the policy run, the original lint rejects exactly the checks behind the two v1 false blocks (03 and 06) and one redundant check of v1 25, which the standing policy still catches.

### Deterministic scope gate

After the bounded fix loop, `internal/scope` compares the baseline and **final candidate** FRR configs. A new BGP origination is in scope only when the ticket names the prefix or a covering supernet, baseline origination covers it, or other-AS inbound filters contain or explicitly authorize it. Otherwise an otherwise-approvable result becomes `escalate_scope_ambiguity`; the gate can never approve a change.

```bash
OUT_DIR=benchmarks/results/policy POLICY_FILE=benchmarks/corpus_policy.json PREFETCH=3 ./scripts/run_ablation.sh

OUT_DIR=benchmarks/results/ensemble POLICY_FILE=benchmarks/corpus_policy.json ENSEMBLE=auto,glm-latest,kimi-latest PREFETCH=3 SKIP_RAW=1 ./scripts/run_ablation.sh
```

---

## PR gate: `check-diff`

Run ChangeTwin on a real config change between two lab directories (each holds `topology.clab.yml` and `configs/*.conf`). The topology file must be identical on both sides; only router configs may change. ChangeTwin derives minimal unique config edits from the directories, extracts the compact topology summary from the topology file and FRR configs (or uses `--topo`), plans checks with Nexus (or `--plan <json>` offline), runs the baseline test-the-tests filter and Netdryrun, and emits a review card and a PR comment.

```bash
./bin/changetwin check-diff \
  --before path/to/before --after path/to/after \
  --ticket "Change ticket text" \           # or --ticket-file ticket.md
  --policy benchmarks/corpus_policy.json \  # optional standing policy
  --max-fix 2 --html review.html --pr-comment comment.md \
  --work /tmp/changetwin-check-diff-work
```

Options: `--topology <path>` (shared topology file), `--plan <offline plan json>` (zero-LLM), `--raw` (disable the baseline filter), `--json` (print the full Result JSON), `--topo <summary>` (override the derived topology summary).

### Git-native mode (CI / PR gate)

Instead of two directories, ChangeTwin can extract both lab snapshots directly from a git repository (using the `git` CLI, no extra dependencies):

```bash
./bin/changetwin check-diff \
  --git-ref origin/main...HEAD \            # or BASE..HEAD
  --repo . --subdir labs/site-a \           # lab dir with topology.clab.yml + configs/
  --ticket-file "$RUNNER_TEMP/pr-body.md" \
  --pr-comment pr-gate.md --html review-card.html --json > result.json
```

| Flag | Meaning |
| --- | --- |
| `--git-ref BASE..HEAD` | Diff `BASE` against `HEAD` (two-dot range). `BASE...HEAD` is also accepted and uses `merge-base(BASE, HEAD)` as the base, matching PR semantics. |
| `--staged` | Base is `HEAD`; head is the current git index (staged changes). |
| `--repo DIR` | Repository directory (default `.`). |
| `--subdir PATH` | Folder inside the repository holding `topology.clab.yml` and `configs/*.conf` (default: repository root). |

`--git-ref` and `--staged` are mutually exclusive with each other and with `--before`/`--after` (clear error, exit `3`). Snapshots are extracted into a fresh temporary directory that is always removed afterwards. Revisions are validated with `git rev-parse --verify` and rejected if they start with `-`; tar entries are checked against path traversal and symlinks are skipped. If base and head have no config change, ChangeTwin prints a message and exits `0` without calling the planner. All other flags (`--topology`, `--html`, `--pr-comment`, `--json`, `--policy`, `--max-fix`, `--raw`, `--plan`) work unchanged.

See the ready-to-copy GitHub Actions template in [`examples/ci/changetwin-pr-gate.yml`](examples/ci/changetwin-pr-gate.yml) and its [README](examples/ci/README.md). It runs on `pull_request` for config/topology changes, passes the PR body via a file, uploads `review-card.html` + `result.json`, posts/updates a single PR comment, and fails on exit `1`/`3`.

Committed examples include the generic [case 30 PR comment](docs/examples/check-diff-pr-comment.md) and cross-topology [xt-03](docs/examples/cross-topo-xt03-pr-comment.md), [xt-04](docs/examples/cross-topo-xt04-pr-comment.md), and [xt-05](docs/examples/cross-topo-xt05-pr-comment.md) comments, with matching XSS-safe HTML review cards. In xt-05, a customer prefix-list typo is caught by the deterministic per-session acceptance check and repaired by the config-only fix loop.

Exit codes:

| Code | Meaning |
| ---: | --- |
| `0` | Approved: `ready_for_human_approval` or `fixed_ready_for_human_approval` (still requires human sign-off) |
| `1` | Blocked / escalated: validation failed or no valid checks survived |
| `2` | Inconclusive: Netdryrun returned exit 3 or the approval is blocked by an inconclusive baseline guard |
| `3` | Usage or runtime error (bad flags, topology/config diff error, pipeline failure) |

---

## Quickstart

### 1. Run Unit & Pipeline Tests (Works Offline on macOS / Linux)
```bash
go test -count=1 -v ./...
go vet ./...
```

### 2. Zero-LLM Lab Verification on Linux / VPS (Docker + containerlab + Netdryrun)
Verify that ChangeTwin's deterministic `"test-the-tests"` filter, YAML renderer, `inject_routes` scenarios, and bounded remediation work end-to-end on real FRR containers (`Netdryrun/corpus`):
```bash
# Single case (e.g. case 30 with bounded remediation test):
go run ./cmd/changetwin run-case \
  --base ~/workspace/Netdryrun/corpus/base \
  --case benchmarks/corpus_v1.json \
  --case-id 30 \
  --plan benchmarks/smoke_plans/30-peer-import-filter-removed.json

# 5-case smoke benchmark (06, 18, 21, 23, 30):
go run ./cmd/changetwin benchmark \
  --base ~/workspace/Netdryrun/corpus/base \
  --cases benchmarks/corpus_v1.json \
  --plans-dir benchmarks/smoke_plans \
  --only 06,18,21,23,30 \
  --out /tmp/smoke-offline.jsonl
```

### 3. Live Fireworks Nexus Mode
```bash
cp .env.example .env
# Set FIREWORKS_API_KEY (and optional FIREWORKS_MODEL=auto or Fireworks open-weights model ID)
set -a && source .env && set +a

go run ./cmd/changetwin check-env
go run ./cmd/changetwin ping-nexus

# One case with an XSS-safe, self-contained HTML human-review card:
go run ./cmd/changetwin run-case \
  --base ~/workspace/Netdryrun/corpus/base \
  --case benchmarks/corpus_v1.json --case-id 06 \
  --plan benchmarks/smoke_plans/06-customer-adds-prefix.json \
  --html /tmp/changetwin-review.html

# Demo workflow (environment + Nexus + safe and remediated unsafe cases):
./scripts/demo.sh

# Resumable 30-case ablation: raw vs. ChangeTwin (+ test-the-tests)
go run ./cmd/changetwin benchmark \
  --base ~/workspace/Netdryrun/corpus/base \
  --cases benchmarks/corpus_v1.json \
  --raw --resume --out /tmp/bench-raw.jsonl

go run ./cmd/changetwin benchmark \
  --base ~/workspace/Netdryrun/corpus/base \
  --cases benchmarks/corpus_v1.json \
  --resume --out /tmp/bench-strict.jsonl

# Full v1 raw + v1/v2 test-the-tests ablation (10-minute 429 retry backoff):
./scripts/run_ablation.sh

# After the primary ablation: two variance passes and the single-model subset:
./scripts/run_research.sh
```

---

## Repository Layout

See [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) for the detailed pipeline diagram, baseline truth table, and SHA-256 remediation guard.

- `cmd/changetwin/` — CLI entrypoint (`check-env`, `ping-nexus`, `run-case`, `check-diff`, `render`, `benchmark`, `sample-yaml`)
- `internal/schema/` — `Intent`, `CandidateCheck`, `Verdict`, Netdryrun v0.4.3 YAML/JSON models
- `internal/nexus/` — OpenAI-compatible client targeting Fireworks inference endpoints
- `internal/netdryrun/` — Canonical YAML renderer, validator, CLI runner (`validate`/`run`/`check`), and failure parser
- `internal/corpus/` — Base topology cloner, case edit applier, and unified diff formatter
- `internal/planner/` — Compact ticket/diff prompter, strict JSON validator, parallel Nexus ensemble, and offline `StaticPlanner`
- `internal/policy/` — Standing valley-free policy compiler, including per-customer-session acceptance checks
- `internal/frrconf/` — Tolerant structural parser for FRR BGP, filtering, interface, and origination configuration
- `internal/topo/` — Automatic compact topology extraction from containerlab YAML and FRR configs
- `internal/scope/` — Final-config authorization gate for new BGP originations
- `internal/lint/` — Config-aware deterministic rejection of checks that can never pass (origin-AS `as_path`, self-originated "via bgp" routes)
- `internal/filter/` — Deterministic `"test-the-tests"` baseline evaluator and loop guardrails (`ValidateConfigPatch`)
- `internal/pipeline/` — End-to-end orchestrator with SHA-256 check immutability, plan prefetch, and self-contained HTML / Markdown review artifacts
- `internal/cardsvg/` — Static SVG review-card renderer (zero LLM, zero lab)
- `internal/benchmark/` — Resumable JSONL runner, confusion-matrix scorer, and Markdown scorecard reporter
- `benchmarks/corpus_policy.json` — Standing neighbor-role policy for the benchmark topology
- `scripts/export_corpus.py` — Strips ground-truth `expected`/`rationale` spoilers into neutral change tickets (`benchmarks/corpus_v1.json`)
- `scripts/demo.sh` — Reproducible safe-approval and caught-plus-remediated demo with HTML review cards
- `scripts/record_checkdiff_demo.sh` — Builds a temporary git repo from `examples/cross-topo-ospf-bgp` and runs the real xt-05 `check-diff` PR-gate demo
- `scripts/run_ablation.sh` / `scripts/run_research.sh` — Locked, resumable primary and variance/model-comparison runs
- `.github/workflows/ci.yml` — Continuous integration workflow

---

## Next Steps

- Add a GitHub Action / PR mode that comments the review card on a pull request.
- Accept a real `git diff` as input instead of corpus edits.
- Support multi-vendor labs with other containerlab NOS images, as far as Netdryrun supports them.
- Derive policy files from an existing source of truth such as NetBox or IRR.
- Extend the deterministic check lint (`internal/lint`) beyond its first two rules as new impossible-check shapes show up.

---

## License & Attribution

ChangeTwin is released under the [MIT License](LICENSE). It is an independent tool built in Go and uses [Netdryrun](https://github.com/netdryrun/Netdryrun) (Apache-2.0) externally, as an unmodified CLI installed with `pipx install netdryrun`. No Netdryrun source code is copied into this repository. "Netdryrun" is used only to describe compatibility, in line with the project's [trademark policy](https://github.com/netdryrun/Netdryrun/blob/main/TRADEMARKS.md).

---

## Roadmap (Post-Buildathon)

- **Source-of-Truth adapter (Nautobot / NetBox):** derive the standing policy and compact topology summary directly from the network source of truth instead of a hand-maintained policy file.
- **MCP tool server:** expose `check-diff` as a callable gate so NetOps agents and copilots can validate proposed config changes before opening or merging a PR.
- **Tamper-evident audit anchoring:** anchor the SHA-256 check lock and final verdicts in an append-only, tamper-evident audit log.
