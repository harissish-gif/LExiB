#!/usr/bin/env python3
"""Compare linguistic output of a runnable baseline and English build."""
import json, sys, hashlib
from pathlib import Path
from verify_release_api import ReleaseGate

def projection(word):
    fields=('form','lemma','lemmaKey','phonetic','score','entryIds','sources','partsOfSpeech','recoveryIds')
    def match(m):
        return {k:m.get(k) for k in fields}|{'rules':[r.get('id') for r in m.get('rules',[])], 'paths':[(p.get('completionId'),p.get('transliteration'),p.get('score'),[r.get('id') for r in p.get('rules',[])]) for p in m.get('recoveryPaths',[])]}
    return {'transliteration':word['transliteration'],'statistics':word['statistics'],'totalMatches':word['totalMatches'],'totalLemmas':word['totalLemmas'], 'matches':[match(m) for m in word['matches']], 'doubtful':[match(m) for m in word.get('doubtfulMatches',[])], 'lemmas':[(g['lemma'],g['lemmaKey'],g['matchCount'],g['formCount'],[(f['form'],f['phonetic'],f['matchCount']) for f in g['forms']],[(c['id'],c['pdfUrl']) for c in g['etymology']['candidates']]) for g in word['lemmaGroups']], 'recovery':[(c['transliteration'],c['status'],c['totalMatches'],c['totalLemmas']) for c in (word.get('recovery') or {}).get('completions',[])], 'segments':[projection(s) for s in word.get('segments',[])]}

terms=['pa-ta','pe-ma','wa-tu','o-ka','a-ko-ro','i-je-ro','a-ja','e-qe-ta','a-?-ta','e-ke-qe']
def run(bin, ver):
    g=ReleaseGate(Path(bin),Path('/tmp/unused-english.json'),expected_version=ver); out={}
    try:
        g.start()
        for term in terms:
            w=g.request('/api/analyze',{'input':term,'options':{'limit':500,'experimental':False,'clitics':True,'partOfSpeech':'all'}})['words'][0]
            out[term]=projection(w)
            print(ver,term,w['totalMatches'],w['totalLemmas'],flush=True)
        return out
    finally:g.stop()
base=run(sys.argv[1],'1.6.5'); en=run(sys.argv[2],'1.6.5-en');
for t in terms: assert base[t]==en[t],t
report={'passed':True,'baseline':'1.6.5','english':'1.6.5-en','cases':[{ 'input':t, 'mainMatches':en[t]['totalMatches'],'lemmas':en[t]['totalLemmas'],'doubtful':len(en[t]['doubtful']),'restorations':len(en[t]['recovery'])} for t in terms]}
Path(sys.argv[3]).write_text(json.dumps(report,indent=2)+'\n')
print('All linguistic projections match.',flush=True)
