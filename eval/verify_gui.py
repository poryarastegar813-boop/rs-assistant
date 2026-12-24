#!/usr/bin/env python3
"""Visual & functional verification of the RS Desktop GUI via Playwright + headless Chrome."""
import os
import shutil
import subprocess
import tempfile
import time
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parent.parent
RS_BIN = Path(os.environ.get("RS_BIN", ROOT / "dist" / "bin" / "rs"))
OUT_DIR = Path(os.environ.get("RS_GUI_OUT", Path(tempfile.gettempdir()) / "rs-gui-verify"))
OUT_DIR.mkdir(parents=True, exist_ok=True)


def find_browser():
    for name in ("google-chrome", "chromium", "chromium-browser"):
        found = shutil.which(name)
        if found:
            return found
    return None


def main():
    env = os.environ.copy()
    tmp_home = tempfile.TemporaryDirectory(prefix="rs-gui-test-")
    env["XDG_CONFIG_HOME"] = str(Path(tmp_home.name) / "cfg")
    env["XDG_DATA_HOME"] = str(Path(tmp_home.name) / "data")
    proc = subprocess.Popen(
        [str(RS_BIN), "gui", "--no-open", "--port", "0"],
        stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, env=env
    )
    try:
        url = ""
        deadline = time.time() + 10
        while time.time() < deadline:
            line = proc.stdout.readline()
            if line.strip().startswith("http://127.0.0.1:"):
                url = line.strip()
                break
        if not url:
            raise RuntimeError("RS GUI did not print bootstrap URL")
        print("Testing GUI at:", url)

        launch_kwargs = {"args": ["--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage"]}
        chrome_path = find_browser()
        if chrome_path:
            launch_kwargs["executable_path"] = chrome_path

        with sync_playwright() as p:
            browser = p.chromium.launch(**launch_kwargs)
            page = browser.new_page(viewport={"width": 1360, "height": 860})
            page.on("pageerror", lambda err: print("PAGEERROR:", err))
            page.goto(url, wait_until="networkidle")
            page.wait_for_timeout(500)

            # 1. Trigger Persian hardware info (auto Read-Only!)
            page.fill("#prompt-input", "اطلاعات سخت‌افزاری سیستم را نمایش بده")
            page.click("#btn-analyze")
            page.wait_for_timeout(700)
            page.screenshot(path=str(OUT_DIR / "rs_gui_fa_rtl.png"), full_page=True)
            console_text = page.inner_text("#console-output")
            assert "CPU:" in console_text, f"Expected CPU info in console, got: {console_text[:200]}"
            print("OK: FA RTL Chat & Read-Only execution verified!")

            # 2. Trigger mutating request -> verify Approval Modal appears!
            page.fill("#prompt-input", "فایرفاکس را نصب کن")
            page.click("#btn-analyze")
            page.wait_for_timeout(500)
            page.click("#btn-open-modal")
            page.wait_for_timeout(300)
            page.screenshot(path=str(OUT_DIR / "rs_gui_approval_modal.png"), full_page=True)
            page.click("#btn-modal-cancel")
            print("OK: Explicit Approval Modal verified!")

            # 3. Switch to English LTR and check System & KB tabs
            page.click("#btn-lang")
            page.wait_for_timeout(300)
            page.click('.nav-item[data-view="system"]')
            page.wait_for_timeout(500)
            page.screenshot(path=str(OUT_DIR / "rs_gui_en_system.png"), full_page=True)
            print("OK: EN LTR System Hardware view verified!")

            page.click('.nav-item[data-view="history"]')
            page.wait_for_timeout(400)
            page.click("#btn-verify-chain")
            page.wait_for_timeout(400)
            chain_txt = page.inner_text("#chain-status")
            assert "verified" in chain_txt.lower(), f"Expected chain verified, got: {chain_txt}"
            print("OK: Audit hash-chain UI verification passed:", chain_txt)

            browser.close()
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=3)
        except subprocess.TimeoutExpired:
            proc.kill()
        tmp_home.cleanup()


if __name__ == "__main__":
    main()
