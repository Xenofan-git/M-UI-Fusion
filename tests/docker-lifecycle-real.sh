#!/usr/bin/env bash
# Only for dedicated disposable hosts; uses fixed fixture ports and the real
# managed installation directory. Never point this script at a normal host.
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")/.."
root=/opt/m-ui-fusion-docker
name=m-ui-fusion
image=ghcr.io/xenofan-git/m-ui-fusion:v1.0.0
fixture=mui-ci-unrelated
test ! -e "$root"
! docker container inspect "$name" >/dev/null 2>&1
! docker container inspect "$name-rollback" >/dev/null 2>&1
! docker container inspect "$fixture" >/dev/null 2>&1
work=$(mktemp -d)
stage=setup
fixture_started=0
mount_created=0
clean(){
 rc=$?
 set +e
 if ((rc)); then
  printf 'FAIL: stage=%s\n' "$stage" >&2
  docker inspect --format 'running={{.State.Running}} exit={{.State.ExitCode}} image={{.Image}}' "$name" 2>/dev/null || true
  if [[ -f "$work/$stage.log" ]]; then
   # Only this allowlisted baseline diagnostic may be printed. Never emit raw
   # installer/Docker logs, state files, passwords, or headers from failed tests.
   grep -xE '\[m-ui Docker\] ERROR: (readiness: stage=[a-z-]+ state=(present|missing) running=(true|false) exit=[0-9]+ oom=(true|false) http=[0-9a-z]+ login_markers=(yes|no) process_names=[a-zA-Z0-9,. _-]*|new credentials could not log in|panel login not accepted|authenticated panel state probe failed|panel port in use|incorrect image architecture|incorrect image source|incorrect image version)' "$work/$stage.log" || true
  fi
 fi
 [[ -z "${pid:-}" ]] || kill "$pid" 2>/dev/null
 [[ -z "${busy_pid:-}" ]] || kill "$busy_pid" 2>/dev/null
 if ((mount_created)); then umount /opt; mount_created=0; fi
 [[ ! -f "$root/.managed" ]] || bash docker-install.sh --remove >/dev/null 2>&1
 if ((fixture_started)); then docker rm -f "$fixture" >/dev/null 2>&1; fi
 rm -rf -- "$work"
 exit "$rc"
}
trap clean EXIT
run(){
 stage=$1; shift
 bash docker-install.sh "$@" >"$work/$stage.log" 2>&1
}
refuse(){
 stage=$1; shift
 if bash docker-install.sh "$@" >"$work/$stage.log" 2>&1; then
  echo "FAIL: unexpected installer success during $stage" >&2
  exit 1
 fi
}
functionals(){
 for ((i=0;i<30;i++)); do
  if curl --silent --fail --noproxy '*' --cacert "$root/data/ci-panel.crt" --max-time 1 -o /dev/null "https://127.0.0.1:45203/ci-persistent/login"; then break; fi
  sleep 1
 done
 python3 tests/docker-functional.py functional "$work" "$@" >"$work/$stage.functional.log" 2>&1 || {
  grep '^FAIL: ' "$work/$stage.functional.log" || true; return 1;
 }
 grep '^PASS: ' "$work/$stage.functional.log"
}
fingerprint(){ python3 tests/docker-functional.py snapshot "$work"; }
container(){ docker inspect --format '{{.Id}} {{.State.Running}} {{.State.StartedAt}} {{.RestartCount}}' "$1"; }
daemon_start(){ systemctl show docker.service --property=MainPID,ExecMainStartTimestampMonotonic --value; }
remember_unrelated(){
 expected_fixture=$(container "$fixture")
 expected_daemon=$(daemon_start)
}
check_unrelated(){
 [[ "$(container "$fixture")" == "$expected_fixture" ]]
 [[ "$(daemon_start)" == "$expected_daemon" ]]
 [[ "$(docker exec "$fixture" cat /fixture-sentinel)" == 'unchanged' ]]
}
bash -n docker-install.sh
sh -n docker/entrypoint.sh
good=$(docker image inspect --format '{{.Id}}' "$image")
docker run -d --name "$fixture" --entrypoint /bin/sh "$good" -c 'printf unchanged >/fixture-sentinel; exec sleep 3600' >/dev/null
fixture_started=1
remember_unrelated
# Isolated non-production runner only. This small mount is not DockerRootDir.
# It shows failure BEFORE Docker lifecycle changes, while the normal filesystem
# remains usable.
stage=disk
mount -t tmpfs -o size=1m,mode=0755 tmpfs /opt
mount_created=1
refuse disk --install --local-image --port 45203
grep -Eiq 'disk|space|свободн' "$work/disk.log"
! docker container inspect "$name" >/dev/null 2>&1
umount /opt
mount_created=0
echo 'PASS: insufficient space fails without replacing a container'
python3 -m http.server 45203 --bind 127.0.0.1 >"$work/busy-server.log" 2>&1 &
busy_pid=$!
for i in {1..20}; do
 if ss -H -ltn 'sport = :45203' | grep -q '.'; then break; fi
 sleep 0.1
