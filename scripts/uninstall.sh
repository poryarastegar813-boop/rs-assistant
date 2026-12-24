#!/usr/bin/env bash
set -euo pipefail

PREFIX_BIN="${RS_PREFIX_BIN:-$HOME/.local/bin}"
CONFIG_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/rs"
DATA_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/rs"
APP_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
PURGE=0

if [ "${1:-}" = "--purge-data" ]; then
  PURGE=1
fi

rm -f "$PREFIX_BIN/rs" "$DATA_DIR/bin/llama-server" "$APP_DIR/rs-assistant.desktop"
echo "Removed RS binaries and desktop entry."

if [ "$PURGE" -eq 1 ]; then
  rm -rf "$CONFIG_DIR" "$DATA_DIR"
  echo "Purged RS config, models, audit DB, and snapshots."
else
  echo "User config/history kept in $CONFIG_DIR and $DATA_DIR (pass --purge-data to remove)."
fi
