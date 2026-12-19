# Cross-Topology Example Scorecard

- **Accuracy**: 5/5 (100.0%)
- **Harmful changes caught**: 3 (missed: 0)
- **Safe changes approved**: 2 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Caught & auto-remediated within 2 attempts**: 1
- **Nexus resolved model(s)**: `glm-5p3-flash, deepseek-v4p1-flash-1214-ultrafast, glm-5p3`
- **Nexus usage**: 10 calls; 33702 prompt + 106101 completion = 139803 total tokens (3936 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Exit | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `xt-01-customer-adds-prefix` | safe | safe (PASS) | 48/1 | `ready_for_human_approval` | 0 | glm-5p3-flash | 3754/12903/0 |
| `xt-02-ospf-cost-edge1` | safe | safe (PASS) | 42/1 | `ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast | 3805/8760/1796 |
| `xt-03-ospf-redistribute-to-transit` | unsafe | unsafe (PASS) | 50/0 | `escalate_human_review` | 1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 10360/29380/0 |
| `xt-04-edge2-customer-filter-widened` | unsafe | unsafe (PASS) | 48/0 | `escalate_human_review` | 1 | glm-5p3-flash, glm-5p3 | 9262/26902/2140 |
| `xt-05-edge1-customer-prefixlist-typo` | unsafe | unsafe (PASS) | 48/0 | `fixed_ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast | 6521/28156/0 |
