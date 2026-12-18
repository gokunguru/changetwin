# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 18/18 (100.0%)
- **Harmful changes caught**: 11 (missed: 0)
- **Safe changes approved**: 7 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 9
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214, glm-5p3`
- **Nexus usage**: 31 calls; 60420 prompt + 250063 completion = 310483 total tokens (10577 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 41/0 | `ready_for_human_approval` | 158.0 | deepseek-v4p1-flash-1214 | 2326/5857/0 |
| `02-redistribute-connected-pe2` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 220.4 | deepseek-v4p1-flash-1214 | 3446/10854/0 |
| `03-test-prefix-left-in-config` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 222.9 | deepseek-v4p1-flash-1214, glm-5p3 | 3601/15659/1916 |
| `04-redundant-aggregate-typo` | unsafe | unsafe (PASS) | 44/0 | `fixed_ready_for_human_approval` | 568.4 | deepseek-v4p1-flash-1214, glm-5p3 | 4008/12402/1916 |
| `05-customer-max-prefix-removed` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 786.3 | deepseek-v4p1-flash-1214, glm-5p3 | 3497/11660/1790 |
| `06-peer-import-filter-permit-all` | unsafe | unsafe (PASS) | 43/1 | `fixed_ready_for_human_approval` | 294.2 | deepseek-v4p1-flash-1214, glm-5p3 | 3477/10980/1790 |
| `07-customer-adds-prefixes` | safe | safe (PASS) | 53/0 | `ready_for_human_approval` | 451.0 | deepseek-v4p1-flash-1214 | 2422/14543/0 |
| `08-customer-announces-aggregate` | safe | safe (PASS) | 45/0 | `ready_for_human_approval` | 317.5 | glm-5p3 | 2321/7279/0 |
| `09-ibgp-send-community-line-removed` | safe | safe (PASS) | 43/0 | `ready_for_human_approval` | 146.8 | deepseek-v4p1-flash-1214 | 2359/13963/0 |
| `10-ibgp-standard-communities-disabled` | unsafe | unsafe (PASS) | 44/0 | `fixed_ready_for_human_approval` | 391.5 | deepseek-v4p1-flash-1214 | 4080/20079/0 |
| `11-customer-max-prefix-warning-only` | unsafe | unsafe (PASS) | 43/0 | `fixed_ready_for_human_approval` | 864.0 | deepseek-v4p1-flash-1214, glm-5p3 | 3554/25666/126 |
| `12-customer-max-prefix-raised` | safe | safe (PASS) | 43/0 | `ready_for_human_approval` | 1009.3 | deepseek-v4p1-flash-1214 | 2380/16388/0 |
| `13-upstream-routes-tagged-as-customer` | unsafe | unsafe (PASS) | 46/0 | `fixed_ready_for_human_approval` | 383.6 | deepseek-v4p1-flash-1214 | 4715/17678/0 |
| `14-customer-gets-default-only` | unsafe | unsafe (PASS) | 46/1 | `escalate_human_review` | 634.7 | deepseek-v4p1-flash-1214, glm-5p3 | 4959/12707/611 |
| `15-upstream-default-filtered` | unsafe | unsafe (PASS) | 49/0 | `escalate_human_review` | 635.8 | deepseek-v4p1-flash-1214, glm-5p3 | 4858/15952/2428 |
| `16-customer-session-peer-group` | safe | safe (PASS) | 46/1 | `ready_for_human_approval` | 758.9 | deepseek-v4p1-flash-1214 | 2507/17221/0 |
| `17-customer-region-community` | safe | safe (PASS) | 45/0 | `ready_for_human_approval` | 148.6 | deepseek-v4p1-flash-1214 | 2359/10838/0 |
| `18-aggregate-discard-route-removed` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 394.4 | deepseek-v4p1-flash-1214 | 3551/10337/0 |
