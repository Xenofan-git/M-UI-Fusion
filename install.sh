#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
export PATH="$PATH:/usr/sbin:/sbin"

REPO="Xenofan-git/M-UI-Fusion"
MIHOMO_REPO="MetaCubeX/mihomo"
INSTALL_DIR="/usr/local/m-ui"
DATA_DIR="${INSTALL_DIR}/data"
BACKUP_DIR="${DATA_DIR}/backups"
BIN_PATH="${INSTALL_DIR}/m-ui"
CORE_PATH="${INSTALL_DIR}/mihomo"
SYSTEMD_UNIT="/etc/systemd/system/m-ui.service"
OPENRC_UNIT="/etc/init.d/m-ui"
MANAGER_PATH="/usr/local/bin/m-ui"
RAW_BASE="https://raw.githubusercontent.com/${REPO}/main"

red='\033[0;31m'; green='\033[0;32m'; yellow='\033[0;33m'; blue='\033[0;34m'; plain='\033[0m'
[[ -t 1 ]] || red='' green='' yellow='' blue='' plain=''

PORT=""; PANEL_PATH=""; USERNAME=""; PASSWORD=""; LISTEN_IP="0.0.0.0"
VERSION="latest"; MIHOMO_VERSION="latest"; UPDATE_ONLY=0; UPDATE_MIHOMO=0; SKIP_MIHOMO=0
PORT_SET=0; PATH_SET=0; USERNAME_SET=0; PASSWORD_SET=0; LISTEN_SET=0
SSL_MODE=""; SSL_DOMAIN=""; SSL_IP=""; SSL_CERT=""; SSL_KEY=""; NO_SSL=0; SSL_MENU=0
NO_BACKUP=0; BACKUP_KEEP=3; BACKUP_PATH=""
ACTION=""; CLEAN_BACKUP=""; TRANSACTION=0; OLD_RUNNING=0; OLD_ENABLED=0; HAD_DATA=0; STOPPED_FOR_INSTALL=0
TEMP_DIR=""; RELEASE_TAG=""

info() { echo -e "${green}[m-ui]${plain} $*"; }
warn() { echo -e "${yellow}[m-ui]${plain} $*"; }
die() { echo -e "${red}[m-ui] ERROR:${plain} $*" >&2; exit 1; }

usage() {
    cat <<'EOF'
Install or update M-UI Fusion (Xenofan-git/M-UI-Fusion) on Linux.

Usage:
  bash install.sh [options]

Options:
  --port PORT             Panel port (default: random unused five-digit port; explicit values may be 1-65535)
  --path PATH             Panel URI path (default: random 16-character value)
  --username USERNAME     Login username (default: random 14-character value)
  --password PASSWORD     Login password (default: random 16-character value)
  --listen-ip IP          Panel listen IP (default: 0.0.0.0)
  --version TAG           Install a Fusion release tag, for example v1.0.0
  --update                Update m-ui and preserve all existing data/settings
  --reinstall             Clean installation, retaining the previous data directory
  --remove                Remove the bundled binaries/service, retaining data
  --cancel                Cancel without changing the installation
  --access lan|local      All IPv4 interfaces (LAN/VPN) or loopback only
  --mihomo-version TAG    Install a specific Mihomo release
  --update-mihomo         Replace an existing Mihomo core
  --skip-mihomo           Do not install Mihomo when it is missing
  --ssl-domain DOMAIN     Issue a Let’s Encrypt certificate for DOMAIN
  --ssl-ip IP             Issue a short-lived Let’s Encrypt certificate for IP
  --cert FILE --key FILE  Configure an existing certificate pair
  --no-ssl                Skip the interactive TLS certificate prompt
  --ssl-menu              Configure TLS on an existing installation only
  --no-backup             Do not snapshot the data directory before updating
  --backup-keep N         Snapshots to retain, 1-50 (default: 3)
  -h, --help              Show this help

Environment overrides:
  MUI_BINARY_PATH         Use a local m-ui binary instead of downloading
  MUI_INSTALL_DIR         Installation directory (default /usr/local/m-ui)
  MUI_GITHUB_PROXY        Optional URL prefix, e.g. https://ghproxy.example/
EOF
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        --port) [[ $# -ge 2 ]] || die "--port requires a value"; PORT="$2"; PORT_SET=1; shift 2 ;;
        --port=*) PORT="${1#*=}"; PORT_SET=1; shift ;;
        --path) [[ $# -ge 2 ]] || die "--path requires a value"; PANEL_PATH="$2"; PATH_SET=1; shift 2 ;;
        --path=*) PANEL_PATH="${1#*=}"; PATH_SET=1; shift ;;
        --username) [[ $# -ge 2 ]] || die "--username requires a value"; USERNAME="$2"; USERNAME_SET=1; shift 2 ;;
        --username=*) USERNAME="${1#*=}"; USERNAME_SET=1; shift ;;
        --password) [[ $# -ge 2 ]] || die "--password requires a value"; PASSWORD="$2"; PASSWORD_SET=1; shift 2 ;;
        --password=*) PASSWORD="${1#*=}"; PASSWORD_SET=1; shift ;;
        --listen-ip) [[ $# -ge 2 ]] || die "--listen-ip requires a value"; LISTEN_IP="$2"; LISTEN_SET=1; shift 2 ;;
        --listen-ip=*) LISTEN_IP="${1#*=}"; LISTEN_SET=1; shift ;;
        --version) [[ $# -ge 2 ]] || die "--version requires a value"; VERSION="$2"; shift 2 ;;
        --version=*) VERSION="${1#*=}"; shift ;;
        --mihomo-version) [[ $# -ge 2 ]] || die "--mihomo-version requires a value"; MIHOMO_VERSION="$2"; shift 2 ;;
        --mihomo-version=*) MIHOMO_VERSION="${1#*=}"; shift ;;
        --update) [[ -z "$ACTION" ]] || die "choose one action"; ACTION=update; UPDATE_ONLY=1; shift ;;
        --reinstall) [[ -z "$ACTION" ]] || die "choose one action"; ACTION=reinstall; shift ;;
        --remove) [[ -z "$ACTION" ]] || die "choose one action"; ACTION=remove; shift ;;
        --cancel) exit 0 ;;
        --access) [[ $# -ge 2 ]] || die "--access requires lan or local"
            case "$2" in lan) LISTEN_IP=0.0.0.0 ;; local) LISTEN_IP=127.0.0.1 ;; *) die "--access requires lan or local" ;; esac
            LISTEN_SET=1; shift 2 ;;
        --update-mihomo) UPDATE_MIHOMO=1; shift ;;
        --skip-mihomo) SKIP_MIHOMO=1; shift ;;
        --ssl-domain) [[ $# -ge 2 ]] || die "--ssl-domain requires a value"; SSL_DOMAIN="$2"; SSL_MODE=domain; shift 2 ;;
        --ssl-domain=*) SSL_DOMAIN="${1#*=}"; SSL_MODE=domain; shift ;;
        --ssl-ip) [[ $# -ge 2 ]] || die "--ssl-ip requires a value"; SSL_IP="$2"; SSL_MODE=ip; shift 2 ;;
        --ssl-ip=*) SSL_IP="${1#*=}"; SSL_MODE=ip; shift ;;
        --cert) [[ $# -ge 2 ]] || die "--cert requires a value"; SSL_CERT="$2"; SSL_MODE=custom; shift 2 ;;
        --cert=*) SSL_CERT="${1#*=}"; SSL_MODE=custom; shift ;;
        --key) [[ $# -ge 2 ]] || die "--key requires a value"; SSL_KEY="$2"; SSL_MODE=custom; shift 2 ;;
        --key=*) SSL_KEY="${1#*=}"; SSL_MODE=custom; shift ;;
        --no-ssl) NO_SSL=1; shift ;;
        --ssl-menu) SSL_MENU=1; UPDATE_ONLY=1; shift ;;
        --no-backup) NO_BACKUP=1; shift ;;
        --backup-keep) [[ $# -ge 2 ]] || die "--backup-keep requires a value"; BACKUP_KEEP="$2"; shift 2 ;;
        --backup-keep=*) BACKUP_KEEP="${1#*=}"; shift ;;
        -h|--help) usage; exit 0 ;;
        v[0-9]*|[0-9]*) [[ "$VERSION" == "latest" ]] || die "version specified more than once"; VERSION="$1"; shift ;;
        *) die "unknown option: $1" ;;
    esac
done

