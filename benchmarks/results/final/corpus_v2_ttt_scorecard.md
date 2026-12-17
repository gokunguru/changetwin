# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 16/18 (88.9%)
- **Harmful changes caught**: 9 (missed: 2)
- **Safe changes approved**: 7 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 7
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3`
- **Nexus usage**: 29 calls; 59800 prompt + 201028 completion = 260828 total tokens (7178 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 33/0 | `ready_for_human_approval` | 141.3 | deepseek-v4p1-flash-1214-ultrafast | 2326/6565/1790 |
| `02-redistribute-connected-pe2` | unsafe | safe (FAIL) | 32/0 | `ready_for_human_approval` | 182.8 | glm-5p3 | 2295/7053/0 |
| `03-test-prefix-left-in-config` | unsafe | unsafe (PASS) | 36/0 | `fixed_ready_for_human_approval` | 218.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4460/8946/1790 |
| `04-redundant-aggregate-typo` | unsafe | unsafe (PASS) | 37/0 | `fixed_ready_for_human_approval` | 571.7 | deepseek-v4p1-flash-1214-ultrafast | 4551/11017/1790 |
| `05-customer-max-prefix-removed` | unsafe | unsafe (PASS) | 33/0 | `fixed_ready_for_human_approval` | 784.4 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3487/13745/0 |
| `06-peer-import-filter-permit-all` | unsafe | unsafe (PASS) | 33/1 | `fixed_ready_for_human_approval` | 288.0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3959/9638/0 |
| `07-customer-adds-prefixes` | safe | safe (PASS) | 36/0 | `ready_for_human_approval` | 323.9 | deepseek-v4p1-flash-1214-ultrafast | 2422/10594/0 |
| `08-customer-announces-aggregate` | safe | safe (PASS) | 42/0 | `ready_for_human_approval` | 320.8 | deepseek-v4p1-flash-1214-ultrafast | 2388/9576/1790 |
| `09-ibgp-send-community-line-removed` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 144.1 | deepseek-v4p1-flash-1214-ultrafast | 2359/13475/0 |
| `10-ibgp-standard-communities-disabled` | unsafe | unsafe (PASS) | 34/0 | `fixed_ready_for_human_approval` | 390.0 | deepseek-v4p1-flash-1214-ultrafast | 3696/11884/0 |
| `11-customer-max-prefix-warning-only` | unsafe | unsafe (PASS) | 35/0 | `fixed_ready_for_human_approval` | 814.1 | glm-5p3, deepseek-v4p1-flash-1214-ultrafast | 3519/8165/18 |
| `12-customer-max-prefix-raised` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 999.0 | deepseek-v4p1-flash-1214-ultrafast | 2380/16258/0 |
| `13-upstream-routes-tagged-as-customer` | unsafe | unsafe (PASS) | 37/0 | `escalate_human_review` | 341.8 | glm-5p3 | 6418/10764/0 |
| `14-customer-gets-default-only` | unsafe | safe (FAIL) | 35/0 | `ready_for_human_approval` | 189.1 | glm-5p3 | 2330/7193/0 |
| `15-upstream-default-filtered` | unsafe | unsafe (PASS) | 36/0 | `escalate_human_review` | 632.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4840/15757/0 |
| `16-customer-session-peer-group` | safe | safe (PASS) | 35/2 | `ready_for_human_approval` | 801.4 | glm-5p3 | 2432/8745/0 |
| `17-customer-region-community` | safe | safe (PASS) | 38/0 | `ready_for_human_approval` | 146.8 | deepseek-v4p1-flash-1214-ultrafast | 2359/14051/0 |
| `18-aggregate-discard-route-removed` | unsafe | unsafe (PASS) | 34/0 | `fixed_ready_for_human_approval` | 388.7 | deepseek-v4p1-flash-1214-ultrafast | 3579/17602/0 |
