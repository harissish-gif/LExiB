# Linguistic data and third-party notices

## LSJ: complete dictionary entries

Henry George Liddell and Robert Scott. *A Greek-English Lexicon*, revised and augmented throughout by Sir Henry Stuart Jones, with the assistance of Roderick McKenzie. Oxford: Clarendon Press, 1940. Machine-readable text prepared by the **Perseus Digital Library, Tufts University**, with funding from the National Endowment for the Humanities.

- Project: <https://www.perseus.tufts.edu/>
- Authoritative source: <https://github.com/PerseusDL/lexica/tree/1c34cdf756c63cf37db61bd366d733431dbd7aa0/CTS_XML_TEI/perseus/pdllex/grc/lsj>
- Pinned commit: `1c34cdf756c63cf37db61bd366d733431dbd7aa0`
- License: **Creative Commons Attribution-ShareAlike 4.0 International**. The complete supplied license is in `LSJ-CC-BY-SA-4.0.md`; canonical license: <https://creativecommons.org/licenses/by-sa/4.0/>.
- Source scope: all 27 `grc.lsj.perseus-eng*.xml` files; every `entryFree` entry is retained.

Changes in this bundle: extraction into JSON, conversion of Greek Beta Code to Unicode, preservation of complete entry text as plain text, and addition of lookup indices. Rich TEI formatting and citation links are not rendered as interactive markup. Original entry identifiers and Beta Code lemma keys are retained. The converted LSJ data remain under CC BY-SA 4.0. No editorial corrections to the original dictionary are claimed. Corrections to the source should be offered to Perseus as requested by the source repository.

## Morpheus: precomputed Greek morphological analyses

**Morpheus**, Perseus Digital Library, Tufts University, is a morphological analyzer. Its real precomputed Greek analyses in this application come from **Peter Heslin's Diogenes** data distribution. Morpheus is not a second explanatory dictionary: the bundle provides observed forms, lemma expressions, and alternative morphological analyses.

- Morpheus source: <https://github.com/PerseusDL/morpheus>
- Morpheus repository reference: `b1b33c56ef2338fe0dcd1893628ed638f00c0986`
- Morpheus README license: **Creative Commons Attribution-ShareAlike 3.0 United States**, unless otherwise indicated. The original notice is in `Morpheus-README.md`; the complete license text is in `CC-BY-SA-3.0-US.txt`; canonical license: <https://creativecommons.org/licenses/by-sa/3.0/us/>.
- Precomputed source: <https://github.com/pjheslin/diogenes-prebuilt-data/tree/3514648bbd76757d93bae1faec4710763f90fca0>
- Pinned precomputed-data commit: `3514648bbd76757d93bae1faec4710763f90fca0` (2025-02-22)
- Download: <https://raw.githubusercontent.com/pjheslin/diogenes-prebuilt-data/3514648bbd76757d93bae1faec4710763f90fca0/prebuilt-data.tar.xz>
- Used file: `dependencies/data/greek-analyses.txt`. This file has 911,871 source rows and 1,546,804 source analyses; the generated provenance manifest records all final counts.

The Morpheus repository commit above identifies the license/source reference. It is **not a claim that the precomputed Diogenes analyses were generated with that exact Morpheus revision**; their engine build revision is not specified in the data archive. The archive's exact version and SHA-256 are recorded in `data/provenance.json`.

Changes in this bundle: conversion of the observed Beta Code forms to Unicode; grouping by observed form and lemma expression; joining duplicate morphological analyses; and linking matching lemma keys to the bundled official LSJ. Segmented compound-lemma notation is retained. The source's leading non-Greek `!` marker is omitted from 365 displayed source forms. These are transformed source data, not newly inferred inflections. The inherited linguistic material retains its applicable source license, and the transformed Morpheus data are offered under CC BY-SA 3.0 US.

This finite table does not contain every theoretically possible ancient Greek word form and does not run the live Morpheus parser. A missing match is not proof that a word never existed. Multiple morphological readings are preserved rather than resolved automatically.

## Part-of-speech metadata added in version 1.2.0 and extended in 1.3.0

The application embeds two separately generated grammatical-metadata packages. These support nominal readings (nouns/adjectives), verbs, adverbs, conjunctions and prepositions, together with the selectable unions of those categories. The default remains the union of nominal and verbal readings. The wider all-supported selection excludes unclassified entries and residual categories without a supported reading, including pronouns, articles and particles. These metadata do not replace or rewrite the original dictionary text or the precomputed morphology table.

`data/lsj-pos.json.gz` is derived from the grammatical headers in the same 27 official Perseus LSJ XML files and the same pinned LSJ commit listed above. The converter reads explicit part-of-speech, nominal-inflection and verbal-inflection evidence from an entry's introduction. Later sense-level comparisons, citations, translations, etymologies and headword endings are not treated as independent grammatical classifications. The extraction is conservative: absent evidence remains unclassified, and an introductory category does not attempt to describe every later sense. The metadata retain the LSJ source's **CC BY-SA 4.0** license. `data/lsj-pos-provenance.json` records source hashes, extraction rules, coverage, limitations and the generated file's digest.

