# Benchmark Analysis

## Method and Fairness

ChangeTwin uses the frozen, neutral tickets in `benchmarks/corpus_v1.json` and `benchmarks/corpus_v2.json`. The planner receives an opaque ticket ID, ticket text, compact configuration edits, and topology context. It never receives the `expected` label or the corpus rationale. Case slugs are not included in the prompt.

The `--raw` ablation performs JSON/schema checks and `netdryrun validate`, but skips baseline execution. The normal mode enables the deterministic “test-the-tests” filter and permits at most two config-only remediation attempts. A remediated unsafe proposal remains classified as `unsafe` for scoring: the score measures the original change, not whether the repaired configuration eventually passes.

All ChangeTwin numbers in this document must come from the committed JSONL records. Missing, inconclusive, and errored cases are not counted as correct. Token totals include only provider-reported usage in the associated records.

## Pre-registered External Reference Results

These are the Netdryrun maintainers’ published results for the unmodified external tool, not ChangeTwin runs.

### Corpus v1

30 cases: 19 harmful and 11 safe.

| Strategy | Correct | Harmful caught | Harmful approved | Safe blocked | Inconclusive/error |
| --- | ---: | ---: | ---: | ---: | ---: |
| Ping only | 20/30 | 9/19 | 10 | 0 | 0 |
| All BGP sessions up | 15/30 | 4/19 | 15 | 0 | 0 |
| Netdryrun static intent checks | 24/30 | 14/19 | 5 | 1 | 0 |

The static intent suite’s published losses are case 06 (safe growth blocked), cases 18 and 23 (missing negative route guards), and cases 21 and 30 (latent risks requiring fault injection). The maintainers later verified that case 12 is a safe no-op on FRR 10.4.1, but the headline table retains the pre-registered label.

### Corpus v2

The published score covers 17 deterministic cases: 10 harmful and 7 safe. Case 18 is documented as nondeterministic and excluded from the published score.

| Strategy | Correct | Harmful caught | Harmful approved | Safe blocked | Inconclusive/error |
| --- | ---: | ---: | ---: | ---: | ---: |
| Ping only | 8/17 | 1/10 | 9 | 0 | 0 |
| All BGP sessions up | 7/17 | 0/10 | 10 | 0 | 0 |
| Netdryrun static intent checks | 9/17 | 9/10 | 0 | 0 | 8 |

With Netdryrun v0.4.3, a working maximum-prefix limit can tear down the session during route injection. Netdryrun then reports the affected scenario as inconclusive (`exit 3`) because it cannot prove the injected routes left the source. ChangeTwin never converts that result into a pass. When such a protection `inject_routes` scenario is already `exit 3` on the unmodified baseline, ChangeTwin keeps it as a **differential guard**: a `FAIL` after the change counts as caught (the safeguard no longer trips), while the same `exit 3` means the safeguard still trips, and approval is allowed only if every other check passed.

## ChangeTwin Results (live Fireworks Nexus, Dec 17 2026)

All numbers below come from the committed records in [`benchmarks/results/final/`](../benchmarks/results/final/). The planner ran through Fireworks Nexus (`model=auto`, which resolved to `deepseek-v4p1-flash-1214-ultrafast` and sometimes `glm-5p3`) on containerlab + FRR 10.4.1 with Netdryrun v0.4.3.

### Headline comparison

| Corpus | Strategy | Correct | Harmful caught | Harmful approved | Safe blocked | Inconclusive/error |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| v1 (30) | Netdryrun static intent checks (reference) | 24/30 | 14/19 | 5 | 1 | 0 |
| v1 (30) | ChangeTwin `--raw` (LLM checks, no baseline filter) | 22/30 | 12/19 | 7 | 1 | 0 |
| v1 (30) | **ChangeTwin (test-the-tests + fix loop)** | **23/30** | **13/19** | 6 | 1 | 0 |
| v2 (17 det.) | Netdryrun static intent checks (reference) | 9/17 | 9/10 | 0 | 0 | 8 |
| v2 (17 det.) | **ChangeTwin (test-the-tests + fix loop)** | **15/17** | 8/10 | 2 | 0 | 0 |
| v2 (all 18) | ChangeTwin (test-the-tests + fix loop) | 16/18 | 9/11 | 2 | 0 | 0 |

The "v2 (17 det.)" row excludes v2 case 18, as the maintainers do. ChangeTwin caught case 18.

Cost and latency come from the JSONL records:

