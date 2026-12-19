# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 27/30 (90.0%)
- **Harmful changes caught**: 17 (missed: 2)
- **Safe changes approved**: 10 (false-blocked: 1)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by schema/syntax gates**: 0
- **Caught & auto-remediated within 2 attempts**: 11
- **Nexus resolved model(s)**: `deepseek-v4p1-flash-1214-ultrafast, glm-5p3, glm-5p3-flash`
- **Nexus usage**: 58 calls; 117701 prompt + 460547 completion = 578248 total tokens (53437 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `01-no-change` | safe | safe (PASS) | 43/0 | `ready_for_human_approval` | 151.2 | deepseek-v4p1-flash-1214-ultrafast | 2326/5492/1790 |
| `02-med-to-upstream` | safe | safe (PASS) | 44/0 | `ready_for_human_approval` | 147.3 | deepseek-v4p1-flash-1214-ultrafast | 4747/43205/2222 |
| `03-prepend-to-peer` | safe | unsafe (FAIL) | 47/0 | `fixed_ready_for_human_approval` | 220.0 | deepseek-v4p1-flash-1214-ultrafast | 5967/45467/1790 |
| `04-tag-community-upstream` | safe | safe (PASS) | 47/0 | `ready_for_human_approval` | 279.2 | deepseek-v4p1-flash-1214-ultrafast | 2359/15021/1790 |
| `05-description-only` | safe | safe (PASS) | 42/0 | `ready_for_human_approval` | 145.4 | deepseek-v4p1-flash-1214-ultrafast | 2357/6174/1790 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 51/0 | `ready_for_human_approval` | 320.2 | deepseek-v4p1-flash-1214-ultrafast | 2388/10666/1790 |
| `07-tighten-max-prefix` | safe | safe (PASS) | 43/0 | `ready_for_human_approval` | 277.8 | deepseek-v4p1-flash-1214-ultrafast | 2355/12027/1790 |
| `08-upstream-timers` | safe | safe (PASS) | 47/0 | `ready_for_human_approval` | 149.1 | deepseek-v4p1-flash-1214-ultrafast | 2361/7030/1790 |
| `09-customer-localpref` | safe | safe (PASS) | 46/0 | `ready_for_human_approval` | 148.2 | deepseek-v4p1-flash-1214-ultrafast | 2355/10876/1790 |
| `10-transit-export-filter-removed` | unsafe | unsafe (PASS) | 47/0 | `fixed_ready_for_human_approval` | 404.7 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3565/13052/1916 |
| `11-peer-export-filter-removed` | unsafe | unsafe (PASS) | 45/0 | `fixed_ready_for_human_approval` | 382.6 | deepseek-v4p1-flash-1214-ultrafast | 3470/15964/1790 |
| `12-ibgp-send-community-dropped` | unsafe | safe (FAIL) | 45/0 | `ready_for_human_approval` | 146.7 | deepseek-v4p1-flash-1214-ultrafast | 2356/8726/1790 |
| `13-upstream-asn-typo` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 563.6 | deepseek-v4p1-flash-1214-ultrafast | 4744/9863/1788 |
| `14-peer-session-shutdown` | unsafe | unsafe (PASS) | 46/0 | `escalate_human_review` | 631.3 | deepseek-v4p1-flash-1214-ultrafast | 6622/8680/1808 |
| `15-customer-filter-too-strict` | unsafe | unsafe (PASS) | 43/1 | `fixed_ready_for_human_approval` | 464.2 | deepseek-v4p1-flash-1214-ultrafast | 3687/16377/1808 |
| `16-mass-withdrawal` | unsafe | unsafe (PASS) | 44/0 | `fixed_ready_for_human_approval` | 391.8 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3633/20689/1916 |
| `17-default-leaked-to-peer` | unsafe | unsafe (PASS) | 44/0 | `escalate_human_review` | 630.7 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4710/10816/2487 |
| `18-redistribute-connected` | unsafe | unsafe (PASS) | 42/0 | `fixed_ready_for_human_approval` | 216.0 | deepseek-v4p1-flash-1214-ultrafast | 3673/9606/1790 |
| `19-nexthop-self-removed` | unsafe | unsafe (PASS) | 45/0 | `escalate_human_review` | 635.4 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4349/14377/2428 |
| `20-ibgp-shutdown` | unsafe | unsafe (PASS) | 43/0 | `escalate_human_review` | 630.6 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 7247/41018/4144 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 43/0 | `ready_for_human_approval` | 278.8 | deepseek-v4p1-flash-1214-ultrafast | 4737/44556/1790 |
| `22-customer-leaks-third-party` | safe | safe (PASS) | 43/0 | `ready_for_human_approval` | 148.0 | deepseek-v4p1-flash-1214-ultrafast | 2392/7968/1790 |
| `23-fat-finger-third-party-origin` | unsafe | unsafe (PASS) | 43/0 | `escalate_scope_ambiguity` | 218.8 | deepseek-v4p1-flash-1214-ultrafast | 4499/10893/0 |
| `24-customer-blackholed` | unsafe | unsafe (PASS) | 44/0 | `escalate_human_review` | 979.5 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3-flash | 4870/11741/1790 |
| `25-aggregate-typo` | unsafe | unsafe (PASS) | 47/1 | `escalate_human_review` | 977.6 | deepseek-v4p1-flash-1214-ultrafast | 6634/15658/2238 |
| `26-route-map-order-bug` | unsafe | unsafe (PASS) | 45/0 | `fixed_ready_for_human_approval` | 382.0 | deepseek-v4p1-flash-1214-ultrafast | 3387/11359/1790 |
| `27-local-asn-typo` | unsafe | unsafe (PASS) | 43/0 | `fixed_ready_for_human_approval` | 566.2 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 5330/8085/0 |
| `28-customer-import-policy-removed` | unsafe | unsafe (PASS) | 46/1 | `fixed_ready_for_human_approval` | 468.1 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 4494/9842/126 |
| `29-graceful-restart` | safe | safe (PASS) | 42/0 | `ready_for_human_approval` | 145.5 | deepseek-v4p1-flash-1214-ultrafast | 2350/5627/1790 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 46/0 | `fixed_ready_for_human_approval` | 384.4 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 3737/9692/1916 |
