# SPDX-License-Identifier: AGPL-3.0-only
# GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · see AUTHORS.md
from mesh import Peer,wait,peers,urllib,json,opener
import time
a=Peer('a')
b=Peer('b','-connect',a.addr)
try:
    wait(lambda:peers(a))
    for headers in [{},{'X-Genesis':a.token,'Origin':'https://example.org'},{'X-Genesis':a.token,'Host':'example.org'}]:
        try:opener.open(urllib.request.Request(a.url+'status',data=b'{}',headers=headers));assert False
        except urllib.error.HTTPError as e:assert e.code==403
    b.start(10)
    def grant(scope='cpu',seconds=30):b('grant',dict(ID=a.id,Engine=scope,Seconds=seconds))
    def request():
        a('submit',dict(Type='mandelbrot-i32-v1',Size=1024,Iterations=1024,Credits=False))
    def cancel():
        a('cancel');wait(lambda:not a()['Job']['ID'])
    def denied():
        request();time.sleep(.45);assert not b()['Self']['Busy'] and not any(x['State']=='sent' for x in b()['History']);cancel()
    denied();grant('webgpu');denied();grant(seconds=1);time.sleep(1.1);denied()
    grant();b('block',dict(ID=a.id));denied()
    for op in ['revoke','stop']:
        grant();request();wait(lambda:b()['Self']['Busy']);b(op,dict(ID=a.id));wait(lambda:not b()['Self']['Busy'],2);cancel()
    assert b()['Self']['Mode']=='off'
    print('PASS HTTP token/origin/host, no grant, wrong engine, expiry, block, active revoke, active stop')
finally:a.stop();b.stop()
