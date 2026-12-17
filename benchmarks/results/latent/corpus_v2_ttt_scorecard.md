# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 4/5 (80.0%)
- **Harmful changes caught**: 3 (missed: 0)
- **Safe changes approved**: 1 (false-blocked: 0)
- **Inconclusive / Error**: 1
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 1 execution errors
- **Candidate checks rejected by netdryrun validate**: 0
- **Caught & auto-remediated within 2 attempts**: 3
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3`
- **Nexus usage**: 8 calls; 12683 prompt + 30098 completion = 42781 total tokens (5389 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `05-customer-max-prefix-removed` | unsafe | unsafe (PASS) | 3/0 | `fixed_ready_for_human_approval` | 651.0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 2758/6700/1328 |
| `06-peer-import-filter-permit-all` | unsafe | unsafe (PASS) | 4/0 | `fixed_ready_for_human_approval` | 249.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 2858/8198/1328 |
| `07-customer-adds-prefixes` | safe | safe (PASS) | 5/0 | `ready_for_human_approval` | 309.5 | deepseek-v4p1-flash-1214-ultrafast | 1828/7758/1328 |
| `11-customer-max-prefix-warning-only` | unsafe | unsafe (PASS) | 5/0 | `fixed_ready_for_human_approval` | 770.0 | glm-5p3, deepseek-v4p1-flash-1214-ultrafast | 3510/3405/0 |
| `12-customer-max-prefix-raised` | safe | error (FAIL) | 0/0 | `inconclusive` | 33.7 | glm-5p3 | 1729/4037/1405 |
