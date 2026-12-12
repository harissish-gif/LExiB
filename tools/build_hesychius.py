#!/usr/bin/env python3
"""Build the attributed Wikisource Hesychius supplement (Python standard library).

Every explicit MediaWiki definition-list header is retained. The source is a
versioned community transcription, not a claimed transcription of a named
critical edition. No spelling correction or grammatical inference is performed.
"""
from __future__ import annotations

import argparse
from collections import Counter
import concurrent.futures
import gzip
import hashlib
import json
from pathlib import Path
import re
import urllib.parse
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
LICENSE_URL = "https://creativecommons.org/licenses/by-sa/4.0/"
API_URL = "https://el.wikisource.org/w/api.php"
EDITION = "Γλώσσαι — ψηφιακή μεταγραφή Βικιθήκης (24 γράμματα, συγκεκριμένες αναθεωρήσεις)"
HEAD = re.compile(r"^\s*;(?P<head>.*)$")
CATEGORY = re.compile(r"^\s*\[\[(?:Κατηγορία|Category):[^\n]*\]\]\s*$", re.IGNORECASE)

PINNED_SOURCES = json.loads(r'''
[
  {
    "code": "alpha",
    "letter": "Α",
    "title": "Γλώσσαι/Α",
    "revid": 162634,
    "timestamp": "2025-11-28T09:33:47Z",
    "sha256": "e34abd9380f63eb9d5c320f27c43ff7c0901c2ef69deb8be7fb2b40a6e2c8d9a",
    "sourceFile": "alpha.wiki",
    "explicitHeaders": 8963
  },
  {
    "code": "beta",
    "letter": "Β",
    "title": "Γλώσσαι/Β",
    "revid": 162635,
    "timestamp": "2025-11-28T09:33:59Z",
    "sha256": "8bb3d2496e00ddc79ea6e10a346b702f41907b2358c41671ff0a738893c8c6af",
    "sourceFile": "beta.wiki",
    "explicitHeaders": 1404
  },
  {
    "code": "gamma",
    "letter": "Γ",
    "title": "Γλώσσαι/Γ",
    "revid": 162636,
    "timestamp": "2025-11-28T09:34:07Z",
    "sha256": "637554fa8201320421d54a4bce75015ad0e8f18e213c3f3e9af48acd45318890",
    "sourceFile": "gamma.wiki",
    "explicitHeaders": 1042
  },
  {
    "code": "delta",
    "letter": "Δ",
    "title": "Γλώσσαι/Δ",
    "revid": 162637,
    "timestamp": "2025-11-28T09:34:16Z",
    "sha256": "79593ae4548d7e68b42e4ac48ed9c982f6fcb64fa507ad2a9b67f1df41349f91",
    "sourceFile": "delta.wiki",
    "explicitHeaders": 2670
  },
  {
    "code": "epsilon",
    "letter": "Ε",
    "title": "Γλώσσαι/Ε",
    "revid": 162638,
    "timestamp": "2025-11-28T09:34:27Z",
    "sha256": "54af72f0d27948a4d254bf69efe3697dda1ed835fa56349f59f873c25c973d81",
    "sourceFile": "epsilon.wiki",
    "explicitHeaders": 7736
  },
  {
    "code": "zeta",
    "letter": "Ζ",
    "title": "Γλώσσαι/Ζ",
    "revid": 162639,
    "timestamp": "2025-11-28T09:34:37Z",
    "sha256": "dcecc5ab8060bd7be4ccdfe601abc3667a70e17c68d222a5949fca7d2addb5c3",
    "sourceFile": "zeta.wiki",
    "explicitHeaders": 269
  },
  {
    "code": "eta",
    "letter": "Η",
    "title": "Γλώσσαι/Η",
    "revid": 162640,
    "timestamp": "2025-11-28T09:34:47Z",
    "sha256": "d2f5cbf369d5398c5042c408427b35d8d77a240841c6362ab6b4fecf45ab64de",
    "sourceFile": "eta.wiki",
    "explicitHeaders": 1032
  },
  {
    "code": "theta",
    "letter": "Θ",
    "title": "Γλώσσαι/Θ",
    "revid": 162641,
    "timestamp": "2025-11-28T09:34:55Z",
    "sha256": "29cb055ceed106d6748d63e19b1c0b5d04f2309f6c001b4af2c6e680ebf3d44b",
    "sourceFile": "theta.wiki",
    "explicitHeaders": 1018
  },
  {
    "code": "iota",
    "letter": "Ι",
    "title": "Γλώσσαι/Ι",
    "revid": 162642,
    "timestamp": "2025-11-28T09:35:05Z",
    "sha256": "783f17cbec86ef2bea849e12c8d84e340782195f0232405f7efc0d9e90f80f89",
    "sourceFile": "iota.wiki",
    "explicitHeaders": 1209
  },
  {
    "code": "kappa",
    "letter": "Κ",
    "title": "Γλώσσαι/Κ",
    "revid": 162643,
    "timestamp": "2025-11-28T09:35:15Z",
    "sha256": "5c34d5552d1fff2a85cb2ce480ebc12d6434bdf8d4b624fa896360ae69e5571d",
    "sourceFile": "kappa.wiki",
    "explicitHeaders": 4889
  },
  {
    "code": "lambda",
    "letter": "Λ",
    "title": "Γλώσσαι/Λ",
    "revid": 162663,
    "timestamp": "2025-11-28T10:35:29Z",
    "sha256": "99cd5b9d60ffea46254f544d83fda5361929d0a504787ae40e0e35b5e877257f",
    "sourceFile": "lambda.wiki",
    "explicitHeaders": 1537
  },
  {
    "code": "mu",
    "letter": "Μ",
    "title": "Γλώσσαι/Μ",
    "revid": 162645,
    "timestamp": "2025-11-28T09:35:34Z",
    "sha256": "8d8597f484cc7e227abeea3d9173089b55313ddd631a3ccd0c03cb8a844783ed",
    "sourceFile": "mu.wiki",
    "explicitHeaders": 2076
  },
  {
    "code": "nu",
    "letter": "Ν",
    "title": "Γλώσσαι/Ν",
    "revid": 162646,
    "timestamp": "2025-11-28T09:35:42Z",
    "sha256": "501d336852e0e8954a19b313d74822069838d4c3366e563f613babbeafb5f920",
    "sourceFile": "nu.wiki",
    "explicitHeaders": 818
  },
  {
    "code": "xi",
    "letter": "Ξ",
    "title": "Γλώσσαι/Ξ",
    "revid": 162647,
    "timestamp": "2025-11-28T09:35:51Z",
    "sha256": "f77b7df191c538bc9045be81f303d158705488ee5a3b099292450bbe102a5f28",
    "sourceFile": "xi.wiki",
    "explicitHeaders": 204
  },
  {
    "code": "omicron",
    "letter": "Ο",
    "title": "Γλώσσαι/Ο",
    "revid": 162648,
    "timestamp": "2025-11-28T09:35:59Z",
    "sha256": "f1b927898c3b4c3d38683f463e8751a38fd3034bc5c42af2ced6e17b081e2e59",
    "sourceFile": "omicron.wiki",
    "explicitHeaders": 2100
  },
  {
    "code": "pi",
    "letter": "Π",
    "title": "Γλώσσαι/Π",
    "revid": 162649,
    "timestamp": "2025-11-28T09:36:08Z",
    "sha256": "d3f39780cc96b1d4a409ad67fc3ea3bf93fb8413c5b878a569c435c461b40db0",
    "sourceFile": "pi.wiki",
    "explicitHeaders": 4510
  },
  {
    "code": "rho",
    "letter": "Ρ",
    "title": "Γλώσσαι/Ρ",
    "revid": 162650,
    "timestamp": "2025-11-28T09:36:16Z",
    "sha256": "3ec6a70ca79aaf538c41a312a2ee61e22f4b8fc2d6101af3b5a03436652ce52e",
    "sourceFile": "rho.wiki",
    "explicitHeaders": 593
  },
  {
    "code": "sigma",
    "letter": "Σ",
    "title": "Γλώσσαι/Σ",
    "revid": 162651,
    "timestamp": "2025-11-28T09:36:25Z",
    "sha256": "0244b2665fcced9a667865a186780e2533bc962fdea3dd32b8dc43e4644e0eb6",
    "sourceFile": "sigma.wiki",
    "explicitHeaders": 3098
  },
  {
    "code": "tau",
    "letter": "Τ",
    "title": "Γλώσσαι/Τ",
    "revid": 162652,
    "timestamp": "2025-11-28T09:36:33Z",
    "sha256": "360767b818087fc3630cf05beaac88157a7a147080c72e9deaa7b3cd2a6c835a",
    "sourceFile": "tau.wiki",
    "explicitHeaders": 1762
  },
  {
    "code": "upsilon",
    "letter": "Υ",
    "title": "Γλώσσαι/Υ",
    "revid": 164479,
    "timestamp": "2026-01-31T22:15:56Z",
    "sha256": "bdd71d21be44a03293da494ce60dcb9f9599047e13f33594a0daf2be891bbcc0",
    "sourceFile": "upsilon.wiki",
    "explicitHeaders": 960
  },
  {
    "code": "phi",
    "letter": "Φ",
    "title": "Γλώσσαι/Φ",
    "revid": 162654,
    "timestamp": "2025-11-28T09:36:50Z",
    "sha256": "696e20aecdd023c147cfc7e3c6ec913d73d0e2254f83c9a54db54bc1034aa95a",
    "sourceFile": "phi.wiki",
    "explicitHeaders": 1140
  },
  {
    "code": "chi",
    "letter": "Χ",
    "title": "Γλώσσαι/Χ",
    "revid": 162655,
    "timestamp": "2025-11-28T09:36:58Z",
    "sha256": "3954951c508b0f2647d645573c9bdecbd33222ac84fe29be41621c647fa8facb",
    "sourceFile": "chi.wiki",
    "explicitHeaders": 878
  },
  {
    "code": "psi",
    "letter": "Ψ",
    "title": "Γλώσσαι/Ψ",
    "revid": 162656,
    "timestamp": "2025-11-28T09:37:05Z",
    "sha256": "a29a85c684441d6c5524f898f649654000b08a1bd484a73b9eac2315f618fbf7",
    "sourceFile": "psi.wiki",
    "explicitHeaders": 328
  },
  {
    "code": "omega",
    "letter": "Ω",
    "title": "Γλώσσαι/Ω",
    "revid": 162657,
    "timestamp": "2025-11-28T09:37:26Z",
    "sha256": "7fa8303350c8e6dcbe8667a55af278575e465d5217a8596a6e88eb57d6c386dd",
    "sourceFile": "omega.wiki",
    "explicitHeaders": 532
  }
]
''')


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def original_url(title: str) -> str:
    return "https://el.wikisource.org/wiki/" + urllib.parse.quote(title, safe="/")


