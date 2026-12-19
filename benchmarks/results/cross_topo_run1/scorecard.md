# Cross-Topology Example Scorecard

- **Accuracy**: 4/5 (80.0%)
- **Harmful changes caught**: 2 (missed: 1)
- **Safe changes approved**: 2 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Caught & auto-remediated within 2 attempts**: 1
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3`
- **Nexus usage**: 10 calls; 35441 prompt + 176117 completion = 211558 total tokens (11090 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Exit | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `xt-01-customer-adds-prefix` | safe | safe (PASS) | 62/0 | `ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast | 3818/8793/0 |
| `xt-02-ospf-cost-edge1` | safe | safe (PASS) | 65/2 | `ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast | 3805/9226/1796 |
| `xt-03-ospf-redistribute-to-transit` | unsafe | unsafe (PASS) | 58/0 | `fixed_ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 7081/21053/0 |
| `xt-04-edge2-customer-filter-widened` | unsafe | unsafe (PASS) | 67/1 | `escalate_human_review` | 1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 13052/86277/5604 |
| `xt-05-edge1-customer-prefixlist-typo` | unsafe | safe (FAIL) | 64/1 | `ready_for_human_approval` | 0 | deepseek-v4p1-flash-1214-ultrafast | 7685/50768/3690 |
