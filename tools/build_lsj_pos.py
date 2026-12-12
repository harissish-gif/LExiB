#!/usr/bin/env python3
"""Extract conservative LSJ part-of-speech evidence from pinned TEI XML.

This supplements, rather than replaces, Morpheus's grammatical analyses. It
does not guess POS from the headword's ending or its English translation.
Many LSJ entries do not have a grammatical header and deliberately remain
unclassified. Classifications refer to an LSJ entry, not every inflected form.

Usage:
  python tools/build_lsj_pos.py --sources ../lexicon_sources --download
  python tools/build_lsj_pos.py --sources ../lexicon_sources
  python tools/build_lsj_pos.py --self-test

Only Python's standard library is needed. The 27 XML hashes must match the
existing data/provenance.json before any classification output is written.
"""

from __future__ import annotations

import argparse
import concurrent.futures
import gzip
import hashlib
import json
import re
import urllib.request
import xml.etree.ElementTree as ET
from collections import Counter
from pathlib import Path

from build_lexicon import LSJ_BASE, LSJ_COMMIT, beta_to_greek, greek_letters, sha256

APP_ROOT = Path(__file__).resolve().parents[1]
STOP_TAGS = {
    "sense", "tr", "xr", "ref", "bibl", "cit", "quote", "foreign", "etym",
    "def", "usg", "note",
}
GRAMMAR_TAGS = {"pos", "gen", "itype", "tns", "mood", "gram", "subc", "per", "number", "case"}
GENDER_ARTICLES = {"ο", "η", "το", "οι", "αι", "τα"}
# These are values explicitly marked <itype> in the grammatical header,
# not suffixes looked up on the headword itself. They are the conventional
# feminine/neuter members of adjective paradigms; genus alone is not inferred.
ADJECTIVE_INFLECTIONS = {"ον", "ες", "η", "α", "εσσα", "εν", "υ", "ουν"}
NOMINAL_POS = {"adj.", "adj", "adjective", "subst.", "subst", "noun", "n."}
VERBAL_POS = {"vb.", "verb", "v."}
ADVERB_POS = {"adv.", "adv", "adverb"}
CONJUNCTION_POS = {"conj.", "conj", "conjunction"}
PREPOSITION_POS = {"prep.", "prep", "preposition"}
OTHER_POS = {
    "pron.", "pronoun", "particle", "interj.", "interjection", "article", "numeral",
}
POS_CATEGORIES = {
    **dict.fromkeys(NOMINAL_POS, "nominal"),
    **dict.fromkeys(VERBAL_POS, "verb"),
    **dict.fromkeys(ADVERB_POS, "adverb"),
    **dict.fromkeys(CONJUNCTION_POS, "conjunction"),
    **dict.fromkeys(PREPOSITION_POS, "preposition"),
    **dict.fromkeys(OTHER_POS, "other"),
}
FUNCTION_SUBTYPES = {"adverb", "conjunction", "preposition"}
ALSO_POS = re.compile(r"^\s*[,;:.—–-]*\s*also\s*$", re.IGNORECASE)
# A few primary grammar labels are untagged (e.g. "Indef. Pron."). Restrict
# this to a clause opening in the same short grammatical header, rather than
# finding grammatical words inside definitions or quotations.
OTHER_HEADER_LABEL = re.compile(
    r"(?:^|[,;:—–])\s*(?:(?:demonstr\.?|demonstrative|rel\.?|relative|indef\.?|"
    r"indefinite|interrog\.?|interrogative|pers\.?|personal|poss\.?|possessive|"
    r"possess\.?|reflex\.?|reflexive|recipr\.?|reciprocal)\s+)?"
    r"(Pron\.|Pronoun\b|Prep\.|Preposition\b|Conj\.|Conjunction\b|"
    r"Particle\b|Interj\.|Interjection\b|Numeral\b)", re.IGNORECASE,
)
# The wider introductory-prose fallback is intentionally ONLY for pronouns.
# For example a verb's paradigm can discuss its "Prep. postponed"; that must
# not turn the verb into a preposition merely because the phrase precedes tr.
PRONOUN_INTRO_LABEL = re.compile(
    r"(?:^|[,;:—–])\s*(?:(?:demonstr\.?|demonstrative|rel\.?|relative|indef\.?|"
    r"indefinite|interrog\.?|interrogative|pers\.?|personal|poss\.?|possessive|"
    r"possess\.?|reflex\.?|reflexive|recipr\.?|reciprocal)\s+)?"
    r"(?:Pron\.|Pronoun\b)", re.IGNORECASE,
)


