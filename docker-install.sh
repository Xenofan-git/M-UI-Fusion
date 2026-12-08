#!/usr/bin/env bash
# M-UI Fusion: managed Docker lifecycle. Never manages native installations.
set -Eeuo pipefail
umask 077
export PATH="$PATH:/usr/sbin:/sbin"
NAME=m-ui-fusion
ROOT=/opt/m-ui-fusion-docker
IMAGE=ghcr.io/xenofan-git/m-ui-fusion:v1.0.0
LABEL=io.m-ui-fusion.managed
ACTION= PORT= LOCAL=0 CONFIRMED_PURGE=0
die(){ echo "[m-ui Docker] ERROR: $*" >&2; exit 1; }
usage(){ cat <<'EOF'
Usage: bash docker-install.sh [--install|--update|--reinstall|--remove|--purge|--cancel] [--port PORT]
Debian/Ubuntu Linux (AMD64/ARM64): installs missing Docker Engine and utilities.
Other Linux: requires an existing working Docker Engine and utilities.
--remove stops/removes only the managed container; retains data/core/backups.
--update preserves panel settings and Mihomo, snapshots data, rolls back on failure.
--reinstall saves data/core and creates fresh settings, preserving the old snapshot.
--purge removes only owned data/core/backups; requires PURGE or --confirm-purge.
--install creates or restores the managed container; existing data is retained.
--local-image uses the locally built release-tagged image (for acceptance tests).
EOF
}
while (($#)); do
 case "$1" in
 --install|--update|--reinstall|--remove|--purge|--cancel) [[ -z "$ACTION" ]] || die 'choose one action'; ACTION="${1#--}"; shift;;
 --port) [[ $# -ge 2 ]] || die 'missing port'; PORT="$2"; shift 2;;
 --confirm-purge) CONFIRMED_PURGE=1; shift;;
 --local-image) LOCAL=1; shift;;
 -h|--help) usage; exit 0;;
 *) die "unknown argument: $1";;
 esac
