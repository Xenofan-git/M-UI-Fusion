# M-UI Fusion in Docker / M-UI Fusion в Docker

[Русский](#русский) · [English](#english)

## Русский

### Требования

- Debian/Ubuntu, Linux AMD64 или ARM64; Bash и доступ администратора (root или sudo). Нужны доступ к GitHub, GHCR и репозиториям Debian/Ubuntu, а также место и для образа Docker, и для постоянных данных и резервных копий.
- На чистом хосте команда ниже устанавливает отсутствующие curl и CA-сертификаты, сам установщик добавляет необходимые утилиты и Docker Engine (`docker.io` из подписанных репозиториев дистрибутива). Если используется systemd, новая служба Docker включается и запускается. Рабочий локальный Docker используется без обновления, замены и перезапуска. Доступный только по удалённой сети или неработающий Docker не подменяется: восстановите локальный daemon и повторите команду. Compose не нужен.
- По умолчанию используются управляемый контейнер `m-ui-fusion` и каталог `/opt/m-ui-fusion-docker`. Нативная установка в `/usr/local/m-ui` и прежние тома Docker Compose не мигрируют автоматически. При конфликте с активной нативной или прежней Docker-установкой не отключайте рабочую службу ради теста: используйте отдельный хост или ВМ.

### Установка одной командой

Следующая команда предназначена для Docker-пакета [v1.0.3](https://github.com/Xenofan-git/M-UI-Fusion/releases/tag/v1.0.3) и работает после появления в нём файла `docker-install.sh`. Установщик загружает готовый образ `ghcr.io/xenofan-git/m-ui-fusion:v1.0.3` для своей архитектуры, настраивает автозапуск контейнера и перед успехом проверяет доступность страницы входа и Mihomo.

~~~bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then . /etc/os-release; case "$ID" in debian|ubuntu) ;; *) echo "Install curl and CA certificates with your package manager" >&2; exit 1;; esac; "${admin[@]}" apt-get -o Acquire::Retries=3 -o DPkg::Lock::Timeout=120 update; "${admin[@]}" apt-get -o DPkg::Lock::Timeout=120 install -y --no-install-recommends --no-upgrade --no-remove curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/docker-install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f"'
~~~

Сохраните полный URL и учётные данные новой установки в менеджере паролей. Не копируйте итоговый блок и необработанный журнал контейнера в публичные обсуждения. Для проверки файла перед запуском скачайте опубликованный установщик и его манифест в закрытый каталог:

~~~bash
umask 077
workdir=$(mktemp -d)
cd "$workdir"
base=https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3
curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 "$base/docker-install.sh" -o docker-install.sh &&
curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 "$base/DOCKER-SHA256SUMS" -o DOCKER-SHA256SUMS &&
grep -E '^[0-9a-f]{64}  docker-install\.sh$' DOCKER-SHA256SUMS | sha256sum --strict -c - &&
bash -n docker-install.sh
~~~

Запускайте нижеследующие команды только после успешной проверки контрольной суммы и синтаксиса. Без sudo можно работать из root-оболочки.

### Обновление, переустановка и удаление

Повторный запуск команды установки откроет меню существующей установки. В автоматизации выбирайте ровно одно действие:

| Действие | Команда | Что произойдёт |
| --- | --- | --- |
| Обновить | `sudo bash docker-install.sh --update` | Сохраняет данные, настройки и имеющийся Mihomo. Создаёт резервную копию; при неготовности новой версии восстанавливает прежнее состояние. |
| Чистая переустановка | `sudo bash docker-install.sh --reinstall` | Сохраняет старые данные в резервной копии и создаёт чистую установку. Сохраните новые URL и логин/пароль. |
| Удалить с сохранением данных | `sudo bash docker-install.sh --remove` | Убирает управляемый контейнер. Данные, ядро и резервные копии остаются. |
| Восстановить после удаления | `sudo bash docker-install.sh --install` | Создаёт контейнер с оставшимися настройками и ядром. |
| Отменить | `sudo bash docker-install.sh --cancel` | Не выполняет операцию установки. |

`sudo bash docker-install.sh --purge` удаляет данные управляемой установки только после отдельного явного подтверждения. До него скопируйте нужные данные и резервные копии в **другой каталог**. Удаление не предназначено для Docker Engine, системных пакетов и чужих контейнеров, образов или томов. Не используйте `docker system prune` или `docker compose down -v` для штатного удаления.

В Docker кнопка «Обновить панель» проверяет опубликованную сборку панели для своей архитектуры, но не запускает нативный systemd-установщик и не сравнивает прочие слои образа. Для установки новой сборки используйте `--update` на хосте. Не подключайте к панели Docker socket.

### Хранилище, резервное копирование и восстановление