def text(node: ET.Element) -> str:
    return " ".join("".join(node.itertext()).split())


def header_evidence(entry: ET.Element) -> tuple[list[ET.Element], str]:
    """Return only the first headword's immediate grammatical header.

    Stop at a definition, sense, citation, cross-reference, etymology, foreign
    explanatory span, or a second orthography. This intentionally loses some
    coverage to avoid classifying a lemma by another word mentioned in its
    entry. Never collect grammatical tags from arbitrary descendant senses.
    """
    nodes: list[ET.Element] = []
    prose: list[str] = []
    seen_orth = False
    for child in entry:
        if child.tag in STOP_TAGS:
            break
        if child.tag == "orth":
            if seen_orth:
                break
            seen_orth = True
        elif seen_orth and child.tag in GRAMMAR_TAGS:
            nodes.append(child)
        elif seen_orth and child.tag == "gramGrp":
            nodes.extend(node for node in child.iter() if node.tag in GRAMMAR_TAGS)
        if seen_orth and child.tail:
            prose.append(child.tail)
    return nodes, " ".join(" ".join(prose).split())


def introductory_other_label(entry: ET.Element) -> bool:
    """Find an explicit pronoun label in primary introductory prose.

    Some genuine grammatical introductions cross an inflection <foreign>, a
    variant <orth>, or the opening of the first <sense>. Read only direct
    English prose/tails there, before the FIRST translation or definition.
    Never inspect quote, bibliography, foreign, or other embedded contents.
    The first explicit <pos> terminates this fallback, preventing later
    parenthetical or derivational labels from changing a declared lexical POS.
    """
    chunks: list[str] = []

    def scan(container: ET.Element, inside_sense: bool = False) -> None:
        if container.text:
            chunks.append(container.text)
        for child in container:
            if child.tag in {"tr", "def", "xr", "ref", "etym"}:
                return
            if child.tag == "sense":
                if not inside_sense:
                    scan(child, inside_sense=True)
                return  # Do not continue into later senses or usages.
            if child.tag == "pos" and text(child).lower() in POS_CATEGORIES:
                chunks.append("\x00PRIMARY_POS\x00")
                return
            # Skip every child subtree, including citations, quotations,
            # Greek/foreign inflection spans, and bibliographical titles.
            # Its tail is unquoted introductory prose in the parent scope.
            if child.tail:
                chunks.append(child.tail)

    scan(entry)
    introduction = " ".join(" ".join(chunks).split())
    introduction = introduction.split("\x00PRIMARY_POS\x00", 1)[0]
    return bool(PRONOUN_INTRO_LABEL.search(introduction))


