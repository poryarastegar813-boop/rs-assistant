#!/usr/bin/env bash
set -euo pipefail

PREFIX_BIN="${RS_PREFIX_BIN:-$HOME/.local/bin}"
CONFIG_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/rs"
DATA_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/rs"
APP_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"

mkdir -p "$PREFIX_BIN" "$CONFIG_DIR/distros" "$DATA_DIR/bin" "$DATA_DIR/models" "$DATA_DIR/snapshots" "$APP_DIR"
chmod 700 "$CONFIG_DIR" "$DATA_DIR" "$DATA_DIR/snapshots"

if [ ! -f "dist/bin/rs" ]; then
  echo "Building stripped rs binary..."
  mkdir -p dist/bin
  CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o dist/bin/rs ./cmd/rs
fi

install -m755 dist/bin/rs "$PREFIX_BIN/rs"
if [ -f "dist/bin/llama-server" ]; then
  install -m755 dist/bin/llama-server "$DATA_DIR/bin/llama-server"
  echo "Installed llama-server to $DATA_DIR/bin/llama-server"
fi
install -m644 packaging/arch/rs-assistant.desktop "$APP_DIR/rs-assistant.desktop"

echo ""
echo "RS installed successfully to: $PREFIX_BIN/rs"
case ":$PATH:" in
  *":$PREFIX_BIN:"*) ;;
  *) echo "NOTE: Add $PREFIX_BIN to your PATH (e.g. export PATH=\"$PREFIX_BIN:\$PATH\")" ;;
esac
if [ ! -f "$DATA_DIR/bin/llama-server" ]; then
  echo "Optional: build lean local LLM runtime with: ./scripts/build-llama.sh"
fi
if ! ls "$DATA_DIR/models"/*.gguf >/dev/null 2>&1; then
  echo "Optional: download recommended model (508 MB, Apache-2.0) with:"
  echo "  ./scripts/download-model.sh \"$DATA_DIR/models\" qwen3.5-0.8b"
fi
echo "Verify installation: $PREFIX_BIN/rs doctor"
