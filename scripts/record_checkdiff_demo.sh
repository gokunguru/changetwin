#!/usr/bin/env bash
# Record the real check-diff PR-gate flow on the cross-topology xt-05 case.
# Builds a temporary git repository from examples/cross-topo-ospf-bgp (baseline
# commit + xt-05 edit commit), runs changetwin check-diff over HEAD~1..HEAD under
# the shared lab lock, and prints the head of the generated PR comment.
#
# Usage:
#   asciinema rec --overwrite --idle-time-limit 2 \
#     -c "bash scripts/record_checkdiff_demo.sh" docs/demo-checkdiff.cast
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# Neutral prompt; never enable tracing or echo environment values.
export PS1='$ '
unset HISTFILE 2>/dev/null || true

# Load the Fireworks API key silently from the first available env file.
for env_file in "${CHANGETWIN_ENV:-}" "$ROOT_DIR/.env" "$HOME/workspace/changetwin/.env"; do
  if [[ -n "$env_file" && -f "$env_file" ]]; then
    set -a
    # shellcheck disable=SC1090
    source "$env_file"
    set +a
    break
  fi
done

REPO_DIR="$(mktemp -d /tmp/changetwin-checkdiff-demo.XXXXXX)"
trap 'rm -rf "$REPO_DIR"' EXIT

cp examples/cross-topo-ospf-bgp/topology.clab.yml "$REPO_DIR/"
cp -R examples/cross-topo-ospf-bgp/configs "$REPO_DIR/"

git -C "$REPO_DIR" init -q
git -C "$REPO_DIR" config user.name "ChangeTwin Demo"
git -C "$REPO_DIR" config user.email "demo@example.invalid"
git -C "$REPO_DIR" add -A
git -C "$REPO_DIR" commit -q -m "baseline"

python3 - "$REPO_DIR/configs/edge1.conf" <<'PY'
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

git -C "$REPO_DIR" add -A
git -C "$REPO_DIR" commit -q -m "xt-05: change customer inbound prefix-list on edge1"

go build -o "$ROOT_DIR/bin/changetwin" ./cmd/changetwin

TICKET="Change the customer inbound prefix-list on edge1 to permit 100.64.12.0/23 le 24. Target router(s): edge1."
rm -f /tmp/x.md /tmp/x.html

echo '$ ./bin/changetwin check-diff --git-ref HEAD~1..HEAD --repo <tmp-repo> \'
echo '    --ticket "Change the customer inbound prefix-list on edge1 to permit 100.64.12.0/23 le 24. Target router(s): edge1." \'
echo '    --policy examples/cross-topo-ospf-bgp/policy.json --pr-comment /tmp/x.md --html /tmp/x.html'

set +e
flock /tmp/changetwin-ablation.lock ./bin/changetwin check-diff \
  --git-ref HEAD~1..HEAD \
  --repo "$REPO_DIR" \
  --ticket "$TICKET" \
  --policy examples/cross-topo-ospf-bgp/policy.json \
  --pr-comment /tmp/x.md \
  --html /tmp/x.html > "$REPO_DIR/report.md"
code=$?
set -e
echo "check-diff exit code: $code"
echo
echo "--- PR comment (head) ---"
head -n 22 /tmp/x.md
