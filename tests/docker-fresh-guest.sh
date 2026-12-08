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
  systemctl is-active docker >/dev/console || true
  for f in "$work/bootstrap.log" "$work/image-load.log" "$work/install.log"; do
   [[ -f "$f" ]] || continue
   grep -Ei 'No such (image|object)|ERROR:|failed:|unsupported|invalid|rollback|^Loaded image:' "$f" | grep -Eiv 'password|token|secret|Authorization' | tail -15 >/dev/console || true
  done
  journalctl -b -u docker --no-pager -o cat | grep -Ei 'failed|error|daemon has completed initialization' | grep -Eiv 'password|token|secret|Authorization' | tail -18 >/dev/console || true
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
 cp "$payload/"{docker-install.sh,docker-functional.py,docker-fresh-guest.sh,image-files.sha} "$work/"
 if [[ "$(cat "$payload/install-mode")" == public ]]; then
  # Exact anonymous public artifact: one invocation on a Docker-less host.
  bash "$work/docker-install.sh" --install --port 45203 >"$work/install.log" 2>&1
 else
  # The unpublished candidate is not in GHCR yet. Invoke the unchanged
  # installer initially with its no-pull test switch: it must install and start
  # the real distro Docker Engine, then fail only when resolving the absent
  # image. Load the checksum-verified architecture image without any config
  # overrides or systemd hooks and invoke it again.
  if bash "$work/docker-install.sh" --install --local-image --port 45203 >"$work/bootstrap.log" 2>&1; then
   echo 'Unexpected success before the candidate was loaded' >&2
   exit 1
  fi
  docker info >/dev/null
  ! docker container inspect "$name" >/dev/null 2>&1
  ! docker image inspect ghcr.io/xenofan-git/m-ui-fusion:v1.0.0 >/dev/null 2>&1
  grep -Ei 'required|No such image|No such object' "$work/bootstrap.log" | grep -Eiq 'No such (image|object)'
  docker image load -i "$payload/candidate.tar.gz" >"$work/image-load.log" 2>&1
  bash "$work/docker-install.sh" --install --local-image --port 45203 >"$work/install.log" 2>&1
 fi
 command -v curl >/dev/null
 systemctl is-active --quiet docker
 systemctl is-enabled --quiet docker
 stage=image-identity
 loaded="$(docker image inspect --format '{{.Id}}' ghcr.io/xenofan-git/m-ui-fusion:v1.0.0)"
 [[ "$(docker inspect --format '{{.Image}} {{.State.Running}}' "$name")" == "$loaded true" ]]
 docker exec "$name" sha256sum /opt/m-ui/bin/m-ui /opt/m-ui/core/mihomo | cut -d' ' -f1 > "$work/actual-image-files.sha"
 cmp "$work/image-files.sha" "$work/actual-image-files.sha"
 echo MUI_FRESH_IMAGE_BYTES_PASS >/dev/console
 stage=authenticated-panel
 if ! python3 "$work/docker-functional.py" fresh "$work" "$work/install.log" >"$work/health.log" 2>&1; then
  grep -E '^FAIL: [a-zA-Z0-9 ()/_.-]+$' "$work/health.log"  >/dev/console || true
  exit 1
 fi
 stage=prepare-reboot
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
 # The registry failure fixture is limited to this disposable, otherwise
 # unmodified Docker host. Preserve the running panel and prove this is an
 # actual pull failure, not a local-image test or a stale authentication state.
 if [[ "$(cat "$payload/install-mode")" == candidate ]]; then
  stage=registry
  cp /etc/hosts "$work/hosts.before"
  sed -i '1i127.0.0.1 ghcr.io' /etc/hosts
  prior=$(docker inspect --format '{{.Id}} {{.State.Running}} {{.State.StartedAt}}' "$name")
  rc=0
  bash "$work/docker-install.sh" --update >"$work/registry.log" 2>&1 || rc=$?
  cat "$work/hosts.before" > /etc/hosts
  ((rc != 0))
  grep -Fxq '[m-ui Docker] ERROR: image download failed; existing installation untouched' "$work/registry.log"
  [[ "$(docker inspect --format '{{.Id}} {{.State.Running}} {{.State.StartedAt}}' "$name")" == "$prior" ]]
  python3 "$work/docker-functional.py" snapshot "$work" >"$work/state.after"
  cmp -s "$work/state.before" "$work/state.after"
  echo MUI_FRESH_REGISTRY_FAILURE_PASS >/dev/console
  stage=initial
 fi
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
if ((!ok)); then
 grep -E '^FAIL: [a-zA-Z0-9 ()/_.-]+$' "$work/reboot-auth.log" >/dev/console || true
 exit 1
fi
echo MUI_FRESH_REBOOT_PASS >/dev/console
systemctl --no-block poweroff
