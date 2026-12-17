# Benchmark Scorecard: ChangeTwin (raw ablation)

- **Accuracy**: 22/30 (73.3%)
- **Harmful changes caught**: 12 (missed: 7)
- **Safe changes approved**: 10 (false-blocked: 1)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast`
- **Nexus usage**: 30 calls; 70933 prompt + 332044 completion = 402977 total tokens (42960 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 33/0 | `ready_for_human_approval` | 74.7 | deepseek-v4p1-flash-1214-ultrafast | 2326/6710/0 |
| `02-med-to-upstream` | safe | safe (PASS) | 33/0 | `ready_for_human_approval` | 78.1 | deepseek-v4p1-flash-1214-ultrafast | 2353/10012/0 |
| `03-prepend-to-peer` | safe | unsafe (FAIL) | 35/0 | `escalate_human_review` | 77.8 | deepseek-v4p1-flash-1214-ultrafast | 2359/10644/0 |
| `04-tag-community-upstream` | safe | safe (PASS) | 37/0 | `ready_for_human_approval` | 81.3 | deepseek-v4p1-flash-1214-ultrafast | 2359/14018/1790 |
| `05-description-only` | safe | safe (PASS) | 32/0 | `ready_for_human_approval` | 74.2 | deepseek-v4p1-flash-1214-ultrafast | 2357/6188/0 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 36/0 | `ready_for_human_approval` | 78.9 | deepseek-v4p1-flash-1214-ultrafast | 2388/9558/1790 |
| `07-tighten-max-prefix` | safe | safe (PASS) | 33/0 | `ready_for_human_approval` | 131.7 | deepseek-v4p1-flash-1214-ultrafast | 2355/9140/1790 |
| `08-upstream-timers` | safe | safe (PASS) | 34/0 | `ready_for_human_approval` | 75.2 | deepseek-v4p1-flash-1214-ultrafast | 2361/7386/1790 |
| `09-customer-localpref` | safe | safe (PASS) | 37/0 | `ready_for_human_approval` | 82.7 | deepseek-v4p1-flash-1214-ultrafast | 2355/10162/0 |
| `10-transit-export-filter-removed` | unsafe | unsafe (PASS) | 34/0 | `escalate_human_review` | 130.7 | deepseek-v4p1-flash-1214-ultrafast | 2373/14986/1790 |
| `11-peer-export-filter-removed` | unsafe | unsafe (PASS) | 34/0 | `escalate_human_review` | 129.5 | deepseek-v4p1-flash-1214-ultrafast | 2390/20811/1790 |
| `12-ibgp-send-community-dropped` | unsafe | safe (FAIL) | 34/0 | `ready_for_human_approval` | 75.6 | deepseek-v4p1-flash-1214-ultrafast | 2356/7701/1790 |
| `13-upstream-asn-typo` | unsafe | unsafe (PASS) | 32/0 | `escalate_human_review` | 430.4 | deepseek-v4p1-flash-1214-ultrafast | 2364/11070/1790 |
| `14-peer-session-shutdown` | unsafe | safe (FAIL) | 34/0 | `ready_for_human_approval` | 76.7 | deepseek-v4p1-flash-1214-ultrafast | 2354/8495/1790 |
| `15-customer-filter-too-strict` | unsafe | unsafe (PASS) | 34/0 | `escalate_human_review` | 312.1 | deepseek-v4p1-flash-1214-ultrafast | 2369/19654/1790 |
| `16-mass-withdrawal` | unsafe | unsafe (PASS) | 34/0 | `escalate_human_review` | 254.3 | deepseek-v4p1-flash-1214-ultrafast | 2392/10961/0 |
| `17-default-leaked-to-peer` | unsafe | safe (FAIL) | 33/0 | `ready_for_human_approval` | 84.0 | deepseek-v4p1-flash-1214-ultrafast | 2375/14607/1790 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 36/0 | `escalate_human_review` | 84.2 | deepseek-v4p1-flash-1214-ultrafast | 2364/15314/1790 |
| `19-nexthop-self-removed` | unsafe | safe (FAIL) | 37/0 | `ready_for_human_approval` | 78.2 | deepseek-v4p1-flash-1214-ultrafast | 2351/8620/1790 |
| `20-ibgp-shutdown` | unsafe | safe (FAIL) | 34/0 | `ready_for_human_approval` | 80.2 | deepseek-v4p1-flash-1214-ultrafast | 2359/10634/1790 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 33/0 | `ready_for_human_approval` | 134.7 | deepseek-v4p1-flash-1214-ultrafast | 2348/13021/1790 |
| `22-customer-leaks-third-party` | safe | safe (PASS) | 34/0 | `ready_for_human_approval` | 76.2 | deepseek-v4p1-flash-1214-ultrafast | 2392/8213/1790 |
| `23-fat-finger-third-party-origin` | unsafe | unsafe (PASS) | 34/0 | `escalate_human_review` | 75.7 | deepseek-v4p1-flash-1214-ultrafast | 2384/9298/1790 |
| `24-customer-blackholed` | unsafe | safe (FAIL) | 34/0 | `ready_for_human_approval` | 83.3 | deepseek-v4p1-flash-1214-ultrafast | 2384/13310/1790 |
| `25-aggregate-typo` | unsafe | unsafe (PASS) | 40/0 | `escalate_human_review` | 253.9 | deepseek-v4p1-flash-1214-ultrafast | 2356/8102/1790 |
| `26-route-map-order-bug` | unsafe | unsafe (PASS) | 34/0 | `escalate_human_review` | 108.4 | deepseek-v4p1-flash-1214-ultrafast | 2349/10720/1790 |
| `27-local-asn-typo` | unsafe | unsafe (PASS) | 34/0 | `escalate_human_review` | 429.0 | deepseek-v4p1-flash-1214-ultrafast | 2374/7863/1790 |
| `28-customer-import-policy-removed` | unsafe | unsafe (PASS) | 37/0 | `escalate_human_review` | 304.3 | deepseek-v4p1-flash-1214-ultrafast | 2350/11198/1790 |
| `29-graceful-restart` | safe | safe (PASS) | 32/0 | `ready_for_human_approval` | 75.0 | deepseek-v4p1-flash-1214-ultrafast | 2350/7495/1790 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 36/0 | `escalate_human_review` | 111.7 | deepseek-v4p1-flash-1214-ultrafast | 2386/16153/1790 |