def stable_url(title: str, revid: int) -> str:
    return "https://el.wikisource.org/w/index.php?" + urllib.parse.urlencode({"title": title, "oldid": revid})


def unwrap_headword(raw: str) -> str:
    """Remove one enclosing angle wrapper only; retain all editorial uncertainty."""
    head = raw.strip()
    if not (head.startswith("<") and head.endswith(">")):
        return head
    depth = 0
    for index, character in enumerate(head):
        if character == "<":
            depth += 1
        elif character == ">":
            depth -= 1
        if depth < 0 or (depth == 0 and index < len(head) - 1):
            return head
    inner = head[1:-1].strip()
    return inner if depth == 0 and inner else head


def parse_page(source: str, code: str, letter: str, url: str) -> tuple[list[dict], list[dict], dict]:
    lines = source.splitlines()
    starts = [(i, HEAD.match(line)) for i, line in enumerate(lines) if HEAD.match(line)]
    if not starts:
        raise ValueError(f"No definition-list headers in {code}")
    entries, forms = [], []
    changed = 0
    for ordinal, (start, match) in enumerate(starts, 1):
        end = starts[ordinal][0] if ordinal < len(starts) else len(lines)
        raw_head = match.group("head").strip()
        body = []
        for line in lines[start + 1:end]:
            if CATEGORY.fullmatch(line):
                if ordinal != len(starts):
                    raise ValueError(f"Unexpected category inside {code}:{ordinal}")
                continue
            if not line.strip():
                body.append("")
                continue
            # One colon introduces a source definition. Everything following it
            # remains text, including Greek angle brackets and apparatus marks.
            definition = re.match(r"^\s*:(?: )?(.*)$", line)
            if not definition:
                raise ValueError(f"Unrecognized body line in {code}:{ordinal}: {line!r}")
            body.append(definition.group(1).rstrip())
        gloss = "\n".join(body).strip()
        head = unwrap_headword(raw_head)
        if not head:
            raise ValueError(f"Empty head in {code}:{ordinal}")
        changed += head != raw_head
        entry_id = f"hesychius:{code}:{ordinal}"
        entries.append({"id": entry_id, "key": entry_id, "headword": head,
                        "text": raw_head + ("\n" + gloss if gloss else ""), "source": "Hesychius",
                        "reference": f"Γλώσσαι/{letter}, εγγραφή {ordinal} (ψηφιακή μεταγραφή)",
                        "url": url})
        analysis = "Λήμμα Ησυχίου" if gloss else "Λήμμα Ησυχίου · Η πηγή δεν περιλαμβάνει ερμηνεία για αυτή την εγγραφή."
        forms.append({"form": head, "lemma": head, "key": entry_id,
                      "analysis": analysis, "gloss": gloss,
                      "source": "Hesychius", "entryIds": [entry_id]})
    assert len(entries) == len(forms) == len(starts)
    return entries, forms, {
        "explicitHeaders": len(starts), "entries": len(entries), "forms": len(forms),
        "uniformWrappersRemoved": changed, "firstEntryId": entries[0]["id"],
        "lastEntryId": entries[-1]["id"],
        "missingDefinitions": sum(not form["gloss"] for form in forms),
        "missingDefinitionEntryIds": [entry["id"] for entry, form in zip(entries, forms) if not form["gloss"]],
        "lastDefinitionSha256": sha256(forms[-1]["gloss"].encode("utf-8")),
    }


