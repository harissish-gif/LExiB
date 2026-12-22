LexiB 1.6.7 applies the full revised **LexiB_Complete 1.6.6(2).docx**, including changes beyond the yellow highlighting.

## What changed

- Greek **ωι / ῳ** is allowed implicitly only at the end of the complete word, with **Y = ∅**. Internal ωι needs explicitly represented i, including a licensed contextual j → ι reading.
- Diagrams show the source's Greek correspondences beneath the phonetic values, including **κκ, ττ, μμ, νν, ππ, λλ, ρρ, σσ**. The same information is retained in the text descriptions and exported SVGs.
- Existing **ου** and contextual nasal **γ / ŋ** remain available. No general ν/γ substitution is introduced.
- English sign notes, rule help, source identity and bibliography reflect the final Word, including Thompson (2024).

The source's phonetic-value column and the three-step algorithm are retained. Earlier overly broad internal-ωι matches may now disappear where i is unrepresented. Original lexical forms, morphology and lemma grouping remain intact.

## Downloads

- **LexiB-1.6.7-English.exe** — standalone Windows x64 application, with the public dictionaries embedded.
- **LexiB-Windows-1.6.7.zip** — the same executable with English instructions, license notices, data provenance and verification details. Extract before running.
- **LexiB-Source-1.6.7-English.zip** — source code, tests, tools and documentation under `LexiB/`. The README explains how to prepare public data or extract it from the verified EXE.
- **SHA256SUMS** — checksums for the three download files.

## Retained features

LSJ, precomputed Morpheus, Hesychius, lemma grouping, morphological screening, all parts-of-speech filters, one missing sign at a known position, counters, diagrams and exports remain available. This English public edition contains **no Beekes corpus or PDF**. Historical reconstruction and automated semantic analysis remain future stages.

## Verification

The full Go test suite and static checks passed. The version-specific real-dictionary API gate passed **43,729 assertions**, with **26** comparisons against 1.6.6 and two restoration batches covering **73** signs each. All retained lexical fields are unchanged. The updated diagrams were checked for export consistency and layout. The embedded dictionary packages were recovered and verified against the unchanged public inputs.

This release is reproduced with **Go 1.23.2**, and file sizes and SHA-256 hashes are verified before publication. The Windows executable was cross-compiled; runtime checks used the corresponding Linux build. **Native Windows execution was not available.** Detailed evidence is included in the source documentation.

© 2026 Haralampos V. Harissis
