# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 18/18 (100.0%)
- **Harmful changes caught**: 11 (missed: 0)
- **Safe changes approved**: 7 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 5
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3`
- **Nexus usage**: 73 calls; 155863 prompt + 484262 completion = 640125 total tokens (49711 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 36/0 | `ready_for_human_approval` | 188.7 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9246/18281/3702 |
| `02-redistribute-connected-pe2` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 221.6 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8133/25355/3452 |
| `03-test-prefix-left-in-config` | unsafe | unsafe (PASS) | 42/0 | `escalate_human_review` | 982.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 10092/37421/1851 |
| `04-redundant-aggregate-typo` | unsafe | unsafe (PASS) | 42/0 | `escalate_human_review` | 773.6 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9217/42304/3656 |
| `05-customer-max-prefix-removed` | unsafe | unsafe (PASS) | 36/0 | `fixed_ready_for_human_approval` | 786.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8165/28465/3641 |
| `06-peer-import-filter-permit-all` | unsafe | unsafe (PASS) | 40/4 | `fixed_ready_for_human_approval` | 447.3 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8157/24706/3641 |
| `07-customer-adds-prefixes` | safe | safe (PASS) | 45/0 | `ready_for_human_approval` | 316.7 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 7200/24404/1536 |
| `08-customer-announces-aggregate` | safe | safe (PASS) | 39/0 | `ready_for_human_approval` | 316.2 | glm-5p3, kimi-k3 | 9423/16920/5705 |
| `09-ibgp-send-community-line-removed` | safe | safe (PASS) | 42/0 | `ready_for_human_approval` | 147.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 7006/23035/1851 |
| `10-ibgp-standard-communities-disabled` | unsafe | unsafe (PASS) | 43/0 | `escalate_human_review` | 637.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9750/29830/1536 |
| `11-customer-max-prefix-warning-only` | unsafe | unsafe (PASS) | 38/1 | `fixed_ready_for_human_approval` | 1379.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8318/24550/3641 |
| `12-customer-max-prefix-raised` | safe | safe (PASS) | 38/1 | `ready_for_human_approval` | 1320.7 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 7064/26395/3641 |
| `13-upstream-routes-tagged-as-customer` | unsafe | unsafe (PASS) | 44/0 | `escalate_human_review` | 490.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9848/30356/3326 |
| `14-customer-gets-default-only` | unsafe | unsafe (PASS) | 39/1 | `escalate_human_review` | 636.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 12135/31714/2258 |
| `15-upstream-default-filtered` | unsafe | unsafe (PASS) | 46/0 | `escalate_human_review` | 636.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9544/26564/1992 |
| `16-customer-session-peer-group` | safe | safe (PASS) | 39/3 | `ready_for_human_approval` | 908.5 | glm-5p3, kimi-k3 | 7361/25228/4282 |
| `17-customer-region-community` | safe | safe (PASS) | 47/4 | `ready_for_human_approval` | 149.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 7013/22934/0 |
| `18-aggregate-discard-route-removed` | unsafe | unsafe (PASS) | 36/0 | `fixed_ready_for_human_approval` | 387.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8191/25800/0 |
