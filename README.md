# ChangeTwin

**ChangeTwin** turns a network change ticket and its configuration diff into executable pre-production validation checks, filters weak checks deterministically (*"test the tests"*), and executes them inside a disposable lab via [Netdryrun](https://github.com/netdryrun/Netdryrun).

> Netdryrun checks what you ask it to check. ChangeTwin writes, from the ticket, what to ask—and verifies every check actually tests something.

Built in Go for the **Fireworks Ultra-fast Buildathon** (Dec 14–20, 2026 · Indie Track · Nexus Open-Weights).

## Architecture (Proposal vs. Deterministic Enforcement)
1. **Intent & Check Proposal (LLM via Fireworks Nexus):** Extracts protected flows, desired effects, and ambiguities from ticket + diff; proposes missing checks (`ping`, `route` with `present: false`, `inject_routes` scenarios).
2. **Test the Tests (Deterministic, no LLM):** Runs candidates against the pre-change baseline (`protection` checks must PASS; `desired_effect` checks must FAIL before the change). Weak or noisy checks are rejected.
3. **Lab Execution (Netdryrun):** Runs the validated `netdryrun.yml` suite in containerlab (`0` pass, `1` fail, `2` not tested, `3` inconclusive).
4. **Bounded Config Fix Loop:** On failure, returns localized evidence so the model may propose a **config fix** (up to 2 attempts, never modifying checks) before handing off to a human engineer.

## Quickstart (Day 1)
```bash
cp .env.example .env
# Add FIREWORKS_API_KEY
set -a && source .env && set +a
go test -v ./...
go run ./cmd/changetwin check-env
```

*Note: Netdryrun is used unmodified as an external CLI dependency (`pipx install netdryrun`) inside a Linux / GitHub Codespace environment with Docker and containerlab.*
