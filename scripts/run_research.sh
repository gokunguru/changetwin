#!/usr/bin/env bash
# Multi-run variance and Nexus Auto vs single-model comparison passes.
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
RATE_LIMIT_RETRY_SECONDS="${RATE_LIMIT_RETRY_SECONDS:-600}"
V1_ONLY="01,06,12,18,21,23,30"
V2_ONLY="04,05,11,14,18"
COMPARE_ONLY="06,18,21,23,30"

mkdir -p "$OUT_DIR" "$ROOT_DIR/bin"
exec 9>/tmp/changetwin-ablation.lock
if ! flock -n 9; then
  echo "error: another ChangeTwin lab run is active; wait for it to finish" >&2
  exit 1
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

run_pass() {
  local out_name="$1" work_name="$2" base="$3" cases="$4" only="$5"
  echo "[research] $out_name ($only)"
  run_with_nexus_retry "$ROOT_DIR/bin/changetwin" benchmark \
    --base "$base" \
    --cases "$ROOT_DIR/benchmarks/$cases" \
    --out "$OUT_DIR/$out_name.jsonl" \
    --work "/tmp/$work_name" \
    --max-fix 2 \
    --resume \
    --only "$only" | tee "$OUT_DIR/${out_name}_scorecard.md"
}

go build -o "$ROOT_DIR/bin/changetwin" ./cmd/changetwin
run_with_nexus_retry "$ROOT_DIR/bin/changetwin" ping-nexus

for pass in 2 3; do
  run_pass "variance_pass${pass}_v1" "changetwin-variance-pass${pass}-v1" \
    "$V1_BASE" corpus_v1.json "$V1_ONLY"
  run_pass "variance_pass${pass}_v2" "changetwin-variance-pass${pass}-v2" \
    "$V2_BASE" corpus_v2.json "$V2_ONLY"
done

export FIREWORKS_MODEL="accounts/fireworks/models/deepseek-v4p1-flash-1214"
run_pass "v1_deepseek_subset" "changetwin-v1-deepseek-subset" \
  "$V1_BASE" corpus_v1.json "$COMPARE_ONLY"

echo "Research passes complete; results saved in $OUT_DIR"
