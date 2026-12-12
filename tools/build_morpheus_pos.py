#!/usr/bin/env python3
"""Build conservative lemma-category evidence from pinned official Greek stems.

No Greek word ending is used to infer a category. :no:/:aj: source records
provide nominal-stem evidence; verb source records provide verbal evidence;
explicit adverb/preposition/conjunction markers provide their own categories;
article/pronoun/particle and other indeclinable markers remain other evidence.
Unspecified :wd: records remain unclassified. LSJ evidence can refine these
stem categories: some pronouns use ordinary adjectival declensions upstream.
"""
from __future__ import annotations

import argparse
import concurrent.futures
import fnmatch
import gzip
import hashlib
import json
import re
import urllib.request
from collections import Counter, defaultdict
from pathlib import Path

COMMIT = "b1b33c56ef2338fe0dcd1893628ed638f00c0986"
BASE = f"https://raw.githubusercontent.com/PerseusDL/morpheus/{COMMIT}/"
TREE_URL = f"https://api.github.com/repos/PerseusDL/morpheus/git/trees/{COMMIT}?recursive=1"
PREFIX = "stemlib/Greek/stemsrc/"
VERB_FILES = {"vbs.irreg", "vbs.simp.ml", "vbs.simp.02.new", "lsj.vbs"}
OTHER = {"article", "adverb", "adverbial", "prep", "conj", "connect", "particle", "exclam", "expletive", "numeral", "alphabetic", "demonstr", "relative", "indef", "interrog"}
SUBTYPE_MARKERS = {"adverb": "adverb", "adverbial": "adverb", "prep": "preposition", "conj": "conjunction"}
GENERIC_OTHER = OTHER - set(SUBTYPE_MARKERS)
NOMINAL_IRREGULAR = {"irreg_decl1", "irreg_decl2", "irreg_decl3", "irreg_adj1", "irreg_adj2", "irreg_adj3"}


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def load_sources(folder: Path, download: bool):
    folder.mkdir(parents=True, exist_ok=True)
    tree_file = folder / "tree.json"
    if not tree_file.exists():
        if not download:
            raise SystemExit("Pinned source tree is missing; rerun with --download")
        tree_file.write_bytes(urllib.request.urlopen(TREE_URL, timeout=60).read())
    tree = json.loads(tree_file.read_bytes())
    if tree.get("sha") != COMMIT:
        raise ValueError("Source tree does not identify the pinned commit")
    if tree.get("truncated"):
        raise ValueError("Pinned upstream tree was truncated")
    selected = []
    for item in tree["tree"]:
        path = item["path"]
        if path in {"stemlib/Greek/makefile", "stemlib/Greek/rule_files/stemtypes.table"}:
            selected.append({**item, "category": "metadata"})
            continue
        if not path.startswith(PREFIX) or item["type"] != "blob":
            continue
        name = path.removeprefix(PREFIX)
        # These are exactly the nominal/verbal input patterns declared in the
        # pinned Greek makefile. Temporary/old files outside them are ignored.
        nominal = (fnmatch.fnmatchcase(name, "nom.*") or fnmatch.fnmatchcase(name, "nom[0-9]*") or name in {"lsj.nom", "lsj.byhand"}) and not name.endswith("~")
        if nominal or name in VERB_FILES:
            selected.append({**item, "category": "verb" if name in VERB_FILES else "nominal"})

    def fetch(item):
        target = folder / Path(item["path"]).name
        if not target.exists():
            if not download:
                raise ValueError(f"Missing source: {target.name}")
            target.write_bytes(urllib.request.urlopen(BASE + item["path"], timeout=60).read())
        raw = target.read_bytes()
        actual_git_blob = hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()
        if actual_git_blob != item["sha"]:
            raise ValueError(f"Source does not match pinned Git blob: {target.name}")
        return item, raw

    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
        return sorted(pool.map(fetch, selected), key=lambda pair: pair[0]["path"])


def parse_records(text: str):
    lemma = None
    lines = []
    start = 0
    for number, line in enumerate(text.splitlines(), 1):
        match = re.match(r"^:le:(\S+)", line)
        if match:
            if lemma is not None:
                yield lemma, lines, start
            lemma, lines, start = match[1], [], number
        elif lemma is not None:
            record = re.match(r"^:(no|aj|wd|vs|de):\s*(\S+)(.*)$", line)
            if record:
                lines.append((record[1], record[2], record[3].strip()))
    if lemma is not None:
        yield lemma, lines, start


def declared_stem_classes(raw: str):
    classes = {}
    for line in raw.splitlines():
        fields = line.split()
        if len(fields) != 3:
            continue
        name, _, category = fields
        if name in SUBTYPE_MARKERS:
            classes[name] = SUBTYPE_MARKERS[name]
        elif name in GENERIC_OTHER or "pron" in name:
            classes[name] = "other"
        elif category.startswith(("noun", "adj")) or name in NOMINAL_IRREGULAR or name == "indecl_noun":
            classes[name] = "nominal"
        elif category.startswith("pp_") or category == "verbstem":
            classes[name] = "verb"
    return classes