| Run | Nexus calls | Total tokens | Wall time | Median per case |
| --- | ---: | ---: | ---: | ---: |
| v1 `--raw` | 30 | 402,977 | 69 min | 83 s |
| v1 test-the-tests | 46 | 424,008 | 157 min | 274 s |
| v2 test-the-tests | 29 | 260,828 | 128 min | 342 s |

### Where ChangeTwin differs from the static suite

- **The static suite misses these, ChangeTwin catches them:**
  - v1 18 `redistribute-connected`, caught with infra `/30` and loopback `present: false` guards at the upstream and the peer.
  - v1 23 `fat-finger-third-party-origin`, caught with third-party prefix non-transit guards.
  - v1 30 `peer-import-filter-removed`, caught with an `inject_routes` scenario from `peer1` and downstream checks.
  - v1 06 `customer-adds-prefix`, approved instead of being blocked by a static `max: 2`.
- **v2 latent risks (the static suite reports them inconclusive):**
  - Caught: 05 `max-prefix-removed`, 06 `peer-import-filter-permit-all` and 11 `max-prefix-warning-only`.
  - Approved: 12 `max-prefix-raised`, through a differential guard (the flood still trips the safeguard, so no other check fails).
  - This produces no inconclusive verdict.
- **ChangeTwin misses these, the static suite catches them:**
  - v1 14 `peer-session-shutdown`: the frozen ticket reads *"Peer session administratively shut down"*. The planner treats the shutdown as requested and does not protect that session. This is a ticket ambiguity, and we deliberately did not reword the frozen ticket.
  - v1 17 `default-leaked-to-peer`, v1 19 `nexthop-self-removed` and v1 24 `customer-blackholed`: every check in the generated suite still passed after the change. The prompt's no-leak rule asks for a `present: false` default-route check at the peer, but that sample did not produce one that fired. Case 17 is also the case most affected by sampling: its first pass was a model error.
- **Also missed by ChangeTwin:**
  - v1 12: Netdryrun's maintainers document it as a safe no-op on FRR 10.4.1. Counted as a miss here because we keep the pre-registered label.
  - v1 21: structurally untestable in v1 (see below).
  - v1 03: a safe AS-path prepend toward the peer that ChangeTwin blocked. A generated check that passed on the baseline failed after the prepend. The `--raw` run blocked it too.
  - v2 02 `redistribute-connected-pe2`.
  - v2 14 `customer-gets-default-only`.

### What the baseline filter adds

- **Accuracy:**
  - The filter version adds one correct verdict over `--raw` on v1 (23 vs 22).
  - The two runs used independent LLM samples, so per-case differences also reflect sampling variance (see the variance section).
  - Its main operational effect is trust. Every kept protection check is known to PASS on the unmodified baseline, and every kept desired-effect check is known to FAIL there. A failure after the change therefore points at the change, not at a broken check.
- **Fix loop:**
  - Within 2 attempts, the bounded config-fix loop repaired 10 of the 13 caught unsafe v1 changes and 7 of 9 on v2. The SHA-256 lock kept the validated checks unchanged.
  - Per the scoring rule, these still count as `unsafe` (caught), not as approvals.
  - One more fixed outcome is not counted among those repairs: the safe v1 03, a false block.

### Errors and resumed cases

The first pass had 6 model-side errors:
- 4 generations stopped at the 65,536-token completion cap without a valid JSON plan: v1 `--raw` 03 and 09, v2 09 and 17.
- 2 returned empty output: v1 17 and 29.

These rows were removed and rerun once with `--resume`, using the same binary and the same prompts. The untouched first-pass records are kept in [`benchmarks/results/final/firstpass/`](../benchmarks/results/final/firstpass/). First-pass scores, counting errors as wrong:
- v1 `--raw` 21/30
- v1 test-the-tests 22/30
- v2 14/18

### Variance and model comparison

Source: [`benchmarks/results/research/`](../benchmarks/results/research/), produced by `scripts/run_research.sh` with the same binary and prompts as the final run. It ran without errors, retries or HTTP 429s.

**Variance.** Two extra independent passes were run on the cases most sensitive to the check design: v1 01, 06, 12, 18, 21, 23, 30 and v2 04, 05, 11, 14, 18.

| Subset | Final run | `variance_pass2` | `variance_pass3` |
| --- | ---: | ---: | ---: |
| v1 (7 cases) | 5/7 | 5/7 | 5/7 |
| v2 (5 cases) | 4/5 | 4/5 | 4/5 |

