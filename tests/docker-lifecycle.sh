#!/usr/bin/env bash
# Run only on a disposable Linux Docker CI runner.
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")/.."
root=/opt/m-ui-fusion-docker
name=m-ui-fusion
image=ghcr.io/xenofan-git/m-ui-fusion:v1.0.0
test ! -e "$root"
! docker container inspect "$name" >/dev/null 2>&1
! docker container inspect "$name-rollback" >/dev/null 2>&1
work=$(mktemp -d)
cleanup(){
 rc=$?
 if ((rc)); then
  echo 'Lifecycle test failed; installer stage summaries (credentials redacted):'
  for log in "$work/"*.log; do
   [[ -f "$log" ]] || continue
   printf '%s\n' "--- $(basename "$log") ---"
   grep -Ei 'ERROR:|failed|rollback|PASS|Result:|Installing missing|Warning:' "$log" | sed -E 's/Password:.*/Password: [redacted]/I' || true
  done
  docker inspect --format 'running={{.State.Running}} exit={{.State.ExitCode}} error={{.State.Error}}' "$name" 2>/dev/null || true
 fi
 bash docker-install.sh --remove >/dev/null 2>&1 || true
 rm -f "$work/"*.log "$work/"*.json "$work/Dockerfile" "$work/"*.sha
 rmdir "$work" || true
 exit "$rc"
}
trap cleanup EXIT
bash -n docker-install.sh
sh -n docker/entrypoint.sh
bash docker-install.sh --install --local-image >"$work/install.log" 2>&1
grep -Fq 'Local login page: PASS' "$work/install.log"
grep -Fq 'Mihomo process: PASS' "$work/install.log"
test "$(docker inspect --format '{{.HostConfig.Privileged}} {{.HostConfig.NetworkMode}}' "$name")" = 'false host'
test -x "$root/core/mihomo"
docker exec "$name" /opt/m-ui/core/mihomo -v >/dev/null
old="$(docker inspect --format '{{.Image}}' "$name")"
settings(){
 python3 -c 'import json,sys; print(json.dumps(json.load(open(sys.argv[1]))["settings"],sort_keys=True))' "$root/data/state.json"
}
settings >"$work/before.json"
sha256sum "$root/core/mihomo" >"$work/core.sha"
bash docker-install.sh --update --local-image >"$work/update.log" 2>&1
grep -Fq 'Local login page: PASS' "$work/update.log"
settings >"$work/after.json"; cmp -s "$work/before.json" "$work/after.json"
sha256sum -c "$work/core.sha"
# A deliberately broken entrypoint must fail readiness and restore old container/data.
docker tag "$old" m-ui-fusion-acceptance:good
printf '%s\n' 'FROM m-ui-fusion-acceptance:good' 'ENTRYPOINT ["/bin/sh","-c","exit 42"]' >"$work/Dockerfile"
docker build -t "$image" "$work" >/dev/null
if bash docker-install.sh --update --local-image >"$work/failure.log" 2>&1; then echo 'FAIL: broken image accepted'; exit 1; fi
test "$(docker inspect --format '{{.Image}} {{.State.Running}}' "$name")" = "$old true"
settings >"$work/after.json"; cmp -s "$work/before.json" "$work/after.json"
sha256sum -c "$work/core.sha"
docker tag "$old" "$image"
bash docker-install.sh --remove >"$work/remove.log" 2>&1
! docker container inspect "$name" >/dev/null 2>&1
test -f "$root/data/state.json"
bash docker-install.sh --install --local-image >"$work/restore.log" 2>&1
grep -Fq 'Local login page: PASS' "$work/restore.log"
settings >"$work/after.json"; cmp -s "$work/before.json" "$work/after.json"
sha256sum -c "$work/core.sha"
docker restart "$name" >/dev/null
test "$(docker inspect --format '{{.HostConfig.RestartPolicy.Name}}' "$name")" = unless-stopped
bash docker-install.sh --remove >"$work/remove.log" 2>&1
echo 'PASS: native Docker install, update, rollback, remove, restore, persistent settings/core'