# Explicit stable releases use their own manager and service files.
if [[ "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    RAW_BASE="https://raw.githubusercontent.com/${REPO}/${VERSION}"
fi

if [[ -n "${MUI_INSTALL_DIR:-}" ]]; then
    INSTALL_DIR="${MUI_INSTALL_DIR%/}"
    [[ "$INSTALL_DIR" =~ ^/[A-Za-z0-9._/-]+$ ]] || die "MUI_INSTALL_DIR must be an absolute path without spaces"
    DATA_DIR="${INSTALL_DIR}/data"; BIN_PATH="${INSTALL_DIR}/m-ui"; CORE_PATH="${INSTALL_DIR}/mihomo"
    BACKUP_DIR="${DATA_DIR}/backups"
fi

[[ "$BACKUP_KEEP" =~ ^[0-9]+$ ]] && ((BACKUP_KEEP >= 1 && BACKUP_KEEP <= 50)) || die "--backup-keep must be between 1 and 50"

[[ "$(uname -s)" == "Linux" ]] || die "this installer only supports Linux"
[[ ${EUID} -eq 0 ]] || die "run this installer as root"
# A container may contain systemctl without a running systemd instance.
# Reject that environment before downloading or changing any installation.
if command -v systemctl >/dev/null 2>&1 && [[ -d /run/systemd/system ]] && [[ "$(cat /proc/1/comm 2>/dev/null)" == systemd ]]; then
    INIT_SYSTEM=systemd
elif command -v rc-service >/dev/null 2>&1 && [[ -d /run/openrc ]]; then
    INIT_SYSTEM=openrc
else
    die "a running systemd or OpenRC init system is required (including inside LXC)"
fi

detect_arch() {
    case "$(uname -m)" in
        x86_64|amd64) echo amd64 ;;
        aarch64|arm64|armv8*) echo arm64 ;;
        armv7l|armv7*) echo armv7 ;;
        armv6l|armv6*) echo armv6 ;;
        armv5l|armv5*) echo armv5 ;;
        i386|i486|i586|i686|x86) echo 386 ;;
        s390x) echo s390x ;;
        *) die "unsupported CPU architecture: $(uname -m)" ;;
    esac
}
ARCH="$(detect_arch)"

source_os_release() {
    # os-release defines VERSION too. Keep it in a subprocess so a minimal
    # Debian/Ubuntu install cannot overwrite the requested release tag.
    local file=/etc/os-release
    if [[ ! -r "$file" ]]; then file=/usr/lib/os-release; fi
    if [[ -r "$file" ]]; then
        ID="$( ( . "$file"; printf '%s' "${ID:-unknown}" ) )"
    else
        ID=unknown
    fi
}

missing_dependencies() {
    local cmd
    for cmd in curl openssl tar gzip socat sha256sum awk sed grep find install mktemp hostname ss ip flock realpath readlink sort od tr cut seq df du; do
        command -v "$cmd" >/dev/null 2>&1 || printf '%s\n' "$cmd"
    done
    command -v cron >/dev/null 2>&1 || command -v crond >/dev/null 2>&1 || echo cron
    if [[ ! -s /etc/ssl/certs/ca-certificates.crt && ! -s /etc/pki/tls/certs/ca-bundle.crt && ! -s /etc/ssl/cert.pem ]]; then
        echo ca-certificates
    fi
}

install_dependencies() {
    local missing
    missing="$(missing_dependencies)"
    [[ -z "$missing" ]] && return 0
    source_os_release
    info "Installing required packages: $(printf '%s' "$missing" | tr '\n' ' ')"
    case "${ID:-unknown}" in
        ubuntu|debian|armbian|linuxmint)
            apt-get update -y || die "package index update failed"
            local -a packages=()
            local item package
            for item in $missing; do
                case "$item" in
                    sha256sum|install|mktemp|realpath|readlink|sort|od|tr|cut|seq|df|du) package=coreutils ;;
                    awk) package=mawk ;; find) package=findutils ;;
                    ip|ss) package=iproute2 ;; flock) package=util-linux ;;
                    *) package="$item" ;;
                esac
                [[ " ${packages[*]} " == *" $package "* ]] || packages+=("$package")
            done
            DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends "${packages[@]}" || die "dependency installation failed"
            ;;
        fedora|rhel|centos|almalinux|rocky|ol|amzn)
            local pm=dnf; command -v dnf >/dev/null 2>&1 || pm=yum
            "$pm" install -y ca-certificates curl openssl tar gzip socat cronie tzdata coreutils findutils grep sed gawk hostname iproute util-linux || die "dependency installation failed"
            ;;
        arch|manjaro|parch)
            pacman -S --needed --noconfirm ca-certificates curl openssl tar gzip socat cronie tzdata coreutils findutils grep sed gawk inetutils iproute2 util-linux || die "dependency installation failed"
            ;;
        alpine)
            apk add --no-cache ca-certificates curl openssl tar gzip socat dcron tzdata coreutils findutils grep sed gawk iproute2 util-linux || die "dependency installation failed"
            ;;
        opensuse*|sles)
            zypper --non-interactive install ca-certificates curl openssl tar gzip socat cron timezone coreutils findutils grep sed gawk hostname iproute2 util-linux || die "dependency installation failed"
            ;;
        *) die "unsupported distribution; missing dependencies: $missing" ;;
    esac
    missing="$(missing_dependencies)"
    [[ -z "$missing" ]] || die "dependencies still missing: $missing"
}

