# Local data

This public LexiB repository intentionally omits the prepared dictionary payloads and private reference documents. Prepare the openly licensed datasets using the pinned builders in `tools/`, or extract them from a verified LexiB executable or a supported earlier Linear B Workbench executable using `tools/extract_local_data.py`.

Required files for ordinary analysis:

- `lexicon.json.gz` (LSJ and precomputed Morpheus)
- `lsj-pos.json.gz`
- `morpheus-pos.json.gz`
- `hesychius.json.gz`

The public server does not load Beekes materials. Keep the four data packages in this directory or pass `--data-dir`. Use the `bundleddata` build tag to create the standalone public executable.

The included provenance JSON documents the original prepared open datasets; it is not the dataset itself. Retain the accompanying third-party notices when using or redistributing licensed data. See `../THIRD_PARTY/README.md`.
