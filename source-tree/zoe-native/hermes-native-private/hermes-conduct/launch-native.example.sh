#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
export HERMES_HOME="$root/hermes-agent-self-hosted-profile"
export XDG_CACHE_HOME="$root/hermes-agent-self-hosted/.local-cache"
export XDG_STATE_HOME="$root/hermes-agent-self-hosted/.local-state"
"$root/hermes-local-inference/start.sh" >&2
exec "$root/hermes-agent-self-hosted/.venv/bin/python" "$root/hermes-native-private/hermes-conduct/local_turn.py" --checkout "$root/hermes-agent-self-hosted" --home "$root/hermes-agent-self-hosted-profile" --key-file "$root/hermes-local-inference/local-api-key" "$@"
