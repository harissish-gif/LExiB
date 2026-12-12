# LexiB — English Public Edition

**Version 1.6.5-en-public · © 2026 Haralampos V. Harissis**

An offline, rule-based research tool for exploring Greek lexical readings of Linear B spellings. A Go backend serves a local HTML/CSS/JavaScript interface on a loopback address. No account, external API or live language model is required for analysis.

LexiB is the new name of the 1.6.5 English public edition. This release updates the application branding and removes the **Reference documents** card from **Rules & sources**. The analysis rules and dictionary datasets are retained.

Release files: `LexiB-1.6.5-English.exe` (standalone Windows x64 application) and `LexiB-Source-1.6.5-English.zip` (source code, with the top-level folder `LexiB/`).

## Features

- Input Linear B Unicode characters, numerical sign identifiers (e.g. `*37-*53-*11`), or transliteration (e.g. `ti-ri-po`). Analyze multiple words in one input.
- Three stages: sign recognition and transliteration; phonetic hypotheses and per-word diagrams; comparison with Ancient Greek dictionary forms, grouped by lemma.
- The 1.6.5 rules are retained: optional unwritten initial /s/ only before **p, b, pʰ, t, d, tʰ, k, g, kʰ, kʷ, gʷ, kʷʰ**; contextual **j → ∅ after i, j → ι after another vowel**. See [the rule summary](docs/rules.md).
- Orthographic-strength hierarchy, conditional auxiliary vowels, special signs, final consonants, diphthongs, and optional clitic segmentation. Experimental values are labelled and opt-in.
- LSJ, precomputed Morpheus analyses (from Diogenes), and Hesychius; LSJ takes precedence over duplicate Hesychius headwords. Exact form/lemma duplicates are merged; distinct homonyms and alternative morphology are retained.
- Morphological screening separates doubtful Morpheus form–lemma links; it is not a full morphological verifier. The two reviewed ὠργᾷ → ἀργός associations remain excluded.
- Known-position restoration of exactly one missing written sign: `a-?-ta`, `?-mo-ta`, `a-mo-?`. All active candidate signs are tested at the marked position. The result retains every restoration path; multiple gaps and an unknown position are not supported.
- Compatible phonetic-form search, lemma filters, parts of speech, detailed counters, cancellation, full CSV/JSON exports, and SVG diagrams.
- Public edition: no Beekes PDF, derived index, review data, or references in the user interface or exports. Source lexical text, headwords, and Greek glosses retain their original language.

A compatible match is a hypothesis under the implemented rules and finite lexical inventories, not a proven historical reading or a contextual translation. The program does not implement full historical reconstruction or automated semantic analysis of a tablet.

## Quick start (public source)

Install **Go 1.23+** and **Python 3.10+** (Python is needed only for data preparation). No Go modules need to be downloaded. From the repository directory:

```sh
go test ./...
```

Prepare the required public datasets with the included pinned source builders (internet access is required for these steps only; downloads can be substantial):

```sh
python tools/build_lexicon.py --download
python tools/build_lsj_pos.py --download
python tools/build_morpheus_pos.py --download
python tools/build_hesychius.py --download
```

On systems where Python is named `python3`, substitute that command. Builders preserve source notices and write the prepared files to `data/`. The public source archive contains the builders, code, tests and provenance, not prepackaged dictionaries. You can instead use the local data extraction option below. If a pinned upstream resource is unavailable, supply the matching raw files with each builder's `--sources` option; see `--help`.

Run the application locally:

```sh
go run . --data-dir data
```

On Windows, run `build-windows.cmd` (or from Linux/macOS, `sh build.sh` for the Windows x64 target). This builds `dist/LexiB.exe`, which locates the `data/` directory next to the executable or in its parent repository directory. You can also specify `--data-dir` or the existing `LINEARB_DATA_DIR` environment variable. The standalone public release already has its four open dictionary packages embedded and needs neither Python nor Go.

### Reuse data from a verified executable

