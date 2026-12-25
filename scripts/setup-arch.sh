#!/usr/bin/env bash
# RS — Zero-to-100 Build & Install Script for Arch Linux
# Usage:
#   bash scripts/setup-arch.sh [--with-ai] [--model qwen3.5-0.8b] [--skip-tests] [--pkgbuild] [--dir ~/rs-assistant] [--no-path]
#   curl -fsSL https://raw.githubusercontent.com/poryarastegar813-boop/rs-assistant/main/scripts/setup-arch.sh | bash -s -- --with-ai
set -euo pipefail

REPO_URL="${RS_REPO_URL:-https://github.com/poryarastegar813-boop/rs-assistant.git}"
INSTALL_SRC_DIR="${RS_SRC_DIR:-$HOME/rs-assistant}"
PREFIX_BIN="${RS_PREFIX_BIN:-$HOME/.local/bin}"
DATA_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/rs"
WITH_AI=0
SKIP_TESTS=0
USE_PKGBUILD=0
UPDATE_PATH=1
MODEL_PRESET="qwen3.5-0.8b"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --with-ai)    WITH_AI=1; shift ;;
    --model)      MODEL_PRESET="${2:-qwen3.5-0.8b}"; shift 2 ;;
    --skip-tests) SKIP_TESTS=1; shift ;;
    --pkgbuild)   USE_PKGBUILD=1; shift ;;
    --dir)        INSTALL_SRC_DIR="${2:-$HOME/rs-assistant}"; shift 2 ;;
    --no-path)    UPDATE_PATH=0; shift ;;
    -h|--help)
      sed -n '2,6p' "$0"
      exit 0
      ;;
    *)
      echo "Unknown option: $1 (try --help)" >&2
      exit 2
      ;;
  esac
done

info() { printf '\n\033[1;36m==> %s\033[0m\n' "$*"; }
ok()   { printf '\033[1;32m  ✓ %s\033[0m\n' "$*"; }
warn() { printf '\033[1;33m  ! %s\033[0m\n' "$*"; }

if ! command -v pacman >/dev/null 2>&1; then
  echo "Error: pacman not found. This script is for Arch Linux (use scripts/setup-ubuntu.sh on Ubuntu/Debian)." >&2
  exit 1
fi

info "1/5 Installing Arch Linux dependencies (pacman)"
sudo pacman -S --needed --noconfirm base-devel go sqlite cmake git curl python
sudo pacman -S --needed --noconfirm networkmanager pacman-contrib chromium || warn "Optional tools skipped."
go version

info "2/5 Preparing RS source directory"
if [[ -f "./go.mod" ]] && grep -q "github.com/rs-assistant/rs" ./go.mod 2>/dev/null; then
  SRC_DIR="$(pwd)"
  ok "Using local checkout: $SRC_DIR"
elif [[ -d "$INSTALL_SRC_DIR/.git" ]]; then
  SRC_DIR="$INSTALL_SRC_DIR"
  git -C "$SRC_DIR" pull --ff-only || warn "Could not fast-forward $SRC_DIR; continuing with current checkout."
  ok "Using existing checkout: $SRC_DIR"
else
  SRC_DIR="$INSTALL_SRC_DIR"
  git clone --depth 1 "$REPO_URL" "$SRC_DIR"
  ok "Cloned repository to $SRC_DIR"
fi

cd "$SRC_DIR"

info "3/5 Compiling & testing RS"
if [[ "$SKIP_TESTS" -eq 0 ]]; then
  make vet
  make test-race
fi
make build
if [[ "$SKIP_TESTS" -eq 0 ]]; then
  make eval
fi
ok "Built stripped binary: $SRC_DIR/dist/bin/rs"

info "4/5 Installing RS"
if [[ "$USE_PKGBUILD" -eq 1 ]]; then
  (cd packaging/arch && makepkg -si)
  ok "Installed via native Arch PKGBUILD (/usr/bin/rs)"
else
  RS_PREFIX_BIN="$PREFIX_BIN" ./scripts/install.sh
  if [[ "$UPDATE_PATH" -eq 1 ]]; then
    for rc in "$HOME/.bashrc" "$HOME/.zshrc"; do
      if [[ -f "$rc" ]] && ! grep -q '\.local/bin' "$rc"; then
        printf '\nexport PATH="%s:$PATH"\n' "$PREFIX_BIN" >> "$rc"
        ok "Added $PREFIX_BIN to $rc"
      fi
    done
    export PATH="$PREFIX_BIN:$PATH"
  fi
fi

info "5/5 Optional local offline AI setup"
if [[ "$WITH_AI" -eq 1 ]]; then
  ./scripts/build-llama.sh "$HOME/.cache/rs-build/llama.cpp" "$HOME/.cache/rs-build/llama-build" "$DATA_DIR/bin"
  ./scripts/download-model.sh "$DATA_DIR/models" "$MODEL_PRESET"
  "$PREFIX_BIN/rs" model verify || true
  ok "Offline AI engine & model ($MODEL_PRESET) installed!"
else
  warn "Skipped local LLM download (fast-path 31 actions + 8 KB guides work immediately with 0 MB extra)."
  echo "  To enable local AI later:"
  echo "    cd \"$SRC_DIR\" && make build-llama && make download-model MODEL_PRESET=$MODEL_PRESET && rs model verify"
fi

info "RS installation complete!"
cat <<EOF
  Verify:     rs doctor
  Run GUI:    rs gui
  Run CLI:    rs chat
  Sec Audit:  rs security-audit
  Report:     rs report -o rs-report.md

  Stop running RS/LLM:
    bash "$SRC_DIR/scripts/uninstall.sh" --stop-only
    # or: rs model unload && pkill -f "rs (gui|serve)"

  Uninstall (keep user data/models):
    bash "$SRC_DIR/scripts/uninstall.sh"

  Uninstall completely (purge config, DB, snapshots & models):
    bash "$SRC_DIR/scripts/uninstall.sh" --purge-data
    # If installed via --pkgbuild: sudo pacman -R rs-assistant
EOF
