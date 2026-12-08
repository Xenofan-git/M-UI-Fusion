#!/usr/bin/env bash
# M-UI Fusion: managed Docker lifecycle. Never manages native installations.
set -Eeuo pipefail
umask 077
export PATH="$PATH:/usr/sbin:/sbin"
NAME=m-ui-fusion
ROOT=/opt/m-ui-fusion-docker
IMAGE=ghcr.io/xenofan-git/m-ui-fusion:v1.0.0
LABEL=io.m-ui-fusion.managed
ACTION= PORT= LOCAL=0
die(){ echo "[m-ui Docker] ERROR: $*" >&2; exit 1; }
usage(){ cat <<'EOF'
Usage: bash docker-install.sh [--install|--update|--remove|--cancel] [--port PORT]
Debian/Ubuntu Linux (AMD64/ARM64): installs missing Docker Engine and utilities.
Other Linux: requires an existing working Docker Engine and utilities.
--remove stops/removes only the managed container; retains data/core/backups.
--update preserves panel settings and Mihomo, snapshots data, rolls back on failure.
--install creates or restores the managed container; existing data is retained.
--local-image uses the locally built release-tagged image (for acceptance tests).
EOF
}
while (($#)); do
 case "$1" in
 --install|--update|--remove|--cancel) [[ -z "$ACTION" ]] || die 'choose one action'; ACTION="${1#--}"; shift;;
 --port) [[ $# -ge 2 ]] || die 'missing port'; PORT="$2"; shift 2;;
 --local-image) LOCAL=1; shift;;
 -h|--help) usage; exit 0;;
 *) die "unknown argument: $1";;
 esac
done
[[ "$ACTION" != cancel ]] || exit 0
[[ $EUID -eq 0 ]] || die 'run with sudo or as root'
case "$(uname -m)" in x86_64) ARCH=amd64;; aarch64|arm64) ARCH=arm64;; *) die 'supported architectures: AMD64, ARM64';; esac
# BEGIN dependency functions (also exercised by isolated unit tests)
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
 if [[ "$ACTION" == remove ]]; then
  has_docker_cli || die 'Docker is absent; nothing will be installed during removal; retained files are untouched'
  command -v flock >/dev/null && command -v realpath >/dev/null || die 'removal needs util-linux and coreutils; no packages installed'
  docker info >/dev/null 2>&1 || die 'local Docker daemon is unavailable; removal aborted without installing packages'
  return 0
 fi
 for cmd in curl flock tar ss realpath mktemp sed grep date chmod mkdir mv rm rmdir; do
  command -v "$cmd" >/dev/null && continue
  case "$cmd" in curl) pkg=curl;; flock) pkg=util-linux;; tar) pkg=tar;; ss) pkg=iproute2;; sed) pkg=sed;; grep) pkg=grep;; *) pkg=coreutils;; esac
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
  printf '[m-ui Docker] Installing missing packages: %s\n' "${packages[*]}"
  # Signed distribution repositories only. No curl|sh, full upgrade, removals,
  # third-party repositories or forced Docker daemon restart.
  apt-get -o Acquire::Retries=3 -o DPkg::Lock::Timeout=120 update || die 'package index refresh failed'
  DEBIAN_FRONTEND=noninteractive apt-get -o Acquire::Retries=3 -o DPkg::Lock::Timeout=120 install -y --no-install-recommends --no-upgrade --no-remove "${packages[@]}" || die 'dependency installation failed'
  hash -r
 fi
 has_docker_cli || die 'Docker CLI still missing'
 for cmd in curl flock tar ss realpath mktemp sed grep date chmod mkdir mv rm rmdir; do
  command -v "$cmd" >/dev/null || die "dependency still missing: $cmd"
 done
 has_ca_bundle || die 'CA certificates still missing'
 if ((new_engine)); then start_new_docker; fi
 docker info >/dev/null 2>&1 || die 'local Docker daemon unavailable after dependency check'
}
# END dependency functions

# Ask before dependency installation on a known managed instance, so Cancel
# and Remove cannot accidentally install new packages.
if [[ -z "$ACTION" && -f "$ROOT/.managed" ]]; then
 printf '%s\n' '1. Update / Обновить (keep data)' '2. Remove / Удалить (keep data)' '0. Cancel / Отмена'
 [[ -t 0 ]] || die 'specify --update or --remove'
 read -rp 'Select [0]: ' choice || choice=0
 case "${choice:-0}" in 1) ACTION=update;; 2) ACTION=remove;; 0) exit 0;; *) die 'invalid choice';; esac
