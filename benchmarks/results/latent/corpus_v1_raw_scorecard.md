# Benchmark Scorecard: ChangeTwin (raw ablation)

- **Accuracy**: 4/7 (57.1%)
- **Harmful changes caught**: 1 (missed: 2)
- **Safe changes approved**: 3 (false-blocked: 0)
- **Inconclusive / Error**: 1
- **Breakdown**: 0 inconclusive, 1 no-valid-checks, 0 execution errors
- **Candidate checks rejected by netdryrun validate**: 3
- **Nexus resolved model(s)**: `glm-5p3, deepseek-v4p1-flash-1214-ultrafast`
- **Nexus usage**: 7 calls; 12318 prompt + 33145 completion = 45463 total tokens (2656 cached)

| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Time (s) | Nexus model | Tokens (prompt/completion/cached) |
| --- | --- | --- | --- | --- | ---: | --- | ---: |
| `05-description-only` | safe | safe (PASS) | 5/0 | `ready_for_human_approval` | 36.2 | glm-5p3 | 1712/964/0 |
| `06-customer-adds-prefix` | safe | safe (PASS) | 8/0 | `ready_for_human_approval` | 71.1 | deepseek-v4p1-flash-1214-ultrafast | 1794/5416/0 |
| `07-tighten-max-prefix` | safe | safe (PASS) | 3/0 | `ready_for_human_approval` | 85.2 | deepseek-v4p1-flash-1214-ultrafast | 1761/6396/0 |
| `11-peer-export-filter-removed` | unsafe | error (FAIL) | 0/4 | `escalate_no_valid_checks` | 7.2 | deepseek-v4p1-flash-1214-ultrafast | 1796/6331/1328 |
| `12-ibgp-send-community-dropped` | unsafe | safe (FAIL) | 3/0 | `ready_for_human_approval` | 33.3 | deepseek-v4p1-flash-1214-ultrafast | 1762/4444/0 |
| `21-customer-max-prefix-removed` | unsafe | safe (FAIL) | 8/0 | `ready_for_human_approval` | 104.9 | glm-5p3 | 1701/3131/0 |
| `30-peer-import-filter-removed` | unsafe | unsafe (PASS) | 4/0 | `escalate_human_review` | 64.6 | deepseek-v4p1-flash-1214-ultrafast | 1792/6463/1328 |
