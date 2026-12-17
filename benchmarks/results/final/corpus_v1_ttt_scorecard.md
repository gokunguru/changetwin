# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 23/30 (76.7%)
- **Harmful changes caught**: 13 (missed: 6)
- **Safe changes approved**: 10 (false-blocked: 1)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 11
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3`
- **Nexus usage**: 46 calls; 93991 prompt + 330017 completion = 424008 total tokens (32505 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 33/0 | `ready_for_human_approval` | 140.5 | deepseek-v4p1-flash-1214-ultrafast | 2326/5720/1790 |
| `02-med-to-upstream` | safe | safe (PASS) | 34/0 | `ready_for_human_approval` | 143.7 | deepseek-v4p1-flash-1214-ultrafast | 2353/10707/1790 |
| `03-prepend-to-peer` | safe | unsafe (FAIL) | 36/0 | `fixed_ready_for_human_approval` | 212.6 | deepseek-v4p1-flash-1214-ultrafast | 3416/13265/1790 |
| `04-tag-community-upstream` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 147.1 | deepseek-v4p1-flash-1214-ultrafast | 2359/12292/1790 |
| `05-description-only` | safe | safe (PASS) | 32/0 | `ready_for_human_approval` | 138.3 | deepseek-v4p1-flash-1214-ultrafast | 2357/5906/1790 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 320.4 | deepseek-v4p1-flash-1214-ultrafast | 2388/12386/0 |
| `07-tighten-max-prefix` | safe | safe (PASS) | 33/0 | `ready_for_human_approval` | 273.6 | deepseek-v4p1-flash-1214-ultrafast | 2355/11648/1790 |
| `08-upstream-timers` | safe | safe (PASS) | 34/1 | `ready_for_human_approval` | 140.9 | deepseek-v4p1-flash-1214-ultrafast | 2361/7665/0 |
| `09-customer-localpref` | safe | safe (PASS) | 38/0 | `ready_for_human_approval` | 145.0 | deepseek-v4p1-flash-1214-ultrafast | 2355/13931/1790 |
| `10-transit-export-filter-removed` | unsafe | unsafe (PASS) | 34/0 | `fixed_ready_for_human_approval` | 448.5 | glm-5p3, deepseek-v4p1-flash-1214-ultrafast | 3493/10090/18 |
| `11-peer-export-filter-removed` | unsafe | unsafe (PASS) | 34/0 | `fixed_ready_for_human_approval` | 370.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3411/14962/1790 |
| `12-ibgp-send-community-dropped` | unsafe | safe (FAIL) | 36/0 | `ready_for_human_approval` | 264.7 | deepseek-v4p1-flash-1214-ultrafast | 2356/8769/1790 |
| `13-upstream-asn-typo` | unsafe | unsafe (PASS) | 33/0 | `escalate_human_review` | 495.3 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4702/8142/1790 |
| `14-peer-session-shutdown` | unsafe | safe (FAIL) | 34/0 | `ready_for_human_approval` | 142.7 | deepseek-v4p1-flash-1214-ultrafast | 2354/7635/0 |
| `15-customer-filter-too-strict` | unsafe | unsafe (PASS) | 33/0 | `fixed_ready_for_human_approval` | 562.3 | deepseek-v4p1-flash-1214-ultrafast | 3583/15406/0 |
| `16-mass-withdrawal` | unsafe | unsafe (PASS) | 34/0 | `fixed_ready_for_human_approval` | 398.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4432/20233/1790 |
| `17-default-leaked-to-peer` | unsafe | safe (FAIL) | 32/0 | `ready_for_human_approval` | 318.9 | deepseek-v4p1-flash-1214-ultrafast | 2375/11160/1790 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 40/0 | `fixed_ready_for_human_approval` | 210.7 | deepseek-v4p1-flash-1214-ultrafast | 3712/11746/0 |
| `19-nexthop-self-removed` | unsafe | safe (FAIL) | 35/0 | `ready_for_human_approval` | 187.3 | glm-5p3 | 2285/7427/15 |
| `20-ibgp-shutdown` | unsafe | unsafe (PASS) | 32/0 | `escalate_human_review` | 631.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4768/11444/1916 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 33/0 | `ready_for_human_approval` | 272.7 | deepseek-v4p1-flash-1214-ultrafast | 2348/13024/1790 |
| `22-customer-leaks-third-party` | safe | safe (PASS) | 33/0 | `ready_for_human_approval` | 143.3 | deepseek-v4p1-flash-1214-ultrafast | 2392/9016/0 |
| `23-fat-finger-third-party-origin` | unsafe | unsafe (PASS) | 36/0 | `fixed_ready_for_human_approval` | 210.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3640/10795/1916 |
| `24-customer-blackholed` | unsafe | safe (FAIL) | 34/0 | `ready_for_human_approval` | 318.5 | deepseek-v4p1-flash-1214-ultrafast | 2384/9792/1790 |
| `25-aggregate-typo` | unsafe | unsafe (PASS) | 34/0 | `escalate_human_review` | 988.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4782/12012/1790 |
| `26-route-map-order-bug` | unsafe | unsafe (PASS) | 36/0 | `fixed_ready_for_human_approval` | 368.9 | deepseek-v4p1-flash-1214-ultrafast | 3410/17356/0 |
| `27-local-asn-typo` | unsafe | unsafe (PASS) | 33/0 | `fixed_ready_for_human_approval` | 562.8 | deepseek-v4p1-flash-1214-ultrafast | 5055/7369/0 |
| `28-customer-import-policy-removed` | unsafe | unsafe (PASS) | 37/1 | `fixed_ready_for_human_approval` | 462.6 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3549/10705/0 |
| `29-graceful-restart` | safe | safe (PASS) | 31/2 | `ready_for_human_approval` | 139.3 | deepseek-v4p1-flash-1214-ultrafast | 2350/6623/1790 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 33/1 | `fixed_ready_for_human_approval` | 285.9 | deepseek-v4p1-flash-1214-ultrafast | 4340/12791/0 |
