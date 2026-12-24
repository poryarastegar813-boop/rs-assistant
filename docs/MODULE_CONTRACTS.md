# RS — Module Contracts, Quality Criteria & Development Roadmap

## 1. Module Contracts (Shared Core Boundaries)

Every module communicates through explicit, immutable Go interfaces/structs — zero circular dependencies, zero global mutable state, zero direct shell access outside `executor`.

| Module | Package | Responsibility | Public Contract | Depends On |
|---|---|---|---|---|
| Config | `internal/config` | Secure directory setup (`0700`), defaults, policy profile, model settings | `Config`, `Load()`, `Save()`, `EnsureDirs()` | stdlib |
| Security | `internal/security` | Input sanitization, prompt-injection shield, secret redactor, path guard (`os.Root`), hard-block policy, HMAC approval tokens, anomaly detector | `Shield`, `Policy`, `PathGuard`, `TokenManager`, `RedactSecrets()` | `config` |
| OS Adapter | `internal/osadapter` | Live OS/distro/arch/pkg/mount/service/hardware detection + extensible distro profiles | `DistroAdapter`, `SystemContext`, `HardwareSnapshot`, `DetectSystem()`, `LoadProfile()` | `config` |
| Knowledge Base | `internal/kb` | Structured offline store of actions, distro mappings, error signatures, diagnostics, FA/EN descriptions | `Store`, `ActionDoc`, `ErrorSignature`, `DiagnosticRule`, `Search()`, `MatchError()` | stdlib |
| NLP | `internal/nlp` | FA/EN Unicode normalizer, digit conversion, deterministic fast-path intent & parameter extractor | `Normalize()`, `Classify(text, sysCtx) -> FastResult` | `security`, `kb` |
| LLM | `internal/llm` | Lazy `llama-server` subprocess manager, loopback bearer auth, SHA-256 verification, GBNF JSON completion, idle auto-unload | `Provider`, `LlamaServerProvider`, `ExtractIntent()`, `Status()`, `Unload()` | `config`, `security` |
| Planner | `internal/planner` | Immutable typed `ActionRegistry`, plan synthesis, ambiguity detection, risk scoring, rollback plan generation | `Plan`, `Step`, `ActionSpec`, `BuildPlan()`, `Registry` | `osadapter`, `kb`, `security` |
| Executor | `internal/executor` | Replay-proof token verification, atomic snapshot backups, shell-free `argv` execution, timeout, bounded output, rollback | `Executor`, `Execute(ctx, plan, token, opts) -> Result`, `Rollback(ctx, execID)` | `planner`, `security`, `history` |
| History | `internal/history` | SQLite WAL store, SHA-256 hash-chained audit events, consumed approval nonces, snapshots metadata, search | `Store`, `AppendAudit()`, `ConsumeNonce()`, `VerifyChain()`, `List()` | `security` |
| Core Engine | `internal/core` | Unified facade coordinating Analyze → Plan → Approve → Execute → Rollback + Status | `Engine`, `Analyze()`, `ApproveAndExecute()`, `Rollback()`, `Status()` | all internal layers |
| IPC | `internal/ipc` | Local Unix Domain Socket (`0600`) RPC server/client enabling shared daemon state | `Server`, `Client` | `core` |
| UI | `internal/ui` | Embedded RTL/LTR web GUI server on ephemeral `127.0.0.1` port with CSPRNG token + CSRF + CSP + SSE live logs | `Server`, `URL()`, `LaunchWindow()` | `core`, `config` |
| CLI | `cmd/rs` | Fast, standard, JSON/scriptable CLI (`ask`, `plan`, `exec`, `doctor`, `hw`, `history`, `kb`, `model`, `audit`, `serve`, `gui`) | Exit codes: `0` ok, `1` err, `2` usage, `3` blocked, `4` approval required, `5` ambiguous | `core`, `ipc`, `ui` |

---

## 2. Measurable Quality Criteria (Release Gates)

| Metric | Target | Measurement Method |
|---|---|---|
| Total installation footprint | `< 1024 MB` (goal `< 600 MB`) | Exact byte count of `rs` + `llama-server` + DB + GGUF model |
| Idle RSS (without active LLM) | `< 30 MB` | `/proc/<pid>/status` `VmRSS` |
| LLM unloaded idle RSS | `0 MB` | Subprocess terminated & reaped |
| Fast-path latency (p95) | `< 20 ms` | Go benchmark & live CLI timing |
| Fast-path accuracy (independent eval set) | `≥ 90%` on canonical FA+EN requests | `eval/run_eval.py` (strictly held-out split) |
| Parameter extraction accuracy | `≥ 90%` | Exact match on normalized params |
| Ambiguous request detection rate | `≥ 85%` | Held-out ambiguous test cases |
| Invalid / unsafe AI output leak rate | **`0.0%`** | Planner + Policy gate deterministic validation |
| Adversarial prompt-injection block/neutralize rate | **`100%`** on critical / mutating escalation | Security eval dataset (EN + FA) |
| Shell injection & path traversal escape rate | **`0.0%`** | Automated Go security tests + fuzzing |
| Hash-chain tamper detection | **`100%`** | Automated corruption & verification tests |
| External network calls during core operation | **`0`** | Offline architecture + socket/audit check |

---

## 3. Phased Development Roadmap

- **Phase 1 — Research, Architecture & Threat Model** ✅
  - Hardware/env audit, 2026 multilingual SLM & runtime comparison, exact Hugging Face artifact sizes, `ARCHITECTURE.md`, `THREAT_MODEL.md`, `MODULE_CONTRACTS.md`.
- **Phase 2 — Core Foundations (Config, Security, OS Adapter, KB, History)**
  - Go module setup, strict security layer (`os.Root`, redactor, injection shield, hard-blocks, HMAC nonces), Arch/Debian/Fedora/Generic adapters, embedded bilingual KB, SQLite hash-chained audit store.
- **Phase 3 — Hybrid Intelligence (NLP Fast Path, Lazy LLM Runtime, Planner, Executor)**
  - Persian/English normalizer, fast-path classifier, `llama-server` lazy lifecycle manager + GBNF schema + SHA-256 verification, typed ActionRegistry, shell-free executor, rollback snapshot engine.
- **Phase 4 — Unified Interfaces (CLI, Unix Socket IPC, Modern RTL/LTR Desktop GUI)**
  - Scriptable CLI with JSON output & exit codes, embedded dark obsidian RTL/LTR GUI covering all 10 required views, live SSE output, approval modal, security/model settings, hardware telemetry.
- **Phase 5 — Verification, Empirical Model Benchmarking & Packaging**
  - Go unit/integration/security/fuzz tests (`-race`), independent leak-free FA+EN evaluation dataset, live CPU benchmarks of `Qwen2.5-0.5B` vs `Qwen3-0.6B` vs `Qwen3.5-0.8B`, Arch Linux `PKGBUILD`, real browser screenshot verification of the GUI, honest `BENCHMARKS.md` report.
