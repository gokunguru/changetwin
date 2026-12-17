# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 5/7 (71.4%)
- **Harmful changes caught**: 3 (missed: 2)
- **Safe changes approved**: 2 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 3
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3`
- **Nexus usage**: 11 calls; 22707 prompt + 77146 completion = 99853 total tokens (10740 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 32/0 | `ready_for_human_approval` | 141.7 | deepseek-v4p1-flash-1214-ultrafast | 2326/6188/1790 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 322.6 | deepseek-v4p1-flash-1214-ultrafast | 2388/14099/1790 |
| `12-ibgp-send-community-dropped` | unsafe | safe (FAIL) | 36/0 | `ready_for_human_approval` | 141.5 | deepseek-v4p1-flash-1214-ultrafast | 2356/9120/0 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 40/0 | `fixed_ready_for_human_approval` | 217.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3706/14877/1790 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 33/0 | `ready_for_human_approval` | 268.5 | deepseek-v4p1-flash-1214-ultrafast | 2348/10402/1790 |
| `23-fat-finger-third-party-origin` | unsafe | unsafe (PASS) | 35/0 | `fixed_ready_for_human_approval` | 645.0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 5100/11626/1790 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 35/1 | `fixed_ready_for_human_approval` | 288.4 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4483/10834/1790 |
