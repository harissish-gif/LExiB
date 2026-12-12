#!/usr/bin/env python3
"""Exercise the real embedded dictionaries through a private local release server.

Run from any directory with Python 3 (standard library only):
  python tools/verify_release_api.py --binary /path/to/linearb --report report.json

The executable must be runnable on the host. The server's private session URL and
authentication cookie remain in memory and are never included in the report.
Optional --fixtures saves selected, token-free API response bodies for review.
"""

import argparse
import gzip
import hashlib
import http.cookiejar
import json
import mmap
from pathlib import Path
import queue
import re
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone


VERSION = "1.5.5"
# Rule changes must not silently replace any dictionary or POS annotation.
# Pin all four packages independently of their editable provenance manifests.
SOURCE_ASSETS = {
    "lexicon": (28378990, "1afc05b8c8e9809d179f0b822567e75fdca4f5208065707b21d9a058c49db07a"),
    "lsj-pos": (327682, "3327c26c3e74784736294023184fdb2dd4e1110f105fa027f7cd0022ce306cb9"),
    "morpheus-pos": (443521, "b0b434e30e7fe3cf489e5e75ba69022ce763d90db5eff3b08e067b28e6bcaeab"),
    "hesychius": (4377874, "381dca48d49dd92a9c26d2cba5ee426392174f9257c4f46d1f7bdc9528d20fa4"),
}
SPECIFIC = ("nominal", "verb", "adverb", "conjunction", "preposition")
SELECTIONS = {label: {label} for label in SPECIFIC}
SELECTIONS.update(both={"nominal", "verb"}, all_supported=set(SPECIFIC))
ALL_LABELS = set(SPECIFIC) | {"other"}
TERMS = ("a-ko-ro", "pa-ta", "e-ke", "nu", "ka", "e", "po-ro")


def write_json(path, value):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def key(match):
    return match["form"], match.get("lemmaKey", "")


def stable_statistics(word):
    return {k: v for k, v in word["statistics"].items() if k != "displayedEntries"}


