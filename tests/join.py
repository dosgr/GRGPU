# SPDX-License-Identifier: AGPL-3.0-only
# GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · see AUTHORS.md
from mesh import binary,base,wait
import subprocess as sp, json, time
args=lambda k:[binary,'-dir',str(base/k)]
def cmd(k,*actions,data=None):
    return sp.check_output(args(k)+list(actions),input=data)
def status(k):return json.loads(cmd(k,'status'))
nodes=[]
try:
    for name in ['a','b']:
        nodes.append(sp.Popen(args(name)+['-local-only'],stderr=sp.DEVNULL))
        wait(lambda:(base/name/'session').exists())
    assert status('a')['Group']!=status('b')['Group']
    before=(base/'b'/'session').read_bytes()
    def reject(ticket,code=None):
        r=sp.run(args('b')+['join','-'],input=ticket,capture_output=True)
        assert r.returncode!=0
        if code:assert code.encode() in r.stderr
    def issue(**kw):return cmd('a','invite','-',data=json.dumps(kw).encode())
    reject(b'{"Link":"broken"}','FORMAT')
    reject(issue(ID=status('a')['Self']['ID']),'ID')
    t=issue(Seconds=1);time.sleep(1.2);reject(t,"EXPIRED")
    t=issue(Seconds=60);cmd('a','retract');reject(t,'ROUTE')
    t=issue(Seconds=60);issue(Seconds=90);reject(t,'ROUTE')
    good=issue(ID=status('b')['Self']['ID'])
    assert b'Group' not in good
    import base64
    link=json.loads(good)['Link'];data=json.loads(base64.urlsafe_b64decode(link.split('/')[-1]+'==='))
    data['Expires']+=2
    reject(json.dumps(dict(Link='grgpu://invite/'+base64.urlsafe_b64encode(json.dumps(data).encode()).decode().rstrip('='))).encode(),'COPY')
    cmd('b','join','-',data=json.dumps(dict(Link=link[:28]+'\n '+link[28:])).encode())
    wait(lambda:(base/'b'/'session').exists() and (base/'b'/'session').read_bytes()!=before)
    wait(lambda:status('b')['Peers'])
    assert status('a')['Group']==status('b')['Group']
    assert status('b')['Self']['Mode']=='off'
    reject(good);print('PASS: ID restriction, timeout, withdrawal, replay')
    print('PASS: independent private networks, invite, restart, connected with sharing off')
finally:
    for k,node in zip(['a','b'],nodes):
        try:cmd(k,'quit');node.wait(5)
        except Exception:node.kill()
