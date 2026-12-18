# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 4/6 (66.7%)
- **Harmful changes caught**: 1 (missed: 1)
- **Safe changes approved**: 3 (false-blocked: 1)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 2
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214, glm-5p3`
- **Nexus usage**: 8 calls; 16561 prompt + 73501 completion = 90062 total tokens (126 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `03-prepend-to-peer` | safe | unsafe (FAIL) | 45/0 | `fixed_ready_for_human_approval` | 290.0 | deepseek-v4p1-flash-1214, glm-5p3 | 3374/11465/126 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 44/0 | `ready_for_human_approval` | 332.9 | deepseek-v4p1-flash-1214 | 2388/11994/0 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 44/0 | `fixed_ready_for_human_approval` | 261.2 | deepseek-v4p1-flash-1214 | 3673/12058/0 |
| `22-customer-leaks-third-party` | safe | safe (PASS) | 42/0 | `ready_for_human_approval` | 167.7 | deepseek-v4p1-flash-1214 | 2392/9121/0 |
| `23-fat-finger-third-party-origin` | unsafe | safe (FAIL) | 43/0 | `ready_for_human_approval` | 173.2 | deepseek-v4p1-flash-1214 | 2384/21826/0 |
| `29-graceful-restart` | safe | safe (PASS) | 43/1 | `ready_for_human_approval` | 169.6 | deepseek-v4p1-flash-1214 | 2350/7037/0 |