def download_source(item: dict, directory: Path) -> None:
    params = {"action": "query", "format": "json", "formatversion": "2",
              "prop": "revisions", "rvprop": "ids|timestamp|content", "rvslots": "main",
              "revids": item["revid"]}
    request = urllib.request.Request(API_URL + "?" + urllib.parse.urlencode(params),
                                     headers={"User-Agent": "LinearB-Workbench/1.4 source reproduction"})
    with urllib.request.urlopen(request, timeout=60) as response:
        result = json.load(response)
    pages = result.get("query", {}).get("pages", [])
    if len(pages) != 1 or pages[0].get("title") != item["title"]:
        raise ValueError(f"Unexpected revision response for {item['title']}")
    revision = pages[0]["revisions"][0]
    if revision["revid"] != item["revid"] or revision["timestamp"] != item["timestamp"]:
        raise ValueError(f"Revision metadata changed for {item['title']}")
    raw = revision["slots"]["main"]["content"].encode("utf-8")
    if sha256(raw) != item["sha256"]:
        raise ValueError(f"Pinned source SHA-256 mismatch for {item['title']}")
    (directory / item["sourceFile"]).write_bytes(raw)


def parser_checks() -> None:
    assert unwrap_headword(" <νῦν> ") == "νῦν"
    assert unwrap_headword("*<νῦν>") == "*<νῦν>"
    assert unwrap_headword("†<νῦν>") == "†<νῦν>"
    assert unwrap_headword("[<νῦν>") == "[<νῦν>"
    assert unwrap_headword("<<ε>>") == "<ε>"
    assert unwrap_headword("<>") == "<>"
    assert unwrap_headword("<νῦν> δὲ <θεοί>") == "<νῦν> δὲ <θεοί>"
    raw = "{{header}}\n; <νῦν>\n: <ἄρτι>.\n: <ἄλλο> stays inside the gloss\n; <νῦν>\n: δεύτερος τύπος\n; †<ἀσαφές>\n: τέλος <μένει>\n\n[[Κατηγορία:Υποσελίδες]]\n"
    entries, forms, audit = parse_page(raw, "nu", "Ν", "https://example.test/revision")
    assert len(entries) == 3 and entries[0]["id"] != entries[1]["id"]
    assert forms[0]["gloss"] == "<ἄρτι>.\n<ἄλλο> stays inside the gloss"
    assert entries[2]["headword"] == "†<ἀσαφές>"
    assert forms[-1]["gloss"] == "τέλος <μένει>"
    assert audit["explicitHeaders"] == 3
    entries, forms, audit = parse_page("; <λείπει>\n:\n", "nu", "Ν", "https://example.test/revision")
    assert entries[0]["text"] == "<λείπει>" and forms[0]["gloss"] == ""
    assert "δεν περιλαμβάνει ερμηνεία" in forms[0]["analysis"]
    assert audit["missingDefinitions"] == 1


