# SPDX-License-Identifier: AGPL-3.0-only
from playwright.sync_api import sync_playwright
import tempfile,subprocess as sp,sys,os
with tempfile.TemporaryDirectory() as d:
 env=dict(os.environ,DISPLAY='',WAYLAND_DISPLAY='')
 proc=sp.Popen([sys.argv[1],'-dir',d,'-listen','127.0.0.1:0'],stdout=sp.PIPE,env=env)
 try:
    url=proc.stdout.readline().decode().strip().split()[-1]
    with sync_playwright() as pw:
        browser=pw.chromium.launch(executable_path=sys.argv[2],args=['--no-sandbox'])
        p=browser.new_page(viewport=dict(width=1080,height=1030))
        p.goto(url);p.wait_for_selector('#start:enabled')
        p.screenshot(path='/tmp/station.png',full_page=True)
        for role in ['rendezvous','relay','bundle']:
            p.select_option('#role',role);p.click('#start');p.wait_for_selector('#card')
            assert p.input_value('#card').startswith('grgpu://station/')
            p.click('#pause');p.wait_for_selector('#pause:text("Resume")');p.click('#pause')
            p.wait_for_selector('#pause:text("Pause")');p.click('#stop');p.wait_for_selector('#start:enabled')
        p.click('#quit');proc.wait(4)
        print('Station GUI · all roles, pause, resume, stop, quit PASS')
 finally:
    if proc.poll()==None:proc.kill()
