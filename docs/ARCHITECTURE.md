# RS — Architecture, Technical Specification & Decision Records

> **RS** (Resource-Smart Local Linux Assistant) is an offline-first, security-hardened, bilingual (Persian/English) intelligent assistant for Linux with a shared core powering both a scriptable CLI and a modern RTL-aware desktop GUI. Total default footprint (core binary + `llama-server` + embedded knowledge base + quantized multilingual model): **< 600 MB** (strictly under the **1 GB** budget).

---

## 1. Design Goals & Hard Constraints

| Constraint | Target | Enforcement Mechanism |
|---|---|---|
| Total disk footprint | `< 1024 MB` | Single stripped Go binary (~12–18 MB) + lean CPU `llama-server` (~8–15 MB) + SQLite DB (<5 MB) + Q4_K_M GGUF model (~378–508 MB) |
| Offline operation | 100% core functionality | Zero CDN/cloud calls, embedded UI/KB/schemas, zero telemetry, loopback/Unix-socket IPC only |
| Hardware target | Low-end x86_64 CPU, 8 GB RAM, no GPU | AVX2/SSE4.2 CPU build, lazy LLM subprocess with auto-unload (`idle_timeout_sec=120`), thread cap |
| Idle footprint | Near-zero CPU, minimal RAM | Fast-path executes without starting LLM; daemon/UI poll conservatively; LLM RSS drops to **0 MB** after idle timeout |
| Languages | Persian (FA, RTL) + English (EN, LTR) | Unicode normalization (ZWNJ/Arabic-to-Persian Yeh/Kaf, Persian digits), bilingual intent lexicon + multilingual LLM |
| Primary distro | Arch Linux (optimized first) | First-class Arch adapter (`pacman`, `systemd`, `nmcli`, `iw`, `paccache`) |
| Extensibility | Zero-core-rewrite new distros | Declarative `DistroProfile` JSON + `DistroAdapter` interface (`arch`, `debian`, `fedora`, `generic`, plus user profiles) |
| Safety & security | Defense-in-depth, zero shell | Strict typed Action Registry, `exec.CommandContext(ctx, bin, argv...)`, `os.Root` traversal defense, one-time HMAC approval nonces, hard-blocks |

---

## 2. Technology Evaluation & Architecture Decision Records (ADRs)

### ADR-001: Core Systems Language

| Criterion | Rust | **Go 1.24 (Selected)** | C++20 | Python 3.12 |
|---|---|---|---|---|
| Memory safety | Excellent (compile-time borrow checker) | Very Good (GC, bounds checks, race detector) | Poor (manual memory) | Good (slow runtime) |
| Idle RSS (CLI/Core) | ~2–5 MB | ~5–12 MB | ~2–5 MB | ~35–80 MB |
| Cold CLI startup | ~3–8 ms | ~8–25 ms | ~2–5 ms | ~150–400 ms |
| Anti-traversal primitives | `cap-std` (external crate) | **`os.Root` in stdlib (Go 1.24)** | Manual `openat2` | Manual |
| ReDoS immunity | `regex` crate | **`regexp` (RE2) in stdlib** | Manual | Backtracking risk |
| Native crypto/IPC/embed | Needs external crates | Full stdlib (`crypto/*`, `net`, `embed`) | OpenSSL boilerplate | Heavy deps |
| Build & auditability here | `crates.io` blocked in sandbox (HTTP 403) | **`proxy.golang.org` works, `go test -race` + fuzz** | High CVE surface | Easy but bloated |
| Role in RS | Documented future port option | **Core, Daemon, CLI, Security, OS, Planner, Executor** | **Inference engine only (`llama.cpp`)** | **ML evaluation & benchmark scripts (`eval/`)** |

**Decision**: Use **Go 1.24** for the entire RS core, security layer, OS adapters, CLI, and embedded GUI backend (with **C++20 `llama.cpp`** strictly sandboxed as the isolated inference subprocess, and **Python 3.12** strictly offline for evaluation/benchmarking harnesses).

