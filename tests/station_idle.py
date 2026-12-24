# SPDX-License-Identifier: AGPL-3.0-only
from pathlib import Path
import tempfile,subprocess as sp,json,psutil,time,sys
for mode in ['relay','rendezvous','bundle']:
 with tempfile.TemporaryDirectory() as d:
    before=time.monotonic()
    p=sp.Popen([sys.argv[1],'-role',mode,'-dir',d,'-listen','127.0.0.1:0'],stdout=sp.DEVNULL)
    try:
        while not Path(d,'station.card').exists():
            time.sleep(.002)
            assert time.monotonic()-before<10
        elapsed=time.monotonic()-before
        proc=psutil.Process(p.pid);proc.cpu_percent()
        time.sleep(8)
        print(mode,json.dumps(dict(start_ms=round(elapsed*1000),idle_seconds=8,RSS_MB=round(proc.memory_info().rss/1e6,2),one_core_percent=proc.cpu_percent())),flush=True)
    finally:p.terminate();p.wait()