`data/morpheus-pos.json.gz` is independently derived from the official Greek stem-library inputs in **PerseusDL/morpheus**, pinned to commit `b1b33c56ef2338fe0dcd1893628ed638f00c0986`. Selected input files follow the source's Greek makefile, and named stem classes are resolved through its `stemtypes.table`. Explicit nominal and verbal records and explicit markers of other categories provide the evidence. Exact declared lemma keys are retained, including accents, quantity marks, capitalization markers and homograph digits; unknown keys are not inferred from word endings. The metadata retain the Morpheus source's **CC BY-SA 3.0 United States** license. `data/morpheus-pos-provenance.json` records the selected source files and hashes, method, coverage, limitations and output digest.

At runtime, explicit morphology distinguishes finite verbs, infinitives and participles from nominal readings. Exact lemma metadata and suitably constrained existing source links supplement the analysis. Version 1.3.0 retains source-grounded subtype evidence for adverbs, conjunctions and prepositions. A generic other-category marker alone does not establish one of these subtypes. Explicit evidence for residual categories, including pronouns and articles, is preserved. These are source-based grammatical categories, not contextual disambiguation; incompletely documented records remain available in the independent dictionary search even when excluded from the analyzer's part-of-speech filter. The pinned Morpheus source used for these metadata does not establish the unknown build revision of the older precomputed Diogenes table.

The original converters are `tools/build_lsj_pos.py` and `tools/build_morpheus_pos.py`. Each supports `--download` for its pinned source inputs. Their generated packages and detailed provenance are included in the source archive, and both `*-pos-provenance.json` files also accompany the Windows executable. The existing source attributions and complete license texts apply to these derived metadata.

## Diogenes and Logeion attribution

Diogenes: **Peter Heslin**, Durham University, <https://d.iogen.es/d/> and <https://github.com/pjheslin/diogenes>. Its software is distributed under GPL version 3; its complete supplied notice is included in `Diogenes-GPL-3.0.txt`. This application does not incorporate Diogenes program code. `Diogenes-prebuilt-README.md` is the original data archive description.

The build reads the Diogenes archive's `grc.lsj.xml` only to resolve its byte-offset references to original LSJ identifiers and keys. That file incorporates **Helma Dik / Logeion** corrections: <https://github.com/helmadik/LSJLogeion>. Credit is therefore given to Perseus Tufts, Helma Dik / Logeion, and Peter Heslin. Its full text is not copied into the bundled official Perseus LSJ text. Short glosses supplied in the morphology table are retained with this attribution.

Some Diogenes pointers are merely the nearest alphabetical position (source confidence `0`), not a dictionary match. Those pointers are deliberately not accepted as LSJ evidence. Independent exact lemma-key matches remain possible. The source data may contain errors and alternative analyses; the application does not certify a historical reading.

## Hesychius: Wikisource transcription of Γλώσσαι

Added in application version1.4.0 from the Greek Wikisource contributor transcription of Hesychius of Alexandria, **Γλώσσαι**, all24 linked letter pages: <https://el.wikisource.org/wiki/Γλώσσαι>. The transcription is distributed under the site's **CC BY-SA4.0** terms. Attribution, page history links, exact revision identifiers, raw hashes and conversion details are recorded in `HESYCHIUS-NOTICE.txt` and `data/hesychius-provenance.json`. The complete CC BY-SA4.0 license is already included as `LSJ-CC-BY-SA-4.0.md`; the same license applies to this separate converted dataset.

This is identified as the Wikisource transcription, not as a verified text of a specific print edition. Explicit definition-list entries and their full glosses are retained; Greek angle-bracketed text in definitions is not treated as an HTML tag or promoted into a new headword. Unique namespaced identities keep separate source entries distinct. Conservative handling of editorial marks and multiword headings leaves some entries available for dictionary lookup only. No grammatical class is inferred from endings or gloss wording. No LSJ or Morpheus data are replaced.

## Reproducibility and redistribution

`tools/build_lexicon.py` is original conversion code using only the Python standard library. Run it with `--download` to acquire the pinned public inputs; use `--sources PATH` to reuse an existing download. The application does not require Python or a network connection to use the generated database.

`data/provenance.json` records source versions, exact counts, original-file SHA-256 digests, transformations, and the generated database digest. Keep this notice and the applicable licenses with redistributed data. To the extent this bundle's combined database structure and conversions create additional rights, those contributions are offered under **CC BY-SA 4.0**; the upstream notices and licenses remain in effect. The application code's separate license does not replace the licenses of these linguistic resources. The projects named above do not endorse this application.

Beta Code alphabet and diacritic conventions are documented by the Thesaurus Linguae Graecae: <https://stephanus.tlg.uci.edu/encoding.php>.