random_alnum() {
    local length="$1" value
    while true; do
        value="$(openssl rand -base64 $((length * 3)) | LC_ALL=C tr -dc 'A-Za-z0-9' | cut -c "1-${length}")"
        [[ ${#value} -eq $length && "$value" =~ [A-Z] && "$value" =~ [a-z] && "$value" =~ [0-9] ]] && { printf '%s' "$value"; return; }
    done
}

port_in_use() {
    local port="$1"
    if command -v ss >/dev/null 2>&1; then ss -H -ltn "sport = :${port}" 2>/dev/null | grep -q .; return; fi
    if command -v netstat >/dev/null 2>&1; then netstat -lnt 2>/dev/null | awk '{print $4}' | grep -Eq "(^|:)${port}$"; return; fi
    if command -v lsof >/dev/null 2>&1; then lsof -nP -iTCP:"${port}" -sTCP:LISTEN >/dev/null 2>&1; return; fi
    (echo >/dev/tcp/127.0.0.1/"${port}") >/dev/null 2>&1
}

random_port() {
    local attempt number candidate
    for attempt in $(seq 1 256); do
        number="$(od -An -N4 -tu4 /dev/urandom | tr -d ' ')"
        candidate=$((10000 + number % 55536))
        [[ $candidate -eq 12080 || $candidate -eq 9093 ]] && continue
        port_in_use "$candidate" || { echo "$candidate"; return; }
    done
    die "could not find an unused five-digit port"
}

is_domain() {
    [[ "$1" =~ ^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)+$ ]]
}

is_ipv4() {
    [[ "$1" =~ ^([0-9]{1,3}\.){3}[0-9]{1,3}$ ]] || return 1
    local octet
    IFS='.' read -r -a octets <<< "$1"
    for octet in "${octets[@]}"; do ((octet >= 0 && octet <= 255)) || return 1; done
}

install_acme() {
    local acme="/root/.acme.sh/acme.sh"
    [[ -x "$acme" ]] && return 0
    info "Installing acme.sh for TLS certificate management..."
    if ! (cd /root && curl -fsSL --retry 3 --connect-timeout 10 https://get.acme.sh | sh); then
        warn "could not download or run the acme.sh installer"
        return 1
    fi
    [[ -x "$acme" ]] || { warn "acme.sh installation failed"; return 1; }
    info "acme.sh installed successfully"
    "$acme" --set-default-ca --server letsencrypt --force >/dev/null 2>&1 || true
}

certificate_http_port() {
    if ! port_in_use 80; then echo 80; return; fi
    warn "TCP port 80 is already in use. Let’s Encrypt still requires external port 80; use a forwarded local port if applicable." >&2
    local selected
    read -rp "ACME standalone local port [default 8080]: " selected
    selected="${selected:-8080}"
    [[ "$selected" =~ ^[0-9]+$ ]] && ((selected >= 1 && selected <= 65535)) || return 1
    port_in_use "$selected" && return 1
    echo "$selected"
}

stop_panel_service() {
    if command -v systemctl >/dev/null 2>&1; then systemctl stop m-ui >/dev/null 2>&1 || true
    elif command -v rc-service >/dev/null 2>&1; then rc-service m-ui stop >/dev/null 2>&1 || true
    fi
}

restart_panel_service() {
    if command -v systemctl >/dev/null 2>&1; then systemctl restart m-ui >/dev/null 2>&1
    elif command -v rc-service >/dev/null 2>&1; then rc-service m-ui restart >/dev/null 2>&1
    else return 1
    fi
}

configure_panel_tls() {
    local cert key domain
    local -a args
    cert="${1:-}"
    key="${2:-}"
    domain="${3:-}"
    [[ -n "$cert" && -n "$key" ]] || { warn "certificate and private key paths are required"; return 1; }
    args=(configure --data-dir "$DATA_DIR" --cert "$cert" --key "$key" --domain "$domain")
    # A running panel saves state.json every few seconds and when it stops; before
    # v0.3.1 it wrote its old settings back, so configure only while it is stopped.
    stop_panel_service
    if ! "$BIN_PATH" "${args[@]}" >/dev/null; then
        restart_panel_service >/dev/null 2>&1 || true
        return 1
    fi
    restart_panel_service || return 1
}

# ensure_full_chain 确认装出来的证书文件带着中间证书。只有叶子证书时浏览器照样能开，
# 但 Mihomo Party / FlClash 等客户端会报 "unable to verify the first certificate"，
# 所以退回 acme.sh 自己保存的 fullchain.cer。
ensure_full_chain() {
    local ident="$1" cert="$2" candidate
    [[ $(grep -c 'BEGIN CERTIFICATE' "$cert" 2>/dev/null) -ge 2 ]] && return 0
    for candidate in "/root/.acme.sh/${ident}_ecc/fullchain.cer" "/root/.acme.sh/${ident}/fullchain.cer"; do
        if [[ $(grep -c 'BEGIN CERTIFICATE' "$candidate" 2>/dev/null) -ge 2 ]]; then
            cp -f "$candidate" "$cert"
            return 0
        fi
    done
    warn "certificate file ${cert} has no intermediate certificate; Mihomo clients may fail to fetch subscriptions"
    return 1
}

issue_domain_certificate() {
    local domain cert_dir acme_port cert key
    domain="${1:-}"
    cert_dir="/root/cert/${domain}"
    is_domain "$domain" || { warn "invalid domain: ${domain}"; return 1; }
    install_acme || return 1
    acme_port="$(certificate_http_port)" || { warn "no available ACME port"; return 1; }
    cert_dir="$(readlink -f "$cert_dir" 2>/dev/null || printf '%s' "/root/cert/${domain}")"
    mkdir -p "$cert_dir"; chmod 0700 "$cert_dir"
    stop_panel_service
    if ! /root/.acme.sh/acme.sh --issue -d "$domain" --standalone --httpport "$acme_port" --force; then
        restart_panel_service >/dev/null 2>&1 || true
        warn "Let’s Encrypt certificate issuance failed for ${domain}"
        return 1
    fi
    cert="${cert_dir}/fullchain.pem"; key="${cert_dir}/privkey.pem"
    /root/.acme.sh/acme.sh --installcert -d "$domain" --key-file "$key" --fullchain-file "$cert" --reloadcmd "systemctl restart m-ui 2>/dev/null || rc-service m-ui restart 2>/dev/null || true" || true
    [[ -s "$cert" && -s "$key" ]] || { restart_panel_service >/dev/null 2>&1 || true; warn "acme.sh did not create certificate files"; return 1; }
    ensure_full_chain "$domain" "$cert" || true
    /root/.acme.sh/acme.sh --upgrade --auto-upgrade >/dev/null 2>&1 || warn "certificate works, but acme.sh auto-upgrade could not be enabled"
    chmod 0644 "$cert"; chmod 0600 "$key"
    if ! configure_panel_tls "$cert" "$key" "$domain"; then
        # ACME requires stopping the panel for the standalone challenge. Always
        # bring it back even when applying the certificate or restarting fails.
        restart_panel_service >/dev/null 2>&1 || true
        warn "certificate was issued, but m-ui TLS configuration failed"
        return 1
    fi
}

issue_ip_certificate() {
    local address cert_dir="/root/cert/ip" acme_port cert key
    address="${1:-}"
    is_ipv4 "$address" || { warn "invalid IPv4 address: ${address}"; return 1; }
    install_acme || return 1
    acme_port="$(certificate_http_port)" || { warn "no available ACME port"; return 1; }
    mkdir -p "$cert_dir"; chmod 0700 "$cert_dir"
    stop_panel_service
    if ! /root/.acme.sh/acme.sh --issue -d "$address" --standalone --httpport "$acme_port" --certificate-profile shortlived --force; then
        restart_panel_service >/dev/null 2>&1 || true
        warn "Let’s Encrypt IP certificate issuance failed for ${address}"
        return 1
    fi
    cert="${cert_dir}/fullchain.pem"; key="${cert_dir}/privkey.pem"
    /root/.acme.sh/acme.sh --installcert -d "$address" --key-file "$key" --fullchain-file "$cert" --reloadcmd "systemctl restart m-ui 2>/dev/null || rc-service m-ui restart 2>/dev/null || true" || true
    [[ -s "$cert" && -s "$key" ]] || { restart_panel_service >/dev/null 2>&1 || true; warn "acme.sh did not create IP certificate files"; return 1; }
    ensure_full_chain "$address" "$cert" || true
    /root/.acme.sh/acme.sh --upgrade --auto-upgrade >/dev/null 2>&1 || warn "certificate works, but acme.sh auto-upgrade could not be enabled"
    chmod 0644 "$cert"; chmod 0600 "$key"
    if ! configure_panel_tls "$cert" "$key" "$address"; then
        restart_panel_service >/dev/null 2>&1 || true
        warn "IP certificate was issued, but m-ui TLS configuration failed"
        return 1
    fi
}

configure_custom_certificate() {
    local cert="$1" key="$2" domain="${3:-}"
    [[ -f "$cert" && -r "$cert" && -s "$cert" ]] || { warn "certificate file is missing or unreadable"; return 1; }
    [[ -f "$key" && -r "$key" && -s "$key" ]] || { warn "private key file is missing or unreadable"; return 1; }
    if [[ -n "$domain" ]]; then
        is_domain "$domain" || { warn "invalid certificate domain"; return 1; }
    fi
    configure_panel_tls "$cert" "$key" "$domain"
}

configure_tls() {
    [[ $NO_SSL -eq 1 ]] && return 0
    if [[ -z "$SSL_MODE" && ! -t 0 ]]; then return 0; fi
    if [[ -z "$SSL_MODE" ]]; then
        echo
        echo "TLS certificate setup:"
        echo "  1. Let's Encrypt domain certificate"
        echo "  2. Let's Encrypt IP certificate (short-lived profile)"
        echo "  3. Existing certificate and private key"
        echo "  4. Skip for now"
        local choice domain address cert key
        read -rp "Choose [1-4, default 4]: " choice
        case "${choice:-4}" in
            1) SSL_MODE=domain; read -rp "Domain: " SSL_DOMAIN ;;
            2) SSL_MODE=ip; read -rp "IPv4 address [blank detects public IPv4]: " SSL_IP;;
            3) SSL_MODE=custom; read -rp "Certificate path: " SSL_CERT; read -rp "Private key path: " SSL_KEY; read -rp "Certificate domain (optional): " SSL_DOMAIN ;;
            *) return 0 ;;
        esac
    fi
    case "$SSL_MODE" in
        domain) issue_domain_certificate "$SSL_DOMAIN" ;;
        ip)
            if [[ -z "$SSL_IP" ]]; then SSL_IP="$(curl -4fsSL --max-time 5 https://api4.ipify.org 2>/dev/null || true)"; fi
            issue_ip_certificate "$SSL_IP" ;;
        custom) configure_custom_certificate "$SSL_CERT" "$SSL_KEY" "$SSL_DOMAIN" ;;
        *) die "unknown TLS mode: $SSL_MODE" ;;
    esac
}

validate_config_value() {
    if [[ $PORT_SET -eq 1 ]]; then
        [[ "$PORT" =~ ^[0-9]+$ ]] && ((PORT >= 1 && PORT <= 65535)) || die "panel port must be between 1 and 65535"
        [[ "$PORT" -ne 12080 && "$PORT" -ne 9093 ]] || die "panel port ${PORT} is reserved by m-ui defaults"
        if [[ ! -f "$DATA_DIR/state.json" ]] && port_in_use "$PORT"; then
            die "port ${PORT} is already in use"
        fi
    fi
    if [[ $PATH_SET -eq 1 ]]; then
        PANEL_PATH="${PANEL_PATH#/}"; PANEL_PATH="${PANEL_PATH%/}"
        if [[ -n "$PANEL_PATH" ]]; then
            [[ "$PANEL_PATH" =~ ^[A-Za-z0-9._~/-]+$ && "$PANEL_PATH" != *"//"* ]] || die "path may contain only URL-safe path segments"
            local segment
            IFS='/' read -r -a path_segments <<< "$PANEL_PATH"
            for segment in "${path_segments[@]}"; do [[ "$segment" != "." && "$segment" != ".." && -n "$segment" ]] || die "path cannot contain empty, . or .. segments"; done
        fi
    fi
    [[ $USERNAME_SET -eq 0 || ( -n "$USERNAME" && "$USERNAME" != *$'\n'* && "$USERNAME" != *$'\r'* ) ]] || die "username cannot be empty or contain a newline"
    [[ $PASSWORD_SET -eq 0 || ( -n "$PASSWORD" && "$PASSWORD" != *$'\n'* && "$PASSWORD" != *$'\r'* ) ]] || die "password cannot be empty or contain a newline"
    [[ "$LISTEN_IP" != *$'\n'* && "$LISTEN_IP" != *$'\r'* ]] || die "listen IP is invalid"
}

