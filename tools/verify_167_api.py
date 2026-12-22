#!/usr/bin/env python3
"""Verify LexiB 1.6.7 against the final supplied Word and real public data.

Run with a host-runnable bundled build; this does not execute the Windows EXE.
Maintained 1.6.6 checks are reused without editing historical verifiers. New
fixtures are existing dictionary records, not invented attestations or preferred
Linear B interpretations. Session URLs, cookies and tokens stay in memory.
"""

import argparse
import hashlib
from pathlib import Path
import sys

from verify_166_api import Public166Gate, CASES
from verify_release_api import ReleaseGate, key, stable_statistics


VERSION = "1.6.7-en-public"
SOURCE_NAME = "LexiB_Complete 1.6.6(2).docx"
SOURCE_SHA256 = "ee336d88c72ca2a394781db18d4b5dca0683ce07ae9526dc4b44b6e508064c47"
CONSONANT_GREEK = {
    "K": ["κ", "γ", "χ", "κκ"],
    "T": ["τ", "θ", "ττ"],
    "M": ["μ", "μμ"],
    "N": ["ν", "νν", "γ"],
    "P": ["π", "φ", "β", "ππ"],
    "R": ["ρ", "λ", "λλ", "ρρ"],
    "S": ["σ", "σσ"],
}
VOWEL_GREEK = {
    "A": ["α", "η", "αι"], "E": ["ε", "η", "ει"],
    "I": ["ι", "ῑ"], "O": ["ω", "ο", "οι", "ου"], "U": ["υ"],
}
# All eight are observed in the immutable public dictionary packages. These
# spelling probes establish rule compatibility only, not a tablet translation.
GEMINATES = (
    ("ko-ko", "κόκκος", "κόκκος", "κκ"),
    ("a-ta", "ἄττα", "ἄττα", "ττ"),
    ("a-mo", "ἄμμος", "ἄμμος", "μμ"),
    ("e-ne-a", "ἐννέα", "ἐννέα", "νν"),
    ("i-po", "ἵππος", "ἵππος", "ππ"),
    ("a-ro", "ἄλλος", "ἄλλος", "λλ"),
    ("pu-ro", "πυρρός", "πυρρός", "ρρ"),
    ("o-sa", "ὄσσα", "ὄσσα", "σσ"),
)
FIXTURE_TERMS = ("pa-ta", "ko-ro", "a-na-ka", "i-ja", "a-ja", "a-ko-ro",
                 "o", "qo", "po", "po-i", "o-do", "o-i-do")
BASELINE_CASES = tuple(dict.fromkeys(CASES + ("po", "po-i", "o", "o-do", "o-i-do",
                       "ko-ro", "a-ko", "a-ke-ro") + tuple(x[0] for x in GEMINATES)))


