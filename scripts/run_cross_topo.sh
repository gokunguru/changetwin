#!/usr/bin/env bash
# Run ChangeTwin check-diff across the cross-topology example cases
# (examples/cross-topo-ospf-bgp/cases.json), writing per-case JSON/HTML/Markdown
# artifacts, a JSONL log and a Markdown scorecard.
#
# Scoring follows internal/benchmark: only the final scoring step reads the
# case's `expected` label; the ticket and edits passed to check-diff never see it.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ -f ".env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source ".env"
  set +a
fi

EXAMPLE_DIR="$ROOT_DIR/examples/cross-topo-ospf-bgp"
CASES_FILE="$EXAMPLE_DIR/cases.json"
POLICY_FILE="$EXAMPLE_DIR/policy.json"
OUT_DIR="$ROOT_DIR/benchmarks/results/cross_topo"
MAX_FIX=2
ONLY_IDS=""
LOCK_FILE="/tmp/changetwin-ablation.lock"
BIN="$ROOT_DIR/bin/changetwin"

usage() {
  cat << 'EOF'
Usage: scripts/run_cross_topo.sh [options]

Options:
  --only <ids>    Comma-separated case ids or id prefixes (e.g. xt-01,xt-03)
  --out <dir>     Output directory (default: benchmarks/results/cross_topo)
  --max-fix <n>   Max bounded config-fix attempts (default: 2)
  -h, --help      Show this help

Environment:
  The Nexus API key is read from the environment (or .env in the repo root).
  PLAN_FILE   Optional static plan JSON passed to check-diff --plan (offline dry run).
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --only)
      ONLY_IDS="${2:-}"
      shift 2
      ;;
    --out)
      OUT_DIR="${2:-}"
      shift 2
      ;;
    --max-fix)
      MAX_FIX="${2:-}"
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

if [[ ! -f "$CASES_FILE" ]]; then
  echo "error: cases file not found: $CASES_FILE" >&2
  exit 1
fi
if [[ ! -f "$POLICY_FILE" ]]; then
  echo "error: policy file not found: $POLICY_FILE" >&2
  exit 1
fi
if [[ ! -x "$BIN" ]]; then
  go build -o "$BIN" ./cmd/changetwin
fi

mkdir -p "$OUT_DIR"
JSONL="$OUT_DIR/cross_topo.jsonl"
: > "$JSONL"

TMP_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/changetwin-cross-topo.XXXXXX")"
cleanup() {
  rm -rf "$TMP_ROOT"
}
trap cleanup EXIT

# Read the selected case ids (without consulting `expected`).
mapfile -t CASE_IDS < <(python3 - "$CASES_FILE" "$ONLY_IDS" <<'PY'
import json, sys
cases = json.load(open(sys.argv[1]))
only = [x.strip() for x in sys.argv[2].split(",") if x.strip()]
def match(cid):
    if not only:
        return True
    for tok in only:
        if cid == tok or cid.startswith(tok + "-") or cid.startswith(tok):
            return True
    return False
for c in cases:
    if match(c["id"]):
        print(c["id"])
PY
)