github_url() {
    local url="$1"
    if [[ -n "${MUI_GITHUB_PROXY:-}" ]]; then printf '%s%s' "${MUI_GITHUB_PROXY%/}/" "$url"; else printf '%s' "$url"; fi
}

fetch_release_json() {
    local repo="$1" version="$2" output="$3" endpoint
    if [[ "$version" == "latest" ]]; then endpoint="https://api.github.com/repos/${repo}/releases/latest"
    else [[ "$version" == v* ]] || version="v${version}"; endpoint="https://api.github.com/repos/${repo}/releases/tags/${version}"
    fi
    curl -fsSL --retry 3 --connect-timeout 10 "$(github_url "$endpoint")" -o "$output"
}

# release_tag_without_api finds a release tag without the GitHub API, which
# allows 60 anonymous requests an hour per IP address and is often exhausted on
# shared or recycled VPS addresses: github.com redirects /releases/latest to the
# tag page.
release_tag_without_api() {
    local repo="$1" version="$2" location
    if [[ "$version" != "latest" ]]; then
        [[ "$version" == v* ]] || version="v${version}"
        printf '%s' "$version"; return
    fi
    location="$(curl -fsSLI --retry 3 --connect-timeout 10 -o /dev/null -w '%{url_effective}' "$(github_url "https://github.com/${repo}/releases/latest")")" || return 1
    location="${location%/}"
    [[ "$location" == */releases/tag/* ]] || return 1
    printf '%s' "${location##*/}"
}

release_tag_from_json() {
    sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$1" | head -n1
}

asset_urls_from_json() {
    sed -n 's/.*"browser_download_url"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$1"
}

download_mui() {
    local destination="$1" expected_binary="${MUI_EXPECTED_BINARY_SHA256:-}"
    if [[ -n "$expected_binary" ]]; then
        [[ "$expected_binary" == legacy || "$expected_binary" =~ ^[0-9a-f]{64}$ ]] || die "invalid confirmed build checksum"
        [[ "$VERSION" =~ ^v[0-9]+[.][0-9]+[.][0-9]+$ && -z "${MUI_BINARY_PATH:-}" ]] || die "build replacement requires official tagged release"
    fi
    if [[ -n "${MUI_BINARY_PATH:-}" ]]; then
        [[ -f "$MUI_BINARY_PATH" ]] || die "MUI_BINARY_PATH does not exist"
        cp "$MUI_BINARY_PATH" "$destination"; chmod 0755 "$destination"
        "$destination" version >/dev/null 2>&1 || die "MUI_BINARY_PATH is not a runnable m-ui binary"
        return
    fi
    local json="${TEMP_DIR}/m-ui-release.json" tag="" url="" candidate
    local asset="m-ui-linux-${ARCH}.tar.gz"
    if fetch_release_json "$REPO" "$VERSION" "$json"; then
        tag="$(release_tag_from_json "$json")"; [[ -n "$tag" ]] || die "GitHub release did not contain a tag"
        while IFS= read -r candidate; do
            local base="${candidate##*/}"
            [[ "$base" == "$asset" ]] && { url="$candidate"; break; }
        done < <(asset_urls_from_json "$json")
        [[ -n "$url" ]] || die "release ${tag} has no m-ui Linux asset for ${ARCH}; expected ${asset}"
    else
        warn "the GitHub API did not answer (often its hourly limit for this IP address); looking the release up on github.com instead"
        tag="$(release_tag_without_api "$REPO" "$VERSION")" || die "could not fetch m-ui release information from GitHub; check the network or set MUI_GITHUB_PROXY"
        url="https://github.com/${REPO}/releases/download/${tag}/${asset}"
    fi
    [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([+-][A-Za-z0-9.-]+)?$ ]] || die "unexpected release tag format"
    RELEASE_TAG="$tag"
    info "Downloading m-ui ${tag} for ${ARCH}..."
    local archive="${TEMP_DIR}/${asset}" unpack="${TEMP_DIR}/m-ui-unpack" source=""
    curl -fL --retry 3 --connect-timeout 10 "$(github_url "$url")" -o "$archive" || die "m-ui download failed"
    # A release checksum is required; never install an unverifiable download.
    local checksum_url="https://github.com/${REPO}/releases/download/${tag}/SHA256SUMS"
    local checksum_file="${TEMP_DIR}/SHA256SUMS" expected actual
    curl -fsSL --retry 3 --connect-timeout 10 "$(github_url "$checksum_url")" -o "$checksum_file" || die "release ${tag} has no downloadable SHA256SUMS; refusing installation"
    command -v sha256sum >/dev/null 2>&1 || die "sha256sum is required to verify release binaries"
    expected="$(awk -v name="$asset" '$2 == name {print $1}' "$checksum_file")"
    [[ "$expected" =~ ^[0-9a-f]{64}$ ]] || die "release ${tag} has no valid checksum for ${asset}"
    actual="$(sha256sum "$archive" | awk '{print $1}')"
    [[ "$actual" == "$expected" ]] || die "SHA-256 mismatch for ${asset}; refusing installation"
    info "Verified SHA-256 for ${asset}"

    mkdir -p "$unpack"
    tar -xzf "$archive" -C "$unpack" || die "could not extract ${asset}"
    source="$(find "$unpack" -type f \( -name m-ui -o -name "m-ui-linux-${ARCH}" \) -print -quit)"
    [[ -n "$source" && -f "$source" ]] || die "m-ui release archive did not contain the expected binary"
    if [[ -n "$expected_binary" && "$expected_binary" != legacy ]]; then
        actual="$(sha256sum "$source" | awk '{print $1}')"
        [[ "$actual" == "$expected_binary" ]] || die "the published build changed after confirmation; no panel files were changed"
    fi
    [[ "$source" == "$destination" ]] || cp "$source" "$destination"
    chmod 0755 "$destination"
    local reported_version
    reported_version="$("$destination" version 2>/dev/null)" || die "downloaded m-ui binary could not run on this machine"
    [[ "$reported_version" == "$tag" ]] || die "downloaded m-ui binary version does not match release ${tag}"
}

download_mihomo() {
    local destination="$1" json="${TEMP_DIR}/mihomo-release.json" url="" candidate pattern
    [[ -x "$CORE_PATH" && $UPDATE_MIHOMO -eq 0 ]] && { info "Keeping existing Mihomo core"; return; }
    [[ $SKIP_MIHOMO -eq 1 ]] && { warn "Skipping Mihomo installation"; return; }
    local tag=""
    if ! fetch_release_json "$MIHOMO_REPO" "$MIHOMO_VERSION" "$json"; then
        warn "the GitHub API did not answer for Mihomo; looking the release up on github.com instead"
        tag="$(release_tag_without_api "$MIHOMO_REPO" "$MIHOMO_VERSION")" || die "could not fetch Mihomo release information; check the network or set MUI_GITHUB_PROXY"
        : > "$json"
    fi
    case "$ARCH" in
        amd64) pattern='/mihomo-linux-amd64-compatible-v[^/]+\.gz$' ;;
        arm64) pattern='/mihomo-linux-arm64-v[^/]+\.gz$' ;;
        armv7) pattern='/mihomo-linux-armv7-v[^/]+\.gz$' ;;
        armv6) pattern='/mihomo-linux-armv6-v[^/]+\.gz$' ;;
        armv5) pattern='/mihomo-linux-armv5-v[^/]+\.gz$' ;;
        386) pattern='/mihomo-linux-386-v[^/]+\.gz$' ;;
        s390x) pattern='/mihomo-linux-s390x-v[^/]+\.gz$' ;;
    esac
    while IFS= read -r candidate; do [[ "$candidate" =~ $pattern ]] && { url="$candidate"; break; }; done < <(asset_urls_from_json "$json")
    if [[ -z "$url" && -n "$tag" ]]; then
        # Without the API listing, build the asset name the way Mihomo publishes it.
        local name="mihomo-linux-${ARCH}-${tag}.gz"
        [[ "$ARCH" == amd64 ]] && name="mihomo-linux-amd64-compatible-${tag}.gz"
        url="https://github.com/${MIHOMO_REPO}/releases/download/${tag}/${name}"
    fi
    [[ -n "$url" ]] || die "Mihomo has no compatible Linux asset for ${ARCH}; use --skip-mihomo and install it manually"
    info "Downloading Mihomo for ${ARCH}..."
    curl -fL --retry 3 --connect-timeout 10 "$(github_url "$url")" | gzip -dc > "$destination"
    chmod 0755 "$destination"
    "$destination" -v >/dev/null 2>&1 || die "downloaded Mihomo binary cannot run on this machine"
}

