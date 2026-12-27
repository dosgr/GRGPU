# SPDX-License-Identifier: AGPL-3.0-only
from mesh import Peer,wait,report,peers
from statistics import median
import time,hashlib,json
nodes=[]
def start(*args):
 n=Peer(str(len(nodes)),*args);nodes.append(n);return n
try:
 a=start()
 def dispatch(mode,resume='',size=1024,loops=512,interrupt=False):
    begin=time.perf_counter()
    id=a('dispatch',dict(Type='mandelbrot-i32-v1',Size=size,Iterations=loops,Mode=mode,Resume=resume))
    if interrupt:
        wait(lambda:(a.home/(id+'.partial')).exists())
        a('cancel')
    wait(lambda:not a()['Job']['ID'],60)
    if interrupt:return id
    history=[x for x in a()['History'] if x['Job']==id]
    assert history[0]['State']=='complete'
    image=a('output',dict(ID=id))
    assert hashlib.sha256(image).hexdigest()==history[0]['Digest']
    if resume:
        # Resume retains the same Job ID. Separate the new events at the cancellation.
        assert id==resume
        assert sum(e['State']=='complete' for e in history)==1
        verified=[e['Y'] for e in history if e['State']=='verified']
        assert sorted(verified)==list(range(0,size,32))
        cut=next(i for i,e in enumerate(history) if e['State']=='cancelled')
        history=history[:cut]
        fresh={e['Y'] for e in history if e['State']=='verified'}
        assert fresh==set(range(0,size,32))-saved_rows
        assert not (a.home/(id+'.partial')).exists()
    parts={}
    for x in history:
        if x['State']=='verified':parts[x['Peer']]=parts.get(x['Peer'],0)+1
    return (history[0]['Digest'],round(1000*(time.perf_counter()-begin)),sorted(parts.values()),parts.get('local',0))
 ref=None
 for count in [0,1,2,4,8]:
    while len(nodes)<=count:
        b=start('-connect',a.addr);b.allow(a);b.start()
    wait(lambda:len(peers(a))==count,45)
    times=[]
    for _ in range(3):
        h,t,parts,local=dispatch('local' if not count else 'cpu')
        if not ref:ref=h
        assert h==ref and sum(parts)==32
        times.append(t)
    if not count:baseline=median(times)
    report('CPU',dict(remote=count,wall_ms=times,median_ms=median(times),speedup=round(baseline/median(times),3),last_tiles=parts))
 h,t,parts,local=dispatch('hybrid');assert h==ref and 0<local<32
 report('hybrid',dict(ms=t,tiles=parts,local=local))
 for n in nodes[2:]:n('stop')
 nodes[1]('stop');nodes[1].start(10)
 id=dispatch('cpu',interrupt=True)
 saved_rows=set(map(int,json.loads((a.home/(id+'.partial')).read_text())))
 assert 0<len(saved_rows)<32
 nodes[1]('stop');nodes[1].start()
 h,t,parts,_=dispatch('cpu',id)
 assert h==ref and sum(parts)<32
 report('checkpoint',dict(reverified=32-sum(parts),new=sum(parts),digest=h))
finally:
 for n in nodes:n.stop()
