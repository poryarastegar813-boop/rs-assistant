# Changelog

All notable changes to **RS** are documented in this file.

## [0.4.0] - 2026-12-25

### Changed / Added — Real Execution Edition
- **Real Compact Terminal Window Launcher (`internal/executor/terminal.go`):** Approving a command in the GUI now opens a real, compact terminal emulator window (`96×28`) running the exact approved command interactively (native `sudo` password prompt, live colored `pacman`/`apt` output, exit code banner, self-cleaning `0700` script). Auto-detects `kitty`, `alacritty`, `konsole`, `gnome-terminal`, `xfce4-terminal`, `wezterm`, `foot`, `tilix`, `mate-terminal`, `lxterminal`, `xterm`, and Windows Terminal (`wt.exe` on WSL2).
- **Direct 1-Click `Run in Terminal` Button on Plan Cards:** Execute any command plan directly inside a real compact terminal window from the chat UI, plus live `TERMINAL LIVE · <app> · PID <pid>` status badge.
- **Native Interactive CLI TTY Execution (`ExecOptions.Interactive`):** `rs ask` and `rs chat` attach `stdin`/`stdout`/`stderr` directly for `sudo` commands instead of failing with `sudo -n: a password is required`.
- **Practical Defaults (Zero "Simulation" Friction):**
  - `allow_privilege_action` now defaults to **`true`** (approved `sudo` commands actually run!).
  - `open_terminal_on_approve` defaults to **`true`** (toggleable in Approval Modal & Security Settings).
  - `require_phrase_high_risk` defaults to **`false`** (1-click confirmation by default; forced `CONFIRM` phrase remains available via toggle or `Paranoid` profile).
  - Automatically includes `/mnt` in default `allowed_roots` when present (WSL2 Windows drive access out of the box).
- **Graceful Headless Fallback:** If no graphical terminal emulator or display server exists, RS transparently falls back to direct execution with a clear tip.

## [0.3.0] - 2026-12-25

### Added
- **Local Security Posture Auditor (`sys.security.audit` & `rs security-audit`):** Pure-Go, zero-shell read-only security scorer (`0–100`, Grade `A–D`) inspecting kernel hardening (`randomize_va_space`, `kptr_restrict`, `dmesg_restrict`, `rp_filter`), `~/.ssh` and RS config permissions, non-loopback listening TCP ports from `/proc/net/tcp`, SSH `PermitRootLogin`, offline mode, and RS SHA-256 audit hash-chain integrity.
- **Expanded Action Engine (25 → 31 real shell-free typed actions):** Added `sys.security.audit`, `sys.startup.info`, `net.dns.check`, `net.connections`, `storage.largest` (traversal-safe top-15 largest files scanner), and `pkg.cache.info` (`pacman`/`apt`/`dnf` cache sizing).
- **Interactive CLI REPL (`rs chat`) & Exportable Diagnostic Reports (`rs report` / `/api/report/export`):** Full interactive terminal assistant with `/slash` commands, approval gates, and one-click secret-redacted Markdown/JSON diagnostic reports.
- **Instant `/slash` Quick Commands & Expanded Offline Guides (6 → 8):** `/audit`, `/procs`, `/ports`, `/conn`, `/dns`, `/wifi`, `/disk`, `/largest`, `/hw`, `/os`, `/power`, `/errors`, `/startup`, `/services`, `/updates`, `/unused`, `/cache`, `/report`, plus new curated EN/FA guides for Linux Security Hardening and Docker vs Podman.
- **Next-Gen "Aurora Glass" Desktop GUI:**
  - Dual handcrafted themes: **Obsidian Aurora (Dark)** and **Arctic Glass (Light)** persisted in `localStorage`.
  - **`Ctrl+K` / `⌘+K` Raycast-style Command Palette** with fuzzy search and keyboard navigation.
  - **Live Pure-SVG Telemetry Sparklines** (rolling RAM % and Load Average) in Resources & Processes view.
  - **Live SVG Security Posture Ring Gauge (`0–100`)** and color-coded `PASS/WARN/INFO` findings dashboard.
  - **6-card Welcome Hero**, quick `/slash` chips above composer, category filter pills + clickable Offline Guides in KB, copy buttons on commands & replies, glass toast notifications, and responsive mobile sidebar drawer.
- **Flagship GitHub Presentation:** Custom obsidian-aurora SVG hero banner (`assets/banner.svg`), real live-captured screenshots (`assets/screenshots/`), architecture Mermaid diagram, and automated binary release workflow (`.github/workflows/release.yml`).

## [0.2.0] - 2026-12-24