| Путь на хосте | Содержимое |
| --- | --- |
| `/opt/m-ui-fusion-docker/data` | Учётные данные, подписки, входы и выходы, маршрутизация, DNS и Sniffer, состояние мониторинга/Watchdog, файлы и журналы панели, которые она пишет в этот каталог. |
| `/opt/m-ui-fusion-docker/core` | Постоянное ядро Mihomo. При обычном обновлении сохраняется. |
| `/opt/m-ui-fusion-docker/backups` | Снимки операций. Это не замена внешним резервным копиям. |

Для резервной копии остановите свой контейнер, сохраните каталоги `data` и `core` архивом с сохранением прав, проверьте читаемость архива (`tar -tzf`) и снова запустите контейнер, если он до этого работал. Храните копию закрытой и отдельно от Docker-хоста: в ней есть пароли, подписки и, возможно, приватные ключи. Для полного восстановления возьмите доверенный снимок со структурой `data/` и `core/`, остановите управляемый контейнер, распакуйте в отдельный каталог, проверьте наличие `data/state.json` и `core/mihomo`, сохраните текущие каталоги отдельно и замените их восстановленными. Если контейнер удалён, после восстановления запускайте `--install`; иначе запустите этот контейнер и проверьте прежний URL, логин и состояние Mihomo. Не распаковывайте сторонние архивы с правами root.

Файлы TLS сохраняются автоматически только тогда, когда сертификат и ключ лежат в постоянном каталоге, доступном **внутри** контейнера, например `/opt/m-ui/data/certs/`. Не используйте только путь Docker-хоста в настройках панели. Внешние сертификаты, ручные bind-mount и журналы драйвера Docker резервируйте отдельно; при замене управляемого контейнера произвольные ручные монтирования не следует считать сохранёнными.

### Управление и доступ

~~~bash
sudo docker ps --filter 'name=^/m-ui-fusion$'
sudo docker inspect --format '{{.State.Status}} {{.HostConfig.RestartPolicy.Name}} {{.Image}}' m-ui-fusion
sudo docker logs --tail 100 m-ui-fusion
sudo docker restart m-ui-fusion
~~~

Управляемый контейнер использует сеть хоста. Порты панели, входов и подписок фактически занимают порты хоста; не дублируйте их и не считайте панель защищённой одним только фактом запуска в Docker. Из LAN/VPN используйте разрешённый адрес, порт и полный путь из итогового блока, сохраняя актуальное имя TLS. Если слушатель привязан к loopback, используйте SSH-туннель, например `ssh -L 8443:127.0.0.1:PORT user@HOST` (подставьте фактический порт). Для публичного доступа используйте доверенный TLS и явно ограничьте firewall. HTTP-панель и незащищённые прокси в интернет не выставляйте. Автозапуск `unless-stopped` не переопределяет осознанную ручную остановку.

Docker внутри LXC зависит от разрешений и поддержки ядра именно хоста: нужны рабочие namespaces, cgroups, сеть и хранилище Docker. Скрипт не выдаёт контейнеру привилегии и не меняет параметры Proxmox/LXC. Если Docker daemon не запускается в LXC, используйте ВМ или штатную Linux/LXC-установку. TUN/прозрачная маршрутизация не входят в базовый Docker-сценарий; не ослабляйте изоляцию ради обычных HTTP/SOCKS5/Mixed-входов.

[Подробная информация об удалённом доступе](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Remote-Access-RU) · [Нативная установка](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Installation-RU).

---

## English

### Requirements

- Debian/Ubuntu, Linux AMD64 or ARM64, Bash, and administrator access (root or sudo). Allow access to GitHub, GHCR and the distribution repositories, and leave room for the Docker image, persistent data and backups.
- On a minimal host the command below installs missing curl and CA certificates. The installer adds required utilities and Docker Engine (`docker.io` from signed distribution repositories), and enables and starts a newly installed service under systemd. It reuses a working local engine without upgrades, replacement or restarts. An unavailable or remote daemon is not replaced; restore a working local daemon and rerun. Compose is not required.
- The managed container is `m-ui-fusion` and the managed path is `/opt/m-ui-fusion-docker`. Native data at `/usr/local/m-ui` and old Compose volumes are not migrated automatically. If a running native or legacy Docker installation conflicts, use a separate host or VM rather than stopping a production service to experiment.

### One-command installation

This command uses the Docker asset from [v1.0.3](https://github.com/Xenofan-git/M-UI-Fusion/releases/tag/v1.0.3); use it once that release lists `docker-install.sh`. The installer pulls `ghcr.io/xenofan-git/m-ui-fusion:v1.0.3` for the host architecture, configures container autostart, and checks panel and Mihomo readiness before reporting success.

~~~bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then . /etc/os-release; case "$ID" in debian|ubuntu) ;; *) echo "Install curl and CA certificates with your package manager" >&2; exit 1;; esac; "${admin[@]}" apt-get -o Acquire::Retries=3 -o DPkg::Lock::Timeout=120 update; "${admin[@]}" apt-get -o DPkg::Lock::Timeout=120 install -y --no-install-recommends --no-upgrade --no-remove curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/docker-install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f"'
~~~

Record the full URL and new credentials in a password manager. Do not copy the full summary or unsanitized Docker logs into public discussions. To verify the script before running it, download both published files into a private directory:

