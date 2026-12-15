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

# Curated spoiler-free change tickets for cases whose upstream corpus title reveals
# the verdict, bug cause, or evaluation outcome.
NEUTRAL_TICKETS = {
    # v1 corpus
    "13-upstream-asn-typo": "Update upstream BGP neighbor ASN configuration on pe1.",
    "15-customer-prefix-typo": "Update CUSTOMER-IN prefix-list entry on pe1.",
    "16-upstream-export-deny-all": "Update TO-UPSTREAM export route-map on pe1.",
    "21-customer-max-prefix-removed": "Update customer ce1 BGP neighbor options on pe1.",
    "22-customer-hijack-blocked": "Customer ce1 begins advertising 8.8.8.0/24; verify customer and transit/peer routing invariants.",
    "23-fat-finger-third-party-origin": "Apply requested BGP network advertisement change on pe1.",
    "25-aggregate-typo": "Update BGP aggregate network statement on pe1.",
    "26-peer-export-permit-before-filter": "Insert route-map clause in TO-PEER on pe2.",
    "27-local-asn-typo": "Update BGP neighbor session configuration on pe2.",
    "28-customer-import-policy-removed": "Modify pe1 inbound route-map attachment for customer ce1.",
    "30-peer-import-filter-removed": "Switch peer1 inbound route-map configuration on pe2.",
    # v2 corpus
    "03-test-prefix-left-in-config": "Apply requested BGP network statement update on pe1.",
    "04-redundant-aggregate-typo": "Configure redundant BGP aggregate advertisement 192.0.12.0/24 on pe2.",
    "05-customer-max-prefix-removed": "Update customer ce1 BGP neighbor options on pe1.",
    "06-peer-import-filter-permit-all": "Switch peer1 inbound route-map configuration on pe2.",
    "11-customer-max-prefix-warning-only": "Adjust customer ce1 BGP neighbor maximum-prefix mode on pe1.",
    "13-upstream-routes-tagged-as-customer": "Update FROM-UPSTREAM import route-map community tagging on pe1.",
    "18-aggregate-discard-route-removed": "Remove static discard route 192.0.2.0/24 on pe1.",
}

SPOILER_WORDS = (
    "accidentally",
    "fat-finger",
    "hijack",
    "broken",
    "wrong",
    "mistake",
    "mistyped",
    "copy-paste",
    "error",
    "left over",
    "forgot",
    "oops",
    "typo",
    "rejects",
    "denies everything",
    "blocks it",
)


def neutralize_ticket(case_id: str, title: str, edits: list[dict]) -> tuple[str, bool]:
    """Return a clean, spoiler-free change ticket without leaking case slugs or ground truth."""
    if case_id in NEUTRAL_TICKETS:
        return NEUTRAL_TICKETS[case_id], True

    nodes = sorted({e.get("node", "") for e in edits if e.get("node")})
    lower = title.lower()
    if any(w in lower for w in SPOILER_WORDS):
        target = ", ".join(nodes) or "target router(s)"
        return f"Requested BGP/routing configuration change on {target}; apply diff and validate routing policy.", True

    target = ", ".join(nodes) or "none"
    return f"{title.strip()}. Target router(s): {target}.", False


def main() -> None:
    if len(sys.argv) != 3:
        raise SystemExit("Usage: export_corpus.py <corpus/cases dir> <output.json>")

    cases_dir = Path(sys.argv[1])
    out_path = Path(sys.argv[2])
    out_path.parent.mkdir(parents=True, exist_ok=True)

    exported = []
    neutralized = []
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

        ticket, was_neutralized = neutralize_ticket(data["id"], data.get("title", ""), edits)
        if was_neutralized:
            neutralized.append(data["id"])

        exported.append({
            "id": data["id"],
            "category": data.get("category", ""),
            "ticket": ticket,
            "expected": data["expected"],
            "edits": edits,
        })

    out_path.write_text(json.dumps(exported, indent=2) + "\n", encoding="utf-8")
    print(f"Exported {len(exported)} cases -> {out_path}")
    if neutralized:
        print(f"Neutralized {len(neutralized)} ticket(s): {', '.join(neutralized)}")


if __name__ == "__main__":
    main()
