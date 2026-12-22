# LexiB — English Public Edition

**Version 1.6.7-en-public · © 2026 Haralampos V. Harissis**

An offline, rule-based research tool for exploring Greek lexical readings of Linear B spellings. A Go backend serves a local HTML/CSS/JavaScript interface on a loopback address. No account, external API or live language model is required for analysis.

This release applies the complete revised **LexiB_Complete 1.6.6(2).docx** to the 1.6.6 English public edition, including highlighted and unhighlighted additions. It restricts implicit Greek **ωι / ῳ** to the end of the word and makes the listed Greek double consonants and contextual nasal γ visible in diagrams and rule help. The earlier **ου** correspondence remains available. LexiB retains its public dictionary datasets and three-step workflow. See [the changes and source provenance](docs/release-1.6.7.md).

Release files: `LexiB-1.6.7-English.exe` (standalone Windows x64 application), `LexiB-Windows-1.6.7.zip` (the same application with notices and instructions), and `LexiB-Source-1.6.7-English.zip` (source code, with the top-level folder `LexiB/`).

## Features

- Input Linear B Unicode characters, numerical sign identifiers (e.g. `*37-*53-*11`), or transliteration (e.g. `ti-ri-po`). Analyze multiple words in one input.
- Three stages: sign recognition and transliteration; phonetic hypotheses and per-word diagrams; comparison with Ancient Greek dictionary forms, grouped by lemma.
- The revised source table is reflected in lexical comparison, sign displays, diagrams and counters. Diagrams show phonetic values and their Greek correspondences separately. Explicit spellings include **κκ, ττ, μμ, νν, ππ, λλ, ρρ, σσ**, with nasal **γ** recognized in its velar context. Greek **ωι / ῳ** from one o-quality sign is restricted to the complete word ending; medial ωι requires explicit notation of i, including a licensed contextual j → ι reading. The terminal Y alternatives are **∅, r, n, s, ns, ks, ps, kʷs**; each final cluster is one alternative. The written-final-stop rule separately retains its auxiliary-vowel condition. See [the rule summary](docs/rules.md).
- The existing initial/glide rules are retained: optional unwritten /s/ only before **p, b, pʰ, t, d, tʰ, k, g, kʰ, kʷ, gʷ, kʷʰ**; contextual **j → ∅ after i, j → ι after another vowel**.
- Orthographic-strength hierarchy, conditional auxiliary vowels, special signs, final consonants, diphthongs, and optional clitic segmentation. Experimental values are labelled and opt-in.
- LSJ, precomputed Morpheus analyses (from Diogenes), and Hesychius; LSJ takes precedence over duplicate Hesychius headwords. Exact form/lemma duplicates are merged; distinct homonyms and alternative morphology are retained.
- Morphological screening separates doubtful Morpheus form–lemma links; it is not a full morphological verifier.
- Known-position restoration of exactly one missing written sign: `a-?-ta`, `?-mo-ta`, `a-mo-?`. All active candidate signs are tested at the marked position. The result retains every restoration path; multiple gaps and an unknown position are not supported.
- Compatible phonetic-form search, lemma filters, parts of speech, detailed counters, cancellation, full CSV/JSON exports, and SVG diagrams.
- Source lexical text, headwords, and Greek glosses retain their original language.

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

If you have a verified standalone public executable registered in the manifest (including 1.6.7, 1.6.6 and supported 1.6.5 builds), extract only the four openly licensed dictionary and POS packages:

```sh
python tools/extract_local_data.py path/to/LexiB-1.6.7-English.exe
```

The extraction tool verifies the executable and every extracted data block against the SHA-256 manifest. The exact 1.6.7 executable is registered in `tools/local_data_manifest.json`; recognized 1.6.6 and 1.6.5 executables provide the same four dictionary packages. The proprietary PDF and its indices are never needed.

### Build the standalone Windows public edition

