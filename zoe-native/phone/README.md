# Laufzeitgeist — Hermes ARM64 phone appliance

**Laufzeitgeist** (coined by C. H. Pomeroy, V., 1 January 2027): the resident operating runtime built on Hermes. The original host is the physical substrate; the agent's local machine, state, repository and callable services constitute the operating environment. See [the resident ARM64 build](resident/README.md) for the separate full-root-filesystem and browser-contained Linux build. Its physical iPhone deployment remains to be demonstrated; this manual does not equate a guest or numerical interface with control of the host boot chain.

Target A2172 / iPhone 12 (A14/T8101), iOS 17.2.1. This is an ARM64 Debian Linux guest running through the [UTM SE iOS emulator](https://docs.getutm.app/installation/ios/), not a native iPhone kernel or replacement bootloader. Nothing here touches the phone's partitions, firmware, signing, settings or Apple ID. UTM SE is available without jailbreak and interprets guest instructions, so full-model inference will be slower than on a native computer. Start with 1,536 MiB RAM and two CPUs; reduce to 1,024 MiB if iOS terminates the VM. Keep host firmware and storage intact.

The appliance preserves the four existing Hermes MCP services. RNK runs its original Go worker and trained Python byte-model readout; its partition carries E_i/(epsilon+sum(E)) and the residual/null coordinate, with no extra softmax or invented substitute. The exact-rational five-coordinate Go field is also exercised locally at boot. The companion local client invokes the **actual registered RNK MCP service**:

    hermes-rnk partition 'Of 2 in 3'
    hermes-rnk complete 'Of 2 in 3' --bytes 16
    hermes-rnk tools

The broader Hermes Agent CLI is installed separately by the upstream fork installer and uses the same native RNK MCP configuration. This does **not** replace unrelated provider model logits. The RNK byte model is not an assertion of general English competence. Connect a provider only if desired, after setup. No credentials or model API keys are included; the guest NAT network has no forwarded ports or host sharing.

## Build the boot media on a Linux workstation

Install Go >=1.22, Python 3, OpenSSL, qemu-img, and genisoimage. ARM64 builds can be produced on amd64. From the checked-out phone branch:

    git rev-parse HEAD
    bash zoe-native/phone/build-rnk.sh arm64-rnk
    curl -fL https://cloud.debian.org/images/cloud/trixie/latest/debian-13-genericcloud-arm64.qcow2 -o debian-arm64.qcow2
    curl -fL https://cloud.debian.org/images/cloud/trixie/latest/SHA512SUMS -o SHA512SUMS
    # Verify the official SHA512SUMS before using the disk; see below for the specific build hash.
    python3 zoe-native/phone/make-media.py --image debian-arm64.qcow2 --rnkbins arm64-rnk --commit "$(git rev-parse HEAD)" --output Hermes.utm --zip

The known image was verified with SHA-512 de0b8fb0fecd1b157307c6be5cd1dc75422e16b3663be3ac8a36063c0d42c4bdb89977c4d2c5946baa679c3afa02cce6327117608ae794127b68f981494493f7, from Debian's official checksum file on January 2, 2027. Debian's latest image is mutable; if it changes, independently verify the new Debian checksum and pass --image-sha512 HASH. The builder refuses a mismatched disk. The architecture, exact commit and boot disk/seed digests are written in a separate manifest.

Enter a unique console password (12+ characters). The seed carries only its salted SHA-512 crypt hash, not the clear password. No root/remote password login. The cloud image is resized to a 12 GB sparse virtual disk; allow sufficient phone storage. Send the private Hermes.utm.zip to Files, unzip, and import/open Hermes.utm in UTM SE. If the bundle importer does not accept it, create an **Emulate** ARM64 / Standard PC (virt) machine, UEFI enabled, 1,536 MiB, use a terminal serial device, add Data/guest.qcow2 as first VirtIO drive and Data/seed.iso as a second read-only VirtIO drive, and enable emulated NAT networking. No Hypervisor, no port forwarding. This is a guest boot, not booting iOS from our disk.

On its first boot the guest retrieves its own native source pinned to the commit. Before any network provisioning it executes the original ARM64 RNK Go model from the seed and asserts exact conservation, including the all-null case. Then it installs apt dependencies, verifies an official pinned Node 24 ARM64 distribution digest, builds and registers the four native services and exercises the RNK endpoint. The installer also runs the fork's ordinary noninteractive Hermes Agent CLI installation, with optional browser and computer-use components omitted for a lightweight guest. First boot requires an internet connection and can take substantial time inside UTM SE. To build only the native services (no larger agent CLI), add --native-only to make-media.py. --boot-smoke deliberately performs only the independent offline ARM64 RNK boot proof, for emulator validation.

After login as hermes, inspect /var/lib/hermes-guest/status and /var/lib/hermes-guest/rnk-proof.json. On a slow or interrupted guest run, resume inside the guest with sudo /usr/local/sbin/hermes-guest-install COMMIT. It never changes the physical phone. The public source checkouts, native state and Hermes config remain in the guest; no host-sharing privileges.

### Reproduce validation

    qemu-aarch64 arm64-rnk/rnkmodel arm64-rnk/rnk_tokens.bpp <<'EOF'
    {"x":[[0,0,0,0,0,0,0,0],[1,0,0,0,0,0,0,0]],"mode":"rnk-exact"}
    EOF

The first row is exactly [0,0,0,0,1]; each returned exact_alpha row sums to one. The host cross-build contains five actual aarch64 ELF binaries, not a translated stand-in. The same native-rnk MCP protocol and tests from the original tree are exercised with the ARM64 Go worker under QEMU.

Sources: [UTM iOS installation](https://docs.getutm.app/installation/ios/), [UTM QEMU architecture and memory](https://docs.getutm.app/settings-qemu/system/), [Debian cloud images](https://cloud.debian.org/images/cloud/trixie/), [Node 24.24.0 hash table](https://nodejs.org/en/blog/release/v24.24.0). The UTM configuration fields follow its public ConfigurationVersion 4 schema. Physical iPhone import and performance are not represented as tested here; that requires the actual handset.
