#!/usr/bin/env bash
# Run ChangeTwin live LLM benchmarks (--raw ablation vs "test-the-tests")
# across corpus_v1 and corpus_v2 with resumable JSONL logs and scorecards.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ -f ".env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source ".env"
  set +a
fi

NETDRYRUN_DIR="${NETDRYRUN_DIR:-$HOME/workspace/Netdryrun}"
V1_BASE="${V1_BASE:-$NETDRYRUN_DIR/corpus/base}"
V2_BASE="${V2_BASE:-$NETDRYRUN_DIR/corpus/v2/base}"
OUT_DIR="${OUT_DIR:-$ROOT_DIR/benchmarks/results}"
MAX_FIX="${MAX_FIX:-2}"
RATE_LIMIT_RETRY_SECONDS="${RATE_LIMIT_RETRY_SECONDS:-600}"
POLICY_FILE="${POLICY_FILE:-}"
ENSEMBLE="${ENSEMBLE:-}"
PREFETCH="${PREFETCH:-0}"
SKIP_RAW="${SKIP_RAW:-0}"
WORK_PREFIX="${WORK_PREFIX:-/tmp/changetwin-bench}"
ONLY_CASES=""
SKIP_V2=0

usage() {
  cat << 'EOF'
Usage: scripts/run_ablation.sh [options]

Options:
  --only <ids>     Comma-separated case prefixes (e.g. 06,18,21,23,30)
  --smoke          Shorthand for --only 06,18,21,23,30 --skip-v2
  --skip-v2        Only run corpus_v1 (--raw vs test-the-tests)
  --max-fix <n>    Max bounded config-fix attempts for test-the-tests (default: 2)
  -h, --help       Show this help

Environment:
  RATE_LIMIT_RETRY_SECONDS  Sleep between HTTP 429 resume retries (default: 600)
  OUT_DIR                   Where JSONL logs and scorecards go (default: benchmarks/results)
  POLICY_FILE               Standing-policy JSON compiled into protection checks (e.g. benchmarks/corpus_policy.json)
  ENSEMBLE                  Comma-separated Nexus models planned in parallel and merged (e.g. auto,glm-latest,kimi-latest)
  PREFETCH                  Plan N upcoming cases on Nexus while the lab runs the current one (default: 0)
  SKIP_RAW                  1 = skip the corpus_v1 --raw ablation
  WORK_PREFIX               Lab work directory prefix (default: /tmp/changetwin-bench)
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --only)
      ONLY_CASES="${2:-}"
      shift 2
      ;;
    --smoke)
      ONLY_CASES="06,18,21,23,30"
      SKIP_V2=1
      shift
      ;;
    --skip-v2)
      SKIP_V2=1
      shift
      ;;
    --max-fix)
      MAX_FIX="${2:-2}"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

mkdir -p "$OUT_DIR" "$ROOT_DIR/bin"
LOCK_FILE="/tmp/changetwin-ablation.lock"
if command -v flock >/dev/null 2>&1; then
  exec 9>"$LOCK_FILE"
  if ! flock -n 9; then
    echo "error: another ChangeTwin benchmark is already running on this host (check: tmux attach -t bench)" >&2
    exit 1
  fi
fi

run_with_nexus_retry() {
  while true; do
    set +e
    "$@"
    status=$?
    set -e
    if [[ "$status" -eq 0 ]]; then
      return 0
    fi
    if [[ "$status" -ne 10 ]]; then
      return "$status"
    fi
    printf 'Fireworks rate limit reached at %s; sleeping %ss before --resume retry\n' \
      "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" "$RATE_LIMIT_RETRY_SECONDS" >&2
    sleep "$RATE_LIMIT_RETRY_SECONDS"
  done
}

echo "[1/5] Building bin/changetwin..."
go build -o "$ROOT_DIR/bin/changetwin" ./cmd/changetwin

echo "[2/5] Checking environment and Fireworks Nexus connectivity..."
"$ROOT_DIR/bin/changetwin" check-env
run_with_nexus_retry "$ROOT_DIR/bin/changetwin" ping-nexus

if [[ ! -d "$V1_BASE" ]]; then
  echo "error: Netdryrun v1 base lab directory not found at $V1_BASE" >&2
  exit 1
fi

ONLY_ARGS=()
if [[ -n "$ONLY_CASES" ]]; then
  ONLY_ARGS=(--only "$ONLY_CASES")
fi
EXTRA_ARGS=(--prefetch "$PREFETCH")
if [[ -n "$POLICY_FILE" ]]; then
  EXTRA_ARGS+=(--policy "$POLICY_FILE")
fi
if [[ -n "$ENSEMBLE" ]]; then
  EXTRA_ARGS+=(--ensemble "$ENSEMBLE")
fi
mkdir -p "$OUT_DIR"

if [[ "$SKIP_RAW" -eq 1 ]]; then
  echo "[3/5] Skipping corpus_v1 RAW ablation (SKIP_RAW=1)."
else
echo "[3/5] Running corpus_v1 RAW ablation (--raw, --max-fix 0)..."
run_with_nexus_retry "$ROOT_DIR/bin/changetwin" benchmark \
  --base "$V1_BASE" \
  --cases "$ROOT_DIR/benchmarks/corpus_v1.json" \
  --out "$OUT_DIR/corpus_v1_raw.jsonl" \
  --work "$WORK_PREFIX-v1-raw" \
  --raw \
  --max-fix 0 \
  --resume \
  "${EXTRA_ARGS[@]}" \
  ${ONLY_ARGS[@]+"${ONLY_ARGS[@]}"} | tee "$OUT_DIR/corpus_v1_raw_scorecard.md"
fi

echo "[4/5] Running corpus_v1 Test-the-Tests (--max-fix $MAX_FIX)..."
run_with_nexus_retry "$ROOT_DIR/bin/changetwin" benchmark \
  --base "$V1_BASE" \
  --cases "$ROOT_DIR/benchmarks/corpus_v1.json" \
  --out "$OUT_DIR/corpus_v1_ttt.jsonl" \
  --work "$WORK_PREFIX-v1-ttt" \
  --max-fix "$MAX_FIX" \
  --resume \
  "${EXTRA_ARGS[@]}" \
      ${ONLY_ARGS[@]+"${ONLY_ARGS[@]}"} | tee "$OUT_DIR/corpus_v1_ttt_scorecard.md"

if [[ "$SKIP_V2" -eq 0 ]]; then
  if [[ ! -d "$V2_BASE" ]]; then
    echo "warn: Netdryrun v2 base lab directory not found at $V2_BASE, skipping v2" >&2
  else
    echo "[5/5] Running corpus_v2 Test-the-Tests (--max-fix $MAX_FIX)..."
    run_with_nexus_retry "$ROOT_DIR/bin/changetwin" benchmark \
      --base "$V2_BASE" \
      --cases "$ROOT_DIR/benchmarks/corpus_v2.json" \
      --out "$OUT_DIR/corpus_v2_ttt.jsonl" \
      --work "$WORK_PREFIX-v2-ttt" \
      --max-fix "$MAX_FIX" \
      --resume \
      "${EXTRA_ARGS[@]}" \
      ${ONLY_ARGS[@]+"${ONLY_ARGS[@]}"} | tee "$OUT_DIR/corpus_v2_ttt_scorecard.md"
  fi
else
  echo "[5/5] Skipping corpus_v2 (--skip-v2)."
fi

echo "Done! Scorecards and JSONL logs saved in $OUT_DIR"
