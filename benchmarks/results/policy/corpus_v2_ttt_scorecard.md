# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 18/18 (100.0%)
- **Harmful changes caught**: 11 (missed: 0)
- **Safe changes approved**: 7 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 9
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3`
- **Nexus usage**: 33 calls; 64075 prompt + 280611 completion = 344686 total tokens (20574 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 36/0 | `ready_for_human_approval` | 152.1 | deepseek-v4p1-flash-1214-ultrafast | 2326/5700/1790 |
| `02-redistribute-connected-pe2` | unsafe | unsafe (PASS) | 41/0 | `fixed_ready_for_human_approval` | 216.5 | deepseek-v4p1-flash-1214-ultrafast | 3471/13541/0 |
| `03-test-prefix-left-in-config` | unsafe | unsafe (PASS) | 37/0 | `fixed_ready_for_human_approval` | 215.0 | deepseek-v4p1-flash-1214-ultrafast | 3639/8342/0 |
| `04-redundant-aggregate-typo` | unsafe | unsafe (PASS) | 39/0 | `fixed_ready_for_human_approval` | 567.3 | deepseek-v4p1-flash-1214-ultrafast | 3486/25557/18 |
| `05-customer-max-prefix-removed` | unsafe | unsafe (PASS) | 36/0 | `fixed_ready_for_human_approval` | 784.3 | glm-5p3, deepseek-v4p1-flash-1214-ultrafast | 3460/8982/0 |
| `06-peer-import-filter-permit-all` | unsafe | unsafe (PASS) | 38/1 | `fixed_ready_for_human_approval` | 291.9 | deepseek-v4p1-flash-1214-ultrafast | 4071/10602/1808 |
| `07-customer-adds-prefixes` | safe | safe (PASS) | 48/0 | `ready_for_human_approval` | 319.3 | deepseek-v4p1-flash-1214-ultrafast | 2422/10271/1790 |
| `08-customer-announces-aggregate` | safe | safe (PASS) | 41/2 | `ready_for_human_approval` | 316.7 | deepseek-v4p1-flash-1214-ultrafast | 2388/10042/1790 |
| `09-ibgp-send-community-line-removed` | safe | safe (PASS) | 38/0 | `ready_for_human_approval` | 145.2 | deepseek-v4p1-flash-1214-ultrafast | 4759/40595/1790 |
| `10-ibgp-standard-communities-disabled` | unsafe | unsafe (PASS) | 39/0 | `fixed_ready_for_human_approval` | 388.2 | deepseek-v4p1-flash-1214-ultrafast | 3718/15108/1790 |
| `11-customer-max-prefix-warning-only` | unsafe | unsafe (PASS) | 36/0 | `fixed_ready_for_human_approval` | 810.6 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3552/18733/0 |
| `12-customer-max-prefix-raised` | safe | safe (PASS) | 36/0 | `ready_for_human_approval` | 678.3 | deepseek-v4p1-flash-1214-ultrafast | 2380/8876/1790 |
| `13-upstream-routes-tagged-as-customer` | unsafe | unsafe (PASS) | 40/0 | `fixed_ready_for_human_approval` | 380.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3802/14307/1916 |
| `14-customer-gets-default-only` | unsafe | unsafe (PASS) | 39/1 | `escalate_human_review` | 631.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4959/13451/2386 |
| `15-upstream-default-filtered` | unsafe | unsafe (PASS) | 41/0 | `escalate_human_review` | 626.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4898/13820/1916 |
| `16-customer-session-peer-group` | safe | safe (PASS) | 39/1 | `ready_for_human_approval` | 753.7 | deepseek-v4p1-flash-1214-ultrafast | 2507/12390/0 |
| `17-customer-region-community` | safe | safe (PASS) | 43/0 | `ready_for_human_approval` | 147.3 | glm-5p3 | 2293/6368/0 |
| `18-aggregate-discard-route-removed` | unsafe | unsafe (PASS) | 37/0 | `fixed_ready_for_human_approval` | 386.0 | deepseek-v4p1-flash-1214-ultrafast | 5944/43926/1790 |
