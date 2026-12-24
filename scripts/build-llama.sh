#!/usr/bin/env bash
set -euo pipefail
LLAMA_SRC="${1:-$HOME/.cache/rs-build/llama.cpp}"
BUILD_DIR="${2:-$HOME/.cache/rs-build/llama-build}"
OUT_DIR="${3:-$HOME/.local/share/rs/bin}"

if [ ! -d "$LLAMA_SRC" ]; then
  git clone --depth 1 https://github.com/ggml-org/llama.cpp.git "$LLAMA_SRC"
fi

cmake -S "$LLAMA_SRC" -B "$BUILD_DIR" \
  -DCMAKE_BUILD_TYPE=Release \
  -DBUILD_SHARED_LIBS=OFF \
  -DGGML_NATIVE=OFF \
  -DGGML_SSE42=ON \
  -DGGML_AVX=ON \
  -DGGML_AVX2=ON \
  -DGGML_F16C=ON \
  -DGGML_FMA=ON \
  -DGGML_AVX512=OFF \
  -DGGML_OPENMP=OFF \
  -DLLAMA_BUILD_TESTS=OFF \
  -DLLAMA_BUILD_EXAMPLES=OFF \
  -DLLAMA_BUILD_SERVER=ON \
  -DLLAMA_CURL=OFF \
  -DLLAMA_OPENSSL=OFF

cmake --build "$BUILD_DIR" --target llama-server -j"$(nproc)"
strip "$BUILD_DIR/bin/llama-server"
mkdir -p "$OUT_DIR"
cp "$BUILD_DIR/bin/llama-server" "$OUT_DIR/llama-server"
ls -lh "$OUT_DIR/llama-server"