If you have the exact standalone public release or one of the supported 1.6.5 executables, extract only the four openly licensed dictionary and POS packages:

```sh
python tools/extract_local_data.py path/to/LexiB-1.6.5-English.exe
```

The extraction tool verifies the executable and every extracted data block against the SHA-256 manifest. The same script extracts the dictionary data distributed inside the public release. The proprietary PDF and its indices are never needed.

### Build the standalone Windows public edition

Prepare the four dictionary data files as described above. The source archive includes the same Noto Sans Linear B font as the executable at `web/fonts/NotoSansLinearB-Regular.ttf`, together with its SIL OFL notice in `THIRD_PARTY/NotoSansLinearB-OFL.txt`. The [upstream font project](https://github.com/notofonts/linear-b) is listed for attribution.

```powershell
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -tags bundleddata -buildvcs=false -trimpath -ldflags '-s -w -H windowsgui' -o LexiB-1.6.5-English.exe .
```

The `bundleddata` build embeds only the open dictionary packages. The ordinary build uses local data. The application includes the license notices and source provenance under Rules & sources. The public server does not load or serve Beekes data.

## Architecture

- `engine/` — syllabary, spelling rules, Greek conversion, indexing, morphological review, lemma groups and restoration; Go unit tests.
- `server.go`, `runtime_data*.go` — loopback server and local or embedded data loading.
- `web/` — English interface and offline client, including diagram and export logic.
- `tools/` — pinned open dataset builders, local data extraction, regression checks.
- `docs/` — English rule summary and linguistic regression report.
- `THIRD_PARTY/` — data attribution and separate licenses.

## Baseline verification

The inherited report in `docs/public-verification.json` records verification of the preceding Linear B Workbench English public build. Its ten real-dictionary cases matched the recorded 1.6.5 English counts for primary records, lemma groups, doubtful associations and restoration completions. All four embedded open data blocks were verified against their original SHA-256 hashes, and the three private blocks were confirmed absent. The public endpoints and license page were tested on the corresponding Linux build. That Windows executable was cross-compiled; its GUI was not tested on Windows. The full unit-test run was interrupted by the execution time limit, so no complete unit-suite pass was claimed. These are baseline results, not a new verification claim for the renamed release. This is experimental research software, not an authoritative translation service.

## LexiB release verification

The renamed release was built for Windows x64 with Go 1.23.2. All 35 files in `engine/` are byte-identical to the supplied public source archive, and all four embedded dictionary packages retain their original SHA-256 hashes. The Beekes PDF, derived index and review-data blocks are absent from this executable.

Checks against the corresponding Linux build confirmed that the dictionaries load, the LexiB title and license page are served, the **Reference documents** card is absent, the bundled Linear B font is served correctly, and the private Beekes endpoints return 404. The `pa-ta`, `a-ko-ro` and `o-ka` analyses reproduce the baseline record and lemma counts. JavaScript syntax and the data-extraction utility were also checked. See `docs/lexib-verification.json` for the results and `docs/public-release-sha256.txt` for the Windows executable's digest. The Windows file format and GUI subsystem were verified; native execution on Windows and a new full unit-test run were not performed.

## License and publication

The pre-existing MIT license for the original application code is retained in `LICENSE`. Dictionary contents, morphology data, fonts, and reference documents are separate works with their own rights and notices. See [THIRD_PARTY/README.md](THIRD_PARTY/README.md) for LSJ (CC BY-SA 4.0), Morpheus/precomputed data (CC BY-SA 3.0 US and applicable source notices), and Hesychius (CC BY-SA 4.0). The complete Brill 2010 Beekes PDF, its derived index and review records are **not included in this repository**. Permission to distribute those private materials is not established by the code license. The standalone public executable is designed for redistribution together with the original code, attribution, licenses, and data preparation/extraction instructions. Review the upstream notices before publication. Do not publish the older private executable or private data without applicable permissions. The `.gitignore` excludes local dictionary files and private documents; review the files before every public commit. The project is not endorsed by the named dictionaries or institutions.