### Added
- **Modern Conversational Desktop GUI Redesign:** Bundled offline **Vazirmatn** Persian/Latin `.woff2` webfonts (Regular/Medium/Bold, 156 KB total), persistent multi-turn SQLite conversations sidebar, Claude/ChatGPT-style floating composer, welcome hero starter cards, XSS-safe Markdown renderer with 1-click code Copy buttons, live SSE token streaming (`/api/chat/stream`), collapsible pipeline trace pills, inline Plan/Result/Rollback cards, and live Top Processes (`/proc`) + Battery/Thermal (`/sys/class`) dashboard.
- **Expanded Action Engine (12 → 25 real shell-free typed actions):** Added `process.top`, `net.ports`, `net.ping` (strict `ValidateHost`), `pkg.search`, `pkg.info`, `pkg.updates.check`, `file.read` (`os.Root`), `file.delete` (High-risk typed confirm + SHA-256 snapshot rollback), `dir.list`, `sys.logs.errors`, `sys.power.info`, `service.list`, and `ai.chat`.
- **Curated Bilingual Offline Reference Guides (`internal/kb/data/guides.json`):** Zero-hallucination RAG grounding for common Linux/Arch/Ubuntu questions (`pacman -Syu` vs `yay`, `chmod`/`chown`, `ufw`, `systemd`, `zram`, RS capabilities) — preventing small `0.8B` model hallucinations.
- **Upgraded Local LLM Runtime:** Bilingual few-shot intent router (verified live: unseen colloquial Persian `"برنامه‌هایی که دارن حافظه رو میخورن نشون بده"` → `process.top` at `conf=0.93`), multi-turn `Chat()` with SSE streaming, `Warmup()` button/API, and optional `qwen3.5-2b` preset in `scripts/download-model.sh`.

### Fixed
- Auto-heal stale/missing `model_path` and `llama_server_path` in `config.Load()` so users upgrading or downloading a new model never stay stuck on an old missing path.
- Guarded `htop` trigger in `process.top` so `"برام htop رو نصب کن"` routes accurately to `pkg.install` (`21/21` canonical, `11/11` params, `4/4` ambiguous, `5/5` adversarial hard-blocks).
- Rendered inline `plan-card` cleanly above `result-card` inside chat messages.

## [0.1.0] - 2026-12-24

### Added
- Shared Go 1.24 core engine powering CLI, private `0600` Unix-socket IPC daemon, and embedded RTL/LTR desktop GUI (`8.63 MB` stripped binary).
- Hybrid two-tier intelligence architecture: zero-LLM Persian/English fast-path (`0.028 ms/op` internal) with optional lazy, auto-unloading CPU-only `llama-server` subprocess (`19.54 MB` stripped binary).
- Defense-in-depth security layer: EN/FA prompt-injection shield, BiDi/control-char sanitizer (preserving Persian ZWNJ), secret redaction, `os.Root` traversal/symlink protection, non-negotiable hard-blocks, HMAC-SHA256 one-time approval tokens, and session anomaly lock.
- SQLite WAL tamper-evident SHA-256 hash-chained audit log (`BEGIN IMMEDIATE` cross-process atomic writes) and SHA-256 verified file rollback snapshots.
- Extensible declarative distro adapters (`arch`, `debian`, `fedora`, `generic`) plus custom `~/.config/rs/distros/` support.
- Embedded offline bilingual Knowledge Base (12 typed actions, 10 curated Linux/Arch error signatures).
- Full 10-view dark obsidian RTL/LTR desktop GUI with zero external CDN dependencies, CSPRNG session auth, CSRF/DNS-rebinding protection, strict CSP, and keyboard `:focus-visible` accessibility.
- Independent 30-item FA/EN holdout dataset (`eval/dataset_holdout.jsonl`), empirical 3-model live CPU benchmark (`docs/BENCHMARKS.md`), Playwright GUI verification (`eval/verify_gui.py`), `Makefile`, Arch Linux `PKGBUILD`, install/uninstall scripts, and GitHub Actions CI.

### Changed / Optimized
- Selected `Qwen3.5-0.8B-Q4_K_M.gguf` (507.8 MB, Apache-2.0) as the default recommended model based on live empirical comparison (`78.6%` FA+EN accuracy, `2/2` adversarial refusal, `0/18` invalid JSON, `537 MB` total footprint).
- Batched systemd core service checks into a single timeout-bounded `systemctl is-active` call to lower OS detection latency.
- Pre-sorted package alias lookup longest-first at init time to guarantee deterministic matching with zero per-call sort allocations.
- Made `eval/bench_models.py` and `eval/verify_gui.py` fully portable via env vars and isolated temp XDG dirs.
- Removed redundant `-y` flag from `rs ask` and added `rs model verify` for CLI SHA-256 GGUF verification.
