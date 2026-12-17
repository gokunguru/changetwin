# CLAUDE.md — ChangeTwin Project Context

This repository is **ChangeTwin**, a solo entry for the **Fireworks Ultra-fast Buildathon** (Dec 14–20, 2026 · Indie Track · Nexus Open-Weights).

## 1. Core Idea & Differentiation
- **Pitch:** *Netdryrun checks what you ask it to check. ChangeTwin writes, from the change ticket and config diff, what to ask—and verifies every check actually tests something.*
- **How it differs from Netdryrun's own `examples/agent-demo` and `examples/agent-eval`:**
  In Netdryrun's examples, `TICKET.md` forbids editing `netdryrun.yml`—an engineer already hand-wrote the acceptance checks and guards. **ChangeTwin fills the opposite half**: given a ticket, a config diff, and topology context, it synthesizes the missing per-change checks and fault scenarios, validates them deterministically against the pre-change baseline, runs Netdryrun, and loops with bounded remediation.

## 2. Hard Hackathon & Legal Constraints
- **Fresh project:** All code in this repository is written from scratch starting Dec 14, 2026, built with **Fireworks Nexus** (`nexus claude` / Open-Weights Only).
- **External dependency only:** Use `netdryrun` (`v0.4.3`, Apache-2.0) strictly as an unmodified external CLI installed via `pipx install netdryrun`. Never fork or copy Netdryrun's source code into this repo.
- **Trademark compliance (`Netdryrun/TRADEMARKS.md`):** Product name is **ChangeTwin** (never use "Netdryrun" in the product/repo name; state plainly that it *uses / works with Netdryrun*).
- **Submission artifacts due Sun Dec 20 (11:59 PM PT / Mon Dec 21 08:59 Paris):** Public GitHub repo, 4-part demo video (including the exact phrase *"My favorite feature about Fireworks Nexus is..."*), private Nexus usage proof, and daily challenges (Dec 15–19).

## 3. Architecture & Strict Invariants
Keep LLM proposal strictly separate from deterministic enforcement:

1. **Intent & Check Proposal (LLM via Fireworks Nexus Open-Weights, `internal/nexus`):**
   - Input kept token-lean: `ticket` + config `diff` (`edits`) + compact topology/intent summary (never dump full unrelated configs unless requested).
   - Output structured `Intent`: `protected_flows`, `desired_effects`, and `ambiguities` (explicit questions to ask rather than silently guessing).
   - Generate candidate checks (`ping`, `route` with `present: false` / `active: false`, `bgp_prefixes` with `min`/`max`/`only`, and `scenarios` with `inject_routes`).
2. **Syntax Gate (Deterministic, <1s):**
   - Run `netdryrun validate <dir>` before touching containerlab. Reject/retry malformed YAML immediately.
3. **"Test the Tests" Baseline Filter (`internal/filter`, ZERO LLM):**
   - Run candidate checks against the **unmodified pre-change baseline lab**.
   - `protection` checks must **PASS (`exit 0`)** on baseline.
   - `desired_effect` checks must **FAIL (`exit 1`)** on baseline—proving they test something new rather than trivially passing.
   - Reject weak, already-passing desired effects or inconclusive (`exit 3`) noise.
4. **Candidate Execution (`netdryrun run` / `netdryrun check`):**
   - Exit codes: `0` PASS, `1` FAIL, `2` NOT_TESTED, `3` INCONCLUSIVE.
5. **Bounded Config Fix Loop (Max 2 attempts, ZERO check tampering):**
   - If the proposed config fails validated checks, feed localized `[FAIL]` lines back to the model to propose a **config fix only**.
   - **Invariant (`ValidateConfigPatch`):** The remediation loop must **never** modify or weaken validated checks. After 2 failed attempts, stop and hand off to a human engineer.

## 4. Exact `netdryrun.yml` v0.4.3 Schema (Verified)
Reference labs and corpus are cloned on the lab host at `~/workspace/Netdryrun/`.
- Top-level: `lab: topology.clab.yml`, `timeout: 90` (or `120`), `checks: [...]`, `scenarios: [...]`.
- `checks` types:
  - `bgp_session`: `node`, `neighbor`, optional `state: down`, optional `name`
  - `bgp_prefixes`: `node`, `neighbor`, optional `afi: ipv4-unicast`, `min`, `max`, `only: [prefix...]`, optional `name`
  - `route`: `node`, `prefix`, `protocol: bgp`, optional `present: false`, optional `active: false`, optional `name`
  - `ping`: `node`, `source`, `target`, optional `name`
  - `bgp_route`: `node`, `prefix`, `as_path`, `next_hop`, optional `name`
