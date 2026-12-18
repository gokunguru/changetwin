# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 25/30 (83.3%)
- **Harmful changes caught**: 17 (missed: 2)
- **Safe changes approved**: 8 (false-blocked: 3)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 1
- **Caught & auto-remediated within 2 attempts**: 9
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3, glm-5p3-flash`
- **Nexus usage**: 123 calls; 262196 prompt + 753788 completion = 1015984 total tokens (67097 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 35/0 | `ready_for_human_approval` | 213.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 6915/15002/3641 |
| `02-med-to-upstream` | safe | safe (PASS) | 38/1 | `ready_for_human_approval` | 147.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 6993/22431/1851 |
| `03-prepend-to-peer` | safe | unsafe (FAIL) | 41/1 | `escalate_human_review` | 516.9 | glm-5p3, kimi-k3, deepseek-v4p1-flash-1214-ultrafast | 8082/31034/0 |
| `04-tag-community-upstream` | safe | safe (PASS) | 41/0 | `ready_for_human_approval` | 146.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 7011/24540/3641 |
| `05-description-only` | safe | safe (PASS) | 35/4 | `ready_for_human_approval` | 146.0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 7007/12948/1851 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 39/0 | `ready_for_human_approval` | 315.4 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 7098/21297/1792 |
| `07-tighten-max-prefix` | safe | safe (PASS) | 37/1 | `ready_for_human_approval` | 352.3 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 6989/22750/1851 |
| `08-upstream-timers` | safe | safe (PASS) | 35/2 | `ready_for_human_approval` | 143.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9378/18802/5931 |
| `09-customer-localpref` | safe | safe (PASS) | 39/2 | `ready_for_human_approval` | 143.4 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 7001/22825/3641 |
| `10-transit-export-filter-removed` | unsafe | unsafe (PASS) | 40/1 | `fixed_ready_for_human_approval` | 841.4 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8240/29837/3452 |
| `11-peer-export-filter-removed` | unsafe | unsafe (PASS) | 41/0 | `fixed_ready_for_human_approval` | 707.7 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8262/28306/3641 |
| `12-ibgp-send-community-dropped` | unsafe | unsafe (PASS) | 43/0 | `escalate_human_review` | 305.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9625/28928/1977 |
| `13-upstream-asn-typo` | unsafe | unsafe (PASS) | 36/0 | `fixed_ready_for_human_approval` | 562.3 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9404/23242/1536 |
| `14-peer-session-shutdown` | unsafe | unsafe (PASS) | 43/0 | `escalate_human_review` | 632.0 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9215/20759/3600 |
| `15-customer-filter-too-strict` | unsafe | unsafe (PASS) | 36/4 | `fixed_ready_for_human_approval` | 856.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9543/46253/1662 |
| `16-mass-withdrawal` | unsafe | unsafe (PASS) | 41/0 | `fixed_ready_for_human_approval` | 391.3 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8333/28175/1792 |
| `17-default-leaked-to-peer` | unsafe | unsafe (PASS) | 37/0 | `escalate_human_review` | 630.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9434/20817/1662 |
| `18-redistribute-connected` | unsafe | safe (FAIL) | 35/0 | `ready_for_human_approval` | 144.6 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 7022/22470/1851 |
| `19-nexthop-self-removed` | unsafe | unsafe (PASS) | 42/0 | `escalate_human_review` | 633.9 | glm-5p3, kimi-k3 | 9996/24772/3528 |
| `20-ibgp-shutdown` | unsafe | unsafe (PASS) | 39/0 | `escalate_human_review` | 631.6 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9519/24964/1977 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 37/4 | `ready_for_human_approval` | 388.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 6975/22298/1851 |
| `22-customer-leaks-third-party` | safe | unsafe (FAIL) | 41/0 | `escalate_human_review` | 1137.6 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 11623/37556/3328 |
| `23-fat-finger-third-party-origin` | unsafe | unsafe (PASS) | 40/0 | `escalate_human_review` | 1032.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3, glm-5p3-flash | 11657/29709/3452 |
| `24-customer-blackholed` | unsafe | unsafe (PASS) | 41/0 | `escalate_human_review` | 978.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 9701/29795/476 |
| `25-aggregate-typo` | unsafe | unsafe (PASS) | 43/8 | `escalate_human_review` | 975.9 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 10271/25852/126 |
| `26-route-map-order-bug` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 588.3 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8165/23540/0 |
| `27-local-asn-typo` | unsafe | unsafe (PASS) | 41/0 | `fixed_ready_for_human_approval` | 566.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 10274/16555/1554 |
| `28-customer-import-policy-removed` | unsafe | unsafe (PASS) | 39/3 | `fixed_ready_for_human_approval` | 630.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8283/26877/1792 |
| `29-graceful-restart` | safe | unsafe (FAIL) | 39/1 | `escalate_human_review` | 1157.3 | glm-5p3, kimi-k3, deepseek-v4p1-flash-1214-ultrafast | 11764/25868/0 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 40/4 | `fixed_ready_for_human_approval` | 446.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3, kimi-k3 | 8416/25586/3641 |