install_repo_file() {
    local name="$1" destination="$2" mode="$3" local_file
    local_file="$(cd "$(dirname "${BASH_SOURCE[0]}")" 2>/dev/null && pwd)/${name}"
    if [[ -n "${MUI_BINARY_PATH:-}" && -f "$local_file" ]]; then
        install -m "$mode" "$local_file" "$destination"
        return
    fi
    local asset="" expected actual
    case "$name" in
      scripts/m-ui.sh) asset=m-ui-manager.sh ;;
      deploy/m-ui.service) asset=m-ui.service ;;
      deploy/m-ui.openrc) asset=m-ui.openrc ;;
    esac
    if [[ -n "$asset" && -n "$RELEASE_TAG" && -s "$TEMP_DIR/SHA256SUMS" ]]; then
        expected="$(awk -v name="$asset" '$2 == name {print $1}' "$TEMP_DIR/SHA256SUMS")"
        if [[ -n "$expected" ]]; then
            [[ "$expected" =~ ^[0-9a-f]{64}$ ]] || return 1
            curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 "$(github_url "https://github.com/${REPO}/releases/download/${RELEASE_TAG}/${asset}")" -o "$destination" || return 1
            actual="$(sha256sum "$destination" | awk '{print $1}')"
            [[ "$actual" == "$expected" ]] || return 1
            chmod "$mode" "$destination"
            return
        fi
    fi
    # Compatibility only for legacy releases without packaged helper files.
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 "$(github_url "${RAW_BASE}/${name}")" -o "$destination" || return 1
    chmod "$mode" "$destination"
}

# Files the panel cannot regenerate. Geo databases, cache.db and the logs are
# intentionally excluded: they are large, re-downloadable, and would push an
# ordinary snapshot past 40 MB.
BACKUP_FILES=(state.json state.json.bak config.yaml multi-control.json cross-panel-subscriptions.json sub-templates.json client-devices.json)

prune_backups() {
    local keep="$1" existing=() candidate index total
    # Glob order is lexicographic, which is chronological here: every snapshot is
    # stamped YYYYmmdd-HHMMSS. Avoids parsing ls, and avoids `head -n -N`, which
    # busybox (Alpine) does not implement.
    for candidate in "${BACKUP_DIR}"/m-ui-data-*.tar.gz; do
        [[ -f "$candidate" ]] && existing+=("$candidate")
    done
    total=${#existing[@]}
    ((total > keep)) || return 0
    for ((index = 0; index < total - keep; index++)); do
        rm -f -- "${existing[index]}"
    done
}

backup_data_dir() {
    BACKUP_PATH=""
    [[ $NO_BACKUP -eq 1 ]] && { info "Skipping the data snapshot (--no-backup)"; return 0; }
    [[ -f "$DATA_DIR/state.json" ]] || return 0
    local present=() name
    for name in "${BACKUP_FILES[@]}"; do
        [[ -f "$DATA_DIR/$name" ]] && present+=("$name")
    done
    ((${#present[@]})) || return 0
    if ! mkdir -p "$BACKUP_DIR" || ! chmod 0700 "$BACKUP_DIR"; then
        restart_panel_service >/dev/null 2>&1 || true
        die "saved settings backup failed; upgrade aborted, previous panel restarted"
    fi
    local stamp archive
    stamp="$(date +%Y%m%d-%H%M%S)"
    archive="${BACKUP_DIR}/m-ui-data-${stamp}.tar.gz"
    # Build under a temporary name so an interrupted run never leaves a
    # truncated archive that later looks like a usable snapshot.
    if ! tar -czf "${archive}.partial" -C "$DATA_DIR" "${present[@]}" 2>/dev/null || ! tar -tzf "${archive}.partial" >/dev/null 2>&1; then
        rm -f -- "${archive}.partial"
        restart_panel_service >/dev/null 2>&1 || true
        die "saved settings backup failed; upgrade aborted, previous panel restarted"
    fi
    if ! mv -f "${archive}.partial" "$archive" || ! chmod 0600 "$archive"; then
        restart_panel_service >/dev/null 2>&1 || true
        die "could not finalize a verified configuration backup; update aborted, previous panel restarted"
    fi
    BACKUP_PATH="$archive"
    info "Data snapshot saved to ${archive}"
    prune_backups "$BACKUP_KEEP"
    return 0
}

install_service() {
    # Explicit checks are required: this function is invoked in a conditional,
    # where Bash disables errexit even inside nested functions.
    if [[ "$INIT_SYSTEM" == systemd ]]; then
        install -m 0644 "$TEMP_DIR/m-ui.service" "$SYSTEMD_UNIT" || return 1
        systemctl daemon-reload || return 1
        systemctl enable m-ui >/dev/null || return 1
        systemctl restart m-ui >/dev/null || return 1
        echo systemd
    elif [[ "$INIT_SYSTEM" == openrc ]]; then
        install -m 0755 "$TEMP_DIR/m-ui.openrc" "$OPENRC_UNIT" || return 1
        rc-update add m-ui default >/dev/null || return 1
        rc-service m-ui restart >/dev/null || return 1
        echo openrc
    else
        return 1
    fi
}

panel_service_active() {
    if [[ "$INIT_SYSTEM" == systemd ]]; then
        systemctl is-active --quiet m-ui
    else
        rc-service m-ui status >/dev/null 2>&1
    fi
}

# Check the actual login endpoint rather than trusting a successful restart.
# Do not follow redirects, use ambient proxies or send credentials.
verify_panel_ready() {
    local host="$1" port="$2" path="$3" tls="$4" scheme=http code attempt
    local body="$TEMP_DIR/panel-ready.html"
    [[ "$port" =~ ^[0-9]{1,5}$ ]] && ((10#$port >= 1 && 10#$port <= 65535)) || return 1
    [[ "$path" =~ ^/[A-Za-z0-9._~/-]*$ && "$path" == */ ]] || return 1
    case "$host" in
        ''|0.0.0.0) host=127.0.0.1 ;;
        ::) host='[::1]' ;;
        *:*) host="[$host]" ;;
    esac
    local args=(--silent --show-error --noproxy '*' --connect-timeout 1 --max-time 2 --max-filesize 1048576)
    if [[ "$tls" == enabled ]]; then
        scheme=https
        # Local readiness only; a trusted certificate or hostname is not
        # required to test the TLS listener (e.g. private/self-signed TLS).
        args+=(--insecure)
    elif [[ "$tls" != disabled ]]; then
        return 1
    fi
    for ((attempt=0; attempt<15; attempt++)); do
        if panel_service_active; then
            if code="$(curl "${args[@]}" --output "$body" --write-out '%{http_code}' "${scheme}://${host}:${port}${path}login" 2>/dev/null)" &&
                [[ "$code" == 200 ]] &&
                grep -Fq 'id="login-form"' "$body" &&
                grep -Fq 'id="username"' "$body" &&
                grep -Fq 'id="password"' "$body" &&
                panel_service_active; then
                return 0
            fi
        fi
        sleep 1
    done
    return 1
}


# Only manage the canonical installation; do not remove another service that
# happens to be called m-ui or a symlink pointing to an unrelated location.
check_installation_scope() {
    [[ "$INSTALL_DIR" == "$(realpath -m "$INSTALL_DIR")" && "$INSTALL_DIR" != / ]] || die "unsafe installation path"
    [[ ! -L "$INSTALL_DIR" && ! -L "$DATA_DIR" ]] || die "installation/data symlink requires manual management"
    if [[ -e "$MANAGER_PATH" || -L "$MANAGER_PATH" ]]; then
        [[ -L "$MANAGER_PATH" && "$(readlink -f "$MANAGER_PATH")" == "$INSTALL_DIR/m-ui.sh" ]] || die "existing m-ui command is not managed by this installer"
    fi
    if [[ "$INIT_SYSTEM" == systemd ]]; then
        local exec_line
        exec_line="$(systemctl show m-ui.service -p ExecStart --value)" || die "cannot inspect existing service"
        if [[ -n "$exec_line" && "$exec_line" != *"path=$BIN_PATH ;"* ]]; then
            die "existing m-ui service has a different executable; refusing changes"
        fi
        local state fragment prop value
        state="$(systemctl show m-ui.service -p LoadState --value)" || die "cannot inspect service state"
        if [[ "$state" != not-found ]]; then
            fragment="$(systemctl show m-ui.service -p FragmentPath --value)" || die "cannot inspect service definition"
            [[ "$state" == loaded && "$fragment" == "$SYSTEMD_UNIT" && ! -L "$SYSTEMD_UNIT" ]] ||
                die "nonstandard m-ui service file; requires manual management"
            for prop in ExecStop ExecStopPost PropagatesStopTo ConsistsOf BoundBy RequiredBy RequisiteOf; do
                value="$(systemctl show m-ui.service -p "$prop" --value)" || die "cannot inspect m-ui $prop"
                [[ -z "$value" ]] || die "nonstandard m-ui $prop may affect external services; refusing to stop it"
            done
        fi
    fi
}

select_install_action() {
    local existing=0 choice version
    [[ -e "$BIN_PATH" || -e "$CORE_PATH" || -e "$DATA_DIR" || -e "$SYSTEMD_UNIT" || -e "$OPENRC_UNIT" || -L "$MANAGER_PATH" ]] && existing=1
    [[ "$SSL_MENU" -eq 0 ]] || return 0
    if [[ -z "$ACTION" && "$existing" -eq 1 ]]; then
        version=unknown
        if [[ -x "$BIN_PATH" ]]; then version="$("$BIN_PATH" version 2>/dev/null)" || version=unreadable; fi
        printf '\nM-UI Fusion: existing installation detected (%s)\n' "$version"
        printf '%s\n' '  1. Update / Обновить (keep settings)' '  2. Clean reinstall / Переустановить (save old data)' '  3. Remove / Удалить (keep data)' '  0. Cancel / Отмена'
        [[ -t 0 ]] || die "existing installation: specify --update, --reinstall or --remove explicitly"
        read -rp "Select [0]: " choice || choice=0
        case "${choice:-0}" in
            1) ACTION=update; UPDATE_ONLY=1 ;;
            2) ACTION=reinstall ;;
            3) ACTION=remove ;;
            0) exit 0 ;;
            *) die "invalid choice" ;;
        esac
    fi
    [[ -n "$ACTION" ]] || ACTION=install
    if [[ "$ACTION" == reinstall || "$ACTION" == remove ]]; then
        [[ "$INSTALL_DIR" == /usr/local/m-ui ]] || die "destructive actions require the standard installation directory"
        [[ "$NO_BACKUP" -eq 0 ]] || die "--no-backup cannot be combined with this action"
    fi
    if [[ "$ACTION" == update ]]; then UPDATE_ONLY=1; fi
}

