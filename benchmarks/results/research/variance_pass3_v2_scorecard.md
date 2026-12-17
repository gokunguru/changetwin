# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 4/5 (80.0%)
- **Harmful changes caught**: 4 (missed: 1)
- **Safe changes approved**: 0 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 3
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3-flash, glm-5p3`
- **Nexus usage**: 11 calls; 21247 prompt + 74463 completion = 95710 total tokens (7160 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `04-redundant-aggregate-typo` | unsafe | unsafe (PASS) | 36/0 | `escalate_human_review` | 993.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3-flash | 7060/19673/1790 |
| `05-customer-max-prefix-removed` | unsafe | unsafe (PASS) | 33/0 | `fixed_ready_for_human_approval` | 771.2 | deepseek-v4p1-flash-1214-ultrafast | 3532/13893/1790 |
| `11-customer-max-prefix-warning-only` | unsafe | unsafe (PASS) | 33/0 | `fixed_ready_for_human_approval` | 774.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3554/9726/1790 |
| `14-customer-gets-default-only` | unsafe | safe (FAIL) | 36/0 | `ready_for_human_approval` | 140.8 | deepseek-v4p1-flash-1214-ultrafast | 2399/13532/0 |
| `18-aggregate-discard-route-removed` | unsafe | unsafe (PASS) | 33/0 | `fixed_ready_for_human_approval` | 471.7 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4702/17639/1790 |