def classify_record(tag: str, attributes: str, file_category: str, stem_classes=None):
    words = set(re.findall(r"[A-Za-z][A-Za-z0-9_]*", attributes))
    if tag in {"vs", "de"} or file_category == "verb" and tag == "wd" and words.intersection({"ind", "subj", "opt", "imperat", "inf", "part"}):
        return ["verb"], "explicit_verbal_record"
    # Keep every explicit subtype, including mixed evidence. A generic
    # connective/particle marker is not assumed to mean conjunction. The
    # pinned table distinguishes connect from conj, so connect stays other.
    declared = {SUBTYPE_MARKERS[word] for word in words if word in SUBTYPE_MARKERS}
    if words.intersection(GENERIC_OTHER) or any("pron" in word for word in words):
        declared.add("other")
    if declared:
        return sorted(declared), "explicit_function_word_marker"
    if tag in {"no", "aj"}:
        return ["nominal"], "explicit_nominal_stem_record"
    if tag == "wd":
        classes = {stem_classes[word] for word in words if stem_classes and word in stem_classes}
        if len(classes) == 1:
            return sorted(classes), "explicit_stemtype_table_class"
    return [], "unclassified_source_record"


def self_test():
    cases = [
        ("noun_stem", "no", "os_ou masc", "nominal", ["nominal"]),
        ("adjective_stem", "aj", "os_h_on", "nominal", ["nominal"]),
        ("verb_stem", "vs", "aw_pr", "verb", ["verb"]),
        ("verbal_record_precedence", "vs", "aw_pr adverb", "verb", ["verb"]),
        ("explicit_verbal_word", "wd", "aor ind", "verb", ["verb"]),
        ("adverb", "wd", "adverb enclitic", "nominal", ["adverb"]),
        ("adverbial_form", "wd", "hs_es adverbial", "nominal", ["adverb"]),
        ("conjunction", "wd", "conj", "nominal", ["conjunction"]),
        ("preposition", "wd", "prep proclitic epic", "nominal", ["preposition"]),
        ("particle_is_not_conjunction", "wd", "particle", "nominal", ["other"]),
        ("connect_is_not_necessarily_conjunction", "wd", "connect", "nominal", ["other"]),
        ("pronoun_is_not_adverb", "wd", "pers_pron masc", "nominal", ["other"]),
        ("article_is_not_adverb", "wd", "article", "nominal", ["other"]),
        ("numeral_is_not_adverb", "wd", "numeral", "nominal", ["other"]),
        ("unspecified_indeclinable", "wd", "indecl", "nominal", []),
        ("case_gender_are_insufficient", "wd", "fem acc sg", "nominal", []),
        ("two_explicit_categories", "wd", "prep conj", "nominal", ["conjunction", "preposition"]),
        ("explicit_adverb_and_particle", "wd", "adverb particle", "nominal", ["adverb", "other"]),
    ]
    for name, tag, attributes, file_category, expected in cases:
        actual, _ = classify_record(tag, attributes, file_category)
        if actual != expected:
            raise AssertionError(f"{name}: {actual}, expected {expected}")
    stem_classes = declared_stem_classes("adverb 015 indecl\nprep 04 indecl\nconj 014 indecl\nconnect 01 indecl\npers_pron 010 nounstem\nos_h_on 01 adj1\n")
    expected_classes = {"adverb": "adverb", "prep": "preposition", "conj": "conjunction", "connect": "other", "pers_pron": "other", "os_h_on": "nominal"}
    if stem_classes != expected_classes:
        raise AssertionError(f"stem table categories: {stem_classes}")
    mixed = set()
    for tag, attributes in [("aj", "os_h_on"), ("wd", "adverb")]:
        mixed.update(classify_record(tag, attributes, "nominal", stem_classes)[0])
    if mixed != {"nominal", "adverb"}:
        raise AssertionError(f"mixed lemma evidence must survive: {mixed}")
    records = list(parse_records(":le:*Exact/1\n:wd:shape adverb\n:le:Exact/2\n:wd:shape prep\n"))
    if [row[0] for row in records] != ["*Exact/1", "Exact/2"]:
        raise AssertionError("exact lemma keys must remain distinct")
    print(f"Morpheus POS extractor self-tests: {len(cases) + 3} passed", flush=True)