### ADR-002: Local Inference Engine

| Engine | License | CPU Perf (x86 AVX2) | Model Format | RAM Overhead | Grammar-Constrained JSON | Decision |
|---|---|---|---|---|---|---|
| **`llama.cpp` (`llama-server`)** | MIT | Best-in-class SIMD kernels | GGUF (Q4_K_M / IQ4_XS / Q8_0 KV) | Lowest (~30–60 MB runtime) | **Native GBNF + JSON Schema** | **Selected** |
| Ollama | MIT | Wraps `llama.cpp` | GGUF + daemon bloat | Extra daemon (~100+ MB) | Via wrapper | Rejected (extra daemon footprint) |
| ONNX Runtime | MIT | Good for encoders, weaker LLM decode | ONNX | Medium-High | Manual logit mask | Rejected |
| Candle (Rust) | MIT/Apache-2.0 | Slower CPU quant decode vs llama.cpp | SafeTensors/GGUF | Low | Limited | Rejected |
| PyTorch / Transformers | BSD | Heavy (1.5–3 GB runtime RSS!) | FP16/BF16 | Unacceptable | External libs | Rejected |

**Decision**: Run a lean, stripped, CPU-only **`llama-server`** compiled with `-DBUILD_SHARED_LIBS=OFF -DLLAMA_CURL=OFF -DLLAMA_OPENSSL=OFF -DGGML_OPENMP=OFF -DGGML_NATIVE=OFF` (portable SSE4.2 + AVX2 + F16C + FMA) as a **lazy, isolated child process** managed by `internal/llm`, bound to loopback with an ephemeral CSPRNG bearer token and auto-terminated on idle timeout.

### ADR-003: Multilingual Small Language Model Selection (< 1 GB Total Budget)

Exact sizes measured directly from Hugging Face Hub API (`blobs=true`):

| Model | License (OSI?) | Q4_K_M File Size | KV Cache / Token (FP16) | Persian Coverage | Fits <1 GB Total? | Status |
|---|---|---|---|---|---|---|
| **`Qwen/Qwen2.5-0.5B-Instruct`** | Apache-2.0 (Yes) | **468.6 MB** | **12 KiB** (24 MB @ 2k) | Moderate | Yes (~500 MB total) | Benchmarked locally |
| **`unsloth/Qwen3-0.6B-GGUF`** | Apache-2.0 (Yes) | **378.3 MB** | 112 KiB (224 MB @ 2k; ~60 MB w/ Q8 KV) | Good (119 langs) | Yes (~410 MB total) | Benchmarked locally |
| **`unsloth/Qwen3.5-0.8B-GGUF`** | Apache-2.0 (Yes) | **507.8 MB** | **Hybrid DeltaNet** (tiny growing KV) | Strong (2026 gen) | Yes (~540 MB total) | Benchmarked locally |
| `ggml-org/gemma-3-1b-it-GGUF` | Gemma Terms (No) | 768.7 MB | 26 KiB (5:1 sliding window) | Strong (140+ langs) | Marginal (~810 MB) | Excluded (non-OSI license + tight headroom) |
| `bartowski/Llama-3.2-1B-Instruct` | Llama 3.2 License (No) | 770.3 MB | 32 KiB | Weak Persian | Marginal (~810 MB) | Excluded (non-OSI license + weak FA) |

> Empirical head-to-head results on our independent, leak-free Persian + English RS evaluation dataset are recorded in `docs/BENCHMARKS.md` once measured.

### ADR-004: Hybrid Two-Tier Intelligence Architecture