def coordinated_function_category(entry: ET.Element, primary: str) -> str | None:
    """Keep a narrowly explicit second function-word category, as in kai/1.

    The only accepted pattern is the first sense's FIRST direct translation,
    followed immediately by unparenthesized "also <pos>Adv./Conj./Prep.</pos>".
    The category comes from that POS tag, never from the translation. No later
    senses, nested quotations/etymologies, generic mentions, or nominal/verbal
    categories are expanded. This preserves first-POS precedence elsewhere.
    """
    if primary not in FUNCTION_SUBTYPES:
        return None

    def punctuation_depth(depth: tuple[int, int], value: str) -> tuple[int, int]:
        paren, bracket = depth
        for char in value:
            if char == "(":
                paren += 1
            elif char == ")":
                paren = max(0, paren - 1)
            elif char == "[":
                bracket += 1
            elif char == "]":
                bracket = max(0, bracket - 1)
        return paren, bracket

    depth = punctuation_depth((0, 0), entry.text or "")
    first_sense = None
    for child in entry:
        if child.tag == "sense":
            first_sense = child
            break
        depth = punctuation_depth(depth, child.tail or "")
    if first_sense is None:
        return None
    depth = punctuation_depth(depth, first_sense.text or "")
    children = list(first_sense)
    for index, child in enumerate(children):
        if child.tag == "tr":
            # Inspect punctuation only; no translation words infer any POS.
            depth = punctuation_depth(depth, text(child))
            depth = punctuation_depth(depth, child.tail or "")
            if depth != (0, 0) or not ALSO_POS.fullmatch(child.tail or "") or index + 1 >= len(children):
                return None
            following = children[index + 1]
            if following.tag != "pos":
                return None
            category = POS_CATEGORIES.get(text(following).lower())
            return category if category in FUNCTION_SUBTYPES else None
        # Skip subtree contents: a nested translation/POS inside a quotation
        # or etymology must never satisfy the direct-sibling pattern above.
        depth = punctuation_depth(depth, child.tail or "")
    return None


def explicit_categories(entry: ET.Element, category: str, reason: str) -> tuple[list[str], list[str]]:
    extra = coordinated_function_category(entry, category)
    if extra and extra != category:
        return sorted({category, extra}), [reason, "explicit_coordinated_function_pos"]
    return [category], [reason]


def classify_entry(entry: ET.Element) -> tuple[list[str], list[str]]:
    nodes, prose = header_evidence(entry)
    # Explicit lexical POS outranks inflection/origin information. In
    # particular "Adv. part. pres. of ..." is an adverb, not a verb. Use the
    # FIRST explicit POS: later tags can identify another word, even within
    # the header (e.g. "Adv. (Adj. ... is not found)", or "Adj. of Adv.").
    for node in nodes:
        if node.tag != "pos":
            continue
        pos = text(node).lower()
        category = POS_CATEGORIES.get(pos)
        if category:
            return explicit_categories(entry, category, "header_primary_pos_" + category)
    explicit_label = OTHER_HEADER_LABEL.search(prose)
    if explicit_label:
        category = POS_CATEGORIES[explicit_label.group(1).lower()]
        return explicit_categories(entry, category, "header_explicit_grammatical_label_" + category)
    if introductory_other_label(entry):
        return ["other"], ["header_explicit_grammatical_label_other"]
    reasons = []

    genders = {
        greek_letters(beta_to_greek(text(node)))
        for node in nodes if node.tag == "gen"
    }
    genders &= GENDER_ARTICLES
    key_letters = greek_letters(beta_to_greek(entry.get("key", ""), lemma=True))
    # Gender is also marked in articles/pronouns/numerals. Do not treat the
    # article itself, a common-gender list, or an all-gender list as a noun
    # without stronger evidence. Exact Morpheus POS can resolve these later.
    single_gender = len(genders) == 1 and key_letters not in GENDER_ARTICLES
    adjective = any(
        greek_letters(beta_to_greek(text(node))) in ADJECTIVE_INFLECTIONS
        for node in nodes if node.tag == "itype" and node.get("lang") in {"greek", "grc"}
    )
    if single_gender or adjective:
        if single_gender:
            reasons.append("header_single_gender_article")
        if adjective:
            reasons.append("header_tagged_adjective_paradigm")
        return ["nominal"], reasons

    verbal = any(
        node.tag in {"tns", "mood"}
        or node.tag == "gram" and node.get("type") == "voice" and text(node) in {"Act.", "Med.", "Pass."}
        or node.tag == "subc" and text(node) == "Dep."
        for node in nodes
    )
    if verbal:
        return ["verb"], ["header_verbal_inflection"]
    return [], ["no_unambiguous_header_evidence"]


