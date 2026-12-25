# SPDX-License-Identifier: AGPL-3.0-only
# GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · see AUTHORS.md
from mesh import Peer,wait,peers
from playwright.sync_api import sync_playwright
import sys
a=Peer('a')
b=Peer('b','-connect',a.addr)
try:
    a.allow(b);b.allow(a);b.start()
    wait(lambda:peers(a))
    with sync_playwright() as pw:
        br=pw.chromium.launch(executable_path=sys.argv[2],args=['--no-sandbox','--enable-unsafe-webgpu','--enable-unsafe-swiftshader','--use-angle=swiftshader','--enable-features=Vulkan'])
        p=br.new_page(viewport={'width':1400,'height':920})
        p.on('pageerror',lambda e:print('ERROR',e))
        p.on('console',lambda msg:print(msg.type,msg.text[:120]) if msg.type=='error' else None)
        p.add_init_script("localStorage.lang='el'");p.goto(a.url[:-4]+'#'+a.token)
        p.wait_for_selector('#metrics b')
        p.click('#start');p.click('#ok');p.wait_for_selector('#stop:enabled')
        p.click('#pause');p.wait_for_selector('#pause:text("Συνέχεια")')
        p.click('#pause');p.click('#create');p.click('#ok')
        p.wait_for_selector('#recent img')
        p.click('[data-tab=all]');p.wait_for_selector('#rows td')
        p.screenshot(path='/tmp/ui.png')
        import json
        p.add_style_tag(content='#swarm,#network,#con,#rows td:first-child,#rows td:nth-child(3),#rows td:nth-child(4),#recent b{visibility:hidden}')
        p.screenshot(path='/tmp/greek.png',full_page=True)
        p.click('#lang');p.click('[data-tab=peers]')
        p.screenshot(path='/tmp/english.png',full_page=True)
        p.click('#infra');p.wait_for_selector('#cards');p.screenshot(path='/tmp/infra.png');p.click('#offer');p.wait_for_selector('#privateCard');p.click('#endoffer');p.wait_for_selector('#offer:enabled');p.click('#close')
        p.click('#invite');p.click('#ok');p.wait_for_selector('#ticket')
        assert p.input_value('#ticket') and p.locator('#inside textarea').first.input_value()==a.id
        p.click('#close');p.click('#more');p.click('#retract');p.click('#more')
        p.click('#acl');p.wait_for_selector('#pick');p.click('#close')
        p.click('#lab');p.click('#alltests');p.wait_for_selector('#progressTest:text("Power")',timeout=40000)
        data=p.input_value('#review')
        for x in [a.id,b.id,a.token,b.token,'127.0.0.1','grgpu://']:assert x not in data
        obj=json.loads(data)
        assert obj['results']['Direct']['status']=='PASS' and obj['results']['Verification']['status']=='PASS',obj
        open('/tmp/report.json','w').write(data)
        p.screenshot(path='/tmp/center.png')
        for f in ['json','csv','html','md','txt']:
            p.select_option('#format',f)
            with p.expect_download() as dl:p.click('#export')
            assert dl.value.path().stat().st_size>100
        print('Test Center and five exports PASS')
        p.click('#close');p.click('#rate');p.locator('.answer').first.select_option('4');assert 'Installation' in p.input_value('#review')
        p.click('#close');p.click('#lang')
        p.click('#stop');p.click('#theme');p.click('#lang')
        p.set_viewport_size(dict(width=390,height=844))
        p.click('[data-tab=peers]')
        p.screenshot(path='/tmp/mobile.png',full_page=True)
        assert p.evaluate("document.documentElement.scrollWidth<=innerWidth")
        print('GUI PASS')
        p.click('#gl');p.wait_for_selector('#gpuReport:text("PASS")');print('GL test:',p.inner_text('#gpuReport'));p.click('#test')
        p.wait_for_timeout(2500)
        result=p.inner_text('#gpuReport')
        print('adapter test:',result,flush=True)
        if 'PASS' in result:
            p.on('dialog',lambda dialog:dialog.accept())
            p.select_option('#engine','webgpu')
            p.click('#start');p.click('#ok')
            p.wait_for_selector('#stop:enabled')
            import concurrent.futures
            with concurrent.futures.ThreadPoolExecutor(1) as pool:
                f=pool.submit(b.job,256,256)
                for _ in range(160):
                    if f.done():break
                    p.wait_for_timeout(100)
                print('browser compute',f.result(timeout=2))
        br.close()
finally:a.stop();b.stop()