done
ss -H -ltn 'sport = :45203' | grep -q '.'
refuse occupied --install --local-image --port 45203
grep -Eiq 'port|порт' "$work/occupied.log"
kill "$busy_pid"; wait "$busy_pid" 2>/dev/null || true; busy_pid=
echo 'PASS: occupied port refused'
# The host fixture is deliberately outside the management root and has no WAN
# or credentials other than the synthetic loopback traffic.
python3 tests/docker-functional.py serve "$work" >"$work/fixture.log" 2>&1 &
pid=$!
run install --install --local-image --port 45203
test "$(docker inspect --format '{{.HostConfig.Privileged}} {{.HostConfig.NetworkMode}} {{.HostConfig.RestartPolicy.Name}}' "$name")" = 'false host unless-stopped'
! docker inspect --format '{{range .Mounts}}{{println .Source}}{{end}}' "$name" | grep -Eq 'docker\.sock'
stage=fresh-auth
python3 tests/docker-functional.py fresh "$work" "$work/install.log"
before_same=$(container "$name")
refuse duplicate --install --local-image
[[ "$(container "$name")" == "$before_same" ]]
run cancel --cancel
[[ "$(container "$name")" == "$before_same" ]]
check_unrelated
stage=seed
docker stop "$name" >/dev/null
python3 tests/docker-functional.py seed "$work"
docker start "$name" >/dev/null
stage=real-fixture
functionals --watchdog --web-update --import-subscription
if [[ -n "${MUI_CHROME:-}" ]]; then
 stage=browser-update
 node tests/docker-update-browser.cjs "$work/credentials.json"
fi
# Force an exit of the exact core PID in the disposable owned test container.
# Preserve a recoverable panel PID so this verifies watchdog, not Docker restart.
stage=watchdog-recovery
panel_pid=$(docker inspect --format '{{.State.Pid}}' "$name")
core_pid(){
 docker exec "$name" sh -ec '
  for p in /proc/[0-9]*/comm; do
   read -r n < "$p" 2>/dev/null || continue
   [ "$n" = mihomo ] || continue
   pid=${p%/comm}; printf "%s\\n" "${pid##*/}"
  done'
}
dead_pid=$(core_pid)
[[ "$dead_pid" =~ ^[0-9]+$ && "$dead_pid" != 1 ]]
# Revalidate PID inside its own namespace at the instant of the test action.
docker exec "$name" sh -ec 'test "$(cat "/proc/$1/comm")" = mihomo; kill -KILL "$1"' ci-watchdog "$dead_pid"
recovered=
for ((i=0;i<35;i++)); do
 new_pid=$(core_pid)
 if [[ "$new_pid" =~ ^[0-9]+$ && "$new_pid" != "$dead_pid" ]]; then recovered=$new_pid; break; fi
 sleep 1
done
[[ -n "$recovered" && "$(docker inspect --format '{{.State.Pid}}' "$name")" == "$panel_pid" ]]
functionals
echo 'PASS: watchdog recovered real terminated Mihomo with unchanged panel process'
fingerprint >"$work/state.before"
sha256sum "$root/core/mihomo" "$root/data/ci-panel.crt" "$root/data/ci-panel.key" >"$work/data.before.sha"
printf "retained synthetic canary\n" >"$root/data/ci-state-canary"
verify_preserved(){
 fingerprint >"$work/state.now"
 cmp -s "$work/state.before" "$work/state.now"
 sha256sum --status -c "$work/data.before.sha"
 test -f "$root/data/ci-state-canary"
}
# Fail resolution before stopping the currently running image.
docker image tag "$good" m-ui-fusion-acceptance:reference
docker image rm "$image" >/dev/null
old_pid=$(container "$name")
refuse missing-local-image --update --local-image
[[ "$(container "$name")" == "$old_pid" ]]
verify_preserved
docker tag "$good" "$image"
echo 'PASS: missing local image leaves existing runtime and data untouched'
# Update to a genuinely different image ID with the same application version.
# The build fixture changes a label only, not the software under test.
printf '%s\n' 'FROM m-ui-fusion-acceptance:reference' 'LABEL io.m-ui-fusion.ci-image=second' > "$work/Dockerfile"
docker build -t "$image" "$work" >/dev/null
target=$(docker image inspect --format '{{.Id}}' "$image")
test "$target" != "$good"
run update --update --local-image
test "$(docker inspect --format '{{.Image}} {{.State.Running}}' "$name")" = "$target true"
verify_preserved
functionals
printf '%s\n' 'FROM m-ui-fusion-acceptance:reference' 'ENTRYPOINT ["/bin/sh","-c","exit 42"]' >"$work/Dockerfile"
docker build -t "$image" "$work" >/dev/null
refuse rollback --update --local-image
test "$(docker inspect --format '{{.Image}} {{.State.Running}}' "$name")" = "$target true"
verify_preserved
functionals
docker tag "$target" "$image"
echo 'PASS: distinct image upgrade and automatic rollback of a real failed container'
run remove --remove
! docker container inspect "$name" >/dev/null 2>&1
test -f "$root/data/state.json"
run restore --install --local-image
verify_preserved
functionals
stage=restart
docker restart "$name" >/dev/null
functionals
verify_preserved
check_unrelated
echo 'PASS: remove/retain, restore, container restart; separate container and daemon unchanged'
stage=reinstall
run reinstall --reinstall --local-image
! test -e "$root/data/ci-state-canary"
reinstall_snapshot="$(sed -n 's/^Snapshot: //p' "$work/reinstall.log")"
[[ "$reinstall_snapshot" =~ ^/opt/m-ui-fusion-docker/backups/[0-9-]+[.]tar[.]gz$ ]]
tar -xOf "$reinstall_snapshot" data/ci-state-canary | grep -Fxq 'retained synthetic canary'
python3 tests/docker-functional.py fresh "$work" "$work/reinstall.log"
before_purge=$(container "$name")
refuse purge-without-confirmation --purge
[[ "$(container "$name")" == "$before_purge" ]]
run purge --purge --confirm-purge
! docker container inspect "$name" >/dev/null 2>&1
! test -e "$root/data/state.json"
check_unrelated
echo 'PASS: clean reinstall with backup; explicit purge; Docker and unrelated fixture unchanged'
