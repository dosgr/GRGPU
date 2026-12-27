# SPDX-License-Identifier: AGPL-3.0-only
"""Test the offline viewer using real FIELD exports from reliability.py --browser."""
from playwright.sync_api import sync_playwright
from pathlib import Path
import tempfile,sys,json
reports=[json.loads(line[6:]) for line in Path(sys.argv[1]).read_text().splitlines() if line.startswith("FIELD ")]
assert len(reports)==2
with tempfile.TemporaryDirectory() as d,sync_playwright() as pw:
 br=pw.chromium.launch(executable_path=str(Path(sys.argv[2]).resolve()),args=['--no-sandbox'])
 page=br.new_page(locale='el-GR');page.set_default_timeout(5000)
 page.goto((Path(__file__).resolve().parents[1]/'CHECK-PAIR.html').as_uri())
 def test(pair,expected):
  paths=[]
  for i,obj in enumerate(pair):
   path=Path(d)/f"{len(list(Path(d).iterdir()))}-{i}.json";path.write_text(json.dumps(obj));paths.append(path)
  page.set_input_files('#files',paths)
  page.locator('#status').filter(has_text=expected).wait_for()
  print("PASS",page.inner_text('#status'))
 test(reports,"Συμφωνία 16/16")
 test([reports[0],reports[0]],'ίδιο peer')
 next(e for e in reports[1]['history'] if e['State']=='sent')['Digest']='bad'
 test(reports,'Ελλιπείς')
 br.close()
