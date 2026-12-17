# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 5/7 (71.4%)
- **Harmful changes caught**: 3 (missed: 2)
- **Safe changes approved**: 2 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 2
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3`
- **Nexus usage**: 9 calls; 18856 prompt + 72434 completion = 91290 total tokens (5370 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 32/0 | `ready_for_human_approval` | 137.8 | deepseek-v4p1-flash-1214-ultrafast | 2326/5902/0 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 318.7 | deepseek-v4p1-flash-1214-ultrafast | 2388/9812/1790 |
| `12-ibgp-send-community-dropped` | unsafe | safe (FAIL) | 37/0 | `ready_for_human_approval` | 267.0 | deepseek-v4p1-flash-1214-ultrafast | 2356/12911/1790 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 38/0 | `fixed_ready_for_human_approval` | 219.0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3595/11345/0 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 33/0 | `ready_for_human_approval` | 284.9 | deepseek-v4p1-flash-1214-ultrafast | 2348/13808/1790 |
| `23-fat-finger-third-party-origin` | unsafe | unsafe (PASS) | 34/0 | `escalate_human_review` | 185.2 | deepseek-v4p1-flash-1214-ultrafast | 2384/7783/0 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 34/1 | `fixed_ready_for_human_approval` | 284.0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3459/10873/0 |