Prepare the four dictionary data files as described above. The source archive includes the same Noto Sans Linear B font as the executable at `web/fonts/NotoSansLinearB-Regular.ttf`, together with its SIL OFL notice in `THIRD_PARTY/NotoSansLinearB-OFL.txt`. The [upstream font project](https://github.com/notofonts/linear-b) is listed for attribution.

```powershell
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -tags bundleddata -buildvcs=false -trimpath -ldflags '-s -w -H windowsgui' -o LexiB-1.6.7-English.exe .
```

The `bundleddata` build embeds only the open dictionary packages. The ordinary build uses local data. The application includes the license notices and source provenance under Rules & sources. The public server does not load or serve Beekes data.

## Architecture

- `engine/` — syllabary, spelling rules, Greek conversion, indexing, morphological review, lemma groups and restoration; Go unit tests.
- `server.go`, `runtime_data*.go` — loopback server and local or embedded data loading.
- `web/` — English interface and offline client, including diagram and export logic.
- `tools/` — pinned open dataset builders, local data extraction, regression checks.
- `docs/` — English rule summary and linguistic regression report.
- `THIRD_PARTY/` — data attribution and separate licenses.

## Historical baseline verification — 1.6.5

The inherited reports in `docs/public-verification.json`, `docs/lexib-verification.json` and `docs/linguistic-regression.json` describe earlier 1.6.5 builds. They are retained as historical evidence and must not be presented as 1.6.6 test results. The 1.6.6 rule changes can alter candidate counts, matches and restoration results; old screenshot totals and old lexical counts are not acceptance targets for the revised inventory.

The earlier public build's ten real-dictionary cases matched its recorded baseline counts. The renamed LexiB 1.6.5 build also verified dictionary loading, branding, license and font endpoints, the removed Reference documents card, and the pa-ta, a-ko-ro and o-ka baseline counts. Those builds were cross-compiled and were not natively executed on Windows. Their full unit-suite pass was not claimed. The reports in this historical section concern 1.6.6. Current verification is tied to the 1.6.7 executable and source revision in [the new release notes](docs/release-1.6.7.md).

This is experimental research software, not an authoritative translation service. A compatible result establishes compatibility with the implemented model, not its historical correctness.

## Repository layout

Place the contents inside the source archive's `LexiB/` folder at the repository root, preserving subdirectories and dotfiles. `go.mod` belongs at the root, application engine files in `engine/`, browser assets in `web/`, and CI in `.github/workflows/`. Do not flatten these directories when uploading. The recovered public 1.6.5 repository required this layout repair before the 1.6.6 changes; the [release notes](docs/release-1.6.6.md) record its origin.

## Historical verification of 1.6.6

The new Windows x64 GUI executable was cross-compiled with Go 1.23.2. All four public dictionary packages remain byte-identical to 1.6.5, and extraction from the new EXE was checked against the manifest. Native Windows execution was not available; runtime checks used the corresponding Linux build.

The full `go test ./...` run passed, recording 657 passing test/subtest events (88 top-level passes), with no failures. One optional test that requires the private Beekes corpus was skipped because that corpus is excluded. `go vet ./...` and JavaScript syntax checks passed. The retrieval optimization was compared with the frozen previous normalizer, including the 4,096-key cap and the maximum supported all-glide input.

The real-dictionary API gate passed 30,667 assertions over 90 requests. It covers the revised vowels and terminal endings, Aiklon, the o-ka corrections, distinct homonyms, lemma grouping, POS filters, pagination, clitic counters and all 73 known-position missing-sign completions. Ten analyses were also compared to a fresh build of the exact 1.6.5 baseline: retained lexical identities, Greek forms, morphology, source attribution and POS stayed unchanged. Revised diagrams were rendered and inspected, and the exported SVG was confirmed to match the displayed diagram.

See [the verification summary](docs/verification-1.6.6.json) and [the full API report](docs/api-verification-1.6.6.json). To repeat the API checks after building a host-runnable bundled executable:

```sh
python tools/verify_166_api.py --binary /path/to/lexib --report verification.json
```

Use the optional `--baseline /path/to/lexib-1.6.5` for the old/new comparison. This verifier does not call the superseded 1.5.x linguistic expectations in the inherited historical verification utility.

## Verification of 1.6.7

See [the version-specific release notes](docs/release-1.6.7.md) for the authoritative document identity, changed behavior and the completed verification results. The source Word still bears the 1.6.6 title; the application increment is 1.6.7. The earlier Word at the repository root is historical. The new specification is recorded by filename and SHA-256 in the release notes.

## License and publication

The pre-existing MIT license for the original application code is retained in `LICENSE`. Dictionary contents, morphology data, fonts, and reference documents are separate works with their own rights and notices. See [THIRD_PARTY/README.md](THIRD_PARTY/README.md) for LSJ (CC BY-SA 4.0), Morpheus/precomputed data (CC BY-SA 3.0 US and applicable source notices), and Hesychius (CC BY-SA 4.0). The complete Brill 2010 Beekes PDF, its derived index and review records are **not included in this repository**. Permission to distribute those private materials is not established by the code license. The standalone public executable is designed for redistribution together with the original code, attribution, licenses, and data preparation/extraction instructions. Review the upstream notices before publication. Do not publish the older private executable or private data without applicable permissions. The `.gitignore` excludes local dictionary files and private documents; review the files before every public commit. The project is not endorsed by the named dictionaries or institutions.
