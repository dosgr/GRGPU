# SPDX-License-Identifier: AGPL-3.0-only
import json, csv, sys
from collections import Counter
if not __debug__: sys.exit('Run without -O')
def read(p):
    with open(p+'.json',encoding='utf8') as f: return json.load(f)
a,b=map(read,['Computer-A','Computer-B'])
jobs=read('jobs')
assert a['self']=='Computer A' and b['self']=='Computer B'
assert len(jobs)==len(set(j['ID'] for j in jobs))==2
for x in a,b:
    assert x['version']=='0.1.0-alpha.6d' and x['platform']=='windows/amd64'
    assert x['plus']==x['minus']==x['pending']==0
    assert x['relay']=='GENESIS 01 ∞'
    assert {e['Job'] for e in x['history']}=={j['ID'] for j in jobs}
out=csv.writer(sys.stdout,lineterminator='\n')
out.writerow(['job','engine','requester','provider','first_row','last_row','sent_verified_sha256'])
for j,r,p,n,name in zip(jobs,[a,b],[b,a],[8,16],['CPU','WebGPU']):
    assert j['Size']==32*n and j['Engine']==name and len(j['Digests'])==n
    rh,ph=([e for e in x['history'] if e['Job']==j['ID']] for x in (r,p))
    assert Counter(e['State'] for e in rh)==dict(queued=1,verified=n,complete=1)
    assert Counter(e['State'] for e in ph)==dict(accepted=n,running=n,sent=n)
    assert any(t.get('job')==j['ID'] and t['total']==n for t in r['transitions'])
    end=next(e for e in rh if e['State']=='complete')
    assert (end['Digest'],end['MS'])==(j['PNG'],j['MS'])
    for i,d in enumerate(j['Digests']):
        y=i*32
        for state in ['accepted','running','sent','verified']:
            provider=state!='verified'
            ev,=[e for e in (ph if provider else rh) if e['State']==state and e['Y']==y]
            assert ev['Peer']==(r if provider else p)['self']
            assert ev['Attempt']==1 and ev['Engine']==name.lower()
            if state in ('sent','verified'): assert ev['Digest']==d
            if not provider: assert ev['Route']=='relay' and ev['Relay']==r['relay']
        out.writerow([j['ID'],name,r['self'],p['self'],y,y+31,d])