done
[[ "$ACTION" != cancel ]] || exit 0
((!CONFIRMED_PURGE)) || [[ "$ACTION" == purge ]] || die '--confirm-purge requires --purge'
[[ $EUID -eq 0 ]] || die 'run with sudo or as root'
case "$(uname -m)" in x86_64) ARCH=amd64;; aarch64|arm64) ARCH=arm64;; *) die 'supported architectures: AMD64, ARM64';; esac
# BEGIN dependency functions (also exercised by isolated unit tests)
is_removal(){ [[ "$ACTION" == remove || "$ACTION" == purge ]]; }
has_ca_bundle(){
 [[ -s /etc/ssl/certs/ca-certificates.crt || -s /etc/pki/tls/certs/ca-bundle.crt || -s /etc/ssl/cert.pem ]]
}
apt_supported(){
 [[ -r /etc/os-release ]] && command -v apt-get >/dev/null &&
 ( . /etc/os-release; [[ "${ID:-}" == debian || "${ID:-}" == ubuntu ]] )
}
# Always target this host, not a remote Docker context inherited from the shell.
has_docker_cli(){ type -P docker >/dev/null; }
docker(){ command docker --host unix:///var/run/docker.sock "$@"; }
has_partial_docker(){
 command -v dockerd >/dev/null || [[ -S /var/run/docker.sock ]] ||
     { command -v dpkg-query >/dev/null && { dpkg-query -W -f='${db:Status-Status}\n' docker-ce docker-ce-cli containerd.io docker.io moby-engine moby-cli podman-docker 2>/dev/null || true; } | grep -qx installed; }
}
start_new_docker(){
 if command -v systemctl >/dev/null && [[ -d /run/systemd/system ]]; then
  systemctl enable --now docker || die 'new Docker service could not be enabled/started'
 elif ! docker info >/dev/null 2>&1; then
  die 'Docker installed but init system did not start the daemon; start it using the host service manager'
 fi
}
ensure_dependencies(){
 local cmd pkg new_engine=0
 local -a packages=()
 if is_removal; then
  has_docker_cli || die 'Docker is absent; nothing will be installed during removal; retained files are untouched'
  command -v flock >/dev/null && command -v realpath >/dev/null || die 'removal needs util-linux and coreutils; no packages installed'
  docker info >/dev/null 2>&1 || die 'local Docker daemon is unavailable; removal aborted without installing packages'
  return 0
 fi
 for cmd in curl flock tar ss realpath mktemp sed grep date chmod mkdir mv rm rmdir df du awk tr od stat timeout; do
  command -v "$cmd" >/dev/null && continue
  case "$cmd" in curl) pkg=curl;; flock) pkg=util-linux;; tar) pkg=tar;; ss) pkg=iproute2;; sed) pkg=sed;; grep) pkg=grep;; awk) pkg=mawk;; *) pkg=coreutils;; esac
  [[ " ${packages[*]} " == *" $pkg "* ]] || packages+=("$pkg")
 done
 has_ca_bundle || packages+=(ca-certificates)
 if ! has_docker_cli; then
  # A partial/custom engine is not an invitation to replace its packages.
  if has_partial_docker; then
   die 'existing or partial Docker installation detected; repair it without replacing the engine'
  fi
  packages+=(docker.io); new_engine=1
 else
  docker info >/dev/null 2>&1 || die 'existing local Docker daemon is unavailable; start or repair it manually (no engine replacement)'
 fi
 if ((${#packages[@]})); then
  apt_supported || die "automatic dependency installation supported on Debian/Ubuntu only; missing: ${packages[*]}"
  # Signed distribution repositories only. No curl|sh, full upgrade, removals,
  # third-party repositories or forced Docker daemon restart.
  apt-get -o Acquire::Retries=3 -o DPkg::Lock::Timeout=120 update || die 'package index refresh failed'
  # Newer Debian packages the engine and CLI separately. docker.io only
  # recommends docker-cli there, so --no-install-recommends omits it.
  # Ubuntu releases with the bundled CLI need no second package.
  if ((new_engine)) && LC_ALL=C apt-cache depends docker.io 2>/dev/null | grep -Eq '^[[:space:]|]*(Depends|Recommends): docker-cli([[:space:]]|$)'; then
   packages+=(docker-cli)
  fi
  printf '[m-ui Docker] Installing missing packages: %s\n' "${packages[*]}"
  DEBIAN_FRONTEND=noninteractive apt-get -o Acquire::Retries=3 -o DPkg::Lock::Timeout=120 install -y --no-install-recommends --no-upgrade --no-remove "${packages[@]}" || die 'dependency installation failed'
  hash -r
 fi
 has_docker_cli || die 'Docker CLI still missing'
 for cmd in curl flock tar ss realpath mktemp sed grep date chmod mkdir mv rm rmdir df du awk tr od stat timeout; do
  command -v "$cmd" >/dev/null || die "dependency still missing: $cmd"
 done
 has_ca_bundle || die 'CA certificates still missing'
 if ((new_engine)); then start_new_docker; fi
 docker info >/dev/null 2>&1 || die 'local Docker daemon unavailable after dependency check'
}
# END dependency functions

# Inspect the ownership boundary before dependencies or writes.
[[ ! -L "$ROOT" && ! -L "$ROOT/.managed" ]] || die 'unsafe management directory or marker'
if [[ -e "$ROOT" ]]; then
 [[ -d "$ROOT" && -f "$ROOT/.managed" && "$(<"$ROOT/.managed")" == "$NAME" ]] || die 'directory already exists without ownership marker'
fi
if [[ -z "$ACTION" && -f "$ROOT/.managed" ]]; then
 printf '%s\n' '1. Update / Обновить (keep data)' '2. Clean reinstall / Переустановить (backup first)' '3. Remove / Удалить (keep data)' '0. Cancel / Отмена'
 [[ -t 0 ]] || die 'specify --install, --update, --reinstall or --remove'
 read -rp 'Select [0]: ' choice || choice=0
 case "${choice:-0}" in 1) ACTION=update;; 2) ACTION=reinstall;; 3) ACTION=remove;; 0) exit 0;; *) die 'invalid choice';; esac
fi
ACTION=${ACTION:-install}
if [[ -n "$PORT" ]] && is_removal; then die '--port is not valid for removal'; fi
if [[ "$ACTION" == purge ]] && ((!CONFIRMED_PURGE)); then
 [[ -t 0 ]] || die 'purge requires explicit --confirm-purge'
 read -rp 'Delete managed configuration, core and all backups? Type PURGE: ' answer || exit 0
 [[ "$answer" == PURGE ]] || exit 0
fi
if ! is_removal && command -v systemctl >/dev/null && systemctl is-active --quiet m-ui; then
 die 'native m-ui service is active; use a separate host or plan a manual migration'