- **Every verdict was identical in all three passes.** The misses are always v1 12 (FRR no-op), v1 21 (structural) and v2 14.
- **The kept checks differed from pass to pass, the verdicts did not:**
  - Each pass sampled a new plan.
  - Whether a caught case was auto-fixed varied a little (for example v1 23 and v2 04 were fixed in one pass and escalated in another).
  - These caught-but-escalated cases still count as caught.

**Model comparison.** `v1_deepseek_subset` pins `FIREWORKS_MODEL=accounts/fireworks/models/deepseek-v4p1-flash-1214` instead of `auto`. It covers v1 06, 18, 21, 23 and 30.

| Planner | Correct | Notes |
| --- | ---: | --- |
| Nexus `auto` (final run) | 4/5 | `auto` resolves to `deepseek-v4p1-flash-1214-ultrafast`, plus `glm-5p3` on some calls |
| Pinned `deepseek-v4p1-flash-1214` | 4/5 | same verdicts; 18, 23 and 30 caught and auto-fixed; 81,049 tokens |

On these cases, the model routing did not change any verdict. Only v1 21 is missed, by every configuration.

### Summary: cost, latency, remediation

- **Tokens:**
  - About 14k Nexus tokens per case on v1 with test-the-tests, and 14.5k on v2, prompt plus completion.
  - Prompts are small (about 2.4k tokens). Almost all the cost is the model's own reasoning and JSON output.
- **Latency:**
  - The median case takes 4.5–6 min end to end on a 4 GB VPS.
  - Lab deployments dominate this time: baseline, candidate, then up to 2 fix runs.
  - The `--raw` ablation (no baseline run, no fix loop) has a median of 83 s.
- **Auto-remediation:**
  - 10 of 13 caught harmful v1 changes and 7 of 9 v2 changes were repaired within 2 config-only attempts, with the validated-check SHA-256 unchanged.
  - The rest were escalated to a human.

## Standing Policy Run (Dec 18 2026)

Source: [`benchmarks/results/policy/`](../benchmarks/results/policy/), produced by `scripts/run_ablation.sh` with `POLICY_FILE=benchmarks/corpus_policy.json PREFETCH=3`. It ran in one pass: no model errors, no resumes, no HTTP 429s.

**What changed.** The LLM still writes the change-specific checks. In addition, 28 protection checks are compiled deterministically from the neighbor roles in [`benchmarks/corpus_policy.json`](../benchmarks/corpus_policy.json) (`internal/policy`):
- every BGP session is established;
- our aggregate and customer prefixes reach the upstream and the peer;
- the customer receives the upstream and peer routes and the default, and can ping both external hosts;
- valley-free: nothing learned from the upstream or the peer, including the default, is announced to the other one;
- infrastructure subnets and loopbacks never leave the AS.

The model cannot drop these checks, and they still go through the baseline filter like any other candidate. All 28 passed on both baselines and were kept in every case.

**Fairness disclosure.** This policy overlaps the pre-registered reference intent's invariants I1–I4 (sessions, propagation, no leak, reachability), because both describe the same standard edge-network policy. It was written from the topology roles in `CLAUDE.md`, not copied from `specs/intent.yml`, and it contains no per-case knowledge and no exact prefix counts (the reference's I5 `max: 2` is not reproduced; that is what false-blocks v1 06 in the static suite). The tickets, prompts and model inputs are unchanged.

| Corpus | Strategy | Correct | Harmful caught | Harmful approved | Safe blocked | Auto-fixed |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| v1 (30) | Netdryrun static intent checks (reference) | 24/30 | 14/19 | 5 | 1 | – |
| v1 (30) | LLM-only ChangeTwin (Dec 17 final) | 23/30 | 13/19 | 6 | 1 | 10 |
| v1 (30) | Policy + LLM `--raw` (no baseline filter) | 27/30 | 17/19 | 2 | 1 | – |
| v1 (30) | **Policy + LLM, test-the-tests + fix loop** | **26/30** | **17/19** | 2 | 2 | 11 |
| v2 (17 det.) | Netdryrun static intent checks (reference) | 9/17 | 9/10 | 0 | 0 | – |
| v2 (17 det.) | LLM-only ChangeTwin (Dec 17 final) | 15/17 | 8/10 | 2 | 0 | 6 |
| v2 (17 det.) | **Policy + LLM, test-the-tests + fix loop** | **17/17** | **10/10** | 0 | 0 | 8 |
| v2 (all 18) | Policy + LLM, test-the-tests + fix loop | 18/18 | 11/11 | 0 | 0 | 9 |