def build(sources: Path, output: Path, provenance: Path) -> dict:
    entries, forms, pages = [], [], []
    for item in PINNED_SOURCES:
        raw = (sources / item["sourceFile"]).read_bytes()
        if sha256(raw) != item["sha256"]:
            raise ValueError(f"Pinned source SHA-256 mismatch: {item['sourceFile']}")
        url = stable_url(item["title"], item["revid"])
        current_entries, current_forms, audit = parse_page(raw.decode("utf-8"), item["code"], item["letter"], url)
        if audit["explicitHeaders"] != item["explicitHeaders"]:
            raise ValueError(f"Pinned definition-list count changed: {item['title']}")
        entries.extend(current_entries)
        forms.extend(current_forms)
        pages.append({**item, "sourceBytes": len(raw), "originalURL": original_url(item["title"]),
                      "currentStableURL": url, **audit})
    heads = Counter(entry["headword"] for entry in entries)
    meta = {
        "hesychiusEntries": len(entries), "hesychiusForms": len(forms),
        "hesychiusMissingDefinitions": sum(p["missingDefinitions"] for p in pages),
        "hesychiusEdition": EDITION,
        "sources": [{"name": "Ἡσύχιος — Γλώσσαι, ψηφιακή μεταγραφή Βικιθήκης",
                     "url": stable_url("Γλώσσαι", 162658), "license": "CC BY-SA 4.0",
                     "note": f"24 ενότητες με συγκεκριμένες αναθεωρήσεις. Δεν δηλώνεται ταύτιση με συγκεκριμένη έντυπη κριτική έκδοση. Σε {sum(p['missingDefinitions'] for p in pages)} εγγραφές λείπει το ερμήνευμα της μεταγραφής."}],
        "notes": ["Το κείμενο διατηρεί τις γραφές, τα σημεία αβεβαιότητας και το εκδοτικό υπόμνημα της ψηφιακής μεταγραφής.",
                  "Δεν συνάγεται μέρος του λόγου από την ερμηνεία. Οι εγγραφές παραμένουν χωρίς γραμματική ταξινόμηση.",
                  "Τα πολυλεκτικά ή αβέβαια λήμματα διατίθενται στην ανεξάρτητη αναζήτηση χωρίς αυθαίρετη διόρθωση ή κατάτμηση.",
                  f"Σε {sum(p['missingDefinitions'] for p in pages)} εγγραφές η μεταγραφή δεν παραθέτει ερμήνευμα· οι εγγραφές διατηρούνται χωρίς επινόηση ορισμού."],
    }
    serialized = json.dumps({"meta": meta, "entries": entries, "forms": forms}, ensure_ascii=False,
                            sort_keys=True, separators=(",", ":")).encode("utf-8")
    compressed = gzip.compress(serialized, compresslevel=9, mtime=0)
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_bytes(compressed)
    record = {
        "schemaVersion": 1, "name": "Hesychius / Greek Wikisource Γλώσσαι",
        "edition": EDITION, "license": "CC BY-SA 4.0", "licenseURL": LICENSE_URL,
        "attribution": "Hesychius of Alexandria; Greek Wikisource contributors, individual page histories available from each linked source page.",
        "sourceIndexURL": stable_url("Γλώσσαι", 162658), "sourcePages": pages,
        "outputSha256": sha256(compressed), "outputBytes": len(compressed),
        "missingDefinitionCount": sum(p["missingDefinitions"] for p in pages),
        "uncompressedJsonSha256": sha256(serialized),
        "counts": {"letters": len(pages), "explicitHeaders": sum(p["explicitHeaders"] for p in pages),
                   "entries": len(entries), "forms": len(forms), "distinctHeadwordStrings": len(heads),
                   "duplicateHeadwordRecordsPreserved": sum(n - 1 for n in heads.values()),
                   "missingDefinitions": sum(p["missingDefinitions"] for p in pages),
                   "uniformWrappersRemoved": sum(p["uniformWrappersRemoved"] for p in pages)},
        "transformations": ["Read the 24 pinned raw MediaWiki revisions and verify their UTF-8 SHA-256 hashes.",
                            "Retain one independent entry and form for every explicit semicolon-led definition-list header, in source order.",
                            "Remove at most one fully enclosing angle wrapper from a headword; retain other editorial marks, nested uncertainty and spaces.",
                            "Remove definition-list colon markers and trailing category navigation; preserve all definition text and internal angle brackets.",
                            "Keep duplicate heads distinct with namespaced letter/ordinal IDs. Do not infer heads from glosses, correct source spellings, split phrases or infer parts of speech."],
        "audit": {"allExplicitHeadersRetained": True, "allEntriesNonempty": True,
                  "missingDefinitionsRetainedWithoutInventedText": True,
                  "duplicateRecordsNotMerged": True, "lastDefinitionRetainedForEveryLetter": True,
                  "parserChecksPassed": True},
        "limitations": ["Community transcription; a particular printed critical edition has not been established.",
                        "Coverage means all explicit definition-list headers in these 24 pinned pages, not verified completeness against every historical edition.",
                        "Editorial signs, malformed source heads and apparent transcription errors are retained and may remain lookup-only."],
    }
    provenance.parent.mkdir(parents=True, exist_ok=True)
    provenance.write_text(json.dumps(record, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    return {"counts": record["counts"], "outputSha256": record["outputSha256"], "outputBytes": len(compressed)}


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sources", type=Path, default=ROOT.parent / "hesychius_sources", help="Directory for pinned raw .wiki files")
    parser.add_argument("--download", action="store_true", help="Fetch exactly the pinned revisions from the MediaWiki API")
    parser.add_argument("--output", type=Path, default=ROOT / "data/hesychius.json.gz")
    parser.add_argument("--provenance", type=Path, default=ROOT / "data/hesychius-provenance.json")
    parser.add_argument("--self-test", action="store_true", help="Run parser checks without reading or downloading data")
    args = parser.parse_args()
    parser_checks()
    if args.self_test:
        print("Hesychius parser checks passed")
        return
    if args.download:
        args.sources.mkdir(parents=True, exist_ok=True)
        with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
            list(pool.map(lambda item: download_source(item, args.sources), PINNED_SOURCES))
    print(json.dumps(build(args.sources, args.output, args.provenance), ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
