# Changelog

All notable changes to **RS** are documented in this file.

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
