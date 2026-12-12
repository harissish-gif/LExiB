#!/usr/bin/env python3
"""Verify the public 1.6.6 release against real, unchanged dictionary data.

Run with a host-runnable bundled build (the Windows EXE is cross-checked
separately). The inherited 1.5.x gate supplies transport and grouping checks;
its superseded linguistic expectations are deliberately not invoked.
No session URL or authentication token is written to the report or fixtures.
"""

import argparse
import hashlib
import json
from pathlib import Path
import sys
import time
import urllib.error
import urllib.request

from verify_release_api import ReleaseGate, key, stable_statistics, write_json


VERSION = "1.6.6-en-public"
CASES = ("pa-ta", "pe-ma", "wa-tu", "o-ka", "a-ko-ro", "i-je-ro",
         "a-ja", "e-qe-ta", "e-ke-qe", "ti-ri-po")
FINAL_Y = {"∅", "r", "n", "s", "ns", "ks", "ps", "kʷs"}


class Public166Gate(ReleaseGate):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, expected_version=VERSION, **kwargs)
        self.report["application"] = "LexiB"
        self.report["nativeWindowsExecution"] = False
        self.report["scope"] = "Host-runnable bundled Go build, real dictionaries, HTTP API and served assets"

    def resource(self, route):
        try:
            request = urllib.request.Request(self.origin + route, headers={"Origin": self.origin})
            with self.opener.open(request, timeout=30) as response:
                return response.status, response.read()
        except urllib.error.HTTPError as error:
            return error.code, error.read()

    def verify_public_surface(self):
        assets = {}
        for route in ("/", "/app.js", "/licenses/index.html", "/fonts/NotoSansLinearB-Regular.ttf"):
            status, body = self.resource(route)
            self.check(status == 200 and bool(body), "Missing public asset: " + route)
            assets[route] = {"status": status, "bytes": len(body), "sha256": hashlib.sha256(body).hexdigest()}
            if route in ("/", "/app.js"):
                text = body.decode("utf-8")
                self.check("Reference documents" not in text, "Removed reference-documents card returned")
                self.check("Beekes" not in text, "Private dictionary UI returned")
            if route == "/":
                self.check("LexiB" in text and "© 2026 Haralampos V. Harissis" in text,
                           "Brand or copyright missing")
        self.check(assets["/fonts/NotoSansLinearB-Regular.ttf"]["sha256"] ==
                   "c69e7a80ad643b7f05fea03bf4102a659489b045533f6ac5539c3600c98fdb06",
                   "Bundled Linear B font changed")
        private_routes = ("/api/beekes/pdf", "/api/beekes/entry?id=example", "/reference/beekes-source.pdf")
        for route in private_routes:
            status, _ = self.resource(route)
            self.check(status == 404, "Private route is available: " + route)
        self.report["servedAssets"] = assets
        self.report["privateRoutesUnavailable"] = True
        self.report["checks"].append("English LexiB surface, copyright, font and licenses served; removed/private UI and routes absent")

    def verify_rules(self):
        cases = []
        for term in CASES + ("a", "e", "pa", "pe", "au", "a-u", "e-u", "o", "to-ra", "to-ra-ka"):
            word, matches = self.full(term, "all")
            y_slots = [slot for slot in word["diagram"]["slots"] if slot["label"] == "Y"]
            self.check(len(y_slots) == 1 and set(y_slots[0]["values"]) == FINAL_Y,
                       "Diagram has wrong terminal inventory: " + term)
            for slot in word["diagram"]["slots"]:
                if slot["label"] == "A":
                    self.check("ai" in slot["values"] and "au" not in slot["values"], "Wrong A alternatives")
                if slot["label"] == "E":
                    self.check("ei" in slot["values"] and "eu" not in slot["values"], "Wrong E alternatives")
                if slot["label"] == "O":
                    self.check("ou" in slot["values"], "Allowed O/ou alternative lost")
            self.check(len({g["id"] for g in word["lemmaGroups"]}) == word["totalLemmas"],
                       "Duplicate lemma identity: " + term)
            self.check(all(not g.get("etymology", {}).get("candidates") for g in word["lemmaGroups"]),
                       "Private dictionary records loaded")
            cases.append({"input": term, "matches": len(matches), "lemmas": word["totalLemmas"],
                          "doubtful": len(word.get("doubtfulMatches", [])), "statistics": word["statistics"]})
            if term in ("pa-ta", "a-ko-ro", "o-ka", "e"):
                self.fixture(term + ".json", word)
        for term in ("a", "e", "pa", "pe", "pa-ta", "a-ko-ro"):
            _, matches = self.full(term, "all")
            for match in matches:
                normalized = match["phonetic"].translate(str.maketrans("āēīōū", "aeiou"))
                self.check("au" not in normalized and "eu" not in normalized,
                           "Forbidden single-sign au/eu leaked into result: " + term + " / " + match["form"])
        for term, expected in (("au", "au"), ("a-u", "au"), ("e-u", "eu"), ("o", "ou")):
            _, matches = self.full(term, "all")
            self.check(any(m["phonetic"] == expected for m in matches),
                       "Allowed special/explicit diphthong has no real dictionary match: " + term)
        for term in ("to-ra", "to-ra-ka"):
            _, matches = self.full(term, "all")
            self.check(any(m["form"] == "θώραξ" for m in matches), "Preserved final-stop spelling lost: " + term)
        self.report["cases"] = cases
        self.report["checks"].append("Revised a/e and atomic terminal Y agree in actual lexical matches and every per-term diagram; dedicated au, explicit a-u/e-u and o/ou retained")

    def verify_preserved_behaviour(self):
        word, matches = self.full("a-ko-ro", "all")
        self.check({"αἶκλον", "ἄικλον"} <= {m["form"] for m in matches}, "Aiklon regression")
        self.check(not any("hesychius:alpha:823" in m["entryIds"] for m in matches),
                   "LSJ/Hesychius duplicate priority regressed")
        word, matches = self.full("o-ka", "all")
        self.check(not any(m["form"] == "ὠργᾷ" and m["lemma"] == "ἀργός" for m in matches),
                   "Excluded Morpheus association returned")
        self.check(any(m["form"] == "ὤργα" and m["lemma"] == "ὀργάω" for m in matches),
                   "Valid verb association lost")
        self.check(any(m["form"] in {"ὦλκα", "ὦλκας"} and m["lemma"] == "αὖλαξ" for m in matches),
                   "Legitimate cross-vowel form/lemma relationship lost")
        homonyms = [g for g in word["lemmaGroups"] if g["lemma"] == "ὀρχάς"]
        self.check(len(homonyms) == 2 and len({g["lemmaKey"] for g in homonyms}) == 2,
                   "Distinct homonyms merged or duplicate third group introduced")
        for term in ("pa-ta", "a-ko-ro", "o-ka"):
            complete, matches = self.full(term, "all")
            page = self.analyze(term, "all", limit=20)
            self.check(page["matches"] == matches[:20] and page["lemmaGroups"] == complete["lemmaGroups"],
                       "Pagination altered complete lemma grouping")
            self.check(stable_statistics(page) == stable_statistics(complete), "Display limit altered work counts")
        subsets = {}
        for mode in ("nominal", "verb", "both", "adverb", "conjunction", "preposition", "all_supported", "all"):
            _, rows = self.full("a-ko-ro", mode)
            subsets[mode] = {key(m) for m in rows}
        self.check(subsets["both"] == subsets["nominal"] | subsets["verb"], "Nominal/verb union differs")
        self.check(subsets["all_supported"] == set().union(*(subsets[m] for m in
                   ("nominal", "verb", "adverb", "conjunction", "preposition"))), "Supported POS union differs")
        self.check(subsets["all_supported"] <= subsets["all"], "Unfiltered results omit supported POS")
        for term, mode, form in (("nu", "adverb", "νῦν"), ("ka", "conjunction", "καί"),
                                 ("e", "preposition", "ἐν"), ("po-ro", "preposition", "πρός")):
            _, matches = self.full(term, mode)
            self.check(any(m["form"] == form for m in matches), "Known POS regression: " + form)
        clitic = self.request("/api/analyze", {"input": "e-ke-qe", "options": {"partOfSpeech": "all", "clitics": True, "limit": 500}})["words"][0]
        unsplit, _ = self.full("e-ke-qe", "all")
        self.check(len(clitic.get("segments", [])) == 2, "Clitic option no longer yields separate segments")
        self.check(stable_statistics(clitic) == stable_statistics(unsplit), "Clitic work leaked into main counters")
        self.report["posCounts"] = {mode: len(rows) for mode, rows in subsets.items()}
        self.report["checks"].append("Aiklon, lexical corrections, real homonyms, LSJ priority, lemma grouping, pagination, all POS modes and clitic counters preserved")

    def verify_recovery(self):
        response = self.request("/api/analyze?full=1", {"input": "a-?-ta", "options": {"partOfSpeech": "all", "limit": 500, "clitics": False}})
        word = response["words"][0]
        recovery = word["recovery"]
        self.check(recovery["status"] == "complete", "Missing-sign restoration did not finish")
        self.check(recovery["coverage"]["activeSignCount"] == 73 and len(recovery["completions"]) == 73,
                   "Standard known-position sign coverage changed")
        self.check(len(word["matches"]) == word["totalMatches"], "Complete recovery export omitted matches")
        self.check(len({key(m) for m in word["matches"]}) == len(word["matches"]), "Recovery duplicate rows")
        for completion in recovery["completions"]:
            self.check(completion["insertionPositions"] == [2], "Recovery moved the known gap")
            y = [s for s in completion["diagram"]["slots"] if s["label"] == "Y"]
            self.check(len(y) == 1 and set(y[0]["values"]) == FINAL_Y, "Recovery diagram missed revised Y")
        page = self.request("/api/analyze", {"input": "a-?-ta", "options": {"partOfSpeech": "all", "limit": 20, "offset": 20, "clitics": False}})["words"][0]
        self.check(page["matches"] == word["matches"][20:40] and page["lemmaGroups"] == word["lemmaGroups"],
                   "Recovery cached pagination changed complete groups or row order")
        self.report["recovery"] = {"input": "a-?-ta", "matches": word["totalMatches"], "lemmas": word["totalLemmas"],
                                   "coverage": recovery["coverage"], "statistics": recovery["statistics"]}
        self.report["checks"].append("All 73 standard signs tested at the marked position; complete recovery export, deduplication, diagrams and cached pagination checked")

    def compare_baseline(self):
        if self.baseline is None:
            return
        old = ReleaseGate(self.baseline, self.report_path, expected_version="1.6.5-en-public")
        cases = []
        try:
            old.start()
            for term in CASES:
                before, previous = old.full(term, "all")
                after, current = self.full(term, "all")
                original = {key(m): m for m in previous}
                now = {key(m): m for m in current}
                # The old matcher already accepted the new Y stops, too broadly.
                # The 1.6.6 specification removes alternatives and makes Y exact.
                self.check(now.keys() <= original.keys(), "Unexpected new lexical association: " + term)
                for identity, match in now.items():
                    for field in ("form", "lemma", "lemmaKey", "phonetic", "sources", "entryIds", "analysis", "partsOfSpeech"):
                        self.check(match.get(field) == original[identity].get(field), "Unrelated lexical field changed: " + term + "/" + field)
                cases.append({"input": term, "beforeMatches": len(previous), "afterMatches": len(current),
                              "beforeLemmas": before["totalLemmas"], "afterLemmas": after["totalLemmas"],
                              "removed": [{"form": k[0], "lemmaKey": k[1], "phonetic": original[k]["phonetic"]}
                                          for k in sorted(original.keys() - now.keys())],
                              "retainedLexicalFieldsUnchanged": True})
        finally:
            old.stop()
        self.report["baselineComparison"] = {"version": "1.6.5-en-public", "cases": cases}
        self.report["checks"].append("Ten analyses compared to the exact restored 1.6.5 source: retained lexical identities, Greek forms, morphology, attribution and POS unchanged")

    def run(self):
        started = time.monotonic()
        try:
            self.source_integrity()
            self.start()
            self.verify_public_surface()
            self.verify_rules()
            self.verify_preserved_behaviour()
            self.verify_recovery()
            self.compare_baseline()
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
            if any(secret in serialized for secret in self.secrets):
                raise RuntimeError("Refusing to write private authentication data")
            write_json(self.report_path, self.report)
        return self.report["passed"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--baseline", type=Path)
    parser.add_argument("--fixtures", type=Path)
    args = parser.parse_args()
    gate = Public166Gate(args.binary.resolve(), args.report.resolve(),
                         fixtures=args.fixtures.resolve() if args.fixtures else None,
                         baseline=args.baseline.resolve() if args.baseline else None)
    passed = gate.run()
    print(("PASS" if passed else "FAIL") + ": " + str(gate.report_path), flush=True)
    print("Assertions: " + str(gate.assertions) + "; API requests: " + str(gate.requests), flush=True)
    if not passed:
        print(gate.report.get("error", "Verification failed"), file=sys.stderr)
    return 0 if passed else 1


if __name__ == "__main__":
    sys.exit(main())
