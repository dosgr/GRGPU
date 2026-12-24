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
    def reject(ticket):
        r=sp.run(args('b')+['join','-'],input=ticket,capture_output=True)
        assert r.returncode!=0
    def issue(**kw):return cmd('a','invite','-',data=json.dumps(kw).encode())
    reject(issue(ID=status('a')['Self']['ID']))
    t=issue(Seconds=1);time.sleep(1.2);reject(t)
    t=issue(Seconds=60);cmd('a','retract');reject(t)
    good=issue(ID=status('b')['Self']['ID'])
    assert b'Group' not in good
    cmd('b','join','-',data=good)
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
