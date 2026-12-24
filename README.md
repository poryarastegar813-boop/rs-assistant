# RS — Offline Bilingual Local Intelligent Assistant for Linux

**RS** یک دستیار هوشمند محلی، کاملاً آفلاین، سبک و امنیت‌محور برای سیستم‌عامل لینوکس (با بهینه‌سازی اولیه برای **Arch Linux**) است که درخواست‌های کاربران را به زبان طبیعی **فارسی و انگلیسی** درک می‌کند، محیط سیستم‌عامل را می‌شناسد، برنامه عملیاتی ساختاریافته می‌سازد و پس از نمایش شفاف جزئیات و دریافت **تأیید صریح کاربر**، عملیات را با حداقل سطح دسترسی و **بدون اجرای مستقیم Shell** انجام می‌دهد.

---

## ویژگی‌های کلیدی (Key Highlights)

- **کاملاً محلی و آفلاین (Zero Telemetry):** بدون ارسال داده به سرور خارجی، بدون CDN، با باینری `llama-server` کامپایل‌شده با `-DLLAMA_CURL=OFF -DLLAMA_OPENSSL=OFF`.
- **حجم کل زیر ۱ گیگابایت:** باینری هسته RS + `llama-server` + پایگاه دانش + مدل چندزبانه Q4_K_M (درمجموع ~410 تا 545 مگابایت).
- **معماری هوشمند ترکیبی (Hybrid Fast-Path + Lazy LLM):**
  - درخواست‌های رایج با مسیر سریع قطعی (Zero LLM) در چند میلی‌ثانیه پردازش می‌شوند.
  - تنها درخواست‌های پیچیده، مبهم یا تحلیل خطاهای طولانی به موتور محلی `llama.cpp` واگذار می‌شوند.
  - مدل هوش مصنوعی پس از مدت بیکاری به‌طور خودکار از RAM تخلیه می‌شود (`0 MB` مصرف مدل در زمان بیکاری).
- **امنیت لایه‌بندی‌شده (Defense-in-Depth):**
  - عدم استفاده مطلق از `/bin/sh -c` — تنها اجرای مستقیم `exec.CommandContext(ctx, bin, argv...)`.
  - رجیستری اکشن‌های تایپ‌شده (Allowlist) + اعتبارسنجی دقیق پارامترها.
  - سپر ضد تزریق پرامپت (فارسی + انگلیسی)، پاک‌سازی کاراکترهای BiDi/کنترلی و پنهان‌سازی خودکار اسرار.
  - محافظت مسیر با `os.Root` (Go 1.24) و جلوگیری از Path Traversal و فرار Symlink.
  - قوانین سخت غیرقابل دور زدن (تأیید کاربر نمی‌تواند Hard-Block را لغو کند).
  - توکن تأیید یک‌بارمصرف HMAC-SHA256 متصل به `PlanHash` + جلوگیری از Replay Attack.
  - لاگ ممیزی زنجیره‌شده با SHA-256 (مقاوم در برابر دستکاری) در SQLite WAL.
  - پشتیبان‌گیری و بازیابی (Rollback) تأییدشده با SHA-256 برای عملیات قابل بازگشت.
- **دو رابط همگام با یک هسته مرکزی مشترک:**
  - **CLI حرفه‌ای و قابل اسکریپت‌نویسی** (`--json` و کدهای خروج استاندارد).
  - **رابط گرافیکی دسکتاپ مدرن RTL/LTR** (فارسی و انگلیسی، بدون وابستگی به Electron یا اینترنت، نمایش مراحل تحلیل، برنامه عملیاتی، پنجره تأیید امنیتی، کنسول اجرا، تاریخچه و ممیزی، منابع سخت‌افزاری، تنظیمات مدل و امنیت، و پایگاه دانش).
- **معماری توسعه‌پذیر توزیع‌ها:** پروفایل‌های اعلانی JSON (`arch`, `debian`, `fedora`, `generic`) — امکان افزودن توزیع جدید از `~/.config/rs/distros/` بدون بازنویسی هسته.

---

## شروع سریع (Quickstart)

```bash
# Build stripped RS binary (8.63 MB) & run full tests
make build
make test-race

# Or install into ~/.local/bin (no root required)
make install

# Run system diagnostics & OS adapter check
rs doctor

# Plan & execute safe read-only requests (Persian or English)
rs ask "اطلاعات سخت‌افزاری سیستم را نمایش بده"
rs ask "فضای اشغال‌شده دیسک را بررسی کن"
rs ask "مشکلات اتصال وای‌فای را بررسی کن"
rs ask "فایل file.txt را در درایو D پیدا کن"
rs ask "نرم‌افزارهای غیرضروری را شناسایی کن"

# Mutating operations ALWAYS stop for explicit confirmation (exit=4)
rs ask "فایرفاکس را نصب کن"

# Verify SHA-256 tamper-evident audit chain
rs audit verify

# Launch modern RTL/LTR local desktop GUI
rs gui

# Optional: build lean CPU-only llama-server (19.54 MB) & download recommended model (508 MB, Apache-2.0)
make build-llama
make download-model MODEL_PRESET=qwen3.5-0.8b
rs model verify

# Uninstall (keeps config/history unless --purge-data is passed)
./scripts/uninstall.sh
```

### نصب روی Arch Linux (PKGBUILD)

```bash
cd packaging/arch
makepkg -si
```

---

## مستندات فنی و حاکمیت پروژه

- [معماری و ADRها (`docs/ARCHITECTURE.md`)](docs/ARCHITECTURE.md)
- [مدل تهدید STRIDE و سیاست امنیتی (`docs/THREAT_MODEL.md`)](docs/THREAT_MODEL.md)
- [قراردادهای ماژول، معیارهای کیفیت و نقشه راه (`docs/MODULE_CONTRACTS.md`)](docs/MODULE_CONTRACTS.md)
- [نتایج واقعی بنچمارک و ارزیابی مدل‌ها (`docs/BENCHMARKS.md`)](docs/BENCHMARKS.md)
- [سیاست امنیتی (`SECURITY.md`)](SECURITY.md) · [راهنمای مشارکت (`CONTRIBUTING.md`)](CONTRIBUTING.md) · [تاریخچه تغییرات (`CHANGELOG.md`)](CHANGELOG.md)

---

## کدهای خروج CLI

| Exit Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Runtime error |
| `2` | Invalid usage |
| `3` | Blocked by non-negotiable security policy |
| `4` | Explicit user approval required |
| `5` | Ambiguous request (clarification required) |

## مجوز

Apache-2.0 — مشاهده فایل [LICENSE](LICENSE).