def download_sources(sources: Path, expected: list[dict]) -> None:
    folder = sources / "perseus_lsj"
    folder.mkdir(parents=True, exist_ok=True)

    def fetch(row: dict) -> None:
        path = folder / row["file"]
        if not path.exists():
            url = f"{LSJ_BASE}/CTS_XML_TEI/perseus/pdllex/grc/lsj/{path.name}"
            with urllib.request.urlopen(url, timeout=90) as response:
                content = response.read()
            if hashlib.sha256(content).hexdigest() != row["sha256"]:
                raise ValueError(f"LSJ source hash mismatch: {path.name}")
            path.write_bytes(content)
        if sha256(path) != row["sha256"]:
            raise ValueError(f"LSJ source hash mismatch: {path.name}")
        print("Verified source:", path.name, flush=True)

    with concurrent.futures.ThreadPoolExecutor(max_workers=5) as pool:
        list(pool.map(fetch, expected))


def self_test() -> None:
    cases = [
        ("noun_gender", '<orth>tri/pos</orth><gen lang="greek">o(</gen><sense><tr>tripod</tr></sense>', ["nominal"]),
        ("adjective_paradigm", '<orth>a)a/atos</orth><itype lang="greek">on</itype><sense><tr>inviolable</tr></sense>', ["nominal"]),
        ("explicit_adjective", '<orth>sample</orth><pos>Adj.</pos><sense/>', ["nominal"]),
        ("verb_tense", '<orth>sample</orth><tns>aor.</tns><foreign>example</foreign>', ["verb"]),
        ("verb_voice", '<orth>sample</orth><gramGrp><gram type="voice">Pass.</gram></gramGrp><sense/>', ["verb"]),
        ("adverb_not_origin_participle", '<orth>sample</orth><pos>Adv.</pos><mood>part.</mood><tns>pres.</tns><foreign>origin</foreign>', ["adverb"]),
        ("adverb_not_unattested_related_adjective", '<orth>sample</orth><pos>Adv.</pos> (<pos>Adj.</pos><foreign>related</foreign> is not found)', ["adverb"]),
        ("adjective_not_origin_adverb", '<orth>sample</orth><pos>Adj.</pos> of <pos>Adv.</pos><foreign>origin</foreign>', ["nominal"]),
        ("adverb_not_comparison_to_adjective", '<orth>sample</orth><pos>Adv.</pos> (used like an <pos>Adj.</pos>)', ["adverb"]),
        ("explicit_conjunction_tag", '<orth>sample</orth><pos>Conj.</pos><sense><tr>meaning</tr></sense>', ["conjunction"]),
        ("explicit_preposition_tag", '<orth>sample</orth><pos>Prep.</pos><sense><tr>meaning</tr></sense>', ["preposition"]),
        ("explicit_conjunction_header", '<orth>sample</orth>, Conj.,<sense><tr>meaning</tr></sense>', ["conjunction"]),
        ("explicit_preposition_header", '<orth>sample</orth>, Prep. with gen.,<sense><tr>meaning</tr></sense>', ["preposition"]),
        ("particle_is_not_conjunction", '<orth>sample</orth>, Particle,<sense><tr>meaning</tr></sense>', ["other"]),
        ("ambiguous_indeclinable_is_not_adverb", '<orth>sample</orth><itype>indecl.</itype><sense><tr>meaning</tr></sense>', []),
        ("first_adverb_pos_precedes_pronoun_comment", '<orth>sample</orth><pos>Adv.</pos>, related to a Pron.<sense/>', ["adverb"]),
        ("sense_level_preposition_is_not_headword", '<orth>sample</orth><sense><tr>meaning</tr><pos>Prep.</pos></sense>', []),
        ("kai_explicit_coordinated_adverb", '<orth>kai/</orth>, Conj., copulative, joining words and sentences,<sense><tr>and</tr>; also <pos>Adv.</pos>, <tr>even, also, just</tr></sense>', ["adverb", "conjunction"]),
        ("explicit_coordinated_preposition", '<orth>sample</orth><pos>Adv.</pos><sense><tr>meaning</tr>; also <pos>Prep.</pos>, <tr>another meaning</tr></sense>', ["adverb", "preposition"]),
        ("parenthetical_also_pos_is_not_coordinate", '<orth>sample</orth><pos>Conj.</pos><sense><tr>meaning</tr> (also <pos>Adv.</pos> of another word)</sense>', ["conjunction"]),
        ("earlier_open_parenthesis_blocks_coordinate", '<orth>sample</orth><pos>Conj.</pos><sense>(<foreign>another word</foreign><tr>meaning</tr>; also <pos>Adv.</pos>)</sense>', ["conjunction"]),
        ("etymological_also_pos_is_not_coordinate", '<orth>sample</orth><pos>Conj.</pos><sense><etym><tr>meaning</tr>; also <pos>Adv.</pos></etym></sense>', ["conjunction"]),
        ("quoted_also_pos_is_not_coordinate", '<orth>sample</orth><pos>Conj.</pos><sense><cit><quote><tr>meaning</tr>; also <pos>Adv.</pos></quote></cit></sense>', ["conjunction"]),
        ("derived_from_also_pos_is_not_coordinate", '<orth>sample</orth><pos>Conj.</pos><sense><tr>meaning</tr>; also derived from <pos>Adv.</pos></sense>', ["conjunction"]),
        ("later_sense_also_pos_is_not_coordinate", '<orth>sample</orth><pos>Conj.</pos><sense><tr>meaning</tr></sense><sense><tr>later meaning</tr>; also <pos>Adv.</pos></sense>', ["conjunction"]),
        ("coordinate_does_not_expand_nominal_categories", '<orth>sample</orth><pos>Adj.</pos><sense><tr>meaning</tr>; also <pos>Adv.</pos></sense>', ["nominal"]),
        ("pronoun_label", '<orth>sample</orth>, Indef. Pron.<sense/>', ["other"]),
        ("possessive_pronoun_abbreviation", '<orth>sample</orth><itype lang="greek">h/</itype><itype lang="greek">o/n</itype>, possess. Pron. of <per>1st pers.</per><etym>origin</etym>', ["other"]),
        ("possessive_adjective_remains_adjective", '<orth>sample</orth><itype lang="greek">h/</itype><itype lang="greek">o/n</itype>, possessive <pos>Adj.</pos> of <per>2nd pers.</per>', ["nominal"]),
        ("pronoun_after_neuter_orthography", '<orth>sample</orth><orth>neuter</orth>, Indef. Pron.<sense><tr>meaning</tr></sense>', ["other"]),
        ("pronoun_after_foreign_inflection", '<orth>sample</orth><foreign lang="greek">inflections</foreign>:—demonstr. Pron.,<sense><tr>meaning</tr></sense>', ["other"]),
        ("reflexive_pronoun_first_sense_introduction", '<orth>sample</orth><orth>dialect</orth><bibl><title>unrelated</title></bibl><foreign lang="greek">inflections</foreign> (also <sense><cit><quote>inflection</quote><bibl>source</bibl></cit>, al.), reflexive Pron., <tr>meaning</tr></sense>', ["other"]),
        ("article_introductory_pronoun_label", '<orth>sample</orth><orth>feminine</orth><gen lang="greek">to/</gen>, is, when thus written,<sense>demonstr. Pronoun.</sense><sense>other usage</sense>', ["other"]),
        ("citation_grammar_is_ignored", '<orth>sample</orth><sense><cit><quote>reflexive Pron.</quote></cit><tr>meaning</tr></sense>', []),
        ("foreign_definition_is_ignored", '<orth>sample</orth><foreign lang="en">demonstr. Pron.</foreign><sense><tr>meaning</tr></sense>', []),
        ("bibliography_title_is_ignored", '<orth>sample</orth><bibl><title>Pron.</title></bibl><sense><tr>meaning</tr></sense>', []),
        ("grammatical_usage_after_translation_is_ignored", '<orth>sample</orth><sense><tr>meaning</tr>: Pron. in this usage.</sense>', []),
        ("later_sense_pronoun_is_ignored", '<orth>sample</orth><sense>first usage</sense><sense>demonstr. Pron.</sense>', []),
        ("later_pronoun_comment_does_not_override_primary_pos", '<orth>sample</orth><pos>Adj.</pos> (as a relative Pron.)<sense/>', ["nominal"]),
        ("verb_discussing_preposition_is_not_preposition", '<orth>sample</orth><foreign lang="greek">principal part</foreign>; Prep. postponed in <foreign lang="greek">example</foreign>: <sense><tr>destroy</tr></sense>', []),
        ("translation_is_not_pos", '<orth>sample</orth><sense><tr>run</tr><tns>pres.</tns></sense>', []),
        ("sense_gender_is_not_headword", '<orth>sample</orth><sense><gen lang="greek">o(</gen></sense>', []),
        ("etymology_is_not_headword", '<orth>sample</orth><etym><tns>pres.</tns></etym>', []),
        ("xref_is_not_headword", '<orth>sample</orth><xr><ref><pos>Adj.</pos></ref></xr>', []),
        ("second_orthography_is_not_headword", '<orth>sample</orth><orth>another</orth><gen lang="greek">o(</gen>', []),
        ("all_genders_are_ambiguous", '<orth>sample</orth><gen lang="greek">o(</gen><gen lang="greek">h(</gen><gen lang="greek">to/</gen>', []),
        ("no_lexeme_suffix_guess", '<orth>samplew</orth><sense><tr>some English gloss</tr></sense>', []),
    ]
    for name, body, expected in cases:
        node = ET.fromstring(f'<entryFree id="test" key="sample">{body}</entryFree>')
        actual, _ = classify_entry(node)
        if actual != expected:
            raise AssertionError(f"{name}: {actual}, expected {expected}")
    print(f"LSJ POS extractor self-tests: {len(cases)} passed", flush=True)


