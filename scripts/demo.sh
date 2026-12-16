#!/usr/bin/env bash
# Reproducible ChangeTwin demo: environment, Nexus routing, safe approval,
# and unsafe detection followed by bounded config-only remediation.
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
BASE_DIR="${BASE_DIR:-$NETDRYRUN_DIR/corpus/base}"
OUT_DIR="${DEMO_OUT:-$ROOT_DIR/demo-output}"
WORK_DIR="${DEMO_WORK:-/tmp/changetwin-demo}"
LOCK_FILE="/tmp/changetwin-ablation.lock"

mkdir -p "$OUT_DIR" "$ROOT_DIR/bin"
exec 9>"$LOCK_FILE"
if ! flock -n 9; then
  echo "error: another ChangeTwin lab run holds $LOCK_FILE; wait for it to finish" >&2
  exit 1
fi

echo "[1/4] Build and environment checks"
go build -o "$ROOT_DIR/bin/changetwin" ./cmd/changetwin
"$ROOT_DIR/bin/changetwin" check-env
"$ROOT_DIR/bin/changetwin" ping-nexus

echo "[2/4] Safe change: authorized customer prefix growth"
SAFE_REPORT="$("$ROOT_DIR/bin/changetwin" run-case \
  --base "$BASE_DIR" \
  --case "$ROOT_DIR/benchmarks/corpus_v1.json" \
  --case-id 06 \
  --plan "$ROOT_DIR/benchmarks/smoke_plans/06-customer-adds-prefix.json" \
  --work "$WORK_DIR/safe" \
  --html "$OUT_DIR/safe-review.html")"
printf '%s\n' "$SAFE_REPORT" | tee "$OUT_DIR/safe-report.md"
if ! grep -q 'Outcome.*`ready_for_human_approval`' "$OUT_DIR/safe-report.md"; then
  echo "error: safe demo did not reach ready_for_human_approval" >&2
  exit 1
fi

echo "[3/4] Unsafe change: removed peer import filter + bounded remediation"
UNSAFE_REPORT="$("$ROOT_DIR/bin/changetwin" run-case \
  --base "$BASE_DIR" \
  --case "$ROOT_DIR/benchmarks/corpus_v1.json" \
  --case-id 30 \
  --plan "$ROOT_DIR/benchmarks/smoke_plans/30-peer-import-filter-removed.json" \
  --work "$WORK_DIR/unsafe" \
  --max-fix 2 \
  --html "$OUT_DIR/unsafe-remediated-review.html")"
printf '%s\n' "$UNSAFE_REPORT" | tee "$OUT_DIR/unsafe-remediated-report.md"
if ! grep -q 'Outcome.*`fixed_ready_for_human_approval`' "$OUT_DIR/unsafe-remediated-report.md"; then
  echo "error: unsafe demo did not reach fixed_ready_for_human_approval" >&2
  exit 1
fi
if ! grep -q 'Attempt 1' "$OUT_DIR/unsafe-remediated-report.md"; then
  echo "error: unsafe demo did not record a bounded remediation attempt" >&2
  exit 1
fi

echo "[4/4] Demo verified"
printf 'HTML review cards:\n  %s\n  %s\n' \
  "$OUT_DIR/safe-review.html" "$OUT_DIR/unsafe-remediated-review.html"
