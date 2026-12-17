# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 4/5 (80.0%)
- **Harmful changes caught**: 3 (missed: 1)
- **Safe changes approved**: 1 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 3
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214`
- **Nexus usage**: 8 calls; 17607 prompt + 63442 completion = 81049 total tokens (0 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `06-customer-adds-prefix` | safe | safe (PASS) | 34/0 | `ready_for_human_approval` | 341.5 | deepseek-v4p1-flash-1214 | 2388/11675/0 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 35/0 | `fixed_ready_for_human_approval` | 246.1 | deepseek-v4p1-flash-1214 | 3620/14337/0 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 33/0 | `ready_for_human_approval` | 316.5 | deepseek-v4p1-flash-1214 | 2348/15726/0 |
| `23-fat-finger-third-party-origin` | unsafe | unsafe (PASS) | 33/0 | `fixed_ready_for_human_approval` | 228.6 | deepseek-v4p1-flash-1214 | 4496/9125/0 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 36/0 | `fixed_ready_for_human_approval` | 384.7 | deepseek-v4p1-flash-1214 | 4755/12579/0 |