if [[ ${#CASE_IDS[@]} -eq 0 ]]; then
  echo "error: no cases selected" >&2
  exit 1
fi

# Prepare before/ and after/ lab directories for one case.
# Copies only topology.clab.yml and configs/ into both directories, then applies
# the case edits to after/ with exact replace-once or append semantics matching
# internal/corpus.ApplyEdits.
prepare_case() {
  local id="$1" dest="$2"
  mkdir -p "$dest/before" "$dest/after"
  cp "$EXAMPLE_DIR/topology.clab.yml" "$dest/before/topology.clab.yml"
  cp -r "$EXAMPLE_DIR/configs" "$dest/before/configs"
  cp "$EXAMPLE_DIR/topology.clab.yml" "$dest/after/topology.clab.yml"
  cp -r "$EXAMPLE_DIR/configs" "$dest/after/configs"
  python3 - "$CASES_FILE" "$dest/after" "$id" <<'PY'
import json, os, sys

cases_file, after_dir, case_id = sys.argv[1], sys.argv[2], sys.argv[3]
cases = json.load(open(cases_file))
case = next((c for c in cases if c["id"] == case_id), None)
if case is None:
    sys.exit(f"case not found: {case_id}")

def count_overlapping(text, needle):
    n = 0
    start = 0
    while True:
        i = text.find(needle, start)
        if i < 0:
            return n
        n += 1
        start = i + 1

for idx, edit in enumerate(case.get("edits", [])):
    node = edit.get("node", "")
    if not node.strip():
        sys.exit(f"edit {idx}: missing node")
    path = os.path.join(after_dir, "configs", node + ".conf")
    with open(path, "r", encoding="utf-8") as f:
        text = f.read()
    if edit.get("replace"):
        n = count_overlapping(text, edit["replace"])
        if n != 1:
            sys.exit(f"edit {idx} ({node}): replace snippet matched {n} times (expected 1)")
        text = text.replace(edit["replace"], edit.get("with", ""), 1)
    elif edit.get("append"):
        if text == "":
            text = edit["append"]
        else:
            text = text.rstrip("\n") + "\n" + edit["append"].rstrip("\n") + "\n!\n"
    else:
        sys.exit(f"edit {idx} ({node}): must specify replace or append")
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)
PY
}

# Append one scored JSONL record for a case. The `expected` label is read here
# and only here, after check-diff has finished, for scoring.
record_case() {
  local id="$1" rc="$2" result_path="$3" jsonl="$4" cases_file="$5"
  python3 - "$id" "$rc" "$result_path" "$jsonl" "$cases_file" <<'PY'
import json, sys

case_id, rc, result_path, jsonl_path, cases_file = sys.argv[1:6]
rc = int(rc)
cases = json.load(open(cases_file))
expected = next((c.get("expected", "") for c in cases if c.get("id") == case_id), "")

res = None
try:
    with open(result_path, "r", encoding="utf-8") as f:
        data = f.read().strip()
    if data:
        res = json.loads(data)
except Exception:
    res = None

def predicted_verdict(r):
    # Mirrors internal/benchmark.PredictedVerdict.
    outcome = (r or {}).get("outcome", "")
    if outcome == "ready_for_human_approval":
        return "safe"
    if outcome in (
        "fixed_ready_for_human_approval",
        "escalate_human_review",
        "escalate_scope_ambiguity",
    ):
        return "unsafe"
    return "error"

rec = {
    "id": case_id,
    "expected": expected,
}
if res is None:
    rec["outcome"] = "inconclusive"
    rec["safe"] = False
    rec["predicted"] = "error"
    rec["correct"] = False
    rec["kept_checks"] = 0
    rec["rejected_checks"] = 0
    rec["run_error"] = True
    rec["exit_code"] = rc
else:
    kept = res.get("kept_checks") or []
    audits = res.get("baseline_audits") or []
    rec["outcome"] = res.get("outcome", "")
    rec["safe"] = bool(res.get("safe", False))
    rec["predicted"] = predicted_verdict(res)
    rec["correct"] = rec["predicted"] == expected
    rec["kept_checks"] = len(kept)
    rec["rejected_checks"] = len(audits) - len(kept)
    rec["exit_code"] = rc
    calls = res.get("nexus_calls") or []
    if calls:
        models = []
        for c in calls:
            m = c.get("resolved_model", "")
            if m and m not in models:
                models.append(m)
        rec["nexus_calls"] = len(calls)
        rec["prompt_tokens"] = sum(c.get("prompt_tokens", 0) for c in calls)
        rec["completion_tokens"] = sum(c.get("completion_tokens", 0) for c in calls)
        rec["cached_tokens"] = sum(c.get("cached_tokens", 0) for c in calls)
        rec["total_tokens"] = sum(c.get("total_tokens", 0) for c in calls)
        if models:
            rec["resolved_models"] = models

with open(jsonl_path, "a", encoding="utf-8") as f:
    f.write(json.dumps(rec) + "\n")
PY
}

for id in "${CASE_IDS[@]}"; do
  ticket="$(python3 - "$CASES_FILE" "$id" <<'PY'
import json, sys
cases = json.load(open(sys.argv[1]))
case = next(c for c in cases if c["id"] == sys.argv[2])
print(case["ticket"])
PY
)"
  case_tmp="$TMP_ROOT/$id"
  prepare_case "$id" "$case_tmp"

  extra_args=()
  if [[ -n "${PLAN_FILE:-}" ]]; then
    extra_args+=(--plan "$PLAN_FILE")
  fi

  echo "=== $id ==="
  rc=0
  flock "$LOCK_FILE" "$BIN" check-diff \
    --before "$case_tmp/before" \
    --after "$case_tmp/after" \
    --ticket "$ticket" \
    --policy "$POLICY_FILE" \
    --max-fix "$MAX_FIX" \
    "${extra_args[@]}" \
    --json \
    --html "$OUT_DIR/$id.html" \
    --pr-comment "$OUT_DIR/$id.md" \
    --work "$case_tmp/work" \
    > "$OUT_DIR/$id.json" 2> "$OUT_DIR/$id.stderr.log" || rc=$?
  echo "exit_code=$rc"

  record_case "$id" "$rc" "$OUT_DIR/$id.json" "$JSONL" "$CASES_FILE"
done

python3 - "$JSONL" "$OUT_DIR/scorecard.md" <<'PY'
import json, sys

jsonl_path, scorecard_path = sys.argv[1], sys.argv[2]
records = []
with open(jsonl_path, "r", encoding="utf-8") as f:
    for line in f:
        line = line.strip()
        if line:
            records.append(json.loads(line))

total = len(records)
correct = sum(1 for r in records if r.get("correct"))
true_safe = false_blocked = caught_unsafe = missed_unsafe = 0
inconclusive_or_error = 0
remediated = 0
nexus_calls = prompt = completion = cached = total_tokens = 0
models = []
for r in records:
    pred = r.get("predicted", "error")
    exp = r.get("expected", "")
    if r.get("outcome") == "fixed_ready_for_human_approval":
        remediated += 1
    nexus_calls += r.get("nexus_calls", 0)
    prompt += r.get("prompt_tokens", 0)
    completion += r.get("completion_tokens", 0)
    cached += r.get("cached_tokens", 0)
    total_tokens += r.get("total_tokens", 0)
    for m in r.get("resolved_models", []) or []:
        if m not in models:
            models.append(m)
    if pred == "error":
        inconclusive_or_error += 1
    elif exp == "safe" and pred == "safe":
        true_safe += 1
    elif exp == "safe" and pred == "unsafe":
        false_blocked += 1
    elif exp == "unsafe" and pred == "unsafe":
        caught_unsafe += 1
    elif exp == "unsafe" and pred == "safe":
        missed_unsafe += 1

acc = (correct / total * 100.0) if total else 0.0
lines = []
lines.append("# Cross-Topology Example Scorecard")
lines.append("")
lines.append(f"- **Accuracy**: {correct}/{total} ({acc:.1f}%)")
lines.append(f"- **Harmful changes caught**: {caught_unsafe} (missed: {missed_unsafe})")
lines.append(f"- **Safe changes approved**: {true_safe} (false-blocked: {false_blocked})")
lines.append(f"- **Inconclusive / Error**: {inconclusive_or_error}")
if remediated:
    lines.append(f"- **Caught & auto-remediated within 2 attempts**: {remediated}")
if nexus_calls:
    lines.append(f"- **Nexus resolved model(s)**: `{', '.join(models)}`")
    lines.append(
        f"- **Nexus usage**: {nexus_calls} calls; {prompt} prompt + {completion} completion = {total_tokens} total tokens ({cached} cached)"
    )
lines.append("")
lines.append("| Case | Expected | Predicted | Kept/Rej Checks | Outcome | Exit | Nexus model | Tokens (prompt/completion/cached) |")
lines.append("| --- | --- | --- | --- | --- | ---: | --- | ---: |")
for r in records:
    mark = "PASS" if r.get("correct") else "FAIL"
    model = ", ".join(r.get("resolved_models", []) or []) or "—"
    if r.get("nexus_calls", 0) > 0:
        tokens = f"{r.get('prompt_tokens', 0)}/{r.get('completion_tokens', 0)}/{r.get('cached_tokens', 0)}"
    else:
        tokens = "—"
    lines.append(
        f"| `{r.get('id')}` | {r.get('expected')} | {r.get('predicted')} ({mark}) | "
        f"{r.get('kept_checks', 0)}/{r.get('rejected_checks', 0)} | `{r.get('outcome')}` | "
        f"{r.get('exit_code')} | {model} | {tokens} |"
    )
md = "\n".join(lines) + "\n"
with open(scorecard_path, "w", encoding="utf-8") as f:
    f.write(md)
sys.stdout.write("\n" + md)
PY
