# LexiB 1.6.6 — English Public Edition

## Rule changes

This update adopts the supplied **LexiB_Complete 1.6.6.docx**, particularly the phonetic table in §2 and the formal model in §5.

- Ordinary a-quality signs permit a, ā and ai; the former single-sign au alternative is removed.
- Ordinary e-quality signs permit e, ē and ei; the former single-sign eu alternative is removed.
- The wholly unwritten final position Y permits **∅, r, n, s, ns, ks, ps, kʷs**. Each listed cluster is one terminal alternative. The labialized stop kʷ remains distinct from k followed by a w glide.

Dedicated **a₄ (au)** still represents au. Explicitly written vowel sequences remain available, and o-quality signs retain o, ō, oi and ou. The separate written-final-stop rule retains its auxiliary vowel matching the preceding actual vowel in quality. That condition is not transferred to the wholly unwritten Y alternatives.

Rule help, source references and version metadata are synchronized with the revised inventory. The rule guide's bibliography follows the three references retained in the supplied document: Melena 2014, Ventris and Chadwick 1973, and Woodard 1997. Dictionary attribution and license notices are separate and unchanged.

## Retained scope

LexiB still implements algorithm steps 1–3: sign recognition, phonological possibilities, and compatible Greek lexical forms. Historical reconstruction and automatic contextual semantic analysis remain future stages. The public edition retains LSJ, precomputed Morpheus and Hesychius, lemma grouping, morphological screening, parts-of-speech filters, known-position single-gap restoration, counters, diagrams and full exports. It contains no Beekes dataset or PDF, and the Reference documents UI card remains removed.

## Source recovery and provenance

The baseline was recovered from the public repository [harissish-gif/LExiB](https://github.com/harissish-gif/LExiB), tag [v1.6.5](https://github.com/harissish-gif/LExiB/releases/tag/v1.6.5), at commit:

```text
405ecb8c3beec6d364e0b47b6963bed75295d84db0876795ad77a91bf979de9d
```

The original source release ZIP was not available among the published release assets. Recovery therefore used GitHub's archive of that exact tag commit. Its downloaded archive was 401,879 bytes, with SHA-256:

```text
9b783e8c430fa09f67e75bc24cbd981a1cc22ceef6fec24bcbf63f320340ebac
```

The published repository had flattened the original source directories and numbered duplicate filenames. Before making the 1.6.6 changes, the project layout was restored by package declarations, file content and the original architecture. All 97 recovered source files retained their exact bytes during that layout repair, including 35 engine files. The restored layout puts engine files in `engine/`, browser assets in `web/`, licenses in `THIRD_PARTY/` and `web/licenses/`, data provenance in `data/`, utilities in `tools/`, documentation in `docs/`, and CI in `.github/workflows/`. The ignore-file content published as `download` was restored as `.gitignore`.

The four public dictionary packages were recovered with the inspected SHA-256-verifying extraction utility from the published **LexiB-1.6.5-English.exe**, 40,257,024 bytes. Its verified SHA-256 is:

```text
adce20066eaadb0976e380875f7199b38b4321c3cc453b42b41b972ba9faca73
```

All four dictionary blocks matched the existing manifest. All 20 baseline web assets, including the Noto Sans Linear B font and license pages, were also found as identical embedded byte blocks in that executable. No proprietary dictionary data was recovered. These recovery checks establish the 1.6.5 input baseline; the subsequent 1.6.6 code changes are a separate revision.

## Verification records

The existing `public-verification.json`, `lexib-verification.json` and `linguistic-regression.json` files describe earlier builds and remain historical records. They do not certify the revised 1.6.6 rules. New verification must cover the revised ordinary-vowel inventory, preservation of dedicated au and written vowel sequences, atomic terminal Y alternatives, the separate written-stop path, and the corresponding diagram and counter behavior.

The completed 1.6.6 checks are recorded in [verification-1.6.6.json](verification-1.6.6.json) and [api-verification-1.6.6.json](api-verification-1.6.6.json). The full unit suite passed (657 passing test/subtest events, 88 top-level passes; one optional private-corpus test skipped), as did `go vet`. The real-dictionary API gate passed 30,667 assertions over 90 requests, including all 73 single-gap completions. Actual SVG rendering/export and geometry were checked. The Windows executable was cross-compiled; runtime verification used the corresponding Linux build, and native Windows execution was not available.

The update also avoids revisiting equivalent retrieval-normalization states. Comparison with the frozen earlier normalizer confirms unchanged keys, order at the 4,096-key cap and partial-search flag. This resolves the inherited long-glide input slowdown without changing the linguistic alternatives.

Changes in the inventory can change candidate counts and lexical results. The 1.6.5 screenshots and reports must not be used to hard-code or freeze those counts. The source archive and Windows executable for this update should be identified as **1.6.6-en-public**; producing those files does not imply that a GitHub release has been published.
