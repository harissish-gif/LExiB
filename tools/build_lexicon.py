#!/usr/bin/env python3
"""Build the bundled LSJ/Morpheus database from pinned, public sources.

No third-party Python packages are needed. Network access is needed only for
--download. The application itself always uses the generated offline database.

Usage:
  python tools/build_lexicon.py --sources ../lexicon_sources --download
  python tools/build_lexicon.py --sources ../lexicon_sources
"""

from __future__ import annotations

import argparse
import concurrent.futures
import gzip
import hashlib
import html
import json
import re
import shutil
import tarfile
import unicodedata
import urllib.request
import xml.etree.ElementTree as ET
from collections import defaultdict
from pathlib import Path

LSJ_COMMIT = "1c34cdf756c63cf37db61bd366d733431dbd7aa0"
DIOGENES_DATA_COMMIT = "3514648bbd76757d93bae1faec4710763f90fca0"
MORPHEUS_COMMIT = "b1b33c56ef2338fe0dcd1893628ed638f00c0986"
LSJ_BASE = f"https://raw.githubusercontent.com/PerseusDL/lexica/{LSJ_COMMIT}"
MORPH_URL = (
    "https://raw.githubusercontent.com/pjheslin/diogenes-prebuilt-data/"
    f"{DIOGENES_DATA_COMMIT}/prebuilt-data.tar.xz"
)
ALPHABET = dict(zip("abgdezhqiklmncoprstufxywv", "αβγδεζηθικλμνξοπρστυφχψωϝ"))
DIACRITICS = {
    ")": "\u0313", "(": "\u0314", "/": "\u0301", "\\": "\u0300",
    "=": "\u0342", "+": "\u0308", "|": "\u0345", "_": "\u0304",
    "^": "\u0306", "?": "\u0323",
}
SPECIALS = {"#1": "ϟ", "#2": "ϛ", "#3": "ϙ", "#5": "ϡ", "%26": "\u0304", "%27": "\u0306"}
TOKEN = re.compile(r"(\*?)([()/\\=+|_^?]*)([a-zA-Z])([()/\\=+|_^?]*)")
BLOCK = re.compile(r"\{([^{}]*)\}")
RECORD = re.compile(r"(\d+) (\d+) ([^\t]+)\t([^\t]*)\t(.*)")


def beta_to_greek(value: str, *, lemma: bool = False) -> str:
    """Convert the Beta Code used in the two input datasets to NFC Greek.

    Uppercase requires '*'; this follows TLG rather than interpreting uppercase
    ASCII as uppercase Greek. Quantity marks in Morpheus/Perseus are retained.
    Homograph suffixes stay in the database key, not in the displayed lemma.
    """
    if lemma:
        value = re.sub(r"\d+(?=$|[,\s])", "", value)
    value = value.lstrip("!")  # source word-list marker, not a Greek letter
    for key in sorted(SPECIALS, key=len, reverse=True):
        value = value.replace(key, SPECIALS[key])

    def replace(match: re.Match) -> str:
        capital, before, letter, after = match.groups()
        greek = ALPHABET.get(letter.lower())
        if greek is None:
            return match.group(0)
        if capital:
            greek = greek.upper()
        elif letter.lower() == "s":
            following = value[match.end():]
            if not following or not re.match(r"(?:\*?[()/\\=+|_^?]*[a-zA-Z])", following):
                greek = "ς"
        marks = before + after
        # Unicode canonical order alone does not reorder equal-class accents.
        # Quantity, breathing/diaeresis, accent, subscript is the stable order.
        ordered = "".join(c for group in ("_^", "()+", "/\\=", "?", "|") for c in marks if c in group)
        return greek + "".join(DIACRITICS[c] for c in ordered)

    result = TOKEN.sub(replace, value)
    result = result.replace("'", "ʼ").replace(":", "·")
    return unicodedata.normalize("NFC", result)


def key_normalize(value: str, *, lower: bool = False, no_numbers: bool = False) -> str:
    value = re.sub(r"[_^\s-]", "", value).replace("\\", "/")
    if lower:
        value = value.replace("*", "")
    if no_numbers:
        value = re.sub(r"\d+$", "", value)
    return value.lower()