stop_checked() {
    if [[ "$INIT_SYSTEM" == systemd ]]; then
        if [[ "$(systemctl show m-ui.service -p LoadState --value)" != not-found ]]; then
            systemctl stop m-ui || return 1
        fi
    elif [[ -e "$OPENRC_UNIT" ]]; then
        rc-service m-ui stop || return 1
    fi
    if panel_service_active; then return 1; fi
    return 0
}

remove_installation() {
    # Never remove the data directory, TLS files or any unowned network rules.
    stop_checked || die "could not stop existing m-ui service"
    if [[ -x "$BIN_PATH" && -f "$DATA_DIR/state.json" ]] && "$BIN_PATH" help | grep -q 'm-ui tproxy-stop'; then
        "$BIN_PATH" tproxy-stop --data-dir "$DATA_DIR" || die "could not detach the panel's TProxy rules"
    fi
    if [[ "$INIT_SYSTEM" == systemd && -f "$SYSTEMD_UNIT" ]]; then
        systemctl disable m-ui >/dev/null || die "could not disable m-ui"
        rm -f -- "$SYSTEMD_UNIT"
        systemctl daemon-reload || die "could not reload service configuration"
    elif [[ "$INIT_SYSTEM" == openrc && -f "$OPENRC_UNIT" ]]; then
        rc-update del m-ui default >/dev/null || die "could not disable m-ui"
        rm -f -- "$OPENRC_UNIT"
    fi
    rm -f -- "$BIN_PATH" "$CORE_PATH" "$INSTALL_DIR/m-ui.sh"
    [[ ! -L "$MANAGER_PATH" ]] || rm -f -- "$MANAGER_PATH"
    if panel_service_active || [[ -e "$BIN_PATH" || -e "$CORE_PATH" || -e "$MANAGER_PATH" ]]; then
        die "removal could not be verified"
    fi
    printf '\n=== M-UI Fusion ===\nResult: removed / Удалено\nData retained: %s\n===================\n' "$DATA_DIR"
}

# Transaction rollback restores files and credentials if a service/configuration
# change or the final HTTP readiness check fails. No broad deletion of data.
save_transaction() {
    local key path
    mkdir -p "$TEMP_DIR/previous" || return 1
    for key in binary core manager systemd openrc link; do
        case "$key" in
            binary) path="$BIN_PATH" ;; core) path="$CORE_PATH" ;;
            manager) path="$INSTALL_DIR/m-ui.sh" ;; systemd) path="$SYSTEMD_UNIT" ;;
            openrc) path="$OPENRC_UNIT" ;; link) path="$MANAGER_PATH" ;;
        esac
        if [[ -e "$path" || -L "$path" ]]; then cp -a -- "$path" "$TEMP_DIR/previous/$key" || return 1; fi
    done
    if [[ -d "$DATA_DIR" ]]; then
        HAD_DATA=1
        mkdir "$TEMP_DIR/previous/settings" || return 1
        for key in "${BACKUP_FILES[@]}"; do
            if [[ -e "$DATA_DIR/$key" ]]; then cp -a -- "$DATA_DIR/$key" "$TEMP_DIR/previous/settings/$key" || return 1; fi
        done
    fi
}

rollback_installation() {
    local key path rc=0
    warn "Installation failed; restoring previous files and service configuration"
    stop_checked || { warn "Could not stop service safely; rollback files retained at $TEMP_DIR"; return 1; }
    for key in binary core manager systemd openrc link; do
        case "$key" in
            binary) path="$BIN_PATH" ;; core) path="$CORE_PATH" ;;
            manager) path="$INSTALL_DIR/m-ui.sh" ;; systemd) path="$SYSTEMD_UNIT" ;;
            openrc) path="$OPENRC_UNIT" ;; link) path="$MANAGER_PATH" ;;
        esac
        rm -f -- "$path" || rc=1
        if [[ -e "$TEMP_DIR/previous/$key" || -L "$TEMP_DIR/previous/$key" ]]; then
            cp -a -- "$TEMP_DIR/previous/$key" "$path" || rc=1
        fi
    done
    if [[ -n "$CLEAN_BACKUP" && -d "$CLEAN_BACKUP" ]]; then
        if [[ -d "$DATA_DIR" ]]; then mv -- "$DATA_DIR" "$TEMP_DIR/failed-data" || return 1; fi
        mv -- "$CLEAN_BACKUP" "$DATA_DIR" || return 1
    elif [[ "$HAD_DATA" -eq 1 ]]; then
        for key in "${BACKUP_FILES[@]}"; do
            rm -f -- "$DATA_DIR/$key" || rc=1
            if [[ -e "$TEMP_DIR/previous/settings/$key" ]]; then cp -a -- "$TEMP_DIR/previous/settings/$key" "$DATA_DIR/$key" || rc=1; fi
        done
    elif [[ -d "$DATA_DIR" ]]; then
        # Preserve evidence without leaving a partial installation active.
        mv -- "$DATA_DIR" "$TEMP_DIR/failed-data" || rc=1
    fi
    if [[ "$INIT_SYSTEM" == systemd ]]; then
        systemctl daemon-reload || rc=1
        if [[ "$OLD_ENABLED" -eq 1 ]]; then systemctl enable m-ui >/dev/null || rc=1
        else systemctl disable m-ui >/dev/null 2>&1 || true; fi
    else
        if [[ "$OLD_ENABLED" -eq 1 ]]; then rc-update add m-ui default >/dev/null || rc=1
        else rc-update del m-ui default >/dev/null 2>&1 || true; fi
    fi
    if [[ "$OLD_RUNNING" -eq 1 ]]; then restart_panel_service || rc=1; fi
    return "$rc"
}

installation_exit() {
    local rc=$?
    trap - EXIT
    if [[ "$rc" -ne 0 && "$TRANSACTION" -eq 1 ]]; then
        if ! rollback_installation; then
            warn "Rollback incomplete; protected recovery files: $TEMP_DIR"
            exit "$rc"
        fi
        if [[ -d "$TEMP_DIR/failed-data" ]]; then
            local failed
            failed="$(mktemp -d "$INSTALL_DIR/failed-install.XXXXXX")" || { warn "Recovery files: $TEMP_DIR"; exit "$rc"; }
            mv -- "$TEMP_DIR/failed-data" "$failed/data" || { warn "Recovery files: $TEMP_DIR"; exit "$rc"; }
            warn "Failed installation data: $failed"
        fi
    fi
    if [[ "$rc" -ne 0 && "$TRANSACTION" -eq 0 && "$STOPPED_FOR_INSTALL" -eq 1 && "$OLD_RUNNING" -eq 1 ]]; then
        restart_panel_service || { warn "Could not restart previous panel; recovery files: $TEMP_DIR"; exit "$rc"; }
    fi
    rm -rf -- "$TEMP_DIR"
    exit "$rc"
}

