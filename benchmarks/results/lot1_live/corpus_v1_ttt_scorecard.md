# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 8/9 (88.9%)
- **Harmful changes caught**: 2 (missed: 0)
- **Safe changes approved**: 6 (false-blocked: 1)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 3
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214, glm-5p3`
- **Nexus usage**: 12 calls; 25886 prompt + 96551 completion = 122437 total tokens (3988 cached)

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
