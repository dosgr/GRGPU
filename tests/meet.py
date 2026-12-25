# SPDX-License-Identifier: AGPL-3.0-only
# GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · see AUTHORS.md
"""Same-host Station card adoption and ID plus connection-code join."""
from mesh import Peer, base, opener, peers, wait
import json, os, subprocess as sp, sys, time, urllib.error, urllib.request

binary, station_bin = sys.argv[1], sys.argv[2]
nodes, servers = [], []

def station():
    d = base / "station"
    d.mkdir()
    proc = sp.Popen([station_bin, "-dir", str(d), "-role", "bundle", "-listen", "127.0.0.1:0"], stdout=sp.DEVNULL)
    servers.append(proc)
    wait(lambda: (d / "station.card").exists())
    return d / "station.card"

def node(name, card):
    n = Peer.__new__(Peer)
    nodes.append(n)
    n.home = base / name
    n.home.mkdir()
    env = os.environ.copy()
    if card:
        env["GRGPU_STATION_CARD"] = str(card)
    n.proc = sp.Popen([binary, "-dir", str(n.home), "-local-only", "-station-only"], stderr=sp.DEVNULL, env=env)
    wait(lambda: (n.home / "session").exists())
    s = json.loads((n.home / "session").read_text())
    n.url = f"http://127.0.0.1:{s['Port']}/api/"
    n.token = s["Token"]
    n.id = n()["Self"]["ID"]
    return n

def meet(a, b, code):
    old = (b.home / "session").read_bytes()
    req = urllib.request.Request(b.url + "meet", data=json.dumps(dict(ID=a.id, Code=code)).encode(), headers={"X-Genesis": b.token})
    try:
        with opener.open(req, timeout=40) as res:
            res.read()
    except urllib.error.HTTPError as e:
        raise Exception(e.read())
    wait(lambda: (b.home / "session").exists() and (b.home / "session").read_bytes() != old)
    s = json.loads((b.home / "session").read_text())
    b.url = f"http://127.0.0.1:{s['Port']}/api/"
    b.token = s["Token"]
    assert a()["Group"] == b()["Group"]

try:
    card = station()
    a = node("a", card)
    b = node("b", None)
    time.sleep(0.8)
    net = a("network")
    assert net.get("Stations"), "issuer did not adopt local station.card"
    made = a("code", dict(Seconds=120, Host=False))
    assert made["ID"] == a.id and made["Code"].startswith("grgpu://invite/")
    assert made.get("Short"), "short code was not published on the adopted Station"
    meet(a, b, made["Code"])
    wait(lambda: peers(a) and peers(b), 35)
    assert all(peers(n)[0]["Route"] == "relay" for n in [a, b])
    print("full code PASS", peers(a)[0]["Route"], flush=True)

    c = node("c", card)
    d = node("d", card)
    time.sleep(0.8)
    made = c("code", dict(Seconds=120, Host=False))
    meet(c, d, made["Short"])
    wait(lambda: peers(c) and peers(d), 35)
    print("short code PASS", peers(c)[0]["Route"], flush=True)

    e = node("e", None)
    port = 45117
    started = e("host-start", dict(Role="bundle", Listen=f"127.0.0.1:{port}", Limit=8, Minutes=1, MiB=8, KiBs=512))
    assert started.startswith("grgpu://station/")
    host = e("network")["Host"]
    assert host["Port"] == port, host
    e("host-stop")
    print("fixed port PASS", port, flush=True)
finally:
    for n in nodes:
        if n.proc.poll() is None:
            try:
                n("quit")
                n.proc.wait(4)
            except Exception:
                n.proc.kill()
                n.proc.wait()
    for x in servers:
        if x.poll() is None:
            x.terminate()
            x.wait()
