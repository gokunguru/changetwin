# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 5/5 (100.0%)
- **Harmful changes caught**: 3 (missed: 0)
- **Safe changes approved**: 2 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 2
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast`
- **Nexus usage**: 7 calls; 15676 prompt + 59229 completion = 74905 total tokens (5704 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `05-customer-max-prefix-removed` | unsafe | unsafe (PASS) | 33/0 | `fixed_ready_for_human_approval` | 775.1 | deepseek-v4p1-flash-1214-ultrafast | 4392/12719/0 |
| `06-peer-import-filter-permit-all` | unsafe | unsafe (PASS) | 35/1 | `fixed_ready_for_human_approval` | 283.4 | deepseek-v4p1-flash-1214-ultrafast | 4107/11493/1790 |
| `07-customer-adds-prefixes` | safe | safe (PASS) | 38/0 | `ready_for_human_approval` | 322.9 | deepseek-v4p1-flash-1214-ultrafast | 2422/11752/334 |
| `11-customer-max-prefix-warning-only` | unsafe | unsafe (PASS) | 33/0 | `escalate_human_review` | 495.5 | deepseek-v4p1-flash-1214-ultrafast | 2375/10099/1790 |
| `12-customer-max-prefix-raised` | safe | safe (PASS) | 34/0 | `ready_for_human_approval` | 1005.3 | deepseek-v4p1-flash-1214-ultrafast | 2380/13166/1790 |
