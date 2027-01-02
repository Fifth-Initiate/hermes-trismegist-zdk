#!/bin/sh
set -eu
cd "$(dirname "$0")"
python3 -m venv .venv
.venv/bin/python -m pip install -r requirements.txt
# A Windows build uses the executable names rnkprefix.exe, rnkfields.exe, rnkmodel.exe.
for component in rnkprefix rnkfields rnkmodel holocron; do go build -buildvcs=false -o "$component" ./cmd/"$component"; done
.venv/bin/python -m unittest -v test_rnk_runtime test_rnk_mcp test_source_transport_mcp
