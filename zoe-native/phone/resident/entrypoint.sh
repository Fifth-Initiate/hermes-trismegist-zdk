#!/bin/bash
set -euo pipefail
# The browser mounts a private durable disk at /resident. Never fall back silently.
mountpoint -q /resident || { echo 'Missing resident volume' >&2; exit 1; }
chmod 700 /resident
chown hermes:hermes /resident
# Preserve the actual source and Git repository, including compiled workers.
for dir in .hermes hermes-native hermes-agent; do
    if [[ ! -e "/resident/$dir" ]]; then
        cp -a "/home/hermes/$dir" "/resident/$dir"
    fi
    if [[ ! -L "/home/hermes/$dir" ]]; then
        mv "/home/hermes/$dir" "/home/hermes/$dir.image"
        ln -s "/resident/$dir" "/home/hermes/$dir"
    fi
done
cd /resident/hermes-agent
exec runuser -u hermes -- env HOME=/home/hermes PATH=/home/hermes/.local/bin:/usr/local/bin:/usr/bin:/bin /bin/bash -c 'hermes; exec bash -i'