def greek_letters(value: str) -> str:
    return "".join(c for c in unicodedata.normalize("NFD", value).lower() if c in "αβγδεζηθικλμνξοπρσςτυφχψωϝ").replace("ς", "σ")


def plain_entry(element: ET.Element, inherited: str = "") -> str:
    """Keep every text node; turn explicitly Greek TEI spans into Unicode."""
    language = element.get("lang", element.get("{http://www.w3.org/XML/1998/namespace}lang", inherited))
    convert = beta_to_greek if language in ("greek", "grc") else (lambda x: x)
    chunks = []
    if element.tag == "sense" and element.get("n"):
        chunks.append(" " + element.get("n", "") + ". ")
    if element.text:
        chunks.append(convert(element.text))
    for child in element:
        chunks.append(plain_entry(child, language))
        if child.tail:
            chunks.append(convert(child.tail))
    return "".join(chunks)


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def download(sources: Path) -> None:
    folder = sources / "perseus_lsj"
    folder.mkdir(parents=True, exist_ok=True)
    def get_lsj(number: int) -> None:
        name = f"grc.lsj.perseus-eng{number}.xml"
        path = folder / name
        if not path.exists():
            urllib.request.urlretrieve(f"{LSJ_BASE}/CTS_XML_TEI/perseus/pdllex/grc/lsj/{name}", path)
        print("LSJ source:", name, path.stat().st_size, flush=True)
    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
        list(pool.map(get_lsj, range(1, 28)))
    archive = sources / "prebuilt-data.tar.xz"
    if not archive.exists():
        urllib.request.urlretrieve(MORPH_URL, archive)
    wanted = {"greek-analyses.txt", "grc.lsj.xml"}
    if any(not (sources / name).exists() for name in wanted):
        # Extract only known files by their basename; never extract archive paths.
        with tarfile.open(archive, "r:xz") as tar:
            for member in tar:
                name = Path(member.name).name
                if member.isfile() and name in wanted:
                    with tar.extractfile(member) as src, (sources / name).open("wb") as dst:
                        shutil.copyfileobj(src, dst)


def load_lsj(sources: Path):
    entries = []
    by_id = {}
    by_key = defaultdict(list)
    by_lower_key = defaultdict(list)
    by_no_number = defaultdict(list)
    digests = []
    for number in range(1, 28):
        name = f"grc.lsj.perseus-eng{number}.xml"
        path = sources / "perseus_lsj" / name
        digests.append({"file": name, "sha256": sha256(path), "bytes": path.stat().st_size})
        count = 0
        for _, element in ET.iterparse(path, events=("end",)):
            if element.tag != "entryFree":
                continue
            key = element.get("key", "")
            ident = element.get("id", "")
            if not key or not ident:
                raise ValueError(f"LSJ entry missing id/key in {name}")
            if ident in by_id:
                raise ValueError(f"Duplicate LSJ identifier: {ident}")
            entry = {
                "id": ident,
                "headword": beta_to_greek(key, lemma=True),
                "key": key,
                "text": re.sub(r"\s+", " ", plain_entry(element)).strip(),
            }
            entries.append(entry)
            by_id[ident] = entry
            by_key[key_normalize(key)].append(ident)
            by_lower_key[key_normalize(key, lower=True)].append(ident)
            by_no_number[key_normalize(key, lower=True, no_numbers=True)].append(ident)
            element.clear()
            count += 1
        print("Read", name, count, "entries", flush=True)
    return entries, by_id, by_key, by_lower_key, by_no_number, digests


def load_diogenes_offsets(path: Path) -> dict:
    """Resolve byte offsets to stable original LSJ IDs, not to entry contents.

    The formatter may nominate a neighbouring entry with confidence=0. Such
    offsets are never used as lexical matches.
    """
    result = {}
    with path.open("rb") as stream:
        while True:
            offset = stream.tell()
            line = stream.readline()
            if not line:
                break
            attrs = dict(re.findall(rb'(orig_id|key)="([^"]*)"', line[:500]))
            if b"key" in attrs:
                result[offset] = (
                    html.unescape(attrs.get(b"orig_id", b"").decode("utf-8")),
                    html.unescape(attrs[b"key"].decode("utf-8")),
                )
    return result