fi
if ! is_removal; then
 command -v df >/dev/null || die 'df is required to verify free disk space'
 check_space(){
  local avail
  avail="$(df -Pk -- "$1" | awk 'END {print $4}')"
  [[ "$avail" =~ ^[0-9]+$ ]] && ((avail >= $2)) || die "insufficient disk space (free KiB: ${avail:-unknown}, required: $2)"
 }
 # Hosts without an existing Docker need room for packages and image layers.
 check_space /opt 786432
fi
ensure_dependencies
[[ "$(realpath -m "$ROOT")" == "$ROOT" && ! -L "$ROOT" && ! -L "$ROOT/.managed" ]] || die 'unsafe management directory'
[[ ! -L /run/lock/m-ui-fusion-docker.lock ]] || die 'unsafe lock path'
exec 9>/run/lock/m-ui-fusion-docker.lock; flock -n 9 || die 'another lifecycle operation is running'
if [[ -e "$ROOT" ]]; then
 [[ -d "$ROOT" && -f "$ROOT/.managed" && "$(<"$ROOT/.managed")" == "$NAME" ]] || die 'directory already exists without ownership marker'
 for p in data core backups; do [[ -d "$ROOT/$p" && ! -L "$ROOT/$p" ]] || die 'unsafe/missing managed data path'; done
fi
owned(){
 local id
 id="$(docker inspect --type container --format '{{index .Config.Labels "io.m-ui-fusion.managed"}}' "$1" 2>/dev/null)" || return 1
 [[ "$id" == "$ROOT" ]] || die "container $1 is not managed by this installer"
}
exists=0
if docker container inspect "$NAME" >/dev/null 2>&1; then owned "$NAME" || die 'cannot verify container ownership'; [[ -f "$ROOT/.managed" ]] || die 'managed data missing'; exists=1; fi
old="$NAME-rollback"
! docker container inspect "$old" >/dev/null 2>&1 || die "rollback container exists; inspect it first"
if is_removal; then
 if [[ "$ACTION" == purge && -d "$ROOT" ]]; then
  # Refuse even a same-filesystem bind mount; --one-file-system alone
  # cannot distinguish it from managed data.
  if awk -v p="$ROOT" '$5==p || index($5,p "/")==1 {found=1} END{exit !found}' /proc/self/mountinfo; then die 'purge refused: mount inside managed directory'; fi
 fi
 if ((exists)); then docker stop "$NAME" >/dev/null; docker rm "$NAME" >/dev/null; fi
 ! docker container inspect "$NAME" >/dev/null 2>&1 || die 'container remains'
 if [[ "$ACTION" == purge && -d "$ROOT" ]]; then
  rm -rf --one-file-system -- "$ROOT"
  [[ ! -e "$ROOT" ]] || die 'purge incomplete'
  echo 'Result: purged / Данные удалены'
 else printf 'Result: removed / Удалено\nData retained: %s\n' "$ROOT"; fi
 exit 0
fi
if ((exists)) && [[ "$ACTION" == install ]]; then die 'already installed; use --update or --reinstall'; fi
if [[ "$ACTION" == update || "$ACTION" == reinstall ]]; then
 [[ -s "$ROOT/data/state.json" ]] || die 'no existing Docker installation; use --install'
