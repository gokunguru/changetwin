# ChangeTwin

**ChangeTwin** translates a network change ticket, configuration diff, and compact topology summary into executable pre-production validation checks, filters weak or noisy checks deterministically against the pre-change baseline (*"test the tests"*), and executes the surviving suite inside a disposable FRR/containerlab lab via [Netdryrun](https://github.com/netdryrun/Netdryrun).

> *Netdryrun checks what you ask it to check. ChangeTwin writes, from the ticket and diff, what to ask—and proves every check tests something real before trusting it.*

Built from scratch in Go for the **Fireworks Ultra-fast Buildathon** (Dec 14–20, 2026 · Indie Track · Nexus Open-Weights).

---

## How ChangeTwin Complements Netdryrun

In Netdryrun's own agent workflows (`examples/agent-demo`, `examples/agent-eval`, and `corpus/specs/intent.yml`), a human engineer writes and freezes `netdryrun.yml` up front, and the agent is forbidden from editing checks. ChangeTwin fills the missing upstream half:

- **Catches latent & hygiene risks** that static `intent.yml` specs miss (e.g., `redistribute connected` leaking `/30`s and loopbacks, third-party prefix hijacks, removed `maximum-prefix`, or removed peer inbound filters via `inject_routes` scenarios).
- **Eliminates false positives from approved growth** (e.g., an authorized customer `/24` addition where static `max: 2` prefix limits block valid changes).
- **Uses Netdryrun strictly as an unmodified external CLI dependency** (`pipx install netdryrun`, Apache-2.0).

---

## Architecture: Proposal vs. Deterministic Enforcement

```text
  Change Ticket + Config Diff + Compact Topology
                       │
                       ▼
        1. Intent & Check Proposal (LLM via Fireworks Nexus)
           • Protected flows, desired effects, explicit ambiguities
           • Generates steady-state checks + inject_routes / link_down scenarios
           • Case slugs stripped -> opaque TICKET_ID (CHG-XX)
                       │
                       ▼
        2. Syntax Pre-flight (`netdryrun validate`, <1s)
                       │
                       ▼
        3. "Test the Tests" Baseline Filter (ZERO LLM — internal/filter)
           • protection checks MUST PASS (exit 0) on unmodified baseline
           • desired_effect checks MUST FAIL (exit 1) on unmodified baseline
           • Weak tautologies & inconclusive checks rejected + logged
                       │
                       ▼
        4. Candidate Lab Verification (`netdryrun run`)
           • Exit 0 PASS -> Ready for human approval
           • Exit 1 FAIL -> Bounded Config Fix Loop (max 2 attempts,
                            SHA-256 lock forbids editing validated checks)
           • Never touches production without explicit human sign-off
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

See [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) for the pipeline diagram, baseline truth table, and SHA-256 remediation guard.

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

## Benchmark Status & Known Edge Cases

- **Neutralized benchmark dataset**: `benchmarks/corpus_v1.json` freezes all 30 cases from `Netdryrun/corpus/cases` with spoiler words removed and opaque prompt IDs (`CHG-XX`).
- **Pre-registered Netdryrun v1 baseline reference**: static `specs/intent.yml` scores `24/30` (catches `14/19` harmful changes, misses `18`, `21`, `23`, `30`, false-blocks `06`, and `12` is documented by Netdryrun maintainers as a safe no-op in FRR 10.4.1).
- **Verified FRR lab smoke run (offline `StaticPlanner` on the 5 v1 failure cases)**: **`4/5` (80.0%)** in real `containerlab` + FRR `10.4.1` (`06` safe with 3/1 kept checks rejecting a tautology on baseline; `18`, `23`, `30` caught as unsafe; `21` showed `safe` on `corpus/base` because v1's `CUSTOMER-IN` prefix-list is `10.100.0.0/22 le 24`, so injecting `10.100.16.0/24` is already dropped by `CUSTOMER-IN` even without `maximum-prefix 100` — whereas `corpus/v2` widens `CUSTOMER-IN` for `I8`).
- **Full live Fireworks Nexus benchmark (`raw` vs. `test-the-tests`)**: see [`docs/BENCHMARK_ANALYSIS.md`](docs/BENCHMARK_ANALYSIS.md) for methodology and the latest verified result tables.

---

## License & Attribution

ChangeTwin is an independent tool built in Go and uses [Netdryrun](https://github.com/netdryrun/Netdryrun) (Apache-2.0) externally via its CLI in compliance with `Netdryrun/TRADEMARKS.md`.
