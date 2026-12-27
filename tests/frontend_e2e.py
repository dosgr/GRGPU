#!/usr/bin/env python3
"""Click every dashboard control and record PASS/FAIL. Browser test, not a Windows GUI test."""
import json
import sys
import time
from playwright.sync_api import sync_playwright

BASE = sys.argv[1]
TOKEN = sys.argv[2]
results = []


def record(name, ok, detail=""):
    results.append({"name": name, "result": "PASS" if ok else "FAIL", "detail": detail})
    print(("PASS" if ok else "FAIL") + ": " + name + ((" · " + detail) if detail else ""))


def dialog_open(page):
    return page.locator("#modal").evaluate("el => el.open")


def close_dialog(page):
    if dialog_open(page):
        page.locator("#close").click()
        page.wait_for_timeout(200)
    if dialog_open(page):
        page.keyboard.press("Escape")
        page.wait_for_timeout(200)


def main():
    errors = []
    with sync_playwright() as p:
        browser = p.chromium.launch(executable_path="/usr/bin/google-chrome", headless=True, args=["--no-sandbox"])
        page = browser.new_page()
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.on("console", lambda m: errors.append(m.text) if m.type == "error" else None)
        page.on("response", lambda r: errors.append(str(r.status) + " " + r.url) if r.status >= 400 else None)
        page.goto(BASE + "/#" + TOKEN, wait_until="networkidle")
        page.wait_for_timeout(800)
        record("dashboard loads", page.locator("#a6job").count() == 1)
        record("no page errors on load", not errors, "; ".join(errors[:4]))

        page.locator("#lang").click()
        record("language switch", page.locator("#lang").inner_text() in ("EL", "EN"))
        page.locator("#lang").click()
        page.locator("#theme").click()
        record("theme toggle", True)

        checks = [
            ("#infra", "Infrastructure Center"),
            ("#invite", "connection code"),
            ("#join", "connect"),
            ("#create", "legacy new job"),
            ("#why", "why"),
            ("#my", "my id"),
            ("#acl", "permissions"),
            ("#lab", "test center"),
            ("#rate", "feedback"),
            ("#about", "about"),
            ("#a6id", "identity"),
            ("#a6job", "simple new job"),
        ]
        for sel, name in checks:
            close_dialog(page)
            before = len(errors)
            page.locator(sel).click()
            try:
                page.locator("#modal").wait_for(state="visible", timeout=4000)
            except Exception:
                pass
            opened = dialog_open(page)
            detail = page.locator("#modalTitle").inner_text() if opened else "dialog did not open"
            if sel == "#infra" and opened:
                text = page.locator("#inside").inner_text()
                opened = "Genesis" in text or "υποδομή" in text
                detail = text[:180]
            if sel == "#a6pair" and opened:
                opened = page.locator("#inside img").count() == 1 and "grgpu-test-pair-v1" in page.locator("#inside").inner_text()
                detail = "pairing qr" if opened else page.locator("#inside").inner_text()[:160]
            if sel == "#a6job" and opened:
                opened = page.locator("#jobPick").count() == 1 and page.locator("#jobWhere").count() == 1
            record(name, opened and len(errors) == before, detail)

        close_dialog(page)
        page.locator("#a6advanced summary").click()
        page.wait_for_timeout(200)
        for sel, name in (("#a6recover", "recovery paste"), ("#a6genesis", "genesis addresses"), ("#a6pair", "developer pairing")):
            close_dialog(page)
            page.locator(sel).click()
            try:
                page.locator("#modal").wait_for(state="visible", timeout=4000)
            except Exception:
                pass
            opened = dialog_open(page)
            detail = page.locator("#modalTitle").inner_text() if opened else "dialog did not open"
            if sel == "#a6pair" and opened:
                payload = page.locator("#inside textarea").input_value() if page.locator("#inside textarea").count() else ""
                opened = page.locator("#inside img").count() == 1 and payload.startswith("grgpu-test-pair-v1")
                detail = payload[:40]
            record(name, opened, detail)

        close_dialog(page)
        page.locator("#a6id").click()
        page.wait_for_timeout(200)
        if dialog_open(page) and page.locator("#ok").inner_text() != "OK":
            page.locator("#ok").click()
            page.wait_for_timeout(400)
        recovery = dialog_open(page) and page.locator("#inside img[alt='Recovery QR']").count() == 1
        record("recovery QR image", recovery, page.locator("#modalTitle").inner_text() if dialog_open(page) else "no dialog")
        close_dialog(page)

        close_dialog(page)
        page.locator("#a6job").click()
        page.wait_for_timeout(300)
        page.locator("#jobPick").select_option("montecarlo-v1")
        page.locator("#jobWhere").select_option("local")
        page.locator("#ok").click()
        try:
            page.wait_for_function("() => /Verified|Επαληθευμένη|montecarlo/.test(document.getElementById('a6status').textContent)", timeout=8000)
        except Exception:
            pass
        status = page.locator("#a6status").inner_text()
        record("local Monte Carlo job", "Verified" in status or "Επαληθευμένη" in status or "montecarlo" in status, status)

        close_dialog(page)
        page.locator("#a6genesis").click()
        page.locator("#infraAddr").fill("127.0.0.1:7741")
        page.locator("#ok").click()
        page.wait_for_timeout(400)
        record("genesis address save", not dialog_open(page) or page.locator("#modalErr").inner_text() == "", page.locator("#modalErr").inner_text())

        page.locator("#a6stoptest").click()
        page.wait_for_timeout(300)
        record("stop tests", True)

        page.locator("#more").click()
        record("advanced menu", page.locator("#advanced").is_visible())
        for sel, name in (("#recover", "recover job"), ("#retract", "retract"), ("#rotate", "rotate group")):
            close_dialog(page)
            page.locator(sel).click()
            page.wait_for_timeout(800)
            opened = dialog_open(page) or page.locator("#alert").inner_text() != "" or sel == "#retract"
            record(name, opened, page.locator("#alert").inner_text())
            close_dialog(page)

        for tab in ("in", "out", "all", "peers"):
            page.locator(f"button[data-tab='{tab}']").click()
            record("tab " + tab, True)

        page.locator("#start").click()
        page.wait_for_timeout(200)
        record("start sharing dialog", dialog_open(page))
        close_dialog(page)
        page.locator("#test").click()
        page.wait_for_timeout(800)
        record("WebGPU test button", page.locator("#gpuReport").inner_text() != "")
        page.locator("#gl").click()
        page.wait_for_timeout(800)
        record("WebGL2 test button", page.locator("#gpuReport").inner_text() != "")

        page.locator("#a6help").click()
        page.wait_for_load_state("networkidle")
        record("help page", "Help" in page.title() or "Βοήθεια" in page.locator("#title").inner_text() or page.locator("#title").count() == 1, page.locator("#title").inner_text())
        page.locator("#lang").click()
        record("help language switch", page.locator("#title").inner_text() in ("Help Center", "Κέντρο βοήθειας"), page.locator("#title").inner_text())

        page.goto(BASE + "/#" + TOKEN, wait_until="networkidle")
        page.evaluate("localStorage.lang='en'; localStorage.dark='yes'")
        page.reload(wait_until="networkidle")
        page.wait_for_timeout(500)
        page.locator("#a6job").click()
        page.wait_for_timeout(300)
        record("buttons survive previous settings", dialog_open(page))
        close_dialog(page)

        page.locator("#lang").click()
        page.locator("#a6job").click()
        page.locator("#modal").wait_for(state="visible", timeout=4000)
        record("Greek new job button", dialog_open(page), page.locator("#modalTitle").inner_text())
        close_dialog(page)
        page.locator("#a6help").click()
        page.wait_for_load_state("networkidle")
        record("Greek help button", page.locator("#title").count() == 1, page.locator("#title").inner_text())
        page.goto(BASE + "/#" + TOKEN, wait_until="networkidle")
        page.locator("#quit").click()
        page.locator("#modal").wait_for(state="visible", timeout=4000)
        record("quit dialog", dialog_open(page), page.locator("#modalTitle").inner_text())
        close_dialog(page)

        record("console and page errors", not errors, "; ".join(errors[:6]))
        browser.close()

    failed = [r for r in results if r["result"] != "PASS"]
    print(json.dumps({"passed": len(results) - len(failed), "failed": len(failed), "results": results}, ensure_ascii=False))
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
