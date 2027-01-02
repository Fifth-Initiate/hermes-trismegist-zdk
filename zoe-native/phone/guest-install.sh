#!/usr/bin/env bash
# Provision a clean ARM64 Linux guest. Never run against iOS or a physical disk.
set -euo pipefail
umask 077
commit=${1:?usage: guest-install.sh <published-40-hex-commit> [--native-only]}
mode=${2:-}
[[ $commit =~ ^[0-9a-f]{40}$ ]] || { echo 'Commit must be an exact Git SHA' >&2; exit 2; }
[[ $(uname -s) == Linux && $(uname -m) == aarch64 ]] || { echo 'Requires ARM64 Linux guest' >&2; exit 2; }
[[ $(id -u) == 0 ]] || { echo 'Run as root inside the guest, e.g. sudo guest-install.sh' >&2; exit 2; }
[[ -z $mode || $mode == --native-only ]] || exit 2
id hermes >/dev/null
home=/home/hermes
hhome=$home/.hermes
repo=https://github.com/Fifth-Initiate/hermes-trismegist-zdk.git
branch=iphone12-arm64-hermes
status=/var/lib/hermes-guest
mkdir -p "$status"
chmod 755 "$status"
trap 'printf "failed at line %s\n" "$LINENO" > "$status/status"; chmod 644 "$status/status"' ERR
printf 'installing native services\n' > "$status/status"
chmod 644 "$status/status"
export DEBIAN_FRONTEND=noninteractive
apt-get -o Acquire::Retries=3 update
apt-get -y --no-install-recommends install ca-certificates curl git openssl xz-utils python3 python3-numpy python3-yaml python3-venv build-essential make libgmp-dev zlib1g-dev golang-go sudo
# Node 24 binary from the official published release; pinned digest from its signed checksum table.
node_version=24.24.0
node_sha=1d72b6c0f94bed300f455af7a57c373b1b899cf6768c51176b336a200db5de31
install -d -o hermes -g hermes "$home/.local" "$home/.local/opt" "$home/.local/bin" "$hhome"
node_root=$home/.local/opt/node-v$node_version-linux-arm64
if ! test -x "$node_root/bin/node"; then
    node_archive=$(mktemp)
    curl -fL --retry 3 "https://nodejs.org/dist/v$node_version/node-v$node_version-linux-arm64.tar.xz" -o "$node_archive"
    printf '%s  %s\n' "$node_sha" "$node_archive" | sha256sum -c -
    install -d -o hermes -g hermes "$node_root"
    tar -xJf "$node_archive" --strip-components=1 --no-same-owner -C "$node_root"
    chown -R hermes:hermes "$node_root"
    rm -f "$node_archive"
fi
install -d -o hermes -g hermes "$home/.local/bin" "$hhome"
runuser -u hermes -- ln -sfn "$node_root/bin/node" "$home/.local/bin/node"
runuser -u hermes -- "$node_root/bin/node" --version
checkout=$home/hermes-native
if ! test -d "$checkout/.git"; then
    runuser -u hermes -- git clone --filter=blob:none --sparse --depth 1 --no-checkout --branch "$branch" "$repo" "$checkout"
fi
[[ $(runuser -u hermes -- git -C "$checkout" remote get-url origin) == "$repo" ]] || { echo 'Existing checkout has a different origin' >&2; exit 2; }
runuser -u hermes -- git -C "$checkout" sparse-checkout set zoe-native
runuser -u hermes -- git -C "$checkout" fetch --filter=blob:none --depth 1 origin "$commit"
runuser -u hermes -- git -C "$checkout" checkout --detach "$commit"
[[ $(runuser -u hermes -- git -C "$checkout" rev-parse HEAD) == "$commit" ]]
runuser -u hermes -- env HOME="$home" PATH="$home/.local/bin:/usr/bin:/bin" /usr/bin/python3 "$checkout/zoe-native/install.py" --home "$hhome"
runuser -u hermes -- ln -sfn "$checkout/zoe-native/phone/rnk_cli.py" "$home/.local/bin/hermes-rnk"
runuser -u hermes -- chmod +x "$checkout/zoe-native/phone/rnk_cli.py"
runuser -u hermes -- env HOME="$home" PATH="$home/.local/bin:/usr/bin:/bin" /usr/bin/python3 "$checkout/zoe-native/phone/smoke.py" "$hhome"
printf 'native ready; pinned git %s\n' "$commit" > "$status/status"
if [[ $mode == --native-only ]]; then exit 0; fi
# The main Hermes CLI is separate from its native MCP endpoint; no provider credentials are set.
# Use the exact fork installer with the light CLI profile.
installer=$(mktemp)
curl -fsSL --retry 3 "https://raw.githubusercontent.com/Fifth-Initiate/hermes-trismegist-zdk/$commit/scripts/install.sh" -o "$installer"
chmod 644 "$installer"
if runuser -u hermes -- env HOME="$home" PATH="$home/.local/bin:/usr/bin:/bin" HERMES_REPO_URL="$repo"  bash "$installer" --branch "$branch" --commit "$commit" --channel main --dir "$home/hermes-agent" --hermes-home "$hhome"  --non-interactive --skip-browser --skip-computer-use --no-gateway-service; then
    # Retain configuration and re-register native MCP endpoints after CLI installation.
    runuser -u hermes -- env HOME="$home" PATH="$home/.local/bin:/usr/bin:/bin" /usr/bin/python3 "$checkout/zoe-native/phone/smoke.py" "$hhome"
    printf 'native + Hermes Agent CLI ready; pinned git %s\n' "$commit" > "$status/status"
else
    printf 'native ready; Hermes Agent CLI install failed; retry guest-install.sh\n' > "$status/status"
    rm -f "$installer"
    exit 1
fi
rm -f "$installer"
