# SPDX-License-Identifier: AGPL-3.0-only
import subprocess as sp
from mesh import *
nodes=[]; servers={}
genesis_binary=str(Path(sys.argv[sys.argv.index('--infra')+1]).resolve()) if '--infra' in sys.argv else binary
def addr(i):return '127.0.0.1:'+str(17741+i*1000)
def boot(i):
 d=base/str(i);d.mkdir(exist_ok=True)
 cfg=dict(name="lab0"+str(i+1),listen=addr(i),health=addr(i)[:-1]+"2",beacon=addr(i)[:-1]+"3",data=str(d/'lab'),peers=[addr(1-i)])
 (d/'infra.json').write_text(json.dumps(cfg))
 servers[i]=subprocess.Popen([genesis_binary,'infra','-config','infra.json'],cwd=d,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
def health(i):
 try:return json.load(opener.open('http://'+addr(i)[:-1]+'2/health',timeout=1))
 except OSError:return {}
def status(p):
 x=p('infra-status')
 print([(n['name'],n['state']) for n in x['nodes'] if n['name'].startswith('lab')],flush=True)
def client(k,i):
 n=Peer.__new__(Peer);nodes.append(n);n.home=base/k;n.home.mkdir(exist_ok=True);(n.home/'session').unlink(missing_ok=True)
 n.proc=subprocess.Popen([binary,'-dir',str(n.home),'-local-only','-headless','-mdns=false']+([] if '--auto' in sys.argv else ['-station-only','-pex=false'])+(['-group-file',str(group)] if '--no-address' in sys.argv else []),stderr=subprocess.DEVNULL)
 wait(lambda:(n.home/'session').exists())
 load(n)
 n('genesis-set',dict(peers=[addr(i),addr(1-i)]))
 return n
def load(n):
 s=json.loads((n.home/'session').read_text());n.url=f"http://127.0.0.1:{s['Port']}/api/";n.token=s['Token'];n.id=n()['Self']['ID']
def stop(i):
 servers[i].terminate();servers[i].wait()
def history(n,jid,state):
 return [h for h in n()['History'] if h['Job']==jid and h['State']==state]
def submit(n,op,payload):
 req=urllib.request.Request(n.url+op,data=json.dumps(payload).encode(),headers={'X-Genesis':n.token})
 with opener.open(req,timeout=70) as r:return json.load(r)
def rejected(n,op,payload):
 try:submit(n,op,payload)
 except urllib.error.HTTPError as e:
  assert e.code==400
  return
 raise AssertionError('unexpected acceptance')
def verify(a,b,jid,size):
 wait(lambda:a()['PendingReceipts']==0,10)
 got=history(a,jid,'verified')
 sent=history(b,jid,'sent')
 paid=history(b,jid,'credited')
 assert len(got)==len(sent)==len(paid)==size//32,(len(got),len(sent),len(paid))
 assert all(x['Peer']==b.id for x in got) and all(x['Peer']==a.id for x in sent+paid)
 assert sorted((x['Y'],x['Digest']) for x in got)==sorted((x['Y'],x['Digest']) for x in sent)
 assert len(set(x['Y'] for x in got))==size//32
 assert len(history(a,jid,'complete'))==1
 accepted=history(b,jid,'accepted')
 final=history(a,jid,'complete')[0]
 assert hashlib.sha256(a('output',{'ID':jid})).hexdigest()==final['Digest']
 assert sorted(e['Y'] for e in paid)==sorted(e['Y'] for e in got)==list(range(0,size,32))
 paths=[e.get('Route') for e in got]
 print('verified stream routes',paths)
 if '--auto' in sys.argv:
  assert all(r in ('loopback','relay') for r in paths)
 else:
  assert all(r=='relay' for r in paths)
 def active(n):return [e['name'] for e in n('infra-status')['nodes'] if e['state']=='active-relay']
 print(json.dumps(dict(job=jid,requester=a.id,provider=b.id,assigned=len(accepted),completed=len(got),verified=True,sha256=final['Digest'],activeAtEnd=[active(a),active(b)],minus=a()['Minus'],plus=b()['Plus'],events=got+sent+paid+accepted+[final])))
 print('verified',jid,'provider',b.id,'tiles',len(got),'retry',len(history(a,jid,'retry')),flush=True)
def simple(a,b):
 req=dict(job=dict(type='mandelbrot-i32-v1',width=256,height=128),to=b.id,credits=True,requestId=os.urandom(16).hex())
 try:r=submit(a,'job-remote',req)
 except urllib.error.HTTPError as ex:
  print('job-remote failure',ex.code,ex.read()[:200],a.id,b.id)
  print('after error',a('providers'),b('providers'))
  raise
 assert r['verified'] and r['jobId']==req['requestId'] and r['provider']==b.id
 assert r['digest']=='7c525e657c72470eabf76cdab38d6a1d40f9c3317dd94b52f81799245869a17d'
 assert r==submit(a,'job-remote',req)
 verify(a,b,r['jobId'],256)
 req['job']['height']=256
 rejected(a,'job-remote',req)
 print('PASS duplicate request and conflicting request ID')
def ui_pair(a,b):
 from playwright.sync_api import sync_playwright
 with sync_playwright() as pw:
  br=pw.chromium.launch(executable_path=str(Path(sys.argv[sys.argv.index('--browser')+1]).resolve()),args=['--no-sandbox'])
  left,right=[br.new_page(locale='en-US') for _ in range(2)]
  for page,n in [(left,a),(right,b)]:
   page.set_default_timeout(37000)
   page.goto(n.url[:-4]+'#'+n.token)
  left.click('#invite')
  assert not left.is_checked('#autoHost')
  left.fill('#target',b.id);left.click('#ok')
  code=left.input_value('#ticket')
  assert code.startswith('grgpu://invite/')
  right.click('#join');right.fill('#peer',a.id);right.fill('#link',code);right.click('#ok')
  right.locator('#network').filter(has_text=a()['Group']).wait_for()
  assert len(right.context.pages)==1
  br.close()
  print("PASS pair on both dashboards, default options, same tab")
def live(a,b):
 from playwright.sync_api import sync_playwright
 with sync_playwright() as pw:
  br=pw.chromium.launch(executable_path=str(Path(sys.argv[sys.argv.index('--browser')+1]).resolve()),args=['--no-sandbox'])
  page=br.new_page(locale='en-US');page.set_default_timeout(12000)
  errors=[];page.on('pageerror',lambda e: errors.append(str(e)))
  page.goto(a.url[:-4]+'#'+a.token)
  page.click('#a6job')
  provider=br.new_page(locale='en-US')
  provider.set_default_timeout(12000)
  provider.goto(b.url[:-4]+'#'+b.token)
  provider.check('#credits')
  provider.click('#start');provider.click('#ok')
  wait(lambda:b()['Self']['Mode']=='on')
  page.locator('#jobNote').filter(has_text='grant CPU').wait_for()
  assert not a('providers')['providers']
  provider.click('#acl');provider.select_option('#pick',a.id)
  assert provider.input_value('#peerid')==a.id
  provider.select_option('#scope','cpu');provider.click('#ok')
  provider.locator('#modal').wait_for(state='hidden')
  assert a('providers')['providers'][0]['id']==b.id
  page.select_option('#jobWhere',b.id)
  b('revoke',dict(ID=a.id))
  assert not a('providers')['providers']
  wait(lambda:page.input_value('#jobWhere')=='',10)
  rejected(a,'job-remote',dict(to=b.id,job=dict(type="mandelbrot-i32-v1",width=256,height=128)))
  b.allow(a)
  page.select_option('#jobWhere',b.id)
  page.check('#remoteCredits');page.click('#ok')
  page.locator('#a6status').filter(has_text=b.id).wait_for()
  jid=next(e['Job'] for e in a()['History'] if e['State']=='complete')
  verify(a,b,jid,256)
  page.click('#acl');page.select_option('#pick',b.id)
  page.select_option('#scope','cpu');page.click('#ok')
  page.locator('#modal').wait_for(state='hidden')
  page.check('#credits');page.click('#start');page.click('#ok')
  wait(lambda:a()['Self']['Mode']=='on')
  provider.click('#a6job');provider.select_option('#jobWhere',a.id)
  provider.check('#remoteCredits');provider.click('#ok')
  provider.locator('#a6status').filter(has_text=a.id).wait_for()
  reverse=next(e['Job'] for e in b()['History'] if e['State']=='complete')
  assert reverse!=jid
  verify(b,a,reverse,256)
  assert a()['Minus']==b()['Plus']==b()['Minus']==a()['Plus']==8
  print("PASS two dashboard submissions, opposite directions, credits 8/8")
  for n,page in [(a,page),(b,provider)]:
   with page.expect_download() as dl:page.click('#fieldReport')
   raw=dl.value.path().read_text()
   evidence=json.loads(raw)
   assert evidence['self']==n.id and n.token not in raw and 'Secret' not in raw
   assert len([e for e in evidence['history'] if e['Job']==jid and e['State']==('verified' if n==a else 'sent')])==8
   print('FIELD',raw.replace('\n',''))
  assert not errors,errors
  print('PASS open modal + grant/revoke/regrant, explicit job, both exports')
  br.close()

def run():
 boot(0);boot(1)
 wait(lambda:all(health(i).get('peers') and servers[i].poll() is None for i in (0,1)))
 oldid=health(0)['id']
 a=client('a',0);b=client('b',0 if '--same' in sys.argv else 1)
 wait(lambda:all(n('alpha6')['mesh'] for n in nodes))
 status(a);status(b)
 if '--no-address' in sys.argv:
  assert a()['Group']==b()['Group']
  t=time.monotonic()
  b.allow(a);b.start()
  wait(lambda:a('providers')['providers'],35)
  print('discovery from permission without address',round(time.monotonic()-t,3))
  simple(a,b)
  if '--outage' in sys.argv:
   original=[health(i)['id'] for i in (0,1)]
   for i in (0,1):stop(i)
   wait(lambda:all(not n('alpha6')['mesh'] for n in nodes),15)
   wait(lambda:all(not n('providers')['providers'] for n in nodes),12)
   time.sleep(3)
   t=time.monotonic()
   for i in (0,1):boot(i)
   wait(lambda:all(health(i).get('peers') for i in (0,1)))
   assert original==[health(i)['id'] for i in (0,1)]
   wait(lambda:a('providers')['providers'],40)
   print('recovery after both lab relays offline',round(time.monotonic()-t,3))
   simple(a,b)
   assert a()['Minus']==b()['Plus']==16
  return
 old=b.token;url=b.url
 t=time.monotonic()
 if '--browser' in sys.argv:ui_pair(a,b)
 else:
  ticket=a('code',dict(Seconds=120,Host=False))
  submit(b,'meet',dict(ID=a.id,Code=ticket['Code']))
 wait(lambda:json.loads((b.home/'session').read_text())['Token']!=old)
 load(b)
 assert url==b.url and a()['Group']==b()['Group']
 wait(lambda:all(peers(n) and peers(n)[0]['Route']=='relay' for n in nodes),25)
 print('paired and discovered',round(time.monotonic()-t,3),'stable dashboard port, rotated token, relay both sides')
 assert not a('providers')['providers']
 rejected(a,'job-remote',dict(to=b.id,job=dict(type='mandelbrot-i32-v1',width=256,height=128)))
 if '--browser' in sys.argv:
  live(a,b)
  return
 if '--restart' in sys.argv:
  for x,y in [(a,b),(b,a)]:
   assert y.id in (x.home/('contacts-'+x()['Group'])).read_text().split()
  b.allow(a);b.start();simple(a,b)
  t=time.monotonic();prior=b.id;b.stop();nodes.remove(b)
  wait(lambda:not a('providers')['providers'],15)
  b=client('b',1);assert b.id==prior
  b.start();wait(lambda:a('providers')['providers'],35)
  print('reconnection after restart',round(time.monotonic()-t,3))
  simple(a,b);assert a()['Minus']==b()['Plus']==16
  return
 b.allow(a);b.start(20);a.allow(b);a.start()
 wait(lambda:all(n('providers')['providers'] for n in nodes))
 simple(a,b);simple(b,a)
 assert a()['Minus']==b()['Plus']==b()['Minus']==a()['Plus']==8
 req=dict(Type='mandelbrot-i32-v1',Mode='cpu',Size=1024,Iterations=1024,Credits=True,Targets=[b.id],requestId=os.urandom(16).hex())
 jid=a('dispatch',req);assert jid==a('dispatch',req)
 wait(lambda:len(history(a,jid,'verified'))>=2)
 assert a()['Job']['ID']==jid
 t=time.monotonic();stop(0)
 print('terminated lab01 during',jid,flush=True)
 wait(lambda:not a()['Job']['ID'],55)
 print('remaining time incl. computation',round(time.monotonic()-t,3))
 verify(a,b,jid,1024)
 assert a()['Minus']==b()['Plus']==40
 assert a('dispatch',req)==jid
 rejected(a,'recover',{'ID':jid})
 simple(b,a)
 assert b()['Minus']==a()['Plus']==16
 status(a);status(b)
 boot(0);wait(lambda:health(0).get('peers') and health(1).get('peers'))
 assert health(0)['id']==oldid
 print('PASS in-flight loss, no duplicate execution or charge, reverse work, stable Genesis identity')

try:run()
finally:
 for n in nodes:
  if hasattr(n,'url'):n.stop()
  else:n.proc.kill();n.proc.wait()
 for i in servers:stop(i)
