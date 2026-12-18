# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 25/30 (83.3%)
- **Harmful changes caught**: 16 (missed: 3)
- **Safe changes approved**: 9 (false-blocked: 2)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 11
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3, deepseek-v4p1-flash-1214`
- **Nexus usage**: 62 calls; 121679 prompt + 600518 completion = 722197 total tokens (58956 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 42/0 | `ready_for_human_approval` | 151.5 | deepseek-v4p1-flash-1214-ultrafast | 2326/6476/1790 |
| `02-med-to-upstream` | safe | safe (PASS) | 42/0 | `ready_for_human_approval` | 147.7 | deepseek-v4p1-flash-1214-ultrafast | 2353/10371/0 |
| `03-prepend-to-peer` | safe | unsafe (FAIL) | 45/0 | `fixed_ready_for_human_approval` | 227.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 5775/45785/4018 |
| `04-tag-community-upstream` | safe | safe (PASS) | 45/0 | `ready_for_human_approval` | 148.3 | deepseek-v4p1-flash-1214-ultrafast | 4759/46154/3580 |
| `05-description-only` | safe | safe (PASS) | 41/0 | `ready_for_human_approval` | 147.8 | deepseek-v4p1-flash-1214-ultrafast | 2357/5539/1790 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 46/0 | `ready_for_human_approval` | 320.0 | deepseek-v4p1-flash-1214-ultrafast | 2388/8473/1790 |
| `07-tighten-max-prefix` | safe | safe (PASS) | 42/0 | `ready_for_human_approval` | 278.5 | deepseek-v4p1-flash-1214-ultrafast | 4751/39875/4014 |
| `08-upstream-timers` | safe | safe (PASS) | 41/0 | `ready_for_human_approval` | 146.5 | deepseek-v4p1-flash-1214-ultrafast | 4763/39156/3580 |
| `09-customer-localpref` | safe | safe (PASS) | 46/0 | `ready_for_human_approval` | 149.1 | deepseek-v4p1-flash-1214-ultrafast | 2355/9889/1790 |
| `10-transit-export-filter-removed` | unsafe | unsafe (PASS) | 43/0 | `fixed_ready_for_human_approval` | 404.7 | deepseek-v4p1-flash-1214-ultrafast | 3576/13084/1790 |
| `11-peer-export-filter-removed` | unsafe | unsafe (PASS) | 44/0 | `fixed_ready_for_human_approval` | 385.8 | deepseek-v4p1-flash-1214-ultrafast | 3470/11846/1790 |
| `12-ibgp-send-community-dropped` | unsafe | safe (FAIL) | 46/0 | `ready_for_human_approval` | 280.2 | deepseek-v4p1-flash-1214-ultrafast | 2356/18301/1790 |
| `13-upstream-asn-typo` | unsafe | unsafe (PASS) | 41/0 | `fixed_ready_for_human_approval` | 565.3 | deepseek-v4p1-flash-1214-ultrafast | 7158/40081/0 |
| `14-peer-session-shutdown` | unsafe | unsafe (PASS) | 50/1 | `escalate_human_review` | 809.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4528/9807/1808 |
| `15-customer-filter-too-strict` | unsafe | unsafe (PASS) | 43/0 | `fixed_ready_for_human_approval` | 577.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 6052/44095/4028 |
| `16-mass-withdrawal` | unsafe | unsafe (PASS) | 44/0 | `fixed_ready_for_human_approval` | 392.3 | deepseek-v4p1-flash-1214-ultrafast | 4537/11686/1808 |
| `17-default-leaked-to-peer` | unsafe | unsafe (PASS) | 43/0 | `escalate_human_review` | 636.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4706/14273/573 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 215.5 | deepseek-v4p1-flash-1214-ultrafast | 3673/11573/1790 |
| `19-nexthop-self-removed` | unsafe | unsafe (PASS) | 44/0 | `escalate_human_review` | 637.7 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4437/16254/1916 |
| `20-ibgp-shutdown` | unsafe | unsafe (PASS) | 42/0 | `escalate_human_review` | 634.6 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4813/13851/1790 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 42/0 | `ready_for_human_approval` | 279.8 | deepseek-v4p1-flash-1214-ultrafast | 2348/10856/2218 |
| `22-customer-leaks-third-party` | safe | safe (PASS) | 46/0 | `ready_for_human_approval` | 320.4 | deepseek-v4p1-flash-1214-ultrafast | 2392/19088/1790 |
| `23-fat-finger-third-party-origin` | unsafe | safe (FAIL) | 41/1 | `ready_for_human_approval` | 318.3 | deepseek-v4p1-flash-1214-ultrafast | 2384/8449/1790 |
| `24-customer-blackholed` | unsafe | unsafe (PASS) | 43/0 | `escalate_human_review` | 981.0 | deepseek-v4p1-flash-1214-ultrafast | 4908/12871/2266 |
| `25-aggregate-typo` | unsafe | unsafe (PASS) | 45/0 | `escalate_human_review` | 1025.3 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 7407/51192/1916 |
| `26-route-map-order-bug` | unsafe | unsafe (PASS) | 43/0 | `fixed_ready_for_human_approval` | 386.7 | deepseek-v4p1-flash-1214-ultrafast | 3390/12964/1790 |
| `27-local-asn-typo` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 567.3 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 5327/7533/1919 |
| `28-customer-import-policy-removed` | unsafe | unsafe (PASS) | 45/1 | `fixed_ready_for_human_approval` | 471.0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3610/11034/1916 |
| `29-graceful-restart` | safe | unsafe (FAIL) | 43/3 | `escalate_human_review` | 1126.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4730/40043/126 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 46/1 | `fixed_ready_for_human_approval` | 298.3 | deepseek-v4p1-flash-1214-ultrafast, deepseek-v4p1-flash-1214 | 4050/9919/1790 |