fi
# Do not install Docker on top of a running native installation.
if [[ "$ACTION" != remove ]] && command -v systemctl >/dev/null && systemctl is-active --quiet m-ui; then
 die 'native m-ui service is active; use a separate host or plan a manual migration'
fi
ensure_dependencies
[[ "$(realpath -m "$ROOT")" == "$ROOT" && ! -L "$ROOT" ]] || die 'unsafe management directory'
if [[ -e "$ROOT" && ! -f "$ROOT/.managed" ]]; then die 'directory already exists without ownership marker'; fi
mkdir -p "$ROOT"; chmod 0700 "$ROOT"
[[ ! -L "$ROOT/.managed" ]] || die 'unsafe marker'
printf '%s\n' "$NAME" > "$ROOT/.managed"
exec 9>"$ROOT/.lock"; flock -n 9 || die 'another lifecycle operation is running'
for p in data core backups; do [[ ! -L "$ROOT/$p" ]] || die 'symlink data path'; mkdir -p "$ROOT/$p"; done
owned(){
 local id
 id="$(docker inspect --type container --format '{{index .Config.Labels "io.m-ui-fusion.managed"}}' "$1" 2>/dev/null)" || return 1
 [[ "$id" == "$ROOT" ]] || die "container $1 is not managed by this installer"
}
exists=0
if docker container inspect "$NAME" >/dev/null 2>&1; then owned "$NAME" || die 'cannot verify container ownership'; exists=1; fi
if [[ -z "$ACTION" ]]; then
 if ((exists)) || [[ -e "$ROOT/data/state.json" ]]; then
  printf '%s\n' '1. Update / Обновить (keep data)' '2. Remove / Удалить (keep data)' '0. Cancel / Отмена'
  [[ -t 0 ]] || die 'specify --update or --remove'
  read -rp 'Select [0]: ' choice || choice=0
  case "${choice:-0}" in 1) ACTION=update;; 2) ACTION=remove;; 0) exit 0;; *) die 'invalid choice';; esac
 else ACTION=install; fi
fi
if [[ "$ACTION" == remove ]]; then
 if ((exists)); then docker stop "$NAME" >/dev/null; docker rm "$NAME" >/dev/null; fi
 ! docker container inspect "$NAME" >/dev/null 2>&1 || die 'container remains'
 printf 'Result: removed / Удалено\nData retained: %s\n' "$ROOT"
 exit 0
fi
if ((exists)) && [[ "$ACTION" == install ]]; then die 'already installed; use --update'; fi
if [[ "$ACTION" == update && ! -f "$ROOT/data/state.json" ]] && (( !exists )); then die 'no existing Docker installation; use --install'; fi
# Native and legacy Compose deployments may bind the same Mihomo controller
# and listener ports. Do not stop or change them to make room for Docker.
if command -v systemctl >/dev/null && systemctl is-active --quiet m-ui; then
 die 'native m-ui service is active; use a separate host or plan a manual migration'
fi
if docker container inspect m-ui >/dev/null 2>&1 && [[ "$(docker inspect --format '{{.State.Running}}' m-ui)" == true ]]; then
 die 'legacy m-ui container is active; migrate manually or use a separate host'
