# ChangeTwin — Submission Checklist

**Fireworks Ultra-fast Buildathon · Indie Track · Nexus Open-Weights**

- **Submission deadline:** Sunday Dec 20, 11:59 PM PT (Monday Dec 21, 08:59 Paris).
- **Public repository:** <https://github.com/gokunguru/changetwin>
- **Replayable demo:** [`scripts/demo.sh`](../scripts/demo.sh) and the paced 4-part walkthrough [`scripts/video_walkthrough.sh`](../scripts/video_walkthrough.sh).

---

## What a judge should look at first

1. **README top:** the pitch, the review-card image, and the benchmark results tables.
2. **Review cards:** [`docs/examples/30-caught-and-fixed-review.html`](examples/30-caught-and-fixed-review.html) (caught, repaired, validated-check SHA-256 unchanged) and [`docs/examples/cross-topo-xt05-review.html`](examples/cross-topo-xt05-review.html) (PR gate on an unseen topology).
3. **Cross-topology PR gate:** [`docs/examples/cross-topo-xt05-pr-comment.md`](examples/cross-topo-xt05-pr-comment.md) and the GitHub Actions template in [`examples/ci/`](../examples/ci/README.md).
4. **Methodology and honest misses:** [`docs/BENCHMARK_ANALYSIS.md`](BENCHMARK_ANALYSIS.md) and the raw records under [`benchmarks/results/`](../benchmarks/results/).
5. **Architecture:** [`docs/ARCHITECTURE.md`](ARCHITECTURE.md) — LLM proposal separated from deterministic policy, baseline filter, and SHA-256 check lock.

---

## Submission artifacts

- [ ] **Public GitHub repo** is public and reachable at <https://github.com/gokunguru/changetwin>.
- [ ] **CI is green** on `main` (format, `go vet`, `go test`).
- [ ] **README results tables verified** against the committed scorecards in `benchmarks/results/` (no unverified or stale numbers).
- [ ] **Private Nexus usage proof** prepared privately, outside the repository. Do not commit it.
- [ ] **4-part demo video** recorded, within 4:00–4:30, with no API key, authentication header, or `.env` contents on screen.
- [x] **Run D** — full corpus on the final decision logic: **v1 27/30 (90.0%)**, 17/19 harmful caught, 10/11 safe approved, 11 auto-remediated; **v2 18/18**, 11/11 harmful caught, 7/7 safe approved, 8 auto-remediated. Usage: **88 Nexus calls, 859,107 tokens**; 0 inconclusive/errors and no HTTP 429/402. **Disclosure:** Run D is not held-out on v1/v2 because the lint fixes, scope gate, and per-session acceptance check were designed after earlier misses (Run C: 23 and 29; cross-topology run 1: xt-05). The out-of-corpus cross-topology check scored 4/5 on run 1 and 5/5 on run 2 after the policy fix.
- [ ] **Daily challenges** (Dec 15–19) are tracked separately and are not part of this submission.
- [ ] **Trademark note** present in the README and video: ChangeTwin is an independent project that uses / works with Netdryrun as an unmodified external CLI (Apache-2.0); it is not affiliated with or endorsed by Netdryrun. The product name is ChangeTwin.

---

## Video outline (4 parts)

1. **Problem and pitch** — title card, a ticket and diff beside an empty check specification, and the pipeline: Nexus proposes → deterministic policy + baseline filter → Netdryrun executes → human approves.
2. **Live demo and cross-topology PR gate** — environment check, `scripts/demo.sh` (case 06 approved; case 30 caught and repaired with the validated-check SHA-256 unchanged), the HTML review card, then the xt-05 `check-diff` PR gate on a temporary git repo with its PR comment and config-only fix.
3. **Results, standing policy, and honest misses** — scorecards from `benchmarks/results/` for Runs A/B/C/D on v1 and v2, the deterministic policy floor, ensemble token cost, the Run D disclosure, and the honest-miss discussion.
4. **How Fireworks Nexus is used** — OpenAI-compatible endpoint (`https://api.fireworks.ai/inference/v1`, `model=auto`), ensemble, plan prefetch, resolved open-weights model labels, development workflow, and the closing card.

**Mandatory narration phrase (Part 4, verbatim):**

> My favorite feature about Fireworks Nexus is...

---

## Sunday pre-send checks

Run these on a clean machine before submitting.

```bash
# 1. Fresh clone builds, formats, vets, and tests
tmp="$(mktemp -d)"
git clone https://github.com/gokunguru/changetwin "$tmp/changetwin"
cd "$tmp/changetwin"
gofmt -l .          # must print nothing
go vet ./...
go test -count=1 ./...
go build -o bin/changetwin ./cmd/changetwin

# 2. Offline walkthrough works with no API key and no lab
./scripts/video_walkthrough.sh --dry-run --no-pause >/dev/null

# 3. Live demo reaches the expected outcomes (needs .env and a working lab host)
./scripts/demo.sh
#    expect: case 06 -> ready_for_human_approval
#            case 30 -> fixed_ready_for_human_approval with an Attempt 1 record

# 4. No secrets or home paths tracked in the repository
git grep -nE 'fw_[A-Za-z0-9]{8}'          # must print nothing
git ls-files .env                        # must print nothing
git grep -nE '/(home|Users)/[A-Za-z0-9_-]+' -- ':!CLAUDE.md'  # must print nothing

# 5. Local links in the README resolve
grep -oE '\]\([^)]+\)' README.md | sed 's/^](//; s/)$//' \
  | grep -vE '^(https?://|#)' \
  | while read -r p; do [ -e "$p" ] || echo "missing: $p"; done
```

Manual checks:

- [ ] Open every external link in `README.md` and this checklist in a browser.
- [ ] Confirm the video contains the exact mandatory phrase above and no secrets.
- [ ] Confirm the README links to this checklist and to `scripts/video_walkthrough.sh`.
- [ ] Confirm the private Nexus usage proof is ready to attach privately, outside the repo.
- [ ] Confirm the Run D figures and adjacent not-held-out disclosure match the committed `benchmarks/results/run_d/` scorecards.
