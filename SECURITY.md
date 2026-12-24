# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in RS (such as shell injection, path traversal, symlink escape, prompt-injection bypass, approval replay, or audit-chain tampering), please **do not** open a public issue containing exploit details against live users. Report it privately through GitHub Security Advisories (`Security -> Report a vulnerability`) or to the repository maintainers directly.

## Core Non-Negotiable Security Guarantees

- **Zero Shell Execution:** All OS operations go through `exec.CommandContext(ctx, bin, argv...)` with allowlisted typed actions.
- **No Unapproved Mutations:** Every mutating operation requires explicit user approval bound by a one-time HMAC-SHA256 nonce and SHA-256 `PlanHash`.
- **Hard-Blocks Cannot Be Overridden:** User confirmation cannot bypass destructive system path protections, credential access denials, or prompt-injection hard-blocks.
- **Zero Telemetry / 100% Offline:** Core binaries and the embedded GUI make zero external network requests.
- **Tamper-Evident Audit Log:** Every event is stored in SQLite WAL with an atomic SHA-256 hash chain (`rs audit verify`).