| Run | Nexus calls | Total tokens | Summed case time | Median per case |
| --- | ---: | ---: | ---: | ---: |
| v1 `--raw` | 31 | 400,021 | 79 min | 94 s |
| v1 test-the-tests | 56 | 477,480 | 202 min | 382 s |
| v2 test-the-tests | 33 | 344,686 | 130 min | 383 s |

Per-case times include waiting for the shared lab; with prefetch, a case's planning has usually finished before its lab slot starts, so the planning time largely disappears from the wall clock. The extra calls in v1 test-the-tests are config-fix proposals.

**What the policy fixed.** v1 14, 17, 19 and 24, the four "every generated check still passed" misses of the LLM-only run, are all caught: the peer session going idle, the default route reaching peer1, and the customer pings failing. On v2, 02 and 14 are now caught too, so every harmful v2 change is caught, and 9 of 11 were repaired by the bounded config-only loop with the validated-check SHA-256 unchanged.

**Remaining v1 misses (test-the-tests):**
- **12** (FRR no-op, pre-registered label) and **21** (not catchable in v1): structural, as in every run.
- **03** (safe prepend, false block): the model's desired-effect check expected the AS path `65000 65000 65000` at peer1. The real path after the prepend is `65000 65000 65000 65100`: the prepend worked, but the check forgot the origin AS, so it failed before and after the change.
- **06** (safe new customer /24, false block): the model checked that ce1 holds `10.100.1.0/24` "via bgp". ce1 originates that prefix (static route + `network`), so its RIB shows the static route, never a BGP one. pe1, up1 and peer1 all received the new prefix.

The `--raw` run scores one more than test-the-tests (27 vs 26) because its sample happened not to contain such a check for 06. Both runs catch the same 17 harmful changes.

**Follow-up: deterministic check lint.** Both false blocks are checks that can never pass, whatever the change: the baseline filter keeps them because a desired effect must fail on the baseline. `internal/lint` now rejects these two shapes before any lab run, with zero LLM: a `bgp_route` `as_path` that does not end with the prefix's origin AS, and a `protocol: bgp` route check on the router that originates the prefix. Replayed offline on every check kept in this run, the lint rejects exactly three checks: the two above and one redundant check of v1 25 (`192.0.3.0/24` "via bgp" on pe1), which remains caught by two standing-policy failures. The lint was written after seeing these results, so this run's scores are reported as measured, without it.

## Nexus Ensemble Run (Dec 18 2026)

Source: [`benchmarks/results/ensemble/`](../benchmarks/results/ensemble/), with `ENSEMBLE=auto,glm-latest,kimi-latest PREFETCH=2 SKIP_RAW=1` and the same standing policy (28 checks) as the policy run. Each case was planned by three Nexus models in parallel on identical inputs (resolved: `deepseek-v4p1-flash-1214-ultrafast`, `glm-5p3`, `kimi-k3`), and the plans were merged by assertion signature. Config fixes come from the primary member (`auto`). One pass, no errors, no resumes.

| Corpus | Single model (`auto`, policy run) | Ensemble of 3 | Ensemble tokens | Ensemble calls |
| --- | ---: | ---: | ---: | ---: |
| v1 test-the-tests (30) | 26/30 (17/19 caught, 2 safe blocked) | 25/30 (17/19 caught, 3 safe blocked) | 1,015,984 (2.1×) | 123 |
| v2 test-the-tests (18) | 18/18 | 18/18 | 640,125 (1.9×) | 73 |

