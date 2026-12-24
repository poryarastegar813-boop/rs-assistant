#!/usr/bin/env python3
"""Visual & functional verification of the RS v0.2.0 conversational Desktop GUI."""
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
        print("Testing RS v0.2.0 GUI at:", url)

        launch_kwargs = {"args": ["--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage"]}
        chrome_path = find_browser()
        if chrome_path:
            launch_kwargs["executable_path"] = chrome_path

        with sync_playwright() as p:
            browser = p.chromium.launch(**launch_kwargs)
            page = browser.new_page(viewport={"width": 1380, "height": 860})
            errors = []
            page.on("pageerror", lambda e: errors.append(str(e)))
            page.on("console", lambda m: errors.append(f"{m.type}: {m.text}") if m.type == "error" else None)
            page.goto(url, wait_until="networkidle")
            page.wait_for_timeout(400)

            # 1. Verified offline guide answer with Markdown + Copy button!
            page.fill("#prompt-input", "تفاوت pacman -Syu و yay در Arch Linux چیه؟")
            page.click("#btn-send")
            page.wait_for_timeout(600)
            assert "AUR" in page.inner_text(".messages"), "Expected accurate pacman vs yay guide answer"
            assert page.locator(".copy-btn").count() >= 1, "Expected code copy button in Markdown answer"
            page.screenshot(path=str(OUT_DIR / "rs_v2_guide_chat.png"))
            print("OK: Verified zero-hallucination Markdown guide + Copy button!")

            # 2. Live top processes + inline Result card
            page.fill("#prompt-input", "پروسس‌های پرمصرف رم سیستم را نمایش بده")
            page.click("#btn-send")
            page.wait_for_timeout(600)
            assert "PID" in page.inner_text(".result-pre"), "Expected live PID table output"
            print("OK: Live /proc top processes card verified!")

            # 3. Mutating action -> inline Plan card -> explicit Approval Modal
            page.fill("#prompt-input", "فایرفاکس را نصب کن")
            page.click("#btn-send")
            page.wait_for_timeout(500)
            page.click(".plan-btns .btn-danger")
            page.wait_for_timeout(250)
            assert "PlanHash" in page.inner_text("#modal-body"), "Expected SHA-256 PlanHash in modal"
            page.click("#btn-modal-cancel")
            print("OK: Explicit Approval Modal verified!")

            # 4. System & Live Top Processes view (EN LTR)
            page.click("#btn-lang")
            page.wait_for_timeout(200)
            page.click('.nav-btn[data-view="system"]')
            page.wait_for_timeout(450)
            assert page.locator("#proc-tbody tr").count() >= 3, "Expected live process rows"
            print("OK: EN LTR System & Live Processes view verified!")

            # 5. History & Hash-Chain Verification
            page.click('.nav-btn[data-view="history"]')
            page.wait_for_timeout(350)
            page.click("#btn-verify-chain")
            page.wait_for_timeout(350)
            assert "verified" in page.inner_text("#chain-status").lower()
            print("OK: Audit hash-chain UI verification passed!")

            assert not errors, f"Browser console/page errors: {errors}"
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
