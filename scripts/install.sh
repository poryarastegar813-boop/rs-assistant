#!/usr/bin/env bash
set -euo pipefail
PREFIX_BIN="${HOME}/.local/bin"
DATA_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/rs"
APP_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"

mkdir -p "$PREFIX_BIN" "$DATA_DIR/bin" "$DATA_DIR/models" "$APP_DIR"

if [ ! -f "dist/bin/rs" ]; then
  echo "Building rs..."
  mkdir -p dist/bin
  CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o dist/bin/rs ./cmd/rs
fi

install -m755 dist/bin/rs "$PREFIX_BIN/rs"
if [ -f "dist/bin/llama-server" ]; then
  install -m755 dist/bin/llama-server "$DATA_DIR/bin/llama-server"
fi
install -m644 packaging/arch/rs-assistant.desktop "$APP_DIR/rs-assistant.desktop"
echo "Installed RS to $PREFIX_BIN/rs"
echo "Run: rs doctor"