```
User Request (FA / EN)
        │
        ▼
[1. Input Normalizer & Prompt-Injection Shield]
   • Unicode NFC + Arabic→Persian Yeh/Kaf + ZWNJ handling + Persian/Arabic digit normalization
   • Zero-width/bidi-spoof/control-char sanitizer
   • Deterministic Prompt-Injection Risk Scorer (EN + FA adversarial signatures)
        │
        ▼
[2. Deterministic Fast Path (Zero LLM, < 5 ms)]
   • Bilingual typed intent classifier + entity extractor (RE2 patterns + weighted lexicon)
   • Covers high-frequency requests: install/remove pkg, find file, disk usage, wifi diag,
     hardware info, OS info, unused pkgs, service status, error log pattern match
   • Resolves distro-specific knowledge from embedded + local KB
   • Computes confidence score ∈ [0, 1]
        │
        ├── Confidence ≥ 0.78 & unambiguous & not complex error analysis ──► Skip LLM!
        │
        ▼ (ambiguous / complex / multi-step / free-form error analysis)
[3. Lazy LLM Path (llama-server subprocess, JSON-schema constrained)]
   • Starts llama-server ONLY on demand (if installed & enabled)
   • Wraps untrusted text inside randomized-nonce data delimiters
   • System prompt explicitly denies authority to override policy or emit raw shell
   • Output constrained to strict RS ActionIntent JSON schema
   • Auto-unloads process after idle_timeout_sec (0 MB LLM RAM when idle)
        │
        ▼
[4. Structured Planner & Knowledge Base Enrichment]
   • Maps intent + params → Typed ActionID from immutable ActionRegistry
   • Queries OS Context (distro, pkg manager, mounts, D:\ hint mapping, privs, hardware)
   • Queries KB for distro-specific argv template, failure causes, rollback strategy
   • Detects missing/ambiguous parameters (asks clarification instead of guessing!)
        │
        ▼
[5. Mandatory Security Policy Gate (Non-Negotiable)]
   • Validates ActionID ∈ allowlist
   • Validates every parameter against strict type/regex/enum
   • Resolves & canonicalizes paths (`os.Root` + symlink escape block + protected path block)
   • Checks hard-block rules (CANNOT be overridden by user confirmation!)
   • Assigns RiskLevel: ReadOnly | Low | Medium | High | Critical (Forbidden)
   • Computes SHA-256 PlanHash + one-time HMAC-SHA256 ApprovalToken (TTL 5m)
        │
        ▼
[6. Explicit User Confirmation (CLI / GUI Modal)]
   • Mandatory for ALL mutating operations (Low / Medium / High)
   • Shows: goal, exact changes, exact argv command, paths, privileges, consequences,
     risk level, rollback plan
   • High-risk requires explicit phrase confirmation
   • Critical/Forbidden cannot be approved or executed
        │
        ▼
[7. Hardened Executor + Rollback Snapshotter + Audit Chain]
   • Verifies ApprovalToken + consumes nonce atomically in SQLite (replay-proof)
   • Snapshots reversible targets before mutation (SHA-256 verified)
   • Executes via `exec.CommandContext` with explicit argv (NO /bin/sh!), minimal env,
     timeout, output byte cap, secret redaction
   • Appends SHA-256 hash-chained audit entry to SQLite WAL database
```

### ADR-005: Shared-Core Desktop GUI Strategy

- Comparing **Electron** (~150+ MB bloat), **egui** (weak Arabic/Persian HarfBuzz shaping & BiDi RTL), **Tkinter** (poor Persian ligatures on Linux), **Qt6/GTK4 bindings** (heavy C/C++ cross-compile dependencies), and **Embedded Modern Web UI (Zero-Runtime) + Native Window Launcher**:
  - **Selected**: Zero-dependency HTML5 + CSS3 + vanilla ES modules **embedded directly inside the `rs` binary** (`//go:embed`) and served exclusively on `127.0.0.1:<ephemeral-port>` with a **CSPRNG per-session token**, strict `Content-Security-Policy`, `X-Frame-Options: DENY`, `Host`/`Origin` CSRF checks, and zero external requests.
  - Native **Persian HarfBuzz + BiDi RTL (`dir="rtl"`)** rendering via the system browser/WebKit (`--app=` kiosk window when Chrome/Chromium/WebKitGTK is available, or clean loopback URL).
  - **Total UI asset overhead**: **< 120 KB**! Shared exact same Go `core.Engine` as the CLI and Unix-socket daemon!
  - Optional future Tauri v2 / WebKit2GTK wrapper can load the exact same embedded UI assets with zero rewrite.

