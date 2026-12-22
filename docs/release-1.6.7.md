# LexiB 1.6.7 — English Public Edition

This version applies the complete final revision of **LexiB_Complete 1.6.6(2).docx** to the 1.6.6 public application. The comparison covers all paragraphs and table cells, including changes outside the yellow highlighting.

## Authoritative specification

- Supplied filename: `LexiB_Complete 1.6.6(2).docx`.
- SHA-256: `ee336d88c72ca2a394781db18d4b5dca0683ce07ae9526dc4b44b6e508064c47`.
- The document's title still contains 1.6.6. The application version is incremented to **1.6.7-en-public**.
- The `(2)` attachment supersedes `(1)`. It does not contain the separate CV–V → CVhV proposal, so that proposal is not introduced. Existing baseline handling of h is retained.

The earlier Word preserved at the repository root is historical. The source of this update is identified above; the implemented rules and their source sections are documented in [rules.md](rules.md).

## Changes to analysis and diagrams

| Source location | Final specification | Application behavior |
| --- | --- | --- |
| Part II §2, o row | Adds Greek **ωι**, only at the word ending | Implicit ωι, including the equivalent subscript spelling **ῳ**, is accepted only at the end of the complete Greek form. It cannot precede an unwritten final consonant. Internal ωι needs its i explicitly represented, including an applicable written j → ι path. |
| Same table, k, t, m, n, p, r and s rows | Adds **κκ, ττ, μμ, νν, ππ, λλ, ρρ, σσ** | Existing geminate matching is retained and tested against the eight listed spellings. Greek correspondences now appear beneath the phonetic values in diagrams and in their text descriptions and SVG exports. |
| Same table, n and o rows | Highlights existing **/ŋ/**, nasal **γ**, and **ου** | These existing correspondences are retained. Nasal γ remains contextual before γ, κ, χ or ξ; the update does not equate every γ with ν. |
| Part II §5 | Clarifies the dummy-vowel notation and moves the plene-spelling sentence | The existing orthographic-strength and auxiliary-vowel conditions remain in force. |
| Bibliography | Adds Thompson (2024), pp. 232–254 | The reference is included in the English rule documentation and related rule help. |

The old matcher accepted internal ωι too broadly through general vowel-quantity handling. The new boundary check can remove such candidates when their i is unrepresented. It preserves ordinary **οι**, **ου**, and explicitly represented internal ωι. Original dictionary spellings, accents, morphology and lemma identities are retained.

The source phonetic-value column is unchanged. The new diagram field `greek` records alphabetic correspondences separately from `values`; it does not add unrestricted phonemes. The final O slot identifies the condition **Y = ∅**. A truncated diagram does not treat its last displayed sign as the actual word ending. The existing final Y choices and positional restrictions are checked for normal analysis and missing-sign completions alike.

The obsolete note describing the m row as a typographical error has been corrected to match the supplied /m/ → μ, μμ row. The diphthong disclaimer removed from the final Word is also removed from the corresponding help text.

## Retained features and scope

LexiB retains algorithm steps 1–3, LSJ, precomputed Morpheus, Hesychius, lemma grouping, morphological screening, parts-of-speech filters, known-position restoration of one missing sign, counts, diagrams, cancellation and exports. The application interface and release instructions remain English, with **© 2026 Haralampos V. Harissis**.

The four public dictionary packages are unchanged. The public executable contains no Beekes corpus or PDF. The Reference documents card remains absent. Historical reconstruction and automated contextual semantic analysis remain future stages; compatible candidates are not established historical translations.

## Verification

The new rule tests and full Go suite pass, as do `go vet ./...` and JavaScript syntax checking. Tests cover Unicode ωι/ῳ forms; internal and final-consonant negatives; explicit i and contextual j; the eight double consonants; nasal γ and negative ν/γ cases; grouped lexical results; counts; and known-position restoration.

The real-dictionary API gate passed **43,729 assertions** over **26** baseline spelling comparisons and two **73-sign** restoration batches. **11** rendered/exported diagram cases passed, including a visible final-ωι condition in SVG output.

Version-specific runtime, diagram and binary verification results are recorded in [verification-1.6.7.json](verification-1.6.7.json) and [api-verification-1.6.7.json](api-verification-1.6.7.json). Runtime checks use the corresponding Linux build and the actual public dictionary packages. The Windows executable is cross-compiled with **Go 1.23.2** for **Windows x64, GUI subsystem**. **Native Windows execution was not available.**

The executable's four embedded public packages were recovered with the source extraction tool and compared byte for byte with the build inputs. The exact executable is registered in `tools/local_data_manifest.json`, so source users can reuse its public data. A deterministic Windows ZIP contains the same EXE, instructions, notices, provenance and verification summary.

To repeat the real-data API checks after building a host-runnable bundled executable:

```sh
python tools/verify_167_api.py --binary /path/to/lexib --report verification.json
```

Use `--baseline /path/to/lexib-1.6.6` for the version comparison. Use `--specification /path/to/LexiB_Complete-1.6.6-revised.docx` to additionally check the bytes of your copy of the authoritative document; that check is optional, while the API's rule-source identity is always checked. `--fixtures /path/to/fixtures` saves inputs for the diagram verifier.

The source ZIP preserves the `LexiB/` directory layout and excludes prepared dictionaries, executables, private data and the historical repository screenshots/Word. Data builders, the verified extraction tool, tests, font, notices and documentation are included. Release assets are checked against the exact published source revision.
