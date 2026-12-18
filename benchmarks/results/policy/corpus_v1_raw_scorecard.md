# Benchmark Scorecard: ChangeTwin (raw ablation)

- **Accuracy**: 27/30 (90.0%)
- **Harmful changes caught**: 17 (missed: 2)
- **Safe changes approved**: 10 (false-blocked: 1)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 5
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3, glm-5p3-flash`
- **Nexus usage**: 31 calls; 73058 prompt + 326963 completion = 400021 total tokens (44496 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 80.1 | deepseek-v4p1-flash-1214-ultrafast | 2326/5906/1790 |
| `02-med-to-upstream` | safe | safe (PASS) | 36/0 | `ready_for_human_approval` | 74.5 | deepseek-v4p1-flash-1214-ultrafast | 2353/11236/1790 |
| `03-prepend-to-peer` | safe | unsafe (FAIL) | 39/0 | `escalate_human_review` | 74.1 | deepseek-v4p1-flash-1214-ultrafast | 2359/11263/0 |
| `04-tag-community-upstream` | safe | safe (PASS) | 38/0 | `ready_for_human_approval` | 74.2 | glm-5p3 | 2292/7913/0 |
| `05-description-only` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 74.4 | deepseek-v4p1-flash-1214-ultrafast | 2357/5996/0 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 40/0 | `ready_for_human_approval` | 76.5 | deepseek-v4p1-flash-1214-ultrafast | 2388/12356/1790 |
| `07-tighten-max-prefix` | safe | safe (PASS) | 37/0 | `ready_for_human_approval` | 130.2 | deepseek-v4p1-flash-1214-ultrafast | 2355/8721/1790 |
| `08-upstream-timers` | safe | safe (PASS) | 39/0 | `ready_for_human_approval` | 75.1 | deepseek-v4p1-flash-1214-ultrafast | 2361/7572/1790 |
| `09-customer-localpref` | safe | safe (PASS) | 39/0 | `ready_for_human_approval` | 75.5 | deepseek-v4p1-flash-1214-ultrafast | 2355/12443/1790 |
| `10-transit-export-filter-removed` | unsafe | unsafe (PASS) | 37/0 | `escalate_human_review` | 74.1 | glm-5p3 | 2306/6911/0 |
| `11-peer-export-filter-removed` | unsafe | unsafe (PASS) | 38/0 | `escalate_human_review` | 110.3 | deepseek-v4p1-flash-1214-ultrafast | 2390/13550/0 |
| `12-ibgp-send-community-dropped` | unsafe | safe (FAIL) | 39/0 | `ready_for_human_approval` | 74.0 | deepseek-v4p1-flash-1214-ultrafast | 2356/9060/1790 |
| `13-upstream-asn-typo` | unsafe | unsafe (PASS) | 35/0 | `escalate_human_review` | 421.6 | deepseek-v4p1-flash-1214-ultrafast | 2364/8535/1790 |
| `14-peer-session-shutdown` | unsafe | unsafe (PASS) | 40/0 | `escalate_human_review` | 245.5 | deepseek-v4p1-flash-1214-ultrafast | 2354/11331/1790 |
| `15-customer-filter-too-strict` | unsafe | unsafe (PASS) | 41/0 | `escalate_human_review` | 385.2 | glm-5p3 | 2302/13766/1536 |
| `16-mass-withdrawal` | unsafe | unsafe (PASS) | 37/0 | `escalate_human_review` | 248.1 | glm-5p3-flash | 2321/5599/0 |
| `17-default-leaked-to-peer` | unsafe | unsafe (PASS) | 38/0 | `escalate_human_review` | 75.0 | deepseek-v4p1-flash-1214-ultrafast | 2375/14589/1790 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 39/0 | `escalate_human_review` | 75.2 | deepseek-v4p1-flash-1214-ultrafast | 2364/10894/1790 |
| `19-nexthop-self-removed` | unsafe | unsafe (PASS) | 39/0 | `escalate_human_review` | 247.4 | deepseek-v4p1-flash-1214-ultrafast | 2351/12448/1790 |
| `20-ibgp-shutdown` | unsafe | unsafe (PASS) | 36/0 | `escalate_human_review` | 245.6 | deepseek-v4p1-flash-1214-ultrafast | 2359/11099/1790 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 36/0 | `ready_for_human_approval` | 129.9 | deepseek-v4p1-flash-1214-ultrafast | 2348/14625/1790 |
| `22-customer-leaks-third-party` | safe | safe (PASS) | 38/0 | `ready_for_human_approval` | 74.6 | deepseek-v4p1-flash-1214-ultrafast | 2392/7937/1790 |
| `23-fat-finger-third-party-origin` | unsafe | unsafe (PASS) | 39/0 | `escalate_human_review` | 75.0 | deepseek-v4p1-flash-1214-ultrafast | 2384/8029/1790 |
| `24-customer-blackholed` | unsafe | unsafe (PASS) | 37/0 | `escalate_human_review` | 249.3 | deepseek-v4p1-flash-1214-ultrafast | 2384/10281/1790 |
| `25-aggregate-typo` | unsafe | unsafe (PASS) | 39/0 | `escalate_human_review` | 244.4 | deepseek-v4p1-flash-1214-ultrafast | 4753/41253/3580 |
| `26-route-map-order-bug` | unsafe | unsafe (PASS) | 38/0 | `escalate_human_review` | 110.2 | deepseek-v4p1-flash-1214-ultrafast | 2349/12741/1790 |
| `27-local-asn-typo` | unsafe | unsafe (PASS) | 35/0 | `escalate_human_review` | 422.0 | deepseek-v4p1-flash-1214-ultrafast | 2374/6883/1790 |
| `28-customer-import-policy-removed` | unsafe | unsafe (PASS) | 39/0 | `escalate_human_review` | 296.5 | deepseek-v4p1-flash-1214-ultrafast | 2350/9339/1790 |
| `29-graceful-restart` | safe | safe (PASS) | 36/0 | `ready_for_human_approval` | 74.7 | deepseek-v4p1-flash-1214-ultrafast | 2350/6608/1790 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 29/5 | `escalate_human_review` | 108.1 | deepseek-v4p1-flash-1214-ultrafast | 2386/8079/1790 |