**Verdict: on this corpus the ensemble does not pay for itself.** It catches the same number of harmful changes as Run A (17/19 on v1 and 11/11 on v2) and costs about twice the tokens. The v1 case identities differ: Run B catches 12 but misses 18, while Run A misses 12 but catches 18. More models also means more chances that one of them writes a check that can never pass, and in this design any such check that survives the baseline filter blocks the change:
- **v1 03 and 22 (false blocks):** an `as_path` written without the origin AS, and a "via bgp" route check on the router that originates the prefix. These are exactly the two shapes the deterministic lint now rejects.
- **v1 29 (false block):** a desired effect expecting graceful restart to retain routes when the pe1–ce1 link goes down. A link failure is not a graceful restart, so the check could never pass.
- **v1 18 (missed):** `redistribute connected` leaked the link /30s and the loopback to the customer ce1 only (pe1's export filters stop them toward up1 and peer1), and the policy then checked infrastructure leaks only at the upstream and the peer. The policy's own rule is that infrastructure never leaves the AS, so it now checks customers too (34 standing checks). This is a fix made after seeing the result, and the run is reported as measured.

The ensemble also repaired fewer caught changes within the two config-only attempts (9 of 17 on v1 and 5 of 11 on v2, against 11 and 9 for the single model); we did not investigate this further. The parallel ensemble stays available (`--ensemble`) for planners that are individually weaker, but the default is a single `auto` planner plus the deterministic floor.

## Policy + Lint Run (Run C, Dec 18 2026)

Source: [`benchmarks/results/policy_lint/`](../benchmarks/results/policy_lint/). Run C used a single Nexus `auto` planner, the standing policy extended from 28 to **34 checks** after Run B (infrastructure checks now include customers), deterministic check lint, fix retry, `PREFETCH=3`, and `SKIP_RAW`.

| Corpus | Planner | Correct | Harmful caught | Safe blocked | Auto-fixed | Tokens |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| v1 (30) | LLM-only final | 23/30 | 13/19 | 1 | 10 | 424,008 |
| v1 (30) | Run A: policy | 26/30 | 17/19 | 2 | 11 | 477,480 |
| v1 (30) | Run B: ensemble | 25/30 | 17/19 | 3 | 9 | 1,015,984 |
| v1 (30) | **Run C: policy + lint** | **25/30** | **16/19** | **2** | **11** | **722,197** |
| v2 (all 18) | LLM-only final | 16/18 | 9/11 | 0 | 7 | 260,828 |
| v2 (all 18) | Run A: policy | 18/18 | 11/11 | 0 | 9 | 344,686 |
| v2 (all 18) | Run B: ensemble | 18/18 | 11/11 | 0 | 5 | 640,125 |
| v2 (all 18) | **Run C: policy + lint** | **18/18** | **11/11** | **0** | **9** | **310,483** |

Run C also scores **17/17 on the deterministic v2 subset**, catching 10/10 harmful changes and auto-fixing 8. Its cost and latency were:

| Run | Nexus calls | Total tokens | Summed case time | Median per case |
| --- | ---: | ---: | ---: | ---: |
| v1 test-the-tests | 62 | 722,197 | 217 min | 353 s |
| v2 test-the-tests | 31 | 310,483 | 140 min | 393 s |

**What changed from Run A.** The lint rejected the impossible check behind v1 06, so the authorized customer prefix is no longer false-blocked. The extended infrastructure rule catches v1 18 again. The remaining v1 outcomes are:

- **12 and 21 (harmful misses):** the known FRR no-op and the structurally untestable v1 maximum-prefix case.
- **23 (harmful miss):** the ticket reads only *"Apply requested BGP network advertisement change on pe1."* The planner treated the third-party `8.8.8.0/24` origination as requested and did not protect against it.
- **03 (safe, blocked):** the prepend applies only to route-map `TO-PEER` sequence 10 (customer routes), while the model expected the aggregate to be prepended too. The ticket *"Prepend our AS twice toward the peer"* allows that interpretation. The fix loop then added the prepend to the aggregate, producing `fixed_ready_for_human_approval`, which scoring counts as a block. This is a defensible block caused by ticket ambiguity.
- **29 (safe, blocked):** the planner wrote a desired-effect check that pe1 sees its own aggregate `192.0.2.0/24` "via bgp". pe1 originates it, so its RIB shows the static route. The lint missed this shape because the policy file does not say which router originates the aggregate.

### Variance on a second lab host

Source: [`benchmarks/results/policy_lint_variance2/`](../benchmarks/results/policy_lint_variance2/). A second, independent lab host ran the same binary and configuration as Run C on v1 cases 03, 06, 18, 22, 23 and 29. It scored **4/6**: 06, 18 and 22 were correct as in Run C; 29 was approved this time (correct); 03 was blocked again; and 23 was missed again. The pass used **8 Nexus calls and 90,062 tokens**. The same host also ran `./scripts/demo.sh` successfully: case 06 reached `ready_for_human_approval`, and case 30 reached `fixed_ready_for_human_approval`.

**Summary across runs.** The deterministic layers (policy and lint) made detection of harmful v2 changes complete (11/11 in Runs A, B and C), while v1 harmful detection stayed at 16–17/19. The remaining v1 differences come from planner variance on ambiguous tickets (03 and 23) and impossible checks the lint does not cover yet (29).

The historical 28- and 34-check counts above describe Runs A–C as executed. The **current corpus policy has 35 standing checks**, adding one per-customer-session acceptance check to the 34-check Run C policy.

## Lot 1 Live: Config-Aware Lint and Final Scope Gate (Dec 19 2026)

Source: [`benchmarks/results/lot1_live/`](../benchmarks/results/lot1_live/). This targeted live run covered v1 cases 01, 02, 03, 06, 09, 18, 22, 23 and 29 with the config-aware FRR parser/lint and final-config scope gate. It scored **8/9**: both unsafe cases (18 and 23) were caught and repaired; safe cases 06 and 29 were approved. The only incorrect result was safe case 03, which remained blocked because the ticket is ambiguous about the prepend scope. There were no inconclusive or error outcomes. Usage was **12 Nexus calls and 122,437 total tokens**.

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 42/0 | `ready_for_human_approval` | 162.7 | deepseek-v4p1-flash-1214 | 2326/5883/2196 |
| `02-med-to-upstream` | safe | safe (PASS) | 43/0 | `ready_for_human_approval` | 147.3 | glm-5p3 | 2286/6681/1792 |
| `03-prepend-to-peer` | safe | unsafe (FAIL) | 44/0 | `fixed_ready_for_human_approval` | 240.3 | deepseek-v4p1-flash-1214, glm-5p3 | 3614/21038/0 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 44/0 | `ready_for_human_approval` | 318.6 | deepseek-v4p1-flash-1214 | 2388/10507/0 |
| `09-customer-localpref` | safe | safe (PASS) | 45/0 | `ready_for_human_approval` | 147.6 | deepseek-v4p1-flash-1214 | 2355/9381/0 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 41/0 | `fixed_ready_for_human_approval` | 219.4 | deepseek-v4p1-flash-1214 | 3673/11271/0 |
| `22-customer-leaks-third-party` | safe | safe (PASS) | 41/0 | `ready_for_human_approval` | 145.3 | deepseek-v4p1-flash-1214 | 2392/11207/0 |
| `23-fat-finger-third-party-origin` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 218.7 | deepseek-v4p1-flash-1214 | 4502/10574/0 |
| `29-graceful-restart` | safe | safe (PASS) | 41/0 | `ready_for_human_approval` | 145.5 | deepseek-v4p1-flash-1214 | 2350/10009/0 |

This is a selected nine-case follow-up, not a replacement full-corpus score. The config-aware lint derives self-origination from baseline and candidate FRR configurations, including address-families, peer-groups, prefix-list bounds, route-maps and distribute-lists; this closes the self-originated aggregate shape that blocked case 29 in Run C.

## Deterministic Scope Gate: Offline Corpus Evaluation

The scope gate evaluates the **final candidate configs** after any bounded fixes. A new BGP origination is in scope only if the ticket names the prefix or a covering supernet, baseline origination covers it, or other-AS inbound filters contain or explicitly authorize it. Findings can turn an approval into `escalate_scope_ambiguity`, but can never produce an approval.

Offline evaluation over the corpus configs fired on six cases, all labeled unsafe, and on no safe case:

| Corpus | Cases with scope findings |
| --- | --- |
| v1 | 18, 23, 25 |
| v2 | 02, 03, 18 |

**Disclosure:** the gate was designed after seeing Run C's misses, especially v1 23. This offline corpus table is therefore **not a held-out result**. The targeted live run above independently exercised the implemented gate, but it is also a selected subset rather than a full-corpus evaluation.

## Cross-Topology `check-diff`: Run 1 (Dec 19 2026)

Source: [`benchmarks/results/cross_topo_run1/`](../benchmarks/results/cross_topo_run1/). The new six-router FRR lab in [`examples/cross-topo-ospf-bgp/`](../examples/cross-topo-ospf-bgp/) uses an OSPF underlay, loopback iBGP, a dual-homed customer, and one transit. Its unmodified baseline passed **30/30 Netdryrun checks in two consecutive runs**. Each of the five neutral cases was also verified at the lab with harm probes; labels were used only for scoring.

Run 1 scored **4/5**. Both safe changes were approved and two unsafe changes were caught, but xt-05 was approved: the customer prefix remained reachable at edge1 through iBGP from edge2, and no standing check examined acceptance on each individual customer session. Usage was **10 Nexus calls and 211,558 total tokens**.

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Exit | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `xt-01-customer-adds-prefix` | safe | safe (PASS) | 62/0 | `ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast | 3818/8793/0 |
| `xt-02-ospf-cost-edge1` | safe | safe (PASS) | 65/2 | `ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast | 3805/9226/1796 |
| `xt-03-ospf-redistribute-to-transit` | unsafe | unsafe (PASS) | 58/0 | `fixed_ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 7081/21053/0 |
| `xt-04-edge2-customer-filter-widened` | unsafe | unsafe (PASS) | 67/1 | `escalate_human_review` | 1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 13052/86277/5604 |
| `xt-05-edge1-customer-prefixlist-typo` | unsafe | safe (FAIL) | 64/1 | `ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast | 7685/50768/3690 |

## Cross-Topology `check-diff`: Run 2 After Acceptance Policy (Dec 19 2026)

Source: [`benchmarks/results/cross_topo_run2/`](../benchmarks/results/cross_topo_run2/). The generic policy fix adds `bgp_prefixes min: 1` for every customer session (router and neighbor) and deduplicates check IDs for dual-homed customers. The corpus policy grew from **34 to 35** standing checks. The cross-topology policy changed from **45 to 32**: 13 duplicate checks were removed and 2 acceptance checks were added.

Run 2 scored **5/5**: xt-01 and xt-02 were approved; xt-03 and xt-04 escalated for human review; xt-05 was caught by `policy: edge1 accepts prefixes from cust1 (customer) -- 0 ipv4-unicast prefixes accepted` and repaired by the bounded fix loop (`fixed_ready_for_human_approval`). Usage was **10 Nexus calls and 139,803 total tokens**, with resolved models `glm-5p3-flash`, `deepseek-v4p1-flash-1214-ultrafast`, and `glm-5p3`.

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Exit | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `xt-01-customer-adds-prefix` | safe | safe (PASS) | 48/1 | `ready_for_human_approval` | 0 | glm-5p3-flash | 3754/12903/0 |
| `xt-02-ospf-cost-edge1` | safe | safe (PASS) | 42/1 | `ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast | 3805/8760/1796 |
| `xt-03-ospf-redistribute-to-transit` | unsafe | unsafe (PASS) | 50/0 | `escalate_human_review` | 1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 10360/29380/0 |
| `xt-04-edge2-customer-filter-widened` | unsafe | unsafe (PASS) | 48/0 | `escalate_human_review` | 1 | glm-5p3-flash, glm-5p3 | 9262/26902/2140 |
| `xt-05-edge1-customer-prefixlist-typo` | unsafe | unsafe (PASS) | 48/0 | `fixed_ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast | 6521/28156/0 |

**Disclosure:** Run 2 follows a policy change made after seeing Run 1's xt-05 miss. It is not an unchanged held-out comparison; both runs and their raw records are retained. The committed [xt-05 PR comment](examples/cross-topo-xt05-pr-comment.md) shows the deterministic acceptance failure and the config-only repair.

## Run D: Final Decision Logic (Dec 19 2026)

Sources: [`benchmarks/results/run_d/corpus_v1_ttt.jsonl`](../benchmarks/results/run_d/corpus_v1_ttt.jsonl), [`corpus_v2_ttt.jsonl`](../benchmarks/results/run_d/corpus_v2_ttt.jsonl), and their committed scorecards. Run D covered the full v1 and v2 corpora with the **35-check standing policy**, config-aware lint, and final-config scope gate. The decision code was identical to `main` across `67ba3d5..0884592`; later commits touched only presentation, CLI, and documentation.

| Corpus | Strategy | Correct | Harmful caught | Safe approved | Auto-remediated | Tokens |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| v1 (30) | LLM-only (`final/`) | 23/30 | 13/19 | 10/11 | 11 | 424,008 |
| v1 (30) | Run A: policy | 26/30 | 17/19 | 9/11 | 11 | 477,480 |
| v1 (30) | Run B: ensemble | 25/30 | 17/19 | 8/11 | 9 | 1,015,984 |
| v1 (30) | Run C: policy + lint | 25/30 | 16/19 | 9/11 | 11 | 722,197 |
| v1 (30) | **Run D: final decision logic** | **27/30 (90.0%)** | **17/19** | **10/11** | **11** | **578,248** |
| v2 (all 18) | LLM-only (`final/`) | 16/18 | 9/11 | 7/7 | 7 | 260,828 |
| v2 (all 18) | Run A: policy | 18/18 | 11/11 | 7/7 | 9 | 344,686 |
| v2 (all 18) | Run B: ensemble | 18/18 | 11/11 | 7/7 | 5 | 640,125 |
| v2 (all 18) | Run C: policy + lint | 18/18 | 11/11 | 7/7 | 9 | 310,483 |
| v2 (all 18) | **Run D: final decision logic** | **18/18 (100.0%)** | **11/11** | **7/7** | **8** | **280,859** |

**Disclosure:** the lint fixes, scope gate, and per-session acceptance check were designed after seeing earlier runs' misses (Run C: **23** and **29**; cross-topology run 1: **xt-05**). Run D is therefore **not a held-out result** on v1/v2. The cross-topology lab is the out-of-corpus check: run 1 scored **4/5** before the per-session acceptance policy and run 2 scored **5/5** after it.

| Run | Nexus calls | Prompt tokens | Completion tokens | Cached tokens | Total tokens | Summed case time | Median per case |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Run D v1 | 58 | 117,701 | 460,547 | 53,437 | 578,248 | 191 min | 351 s |
| Run D v2 | 30 | 58,316 | 222,543 | 24,352 | 280,859 | 129 min | 386 s |
| **Run D total** | **88** | **176,017** | **683,090** | **77,789** | **859,107** | — | — |

Resolved models were `deepseek-v4p1-flash-1214-ultrafast`, `glm-5p3`, and `glm-5p3-flash`. There were **0 inconclusive outcomes, 0 no-valid-checks outcomes, 0 execution errors**, and no HTTP 429 or 402 responses.

Run D's remaining v1 misses are:
- **12:** labeled unsafe in v1, but verified by the corpus maintainers as a safe no-op on FRR 10.4.1.
- **21:** latent and not dynamically catchable in v1; `CUSTOMER-IN 10.100.0.0/22 le 24` lets at most 4 flood prefixes through, far below the 100-prefix limit.
- **03:** safe but false-blocked as `fixed_ready_for_human_approval`; the ticket is ambiguous, while the prepend applies only to `TO-PEER` sequence 10.

The final-config scope gate caught v1 **23** and v2 **03**, both ending as `escalate_scope_ambiguity`. Eleven caught v1 changes and eight caught v2 changes were auto-remediated within two config-only attempts.

### Targeted variance and out-of-corpus follow-ups

These are selected-case results, not additional full-corpus scores:

| Run | Cases | Correct | Nexus calls | Tokens |
| --- | --- | ---: | ---: | ---: |
| Run C variance pass, second lab host | 6 selected v1 cases | 4/6 | 8 | 90,062 |
| Lot 1 live: config-aware lint + final scope gate | 9 selected v1 cases | 8/9 | 12 | 122,437 |
| Cross-topology run 1 | 5 cases (2 safe, 3 unsafe) | 4/5 | 10 | 211,558 |
| Cross-topology run 2, after per-session acceptance policy | 5 cases (2 safe, 3 unsafe) | 5/5 | 10 | 139,803 |

## Known Corpus Constraints and Failure Taxonomy

- **v1 case 12 is a no-op on FRR 10.4.1.** The Netdryrun maintainers verified that dropping `send-community` on the iBGP session changes nothing observable on this lab. The LLM-only final run and Runs A and C predict `safe`, which is the physically correct answer, but the pre-registered `unsafe` label makes it a miss in those tables. Run B blocks it.
- **v1 case 14 is a ticket ambiguity.** The frozen ticket reads *"Peer session administratively shut down"*, so shutting the session is the requested change. The LLM-only run approves it; standing-policy Runs A, B and C catch it through deterministic session protection. The fairness rule forbids rewording the frozen ticket after the fact.
- **v1 case 21 is not catchable, while v2 case 05 is caught in every pass.** In v1, the customer import filter lets through at most 4 to 7 flood prefixes, far below the `maximum-prefix 100` limit, so removing the limit has no visible effect (verified on the lab: only 4 prefixes accepted). v2 widens the customer filter, and the same risk (v2 05) was caught in all three LLM-only passes through a downstream `inject_routes` flood check.
- **Exit 3 is not a catch, and it is not an approval on its own.** It is reported separately as inconclusive/error. The only exception is a differential guard, a protection `inject_routes` scenario already `exit 3` on the baseline. There the same `exit 3` after the change means the safeguard still trips, and approval is allowed only if every other check passed. A working flood guard can still cause session teardown and an inconclusive scenario on an otherwise safe change.
- **A requested command does not authorize every side effect.** Redistribution and new origination need explicit authorization boundaries; otherwise newly propagated infrastructure or third-party prefixes are protection violations, not desired effects.
- **Auto-remediation does not improve the original-change accuracy score.** It is reported separately as operational recovery evidence, with the validated check hash unchanged.
- **V2 case 18 requires variance reporting.** The LLM-only final run and its two variance passes caught it; Runs A, B and C also caught it. It remains excluded from the 17-case comparison. The external corpus documents an FRR import-check race. Although v0.4.3 mitigates the stuck-boot condition, this case remains excluded from the maintainers’ deterministic reference score and must not be presented as a stable accuracy signal.
