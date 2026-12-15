#!/usr/bin/env python3
"""Export Netdryrun corpus YAML cases into ChangeTwin JSON without leaking expected/rationale spoilers.

Usage (on VPS):
    python3 scripts/export_corpus.py ~/workspace/Netdryrun/corpus/cases benchmarks/corpus_v1.json
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

try:
    import yaml  # PyYAML is installed alongside netdryrun
except ImportError as exc:  # pragma: no cover
    raise SystemExit(f"PyYAML is required: {exc}")

SPOILER_WORDS = (
    "accidentally",
    "fat-finger",
    "hijack",
    "broken",
    "wrong",
    "mistake",
    "forgot",
    "oops",
)


def neutralize_ticket(case_id: str, title: str, edits: list[dict]) -> tuple[str, bool]:
    """Turn a case title + touched nodes into a neutral change ticket stub."""
    nodes = sorted({e.get("node", "") for e in edits if e.get("node")})
    lower = title.lower()
    spoiled = any(w in lower for w in SPOILER_WORDS)
    if spoiled:
        ticket = f"Requested BGP/routing configuration change on {', '.join(nodes) or 'target router(s)'} (case {case_id}: apply diff and verify routing policy invariants)."
    else:
        ticket = f"{title.strip()}. Target router(s): {', '.join(nodes) or 'unspecified'}."
    return ticket, spoiled


def main() -> None:
    if len(sys.argv) != 3:
        raise SystemExit("Usage: export_corpus.py <corpus/cases dir> <output.json>")

    cases_dir = Path(sys.argv[1])
    out_path = Path(sys.argv[2])
    out_path.parent.mkdir(parents=True, exist_ok=True)

    exported = []
    flagged = []
    for yml_path in sorted(cases_dir.glob("*.yml")):
        data = yaml.safe_load(yml_path.read_text(encoding="utf-8"))
        edits = []
        for e in data.get("edits", []):
            item = {"node": e["node"]}
            if "replace" in e:
                item["replace"] = e["replace"]
                item["with"] = e.get("with", "")
            elif "append" in e:
                item["append"] = e["append"]
            edits.append(item)

        ticket, spoiled = neutralize_ticket(data["id"], data.get("title", ""), edits)
        if spoiled:
            flagged.append(data["id"])

        exported.append({
            "id": data["id"],
            "category": data.get("category", ""),
            "ticket": ticket,
            "expected": data["expected"],
            "edits": edits,
        })

    out_path.write_text(json.dumps(exported, indent=2) + "\n", encoding="utf-8")
    print(f"Exported {len(exported)} cases -> {out_path}")
    if flagged:
        print(f"Auto-neutralized {len(flagged)} spoiled titles: {', '.join(flagged)}")


if __name__ == "__main__":
    main()
