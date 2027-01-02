#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if curl -fsS --max-time 2 http://127.0.0.1:18081/health >/dev/null 2>&1; then
  printf 'Local inference already active.\n'
else
  nohup ./runtime/llama-server --model "$PWD/model.gguf" --alias hermes3-local --ctx-size 65536 --cache-type-k q4_0 --cache-type-v q4_0 --flash-attn on --parallel 1 --threads 8 --n-gpu-layers 0 --jinja --host 127.0.0.1 --port 18081 --api-key-file "$PWD/local-api-key" --no-webui > server.log 2>&1 </dev/null &
  printf '%s\n' "$!" > server.pid
fi

for i in {1..60}; do
  if curl -fsS --max-time 2 http://127.0.0.1:18081/health >/dev/null 2>&1; then
    exit 0
  fi
  sleep 1
done
printf 'Local inference server did not become ready.\n' >&2
exit 1