~~~bash
umask 077
workdir=$(mktemp -d)
cd "$workdir"
base=https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3
curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 "$base/docker-install.sh" -o docker-install.sh &&
curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 "$base/DOCKER-SHA256SUMS" -o DOCKER-SHA256SUMS &&
grep -E '^[0-9a-f]{64}  docker-install\.sh$' DOCKER-SHA256SUMS | sha256sum --strict -c - &&
bash -n docker-install.sh
~~~

Only run the following installer commands after checksum and syntax verification succeeds. Omit sudo when running as root.

### Update, reinstall and removal

Rerun the quick command to open the existing-installation menu. For automation, select exactly one action:

| Action | Command | Result |
| --- | --- | --- |
| Update | `sudo bash docker-install.sh --update` | Retains settings and existing Mihomo. Backs up the installation; restores its previous state if the candidate is not ready. |
| Clean reinstall | `sudo bash docker-install.sh --reinstall` | Backs up the previous data and starts with clean state. Save the new URL and credentials. |
| Remove and retain data | `sudo bash docker-install.sh --remove` | Removes the managed container, not its persistent data, core or backups. |
| Restore after removal | `sudo bash docker-install.sh --install` | Re-creates the managed container with the retained settings and core. |
| Cancel | `sudo bash docker-install.sh --cancel` | Does not perform the installation operation. |

`sudo bash docker-install.sh --purge` deletes managed installation data only after separate explicit confirmation. Copy anything you intend to keep, including backups, **outside the managed directory first**. Removal is not meant to delete Docker Engine, system dependencies, unrelated containers, images or volumes. Do not use `docker system prune` or `docker compose down -v` as normal removal steps.

The Docker panel’s update button checks the published panel binary for its architecture. It does not compare unrelated image layers or run the native systemd installer. Apply a container update from the host with `--update`. Never mount the host Docker socket into the panel for this purpose.

### Persistent storage, backup and recovery

| Host path | Contents |
| --- | --- |
| `/opt/m-ui-fusion-docker/data` | Credentials, subscriptions, inbound and outbound settings, routing, DNS, Sniffer, monitor/Watchdog settings, and files or logs the panel writes here. |
| `/opt/m-ui-fusion-docker/core` | The persistent Mihomo binary, retained during normal updates. |
| `/opt/m-ui-fusion-docker/backups` | Operation snapshots, not a substitute for off-host backups. |

For a separate backup, stop your managed container, create a permissions-preserving archive of `data` and `core`, validate it with `tar -tzf`, and restart the container if it was previously running. Keep an access-controlled copy off-host; it can contain passwords, subscriptions and private keys. To restore, use only a trusted archive containing `data/` and `core/`. Stop the managed container, unpack the archive into a staging directory, verify `data/state.json` and `core/mihomo`, preserve the current directories separately, and replace them with the restored directories. If the container had been removed, run `--install` after restoring the directories. Otherwise start the container and confirm the original URL, login and Mihomo readiness. Do not extract untrusted archives as root.

TLS certificates and keys persist automatically only when they are stored under a persistent directory reachable **inside** the container, for example `/opt/m-ui/data/certs/`. Host-only paths do not work in panel settings. Back up external certificates, custom bind mounts and Docker-driver logs separately; do not assume ad hoc mounts will survive managed replacement.

### Management and network access

~~~bash
sudo docker ps --filter 'name=^/m-ui-fusion$'
sudo docker inspect --format '{{.State.Status}} {{.HostConfig.RestartPolicy.Name}} {{.Image}}' m-ui-fusion
sudo docker logs --tail 100 m-ui-fusion
sudo docker restart m-ui-fusion
~~~

The installer uses host networking. Panel, inbound and subscription listeners bind real ports on the host. Avoid conflicts and remember that Docker does not hide these host-network listeners. From a trusted LAN or routed VPN use the configured address, port and full path from the installer, with a matching TLS name. For a loopback-only panel, use an SSH tunnel, for example `ssh -L 8443:127.0.0.1:PORT user@HOST` substituting the actual port. For public access use trusted TLS and explicit firewall rules. Do not expose a plain HTTP panel or unauthenticated proxy on the internet. The `unless-stopped` restart policy respects a deliberate manual stop.

Docker inside LXC depends on the outer host’s kernel and permitted namespace, cgroup, networking and storage capabilities. This installer does not grant privileges or modify Proxmox/LXC settings. If Docker cannot run in LXC, use a VM or the native Linux/LXC installer. TUN and transparent routing are outside the base Docker configuration; do not weaken the container for ordinary HTTP/SOCKS5/Mixed listeners.

[Remote access guide](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Remote-Access-EN) · [Native installation](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Installation-EN).

**TProxy v1.0.3:** не поддерживается внутри Docker; не выдавайте контейнеру дополнительные привилегии ради этого режима. / TProxy is not supported in Docker; do not grant the container extra privileges to enable it. [Native Linux guide](TPROXY.md).