def split_morpheus_lemma(expression: str, form: str) -> tuple[str, str]:
    """Preserve compound notation while removing an explicit form clarification.

    Morpheus uses both 'inflected,lemma' and 'prefix,prefix-stem'. The former
    must not be confused with the latter. This follows the documented data
    format; no morphological analysis is invented here.
    """
    if "," not in expression:
        return expression, expression.rsplit("-", 1)[-1]
    pieces = expression.split(",")
    if "-" not in expression:
        return pieces[-1], pieces[-1]
    first = re.sub(r"[\\/=+_^]", "", pieces[0])
    observed = re.sub(r"[\\/=+_^]", "", form)
    if first == observed or (len(first) > 4 and first[1:-1] == observed[1:-1]):
        pieces = pieces[1:]
    full = ",".join(pieces)
    return full, pieces[-1].rsplit("-", 1)[-1]


def build(sources: Path, output: Path, manifest_output: Path) -> None:
    entries, by_id, by_key, by_lower_key, by_no_number, file_digests = load_lsj(sources)
    offsets = load_diogenes_offsets(sources / "grc.lsj.xml")
    groups = {}
    analyses_count = 0
    source_lines = 0
    confidence_zero = 0
    linked = 0
    with (sources / "greek-analyses.txt").open(encoding="utf-8") as source:
        for line in source:
            source_lines += 1
            form_beta, body = line.rstrip("\n").split("\t", 1)
            form = beta_to_greek(form_beta)
            for block in BLOCK.findall(body):
                match = RECORD.fullmatch(block)
                if not match:
                    raise ValueError(f"Unparsed Morpheus analysis on line {source_lines}: {block[:160]}")
                offset, confidence, expression, gloss, analysis = match.groups()
                confidence = int(confidence)
                analyses_count += 1
                if confidence == 0:
                    confidence_zero += 1
                key, lookup_key = split_morpheus_lemma(expression, form_beta)
                ids = list(by_key.get(key_normalize(key), []))
                if not ids:
                    ids = list(by_key.get(key_normalize(lookup_key), []))
                # This fallback is supported by a real Morpheus→LSJ link; a
                # confidence=0 "nearest alphabetical entry" is never accepted.
                if not ids and confidence >= 5 and int(offset) in offsets:
                    orig_id, source_key = offsets[int(offset)]
                    if orig_id in by_id and greek_letters(beta_to_greek(lookup_key, lemma=True)) == greek_letters(by_id[orig_id]["headword"]):
                        ids = [orig_id]
                    if not ids:
                        ids = list(by_key.get(key_normalize(source_key), []))
                # Case and homograph-only fallbacks do not alter the retained key.
                if not ids:
                    ids = list(by_lower_key.get(key_normalize(lookup_key, lower=True), []))
                if not ids and confidence >= 5:
                    ids = list(by_no_number.get(key_normalize(lookup_key, lower=True, no_numbers=True), []))
                if ids:
                    linked += 1
                group_key = (form, key)
                current = groups.get(group_key)
                if current is None:
                    current = {
                        "form": form,
                        "lemma": beta_to_greek(key, lemma=True),
                        "key": key,
                        "analysis": [],
                        "gloss": [],
                        "source": "Morpheus",
                        "entryIds": [],
                    }
                    groups[group_key] = current
                if analysis not in current["analysis"]:
                    current["analysis"].append(analysis)
                if gloss.strip() and gloss.strip() not in current["gloss"]:
                    current["gloss"].append(gloss.strip())
                for ident in ids:
                    if ident not in current["entryIds"]:
                        current["entryIds"].append(ident)
            if source_lines % 100000 == 0:
                print("Morpheus:", source_lines, "input forms,", len(groups), "grouped rows", flush=True)
    unique_forms = len({record["form"] for record in groups.values()})
    unique_analysis_count = sum(len(record["analysis"]) for record in groups.values())
    meta = {
        "version": "2026-12-04.1",
        "lsjEntries": len(entries),
        "morpheusForms": len(groups),
        "morpheusUniqueForms": unique_forms,
        "morpheusAnalyses": analyses_count,
        "morpheusUniqueAnalyses": unique_analysis_count,
        "morpheusSourceRows": source_lines,
        "sources": [
            {"name": "LSJ / Perseus Digital Library", "url": "https://github.com/PerseusDL/lexica", "license": "CC BY-SA 4.0", "commit": LSJ_COMMIT},
            {"name": "Morpheus / Perseus Digital Library", "url": "https://github.com/PerseusDL/morpheus", "license": "CC BY-SA 3.0 US", "commit": MORPHEUS_COMMIT},
            {"name": "Precomputed Morpheus analyses / Peter Heslin, Diogenes", "url": "https://github.com/pjheslin/diogenes-prebuilt-data", "license": "Source linguistic data retain their original licenses; see THIRD_PARTY", "commit": DIOGENES_DATA_COMMIT},
        ],
        "notes": [
            "All entryFree records from the 27 official Perseus LSJ XML files are included; complete entry text is retained as plain text with Greek spans converted from Beta Code to Unicode.",
            "Morpheus is a morphological analyzer. This bundle contains its real precomputed Greek analyses distributed by Diogenes, not a live generative Morpheus engine and not every theoretically possible inflection.",
            "morpheusForms counts distinct (observed form, lemma expression) pairs; morpheusUniqueForms counts distinct displayed Greek forms. Every source analysis was parsed; duplicate analyses within a pair were merged.",
            "Morpheus compound lemmas keep their segmented prefix notation; an LSJ link may identify the base lemma. Multiple analyses remain alternatives, not a single disambiguated reading.",
            "Diogenes confidence=0 alphabetical-neighbour pointers were not accepted as dictionary evidence. Exact independent key matches are still permitted.",
            "The leading ! marker in 365 source word-list rows was omitted from the displayed form; it is not a Greek letter. Original data are available at the pinned source URL.",
            "Some rare editorial symbols and source-text errors remain as supplied by the source. Original Beta Code lemma keys are retained for auditability.",
        ],
    }
    output.parent.mkdir(parents=True, exist_ok=True)
    # Stream JSON to avoid creating a second several-hundred-megabyte string.
    with output.open("wb") as raw:
        with gzip.GzipFile(fileobj=raw, mode="wb", mtime=0, compresslevel=9) as target:
            def write(value):
                target.write(json.dumps(value, ensure_ascii=False, separators=(",", ":")).encode("utf-8"))
            target.write(b'{"meta":')
            write(meta)
            target.write(b',"entries":[')
            for index, entry in enumerate(entries):
                if index:
                    target.write(b",")
                write(entry)
            target.write(b'],"forms":[')
            for index, row in enumerate(groups.values()):
                if index:
                    target.write(b",")
                row["analysis"] = "; ".join(row["analysis"])
                row["gloss"] = " / ".join(row["gloss"])
                write(row)
            target.write(b"]}")
    manifest = {
        **meta,
        "outputSha256": sha256(output),
        "outputBytes": output.stat().st_size,
        "lsjSourceFiles": file_digests,
        "morpheusSourceSha256": sha256(sources / "greek-analyses.txt"),
        "diogenesArchiveSha256": sha256(sources / "prebuilt-data.tar.xz"),
        "diogenesDictionarySha256": sha256(sources / "grc.lsj.xml"),
        "sourceAnalysesWithLinkedLSJ": linked,
        "sourceAnalysesWithAlphabeticalFallbackNotTrusted": confidence_zero,
    }
    manifest_output.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps({key: value for key, value in manifest.items() if key != "lsjSourceFiles"}, ensure_ascii=False, indent=2), flush=True)


def main() -> None:
    project = Path(__file__).resolve().parents[1]
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sources", type=Path, default=project.parent / "lexicon_sources")
    parser.add_argument("--output", type=Path, default=project / "data" / "lexicon.json.gz")
    parser.add_argument("--download", action="store_true", help="Download the pinned public datasets when absent")
    args = parser.parse_args()
    args.sources.mkdir(parents=True, exist_ok=True)
    if args.download:
        download(args.sources)
    build(args.sources, args.output, args.output.parent / "provenance.json")


if __name__ == "__main__":
    main()