fi
docker_dir="$(docker info --format '{{.DockerRootDir}}')"
[[ "$docker_dir" == /* && -d "$docker_dir" ]] || die 'cannot verify Docker storage directory'
check_space "$docker_dir" 786432
if [[ -d "$ROOT" ]]; then
 size="$(du -sk -- "$ROOT/data" "$ROOT/core" | awk '{n+=$1} END{print n}')"
 check_space "$ROOT" "$((size + 131072))"
fi
# Native and legacy Compose deployments may bind the same Mihomo controller
# and listener ports. Do not stop or change them to make room for Docker.
if command -v systemctl >/dev/null && systemctl is-active --quiet m-ui; then
 die 'native m-ui service is active; use a separate host or plan a manual migration'
fi
if docker container inspect m-ui >/dev/null 2>&1 && [[ "$(docker inspect --format '{{.State.Running}}' m-ui)" == true ]]; then
 die 'legacy m-ui container is active; migrate manually or use a separate host'
fi
if [[ -e "$ROOT/data/state.json" && "$ACTION" != reinstall ]]; then
 [[ -z "$PORT" ]] || die 'existing configuration: change port in the panel, not installer'
else
 if [[ -z "$PORT" ]]; then
  for ((i=0;i<100;i++)); do
   PORT=$((20000 + RANDOM % 30000))
   [[ -z "$(ss -H -ltn "sport = :$PORT")" ]] && break
   PORT=
  done
 fi
 [[ "$PORT" =~ ^[0-9]{1,5}$ ]] && ((10#$PORT>=1 && 10#$PORT<=65535 && 10#$PORT!=12080 && 10#$PORT!=9093)) || die 'invalid/reserved port'
 [[ -z "$(ss -H -ltn "sport = :$PORT")" ]] || die 'panel port in use'
 if ((!exists)); then
  [[ -z "$(ss -H -ltn 'sport = :9093')" ]] || die 'default Mihomo controller port in use (9093)'
 fi
fi
# Pull before interrupting an existing instance. Never replace another container.
if ((LOCAL==0)); then timeout 240 docker --host unix:///var/run/docker.sock pull "$IMAGE" || die 'image download failed; existing installation untouched'; fi
target="$(docker image inspect "$IMAGE" --format '{{.Id}}')"
[[ "$(docker image inspect "$target" --format '{{.Os}}/{{.Architecture}}')" == "linux/$ARCH" ]] || die 'incorrect image architecture'
[[ "$(docker image inspect "$target" --format '{{index .Config.Labels "org.opencontainers.image.source"}}')" == https://github.com/Xenofan-git/M-UI-Fusion ]] || die 'incorrect image source'
[[ "$(docker image inspect "$target" --format '{{index .Config.Labels "io.m-ui-fusion.lifecycle"}}')" == v1 ]] || die 'old Docker image; lifecycle-compatible release required'
# Verify the actual executable before a stop.
[[ "$(docker run --rm --entrypoint /opt/m-ui/bin/m-ui "$target" version)" == v1.0.0 ]] || die 'incorrect image version'
created_root=0
if [[ ! -e "$ROOT" ]]; then
 mkdir -m 0700 "$ROOT"; created_root=1
 printf '%s\n' "$NAME" > "$ROOT/.managed"
 mkdir -m 0700 "$ROOT"/{data,core,backups}
fi
stamp="$(date +%Y%m%d-%H%M%S)-$$"
snapshot="$ROOT/backups/$stamp.tar.gz"
was_running=0
transaction=0
renamed=0
candidate=0
snapshot_ready=0
fresh=0
tmp="$(mktemp -d "$ROOT/.check.XXXXXX")"
rollback(){
 rc=$?
 trap - EXIT
 set +e
 if ((rc!=0 && transaction)); then
  echo 'Installation failed; attempting rollback' >&2
  if ((candidate)); then
   if owned "$NAME"; then docker rm -f "$NAME" >/dev/null || { echo "Candidate removal failed; recover manually from $snapshot" >&2; exit "$rc"; }; fi
  fi
  if ((snapshot_ready)); then
   if ((fresh)); then rm -f -- "$ROOT/data/.docker-initial-password"; fi
   # Keep failed data for diagnosis; never recursively delete user data.
   failed="$ROOT/backups/failed-$stamp"
   if mkdir "$failed" && mv "$ROOT/data" "$ROOT/core" "$failed/" && tar -xzf "$snapshot" -C "$ROOT"; then
    echo "Restored data/core from $snapshot"
   else echo "Data rollback incomplete: $snapshot" >&2; exit "$rc"; fi
  fi
  if ((created_root)); then
   # Only this transaction created the directory. Retain unexpected files
   # for diagnosis rather than deleting anything outside the managed root.
   if [[ -d "$ROOT/data" && -d "$ROOT/core" ]]; then
    rm -f -- "$ROOT/data/.docker-initial-password"
    failed="$ROOT/backups/failed-$stamp"
    mkdir "$failed" && mv "$ROOT/data" "$ROOT/core" "$failed/" && mkdir -m 0700 "$ROOT"/{data,core}
   fi
  fi
  if ((renamed)); then docker rename "$old" "$NAME" || { echo 'Container rename rollback failed' >&2; exit "$rc"; }; fi
  if ((exists && was_running)); then docker start "$NAME" >/dev/null || echo 'Previous container restart failed' >&2; fi
 fi
 if ((fresh)); then rm -f "$ROOT/data/.docker-initial-password"; fi
 rm -f "$tmp/login.html" "$tmp/login.json" "$tmp/login-response.json" "$tmp/cookies" "$snapshot.partial"; rmdir "$tmp" 2>/dev/null
 exit "$rc"
}
trap rollback EXIT
if ((exists)); then
 [[ "$(docker inspect --format '{{.State.Running}}' "$NAME")" != true ]] || was_running=1
fi
transaction=1
if ((exists && was_running)); then docker stop "$NAME" >/dev/null; fi
if ((!created_root)); then
 tar -czf "$snapshot.partial" -C "$ROOT" data core
 tar -tzf "$snapshot.partial" >/dev/null
 mv "$snapshot.partial" "$snapshot"
 snapshot_ready=1
fi
if ((exists)); then docker rename "$NAME" "$old"; renamed=1; fi
if [[ "$ACTION" == reinstall ]]; then
 saved="$ROOT/backups/reinstall-$stamp"
 mkdir "$saved"
 mv "$ROOT/data" "$ROOT/core" "$saved/"
 mkdir -m 0700 "$ROOT"/{data,core}
fi
fresh=0; [[ -f "$ROOT/data/state.json" ]] || fresh=1
if ((fresh)); then
 password="$(od -An -N 24 -tx1 /dev/urandom | tr -d ' \n')"
 [[ "$password" =~ ^[0-9a-f]{48}$ ]] || die 'credential generation failed'
 (set -C; printf '%s\n' "$password" > "$ROOT/data/.docker-initial-password")
fi
# Host networking is deliberate: dynamically configured inbounds require no
# per-port container recreation. No privileged mode, TUN or NET_ADMIN.
docker create --name "$NAME" --label "$LABEL=$ROOT" --restart unless-stopped \
 --network host --security-opt no-new-privileges \
 --mount "type=bind,src=$ROOT/data,dst=/opt/m-ui/data" \
 --mount "type=bind,src=$ROOT/core,dst=/opt/m-ui/core" \
 --env MUI_MANAGED_DOCKER=1 --env "MUI_PANEL_PORT=${PORT:-2053}" "$target" >/dev/null
candidate=1
docker start "$NAME" >/dev/null
# Read settings from a private temporary copy, not the live state.
ready=0
probe=state-or-container
for ((i=0;i<60;i++)); do
 if [[ -s "$ROOT/data/state.json" ]] && [[ "$(docker inspect --format '{{.State.Running}}' "$NAME")" == true ]]; then
  if settings="$(docker exec "$NAME" sh -ec 'd=$(mktemp -d); trap "rm -rf -- \"$d\"" EXIT; cp /opt/m-ui/data/state.json "$d/state.json"; /opt/m-ui/bin/m-ui settings --data-dir "$d"' 2>/dev/null)"; then
   probe=settings-fields
   listen="$(sed -n 's/^listen-ip: //p' <<<"$settings")"
   port="$(sed -n 's/^port: //p' <<<"$settings")"
   path="$(sed -n 's/^path: //p' <<<"$settings")"
   tls="$(sed -n 's/^tls: //p' <<<"$settings")"
   user="$(sed -n 's/^username: //p' <<<"$settings")"
   if [[ "$port" =~ ^[0-9]{1,5}$ && "$path" =~ ^/[A-Za-z0-9._~/-]*$ && "$path" == */ ]]; then
    host="$listen"; case "$host" in ''|0.0.0.0) host=127.0.0.1;; ::) host='[::1]';; *:*) host="[$host]";; esac
    scheme=http; args=()
    if [[ "$tls" == enabled ]]; then scheme=https; args+=(--insecure); fi
    probe=panel-http
    if [[ "$tls" == enabled || "$tls" == disabled ]]; then
     if code="$(curl -sS --noproxy '*' --connect-timeout 1 --max-time 2 --max-filesize 1048576 "${args[@]}" -o "$tmp/login.html" -w '%{http_code}' "$scheme://$host:$port${path}login" 2>/dev/null)" &&
      [[ "$code" == 200 ]] && grep -Fq 'id="login-form"' "$tmp/login.html" && grep -Fq 'id="username"' "$tmp/login.html" && grep -Fq 'id="password"' "$tmp/login.html"  ; then
      probe=mihomo-process
      if docker top "$NAME" -eo pid,comm 2>/dev/null | grep -Eq '^[[:space:]]*[0-9]+[[:space:]]+mihomo[[:space:]]*$'; then
       probe=mihomo-api
       if core_version="$(docker exec "$NAME" /opt/m-ui/bin/m-ui docker-core-health 2>/dev/null)"; then
        ready=1; break
       fi
      fi
     fi
    fi
   fi
  fi
 fi
 sleep 1
