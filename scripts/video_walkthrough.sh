#!/usr/bin/env bash
# Reproducible, paced walkthrough of the ChangeTwin 4-part demo video.
#
# Chains the real terminal commands shown in each part of the video:
#   Part 1 — Problem and pitch (ticket/diff vs. empty check spec, pipeline)
#   Part 2 — Live demo (scripts/demo.sh) and cross-topology PR gate (check-diff)
#   Part 3 — Benchmark scorecards and honest misses from benchmarks/results/
#   Part 4 — How Fireworks Nexus is used (endpoint, model=auto, ensemble, prefetch)
#
# Usage:
#   scripts/video_walkthrough.sh [options]
#
# Options:
#   --part N     Run only part N (1-4)
#   --dry-run    Print commands without executing them (no API key, no lab needed)
#   --no-pause   Do not wait for Enter between steps
#   -h, --help   Show this help
#
# The script sources .env silently when present (never enabling tracing or
# echoing its contents). Live lab commands take the shared lab lock
# /tmp/changetwin-ablation.lock. scripts/demo.sh takes that same lock itself,
# so it is invoked directly rather than nested inside another flock.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

BIN="$ROOT_DIR/bin/changetwin"
LOCK_FILE="/tmp/changetwin-ablation.lock"
PART=0
DRY_RUN=0
NO_PAUSE=0
BUILT=0

usage() {
  cat <<'EOF'
Usage: scripts/video_walkthrough.sh [options]

Options:
  --part N     Run only part N (1-4)
  --dry-run    Print commands without executing them (no API key, no lab needed)
  --no-pause   Do not wait for Enter between steps
  -h, --help   Show this help

Parts:
  1  Problem and pitch
  2  Live demo and cross-topology PR gate
  3  Results, standing policy, and honest misses
  4  How Fireworks Nexus is used
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --part)
      PART="${2:-}"
      shift 2
      ;;
    --part=*)
      PART="${1#*=}"
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    --no-pause)
      NO_PAUSE=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "error: unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

case "$PART" in
  0|1|2|3|4) ;;
  *)
    echo "error: --part must be 1, 2, 3 or 4 (got '$PART')" >&2
    exit 2
    ;;
esac

