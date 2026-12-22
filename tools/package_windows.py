#!/usr/bin/env python3
"""Package the verified public Windows executable with its notices and instructions.

Uses Python's standard library and fixed ZIP metadata so the local package and
the GitHub release build can be compared byte for byte. Prepared dictionary
files are already embedded in the EXE; they are not duplicated in the ZIP.
"""

import argparse
import hashlib
import json
from pathlib import Path
import re
import zipfile


ROOT = Path(__file__).resolve().parents[1]
STAMP = (2026, 12, 22, 0, 0, 0)
PUBLIC_DATA = {"lexicon.json.gz", "lsj-pos.json.gz", "morpheus-pos.json.gz", "hesychius.json.gz"}


def package(exe: Path, output: Path) -> dict:
    match = re.search(r'const version = "([0-9.]+)-en-public"', (ROOT / "server.go").read_text())
    if not match:
        raise ValueError("A numbered English public edition is required")
    version = match.group(1)
    if exe.resolve() == output.resolve():
        raise ValueError("The ZIP output must differ from its executable input")
    data = exe.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    manifest = json.loads((ROOT / "tools/local_data_manifest.json").read_text())
    record = manifest.get(digest)
    if not record or record["bytes"] != len(data):
        raise ValueError("The executable is not registered in the verified data manifest")
    if record.get("version") != version + "-en-public" or record.get("filename") != f"LexiB-{version}-English.exe":
        raise ValueError("The executable version does not match the source being packaged")
    blocks = record["blocks"]
    if {b["name"] for b in blocks} != PUBLIC_DATA or any(b["private"] for b in blocks):
        raise ValueError("Only the four public dictionary packages may be bundled")
    for block in blocks:
        payload = data[block["offset"]:block["offset"] + block["bytes"]]
        if hashlib.sha256(payload).hexdigest() != block["sha256"]:
            raise ValueError("Embedded public data failed verification: " + block["name"])

    files = {
        f"LexiB-{version}-English.exe": exe,
        "LICENSE": ROOT / "LICENSE",
        "README.txt": ROOT / "docs/windows-readme.txt",
        "RELEASE-NOTES.md": ROOT / f"docs/github-release-{version}.md",
        f"VERIFICATION-{version}.json": ROOT / f"docs/verification-{version}.json",
    }
    files.update({"THIRD_PARTY/" + p.name: p for p in (ROOT / "THIRD_PARTY").iterdir() if p.is_file()})
    for name in ("provenance.json", "lsj-pos-provenance.json", "morpheus-pos-provenance.json", "hesychius-provenance.json"):
        files["DATA-PROVENANCE/" + name] = ROOT / "data" / name
    output.parent.mkdir(parents=True, exist_ok=True)
    temporary = output.with_name(output.name + ".tmp")
    with zipfile.ZipFile(temporary, "w", compression=zipfile.ZIP_STORED) as archive:
        for name, source in sorted(files.items()):
            info = zipfile.ZipInfo(f"LexiB-Windows-{version}/" + name, STAMP)
            info.create_system = 3
            info.external_attr = 0o100644 << 16
            info.compress_type = zipfile.ZIP_STORED
            archive.writestr(info, data if source == exe else source.read_bytes())
    with zipfile.ZipFile(temporary) as archive:
        if archive.testzip() is not None:
            raise ValueError("ZIP integrity check failed")
    temporary.replace(output)
    return {"file": output.name, "bytes": output.stat().st_size,
            "sha256": hashlib.sha256(output.read_bytes()).hexdigest(), "files": len(files)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--exe", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    print(json.dumps(package(args.exe.resolve(), args.output.resolve()), indent=2))


if __name__ == "__main__":
    main()