done
if ((!ready)); then
 state=missing; [[ ! -s "$ROOT/data/state.json" ]] || state=present
 runtime="$(docker inspect --format 'running={{.State.Running}} exit={{.State.ExitCode}} oom={{.State.OOMKilled}}' "$NAME" 2>/dev/null || echo unknown)"
 markers=no; { grep -Fq 'id="login-form"' "$tmp/login.html" && grep -Fq 'id="username"' "$tmp/login.html" && grep -Fq 'id="password"' "$tmp/login.html"; } 2>/dev/null && markers=yes
 comm="$(docker top "$NAME" -eo pid,comm 2>/dev/null | sed -n '2,5p' | tr '\n' ',' || true)"
 die "readiness: stage=$probe state=$state $runtime http=${code:-none} login_markers=$markers process_names=$comm"
fi
[[ "$(docker inspect --format '{{.State.Running}} {{.HostConfig.RestartPolicy.Name}} {{.Image}}' "$NAME")" == "true unless-stopped $target" ]] || die 'container identity/state verification failed'
# Fresh credentials are known only to this invocation; validate a positive
# login over the real listener, then authenticate a state read with its cookie.
if ((fresh)); then
 [[ "$user" == admin ]] || die 'unexpected initial username'
 printf '{"username":"admin","password":"%s"}\n' "$password" > "$tmp/login.json"
 base="$scheme://$host:$port"
 curl -fSs --noproxy '*' --max-time 8 "${args[@]}" -c "$tmp/cookies" -H "Origin: $base" -H 'Content-Type: application/json' --data-binary "@$tmp/login.json" -o "$tmp/login-response.json" "$base${path}api/auth/login" 2>/dev/null || die 'new credentials could not log in'
 grep -Eq '"ok"[[:space:]]*:[[:space:]]*true' "$tmp/login-response.json" || die 'panel login not accepted'
 curl -fSs --noproxy '*' --max-time 8 "${args[@]}" -b "$tmp/cookies" -o /dev/null "$base${path}api/state" 2>/dev/null || die 'authenticated panel state probe failed'