fi
if [[ -e "$ROOT/data/state.json" ]]; then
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
fi
# Pull before interrupting an existing instance. Never replace another container.
if ((LOCAL==0)); then docker pull "$IMAGE"; fi
target="$(docker image inspect "$IMAGE" --format '{{.Id}}')"
[[ "$(docker image inspect "$target" --format '{{.Os}}/{{.Architecture}}')" == "linux/$ARCH" ]] || die 'incorrect image architecture'
[[ "$(docker image inspect "$target" --format '{{index .Config.Labels "org.opencontainers.image.source"}}')" == https://github.com/Xenofan-git/M-UI-Fusion ]] || die 'incorrect image source'
[[ "$(docker image inspect "$target" --format '{{index .Config.Labels "io.m-ui-fusion.lifecycle"}}')" == v1 ]] || die 'old Docker image; lifecycle-compatible release required'
# Verify the actual executable before a stop.
[[ "$(docker run --rm --entrypoint /opt/m-ui/bin/m-ui "$target" version)" == v1.0.0 ]] || die 'incorrect image version'
old="$NAME-rollback"
! docker container inspect "$old" >/dev/null 2>&1 || die "rollback container exists; inspect it first"
stamp="$(date +%Y%m%d-%H%M%S)-$$"
snapshot="$ROOT/backups/$stamp.tar.gz"
was_running=0
transaction=0
renamed=0
candidate=0
snapshot_ready=0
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
   # Keep failed data for diagnosis; never recursively delete user data.
   failed="$ROOT/backups/failed-$stamp"
   if mkdir "$failed" && mv "$ROOT/data" "$ROOT/core" "$failed/" && tar -xzf "$snapshot" -C "$ROOT"; then
    echo "Restored data/core from $snapshot"
   else echo "Data rollback incomplete: $snapshot" >&2; exit "$rc"; fi
  fi
  if ((renamed)); then docker rename "$old" "$NAME" || { echo 'Container rename rollback failed' >&2; exit "$rc"; }; fi
  if ((exists && was_running)); then docker start "$NAME" >/dev/null || echo 'Previous container restart failed' >&2; fi
 fi
 rm -f "$tmp/login.html"; rmdir "$tmp" 2>/dev/null
 exit "$rc"
}
trap rollback EXIT
if ((exists)); then
 [[ "$(docker inspect --format '{{.State.Running}}' "$NAME")" != true ]] || was_running=1
fi
transaction=1
if ((exists && was_running)); then docker stop "$NAME" >/dev/null; fi
if [[ -e "$ROOT/data/state.json" ]] || ((exists)); then
 tar -czf "$snapshot.partial" -C "$ROOT" data core
 tar -tzf "$snapshot.partial" >/dev/null
 mv "$snapshot.partial" "$snapshot"
 snapshot_ready=1
fi
if ((exists)); then docker rename "$NAME" "$old"; renamed=1; fi
fresh=0; [[ -f "$ROOT/data/state.json" ]] || fresh=1
# Host networking is deliberate: dynamically configured inbounds require no
# per-port container recreation. No privileged mode, TUN or NET_ADMIN.
docker create --name "$NAME" --label "$LABEL=$ROOT" --restart unless-stopped \
 --network host --security-opt no-new-privileges \
 --mount "type=bind,src=$ROOT/data,dst=/opt/m-ui/data" \
 --mount "type=bind,src=$ROOT/core,dst=/opt/m-ui/core" \
 --env "MUI_PANEL_PORT=${PORT:-2053}" "$target" >/dev/null
candidate=1
docker start "$NAME" >/dev/null
# Read settings from a private temporary copy, not the live state.
ready=0
probe=state-or-container
for ((i=0;i<35;i++)); do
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
      [[ "$code" == 200 ]] && grep -Fq 'id="login-form"' "$tmp/login.html" && grep -Fq 'id="username"' "$tmp/login.html" && grep -Fq 'id="password"' "$tmp/login.html" && { probe=mihomo-process; docker top "$NAME" -eo pid,comm | grep -Eq '^[[:space:]]*[0-9]+[[:space:]]+mihomo[[:space:]]*$'; }; then ready=1; break; fi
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
transaction=0
if ((renamed)); then docker rm "$old" >/dev/null || echo "Warning: previous stopped container retained as $old" >&2; fi
printf '\n=== M-UI Fusion Docker ===\nResult: ready / Готово\nImage: %s\nArchitecture: %s\nContainer: %s\nLocal URL: %s://%s:%s%s\nUsername: %s\nTLS: %s\nData: %s/data\nBackup: %s\nLocal login page: PASS\nMihomo process: PASS\n' "$target" "$ARCH" "$NAME" "$scheme" "$host" "$port" "$path" "$user" "$tls" "$ROOT" "$([[ -f "$snapshot" ]] && echo "$snapshot" || echo none)"
echo 'LAN/VPN: use an assigned reachable address and the printed port/path; firewall and TLS names still apply.'
if ((fresh)); then
 docker logs "$NAME" 2>&1 | sed -n '/m-ui was initialized. Save these values now:/,/^$/p'
else echo 'Password: unchanged'; fi
echo 'Manage: docker logs m-ui-fusion | docker restart m-ui-fusion'
