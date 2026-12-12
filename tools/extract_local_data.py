#!/usr/bin/env python3
"""Recover data from your own exact verified LexiB or supported earlier executable."""
import argparse, hashlib, json
from pathlib import Path

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('exe',type=Path)
    p.add_argument('--output',type=Path,default=Path(__file__).resolve().parents[1]/'data')
    args=p.parse_args(); manifest=json.loads(Path(__file__).with_name('local_data_manifest.json').read_text())
    if args.exe.stat().st_size not in {v['bytes'] for v in manifest.values()}: p.error('Unknown executable size; use an exact supported full edition, not an updater.')
    blob=args.exe.read_bytes(); key=hashlib.sha256(blob).hexdigest(); record=manifest.get(key)
    if record is None: p.error('Unrecognized executable SHA-256; no files extracted.')
    selected=[]
    for block in record['blocks']:
        if block['private']: continue
        start=block['offset']; data=blob[start:start+block['bytes']]
        if hashlib.sha256(data).hexdigest()!=block['sha256']: p.error('Data integrity failure: '+block['name'])
        target=args.output/block['name']
        if target.exists() and hashlib.sha256(target.read_bytes()).hexdigest()!=block['sha256']: p.error('Different file already exists: '+str(target))
        selected.append((target,data))
    args.output.mkdir(parents=True,exist_ok=True)
    for target,data in selected:
        if not target.exists(): target.write_bytes(data)
        print('Verified:',target.name)
if __name__=='__main__':main()
