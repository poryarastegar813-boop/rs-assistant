#!/usr/bin/env bash
# RS — Zero-to-100 Build & Install Script for Ubuntu 22.04 / 24.04 LTS (and Debian/WSL2)
# Usage:
#   bash scripts/setup-ubuntu.sh [--with-ai] [--model qwen3.5-0.8b] [--skip-tests] [--dir ~/rs-assistant] [--no-path]
#   curl -fsSL https://raw.githubusercontent.com/poryarastegar813-boop/rs-assistant/main/scripts/setup-ubuntu.sh | bash -s -- --with-ai
set -euo pipefail

REPO_URL="${RS_REPO_URL:-https://github.com/poryarastegar813-boop/rs-assistant.git}"
INSTALL_SRC_DIR="${RS_SRC_DIR:-$HOME/rs-assistant}"
PREFIX_BIN="${RS_PREFIX_BIN:-$HOME/.local/bin}"
DATA_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/rs"
GO_VER="${RS_GO_VERSION:-1.24.3}"
WITH_AI=0
SKIP_TESTS=0
UPDATE_PATH=1
MODEL_PRESET="qwen3.5-0.8b"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --with-ai)    WITH_AI=1; shift ;;
    --model)      MODEL_PRESET="${2:-qwen3.5-0.8b}"; shift 2 ;;
    --skip-tests) SKIP_TESTS=1; shift ;;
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

if ! command -v apt-get >/dev/null 2>&1; then
  echo "Error: apt-get not found. This script is for Ubuntu/Debian (use scripts/setup-arch.sh on Arch Linux)." >&2
  exit 1
fi

info "1/6 Installing Ubuntu/Debian build dependencies (apt)"
sudo apt-get update
sudo apt-get install -y build-essential libsqlite3-dev cmake git curl python3 ca-certificates iproute2
sudo apt-get install -y network-manager || warn "Optional network-manager skipped (normal inside WSL2)."

info "2/6 Checking Go toolchain (requires Go 1.24+ for os.Root)"
need_go=1
if command -v go >/dev/null 2>&1; then
  cur_ver="$(go version | awk '{print $3}' | sed 's/^go//')"
  major="$(echo "$cur_ver" | cut -d. -f1)"
  minor="$(echo "$cur_ver" | cut -d. -f2)"
  if [[ "$major" -gt 1 ]] || { [[ "$major" -eq 1 ]] && [[ "$minor" -ge 24 ]]; }; then
    need_go=0
    ok "Found Go $cur_ver"
  else
    warn "Found Go $cur_ver (< 1.24); installing Go $GO_VER..."
  fi
fi

if [[ "$need_go" -eq 1 ]]; then
  arch="$(uname -m)"
  case "$arch" in
    x86_64|amd64) go_arch="amd64" ;;
    aarch64|arm64) go_arch="arm64" ;;
    *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
  esac
  tmp_tar="$(mktemp /tmp/go-XXXXXX.tar.gz)"
  curl -fSL -o "$tmp_tar" "https://go.dev/dl/go${GO_VER}.linux-${go_arch}.tar.gz"
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf "$tmp_tar"
  rm -f "$tmp_tar"
  export PATH="/usr/local/go/bin:$PATH"
  if [[ "$UPDATE_PATH" -eq 1 ]]; then
    for rc in "$HOME/.bashrc" "$HOME/.zshrc"; do
      if [[ -f "$rc" ]] && ! grep -q '/usr/local/go/bin' "$rc"; then
        printf '\nexport PATH="/usr/local/go/bin:$PATH"\n' >> "$rc"
      fi
    done
  fi
  ok "Installed Go $(go version | awk '{print $3}')"
fi

info "3/6 Preparing RS source directory"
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

info "4/6 Compiling & testing RS"
if [[ "$SKIP_TESTS" -eq 0 ]]; then
  make vet
  make test-race
fi
make build
if [[ "$SKIP_TESTS" -eq 0 ]]; then
  make eval
fi
ok "Built stripped binary: $SRC_DIR/dist/bin/rs"

info "5/6 Installing RS into $PREFIX_BIN"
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

info "6/6 Optional local offline AI setup"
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

IS_WSL=0
if grep -qi microsoft /proc/version 2>/dev/null; then
  IS_WSL=1
fi

info "RS installation complete!"
if [[ "$IS_WSL" -eq 1 ]]; then
  echo "  WSL2 detected! Launch GUI for Windows browser:"
  echo "    rs gui --no-open"
  echo "  Open the printed http://127.0.0.1:<PORT>/?token=... URL in Chrome/Edge/Firefox on Windows."
else
  echo "  Run GUI:    rs gui"
fi
cat <<EOF
  Verify:     rs doctor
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
EOF