class Public167Gate(Public166Gate):
    def __init__(self, *args, spec=None, **kwargs):
        # Public166Gate's constructor pins its own historical version. Reuse
        # its methods while explicitly initializing the shared transport here.
        ReleaseGate.__init__(self, *args, expected_version=VERSION, **kwargs)
        self.spec = spec
        self.report.update(application="LexiB", nativeWindowsExecution=False,
                           scope="Host-runnable bundled Go build, real public dictionaries, HTTP API and served assets")

    def source_integrity(self):
        super().source_integrity()
        self.report["sourceDocument"] = {"name": SOURCE_NAME, "sha256": SOURCE_SHA256,
                                         "localBytesVerified": False}
        if self.spec is not None:
            self.check(hashlib.sha256(self.spec.read_bytes()).hexdigest() == SOURCE_SHA256,
                       "The supplied Word is not the final authoritative attachment")
            self.report["sourceDocument"]["localBytesVerified"] = True

    def verify_public_surface(self):
        super().verify_public_surface()
        self.check(self.meta.get("ruleSourceSHA256") == SOURCE_SHA256,
                   "API metadata identifies another revision of the Word")
        self.check(SOURCE_NAME in self.meta.get("ruleSource", ""),
                   "API metadata does not identify the final (2) attachment")
        self.report["sourceDocument"]["apiMetadataVerified"] = True

    @staticmethod
    def row_summary(row):
        return {field: row.get(field) for field in
                ("form", "lemma", "lemmaKey", "phonetic", "sources", "entryIds", "analysis", "partsOfSpeech")}

    def require_form(self, term, form, lemma=None):
        word, rows = self.full(term, "all")
        found = [row for row in rows if row["form"] == form and (lemma is None or row["lemma"] == lemma)]
        self.check(bool(found), "Expected real dictionary form absent: " + term + " / " + form)
        return word, found

    def verify_rules(self):
        # Inherited a/e, final Y, special au, explicit vowel sequences, public
        # lemma grouping and known final-stop checks remain valid in 1.6.7.
        super().verify_rules()
        for term in FIXTURE_TERMS:
            word, _ = self.full(term, "all")
            self.fixture(term + ".json", word)

        self.verify_correspondence_diagrams()
        self.verify_word_final_omega_i()
        self.verify_geminates_and_nasal_gamma()

    def verify_correspondence_diagrams(self):
        terms = ("pa-ta", "pe-ma", "a-ko-ro", "a-na-ka", "o-sa", "i-po", "nu", "qo", "ko-ro", "i-ja", "a-ja")
        seen_c, seen_v = set(), set()
        for term in terms:
            word, _ = self.full(term, "all")
            groups = word["diagram"]["groups"]
            last_group = groups[-1]
            for position, slot in enumerate(word["diagram"]["slots"]):
                label, kind = slot["label"], slot["kind"]
                if kind == "consonant" and label in CONSONANT_GREEK:
                    self.check(slot.get("greek") == CONSONANT_GREEK[label],
                               "Diagram Greek consonant row differs from the final Word: " + term + "/" + label)
                    self.check(not (set(slot["values"]) & set(slot["greek"])),
                               "Greek graphemes were mixed into phonetic values")
                    seen_c.add(label)
                if kind == "vowel" and label in VOWEL_GREEK:
                    final_o = label == "O" and last_group["start"] <= position <= last_group["end"]
                    expected = VOWEL_GREEK[label] + (["ωι"] if final_o else [])
                    self.check(slot.get("greek") == expected,
                               "Diagram Greek vowel row or finality differs: " + term + "/" + label)
                    if label == "O":
                        self.check(slot["values"] == ["o", "ō", "oi", "ou"],
                                   "Greek omega-i outcome altered the supplied phonetic column")
                    if final_o:
                        self.check("Y = ∅" in slot.get("note", "") and "ῳ" in slot.get("note", ""),
                                   "Final omega-i diagram hides its condition or subscript spelling")
                    seen_v.add(label)
                if kind == "consonant" and label == "Q":
                    self.check(slot.get("greek") == ["κ", "γ", "χ", "τ", "δ", "θ", "π", "β", "φ"],
                               "Conditional q reflex row changed")
        self.check(seen_c == set(CONSONANT_GREEK) and seen_v == set(VOWEL_GREEK),
                   "Diagram checks did not cover every revised consonant/vowel row")

        signs = {sign["label"]: sign for sign in self.request("/api/signs")}
        for label, greek in CONSONANT_GREEK.items():
            sign = signs[label.lower() + "a"]
            self.check(all(value in sign["note"] for value in greek),
                       "Syllabary note omits a listed Greek correspondence: " + sign["label"])
        self.check("ωι" in signs["o"]["note"] and "word end" in signs["o"]["note"],
                   "Syllabary omega-i condition missing")
        # A clipped diagram is not a full word ending. Do not use analyze(),
        # whose normal contract requires complete dictionary analysis.
        long_word = self.request("/api/analyze", {"input": "-".join(["ko"] * 25),
                                 "options": {"partOfSpeech": "all", "clitics": False}})["words"][0]
        self.check(long_word["diagram"]["status"] == "blocked", "Overlong word must remain blocked")
        self.check(not any("ωι" in slot.get("greek", []) for slot in long_word["diagram"]["slots"]),
                   "Clipped diagram falsely marked an internal O as final")
        self.report["checks"].append("Every revised diagram Greek row, all vowel rows, matching syllabary notes, q width case, and clipped-word finality checked; original phonetic O values retained")

    def verify_word_final_omega_i(self):
        examples = []
        for term, form, lemma in (("po", "φῷ", "φῷ"), ("po", "σφῶι", "σύ"),
                                  ("po", "σφῷ", "σύ"), ("o", "ᾧ", "ὅς"),
                                  ("o-do", "ὁδῶι", "ὁδός"), ("o-do", "ὁδῷ", "ὁδός")):
            _, rows = self.require_form(term, form, lemma)
            for row in rows:
                self.check(row["phonetic"].endswith("ōi"), "Final omega-i probe has unexpected phonemes")
                self.check(any("Y = ∅" in r["detail"] for r in row["rules"]),
                           "Final omega-i match lacks its conditional rule trace")
            examples.append({"input": term, "matches": [self.row_summary(row) for row in rows]})

        for implicit, explicit, forms in (("po", "po-i", ("σφῷν", "σφωίν", "σφῶιν")),
                                           ("o-do", "o-i-do", ("ᾠδός", "ὠιδός"))):
            _, absent = self.full(implicit, "all")
            self.check(not ({row["form"] for row in absent} & set(forms)),
                       "Nonfinal omega-i was accepted without explicit i: " + implicit)
            for form in forms:
                _, found = self.require_form(explicit, form)
                examples.append({"input": explicit, "implicitRejected": implicit,
                                 "matches": [self.row_summary(row) for row in found]})
        # Short oi and ou continue to work inside a word.
        self.require_form("ko-to-na", "κτοίνα", "κτοίνα")
        self.require_form("o-do", "οὐδός", "οὐδός")
        _, rows = self.full("a", "all")
        self.check(not any("ō" in row["phonetic"] for row in rows),
                   "The omega addition introduced an a/omega equivalence")
        self.report["omegaIExamples"] = examples
        self.report["checks"].append("Real final ωι/ῳ variants retained; σφῷν and ᾠδός require explicit i in the chosen spellings; internal short oi/ou and distinct a/o remain intact")

    def verify_geminates_and_nasal_gamma(self):
        examples = []
        for term, form, lemma, doubled in GEMINATES:
            _, rows = self.require_form(term, form, lemma)
            self.check(any(any("geminate" in rule["detail"].lower() for rule in row["rules"]) for row in rows),
                       "Listed geminate did not use a spelling rule: " + term + " / " + form)
            examples.append({"input": term, "correspondence": doubled,
                             "matches": [self.row_summary(row) for row in rows]})
        nasal = []
        for term, form, lemma, expected in (("a-ko", "ἄγκος", "ἄγκος", "ankos"),
                                           ("a-ko", "ἄγχω", "ἄγχω", "ankʰō"),
                                           ("a-ke-ro", "ἄγγελος", "ἄγγελος", "angelos")):
            _, rows = self.require_form(term, form, lemma)
            self.check(all(row["phonetic"] == expected for row in rows),
                       "Contextual nasal gamma phonemes changed: " + form)
            nasal.append({"input": term, "matches": [self.row_summary(row) for row in rows]})
        self.require_form("ka", "γᾶ", "γῆ")
        _, rows = self.full("na", "all")
        self.check(not any(row["form"] in {"γᾶ", "γα", "γῆ"} for row in rows),
                   "N series acquired an unrestricted Greek gamma substitution")
        self.report["geminateExamples"] = examples
        self.report["nasalGammaExamples"] = nasal
        self.report["checks"].append("Eight explicitly listed doubled Greek spellings verified in actual lemma/form rows; nasal γ before velars retained without unrestricted ν=γ")

    def verify_recovery(self):
        super().verify_recovery()
        word = self.request("/api/analyze?full=1", {"input": "a-?", "options": {
                            "partOfSpeech": "all", "limit": 500, "clitics": False}})["words"][0]
        recovery = word["recovery"]
        self.check(recovery["status"] == "complete", "Final-position restoration did not finish")
        self.check(recovery["coverage"]["activeSignCount"] == 73 and len(recovery["completions"]) == 73,
                   "Final-position standard sign coverage changed")
        chosen = None
        for completion in recovery["completions"]:
            self.check(completion["insertionPositions"] == [2], "Final-position restoration moved its gap")
            if completion["transliteration"] == "a-ko":
                chosen = completion
            for slot in completion["diagram"]["slots"]:
                if slot["kind"] == "vowel" and slot["label"] == "O":
                    self.check("ωι" in slot.get("greek", []) and "Y = ∅" in slot.get("note", ""),
                               "Restored final o-quality sign lost the new condition")
        self.check(chosen is not None, "Missing a-ko restoration completion")
        normal, _ = self.full("a-ko", "all")
        self.check(chosen["diagram"] == normal["diagram"], "Recovery used different final Greek diagram rules")
        self.check(chosen["totalMatches"] == normal["totalMatches"] and chosen["totalLemmas"] == normal["totalLemmas"],
                   "Recovery final completion differs from ordinary analysis")
        self.check(stable_statistics(chosen) == stable_statistics(normal),
                   "Recovery completion counters differ from ordinary analysis")
        self.fixture("recovery-completion-a-ko.json", chosen)
        self.report["finalPositionRecovery"] = {"input": "a-?", "coverage": recovery["coverage"],
                                               "selectedCompletion": chosen["transliteration"],
                                               "matches": word["totalMatches"], "statistics": recovery["statistics"]}
        self.report["checks"].append("Another 73 completions checked with the gap at the word end; selected a-ko completion agrees with ordinary lookup and the final-only diagram")

    def compare_baseline(self):
        if self.baseline is None:
            return
        old = ReleaseGate(self.baseline, self.report_path, expected_version="1.6.6-en-public")
        cases = []
        try:
            old.start()
            for term in BASELINE_CASES:
                before, previous = old.full(term, "all")
                after, current = self.full(term, "all")
                original, now = {key(row): row for row in previous}, {key(row): row for row in current}
                self.check(now.keys() <= original.keys(), "Unexpected new lexical association: " + term)
                for identity, match in now.items():
                    self.check(self.row_summary(match) == self.row_summary(original[identity]),
                               "Retained lexical identity, morphology, phonetics or attribution changed: " + term)
                removed = [original[identity] for identity in sorted(original.keys() - now.keys())]
                self.check(all("ōi" in row["phonetic"][:-1] or "ōī" in row["phonetic"][:-1] for row in removed),
                           "A removal was not explained by the final-only omega-i restriction: " + term)
                cases.append({"input": term, "beforeMatches": len(previous), "afterMatches": len(current),
                              "beforeLemmas": before["totalLemmas"], "afterLemmas": after["totalLemmas"],
                              "removed": [self.row_summary(row) for row in removed],
                              "retainedLexicalFieldsUnchanged": True})
        finally:
            old.stop()
        self.report["baselineComparison"] = {"version": "1.6.6-en-public", "cases": cases,
                                             "binarySha256": hashlib.sha256(self.baseline.read_bytes()).hexdigest(),
                                             "apiRequests": old.requests}
        self.report["checks"].append("Fresh 1.6.6 comparison: retained lexical identities, Greek forms, morphology, phonetics, attribution and POS unchanged; every removal has nonfinal omega-i")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--baseline", type=Path)
    parser.add_argument("--fixtures", type=Path)
    parser.add_argument("--specification", "--spec", dest="spec", type=Path,
                        help="Optional final Word for independent local-byte verification")
    args = parser.parse_args()
    gate = Public167Gate(args.binary.resolve(), args.report.resolve(),
                         fixtures=args.fixtures.resolve() if args.fixtures else None,
                         baseline=args.baseline.resolve() if args.baseline else None,
                         spec=args.spec.resolve() if args.spec else None)
    passed = gate.run()
    print(("PASS" if passed else "FAIL") + ": " + str(gate.report_path), flush=True)
    print("Assertions: " + str(gate.assertions) + "; API requests: " + str(gate.requests), flush=True)
    if not passed:
        print(gate.report.get("error", "Verification failed"), file=sys.stderr)
    return 0 if passed else 1


if __name__ == "__main__":
    sys.exit(main())