def main():
    root = Path(__file__).resolve().parents[1]
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--sources", type=Path, default=root.parent / "morpheus_pos_sources")
    ap.add_argument("--output", type=Path, default=root / "data/morpheus-pos.json.gz")
    ap.add_argument("--download", action="store_true")
    ap.add_argument("--self-test", action="store_true")
    args = ap.parse_args()
    self_test()
    if args.self_test:
        return
    sources = load_sources(args.sources, args.download)
    stem_classes = declared_stem_classes(next(raw.decode("utf-8") for item, raw in sources if item["path"].endswith("/stemtypes.table")))
    categories = defaultdict(set)
    evidence = defaultdict(set)
    unclassified = set()
    decisions = Counter()
    details = []
    source_files = []
    validation_examples = []
    example_keys = {"kai/", "nu=n", "e)n", "pro/s", "pamplhqh/s", "au)to/s", "e)mo/s", "so/s"}
    for item, raw in sources:
        source_files.append({"path": item["path"], "gitBlobSHA1": item["sha"], "sha256": sha256(raw), "bytes": len(raw), "category": item["category"]})
        if item["category"] == "metadata":
            continue
        for lemma, records, line in parse_records(raw.decode("utf-8")):
            found = False
            for tag, form, attributes in records:
                record_categories, reason = classify_record(tag, attributes, item["category"], stem_classes)
                decisions[reason] += 1
                if record_categories:
                    categories[lemma].update(record_categories)
                    evidence[lemma].add(reason)
                    found = True
                if lemma in example_keys:
                    validation_examples.append({"lemma": lemma, "path": item["path"], "lemmaLine": line, "tag": tag, "form": form, "attributes": attributes, "categories": record_categories, "reason": reason})
            if not found:
                unclassified.add(lemma)
                details.append({"lemma": lemma, "path": item["path"], "line": line})
    # Keep every observed category. Do not silently resolve genuinely mixed
    # entries or let a nominal-looking stem erase explicit pronoun evidence.
    lemmas = {key: sorted(value) for key, value in sorted(categories.items())}
    meta = {
        "schemaVersion": 2,
        "source": "PerseusDL/morpheus, official Greek stemlib",
        "commit": COMMIT,
        "license": "CC BY-SA 3.0 US",
        "keyNormalization": "Exact first token of :le: declaration. Case, *, accents, vowel-quantity marks and homograph digits are retained. No inferred aliases.",
        "categories": ["nominal", "verb", "adverb", "conjunction", "preposition", "other"],
        "method": "Input files follow the pinned Greek makefile. Explicit :no:/:aj: records provide nominal-stem evidence; :vs:/:de: and explicit verbal :wd: records provide verbal evidence. :wd: classes use the official stemtypes.table mappings. Explicit adverb/adverbial, conj and prep markers provide adverb, conjunction and preposition respectively. Pronoun/article/demonstrative/relative/particle/numeral and unresolved connective markers remain other. Bare indecl or gender/case alone is insufficient. Every explicit category is retained across records for the exact lemma key.",
        "limitations": [
            "Stem categories are source evidence, not contextual part-of-speech disambiguation. Some pronouns share ordinary adjective classes and require independent LSJ part-of-speech evidence.",
            "The exact Morpheus build revision underlying Diogenes' precomputed analyses is not recorded. These independently pinned lexical sources may therefore leave unmatched keys.",
            "Unknown keys and unspecified source records are omitted; they must not be inferred from Greek word endings.",
            "The upstream connect marker is distinct from conj and is not promoted to conjunction. Generic other is never mapped to adverb.",
        ],
        "sourceFileCount": len(source_files),
        "classifiedLemmaKeys": len(lemmas),
        "categoryKeyCounts": dict(Counter(category for values in lemmas.values() for category in values)),
        "multipleCategoryLemmaKeys": sum(len(values) > 1 for values in lemmas.values()),
        "unclassifiedLemmaKeys": len(unclassified - set(lemmas)),
        "recordDecisions": dict(decisions),
    }
    payload = {"meta": meta, "lemmas": lemmas}
    data = json.dumps(payload, ensure_ascii=False, separators=(",", ":")).encode()
    args.output.parent.mkdir(exist_ok=True, parents=True)
    with args.output.open("wb") as raw:
        with gzip.GzipFile(fileobj=raw, mode="wb", mtime=0, compresslevel=9) as target:
            target.write(data)
    provenance = {**meta, "sourceTreeURL": TREE_URL, "sourceTreeSha256": sha256((args.sources / "tree.json").read_bytes()), "sourceFiles": source_files,
        "outputSha256": sha256(args.output.read_bytes()), "outputBytes": args.output.stat().st_size,
        "extractorSha256": sha256(Path(__file__).read_bytes()), "validationExamples": validation_examples,
        "unknownExamples": [record for record in details if record["lemma"] not in lemmas][:25]}
    args.output.with_name("morpheus-pos-provenance.json").write_text(json.dumps(provenance, ensure_ascii=False, indent=2) + "\n")
    print(json.dumps({key: value for key, value in provenance.items() if key not in {"sourceFiles", "unknownExamples", "validationExamples", "method", "limitations"}}, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