# Load the Fireworks API key silently when a local .env exists. Never trace or
# print environment values.
if [[ -f "$ROOT_DIR/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$ROOT_DIR/.env" >/dev/null 2>&1 || true
  set +a
fi

WORK_DIR="$(mktemp -d /tmp/changetwin-walkthrough.XXXXXX)"
trap 'rm -rf "$WORK_DIR"' EXIT

fmt_cmd() {
  local out="" arg
  for arg in "$@"; do
    if [[ "$arg" =~ ^[A-Za-z0-9_./:=,@%+-]+$ ]]; then
      out+="${out:+ }$arg"
    else
      out+="${out:+ }'${arg//\'/\'\\\'\'}'"
    fi
  done
  printf '%s' "$out"
}

# run prints the command, then executes it unless --dry-run was given.
run() {
  printf '$ %s\n' "$(fmt_cmd "$@")"
  if [[ "$DRY_RUN" -eq 0 ]]; then
    "$@"
  fi
}

banner() {
  printf '\n############################################################\n'
  printf '## Part %s/4 — %s\n' "$1" "$2"
  printf '############################################################\n'
}

pause() {
  if [[ "$DRY_RUN" -eq 1 || "$NO_PAUSE" -eq 1 ]]; then
    return 0
  fi
  printf '\n-- %s -- press Enter to continue ' "${1:-next step}"
  read -r _ || true
}

ensure_build() {
  if [[ "$BUILT" -eq 1 ]]; then
    return 0
  fi
  BUILT=1
  run go build -o bin/changetwin ./cmd/changetwin
}

open_artifact() {
  local path="$1"
  if [[ "$DRY_RUN" -eq 1 ]]; then
    printf '$ xdg-open %s\n' "$path"
    return 0
  fi
  printf 'artifact: %s\n' "$path"
  if command -v xdg-open >/dev/null 2>&1 && [[ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]]; then
    xdg-open "$path" >/dev/null 2>&1 &
  fi
}

# Apply the xt-05 edit (customer inbound prefix-list typo on edge1) to a copy
# of the cross-topology lab config.
edit_xt05_config() {
  local path="$1"
  if [[ "$DRY_RUN" -eq 1 ]]; then
    printf '$ python3 - %s  # replace CUSTOMER-IN seq 10: 100.64.10.0/23 le 24 -> 100.64.12.0/23 le 24\n' "$path"
    return 0
  fi
  python3 - "$path" <<'PY'
import sys

path = sys.argv[1]
old = "ip prefix-list CUSTOMER-IN seq 10 permit 100.64.10.0/23 le 24"
new = "ip prefix-list CUSTOMER-IN seq 10 permit 100.64.12.0/23 le 24"
with open(path, encoding="utf-8") as handle:
    text = handle.read()
if text.count(old) != 1:
    raise SystemExit("expected exactly one CUSTOMER-IN seq 10 line in edge1.conf")
with open(path, "w", encoding="utf-8") as handle:
    handle.write(text.replace(old, new, 1))
PY
}

part1() {
  banner 1 "Problem and pitch"
  echo "Title card: ChangeTwin — generate the checks, then test the tests."
  echo "Subtitle:   ticket + config diff + topology -> validated pre-production checks."
  pause "title card"

  echo
  echo "Pipeline: Nexus proposes -> deterministic policy + baseline filter"
  echo "          -> Netdryrun executes -> human approves"
  pause "pipeline"

  echo
  echo "Pitch: Netdryrun checks what you ask it to check."
  echo "       ChangeTwin writes what to ask, and proves every check tests something."
  pause "pitch"

  echo
  echo "Ticket and diff beside the generated check specification (case 06 report):"
  run head -n 12 docs/examples/06-safe-report.md
  pause "case 06 ticket and report header"
}

part2() {
  banner 2 "Live demo and cross-topology PR gate"
  ensure_build

  echo
  echo "-- Environment and Nexus checks --"
  run "$BIN" check-env
  pause "environment"

  echo
  echo "-- Live demo: case 06 approved, case 30 caught and fixed --"
  echo "   scripts/demo.sh acquires $LOCK_FILE itself; do not nest another flock."
  run ./scripts/demo.sh
  pause "demo complete"

  echo
  echo "-- Case 06 and case 30 highlights --"
  run grep -nE 'Outcome|SHA-256|Failure|Attempt 1' \
    "$ROOT_DIR/demo-output/safe-report.md" \
    "$ROOT_DIR/demo-output/unsafe-remediated-report.md"
  pause "case 06 approved and case 30 fixed"

  echo
  echo "-- Committed case 30 HTML review card --"
  run ls -l docs/examples/30-caught-and-fixed-review.html
  open_artifact "$ROOT_DIR/docs/examples/30-caught-and-fixed-review.html"
  pause "HTML review card"

  echo
  echo "-- Cross-topology PR gate: temporary git repo with the xt-05 edit --"
  local repo="$WORK_DIR/xt05-repo"
  local pr="$WORK_DIR/xt05-pr.md"
  local html="$WORK_DIR/xt05-review.html"
  local report="$WORK_DIR/xt05-report.md"
  local ticket="Change the customer inbound prefix-list on edge1 to permit 100.64.12.0/23 le 24. Target router(s): edge1."

  run mkdir -p "$repo"
  run cp examples/cross-topo-ospf-bgp/topology.clab.yml "$repo/"
  run cp -R examples/cross-topo-ospf-bgp/configs "$repo/"
  run git -C "$repo" init -q
  run git -C "$repo" config user.name "ChangeTwin Demo"
  run git -C "$repo" config user.email "demo@example.invalid"
  run git -C "$repo" add -A
  run git -C "$repo" commit -q -m "baseline"
  edit_xt05_config "$repo/configs/edge1.conf"
  run git -C "$repo" add -A
  run git -C "$repo" commit -q -m "xt-05: change customer inbound prefix-list on edge1"
  pause "xt-05 commits ready"

  local checkdiff_cmd=(
    flock "$LOCK_FILE" "$BIN" check-diff
    --git-ref HEAD~1..HEAD
    --repo "$repo"
    --ticket "$ticket"
    --policy examples/cross-topo-ospf-bgp/policy.json
    --pr-comment "$pr"
    --html "$html"
  )
  printf '$ %s > %s\n' "$(fmt_cmd "${checkdiff_cmd[@]}")" "$report"
  if [[ "$DRY_RUN" -eq 0 ]]; then
    set +e
    "${checkdiff_cmd[@]}" > "$report"
    local code=$?
    set -e
    echo "check-diff exit code: $code"
  fi
  pause "check-diff finished"

  if [[ "$DRY_RUN" -eq 1 || -f "$pr" ]]; then
    echo
    echo "-- Generated PR comment: verdict, baseline audit, failure, fix, hash --"
    run head -n 22 "$pr"
    run grep -nE 'Netdryrun initial candidate|\[FAIL\]|Netdryrun final candidate|Validated checks SHA-256|fixed_ready_for_human_approval' "$pr"
  fi
  pause "PR comment"

  echo
  echo "-- Committed xt-05 PR comment and HTML review card --"
  run head -n 8 docs/examples/cross-topo-xt05-pr-comment.md
  run grep -nE 'Netdryrun initial candidate|\[FAIL\]|Netdryrun final candidate|Validated checks SHA-256' \
    docs/examples/cross-topo-xt05-pr-comment.md
  run ls -l docs/examples/cross-topo-xt05-review.html
  open_artifact "$ROOT_DIR/docs/examples/cross-topo-xt05-review.html"
  pause "xt-05 review card"

  echo
  echo "-- Offline re-render from the committed xt-05 Result JSON --"
  run "$BIN" render \
    --result benchmarks/results/cross_topo_run2/xt-05-edge1-customer-prefixlist-typo.json \
    --html "$WORK_DIR/xt05-rendered.html" \
    --pr-comment "$WORK_DIR/xt05-rendered.md" \
    --svg "$WORK_DIR/xt05-rendered.svg"
  open_artifact "$WORK_DIR/xt05-rendered.html"
  pause "rendered artifact"
}

part3() {
  banner 3 "Results, standing policy, and honest misses"
  local f
  local scorecards=(
    benchmarks/results/final/corpus_v1_ttt_scorecard.md
    benchmarks/results/policy/corpus_v1_ttt_scorecard.md
    benchmarks/results/ensemble/corpus_v1_ttt_scorecard.md
    benchmarks/results/policy_lint/corpus_v1_ttt_scorecard.md
    benchmarks/results/run_d/corpus_v1_ttt_scorecard.md
    benchmarks/results/final/corpus_v2_ttt_scorecard.md
    benchmarks/results/policy/corpus_v2_ttt_scorecard.md
    benchmarks/results/ensemble/corpus_v2_ttt_scorecard.md
    benchmarks/results/policy_lint/corpus_v2_ttt_scorecard.md
    benchmarks/results/run_d/corpus_v2_ttt_scorecard.md
  )
  for f in "${scorecards[@]}"; do
    echo
    if [[ "$f" == benchmarks/results/run_d/* ]]; then
      echo "-- Run D / final decision logic / $(basename "$f") --"
    else
      echo "-- $(basename "$(dirname "$f")") / $(basename "$f") --"
    fi
    run head -n 11 "$f"
    pause "$(basename "$f")"
  done

  echo
  echo "-- Run D (final decision logic): per-case lines behind the honest-miss discussion --"
  run grep -nE '`(03|12|21|23)-' benchmarks/results/run_d/corpus_v1_ttt_scorecard.md
  echo
  echo "-- Run C (policy + lint): per-case lines behind the honest-miss discussion --"
  run grep -nE '`(03|06|12|21|23|29)-' benchmarks/results/policy_lint/corpus_v1_ttt_scorecard.md
  pause "honest misses"

  echo
  echo "-- Cross-topology scorecards --"
  run cat benchmarks/results/cross_topo_run1/scorecard.md
  pause "cross-topology run 1"
  run cat benchmarks/results/cross_topo_run2/scorecard.md
  pause "cross-topology run 2"
}

part4() {
  banner 4 "How Fireworks Nexus is used"
  ensure_build

  echo
  echo "-- OpenAI-compatible endpoint and model configuration (no secrets) --"
  run cat .env.example
  run grep -rn "api.fireworks.ai" internal/nexus
  pause "endpoint configuration"

  echo
  echo "-- Resolved Nexus models from the benchmark records --"
  run grep -h "Nexus resolved model" \
    benchmarks/results/policy/corpus_v1_ttt_scorecard.md \
    benchmarks/results/ensemble/corpus_v1_ttt_scorecard.md \
    benchmarks/results/policy_lint/corpus_v1_ttt_scorecard.md \
    benchmarks/results/policy/corpus_v2_ttt_scorecard.md \
    benchmarks/results/ensemble/corpus_v2_ttt_scorecard.md
  pause "resolved models"

  echo
  echo "-- Ensemble and plan-prefetch invocation (from README) --"
  run grep -n "ENSEMBLE=auto,glm-latest,kimi-latest" README.md
  run grep -n -A4 "Plan prefetch" README.md
  pause "ensemble and prefetch"

  echo
  echo "-- Nexus CLI status (when installed) --"
  if [[ "$DRY_RUN" -eq 1 ]]; then
    printf '$ nexus claude status\n'
  elif command -v nexus >/dev/null 2>&1; then
    nexus claude status
  else
    echo "(nexus CLI not installed here; skipping 'nexus claude status')"
  fi
  pause "nexus status"

  echo
  echo "Closing card: Generate checks. Test the tests. Catch the change. Keep a human in control."
  echo "Mandatory video phrase: My favorite feature about Fireworks Nexus is..."
}

if [[ "$PART" -eq 0 || "$PART" -eq 1 ]]; then part1; fi
if [[ "$PART" -eq 0 || "$PART" -eq 2 ]]; then part2; fi
if [[ "$PART" -eq 0 || "$PART" -eq 3 ]]; then part3; fi
if [[ "$PART" -eq 0 || "$PART" -eq 4 ]]; then part4; fi
