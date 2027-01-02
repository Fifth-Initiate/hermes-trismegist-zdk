#!/usr/bin/env bash
# Build the untouched RNK kernel for browser-local execution.
set -euo pipefail
base=$(cd "$(dirname "$0")" && pwd)
out=${1:?usage: build-web.sh output-directory}
mkdir -p "$out";out=$(cd "$out" && pwd)
cp "$base"/web/* "$out/"
root=$base/../integrations/native-rnk
(cd "$root"; CGO_ENABLED=0 GOOS=js GOARCH=wasm go build -trimpath -buildvcs=false -ldflags='-s -w' -o "$out/rnk.wasm" ./cmd/rnkweb)
goroot=$(go env GOROOT)
if test -f "$goroot/lib/wasm/wasm_exec.js";then cp "$goroot/lib/wasm/wasm_exec.js" "$out/";else cp "$goroot/misc/wasm/wasm_exec.js" "$out/";fi
cp "$goroot/LICENSE" "$out/Go-LICENSE.txt"
cp "$root/examples/rnk_tokens.bpp" "$out/"
(cd "$out";sha256sum rnk.wasm wasm_exec.js rnk_tokens.bpp > SHA256SUMS)
