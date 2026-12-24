# SPDX-License-Identifier: AGPL-3.0-only
# GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · see AUTHORS.md
from mesh import Peer,peers,wait,report
import time,os
import psutil
def sample(node,seconds,condition):
    p=psutil.Process(node.proc.pid)
    def cpu():
        t=p.cpu_times()
        return t.user+t.system
    def traffic():
        s=node()['Traffic']
        return s['TotalIn']+s['TotalOut']
    time.sleep(3)
    before=traffic()
    start=time.monotonic();initial=cpu()
    rss=[]
    for _ in range(seconds):
        time.sleep(1)
        rss.append(p.memory_info().rss)
    elapsed=time.monotonic()-start
    report(condition,dict(seconds=round(elapsed,2),cpu_percent_one_core=round((cpu()-initial)/elapsed*100,3),mean_RSS_MB=round(sum(rss)/seconds/1e6,2),max_RSS_MB=round(max(rss)/1e6,2),libp2p_bytes=traffic()-before))
start=time.monotonic()
a=Peer('a')
b=None
try:
    report('startup_to_first_authenticated_status_ms',round((time.monotonic()-start)*1000))
    report('hardware',a()['Self']['HW'])
    sample(a,20,'disconnected')
    b=Peer('b','-connect',a.addr)
    wait(lambda:peers(a))
    a.start()
    time.sleep(8)
    sample(a,40,'connected_one_peer_provider_idle')
finally:
    a.stop()
    if b:b.stop()