class ReleaseGate:
    def __init__(self, binary, report_path, fixtures=None, oracle=None, baseline=None, expected_version=VERSION):
        self.binary = binary
        self.expected_version = expected_version
        self.oracle_path = oracle
        self.baseline = baseline
        self.oracle = json.loads(oracle.read_text()) if oracle else None
        self.excluded_ids = set(self.oracle["excludedEntryIds"]) if self.oracle else set()
        self.report_path = report_path
        self.fixtures = fixtures
        self.process = None
        self.origin = None
        self.secrets = []
        self.stderr = []
        self.assertions = 0
        self.requests = 0
        self.cached = {}
        self.report = {
            "version": expected_version,
            "passed": False,
            "generatedAtUTC": datetime.now(timezone.utc).isoformat(),
            "checks": [],
            "examples": {},
        }

    def check(self, condition, message):
        self.assertions += 1
        if not condition:
            raise AssertionError(message)

    def redact(self, text):
        for secret in self.secrets:
            text = text.replace(secret, "[private session]")
        return re.sub(r"https?://(?:127\.0\.0\.1|localhost|\[::1\]):\d+[^\s\"']*", "[loopback URL]", text)

    def request(self, route, payload=None):
        headers = {"Origin": self.origin}
        data = None
        if payload is not None:
            data = json.dumps(payload, ensure_ascii=False).encode("utf-8")
            headers["Content-Type"] = "application/json"
        request = urllib.request.Request(self.origin + route, data=data, headers=headers)
        self.requests += 1
        with self.opener.open(request, timeout=90) as response:
            return json.load(response)

    def start(self):
        started = time.monotonic()
        self.process = subprocess.Popen(
            [str(self.binary), "--no-browser", "--idle-timeout=0"],
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, encoding="utf-8",
        )
        lines = queue.Queue()

        def drain(stream, destination):
            for line in stream:
                destination(line.strip())

        threading.Thread(target=drain, args=(self.process.stdout, lines.put), daemon=True).start()
        threading.Thread(target=drain, args=(self.process.stderr, self.stderr.append), daemon=True).start()
        deadline = started + 120
        private_url = None
        while time.monotonic() < deadline:
            try:
                line = lines.get(timeout=0.25)
            except queue.Empty:
                if self.process.poll() is not None:
                    raise RuntimeError("Server exited before opening its local endpoint")
                continue
            match = re.search(r"http://127\.0\.0\.1:\d+/\?token=\S+", line)
            if match:
                private_url = match.group(0)
                break
        self.check(private_url is not None, "Server did not provide its private endpoint within 120 seconds")
        parsed = urllib.parse.urlsplit(private_url)
        self.check(parsed.scheme == "http" and parsed.hostname == "127.0.0.1", "Server must listen on loopback")
        self.origin = urllib.parse.urlunsplit((parsed.scheme, parsed.netloc, "", "", ""))
        self.secrets.extend([private_url, urllib.parse.parse_qs(parsed.query)["token"][0]])
        cookies = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cookies))
        with self.opener.open(private_url, timeout=30) as response:
            response.read()
        self.secrets.extend(cookie.value for cookie in cookies)
        while time.monotonic() < deadline:
            meta = self.request("/api/meta")
            if meta.get("error"):
                raise RuntimeError(meta["error"])
            if not meta.get("loading"):
                break
            time.sleep(0.25)
        else:
            raise RuntimeError("Embedded dictionaries did not finish loading within 120 seconds")
        self.check(meta["appVersion"] == self.expected_version, "Unexpected application version")
        self.check(set(meta["partOfSpeechCounts"]) == ALL_LABELS | {"unknown"}, "Metadata category labels changed")
        self.meta = meta
        self.report["startupSeconds"] = round(time.monotonic() - started, 3)
        self.report["classificationCounts"] = meta["partOfSpeechCounts"]
        self.report["dictionaryCounts"] = {
            k: meta[k] for k in ("lsjEntries", "morpheusForms", "morpheusUniqueForms", "indexedFormLemmaPairs", "spellingKeys", "hesychiusEntries", "hesychiusForms", "hesychiusIndexedForms", "hesychiusLookupOnlyForms", "hesychiusExcludedByLSJEntries", "hesychiusExcludedByLSJForms", "hesychiusAvailableEntries", "hesychiusAvailableForms") if k in meta
        }

    def stop(self):
        if self.process is None:
            return
        if self.process.poll() is None and self.origin is not None:
            try:
                self.request("/api/quit", {})
            except (OSError, ValueError):
                pass
        if self.process.poll() is None:
            try:
                self.process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                self.process.terminate()
                try:
                    self.process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    self.process.kill()
                    self.process.wait(timeout=5)

    def source_integrity(self):
        root = Path(__file__).resolve().parents[1]
        self.report["binarySha256"] = hashlib.sha256(self.binary.read_bytes()).hexdigest()
        assets = {}
        with self.binary.open("rb") as handle, mmap.mmap(handle.fileno(), 0, access=mmap.ACCESS_READ) as executable:
            for name in ("lexicon", "lsj-pos", "morpheus-pos", "hesychius"):
                raw = (root / "data" / (name + ".json.gz")).read_bytes()
                digest = hashlib.sha256(raw).hexdigest()
                expected_bytes, expected_digest = SOURCE_ASSETS[name]
                self.check(len(raw) == expected_bytes and digest == expected_digest, "Immutable dictionary/POS package changed: " + name)
                provenance_name = "provenance.json" if name == "lexicon" else name + "-provenance.json"
                provenance = json.loads((root / "data" / provenance_name).read_text(encoding="utf-8"))
                self.check(digest == provenance["outputSha256"], name + " differs from its recorded provenance")
                self.check(len(raw) == provenance["outputBytes"], name + " byte count differs from provenance")
                self.check(executable.find(raw) >= 0, name + " source bytes are not embedded in this executable")
                assets[name] = {"sha256": digest, "bytes": len(raw), "embeddedBytesVerified": True}
                if name == "hesychius":
                    assets[name].update(schemaVersion=provenance["schemaVersion"])
                    self.hesychius = json.loads(gzip.decompress(raw))
                    self.hesychius_provenance = provenance
                elif name != "lexicon":
                    assets[name].update(schemaVersion=provenance["schemaVersion"], commit=provenance["commit"])
        self.report["assets"] = assets
        self.report["checks"].append("Original lexicon, POS sidecars and actual Hesychius data are embedded and match provenance")

    def analyze(self, term, category, limit=500, offset=0):
        response = self.request("/api/analyze", {
            "input": term,
            "options": {"partOfSpeech": category, "limit": limit, "offset": offset, "clitics": False},
        })
        self.check(len(response["words"]) == 1, "Expected one term: " + term)
        word = response["words"][0]
        self.check(word["partOfSpeech"] == category, "Selected category was not preserved")
        stats = word["statistics"]
        self.check(stats["status"] == "complete", "Incomplete analysis: " + term)
        self.check(word["diagram"]["status"] == "ready", "Missing diagram: " + term)
        if word["transliteration"] in {"a-ko-ro", "pa-ta", "e-qe-ta"}:
            self.check(all(not re.search(r"[0-9\u2080-\u2089]", slot["label"]) for slot in word["diagram"]["slots"]), "Ordinary phonetic positions gained numeric suffixes")
        self.check(stats["candidateEntries"] == stats["checkedEntries"] + stats["excludedEntries"], "Candidate count partition failed: " + term)
        self.check(stats["matchedEntries"] == word["totalMatches"], "Merged match count mismatch")
        self.check(stats["displayedEntries"] == len(word["matches"]), "Displayed count mismatch")
        self.check(isinstance(word["matchedPhonetics"], list), "Phonetic index must be an array, even when empty")
        self.check(len(word["matchedPhonetics"]) == stats["matchedForms"], "Complete phonetic index/count mismatch")
        self.check(sum(item["matchCount"] for item in word["matchedPhonetics"]) == word["totalMatches"], "Phonetic index does not cover all merged rows")
        self.check(word["matchOffset"] == min(offset, word["totalMatches"]), "Incorrect page offset")
        self.check(word["nextOffset"] == word["matchOffset"] + len(word["matches"]), "Incorrect next page offset")
        self.check(word["hasMore"] == (word["nextOffset"] < word["totalMatches"]), "Incorrect hasMore")
        self.check(word["truncated"] == (word["matchOffset"] > 0 or word["hasMore"]), "Incorrect truncated flag")
        self.check(all(p["kind"] in {"documented", "literal", "lexicon"} for p in word["phonetics"]), "Unlabelled phonetic preview")
        for match in word["matches"]:
            self.check(not self.excluded_ids.intersection(match["entryIds"]), "Suppressed Hesychius lemma reached analysis")
            labels = set(match["partsOfSpeech"])
            self.check(labels <= ALL_LABELS, "Unexpected POS label")
            if category != "all":
                self.check(bool(labels) and labels <= SELECTIONS[category], "Result contains excluded or unknown POS: " + repr(key(match)))
        if category != "all":
            self.check(stats["unclassifiedEntries"] <= stats["excludedEntries"], "Unknown candidate was not excluded")
        return word

    def full(self, term, category):
        identity = term, category
        if identity in self.cached:
            return self.cached[identity]
        first = self.analyze(term, category)
        matches = list(first["matches"])
        offsets = [first["matchOffset"]]
        page = first
        while page["hasMore"]:
            self.check(page["nextOffset"] > page["matchOffset"], "Pagination did not advance")
            page = self.analyze(term, category, offset=page["nextOffset"])
            self.check(page["matchedPhonetics"] == first["matchedPhonetics"], "Phonetic index changed across pages")
            self.check(page["lemmaGroups"] == first["lemmaGroups"], "Lemma groups changed across pages")
            self.check(stable_statistics(page) == stable_statistics(first), "Counters changed across pages")
            offsets.append(page["matchOffset"])
            matches.extend(page["matches"])
        self.check(len(matches) == first["totalMatches"], "Pagination omitted matches")
        self.check(len({key(m) for m in matches}) == len(matches), "Pagination repeated a merged match")
        expected = {}
        for position, match in enumerate(matches):
            item = expected.setdefault(match["phonetic"], {
                "phonetic": match["phonetic"], "greekForms": [], "matchCount": 0, "firstMatchOffset": position,
            })
            item["matchCount"] += 1
            if match["form"] not in item["greekForms"]:
                item["greekForms"].append(match["form"])
        self.check(list(expected.values()) == first["matchedPhonetics"], "Phonetic index order, forms, count or first offset is inconsistent")
        self.check(len({m["form"] for m in matches}) == first["statistics"]["matchedWords"], "Matched Greek surface count mismatch")
        groups = first["lemmaGroups"]
        self.check(len(groups) == first["totalLemmas"], "Lemma count does not equal complete groups")
        self.check(sum(g["matchCount"] for g in groups) == len(matches), "Lemma groups do not partition matches")
        offsets = []
        for group in groups:
            self.check(not self.excluded_ids.intersection(group["entryIds"]), "Suppressed Hesychius lemma reached groups")
            self.check(group["formCount"] == len(group["forms"]), "Grouped form count is inconsistent")
            self.check(group["matchCount"] == sum(f["matchCount"] for f in group["forms"]), "Grouped row count is inconsistent")
            for form in group["forms"]:
                positions = form["matchOffsets"]
                self.check(positions == sorted(set(positions)) and len(positions) == form["matchCount"], "Grouped offsets repeat or lose matches")
                self.check(positions and form["firstMatchOffset"] == positions[0], "Grouped first offset is stale")
                for position in positions:
                    self.check(0 <= position < len(matches), "Grouped offset outside complete result")
                    row = matches[position]
                    self.check(row["form"] == form["form"] and row["lemmaKey"] == group["lemmaKey"], "Grouped offset points to another lemma/form")
                offsets.extend(positions)
        self.check(sorted(offsets) == list(range(len(matches))), "Lemma/form groups lose or repeat a match")
        self.cached[identity] = first, matches
        self.report["examples"].setdefault(term, {})[category] = {
            "total": len(matches), "statistics": first["statistics"], "pageOffsets": offsets,
            "completePhoneticIndexSize": len(first["matchedPhonetics"]),
        }
        return first, matches

    def verify_standard_eqeta(self):
        formats = {"latin": "e-qe-ta", "unicode": "𐀁-𐀤-𐀲", "numeric": "*38-*78-*59"}
        results = {}
        references = {}
        sign_reference = None
        for spelling, term in formats.items():
            for category in ("all", "both", "all_supported") + SPECIFIC:
                word, matches = self.full(term, category)
                self.check(word["transliteration"] == "e-qe-ta", "e-qe-ta normalization failed")
                self.check([s["label"] for s in word["tokens"]] == ["e", "qe", "ta"], "e-qe-ta tokens differ")
                self.check([s["id"] for s in word["tokens"]] == ["*38", "*78", "*59"], "e-qe-ta sign IDs differ")
                self.check(word["statistics"]["searchKeys"] > 0, "e-qe-ta index lookup missing")
                readings = word["phonetics"]
                self.check(0 < len(readings) <= 12 and all(p["kind"] in {"literal", "lexicon"} for p in readings), "e-qe-ta must use ordinary readings, without a bespoke documented reconstruction")
                self.check(all(not ({"sources", "relatedForms", "relatedEntryIds"} & p.keys()) for p in readings), "Removed bibliographic fields remain in ordinary readings")
                if matches:
                    self.check(all(p["kind"] == "lexicon" and any(m["phonetic"] == p["phonetic"] and m["form"] == p["greek"] for m in matches) for p in readings), "e-qe-ta lexical preview contains a result absent from its ordinary full match set")
                else:
                    self.check(all(p["kind"] == "literal" for p in readings), "Unmatched e-qe-ta received invented lexical confirmation")
                self.check(not re.search(r"Montecchi|Ilievski|Βιβλιογραφική ανασύνθεση", json.dumps(readings, ensure_ascii=False)), "Removed bespoke historical attribution remains in the preview")
                self.check(word["diagram"]["status"] == "ready", "Ordinary q-series diagram is unavailable")
                signs = word["tokens"], word["diagram"]
                if sign_reference is None:
                    sign_reference = signs
                self.check(signs == sign_reference, "Input format or POS selection altered e-qe-ta sign/diagram rules")
                # POS selection can now alter real lexical q-outcome matches;
                # each selection must still be identical across input formats.
                comparable = (word["statistics"], readings, matches, word["matchedPhonetics"])
                references.setdefault(category, comparable)
                self.check(comparable == references[category], "Input format altered e-qe-ta results for " + category)
                if category == "all_supported":
                    results[spelling] = {"input": term, "totalMatches": len(matches), "statistics": word["statistics"], "diagram": word["diagram"], "readings": readings}
                    self.fixture("e-qe-ta-" + spelling + ".json", word)
        self.report["eqeta"] = {"formats": results, "ordinaryAnalysisOnly": True}
        self.report["checks"].append("e-qe-ta: three input formats agree in every POS mode; ordinary q-outcome matches are allowed, previews are grounded in the full match set, and no bespoke historical card/fields are injected")

    def verify_category_unions(self):
        unions = {}
        for term in TERMS:
            sets = {}
            for category in SPECIFIC + ("both", "all_supported", "all"):
                word, matches = self.full(term, category)
                sets[category] = {key(m) for m in matches}
                sample = self.analyze(term, category, limit=20)
                self.check(sample["matchedPhonetics"] == word["matchedPhonetics"], "Display limit changed complete index")
                self.check(stable_statistics(sample) == stable_statistics(word), "Display limit changed totals")
                self.check(sample["matches"] == matches[:20], "First 20 differ from complete ranked results")
            union = set().union(*(sets[c] for c in SPECIFIC))
            self.check(sets["all_supported"] == union, "Supported union differs from individual categories: " + term)
            self.check(sets["both"] == sets["nominal"] | sets["verb"], "Nominal/verb union differs from its individual categories: " + term)
            self.check(union <= sets["all"], "Unfiltered results omitted a classified match: " + term)
            unions[term] = {"unionCount": len(union), "selectionCounts": {c: len(v) for c, v in sets.items()}, "equal": True}
        examples = (("nu", "adverb", "νῦν"), ("ka", "conjunction", "καί"), ("e", "preposition", "ἐν"), ("po-ro", "preposition", "πρός"))
        verified = []
        for term, category, form in examples:
            word, matches = self.full(term, category)
            rows = [m for m in matches if m["form"] == form]
            self.check(bool(rows), "Requested real POS example is absent: " + repr((term, category, form)))
            self.check(all(m["partsOfSpeech"] == [category] for m in rows), "Known example leaked an excluded class")
            verified.append({"input": term, "selection": category, "form": form, "matches": rows})
            self.fixture(term + "-" + category + ".json", word)
        self.report["categoryUnions"] = unions
        self.report["newPOSExamples"] = verified
        self.report["checks"].append("Seven real spellings exercise all eight filters: supported/nominal-verb unions are exact subsets of unfiltered results; every displayed row respects selection and real POS examples remain available")

    def verify_new_rule_examples(self):
        # These are mechanically compatible examples from the supplied files,
        # not privileged translations or additions to the immutable dictionaries.
        cases = (
            ("qa-si-re-u", "βασιλεύς", "q labial outcome before a"),
            ("qe", "τε", "q dental outcome before e"),
            ("wa-na-ka", "ἄναξ", "w loss with final stop+s"),
            ("ko-to-na", "κτοίνα", "unwritten diphthongal i"),
            ("ko-to-i-na", "κτοίνα", "explicit diphthongal i"),
            ("to-ra", "θώραξ", "whole final stop+s omission"),
            ("to-ra-ka", "θώραξ", "backwards-copy final auxiliary vowel"),
            ("pe-ma", "πέμμα", "single spelling of a geminate"),
            ("e", "εὖ", "permitted unwritten diphthongal u"),
        )
        verified = []
        for term, form, reason in cases:
            word, matches = self.full(term, "all")
            rows = [m for m in matches if m["form"] == form]
            self.check(bool(rows), "Supplied-rule dictionary compatibility is absent: " + repr((term, form, reason)))
            self.check(all(m["rules"] for m in rows), "New compatibility lacks a rule explanation: " + term)
            self.check(any(form in p["greekForms"] for p in word["matchedPhonetics"]), "New compatible form is absent from the complete phonetic index")
            verified.append({"term": term, "form": form, "rule": reason, "matchedEntries": len(rows), "totalMatches": len(matches)})
        diagram = self.analyze("a-e-o", "all")["diagram"]
        for label, diphthong in (("A", "au"), ("E", "eu"), ("O", "ou")):
            self.check(any(slot["label"] == label and diphthong in slot["values"] for slot in diagram["slots"]), "Supplied diphthong alternative missing from diagram: " + diphthong)
        self.report["newRuleExamples"] = verified
        self.report["checks"].append("Source-grounded q outcomes, w loss, explicit/unwritten diphthongs, final clusters and gemination recover real dictionary forms through the generic matcher")

    def verify_aiklon(self):
        ranks = {}
        for category in ("all", "nominal", "verb", "both", "all_supported"):
            word, matches = self.full("a-ko-ro", category)
            current = {form: next((i + 1 for i, m in enumerate(matches) if m["form"] == form), None) for form in ("αἶκλον", "ἄικλον")}
            if category == "verb":
                self.check(all(rank is None for rank in current.values()), "Aiklon classified as a verb")
            else:
                self.check(all(rank is not None for rank in current.values()), "Aiklon variants missing after the rule update")
                self.check(any(m["form"] == "αἶκλον" and "LSJ" in m["sources"] for m in matches), "LSJ αἶκλον attribution lost")
                self.check(any(m["form"] == "ἄικλον" and "Morpheus" in m["sources"] for m in matches), "Morpheus ἄικλον attribution lost")
                indexed = [p for p in word["matchedPhonetics"] if p["phonetic"] == "aiklon"]
                self.check(len(indexed) == 1 and {"αἶκλον", "ἄικλον"} <= set(indexed[0]["greekForms"]), "Complete index lost an aiklon variant")
                self.check(indexed[0]["firstMatchOffset"] == next(i for i, m in enumerate(matches) if m["phonetic"] == "aiklon"), "Aiklon index points to a stale rank")
                self.check(any(p["firstMatchOffset"] >= 20 for p in word["matchedPhonetics"]), "No beyond-first-page phonetic group remains to exercise complete-index paging")
            for limit in (20, 50, 100):
                gathered = []
                offset = 0
                while True:
                    page = self.analyze("a-ko-ro", category, limit=limit, offset=offset)
                    self.check(page["matchedPhonetics"] == word["matchedPhonetics"], "a-ko-ro index changed with paging")
                    self.check(stable_statistics(page) == stable_statistics(word), "a-ko-ro counters changed with paging")
                    self.check(page["matches"] == matches[offset:offset + limit], "a-ko-ro ranking/page content changed")
                    gathered.extend(page["matches"])
                    if not page["hasMore"]:
                        break
                    offset = page["nextOffset"]
                self.check(gathered == matches, "a-ko-ro paging omitted or duplicated rows")
            past_end = self.analyze("a-ko-ro", category, limit=20, offset=len(matches) + 10)
            self.check(past_end["matches"] == [] and past_end["matchedPhonetics"] == word["matchedPhonetics"], "Past-end page lost the complete index")
            ranks[category] = {"total": len(matches), "ranksOneBased": current, "limitsChecked": [20, 50, 100]}
            if category == "both":
                self.fixture("a-ko-ro-both-complete.json", word)
        self.report["aiklon"] = ranks
        self.report["checks"].append("Both a-ko-ro aiklon variants retain their sources; full fresh results establish ranks/totals, and complete indices remain identical through limits 20/50/100 and all offsets")

    def verify_lookup(self):
        cases = (("αἶκλον", "nominal"), ("ἔχω", "verb"), ("νῦν", "adverb"), ("καί", "conjunction"), ("ἐν", "preposition"), ("ὁ", "other"))
        lookup = []
        for form, expected in cases:
            result = self.request("/api/search?" + urllib.parse.urlencode({"q": form, "limit": 200}))
            exact = [m for m in result["results"] if m["form"] == form]
            self.check(any(expected in m["partsOfSpeech"] for m in exact), "Independent dictionary lookup lacks expected category: " + form)
            self.check(all(set(m["partsOfSpeech"]) <= ALL_LABELS for m in result["results"]), "Independent lookup emitted an unsupported label")
            lookup.append({"query": form, "expectedCategory": expected, "exactMatches": exact})
        multi = self.request("/api/search?" + urllib.parse.urlencode({"q": "μέχρι", "limit": 200}))
        lookup.append({"query": "μέχρι", "exactMatches": [m for m in multi["results"] if m["form"] == "μέχρι"]})
        self.report["dictionaryLookup"] = lookup
        self.report["checks"].append("Independent dictionary lookup exposes all five supported category labels and other")

    def verify_hesychius(self):
        self.check(self.oracle is not None, "Independent headword audit is required")
        entries, forms = self.hesychius["entries"], self.hesychius["forms"]
        by_id = {entry["id"]: entry for entry in entries}
        self.check(len(entries) == len(by_id) == 50768, "Hesychius source entry coverage changed")
        self.check(len(forms) == len(entries), "Source headword/form coverage changed")
        self.check(all(e["source"] == "Hesychius" and e["id"].startswith("hesychius:") and e["key"] == e["id"] for e in entries), "Hesychius source ownership changed")
        self.check(all(e["text"] and e["headword"] and "oldid=" in e["url"] for e in entries), "Hesychius source provenance is missing")
        self.check(self.excluded_ids <= by_id.keys(), "Oracle contains unknown source entries")
        for name, digest in self.oracle["sourceSha256"].items():
            self.check(digest == self.report["assets"][name.removesuffix(".json.gz")]["sha256"], "Independent oracle targets different source bytes")
        excluded_forms = sum(bool(self.excluded_ids.intersection(f["entryIds"])) for f in forms)
        expected = {"hesychiusEntries": len(entries), "hesychiusForms": len(forms),
                    "hesychiusExcludedByLSJEntries": len(self.excluded_ids), "hesychiusExcludedByLSJForms": excluded_forms,
                    "hesychiusAvailableEntries": len(entries) - len(self.excluded_ids), "hesychiusAvailableForms": len(forms) - excluded_forms}
        for name, count in expected.items():
            self.check(self.meta[name] == count, "Hesychius metadata disagrees with independent corpus audit: " + name)
        self.check(self.meta["hesychiusIndexedForms"] + self.meta["hesychiusLookupOnlyForms"] == expected["hesychiusAvailableForms"], "Available indexed/lookup-only partition failed")
        self.check(0 < self.meta["hesychiusIndexedForms"] < expected["hesychiusAvailableForms"], "Available indexable/lookup-only coverage is missing")
        removed = []
        for term, form, ident in (("nu", "νῦν", "hesychius:nu:728"), ("e", "ἐν", "hesychius:epsilon:2568"), ("po-ro", "πρός", "hesychius:pi:3641"), ("a-ko-ro", "ἀγρός", "hesychius:alpha:823")):
            word, matches = self.full(term, "all")
            self.check(ident in self.excluded_ids, "Removed example absent from oracle")
            self.check(not any(ident in m["entryIds"] for m in matches), "Shared Hesychius headword was not suppressed: " + form)
            self.check(any(m["form"] == form and "LSJ" in m["sources"] for m in matches), "Original LSJ match was lost: " + form)
            removed.append({"term": term, "form": form, "excludedHesychiusEntryId": ident, "totalMatches": len(matches)})
            self.fixture(term + "-hesychius-all.json", word)
        lookup_checks = []
        examples = ([(e, False) for e in self.oracle["excludedExamples"] + self.oracle["editorialNormalizationExamples"]]
                    + [(e, True) for e in self.oracle["retainedExamples"] + self.oracle["preservedDiacriticExamples"]])
        for example, available in examples:
            item = example["hesychius"]
            ident, form = item["id"], item["headword"]
            self.check((ident not in self.excluded_ids) == available, "Lookup example disagrees with oracle")
            result = self.request("/api/search?" + urllib.parse.urlencode({"q": form, "limit": 200}))
            self.check(all(not self.excluded_ids.intersection(m["entryIds"]) for m in result["results"]), "Search returned a suppressed Hesychius headword")
            rows = [m for m in result["results"] if ident in m["entryIds"]]
            self.check(bool(rows) == available, "Search inclusion differs from headword policy: " + ident)
            for row in rows:
                self.check(row["source"] == "Hesychius" and row["sources"] == ["Hesychius"] and row["lemmaKey"] == ident, "Retained Hesychius source identity changed")
            entry = self.request("/api/entry?" + urllib.parse.urlencode({"id": ident}))
            self.check(all(entry[name] == by_id[ident][name] for name in ("id", "headword", "key", "text", "source", "reference", "url")), "Raw source entry/provenance changed")
            lookup_checks.append({"entryId": ident, "form": form, "available": available})
        for example in self.oracle["analysisExamples"]:
            term = example["term"]["input"] if isinstance(example["term"], dict) else example["term"]
            word, matches = self.full(term, "all")
            self.check(len(matches) == example["expectedMatchesAfterFiltering"] and word["totalLemmas"] == example["expectedLemmasAfterFiltering"], "Complete result count disagrees with independent baseline oracle: " + term)
            for retained in example["retainedHesychius"]:
                self.check(any(retained["id"] in m["entryIds"] and m["sources"] == ["Hesychius"] for m in matches), "Unique Hesychius source entry was lost: " + retained["id"])
        marked = next(f for f in forms if f["form"].startswith("†") and len(f["form"]) < 24 and not self.excluded_ids.intersection(f["entryIds"]))
        lookup = self.request("/api/search?" + urllib.parse.urlencode({"q": marked["form"], "limit": 200}))
        marked_rows = [m for m in lookup["results"] if marked["entryIds"][0] in m["entryIds"]]
        self.check(bool(marked_rows) and all(m["phonetic"] == "" for m in marked_rows), "Unique marked source entry was lost or silently indexed")
        self.report["hesychius"] = {**expected, "indexedForms": self.meta["hesychiusIndexedForms"], "lookupOnlyForms": self.meta["hesychiusLookupOnlyForms"],
                                   "removedExamples": removed, "lookupChecks": lookup_checks, "markedLookupOnlyId": marked["entryIds"][0],
                                   "oracleSha256": hashlib.sha256(self.oracle_path.read_bytes()).hexdigest(), "policy": self.oracle["policy"]}
        self.report["checks"].append("Global LSJ headword preference agrees with the independent full-corpus oracle; shared Hesychius entries are absent, unique and distinct-diacritic entries remain, metadata partitions available forms, and original source provenance is unchanged")

    def verify_priority_regression(self):
        self.check(self.baseline is not None, "Exact previous runnable release is required for regression comparison")
        old = ReleaseGate(self.baseline, self.report_path, expected_version="1.5.4")
        cases = []
        def without_offsets(value):
            if isinstance(value, dict):
                return {k: without_offsets(v) for k, v in value.items() if k not in {"matchOffsets", "firstMatchOffset"}}
            if isinstance(value, list):
                return [without_offsets(v) for v in value]
            return value
        try:
            old.start()
            for term in TERMS + ("e-qe-ta", "qa-si-re-u", "wa-na-ka", "ko-to-na", "to-ra-ka"):
                for category in SPECIFIC + ("both", "all_supported", "all"):
                    before, original = old.full(term, category)
                    after, current = self.full(term, category)
                    expected = [m for m in original if not self.excluded_ids.intersection(m["entryIds"])]
                    self.check(current == expected, "Release changed more than shared Hesychius rows: " + term + " / " + category)
                    expected_groups = [g for g in before["lemmaGroups"] if not self.excluded_ids.intersection(g["entryIds"])]
                    self.check(without_offsets(after["lemmaGroups"]) == without_offsets(expected_groups), "Remaining lemma/form/Beekes information changed: " + term + " / " + category)
                    self.check(after["tokens"] == before["tokens"] and after["diagram"] == before["diagram"], "Spelling positions/diagram changed")
                    cases.append({"term": term, "category": category, "before": len(original), "after": len(current), "removed": len(original) - len(current), "retainedRowsExactlyEqual": True})
        finally:
            old.stop()
        self.report["priorityRegression"] = {"baselineVersion": "1.5.4", "baselineBinarySha256": hashlib.sha256(self.baseline.read_bytes()).hexdigest(), "cases": cases,
                                             "remainingRawMatchFieldsIdentical": True, "remainingLemmaDataIdenticalExceptRecomputedOffsets": True}
        self.report["checks"].append("Fresh baseline comparison across twelve spellings and all eight POS modes changes only shared Hesychius rows; LSJ/Morpheus and unique Hesychius rows, lemma forms, Beekes references and diagrams are preserved")

    def fixture(self, name, response):
        if self.fixtures:
            write_json(self.fixtures / name, response)

    def run(self):
        started = time.monotonic()
        try:
            self.source_integrity()
            self.start()
            self.verify_standard_eqeta()
            self.verify_new_rule_examples()
            self.verify_category_unions()
            self.verify_aiklon()
            self.verify_lookup()
            self.verify_hesychius()
            self.verify_priority_regression()
            self.report["passed"] = True
        except Exception as error:
            self.report["error"] = self.redact(type(error).__name__ + ": " + str(error))
        finally:
            self.stop()
            self.report["assertions"] = self.assertions
            self.report["apiRequests"] = self.requests
            self.report["elapsedSeconds"] = round(time.monotonic() - started, 3)
            if not self.report["passed"] and self.stderr:
                self.report["serverDiagnostics"] = self.redact("\n".join(self.stderr[-12:]))
            serialized = json.dumps(self.report, ensure_ascii=False)
            for secret in self.secrets:
                if secret in serialized:
                    raise RuntimeError("Refusing to write a report containing private authentication data")
            write_json(self.report_path, self.report)
        return self.report["passed"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True, help="Runnable release executable")
    parser.add_argument("--report", type=Path, required=True, help="JSON report destination")
    parser.add_argument("--fixtures", type=Path, help="Optional directory for selected public API response bodies")
    parser.add_argument("--oracle", type=Path, required=True, help="Independent full-corpus headword audit JSON")
    parser.add_argument("--baseline", type=Path, required=True, help="Runnable exact previous 1.5.4 release")
    args = parser.parse_args()
    gate = ReleaseGate(args.binary.expanduser().resolve(), args.report.expanduser().resolve(), args.fixtures.expanduser().resolve() if args.fixtures else None,
                       args.oracle.expanduser().resolve(), args.baseline.expanduser().resolve())
    passed = gate.run()
    print(("PASS" if passed else "FAIL") + ": " + str(gate.report_path))
    print("Assertions: " + str(gate.assertions) + "; API requests: " + str(gate.requests))
    if not passed:
        print(gate.report.get("error", "Release verification failed"), file=sys.stderr)
    return 0 if passed else 1


if __name__ == "__main__":
    sys.exit(main())