- `scenarios`:
  - `name`, optional `link_down: {node, interface}`, or FRR-only `inject_routes: {node, count, from}` / `inject_routes: {node, prefixes: [...], as_path: [...]}`, plus nested `checks: [...]`.

## 5. Benchmark Target (`~/workspace/Netdryrun/corpus/`)
- Topology: AS65000 (`pe1`, `pe2`), `ce1` (AS65100, `10.100.0.0/24`), `up1` (AS65200, `203.0.113.0/24` + default), `peer1` (AS65300, `198.51.100.0/24`), own aggregate `192.0.2.0/24`.
- Pre-registered v1 baseline (`specs/intent.yml` on 30 cases: 19 unsafe, 11 safe) scores `24/30` (14/19 harmful caught, 5 bad approved, 1 safe false-blocked):
  - `06-customer-adds-prefix`: false-blocked by static `max: 2` (ticket authorizes growth).
  - `12-ibgp-send-community-dropped`: labeled `unsafe` in v1, but verified by Netdryrun maintainers as a safe no-op in FRR 10.4.1 (`RESULTS.md` documents this).
  - `18-redistribute-connected` & `23-fat-finger-third-party-origin`: missed due to missing `only:` / `present: false` guards.
  - `21-customer-max-prefix-removed` & `30-peer-import-filter-removed`: latent risks invisible in steady state; require `inject_routes` scenarios.
- **`inject_routes` behavior in v0.4.3 (`corpus/v2/RESULTS.md`):** When a working `maximum-prefix` limit tears down the BGP session under flood, `netdryrun` reports `inconclusive` (`exit 3`). When `maximum-prefix` was wrongly removed (e.g., case 21), all injected prefixes are accepted and `bgp_prefixes` **fails deterministically (`exit 1`)**, catching the harmful change.
- **Verified on the lab (Dec 17):** netdryrun prints an unproven check as `[FAIL] ... -- inconclusive: ...` with exit 3 (the parser maps it to `INCONCLUSIVE`). A flood guard must check DOWNSTREAM routers (up1/peer1): a check on the router whose limit resets the session is `not evaluated` (exit 1) even on baseline. Protection inject scenarios that are exit 3 on baseline are kept as **differential guards**: FAIL after the change = caught; the same exit 3 = safeguard still trips (approval allowed only if every other check passed). v1 case 21 is not catchable dynamically: v1's `CUSTOMER-IN 10.100.0.0/22 le 24` lets at most 4 flood prefixes through, far below the 100 limit (v2 widened it to /16).
- **Benchmark fairness rule:** Freeze realistic tickets per case before running the benchmark; never leak `expected: safe|unsafe` or `rationale` bug labels into the ticket text.

## 6. Repo Layout & Dev Commands
- `cmd/changetwin/` — CLI entrypoint (`check-env`, `ping-nexus`, `run-case`, `benchmark`, `sample-yaml`)
- `internal/schema/` — `Intent`, `CandidateCheck`, `Verdict`, JSON/YAML Netdryrun v0.4.3 structs
- `internal/filter/` — Deterministic `"test-the-tests"` baseline filter & loop policy guardrails (`ValidateConfigPatch`)
- `internal/nexus/` — OpenAI-compatible client targeting `https://api.fireworks.ai/inference/v1` (`model="auto"` / Open-Weights)
- `internal/netdryrun/` — Netdryrun v0.4.3 YAML renderer/validator, CLI runner (`validate`/`run`/`check`), and localized output parser
- `internal/corpus/` — Base lab cloning, case config edits (`replace`/`append`), and unified diff formatter
- `internal/planner/` — Compact ticket/diff/topology prompt builder, strict JSON parser, and bounded config-fix prompter
- `internal/pipeline/` — End-to-end ChangeTwin orchestrator with SHA-256 check-immutability enforcement and Markdown audit reports
- `internal/benchmark/` — Resumable corpus runner, confusion-matrix scorer, and Markdown scorecard generator (`scripts/export_corpus.py` freezes neutral tickets; `scripts/run_ablation.sh` runs `--raw` vs `"test-the-tests"` across `corpus_v1.json` and `corpus_v2.json`)
- Run checks after every edit: `go test -count=1 -v ./... && go vet ./...`
- MVP cut priority if time runs short: cut bounded fix loop first, then partial corpus size—**never** cut the deterministic `"test-the-tests"` baseline filter.
