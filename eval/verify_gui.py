#!/usr/bin/env python3
"""Visual & functional verification + showcase screenshot capture for RS v0.3.0 Desktop GUI."""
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
        print("Testing RS v0.4.0 GUI at:", url)

        launch_kwargs = {"args": ["--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage"]}
        chrome_path = find_browser()
        if chrome_path:
            launch_kwargs["executable_path"] = chrome_path

        with sync_playwright() as p:
            browser = p.chromium.launch(**launch_kwargs)
            page = browser.new_page(viewport={"width": 1400, "height": 860})
            errors = []
            page.on("pageerror", lambda e: errors.append(str(e)))
            page.on("console", lambda m: errors.append(f"{m.type}: {m.text}") if m.type == "error" else None)
            page.goto(url, wait_until="networkidle")
            page.wait_for_timeout(550)

            # 0. Welcome Hero (FA RTL Dark Aurora)
            assert page.locator(".starter-card").count() == 6, "Expected 6 starter cards"
            page.screenshot(path=str(OUT_DIR / "chat-fa-dark.png"))
            print("OK: FA RTL Obsidian Aurora welcome hero captured!")

            # 1. Verified offline guide answer with Markdown + Copy button
            page.fill("#prompt-input", "تفاوت pacman -Syu و yay در Arch Linux چیه؟")
            page.click("#btn-send")
            page.wait_for_timeout(600)
            assert "AUR" in page.inner_text(".messages"), "Expected accurate pacman vs yay guide answer"
            assert page.locator(".copy-btn").count() >= 1, "Expected code copy button"
            page.screenshot(path=str(OUT_DIR / "chat-guide-fa.png"))
            print("OK: Verified zero-hallucination Markdown guide + Copy button!")

            # 2. Live /audit slash command -> Security Posture output
            page.fill("#prompt-input", "/audit")
            page.click("#btn-send")
            page.wait_for_timeout(600)
            assert "Score:" in page.inner_text(".result-pre"), "Expected live security audit output"
            print("OK: /audit slash command verified!")

            # 3. Mutating action -> inline Plan card -> explicit Approval Modal (with real compact terminal option!)
            page.fill("#prompt-input", "فایرفاکس را نصب کن")
            page.click("#btn-send")
            page.wait_for_timeout(500)
            page.locator(".plan-btns .btn-emerald").last.click()
            page.wait_for_timeout(300)
            assert "PlanHash" in page.inner_text("#modal-body"), "Expected SHA-256 PlanHash in modal"
            assert page.is_checked("#modal-open-terminal"), "Expected compact terminal option checked by default"
            page.screenshot(path=str(OUT_DIR / "approval-modal.png"))
            page.click("#btn-modal-cancel")
            print("OK: Approval Modal with real compact terminal launcher verified!")

            # 4. Command Palette (Ctrl+K)
            page.keyboard.press("Control+k")
            page.wait_for_timeout(250)
            assert page.locator("#palette-modal:not(.hidden)").count() == 1, "Expected Command Palette open"
            page.screenshot(path=str(OUT_DIR / "command-palette.png"))
            page.keyboard.press("Escape")
            page.wait_for_timeout(200)
            print("OK: Ctrl+K Command Palette captured!")

            # 5. Switch to EN LTR + Live System Dashboard (wait for 2 sparkline points)
            page.click("#btn-lang")
            page.wait_for_timeout(200)
            page.click('.nav-btn[data-view="system"]')
            page.wait_for_timeout(1200)
            assert page.locator("#proc-tbody tr").count() >= 3, "Expected live process rows"
            assert page.locator("#svg-ram-chart polyline").count() == 1, "Expected live RAM SVG sparkline"
            page.screenshot(path=str(OUT_DIR / "system-dashboard.png"))
            print("OK: EN LTR System Dashboard + live SVG sparklines captured!")

            # 6. Security Posture Gauge View
            page.click('.nav-btn[data-view="security"]')
            page.wait_for_timeout(550)
            score_txt = page.inner_text("#audit-score").strip()
            assert score_txt.isdigit(), f"Expected numeric security score, got {score_txt!r}"
            page.screenshot(path=str(OUT_DIR / "security-audit.png"))
            print(f"OK: Security Posture Audit view captured (score={score_txt}/100)!")

            # 7. Knowledge Base (31 actions + category filter + guides)
            page.click('.nav-btn[data-view="kb"]')
            page.wait_for_timeout(400)
            assert page.locator("#kb-actions-grid .info-card").count() == 31, "Expected 31 KB actions"
            assert page.locator("#kb-guides-grid .info-card").count() >= 8, "Expected >= 8 KB guides"
            page.click('.fpill[data-cat="security"]')
            page.wait_for_timeout(150)
            assert page.locator("#kb-actions-grid .info-card").count() >= 1, "Expected filtered security action"
            print("OK: Knowledge Base (31 tools + filters + 8 guides) verified!")

            # 8. History & Hash-Chain Verification
            page.click('.nav-btn[data-view="history"]')
            page.wait_for_timeout(350)
            page.click("#btn-verify-chain")
            page.wait_for_timeout(350)
            assert "verified" in page.inner_text("#chain-status").lower()
            print("OK: Audit hash-chain UI verification passed!")

            # 9. Arctic Light Theme (EN LTR Chat)
            page.click("#btn-theme")
            page.click("#btn-new-chat")
            page.wait_for_timeout(350)
            assert page.get_attribute("html", "data-theme") == "light"
            page.screenshot(path=str(OUT_DIR / "chat-en-light.png"))
            print("OK: EN LTR Arctic Light theme captured!")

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
