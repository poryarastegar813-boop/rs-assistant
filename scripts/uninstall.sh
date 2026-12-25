#!/usr/bin/env bash
# RS — Safe Stop & Uninstall Script
# Usage:
#   bash scripts/uninstall.sh                # Stop running RS/LLM & uninstall binaries (keeps data/models)
#   bash scripts/uninstall.sh --stop-only    # Stop running RS/LLM processes only (do not uninstall)
#   bash scripts/uninstall.sh --purge-data   # Stop, uninstall, and delete config, DB, snapshots, models & build cache
set -euo pipefail

PREFIX_BIN="${RS_PREFIX_BIN:-$HOME/.local/bin}"
CONFIG_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/rs"
DATA_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/rs"
CACHE_DIR="${XDG_CACHE_HOME:-$HOME/.cache}/rs-build"
APP_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
PURGE=0
STOP_ONLY=0

for arg in "$@"; do
  case "$arg" in
    --purge-data) PURGE=1 ;;
    --stop-only)  STOP_ONLY=1 ;;
    -h|--help)
      sed -n '2,6p' "$0"
      exit 0
      ;;
    *)
      echo "Unknown option: $arg (use --stop-only or --purge-data)" >&2
      exit 2
      ;;
  esac
done

stop_procs() {
  local stopped=0
  if pkill -TERM -u "$(id -u)" -f '(^|/)rs[[:space:]]+(gui|serve)([[:space:]]|$)' 2>/dev/null; then
    stopped=1
  fi
  if pkill -TERM -u "$(id -u)" -f '(^|/)llama-server([[:space:]]|$)' 2>/dev/null; then
    stopped=1
  fi
  if [[ "$stopped" -eq 1 ]]; then
    sleep 1
    pkill -KILL -u "$(id -u)" -f '(^|/)rs[[:space:]]+(gui|serve)([[:space:]]|$)' 2>/dev/null || true
    pkill -KILL -u "$(id -u)" -f '(^|/)llama-server([[:space:]]|$)' 2>/dev/null || true
    echo "Stopped running RS / llama-server processes."
  else
    echo "No running RS or llama-server processes found."
  fi
}

stop_procs
if [[ "$STOP_ONLY" -eq 1 ]]; then
  exit 0
fi

rm -f "$PREFIX_BIN/rs" "$DATA_DIR/bin/llama-server" "$APP_DIR/rs-assistant.desktop"
echo "Removed RS binaries and desktop entry from $PREFIX_BIN and $APP_DIR."

if [[ "$PURGE" -eq 1 ]]; then
  rm -rf "$CONFIG_DIR" "$DATA_DIR" "$CACHE_DIR"
  echo "Purged RS config ($CONFIG_DIR), models/DB/snapshots ($DATA_DIR), and build cache ($CACHE_DIR)."
else
  echo "User config/history/models kept in $CONFIG_DIR and $DATA_DIR (pass --purge-data to delete everything)."
fi

if command -v pacman >/dev/null 2>&1 && pacman -Qi rs-assistant >/dev/null 2>&1; then
  echo "NOTE: Native Arch package detected. Remove it with: sudo pacman -R rs-assistant"
fi
