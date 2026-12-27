from mesh import *
from playwright.sync_api import sync_playwright
nodes=[]
def node(k):
 n=Peer.__new__(Peer);nodes.append(n);n.home=base/k;n.home.mkdir()
 n.proc=subprocess.Popen([binary,'-dir',str(n.home),'-local-only','-headless'],stderr=subprocess.DEVNULL)
 wait(lambda:(n.home/'session').exists())
 load(n);return n
def load(n):
 s=json.loads((n.home/'session').read_text());n.url=f"http://127.0.0.1:{s['Port']}/api/";n.token=s['Token'];n.id=n()['Self']['ID']
try:
 a=node('a');n=node('b')
 old=n.token;url=n.url
 with sync_playwright() as pw:
  br=pw.chromium.launch(executable_path=sys.argv[2],args=['--no-sandbox'])
  p=br.new_page(locale='en-US')
  errors=[];p.on('pageerror',lambda e:errors.append(str(e)))
  p.goto(n.url[:-4]+'#'+n.token)
  p.click('#join',timeout=5000)
  p.fill('#link',a('invite',dict(ID=n.id,Seconds=120))['Link'])
  p.click('#ok')
  wait(lambda:json.loads((n.home/'session').read_text())['Token']!=old)
  load(n);wait(lambda:peers(n))
  assert n()['Group']==a()['Group'] and url==n.url
  p.locator('#network').filter(has_text=n()['Group']).wait_for(timeout=7000)
  assert len(p.context.pages)==1
  print('PASS same tab, same origin, new group and token')
  a.allow(n);a.start()
  wait(lambda:n('providers')['providers'])
  p.click('#a6job')
  assert p.input_value('#jobWhere')==''
  p.click('#ok')
  p.locator('#modalErr').filter(has_text='Choose destination').wait_for(timeout=3000)
  p.select_option('#jobWhere',a.id)
  p.check('#remoteCredits')
  p.click('#ok')
  p.locator('#a6status').filter(has_text=a.id).wait_for(timeout=10000)
  print(p.inner_text('#a6status'))
  assert n()['Minus']==a()['Plus']==8 and len([h for h in a()['History'] if h['State']=='sent'])==8
  print('PASS explicit destination and 8 test credits')
  p.click('#quit')
  p.click('#ok')
  n.proc.wait(5)
  assert n.proc.returncode==0
  assert not errors,errors
  print('PASS shutdown')
  br.close()
finally:
 for n in nodes:n.stop()
