# SPDX-License-Identifier: AGPL-3.0-only
# GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · see AUTHORS.md
"""Run real independent processes on loopback. Python 3.10+ standard library."""
import json,sys,tempfile,time,subprocess,hashlib,os,urllib.request,urllib.error,platform
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
root=tempfile.TemporaryDirectory()
binary=str(Path(sys.argv[1]).resolve())
base=Path(root.name)
group=base/'key'
group.write_text(os.urandom(32).hex())
opener=urllib.request.build_opener(urllib.request.ProxyHandler({}))
def wait(fn,t=18):
    until=time.monotonic()+t
    while time.monotonic()<until:
        obj=fn()
        if obj:return obj
        time.sleep(.04)
    raise RuntimeError('timeout '+str(fn))
class Peer:
    def __init__(self,id,*extra):
        self.home=base/id;self.home.mkdir(exist_ok=True)
        (self.home/'session').unlink(missing_ok=True)
        self.proc=subprocess.Popen([binary,'-dir',str(self.home),'-group-file',str(group),'-local-only',*extra],stderr=open(self.home/'log','a'))
        wait(lambda: (self.home/'session').exists() or self.proc.poll()!=None)
        if self.proc.poll()!=None:raise RuntimeError((self.home/'log').read_text()[-2000:])
        s=json.loads((self.home/'session').read_text());self.url=f"http://127.0.0.1:{s['Port']}/api/";self.token=s['Token']
        me=self()['Self'];self.id=me['ID'];self.addr=me['Addresses'][0]
        assert me['Mode']=='off'
    def __call__(self,op='status',v={}):
        req=urllib.request.Request(self.url+op,data=json.dumps(v).encode(),headers={'X-Genesis':self.token})
        with opener.open(req,timeout=12) as res:
            return res.read() if op=='output' else json.load(res)
    def allow(self,p):self("grant",dict(ID=p.id,Seconds=900,Engine="both"))
    def start(self,duty=100):
        self('start',dict(Duty=duty,Watts=180,Wh=100,Temp=0,Engine='cpu',Credits=True))
    def job(self,size=512,k=256):
        start=time.perf_counter()
        jid=self('submit',dict(Type='mandelbrot-i32-v1',Size=size,Iterations=k,Credits=True))
        wait(lambda:not self()['Job']['ID'],55)
        hist=[x for x in self()['History'] if x['Job']==jid]
        final=hist[0]
        if final['State']!='complete':raise RuntimeError(str(hist[:3]))
        done=[x for x in hist if x['State']=='verified']
        assert len(set(x['Y'] for x in done))==len(done)==size//32
        image=self('output',{'ID':jid})
        assert image[:4]==b'\x89PNG' and hashlib.sha256(image).hexdigest()==final['Digest']
        return dict(image=final['Digest'],tiles=len(done),providers=len(set(x['Peer'] for x in done)),retry=sum(x['State']=='retry' for x in hist),ms=final['MS'],wall_ms=round((time.perf_counter()-start)*1000))
    def stop(self):
        if self.proc.poll()==None:
            try:self('quit');self.proc.wait(timeout=4)
            except Exception:self.proc.kill();self.proc.wait()
def peers(p):return p()['Peers'] or []
def report(label,data):print(label,json.dumps(data,ensure_ascii=False),flush=True)
def main():
    nodes=[]
    def add(*a):
        p=Peer(*a);nodes.append(p);return p
    try:
        report('binary',dict(bytes=Path(binary).stat().st_size,host=platform.platform()))
        a=add('a');b=add('b','-connect',a.addr)
        wait(lambda:peers(a) and peers(b))
        report('transport',peers(a)[0]['Transport'])
        assert peers(a)[0]['Transport'] in ['/tls/1.0.0','/noise']
        try:a('submit',dict(Type='shell',Size=128,Iterations=32));assert False
        except urllib.error.HTTPError as e:assert e.code==400
        a.allow(b);b.allow(a);a.start();b.start()
        with ThreadPoolExecutor(2) as ex:
            results=list(ex.map(lambda p:p.job(),[a,b]))
            report('bidirectional',results);assert results[0]['image']==results[1]['image']
            assert a()['Plus']==b()['Plus']==16 and a()['Minus']==b()['Minus']==16
            b('pause');assert b()['Self']['Mode']=='paused';b('resume')
            c=add('c','-connect',a.addr);c.allow(a);a.allow(c);b.allow(c);c.start()
            wait(lambda:len(peers(a))==len(peers(b))==len(peers(c))==2,30)
            wait(lambda:a()['DHT']>0,15)
            r=a.job(1024,512);report('swarm',r);assert r['providers']==2
            c('stop');c.start(10)
            future=ex.submit(a.job,1024,1024)
            wait(lambda:c()['Self']['Busy'])
            c.proc.kill();c.proc.wait()
            r=future.result();report('failover',r);assert r['retry']>=1
            old=c.id;c=add('c','-connect',a.addr)
            assert c.id==old; c.start()
            wait(lambda:len(peers(a))==2 and len(peers(c))==2,35)
            report('rejoined',c.job(256,128))
            wait(lambda:sum(p()['Hits'] for p in (a,b,c))>0,20)
            report('discovery',{k:sum(p()[k] for p in (a,b,c)) for k in ('Hits','DHT','PEX')})
            report('traffic_A',a()['Traffic'])
            report('credits_A',[a()['Plus'],a()['Minus']])
            report('PASS','real TCP loopback, CPU')
    except Exception:
        for p in nodes:
            print((p.home/'log').read_text()[-850:],file=sys.stderr)
        raise
    finally:
        for p in nodes:p.stop()
if __name__=='__main__':main()
