# SPDX-License-Identifier: AGPL-3.0-only
# GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
"""Explicit software integration suite. Run with Linux executable and Chrome headless shell."""
from mesh import Peer,peers,wait,base
import subprocess
from playwright.sync_api import sync_playwright
import hashlib,sys,time,json
class MonitorPeer(Peer):
 def __call__(self,op='status',v={}):
  try:return super().__call__(op,v)
  except ConnectionResetError:
   if op!='status':raise
   print('status reset, single read retry',flush=True)
   return super().__call__(op,v)
nodes=[]
server=None
def setup_station():
 global server,card
 d=base/'station';d.mkdir()
 server=subprocess.Popen([sys.argv[3],'-role','bundle','-dir',str(d),'-listen','127.0.0.1:0'],stdout=subprocess.DEVNULL)
 wait(lambda:(d/'station.card').exists())
 card=(d/'station.card').read_text()
def node(*args):
 if server:args=('-station-only','-mdns=false','-pex=false')
 n=MonitorPeer(str(len(nodes)),*args);nodes.append(n)
 if server:n('stations',dict(Cards=card))
 return n
def job(mode,size=512,k=256):
 id=a('dispatch',dict(Type='mandelbrot-i32-v1',Size=size,Iterations=k,Mode=mode))
 wait(lambda:not a()['Job']['ID'],60)
 h=[e for e in a()['History'] if e['Job']==id]
 assert h[0]['State']=='complete',h[0]['State']
 b=a('output',dict(ID=id))
 assert hashlib.sha256(b).hexdigest()==h[0]['Digest']
 tiles=[e for e in h if e['State']=='verified']
 engines=sorted(set(e['Engine'] for e in tiles))
 assert len(set(e['Y'] for e in tiles))==len(tiles)==size//32
 if mode in ['webgpu','webgl2']:assert engines==[mode]
 print(mode,engines,len(tiles),h[0]['MS'],flush=True)
 return b,engines
def launch(n,engine):
 p=browser.new_page()
 p.on('dialog',lambda dialog:dialog.accept())
 p.on('pageerror',lambda e:print('pageerror',e.name))
 p.goto(n.url[:-4]+'#'+n.token)
 p.wait_for_selector('#metrics b')
 p.select_option('#engine',engine)
 p.evaluate("document.getElementById('duty').value=100")
 p.click('#start');p.click('#ok')
 p.wait_for_timeout(1700)
 print(engine,p.inner_text('#gpuReport'),p.locator('#modalErr').text_content(),flush=True)
 p.wait_for_selector('#stop:enabled',timeout=8000)
 assert n()['GPUState']['Adapter']=='software'
 return p
try:
 if len(sys.argv)>3:setup_station()
 a=node()
 with sync_playwright() as pw:
  browser=pw.chromium.launch(executable_path=sys.argv[2],args=['--no-sandbox','--enable-unsafe-webgpu','--enable-unsafe-swiftshader','--use-angle=swiftshader','--enable-features=Vulkan'])
  ref=job('local')[0]
  pairs=[]
  for engine in ['webgl2','webgpu']:
   b=node('-connect',a.addr)
   b('grant',dict(ID=a.id,Seconds=900,Engine=engine))
   p=launch(b,engine)
   pairs.append((p,b,engine))
   wait(lambda:any(i['ID']==b.id and i['Mode']=='on' and i['Engine']==engine and i['Authorized'] for i in peers(a)))
   assert job(engine)[0]==ref
   p.click('#pause');p.wait_for_timeout(500)
   assert b()['Reason']=='manual'
   p.click('#pause');p.wait_for_timeout(1600)
   assert b()['Self']['Mode']=='on'
   p.evaluate("Object.defineProperty(document,'hidden',{value:true,configurable:true})")
   assert job(engine)[0]==ref
  cpu=node('-connect',a.addr);cpu.allow(a);cpu.start()
  wait(lambda:len([v for v in peers(a) if v['Mode']=='on' and v['Authorized']])==3)
  if server:
   assert all(v['Route']=='relay' for v in peers(a))
   print('Station forced relay PASS')
  for m in ['remote','hybrid']:
   result,kinds=job(m)
   assert result==ref and set(kinds)=={'cpu','webgl2','webgpu'}
  browser.new_page().bring_to_front()
  start=time.monotonic()
  count=0
  while time.monotonic()-start<65:
   for p,b,engine in pairs:
    assert b()['Self']['Mode']=='on'
    assert job(engine)[0]==ref
    count+=1
   time.sleep(2)
  print('soak PASS',count,round(time.monotonic()-start,1),flush=True)
  for p,b,engine in pairs:
   # Explicit device/context loss inside the real software adapter.
   w=p.workers[-1]
   if engine=='webgl2':w.evaluate("gl.getExtension('WEBGL_lose_context').loseContext()")
   else:w.evaluate('gpuDevice.destroy()')
   wait(lambda:b()['Reason']==('context-lost' if engine=='webgl2' else 'device-lost'),12)
   p.evaluate('refresh()');p.click('#pause');p.wait_for_timeout(2000)
   assert b()['Self']['Mode']=='on'
   print('loss recovery PASS',engine)
   p.evaluate('provider.worker.terminate()')
   wait(lambda:b()['Reason']=='heartbeat-timeout',14)
   p.evaluate('refresh()')
   p.click('#pause');p.wait_for_timeout(1600)
   assert b()['Self']['Mode']=='on'
   assert job(engine)[0]==ref
   with p.expect_download() as info:p.click('#gpuExport')
   data=info.value.path().read_text()
   assert 'heartbeat-timeout' in data
   for secret in [a.id,b.id,b.token,a.token,'127.0.0.1','grgpu://','Lease']:assert secret not in data
   p.click('#stop');p.wait_for_timeout(500)
   assert b()['Self']['Mode']=='off'
   print('recovery, export, stop PASS',engine,flush=True)
  browser.close()
finally:
 for n in nodes:
  if n.proc.poll()!=None:print("unexpected exit",n.proc.returncode)
 for n in nodes:n.stop()
 if server:server.terminate();server.wait()
