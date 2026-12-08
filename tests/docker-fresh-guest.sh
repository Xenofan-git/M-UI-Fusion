#!/bin/bash
# Invoked by cloud-init only in the GitHub-hosted disposable cloud VM.
set -Eeuo pipefail
umask 077
[[ "$(hostname -s)" == mui-fresh-ci ]]
case "$(systemd-detect-virt)" in qemu|kvm) ;; *) exit 2;; esac
payload=/var/lib/mui-ci-payload
work=/var/lib/mui-ci-proof
root=/opt/m-ui-fusion-docker
name=m-ui-fusion
stage=${1:?}
failure(){
 rc=$?
 set +e
 if ((rc)); then
  printf 'MUI_FRESH_FAILURE stage=%s rc=%s\n' "$stage" "$rc" >/dev/console
  # The installer and credential outputs stay private in the guest.
  systemctl is-active docker || true
  docker inspect --format 'running={{.State.Running}} exit={{.State.ExitCode}} image={{.Image}}' "$name" 2>/dev/null || true
  systemctl --no-block poweroff
 fi
}
trap failure EXIT
if [[ "$stage" == initial ]]; then
 export DEBIAN_FRONTEND=noninteractive
 (cd "$payload"; sha256sum --quiet -c SHA256SUMS)
 ! command -v docker >/dev/null
 test ! -e /var/lib/docker
 if command -v curl >/dev/null; then apt-get -y remove curl > /var/tmp/mui-ci-apt.log 2>&1; fi
 ! command -v curl >/dev/null
 echo MUI_FRESH_INITIAL_NO_DOCKER_OR_CURL >/dev/console
 mkdir -m 0700 "$work"
 cp "$payload/"{docker-install.sh,docker-functional.py,docker-fresh-guest.sh,image-id} "$work/"
 # Use the actual built candidate, not whatever stable tag is public at this
 # point. Distro Docker starts normally; this isolated one-time hook seeds
 # its real image store with a SHA-verified offline file, before the installer
 # resolves --local-image. The normal installer and APT path are not stubbed.
 mkdir -p /etc/systemd/system/docker.service.d
 cat > /etc/systemd/system/docker.service.d/99-mui-ci-image.conf <<'UNIT'
[Service]
ExecStartPost=/usr/bin/docker -H unix:///var/run/docker.sock image load -i /var/lib/mui-ci-payload/candidate.tar.gz
UNIT
 systemctl daemon-reload
 bash "$work/docker-install.sh" --install --local-image --port 45203 >"$work/install.log" 2>&1
 rm /etc/systemd/system/docker.service.d/99-mui-ci-image.conf
 systemctl daemon-reload
 command -v curl >/dev/null
 systemctl is-active --quiet docker
 systemctl is-enabled --quiet docker
 [[ "$(docker inspect --format '{{.Image}} {{.State.Running}}' "$name")" == "$(cat "$work/image-id") true" ]]
 python3 "$work/docker-functional.py" fresh "$work" "$work/install.log"
 cat /proc/sys/kernel/random/boot_id >"$work/boot-id"
 sha256sum "$root/core/mihomo" >"$work/core.sha"
 python3 "$work/docker-functional.py" snapshot "$work" >"$work/state.before"
 docker inspect --format '{{.Id}}' "$name" >"$work/container-id"
 cat >/etc/systemd/system/mui-ci-postboot.service <<'UNIT'
[Unit]
Description=M-UI Fusion clean VM acceptance after a real reboot
After=docker.service
Requires=docker.service
ConditionPathExists=/var/lib/mui-ci-proof/boot-id
[Service]
Type=oneshot
ExecStart=/bin/bash /var/lib/mui-ci-proof/docker-fresh-guest.sh reboot
[Install]
WantedBy=multi-user.target
UNIT
 systemctl daemon-reload
 systemctl enable mui-ci-postboot.service
 echo MUI_FRESH_BOOTSTRAP_PASS >/dev/console
 systemctl --no-block reboot
 exit 0
fi
[[ "$stage" == reboot ]]
[[ "$(cat /proc/sys/kernel/random/boot_id)" != "$(cat "$work/boot-id")" ]]
[[ "$(docker inspect --format '{{.Id}} {{.State.Running}} {{.HostConfig.RestartPolicy.Name}}' "$name")" == "$(cat "$work/container-id") true unless-stopped" ]]
sha256sum --quiet -c "$work/core.sha"
python3 "$work/docker-functional.py" snapshot "$work" >"$work/state.after"
cmp -s "$work/state.before" "$work/state.after"
# Wait for the automatically started daemon and panel to reach authenticated readiness.
ok=0
for i in {1..25}; do
 if python3 "$work/docker-functional.py" fresh "$work" "$work/install.log" >"$work/reboot-auth.log" 2>&1; then ok=1; break; fi
 sleep 2
done
((ok))
echo MUI_FRESH_REBOOT_PASS >/dev/console
systemctl --no-block poweroff
