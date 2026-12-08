#!/bin/bash
# GitHub-hosted CI only: build a throwaway VM from an official cloud image.
# No package removal, rebinding or reboot of the runner's own Docker engine.
set -euo pipefail
test "${GITHUB_ACTIONS:-}" = true
test "${RUNNER_ENVIRONMENT:-}" = github-hosted
arch=${1:?}; distro=${2:?}; mode=${3:-candidate}
[[ "$mode" == candidate || "$mode" == public ]]
image=ghcr.io/xenofan-git/m-ui-fusion:v1.0.0
d="$RUNNER_TEMP/mui-docker-$arch-$distro"
mkdir -p "$d"
case "$arch" in
 amd64) [[ "$(uname -m)" == x86_64 ]]; pkgs=(qemu-system-x86); qemu=qemu-system-x86_64; machine=q35; cpu=max;;
 arm64) [[ "$(uname -m)" == aarch64 ]]; pkgs=(qemu-system-arm qemu-efi-aarch64); qemu=qemu-system-aarch64; machine=virt,gic-version=3; cpu=cortex-a76;;
 *) exit 2;;
esac
case "$distro" in
 debian13) url=https://cloud.debian.org/images/cloud/trixie/latest; disk=debian-13-genericcloud-$arch.qcow2; sums=SHA512SUMS; check=sha512sum;;
 ubuntu2404) url=https://cloud-images.ubuntu.com/noble/current; disk=noble-server-cloudimg-$arch.img; sums=SHA256SUMS; check=sha256sum;;
 *) exit 2;;
esac
sudo apt-get update -qq
sudo apt-get install -y --no-install-recommends "${pkgs[@]}" qemu-utils cloud-image-utils e2fsprogs
curl -fsSL --retry 3 "$url/$sums" -o "$d/$sums"
curl -fsSL --retry 3 "$url/$disk" -o "$d/$disk"
(cd "$d"; awk -v n="$disk" '$2==n || $2=="*"n {print $1"  "n; found++}END{if(found!=1)exit 1}' "$sums" | "$check" -c -)
qemu-img create -f qcow2 -F qcow2 -b "$d/$disk" "$d/run.qcow2" 18G
mkdir "$d/payload"
printf '%s\n' "$mode" > "$d/payload/install-mode"
if [[ "$mode" == public ]]; then
 base=https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.0
 cfg=$(mktemp -d)
 trap 'rm -rf "$cfg"' EXIT
 docker --config "$cfg" pull --platform "linux/$arch" "$image"
 for asset in docker-install.sh DOCKER-SHA256SUMS; do
  curl -fsSL --proto '=https' --proto-redir '=https' --retry 4 "$base/$asset" -o "$d/payload/$asset"
 done
 (cd "$d/payload"; grep -E '^[0-9a-f]{64}  docker-install[.]sh$' DOCKER-SHA256SUMS | sha256sum --strict -c -)
else
 docker image save "$image" | gzip -1 > "$d/payload/candidate.tar.gz"
 install -m 0644 docker-install.sh "$d/payload/"
fi
# Daemon image ID semantics differ between containerd and legacy image
# stores. Verify the archive and the actual running executables byte-for-byte,
# as well as local tag/container identity inside the guest.
cid=$(docker create "$image")
docker cp "$cid:/opt/m-ui/bin/m-ui" "$d/panel.exe"
docker cp "$cid:/opt/m-ui/bootstrap/mihomo" "$d/core.exe"
docker rm -v "$cid" >/dev/null
sha256sum "$d/panel.exe" "$d/core.exe" | cut -d' ' -f1 > "$d/payload/image-files.sha"
rm -f -- "$d/panel.exe" "$d/core.exe"
install -m 0644 tests/docker-functional.py tests/docker-fresh-guest.sh "$d/payload/"
(cd "$d/payload"; sha256sum -- * > SHA256SUMS)
size=$(du -sm "$d/payload" | cut -f1)
truncate -s "$((size+80))M" "$d/payload.ext4"
mkfs.ext4 -q -L MUI_CI_PAYLOAD -d "$d/payload" "$d/payload.ext4"
cat > "$d/user-data" <<'YAML'
#cloud-config
hostname: mui-fresh-ci
manage_etc_hosts: true
ssh_pwauth: false
disable_root: true
package_update: false
package_upgrade: false
runcmd:
  - [mkdir, -p, /var/lib/mui-ci-payload]
  - [mount, -o, ro, LABEL=MUI_CI_PAYLOAD, /var/lib/mui-ci-payload]
  - [bash, /var/lib/mui-ci-payload/docker-fresh-guest.sh, initial]
YAML
printf '%s\n' 'instance-id: mui-fresh-ci' 'local-hostname: mui-fresh-ci' > "$d/meta-data"
cloud-localds "$d/seed.img" "$d/user-data" "$d/meta-data"
args=(-smp 2 -m 3072 -display none -monitor none -serial stdio
 -drive "if=virtio,format=qcow2,file=$d/run.qcow2"
 -drive "if=virtio,format=raw,readonly=on,file=$d/seed.img"
 -drive "if=virtio,format=raw,readonly=on,file=$d/payload.ext4"
 -netdev user,id=n0,restrict=off -device virtio-net-pci,netdev=n0,romfile=)
if [[ "$arch" == arm64 ]]; then
 cp /usr/share/AAVMF/AAVMF_VARS.fd "$d/vars.fd"
 args+=(-drive if=pflash,format=raw,readonly=on,file=/usr/share/AAVMF/AAVMF_CODE.fd -drive "if=pflash,format=raw,file=$d/vars.fd")
fi
accel=tcg,thread=multi
if [[ -r /dev/kvm && -w /dev/kvm ]]; then
 probe_rc=0
 timeout 3 "$qemu" -machine "$machine" -accel kvm -cpu host -smp 1 -m 128 -nodefaults -display none -monitor none -serial none -S >/dev/null 2>&1 || probe_rc=$?
 if [[ "$probe_rc" == 124 ]]; then accel=kvm; cpu=host; fi
fi
printf 'Disposable cloud VM: %s %s (%s)\n' "$distro" "$arch" "$accel"
timeout 4500 "$qemu" -machine "$machine" -accel "$accel" -cpu "$cpu" "${args[@]}" 2>&1 | tee "$d/console.log"
grep -q 'MUI_FRESH_IMAGE_BYTES_PASS' "$d/console.log"
grep -q 'MUI_FRESH_BOOTSTRAP_PASS' "$d/console.log"
grep -q 'MUI_FRESH_REBOOT_PASS' "$d/console.log"

if [[ "$mode" == candidate ]]; then grep -q 'MUI_FRESH_REGISTRY_FAILURE_PASS' "$d/console.log"; fi