select_install_action
install_dependencies
mkdir -p /run/lock
exec 9>/run/lock/m-ui-installer.lock
flock -n 9 || die "another M-UI installation operation is running"
check_installation_scope
if [[ "$ACTION" == remove ]]; then remove_installation; exit 0; fi
validate_config_value
TEMP_DIR="$(mktemp -d /tmp/m-ui-install.XXXXXX)"
trap installation_exit EXIT
# Catch ordinary interruption so staged or in-progress transactions fail closed.
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
new_install=0; [[ -f "$DATA_DIR/state.json" ]] || new_install=1
if [[ "$ACTION" == reinstall ]]; then
    new_install=1
    UPDATE_MIHOMO=1
fi

if [[ $SSL_MENU -eq 1 ]]; then
    [[ $new_install -eq 0 && -x "$BIN_PATH" ]] || die "m-ui is not installed in ${INSTALL_DIR}"
    configure_tls || die "TLS certificate setup failed"
    exit 0
fi

if [[ $new_install -eq 1 ]]; then
    [[ $UPDATE_ONLY -eq 0 ]] || die "m-ui is not installed; run the installer without --update"
    [[ $PORT_SET -eq 1 ]] || { PORT="$(random_port)"; PORT_SET=1; }
    [[ $PATH_SET -eq 1 ]] || { PANEL_PATH="$(random_alnum 16)"; PATH_SET=1; }
    [[ $USERNAME_SET -eq 1 ]] || { USERNAME="$(random_alnum 14)"; USERNAME_SET=1; }
    [[ $PASSWORD_SET -eq 1 ]] || { PASSWORD="$(random_alnum 16)"; PASSWORD_SET=1; }
    validate_config_value
fi

# A zero-length or truncated state.json (left behind by a power loss) must not be
# updated over: the snapshot would only keep the broken file and push the older,
# good snapshots out of the rotation. m-ui v0.2.6+ recovers from state.json.bak on
# its own, so only stop when that copy is missing too.
state_json_ok() {
    local first last
    [[ -s "$1" ]] || return 1
    first="$(tr -d '[:space:]' < "$1" | head -c 1)"
    last="$(tr -d '[:space:]' < "$1" | tail -c 1)"
    [[ "$first" == "{" && "$last" == "}" ]]
}
if [[ $new_install -eq 0 ]] && ! state_json_ok "$DATA_DIR/state.json"; then
    if state_json_ok "$DATA_DIR/state.json.bak"; then
        warn "${DATA_DIR}/state.json is empty or damaged; m-ui will restore it from state.json.bak"
    else
        die "${DATA_DIR}/state.json is empty or damaged and there is no usable state.json.bak. Restore it from a snapshot in ${BACKUP_DIR} or a panel backup before updating; to start over instead, move it away and run the installer again"
    fi
fi

mkdir -p "$INSTALL_DIR"

download_mui "${TEMP_DIR}/m-ui"
download_mihomo "${TEMP_DIR}/mihomo"

# Download and stage the service and manager before interrupting the live panel.
install_repo_file scripts/m-ui.sh "$TEMP_DIR/m-ui.sh" 0755 || die "could not download manager"
bash -n "$TEMP_DIR/m-ui.sh" || die "manager syntax check failed"
if [[ "$INIT_SYSTEM" == systemd ]]; then
    install_repo_file deploy/m-ui.service "$TEMP_DIR/m-ui.service" 0644 || die "could not download systemd unit"
    staged_unit="$TEMP_DIR/m-ui.service"
else
    install_repo_file deploy/m-ui.openrc "$TEMP_DIR/m-ui.openrc" 0755 || die "could not download OpenRC unit"
    staged_unit="$TEMP_DIR/m-ui.openrc"
fi
if [[ "$INSTALL_DIR" != "/usr/local/m-ui" ]]; then
    sed -i "s#/usr/local/m-ui#$INSTALL_DIR#g" "$staged_unit" "$TEMP_DIR/m-ui.sh"
fi

if panel_service_active; then OLD_RUNNING=1; fi
if [[ "$INIT_SYSTEM" == systemd ]]; then
    if systemctl is-enabled --quiet m-ui; then OLD_ENABLED=1; fi
else
    if [[ -L /etc/runlevels/default/m-ui ]]; then OLD_ENABLED=1; fi
fi
# Check headroom for staging, settings and rollback before stopping the panel.
# Exhaustion during network staging also aborts before stopping it.
available_kib() { df -Pk -- "$1" | awk 'END {print $4}'; }
required=16384
for f in "$BIN_PATH" "$CORE_PATH" "$DATA_DIR/state.json" "$DATA_DIR/config.yaml" "$DATA_DIR/state.json.bak" "$TEMP_DIR/m-ui" "$TEMP_DIR/mihomo"; do
    [[ -e "$f" ]] || continue
    size="$(du -k -- "$f" | awk 'END {print $1}')"
    [[ "$size" =~ ^[0-9]+$ ]] || die "cannot determine staging space requirements"
    required=$((required + size))
done
for d in "$TEMP_DIR" "$INSTALL_DIR"; do
    free="$(available_kib "$d")"
    [[ "$free" =~ ^[0-9]+$ ]] && ((free >= required)) ||
        die "insufficient disk space for installation and rollback at $d (need ${required} KiB free)"
done
STOPPED_FOR_INSTALL=1
stop_checked || die "could not stop existing m-ui service safely"
save_transaction || die "could not preserve previous installation"
TRANSACTION=1
if [[ "$ACTION" == reinstall && -d "$DATA_DIR" ]]; then
    if [[ -x "$BIN_PATH" && -f "$DATA_DIR/state.json" ]] && "$BIN_PATH" help | grep -q 'm-ui tproxy-stop'; then
        "$BIN_PATH" tproxy-stop --data-dir "$DATA_DIR" || die "could not detach the panel's TProxy rules"
    fi
    clean_candidate="$(mktemp -d "$INSTALL_DIR/data.before-reinstall.XXXXXX")"
    rmdir "$clean_candidate"
    mv -- "$DATA_DIR" "$clean_candidate"
    CLEAN_BACKUP="$clean_candidate"
    info "Previous data saved to $CLEAN_BACKUP"
else
    backup_data_dir
fi
mkdir -p "$DATA_DIR"
chmod 0700 "$DATA_DIR"
install -m 0755 "$TEMP_DIR/m-ui" "$BIN_PATH"
if [[ -s "$TEMP_DIR/mihomo" ]]; then install -m 0755 "$TEMP_DIR/mihomo" "$CORE_PATH"; fi
if [[ "$SKIP_MIHOMO" -eq 0 ]]; then
    [[ -x "$CORE_PATH" ]] && "$CORE_PATH" -v >/dev/null 2>&1 || die "Mihomo executable verification failed"
fi

configure_args=(configure --data-dir "$DATA_DIR")
if [[ $new_install -eq 1 ]]; then
    configure_args+=(--listen-ip "$LISTEN_IP" --port "$PORT" --path "$PANEL_PATH" --username "$USERNAME" --core-path "$CORE_PATH" --password-stdin)
elif ((PORT_SET || PATH_SET || USERNAME_SET || PASSWORD_SET || LISTEN_SET)); then
    ((PORT_SET)) && configure_args+=(--port "$PORT")
    ((PATH_SET)) && configure_args+=(--path "$PANEL_PATH")
    ((USERNAME_SET)) && configure_args+=(--username "$USERNAME")
    ((LISTEN_SET)) && configure_args+=(--listen-ip "$LISTEN_IP")
    ((PASSWORD_SET)) && configure_args+=(--password-stdin)
