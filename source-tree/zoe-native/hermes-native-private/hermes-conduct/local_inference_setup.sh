#!/usr/bin/env bash
# Install the pinned public CPU runtime and model, entirely in the selected directory.
set -euo pipefail
root="${1:?usage: local_inference_setup.sh /absolute/local/inference/path}"
mkdir -p "$root"
cd "$root"
curl -fsSL --retry 2 https://github.com/ggml-org/llama.cpp/releases/download/b13792/llama-b13792-bin-ubuntu-x64.tar.gz -o llama.tar.gz
printf '%s\n' '7529fb6e7737c5cabea88703ca02d604482d3557c81c079ae6a5c9054fac32b5  llama.tar.gz' | sha256sum -c -
mkdir -p runtime
tar -xzf llama.tar.gz -C runtime --strip-components=1
curl -fsSL --retry 2 https://huggingface.co/NousResearch/Hermes-3-Llama-3.2-3B-GGUF/resolve/df6ca7525a9c96894ca318b25cae079979d902a0/Hermes-3-Llama-3.2-3B.Q4_K_M.gguf -o model.gguf
printf '%s\n' '91776fe0f6cd7483d9d5e06162fdd1f8f0262c15ced269791b4d96a655e8a5a2  model.gguf' | sha256sum -c -
python3 - <<'PYKEY'
import os,secrets
from pathlib import Path
p=Path("local-api-key")
if not p.exists():
    fd=os.open(p,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
    with os.fdopen(fd,"w") as f:f.write(secrets.token_urlsafe(32)+"\n")
PYKEY
