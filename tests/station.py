# SPDX-License-Identifier: AGPL-3.0-only
from mesh import Peer,base,binary,peers,wait,report,ThreadPoolExecutor,opener
import json,time,subprocess as sp,sys,urllib.error
nodes=[];servers=[]
def station(role):
    d=base/role;d.mkdir()
    proc=sp.Popen([sys.argv[2],'-dir',str(d),'-role',role,'-listen','127.0.0.1:0'],stdout=sp.DEVNULL)
    servers.append(proc);wait(lambda:(d/'station.card').exists())
    return (d/'station.card').read_text()
def load(n):
    s=json.loads((n.home/'session').read_text());n.url=f"http://127.0.0.1:{s['Port']}/api/";n.token=s['Token'];n.id=n()['Self']['ID']
def node(name,force=True):
    n=Peer.__new__(Peer);nodes.append(n);n.home=base/name;n.home.mkdir()
    n.proc=sp.Popen([binary,'-dir',str(n.home),'-local-only']+(['-station-only'] if force else []),stderr=sp.DEVNULL)
    wait(lambda:(n.home/'session').exists());load(n);return n
def join(a,b):
    ticket=a('invite',dict(ID=b.id,Seconds=120))
    time.sleep(.6)
    old=(b.home/'session').read_bytes()
    try:b('join',ticket)
    except urllib.error.HTTPError as e:raise Exception(e.read())
    wait(lambda:(b.home/'session').exists() and (b.home/'session').read_bytes()!=old)
    load(b);assert a()['Group']==b()['Group'] and b()['Self']['Mode']=='off'
def attach(n,s):return n('stations',dict(Cards=s))
try:
    relay=station('relay');rv=station('rendezvous');bundle=station('bundle')
    a=node('a');b=node('b')
    try:attach(a,relay[:50]+'*'+relay[51:]);raise Exception('accepted invalid card')
    except urllib.error.HTTPError:pass
    for n in [a,b]:attach(n,relay+'\n'+rv+'\n'+bundle)
    join(a,b)
    wait(lambda:peers(a) and peers(b),35)
    print('Route',peers(a)[0]['Route'],peers(b)[0]['Route'],flush=True)
    assert all(peers(n)[0]['Route']=='relay' for n in [a,b])
    a.allow(b);b.allow(a);a.start();b.start()
    with ThreadPoolExecutor(2) as pool:
        r=list(pool.map(lambda p:p.job(256,128),[a,b]))
        assert r[0]['image']==r[1]['image'];report('relay_bidirectional',r)
    servers[0].terminate();servers[0].wait()
    wait(lambda:not peers(a) and not peers(b),5);print('Primary loss confirmed')
    wait(lambda:peers(a) and peers(b),35)
    report('backup bundle',b.job(256,128))
    assert peers(b)[0]['Route']=='relay'
    c=node('c',False);d=node('d',False)
    for n in [c,d]:attach(n,bundle)
    join(c,d);wait(lambda:peers(c) and peers(d))
    assert peers(d)[0]['Route']=='loopback'
    print('direct preferred PASS')
    cfg=dict(Role='bundle',Limit=8,MiB=10,Minutes=1,KiBs=512)
    card=c('host-start',cfg);assert card.startswith('grgpu://station/');c('host-stop')
    print('integrated PASS')
    try:import psutil
    except ImportError:psutil=None
    if psutil:report('RSS_MB',[round(psutil.Process(x.pid).memory_info().rss/1e6,2) for x in servers[1:]])
finally:
    for n in nodes:n.stop()
    for x in servers:
        if x.poll()==None:x.terminate();x.wait()