fi
if [[ $new_install -eq 1 || ${#configure_args[@]} -gt 3 ]]; then
    if ((PASSWORD_SET)); then printf '%s' "$PASSWORD" | "$BIN_PATH" "${configure_args[@]}" >/dev/null
    else "$BIN_PATH" "${configure_args[@]}" >/dev/null
    fi || die "m-ui configuration failed"
fi

install -m 0755 "$TEMP_DIR/m-ui.sh" "${INSTALL_DIR}/m-ui.sh"
ln -sfn "${INSTALL_DIR}/m-ui.sh" "$MANAGER_PATH"
chown root:root "$INSTALL_DIR" "$DATA_DIR" "$BIN_PATH" "$INSTALL_DIR/m-ui.sh"
chmod 0700 "$DATA_DIR"
init_system="$(install_service)" || die "service installation failed"

# A failed certificate must not end the run here: on a new install the generated
# password is only printed below, and the panel already works over HTTP.
tls_failed=0
ssl_requested="$SSL_MODE"
if [[ $new_install -eq 1 || -n "$SSL_MODE" ]]; then
    if ! configure_tls; then
        tls_failed=1
        warn "TLS certificate setup failed; the panel runs over HTTP for now. Try again later with: m-ui ssl"
    fi
fi

# The settings CLI runs load()/migration and may write state.json. Never
# point it at the live state while the panel is running. Use an atomic-read
# snapshot in the protected installer directory, including its fallback.
read_panel_settings() {
    local snapshot="$TEMP_DIR/read-settings"
    mkdir -m 0700 "$snapshot" || return 1
    cp -- "$DATA_DIR/state.json" "$snapshot/state.json" || return 1
    if [[ -f "$DATA_DIR/state.json.bak" ]]; then
        cp -- "$DATA_DIR/state.json.bak" "$snapshot/state.json.bak" || return 1
    fi
    "$BIN_PATH" settings --data-dir "$snapshot"
}
settings="$(read_panel_settings)" || die "could not read panel settings safely"
current_listen="$(printf '%s\n' "$settings" | sed -n 's/^listen-ip: //p')"
current_port="$(printf '%s\n' "$settings" | sed -n 's/^port: //p')"
current_path="$(printf '%s\n' "$settings" | sed -n 's/^path: //p')"
current_user="$(printf '%s\n' "$settings" | sed -n 's/^username: //p')"
current_domain="$(printf '%s\n' "$settings" | sed -n 's/^domain: //p')"
current_tls="$(printf '%s\n' "$settings" | sed -n 's/^tls: //p')"
# Do not choose or advertise a WAN address until HTTPS has been confirmed.
private_panel_ipv4() {
    local a b c d
    IFS=. read -r a b c d <<< "$1"
    [[ $a =~ ^[0-9]+$ && $b =~ ^[0-9]+$ ]] || return 1
    ((a == 10 || (a == 172 && b >= 16 && b <= 31) || (a == 192 && b == 168) ||
      (a == 100 && b >= 64 && b <= 127) || (a == 169 && b == 254)))
}
mapfile -t assigned_ips < <(ip -o -4 addr show scope global | awk '{split($4,a,"/"); print a[1]}' | sort -u)
panel_ips=()
for address in "${assigned_ips[@]}"; do
    if [[ "$current_tls" == enabled ]] || private_panel_ipv4 "$address"; then panel_ips+=("$address"); fi
done
server_ip="${panel_ips[0]:-127.0.0.1}"
access_scheme=http
case "$current_listen" in
    ''|0.0.0.0|::) access_host="$server_ip" ;;
    *) access_host="$current_listen" ;;
esac
[[ "$access_host" == *:* ]] && access_host="[$access_host]"
if [[ "$current_tls" == enabled ]]; then
    access_scheme=https
    [[ -n "$current_domain" ]] && access_host="$current_domain"
fi

# The previous systemd status alone could report a successful install while
# the listener was still down. Report a failure and retain diagnostics/backups.
if ! verify_panel_ready "$current_listen" "$current_port" "$current_path" "$current_tls"; then
    warn "m-ui login endpoint did not become ready; installation is NOT verified"
    [[ -n "$BACKUP_PATH" ]] && warn "Data snapshot: $BACKUP_PATH"
    if [[ "$INIT_SYSTEM" == systemd ]]; then
        warn "Inspect: systemctl status m-ui; journalctl -u m-ui -n 100 --no-pager"
    else
        warn "Inspect: rc-service m-ui status; /var/log/m-ui.log"
    fi
    # Keep generated credentials recoverable after a failed first installation.
    echo "Use m-ui settings to inspect the configured panel; reset credentials if needed."
    die "panel readiness check failed"
fi
# A wildcard listener should answer through its assigned IPv4 address too.
# A container without a network address cannot be advertised as LAN-ready.
LAN_VERIFIED=0
if [[ -z "$current_listen" || "$current_listen" == 0.0.0.0 ]]; then
    if (("${#panel_ips[@]}")); then
        verify_panel_ready "$server_ip" "$current_port" "$current_path" "$current_tls" || die "panel does not answer on its assigned LAN/VPN address"
        LAN_VERIFIED=1
    else
        warn "No eligible LAN/VPN IPv4 address for the current transport; only loopback verified"
    fi
fi
if [[ "$tls_failed" -eq 1 && -n "$ssl_requested" ]]; then
    die "requested TLS configuration failed"
fi
panel_service_active || die "service stopped during final verification"
if [[ "$INIT_SYSTEM" == systemd ]]; then
    systemctl is-enabled --quiet m-ui || die "panel autostart is not enabled"
else
    [[ -L /etc/runlevels/default/m-ui ]] || die "panel autostart is not enabled"
fi
os_label="$( ( . /etc/os-release 2>/dev/null || true; printf '%s' "${PRETTY_NAME:-Linux}" ) )"
panel_version="$("$BIN_PATH" version)"
mihomo_version="not installed / не установлен"
if [[ -x "$CORE_PATH" ]]; then mihomo_version="$("$CORE_PATH" -v 2>/dev/null | sed -n '1p')" || mihomo_version=unknown; fi
TRANSACTION=0
STOPPED_FOR_INSTALL=0
echo
printf '%s\n' '============================================================' '                     M-UI Fusion' '============================================================'
info "m-ui installation completed (${init_system}); local login page verified"
printf 'Action / Действие: %s\nPanel version / Версия панели: %s\nMihomo: %s\nOS / Система: %s\nArchitecture / Архитектура: %s\n' "$ACTION" "$panel_version" "$mihomo_version" "$os_label" "$ARCH"
printf 'Service / Служба: active\nAutostart / Автозапуск: enabled\n'
printf 'Device IPv4 / IPv4 устройства: %s\n' "${assigned_ips[*]:-not assigned}"
printf 'Environment / Среда: %s\n' "$(systemd-detect-virt 2>/dev/null || true)"
printf 'Listen / Интерфейс: %s\nPort / Порт: %s\n' "$current_listen" "$current_port"
printf 'TLS: %s\n' "$current_tls"
echo -e "${green}Access URL:${plain} ${access_scheme}://${access_host}:${current_port}${current_path}"
echo -e "${green}Username:${plain}   ${current_user}"
if [[ $new_install -eq 1 || $PASSWORD_SET -eq 1 ]]; then echo -e "${green}Password:${plain}   ${PASSWORD}"
else echo -e "${green}Password:${plain}   unchanged (forgot it? run: m-ui reset-credentials)"
fi
# Show each actual IPv4 interface address for LAN and routed VPN access.
# A local listener test cannot prove reachability through an external firewall.
if [[ -z "$current_listen" || "$current_listen" == 0.0.0.0 ]]; then
    echo "LAN / VPN access (when routed and permitted by firewall):"
    while IFS= read -r address; do
        [[ -n "$address" ]] && printf '  %s://%s:%s%s\n' "$access_scheme" "$address" "$current_port" "$current_path"
    done < <(printf '%s\n' "${panel_ips[@]}")
elif [[ "$current_listen" == 127.0.0.1 || "$current_listen" == ::1 ]]; then
    echo "Loopback only: use SSH port forwarding for remote access."
fi
printf 'Backup / Резервная копия: %s\n' "${CLEAN_BACKUP:-${BACKUP_PATH:-not created}}"
printf 'Management / Управление: sudo m-ui\n'
echo "Local HTTP/TLS login check: PASS"
if [[ "$LAN_VERIFIED" -eq 1 ]]; then echo "Assigned IPv4 login check: PASS"; fi
echo "Remote reachability depends on routing, VPN and firewall. TLS names must match the certificate."
echo -e "${yellow}Save these credentials now. Configure HTTPS in Panel Settings before exposing the panel publicly.${plain}"
printf '%s\n' '============================================================'
if [[ -n "$BACKUP_PATH" ]]; then
    echo
    echo -e "${green}Data snapshot:${plain} ${BACKUP_PATH}"
    echo "Restore it with:"
    echo "  m-ui stop && tar -xzf ${BACKUP_PATH} -C ${DATA_DIR} && m-ui start"
fi
echo
echo "Management commands:"
echo "  m-ui start | stop | restart | status | logs | settings | configure"
echo "  m-ui update | update-menu | ssl | reset-credentials | reset-path | uninstall"
# A TLS mode given on the command line is part of what was asked for; report it
# after the credentials have been shown.
exit 0
