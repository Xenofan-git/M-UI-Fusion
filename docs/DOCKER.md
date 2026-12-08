# Docker — candidate / Кандидат

**Not yet released / Пока не опубликовано как стабильный вариант.** Run acceptance on AMD64 and ARM64 before publishing. On Debian/Ubuntu the bootstrap installs missing curl and CA certificates; the installer installs missing Docker Engine (docker.io from signed distribution repositories) and utilities. Existing running engines are reused without upgrade/replacement; a stopped or partial engine is reported for manual repair. Other Linux distributions require working dependencies. No native M-UI services are changed.

После успешной приёмки и публикации образа планируется одна команда:
~~~bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then . /etc/os-release; case "$ID" in debian|ubuntu) ;; *) echo "Install curl and CA certificates with your package manager" >&2; exit 1;; esac; "${admin[@]}" apt-get -o Acquire::Retries=3 -o DPkg::Lock::Timeout=120 update; "${admin[@]}" apt-get -o DPkg::Lock::Timeout=120 install -y --no-install-recommends --no-upgrade --no-remove curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.0/docker-install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f"'
~~~
Эта ссылка ещё не опубликована; не используйте её до завершения приёмки.

На чистом Debian/Ubuntu не требуется заранее устанавливать Docker, Compose или curl. Установщик проверяет утилиты, CA-сертификаты, Docker CLI и локальный daemon; устанавливает только недостающие пакеты из репозиториев дистрибутива, включает и запускает новую службу Docker, повторно проверяет её. Уже работающий Docker не обновляется и не перезапускается. Если существующий daemon не отвечает или установлен частично, операция прекращается без замены Docker. При удалении и отмене пакеты не устанавливаются. Установка Docker может создавать собственные сетевые правила и службы: для LXC с Docker необходимы разрешения хоста, которые скрипт не изменяет.

- AMD64/ARM64, image ghcr.io/xenofan-git/m-ui-fusion:v1.0.0. Both bundled Mihomo archives are pinned by SHA-256.
- Container m-ui-fusion, managed directory /opt/m-ui-fusion-docker, separate from native /usr/local/m-ui. Persistent data/core bind mounts and protected backups. Existing legacy Compose installations are not migrated automatically. Active native m-ui or legacy m-ui containers block install/update rather than risking host-network port conflicts.
- Default host networking for dynamically configured listeners, no privileged mode or NET_ADMIN/TUN by default. New panel port chosen automatically; actual address and port printed after login readiness. Check LAN/VPN routes, firewall and TLS separately.
- Repeat command: update, remove retaining data, cancel. Explicit --install, --update or --remove. Restore retained data with --install. No automatic purge or clean reinstall in this candidate.
- Update pulls image before stopping; stores full data/core archive; starts candidate and verifies login endpoint and running Mihomo process; restores previous data and container on failure. Keep independent backup; external TLS files outside mounted directories are not automatically copied. Existing listen address and core are retained.
- Manage: sudo docker logs m-ui-fusion; sudo docker restart m-ui-fusion. Logs contain initial credentials: do not publish them. Docker web update is not a native systemd update; use the installer.
- Acceptance tests build native AMD64 and ARM64 images, exercise install/update/failure rollback/remove/restore and compare persistent settings and core hash.

For a local CI candidate use `sudo bash docker-install.sh --install --local-image` only after building the release-tagged image locally. The stable link will be activated only after acceptance. No native panel or old Compose installation is modified.
