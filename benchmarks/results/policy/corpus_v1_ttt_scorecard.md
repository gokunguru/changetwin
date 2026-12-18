# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 26/30 (86.7%)
- **Harmful changes caught**: 17 (missed: 2)
- **Safe changes approved**: 9 (false-blocked: 2)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 11
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3, glm-5p3-flash`
- **Nexus usage**: 56 calls; 106050 prompt + 371430 completion = 477480 total tokens (41017 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 147.4 | deepseek-v4p1-flash-1214-ultrafast | 2326/5998/2196 |
| `02-med-to-upstream` | safe | safe (PASS) | 36/0 | `ready_for_human_approval` | 144.1 | deepseek-v4p1-flash-1214-ultrafast | 2353/11968/2224 |
| `03-prepend-to-peer` | safe | unsafe (FAIL) | 38/1 | `escalate_human_review` | 417.0 | deepseek-v4p1-flash-1214-ultrafast | 2359/8869/2230 |
| `04-tag-community-upstream` | safe | safe (PASS) | 39/0 | `ready_for_human_approval` | 143.5 | deepseek-v4p1-flash-1214-ultrafast | 2359/10558/1790 |
| `05-description-only` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 144.6 | deepseek-v4p1-flash-1214-ultrafast | 2357/6421/1790 |
| `06-customer-adds-prefix` | safe | unsafe (FAIL) | 42/0 | `escalate_human_review` | 745.1 | deepseek-v4p1-flash-1214-ultrafast | 3251/11406/1790 |
| `07-tighten-max-prefix` | safe | safe (PASS) | 36/0 | `ready_for_human_approval` | 275.1 | deepseek-v4p1-flash-1214-ultrafast | 2355/11051/1790 |
| `08-upstream-timers` | safe | safe (PASS) | 37/0 | `ready_for_human_approval` | 144.6 | deepseek-v4p1-flash-1214-ultrafast | 2361/6865/1790 |
| `09-customer-localpref` | safe | safe (PASS) | 36/0 | `ready_for_human_approval` | 144.2 | deepseek-v4p1-flash-1214-ultrafast | 4751/40002/1790 |
| `10-transit-export-filter-removed` | unsafe | unsafe (PASS) | 36/1 | `fixed_ready_for_human_approval` | 469.2 | glm-5p3, deepseek-v4p1-flash-1214-ultrafast | 3509/9757/18 |
| `11-peer-export-filter-removed` | unsafe | unsafe (PASS) | 38/0 | `fixed_ready_for_human_approval` | 384.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3443/14064/1805 |
| `12-ibgp-send-community-dropped` | unsafe | safe (FAIL) | 38/0 | `ready_for_human_approval` | 141.8 | deepseek-v4p1-flash-1214-ultrafast | 2356/15986/0 |
| `13-upstream-asn-typo` | unsafe | unsafe (PASS) | 35/0 | `fixed_ready_for_human_approval` | 561.2 | deepseek-v4p1-flash-1214-ultrafast | 4942/12270/1790 |
| `14-peer-session-shutdown` | unsafe | unsafe (PASS) | 45/0 | `escalate_human_review` | 631.2 | deepseek-v4p1-flash-1214-ultrafast | 4605/9266/1826 |
| `15-customer-filter-too-strict` | unsafe | unsafe (PASS) | 35/1 | `fixed_ready_for_human_approval` | 444.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3621/15973/1790 |
| `16-mass-withdrawal` | unsafe | unsafe (PASS) | 37/0 | `fixed_ready_for_human_approval` | 387.5 | deepseek-v4p1-flash-1214-ultrafast | 3697/16358/0 |
| `17-default-leaked-to-peer` | unsafe | unsafe (PASS) | 36/0 | `escalate_human_review` | 631.0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4752/13349/1808 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 40/0 | `fixed_ready_for_human_approval` | 218.6 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3607/8667/1790 |
| `19-nexthop-self-removed` | unsafe | unsafe (PASS) | 38/0 | `escalate_human_review` | 633.3 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4386/17578/1916 |
| `20-ibgp-shutdown` | unsafe | unsafe (PASS) | 36/0 | `escalate_human_review` | 629.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4852/13479/1790 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 37/0 | `ready_for_human_approval` | 274.7 | deepseek-v4p1-flash-1214-ultrafast | 2348/10343/1790 |
| `22-customer-leaks-third-party` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 143.7 | deepseek-v4p1-flash-1214-ultrafast | 2392/11436/1790 |
| `23-fat-finger-third-party-origin` | unsafe | unsafe (PASS) | 37/0 | `fixed_ready_for_human_approval` | 323.3 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4927/13983/126 |
| `24-customer-blackholed` | unsafe | unsafe (PASS) | 37/0 | `escalate_human_review` | 982.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3-flash | 4827/12853/1790 |
| `25-aggregate-typo` | unsafe | unsafe (PASS) | 43/1 | `escalate_human_review` | 977.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 5077/12715/0 |
| `26-route-map-order-bug` | unsafe | unsafe (PASS) | 37/0 | `fixed_ready_for_human_approval` | 379.6 | deepseek-v4p1-flash-1214-ultrafast | 3447/16121/18 |
| `27-local-asn-typo` | unsafe | unsafe (PASS) | 36/0 | `fixed_ready_for_human_approval` | 565.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3-flash | 4633/6952/0 |
| `28-customer-import-policy-removed` | unsafe | unsafe (PASS) | 39/0 | `fixed_ready_for_human_approval` | 566.3 | deepseek-v4p1-flash-1214-ultrafast | 3848/10192/0 |
| `29-graceful-restart` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 144.9 | deepseek-v4p1-flash-1214-ultrafast | 2350/6833/1790 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 37/1 | `fixed_ready_for_human_approval` | 295.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3959/10117/1790 |
