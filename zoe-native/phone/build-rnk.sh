#!/usr/bin/env bash
# Build the original Go modules for Linux ARM64 on a host with Go >=1.22.
set -euo pipefail
root=$(cd "$(dirname "$0")/../integrations/native-rnk" && pwd)
out=${1:?usage: build-rnk.sh output-directory}
mkdir -p "$out"; out=$(cd "$out" && pwd)
cd "$root"
export CGO_ENABLED=0 GOOS=linux GOARCH=arm64
for c in rnkprefix rnkfields rnkmodel holocron bpp-session; do
 go build -trimpath -buildvcs=false -o "$out/$c" ./cmd/"$c"
done
cp examples/rnk_tokens.bpp "$out/rnk_tokens.bpp"
(cd "$out";sha256sum rnkprefix rnkfields rnkmodel holocron bpp-session rnk_tokens.bpp > SHA256SUMS)
