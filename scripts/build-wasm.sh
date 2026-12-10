#!/bin/sh
# Builds the engine to WebAssembly for the web viewer: web/public/engine/
# gets hwatu.wasm and wasm_exec.js, the small loader Go ships for it (it must
# come from the same Go version that built the .wasm). Both are build output,
# so they are git-ignored; npm run dev and build call this first.
set -e
cd "$(dirname "$0")/.."
out=web/public/engine
mkdir -p "$out"
# -s -w leaves out debug symbols: about a third smaller.
(cd engine && GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o "../$out/hwatu.wasm" ./cmd/wasm)
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
echo "built $out/hwatu.wasm ($(wc -c < "$out/hwatu.wasm" | tr -d ' ') bytes)"
