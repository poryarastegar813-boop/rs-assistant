# Contributing to RS

Thank you for helping improve **RS**!

## Development Workflow

```bash
make vet          # Static checks
make test-race    # Full unit, security, and integration tests with -race
make build        # Stripped release binary -> dist/bin/rs
make eval         # Holdout FA/EN intent, ambiguity, and adversarial eval
make verify-gui   # Playwright headless GUI verification (requires playwright + Chrome/Chromium)
make release-check
```

## Non-Negotiable Engineering Rules

1. **No `/bin/sh -c` or shell-string execution** anywhere in core, planner, executor, or adapters.
2. **All AI/LLM outputs are untrusted proposals** — validate action IDs against `planner.AllowedActions()` and validate every parameter with strict regex/allowlists.
3. **Never add telemetry, external CDN assets, or remote API dependencies** to the core or embedded UI.
4. **Preserve Persian RTL (`dir="rtl"`) and English LTR (`dir="ltr"`) support** for all user-facing messages and UI views.
5. **Keep total installation footprint under 1 GB** (core + inference engine + knowledge base + default model).

## Adding a New Linux Distribution

You do **not** need to modify Go core code to add a distribution! Create a declarative JSON profile inside `~/.config/rs/distros/<distro>.json` (for local use) or `internal/osadapter/profiles/<distro>.json` (for upstream contribution), following the schema in `internal/osadapter/profiles/arch.json`.
