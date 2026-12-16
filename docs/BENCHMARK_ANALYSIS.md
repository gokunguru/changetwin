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

With Netdryrun v0.4.3, a working maximum-prefix limit can tear down the session during route injection. Netdryrun then reports the affected scenario as inconclusive (`exit 3`) because it cannot prove the injected routes left the source. ChangeTwin retains that warning and refuses approval; it does not convert the result into a pass.

## ChangeTwin Results

Full live ablation, variance, and model-comparison runs are pending. This section will be replaced with exact observed scorecards after those runs complete.

## Known Corpus Constraints and Failure Taxonomy

- **V1 case 21 is structurally untestable by the published lab policy.** The external corpus documentation states that v1’s customer import filter can accept at most seven prefixes, below the configured limit of 100. Removing that limit therefore has no observable effect under the v1 filter. V2 widens the authorized customer range specifically to make this risk testable.
- **Exit 3 is not a catch and not an approval.** It is reported separately as inconclusive/error. In particular, a working flood guard can cause session teardown and an inconclusive scenario on an otherwise safe change.
- **A requested command does not authorize every side effect.** Redistribution and new origination need explicit authorization boundaries; otherwise newly propagated infrastructure or third-party prefixes are protection violations, not desired effects.
- **Auto-remediation does not improve the original-change accuracy score.** It is reported separately as operational recovery evidence, with the validated check hash unchanged.
- **V2 case 18 requires variance reporting.** The external corpus documents an FRR import-check race. Although v0.4.3 mitigates the stuck-boot condition, this case remains excluded from the maintainers’ deterministic reference score and must not be presented as a stable accuracy signal.
