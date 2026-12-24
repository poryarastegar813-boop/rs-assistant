#!/usr/bin/env bash
set -euo pipefail
MODEL_DIR="${1:-$HOME/.local/share/rs/models}"
CHOICE="${2:-qwen3.5-0.8b}"
mkdir -p "$MODEL_DIR"

case "$CHOICE" in
  qwen3-0.6b)
    URL="https://huggingface.co/unsloth/Qwen3-0.6B-GGUF/resolve/main/Qwen3-0.6B-Q4_K_M.gguf"
    OUT="$MODEL_DIR/Qwen3-0.6B-Q4_K_M.gguf"
    ;;
  qwen2.5-0.5b)
    URL="https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/resolve/main/qwen2.5-0.5b-instruct-q4_k_m.gguf"
    OUT="$MODEL_DIR/qwen2.5-0.5b-instruct-q4_k_m.gguf"
    ;;
  qwen3.5-0.8b)
    URL="https://huggingface.co/unsloth/Qwen3.5-0.8B-GGUF/resolve/main/Qwen3.5-0.8B-Q4_K_M.gguf"
    OUT="$MODEL_DIR/Qwen3.5-0.8B-Q4_K_M.gguf"
    ;;
  qwen3.5-2b)
    URL="https://huggingface.co/unsloth/Qwen3.5-2B-GGUF/resolve/main/Qwen3.5-2B-Q4_K_M.gguf"
    OUT="$MODEL_DIR/Qwen3.5-2B-Q4_K_M.gguf"
    ;;
  *)
    echo "Unknown model preset: $CHOICE (choose: qwen3.5-0.8b | qwen3.5-2b | qwen3-0.6b | qwen2.5-0.5b)" >&2
    exit 1
    ;;
esac

echo "Downloading $CHOICE -> $OUT"
curl -fSL -o "$OUT" "$URL"
sha256sum "$OUT"
echo "Done! Configure RS model_path to: $OUT"
