# ChangeTwin

[![CI](https://github.com/gokunguru/changetwin/actions/workflows/ci.yml/badge.svg)](https://github.com/gokunguru/changetwin/actions/workflows/ci.yml) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**ChangeTwin** translates a network change ticket, configuration diff, and compact topology summary into executable pre-production validation checks, filters weak or noisy checks deterministically against the pre-change baseline (*"test the tests"*), and executes the surviving suite inside a disposable FRR/containerlab lab via [Netdryrun](https://github.com/netdryrun/Netdryrun).

> *Netdryrun checks what you ask it to check. ChangeTwin writes, from the ticket and diff, what to ask—and proves every check tests something real before trusting it.*

Built from scratch in Go for the **Fireworks Ultra-fast Buildathon** (Dec 14–20, 2026 · Indie Track · Nexus Open-Weights).

---

## Benchmark Results (live Fireworks Nexus, Dec 17 2026)

ChangeTwin used frozen, neutral tickets with no labels and no case slugs, in real containerlab + FRR 10.4.1 labs with Netdryrun v0.4.3. The raw records are in [`benchmarks/results/final/`](benchmarks/results/final/). Methodology, the miss analysis and the variance runs are in [`docs/BENCHMARK_ANALYSIS.md`](docs/BENCHMARK_ANALYSIS.md).

| Corpus | Strategy | Correct | Harmful caught | Safe blocked | Inconclusive |
| --- | --- | ---: | ---: | ---: | ---: |
| v1 (30 cases) | Netdryrun hand-written static intent (reference) | 24/30 | 14/19 | 1 | 0 |
| v1 (30 cases) | ChangeTwin `--raw` (LLM checks, no baseline filter) | 22/30 | 12/19 | 1 | 0 |
| v1 (30 cases) | **ChangeTwin (test-the-tests + fix loop)** | **23/30** | **13/19** | 1 | 0 |
| v2 (17 deterministic) | Netdryrun hand-written static intent (reference) | 9/17 | 9/10 | 0 | 8 |
| v2 (17 deterministic) | **ChangeTwin (test-the-tests + fix loop)** | **15/17** | 8/10 | 0 | **0** |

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

- `cmd/changetwin/` — CLI entrypoint (`check-env`, `ping-nexus`, `run-case`, `benchmark`, `sample-yaml`)
- `internal/schema/` — `Intent`, `CandidateCheck`, `Verdict`, Netdryrun v0.4.3 YAML/JSON models
- `internal/nexus/` — OpenAI-compatible client targeting Fireworks inference endpoints
- `internal/netdryrun/` — Canonical YAML renderer, validator, CLI runner (`validate`/`run`/`check`), and failure parser
- `internal/corpus/` — Base topology cloner, case edit applier, and unified diff formatter
- `internal/planner/` — Compact ticket/diff prompter, strict JSON validator, and offline `StaticPlanner`
- `internal/filter/` — Deterministic `"test-the-tests"` baseline evaluator and loop guardrails (`ValidateConfigPatch`)
- `internal/pipeline/` — End-to-end orchestrator with SHA-256 check immutability and Markdown audit handoffs
- `internal/benchmark/` — Resumable JSONL runner, confusion-matrix scorer, and Markdown scorecard reporter
- `scripts/export_corpus.py` — Strips ground-truth `expected`/`rationale` spoilers into neutral change tickets (`benchmarks/corpus_v1.json`)
- `scripts/demo.sh` — Reproducible safe-approval and caught-plus-remediated demo with HTML review cards
- `scripts/run_ablation.sh` / `scripts/run_research.sh` — Locked, resumable primary and variance/model-comparison runs

---

## License & Attribution

ChangeTwin is released under the [MIT License](LICENSE). It is an independent tool built in Go and uses [Netdryrun](https://github.com/netdryrun/Netdryrun) (Apache-2.0) externally, as an unmodified CLI installed with `pipx install netdryrun`. No Netdryrun source code is copied into this repository. "Netdryrun" is used only to describe compatibility, in line with the project's [trademark policy](https://github.com/netdryrun/Netdryrun/blob/main/TRADEMARKS.md).
