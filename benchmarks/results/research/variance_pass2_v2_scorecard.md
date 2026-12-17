# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 4/5 (80.0%)
- **Harmful changes caught**: 4 (missed: 1)
- **Safe changes approved**: 0 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 3
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3`
- **Nexus usage**: 10 calls; 19438 prompt + 78039 completion = 97477 total tokens (3595 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `04-redundant-aggregate-typo` | unsafe | unsafe (PASS) | 34/0 | `fixed_ready_for_human_approval` | 571.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4470/13671/1790 |
| `05-customer-max-prefix-removed` | unsafe | unsafe (PASS) | 34/0 | `fixed_ready_for_human_approval` | 806.3 | glm-5p3, deepseek-v4p1-flash-1214-ultrafast | 4320/8059/15 |
| `11-customer-max-prefix-warning-only` | unsafe | unsafe (PASS) | 33/0 | `fixed_ready_for_human_approval` | 910.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3546/30515/0 |
| `14-customer-gets-default-only` | unsafe | safe (FAIL) | 34/0 | `ready_for_human_approval` | 144.9 | deepseek-v4p1-flash-1214-ultrafast | 2399/15705/0 |
| `18-aggregate-discard-route-removed` | unsafe | unsafe (PASS) | 33/0 | `escalate_human_review` | 628.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4703/10089/1790 |
