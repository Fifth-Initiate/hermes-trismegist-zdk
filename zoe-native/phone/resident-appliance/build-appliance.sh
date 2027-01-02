#!/bin/bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
archive=$(realpath "${1:?rootfs tar.gz required}")
out=${2:?output directory required}
mkdir -p "$out"; out=$(cd "$out" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
curl -fL --retry 3 https://cloud.debian.org/images/cloud/trixie/latest/debian-13-genericcloud-arm64.qcow2 -o "$work/base.qcow2"
printf '%s  %s\n' de0b8fb0fecd1b157307c6be5cd1dc75422e16b3663be3ac8a36063c0d42c4bdb89977c4d2c5946baa679c3afa02cce6327117608ae794127b68f981494493f7 "$work/base.qcow2" | sha512sum -c -
bundle="$out/Laufzeitgeist.utm"
mkdir -p "$bundle/Data"
cp "$here/config.plist" "$bundle/config.plist"
disk="$bundle/Data/guest.qcow2"
qemu-img create -f qcow2 "$disk" 16G
export LIBGUESTFS_BACKEND=direct
sudo -E virt-resize --expand /dev/sda1 "$work/base.qcow2" "$disk"
rm "$work/base.qcow2"
sudo -E guestfish --rw -a "$disk" -i <<GUEST
mkdir-p /opt/hermes-root
tar-in "$archive" /opt/hermes-root compress:gzip
mkdir-p /usr/local/sbin
upload "$here/hermes-console" /usr/local/sbin/hermes-console
chmod 0755 /usr/local/sbin/hermes-console
upload "$here/hermes-console.service" /etc/systemd/system/hermes-console.service
mkdir-p /etc/systemd/system/multi-user.target.wants
ln-sf ../hermes-console.service /etc/systemd/system/multi-user.target.wants/hermes-console.service
ln-sf /dev/null /etc/systemd/system/serial-getty@ttyAMA0.service
touch /etc/cloud/cloud-init.disabled
GUEST
# Verify the imported artifact with a disposable overlay, never mutate the release image.
qemu-img create -f qcow2 -F qcow2 -b "$disk" "$work/boot-test.qcow2"
sudo -E guestfish --rw -a "$work/boot-test.qcow2" -i touch /etc/hermes-ci-check
log="$out/guest-boot.log"
firmware=/usr/share/qemu-efi-aarch64/QEMU_EFI.fd
test -f "$firmware"
qemu-system-aarch64 -machine virt -cpu cortex-a72 -m 1536 -smp 2 \
  -bios "$firmware" -drive if=virtio,format=qcow2,file="$work/boot-test.qcow2" \
  -device virtio-rng-pci -nic none -display none -serial "file:$log" -monitor none -no-reboot &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; rm -rf "$work"' EXIT
for i in $(seq 1 600); do
  if grep -q HERMES_RESIDENT_GUEST_READY "$log" 2>/dev/null; then break; fi
  if ! kill -0 "$pid" 2>/dev/null; then tail -100 "$log"; exit 1; fi
  sleep 1
done
grep -q HERMES_RESIDENT_GUEST_READY "$log" || { tail -100 "$log"; exit 1; }
sleep 10
kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true
qemu-img check "$disk"
(cd "$out" && zip -q -1 -r Laufzeitgeist.utm.zip Laufzeitgeist.utm && sha256sum Laufzeitgeist.utm.zip > Laufzeitgeist.utm.sha256)