fi
transaction=0
if ((renamed)); then docker rm "$old" >/dev/null || echo "Warning: previous stopped container retained as $old" >&2; fi
if [[ "$ACTION" == reinstall && -f "$snapshot" ]]; then
 # The verified tar is authoritative; keep the old directory tree too
 # as a recovery aid (never automatically delete prior settings).
 echo "Old directories: $saved"
fi
docker_version="$(docker version --format '{{.Server.Version}}' 2>/dev/null || echo unknown)"
ips="$(ip -o addr show scope global | awk '{sub(/\/.*/,"",$4); printf "%s%s", s,$4; s=", "} END{print ""}')"
printf '\n=== M-UI Fusion Docker ===\nResult: ready / Готово\nM-UI Fusion: v1.0.0\nMihomo: %s\nImage: %s\nArchitecture: %s\nDocker: %s\nContainer: %s (running)\nAutostart: unless-stopped\nIP addresses: %s\nPanel port: %s\nLocal URL: %s://%s:%s%s\nUsername: %s\nTLS: %s\nData: %s/data\nBackup directory: %s/backups\nSnapshot: %s\nLocal login page: PASS\nMihomo process: PASS\nMihomo API (authenticated): PASS\n' "$core_version" "$target" "$ARCH" "$docker_version" "$NAME" "${ips:-loopback only}" "$port" "$scheme" "$host" "$port" "$path" "$user" "$tls" "$ROOT" "$ROOT" "$([[ -f "$snapshot" ]] && echo "$snapshot" || echo none)"
if ((fresh)); then printf 'Initial login: PASS\nPassword: %s\n' "$password"; else echo 'Password: unchanged'; fi
echo 'LAN/VPN: use an assigned reachable address and the printed port/path; firewall and TLS names still apply.'
echo 'Manage: docker logs m-ui-fusion | docker restart m-ui-fusion | sudo bash docker-install.sh --update'
