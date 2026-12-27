# SPDX-License-Identifier: AGPL-3.0-only
from mesh import *
import base64
a=Peer('requester','-headless')
b=Peer('provider','-headless','-connect',a.addr)
try:
 wait(lambda:peers(a) and peers(b))
 b.allow(a);b.start(15)
 wait(lambda:a('providers')['providers'])
 for inp in [b'{"n":2,"a":[1,2,3,4],"b":[1,2,3,4]}',b'{"n":2,"a":[2,1,3,4],"b":[1,2,3,4]}']:
  v=dict(to=b.id,credits=True,job=dict(type="matrix-i32-v1",input=base64.b64encode(inp).decode(),seed=7,samples=2000))
  res=a('job-remote',v)
  assert res['verified'] and res['provider']==b.id
  assert hashlib.sha256(base64.b64decode(res['output'])).hexdigest()==res['digest']
  if 'prior' in globals():assert prior['jobId']!=res['jobId'] and prior['digest']!=res['digest']
  prior=res
 print('PASS different matrix inputs same seed and samples have different IDs and digests')
 data=dict(Type="mandelbrot-i32-v1",Size=1024,Iterations=1024,Credits=True,Mode="cpu",Targets=[b.id])
 jid=a('dispatch',data)
 wait(lambda:a()['Job']['Done']>=4,30)
 a('cancel')
 wait(lambda:not a()['Job']['ID'])
 assert any(e['Job']==jid and e['State']=='cancelled' for e in a()['History'])
 before=a()['Minus'];old=a.id
 a.stop()
 a=Peer('requester','-headless','-connect',b.addr)
 assert old==a.id
 wait(lambda:peers(a) and peers(a)[0]['Authorized'])
 assert a('recover',dict(ID=jid))==jid
 wait(lambda:not a()['Job']['ID'],55)
 assert a()['History'][0]['State']=='complete'
 wait(lambda:b()['Plus']==34 and a()['Minus']==34)
 assert len({e['Y'] for e in b()['History'] if e['Job']==jid and e['State']=='credited'})==32
 print('PASS recovered same job across process restart',jid,'before',before,'final totals',a()['Minus'],b()['Plus'])
finally:a.stop();b.stop()
