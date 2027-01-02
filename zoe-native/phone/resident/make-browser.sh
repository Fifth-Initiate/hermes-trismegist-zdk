#!/bin/bash
set -euo pipefail
image=${1:?container image tag}
out=${2:?output directory}
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$out"
out=$(cd "$out" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
curl -fL --retry 3 https://github.com/container2wasm/container2wasm/releases/download/v0.8.5/container2wasm-v0.8.5-linux-amd64.tar.gz -o "$work/c2w.tar.gz"
echo "95112619c1d9dd61d2b1000ac5695e935ec05c100f6a854c093e0f3c875908f4  $work/c2w.tar.gz" | sha256sum -c -
tar -xzf "$work/c2w.tar.gz" -C "$work"
"$work/c2w" --show-dockerfile > "$work/Dockerfile"
python3 - "$work/Dockerfile" <<'PY'
import sys
from pathlib import Path
p=Path(sys.argv[1]);s=p.read_text()
start=s.index('FROM qemu-emscripten-dev AS qemu-emscripten-dev-aarch64')
end=s.index('FROM scratch AS js-qemu-aarch64-base',start)
b=s[start:end]
assert b.count('-sTOTAL_MEMORY=2300MB')==1
b=b.replace('-sTOTAL_MEMORY=2300MB','-sTOTAL_MEMORY=1536MB -lidbfs.js')
assert b.count('addFunction,removeFunction,TTY,FS')==1
b=b.replace('addFunction,removeFunction,TTY,FS','addFunction,removeFunction,TTY,FS,addRunDependency,removeRunDependency')
p.write_text(s[:start]+b+s[end:])
PY
"$work/c2w" --dockerfile "$work/Dockerfile" --target-arch aarch64 --to-js --build-arg VM_MEMORY_SIZE_MB=768 --build-arg VM_CORE_NUMS=1 "$image" "$out/"
mkdir -p "$out/vendor"
# Runtime resources are vendored; there are no CDN requests from the handset.
curl -fsSL --retry 3 https://registry.npmjs.org/@xterm/xterm/-/xterm-5.5.0.tgz -o "$work/xterm.tgz"
printf '%s  %s\n' "$(openssl dgst -sha512 -binary "$work/xterm.tgz" | openssl base64 -A)" xterm
test "$(openssl dgst -sha512 -binary "$work/xterm.tgz" | openssl base64 -A)" = 'hqJHYaQb5OptNunnyAnkHyM8aCjZ1MEIDTQu1iIbbTD/xops91NB5yq1ZK/dC2JDbVWtF23zUtl9JE2NqwT87A=='
tar -xOzf "$work/xterm.tgz" package/lib/xterm.js > "$out/vendor/xterm.js"
tar -xOzf "$work/xterm.tgz" package/css/xterm.css > "$out/vendor/xterm.css"
curl -fsSL --retry 3 https://registry.npmjs.org/xterm-pty/-/xterm-pty-0.10.1.tgz -o "$work/pty.tgz"
test "$(openssl dgst -sha512 -binary "$work/pty.tgz" | openssl base64 -A)" = 'fF4x2iTTE2PmFRaZfQbO8iZB59Krf3q0ORAyYgesGFRGjUDJX36MpsjRVdmdIdA+HEzBcqMAcxzvaW7/rI088w=='
tar -xOzf "$work/pty.tgz" package/index.js > "$out/vendor/pty.js"
cp "$here"/{index.html,resident.js,serve.py} "$out/"
cd "$out"
find . -type f -print0 | sort -z | xargs -0 sha256sum > "$work/SHA256SUMS"
cp "$work/SHA256SUMS" .
