# Docker — candidate / Кандидат

**Not yet released / Пока не опубликовано как стабильный вариант.** Run acceptance on AMD64 and ARM64 before publishing. Docker Engine must already be installed on a Linux host. The installer does not install or upgrade the Docker daemon or alter native M-UI services.

После успешной приёмки и публикации образа планируется одна команда:
~~~bash
f=$(mktemp) && curl -fsSL --proto '=https' --proto-redir '=https' https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.0/docker-install.sh -o "$f" && bash -n "$f" && sudo bash "$f"
~~~
Эта ссылка ещё не опубликована; не используйте её до завершения приёмки.

- AMD64/ARM64, image ghcr.io/xenofan-git/m-ui-fusion:v1.0.0. Both bundled Mihomo archives are pinned by SHA-256.
- Container m-ui-fusion, managed directory /opt/m-ui-fusion-docker, separate from native /usr/local/m-ui. Persistent data/core bind mounts and protected backups. Existing legacy Compose installations are not migrated automatically. Active native m-ui or legacy m-ui containers block install/update rather than risking host-network port conflicts.
- Default host networking for dynamically configured listeners, no privileged mode or NET_ADMIN/TUN by default. New panel port chosen automatically; actual address and port printed after login readiness. Check LAN/VPN routes, firewall and TLS separately.
- Repeat command: update, remove retaining data, cancel. Explicit --install, --update or --remove. Restore retained data with --install. No automatic purge or clean reinstall in this candidate.
- Update pulls image before stopping; stores full data/core archive; starts candidate and verifies login endpoint and running Mihomo process; restores previous data and container on failure. Keep independent backup; external TLS files outside mounted directories are not automatically copied. Existing listen address and core are retained.
- Manage: sudo docker logs m-ui-fusion; sudo docker restart m-ui-fusion. Logs contain initial credentials: do not publish them. Docker web update is not a native systemd update; use the installer.
- Acceptance tests build native AMD64 and ARM64 images, exercise install/update/failure rollback/remove/restore and compare persistent settings and core hash.

For a local CI candidate use `sudo bash docker-install.sh --install --local-image` only after building the release-tagged image locally. The stable link will be activated only after acceptance. No native panel or old Compose installation is modified.
