#!/bin/sh

set -eu

MUI_BIN=/opt/m-ui/bin/m-ui
DATA_DIR=${MUI_DATA_DIR:-/opt/m-ui/data}
CORE_PATH=${MUI_CORE_PATH:-/opt/m-ui/core/mihomo}
LISTEN_IP=${MUI_LISTEN_IP:-0.0.0.0}
PANEL_PORT=${MUI_PANEL_PORT:-2053}

random_hex() {
    bytes=$1
    od -An -N "$bytes" -tx1 /dev/urandom | tr -d ' \n'
}

mkdir -p "$DATA_DIR" "$(dirname "$CORE_PATH")"

if [ ! -x "$CORE_PATH" ]; then
    cp /opt/m-ui/bootstrap/mihomo "$CORE_PATH"
    chmod 0755 "$CORE_PATH"
    echo "Installed bundled Mihomo core at $CORE_PATH"
fi

# Explicit arguments run the m-ui CLI without changing panel settings. This
# keeps commands such as `docker compose run --rm m-ui version` predictable.
if [ "$#" -gt 0 ]; then
    exec "$MUI_BIN" "$@"
fi

if [ ! -f "$DATA_DIR/state.json" ]; then
    username=${MUI_USERNAME:-admin}
    password=${MUI_PASSWORD:-}
    setup_file="$DATA_DIR/.docker-initial-password"
    if [ -f "$setup_file" ]; then
        IFS= read -r password < "$setup_file"
    fi
    panel_path=${MUI_PATH:-}

    if [ -z "$password" ]; then
        password=$(random_hex 16)
        (umask 077; set -C; printf "%s\n" "$password" > "$setup_file")
    fi
    if [ -z "$panel_path" ]; then
        panel_path="/$(random_hex 8)/"
    fi

    set -- configure \
        --data-dir "$DATA_DIR" \
        --core-path "$CORE_PATH" \
        --listen-ip "$LISTEN_IP" \
        --port "$PANEL_PORT" \
        --path "$panel_path" \
        --username "$username"

    printf '%s\n' "$password" | "$MUI_BIN" "$@" --password-stdin

    echo
    echo "m-ui was initialized. Save these values now:"
    echo "  URL:      http://<server-ip>:${PANEL_PORT}${panel_path}"
    echo "  Username: $username"
    echo "  Password: supplied by the installer, MUI_PASSWORD, or the private bootstrap file"
    echo
else
    # Do not silently downgrade an existing HTTPS panel if the cert/key were
    # mounted only in the old container or are no longer valid.
    settings=$("$MUI_BIN" settings --data-dir "$DATA_DIR")
    cert=$(printf '%s\n' "$settings" | sed -n 's/^cert-file: //p')
    key=$(printf '%s\n' "$settings" | sed -n 's/^key-file: //p')
    if [ -n "$cert$key" ]; then
        if [ "${MUI_MANAGED_DOCKER:-0}" = 1 ]; then
            cert_real=$(realpath -e -- "$cert") || exit 1
            key_real=$(realpath -e -- "$key") || exit 1
            case "$cert_real" in "$DATA_DIR"/*) ;; *) echo "Managed Docker TLS certificate is outside persistent data" >&2; exit 1;; esac
            case "$key_real" in "$DATA_DIR"/*) ;; *) echo "Managed Docker TLS key is outside persistent data" >&2; exit 1;; esac
        fi
        if ! printf '%s\n' "$settings" | grep -Fxq 'tls: enabled'; then
            echo "Configured TLS files are missing or invalid; refusing HTTP fallback" >&2
            exit 1
        fi
    fi
    # Pin only the core path. Preserve the existing listen address, TLS,
    # credentials and all other saved settings on container replacement.
    "$MUI_BIN" configure \
        --data-dir "$DATA_DIR" \
        --core-path "$CORE_PATH" >/dev/null
fi

cd /opt/m-ui
exec "$MUI_BIN"
