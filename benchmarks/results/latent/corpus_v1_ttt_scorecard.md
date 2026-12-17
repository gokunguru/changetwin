# Benchmark Scorecard: ChangeTwin (test-the-tests)

- **Accuracy**: 4/7 (57.1%)
- **Harmful changes caught**: 1 (missed: 3)
- **Safe changes approved**: 3 (false-blocked: 0)
- **Inconclusive / Error**: 0
- **Breakdown**: 0 inconclusive, 0 no-valid-checks, 0 execution errors
- **Candidate checks rejected by netdryrun validate**: 3
- **Caught & auto-remediated within 2 attempts**: 1
- **Nexus resolved model(s)**: `glm-5p3, deepseek-v4p1-flash-1214-ultrafast`
- **Nexus usage**: 8 calls; 13159 prompt + 28000 completion = 41159 total tokens (4320 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `05-description-only` | safe | safe (PASS) | 4/0 | `ready_for_human_approval` | 62.3 | glm-5p3 | 1712/975/0 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 4/0 | `ready_for_human_approval` | 308.1 | deepseek-v4p1-flash-1214-ultrafast | 1794/4489/1664 |
| `07-tighten-max-prefix` | safe | safe (PASS) | 6/0 | `ready_for_human_approval` | 263.1 | deepseek-v4p1-flash-1214-ultrafast | 1761/8888/0 |
| `11-peer-export-filter-removed` | unsafe | safe (FAIL) | 3/3 | `ready_for_human_approval` | 90.0 | glm-5p3 | 1742/3867/0 |
| `12-ibgp-send-community-dropped` | unsafe | safe (FAIL) | 4/0 | `ready_for_human_approval` | 60.7 | deepseek-v4p1-flash-1214-ultrafast | 1762/3285/1328 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 5/0 | `ready_for_human_approval` | 207.3 | glm-5p3 | 1701/2911/0 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 4/0 | `fixed_ready_for_human_approval` | 244.7 | deepseek-v4p1-flash-1214-ultrafast, glm-5p3 | 2687/3585/1328 |