---

## 3. Repository Layout

```
RS/
├── cmd/rs/                  # Unified CLI + Daemon + GUI entrypoint (`rs`)
├── internal/
│   ├── config/              # Typed config, secure dirs (0700), defaults, zero-telemetry flag
│   ├── core/                # Shared RS Engine orchestrating full request→plan→approve→exec lifecycle
│   ├── osadapter/           # DistroDetector, HardwareMonitor, DistroAdapter interface + profiles
│   │   └── profiles/        # Embedded declarative distro profiles (arch, debian, fedora, generic)
│   ├── kb/                  # Structured offline Knowledge Base (actions, errors, diagnostics, distros)
│   │   └── data/            # Embedded curated JSON knowledge documents (EN + FA)
│   ├── nlp/                 # Persian/English normalizer, injection shield, hybrid fast-path classifier
│   ├── llm/                 # Lazy llama-server manager, SHA-256 verifier, JSON schema & GBNF, auto-unload
│   ├── security/            # Policy engine, hard blocks, path guard (`os.Root`), secret redactor, HMAC nonces
│   ├── planner/             # Typed ActionRegistry, Plan builder, ambiguity resolver, rollback planner
│   ├── executor/            # Shell-free argv executor, snapshots, timeouts, output caps, rollback engine
│   ├── history/             # Pure-Go/SQLite hash-chained tamper-evident audit log + replay prevention
│   ├── ipc/                 # Local Unix Domain Socket server/client (0600 perms, peer auth)
│   └── ui/                  # Embedded loopback HTTP/SSE GUI server + strict CSP/token auth + RTL web assets
│       └── web/             # index.html, styles.css, app.js (zero external deps, FA/EN BiDi)
├── eval/                    # Independent leak-free EN+FA dataset, LLM benchmark runner, security eval
├── scripts/                 # build-llama.sh, download-model.sh, install.sh, benchmark.sh
├── packaging/arch/          # Arch Linux PKGBUILD template & desktop entry
├── docs/                    # ARCHITECTURE.md, THREAT_MODEL.md, MODULE_CONTRACTS.md, QUALITY_CRITERIA.md, BENCHMARKS.md, ROADMAP.md
├── tests/                   # End-to-end scenario tests
├── go.mod
├── LICENSE                  # Apache-2.0
└── README.md                # Bilingual overview & quickstart
```

---

## 4. Storage & Runtime Footprint Targets

| Component | Target Size | Notes |
|---|---|---|
| `rs` binary (stripped) | ~10–18 MB | Core + CLI + Daemon + IPC + Security + OS + KB + Embedded GUI |
| `llama-server` (CPU, stripped) | ~6–15 MB | Built with `-DLLAMA_CURL=OFF -DLLAMA_OPENSSL=OFF -DBUILD_SHARED_LIBS=OFF` |
| SQLite DB (KB cache + history) | < 5 MB | WAL mode, auto-vacuum, secret-redacted |
| Recommended Q4_K_M GGUF Model | 378–508 MB | Verified via SHA-256 against manifest |
| **Total Installation** | **~400–545 MB** | **~45–60% under the 1,024 MB cap** |
| **Idle RAM (RS daemon/GUI server, LLM unloaded)** | **~8–18 MB** | LLM child process terminated after idle timeout |
| **Idle CPU** | **< 0.5%** | Event-driven IPC, no busy polling |