def build(sources: Path, output: Path, provenance_path: Path) -> None:
    base_meta = json.loads((APP_ROOT / "data/provenance.json").read_text(encoding="utf-8"))
    expected = base_meta["lsjSourceFiles"]
    if len(expected) != 27:
        raise ValueError("Expected exactly 27 pinned LSJ XML source files")
    for row in expected:
        path = sources / "perseus_lsj" / row["file"]
        if path.stat().st_size != row["bytes"] or sha256(path) != row["sha256"]:
            raise ValueError(f"Source does not match the existing bundled lexicon: {path.name}")

    entries = {}
    counts = Counter({"classified": 0, "unclassified": 0, "nominal": 0, "verb": 0, "adverb": 0, "conjunction": 0, "preposition": 0, "other": 0, "multipleCategories": 0})
    reasons = Counter()
    example_ids = {"n6", "n10", "n64", "n126", "n319", "n71882", "n104655", "n105175", "n23708", "n44308", "n46801", "n91428", "n99819", "n17907", "n34194", "n95610", "n104051", "n76062", "n13096", "n51951", "n71308", "n34700", "n88443"}
    examples = []
    for row in expected:
        path = sources / "perseus_lsj" / row["file"]
        for _, entry in ET.iterparse(path, events=("end",)):
            if entry.tag != "entryFree":
                continue
            ident = entry.get("id", "")
            if not ident or ident in entries:
                raise ValueError(f"Missing or duplicate entry ID: {ident}")
            categories, evidence = classify_entry(entry)
            entries[ident] = categories
            counts["classified" if categories else "unclassified"] += 1
            for category in categories:
                counts[category] += 1
            if len(categories) > 1:
                counts["multipleCategories"] += 1
            reasons.update(evidence)
            if ident in example_ids:
                examples.append({
                    "id": ident, "key": entry.get("key"), "file": row["file"],
                    "categories": categories, "evidence": evidence,
                })
            entry.clear()
        print("Classified source:", row["file"], flush=True)
    if len(entries) != base_meta["lsjEntries"]:
        raise ValueError(f"Entry coverage mismatch: {len(entries)} vs {base_meta['lsjEntries']}")

    meta = {
        "schemaVersion": 2,
        "source": "Perseus Digital Library, LSJ TEI XML grammatical headers",
        "commit": LSJ_COMMIT,
        "license": "CC BY-SA 4.0",
        "entryCount": len(entries),
        "counts": dict(sorted(counts.items())),
        "classification": "Conservative entry-level grammatical header extraction; unknown entries have an empty category array.",
        "nominalIncludes": ["noun", "adjective"],
        "categories": ["nominal", "verb", "adverb", "conjunction", "preposition", "other"],
        "limitations": [
            "No POS is inferred from a headword suffix, an English translation, an etymology, a cross-reference, or a grammatical tag inside a later sense.",
            "Single gender articles and explicitly tagged adjective paradigms are nominal evidence, not a complete distinction between nouns, adjectives, pronouns and numerals. Confirmed exact Morpheus analysis takes precedence for a word form.",
            "Many verb and cross-reference entries lack explicit grammatical headers and remain unclassified. Missing evidence does not mean that an entry is not a noun, adjective or verb.",
            "The first grammatical header is used; later sense-level changes of part of speech are not inferred. Explicit Adv., Conj. and Prep. labels retain separate categories. Other includes articles, pronouns, particles and other function-word classes; it is never promoted wholesale to adverb.",
            "The first explicit lexical POS marker takes precedence. Later POS markers can describe a related, compared, or unattested word and are not unioned indiscriminately. A second function subtype is retained only for an unparenthesized 'also <pos>Adv./Conj./Prep.</pos>' immediately following the first sense's first direct translation; no nominal/verbal category is expanded by this exception.",
            "Explicit pronoun labels may also be read from introductory prose after inflection spans or in the first sense before its first translation. Quotation, bibliography and foreign-span contents are never inspected by this fallback. The wider fallback does not interpret preposition or other POS mentions in paradigms.",
        ],
    }
    payload = {"meta": meta, "entries": entries}
    data = json.dumps(payload, ensure_ascii=False, separators=(",", ":")).encode("utf-8")
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_bytes(gzip.compress(data, compresslevel=9, mtime=0))
    provenance = {
        **meta,
        "sourceURL": f"https://github.com/PerseusDL/lexica/tree/{LSJ_COMMIT}/CTS_XML_TEI/perseus/pdllex/grc/lsj",
        "lsjSourceFiles": expected,
        "evidenceCounts": dict(sorted(reasons.items())),
        "validationExamples": examples,
        "outputSha256": sha256(output),
        "outputBytes": output.stat().st_size,
        "uncompressedBytes": len(data),
        "extractor": "tools/build_lsj_pos.py",
        "extractorSha256": sha256(Path(__file__)),
    }
    provenance_path.write_text(json.dumps(provenance, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps({"entries": len(entries), "counts": meta["counts"], "outputBytes": output.stat().st_size, "sha256": sha256(output), "examples": examples}, ensure_ascii=False, indent=2), flush=True)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sources", type=Path, default=APP_ROOT.parent / "lexicon_sources")
    parser.add_argument("--output", type=Path, default=APP_ROOT / "data/lsj-pos.json.gz")
    parser.add_argument("--provenance", type=Path, default=APP_ROOT / "data/lsj-pos-provenance.json")
    parser.add_argument("--download", action="store_true")
    parser.add_argument("--self-test", action="store_true")
    args = parser.parse_args()
    self_test()
    if args.self_test:
        return
    if args.download:
        expected = json.loads((APP_ROOT / "data/provenance.json").read_text(encoding="utf-8"))["lsjSourceFiles"]
        download_sources(args.sources, expected)
    build(args.sources, args.output, args.provenance)


if __name__ == "__main__":
    main()
