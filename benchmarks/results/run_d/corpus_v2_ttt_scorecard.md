# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 18/18 (100.0%)
- **Harmful changes caught**: 11 (missed: 0)
- **Safe changes approved**: 7 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 8
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3, glm-5p3-flash`
- **Nexus usage**: 30 calls; 58316 prompt + 222543 completion = 280859 total tokens (24352 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 42/0 | `ready_for_human_approval` | 148.7 | deepseek-v4p1-flash-1214-ultrafast | 2326/6502/1790 |
| `02-redistribute-connected-pe2` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 216.5 | deepseek-v4p1-flash-1214-ultrafast | 3446/13393/0 |
| `03-test-prefix-left-in-config` | unsafe | unsafe (PASS) | 43/0 | `escalate_scope_ambiguity` | 146.1 | deepseek-v4p1-flash-1214-ultrafast | 2384/8024/1790 |
| `04-redundant-aggregate-typo` | unsafe | unsafe (PASS) | 45/0 | `fixed_ready_for_human_approval` | 562.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4486/11574/1916 |
| `05-customer-max-prefix-removed` | unsafe | unsafe (PASS) | 43/0 | `fixed_ready_for_human_approval` | 789.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3-flash | 3497/12345/1790 |
| `06-peer-import-filter-permit-all` | unsafe | unsafe (PASS) | 44/1 | `fixed_ready_for_human_approval` | 293.4 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3458/15641/1790 |
| `07-customer-adds-prefixes` | safe | safe (PASS) | 48/0 | `ready_for_human_approval` | 318.4 | deepseek-v4p1-flash-1214-ultrafast | 2422/12185/1790 |
| `08-customer-announces-aggregate` | safe | safe (PASS) | 50/0 | `ready_for_human_approval` | 319.6 | deepseek-v4p1-flash-1214-ultrafast | 2388/9037/1790 |
| `09-ibgp-send-community-line-removed` | safe | safe (PASS) | 44/0 | `ready_for_human_approval` | 146.7 | deepseek-v4p1-flash-1214-ultrafast | 2359/9174/0 |
| `10-ibgp-standard-communities-disabled` | unsafe | unsafe (PASS) | 45/0 | `fixed_ready_for_human_approval` | 390.2 | deepseek-v4p1-flash-1214-ultrafast | 3765/21038/1790 |
| `11-customer-max-prefix-warning-only` | unsafe | unsafe (PASS) | 43/0 | `fixed_ready_for_human_approval` | 808.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3552/19560/1790 |
| `12-customer-max-prefix-raised` | safe | safe (PASS) | 43/0 | `ready_for_human_approval` | 678.4 | deepseek-v4p1-flash-1214-ultrafast | 2380/11793/1790 |
| `13-upstream-routes-tagged-as-customer` | unsafe | unsafe (PASS) | 45/0 | `fixed_ready_for_human_approval` | 382.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3674/13316/126 |
| `14-customer-gets-default-only` | unsafe | unsafe (PASS) | 46/0 | `escalate_human_review` | 631.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4978/10832/126 |
| `15-upstream-default-filtered` | unsafe | unsafe (PASS) | 50/0 | `escalate_human_review` | 635.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4859/15601/2494 |
| `16-customer-session-peer-group` | safe | safe (PASS) | 45/1 | `ready_for_human_approval` | 758.1 | glm-5p3 | 2432/9087/0 |
| `17-customer-region-community` | safe | safe (PASS) | 48/0 | `ready_for_human_approval` | 147.9 | deepseek-v4p1-flash-1214-ultrafast | 2359/11357/1790 |
| `18-aggregate-discard-route-removed` | unsafe | unsafe (PASS) | 43/0 | `fixed_ready_for_human_approval` | 388.3 | deepseek-v4p1-flash-1214-ultrafast | 3551/12084/1790 |
