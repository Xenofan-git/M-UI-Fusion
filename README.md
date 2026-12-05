[Русский](#русский) | [English](#english) | [简体中文](/README.zh_CN.md) | [繁體中文](/README.zh_TW.md) | [日本語](/README.ja.md) | [فارسی](/README.fa.md) | [Tiếng Việt](/README.vi.md) | [Español](/README.es.md) | [Türkçe](/README.tr.md) | [Українська](/README.uk.md) | [Português (Brasil)](/README.pt_BR.md)

<p align="center">
  <img src="./media/m-ui_logo.png" alt="M-UI Fusion (original m-ui logo)" width="420">
</p>

# M-UI Fusion

## Русский

> [!IMPORTANT]
> **M-UI Fusion — расширенная версия оригинальной [m-ui](https://github.com/RomanovCaesar/m-ui) на базе Mihomo. Наш репозиторий: [Xenofan-git/M-UI-Fusion](https://github.com/Xenofan-git/M-UI-Fusion). Основа форка — m-ui v0.3.3.**
> Добавлены штатные настройки **Sniffer** в разделе **Mihomo Settings → Basics → Sniffer**: HTTP, TLS, QUIC, Force DNS Mapping, Parse Pure IP, Override Destination. Настройки сохраняются в `state.json` и встраиваются непосредственно в `config.yaml` — без дополнительного сервиса.
>
> **Установка форка:** выполняйте команды из [подробной SSH-инструкции](docs/INSTALL.ru.md); они скачивают **нашу** версию и проверяют SHA-256. Перед обновлением обязательно сохраните бинарник, `state.json` и `config.yaml`. [Релизы](https://github.com/Xenofan-git/M-UI-Fusion/releases) · [Sniffer](docs/sniffer.md).

**Балансировщики — вкладка внутри Mihomo Settings:** группы больше не смешиваются с узлами в Outbounds. Можно добавить в одну группу несколько подписок, и их узлы будут обновляться автоматически. [Инструкция](docs/BALANCERS.ru.md).

**Балансировщик из подписки:** в **Mihomo Settings → Балансировщики** нажмите «Добавить балансировщик из подписки», чтобы загрузить узлы, настроить фильтры «Оставить только / Исключить», выбрать серверы и автообновление. Все узлы сохраняются в Outbounds. [Инструкция](docs/OUTBOUND-SUBSCRIPTIONS.ru.md).

**Стабильный релиз v1.0.0:** адаптивный Smart Health Monitor, Watchdog Mihomo, постоянная диагностика, восстановление обновлений подписок и усовершенствованное управление правилами и балансировщиками. [Полное двуязычное описание выпуска](docs/releases/v1.0.0.md).

## Быстрая установка одной командой (Linux)

Подключитесь к своему серверу по SSH и выполните одну команду:

```bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then command -v apt-get >/dev/null || { echo "Install curl and CA certificates with your package manager" >&2; exit 1; }; "${admin[@]}" apt-get update; "${admin[@]}" apt-get install -y --no-install-recommends curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.0/install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f" --version v1.0.0'
```

Установщик автоматически определит архитектуру (AMD64, ARM64 и другие поддерживаемые), проверит SHA-256 бинарника M-UI Fusion, установит Mihomo и запустит панель. При новой установке он предложит настроить TLS и выведет адрес панели, логин и пароль. По умолчанию панель слушает все интерфейсы: ограничьте доступ доверенной сетью или межсетевым экраном, не открывайте HTTP-панель в интернет. Для защищённого доступа по SSH-туннелю, резервного копирования, обновления и отката см. [подробную инструкцию](docs/INSTALL.ru.md).

При обнаружении существующей установки меню предлагает: **1 — обновление с сохранением настроек; 2 — чистая переустановка с резервной копией; 3 — удаление бинарников и службы с сохранением данных; 0 — отмена.** Для автоматизации укажите `--update`, `--reinstall` или `--remove` явно. Установщик проверяет страницу входа по HTTP/HTTPS, а для стандартного LAN-режима также по назначенному IPv4-адресу; при ошибке не выводит сообщение об успешной установке.

На минимальном Debian/Ubuntu, в том числе LXC, команда автоматически установит curl и CA-сертификаты, а установщик — остальные отсутствующие зависимости. Поддержка LXC: контейнер с работающим systemd, собственным IP и доступом к GitHub; для SOCKS5/HTTP не требуется привилегированный контейнер. Для удалённого доступа используйте маршрутизируемый VPN, например Tailscale, либо настроенный HTTPS с разрешённым портом. Установщик не отключает межсетевой экран и не открывает публичные порты автоматически.

---

## Возможности M-UI Fusion и наследие m-ui

[![Release](https://img.shields.io/github/v/release/Xenofan-git/M-UI-Fusion.svg)](https://github.com/Xenofan-git/M-UI-Fusion/releases)
[![Build](https://img.shields.io/github/actions/workflow/status/Xenofan-git/M-UI-Fusion/release.yml.svg)](https://github.com/Xenofan-git/M-UI-Fusion/actions)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Xenofan-git/M-UI-Fusion.svg)](https://github.com/Xenofan-git/M-UI-Fusion/blob/main/go.mod)
[![Downloads](https://img.shields.io/github/downloads/Xenofan-git/M-UI-Fusion/total.svg)](https://github.com/Xenofan-git/M-UI-Fusion/releases/latest)
[![License](https://img.shields.io/github/license/Xenofan-git/M-UI-Fusion.svg)](https://github.com/Xenofan-git/M-UI-Fusion/blob/main/LICENSE)

Панель управления сервером на базе [Mihomo](https://github.com/MetaCubeX/mihomo). Логика работы повторяет 3x-ui, интерфейс доступен в трёх темах (shadcn по умолчанию, Material Design 3 и Apple Liquid Glass), а конфигурация строится в родном YAML-формате Mihomo. Панель доступна на 11 языках.

> [!IMPORTANT]
> Используйте проект только на серверах и в сетях, которыми вы владеете или которыми вам разрешено управлять. Соблюдайте местное законодательство, условия провайдеров и правила сервисов, к которым вы обращаетесь.

Полная документация находится в [m-ui Wiki](https://github.com/RomanovCaesar/m-ui/wiki) (на английском). Канал [MihomoUI в Telegram](https://t.me/MihomoUI) относится к оригинальному проекту; новости M-UI Fusion публикуются в нашем GitHub.

<p align="center">
  <img src="./media/screenshots/en/inbounds.png" alt="Inbound и клиенты" width="900">
</p>

## Возможности

**Панель и Mihomo**
* Дашборд с состоянием системы, трафика, соединений и Mihomo; Mihomo запускается вместе с панелью
* Генерация и проверка конфигурации в родном YAML Mihomo, просмотр и скачивание итогового файла
* Переключение версий Mihomo из официальных релизов MetaCubeX, обновление GeoIP / GeoSite / MetaDB
* Полное резервное копирование и восстановление: настройки, входы, идентичность Multi-control (по желанию), кэш межпанельных подписок, шаблоны подписок и клиентские устройства Multi-control
* **Переход с 3x-ui в один клик:** импорт `x-ui.db` (v2.9.3–v3.10.2) или `config.json` от Xray; входы, клиенты с лимитами, сроками и трафиком, исходящие, балансировщики и правила маршрутизации добавляются к тому, что уже есть в панели, а всё, что Mihomo не умеет, перечислено в скачиваемом журнале преобразования
* Интерфейс на английском, упрощённом и традиционном китайском, японском, русском, персидском, вьетнамском, испанском, турецком, украинском и бразильском португальском

**Входы и клиенты**
* Слушатели `mixed`, `socks`, `http`, `shadowsocks`, `snell`, `vmess`, `vless`, `trojan`, `hysteria2`, `tuic`, `anytls`, `mieru`, `sudoku`, `shadowquic`, `trusttunnel` и `hysteria2-realm`
* Настройки TLS, Reality, ShadowTLS, RestTLS, TLSMirror, JLS, Trojan SS, XHTTP, mKCP, Mekya и обфускации
* Учётные данные, лимиты трафика, срок действия, периодический сброс, автопродление и онлайн-статус для каждого клиента; лимиты и на уровне входа
* Ссылки и QR-коды, импорт входов из YAML-описания слушателя Mihomo, массовый сброс трафика

**Подписки**
* Страница подписки в браузере: расход, лимит, срок действия, узлы и импорт в Clash Caesar в один клик
* **Шаблоны подписок:** каждая подписка — это полный профиль клиента, собранный из встроенного шаблона (Китай / Россия / Иран) или вашего собственного шаблона Mihomo
* Полные профили для Mihomo/Clash, Stash, sing-box, Surge, Surfboard, Loon, Quantumult X и Egern; списки узлов для V2Box, V2RayNG, Shadowrocket и других клиентов со ссылками
* Отдельный токен подписки для каждого пользователя и необязательный отдельный порт подписок

**Настройки Mihomo**
* Basics: режим маршрутизации, версия IP для прямых соединений, IPv6, параллельный TCP, статистика, журналы и базовая маршрутизация
* Исходящие (включая Snell, WireGuard и OpenVPN) и группы политик: форма, родной YAML и преобразование ссылок
* Правила маршрутизации, проверяемые сверху вниз, включая правила `AND`
* Исходящие Cloudflare WARP и домашние IP через VPNGate с выбором страны и провайдера

**Multi-control**
* P2P-сеть панелей без главного узла, с подписанными идентичностями
* Зашифрованная синхронизация входов между доверенными панелями
* Объединение подписок с нескольких панелей
* Клиентские устройства: [Clash Caesar](https://github.com/RomanovCaesar/clash-caesar) импортирует файл сети, один раз входит с учётной записью администратора панели и затем видит все панели и получает подписку любой панели или объединённую через любую доступную панель

## Скриншоты

<table>
  <tr><td width="50%"><img src="./media/screenshots/en/dashboard.png" alt="Обзор"><br><sub>Обзор</sub></td><td width="50%"><img src="./media/screenshots/en/client-edit.png" alt="Клиент: лимит, срок действия, сброс трафика и автопродление"><br><sub>Клиент: лимит, срок действия, сброс трафика и автопродление</sub></td></tr>
  <tr><td width="50%"><img src="./media/screenshots/en/outbounds.png" alt="Outbound и группы прокси"><br><sub>Outbound и группы прокси</sub></td><td width="50%"><img src="./media/screenshots/en/routing.png" alt="Правила маршрутизации"><br><sub>Правила маршрутизации</sub></td></tr>
  <tr><td width="50%"><img src="./media/screenshots/en/xray-import.png" alt="Импорт из Xray / 3x-ui"><br><sub>Импорт из Xray / 3x-ui</sub></td><td width="50%"><img src="./media/screenshots/en/theme-shadcn-dark.png" alt="Тема shadcn, тёмная"><br><sub>Тема shadcn, тёмная</sub></td></tr>
  <tr><td width="50%"><img src="./media/screenshots/en/theme-md3.png" alt="Тема Material Design 3"><br><sub>Тема Material Design 3</sub></td><td width="50%"><img src="./media/screenshots/en/theme-liquid.png" alt="Тема Liquid Glass"><br><sub>Тема Liquid Glass</sub></td></tr>
</table>

## Установка в Linux

Для Linux с systemd или OpenRC выполните ту же команду:

```bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then command -v apt-get >/dev/null || { echo "Install curl and CA certificates with your package manager" >&2; exit 1; }; "${admin[@]}" apt-get update; "${admin[@]}" apt-get install -y --no-install-recommends curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.0/install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f" --version v1.0.0'
```

Установщик выбирает свободный пятизначный порт панели и генерирует путь панели из 16 символов, имя пользователя из 14 символов и пароль из 16 символов. Адрес и учётные данные выводятся один раз в конце установки. Можно явно указать порт. Для привязки только к локальному интерфейсу дополнительно задайте `--listen-ip SERVER_LOCAL_IP`, заменив переменную реальным адресом интерфейса:

```bash
sudo bash /tmp/m-ui-fusion-install.sh --version v1.0.0 --no-ssl \
  --port 34567
```

m-ui устанавливается в `/usr/local/m-ui`, данные хранятся в `/usr/local/m-ui/data`. Установщик также скачивает ядро Mihomo для текущей архитектуры; уже установленное ядро сохраняется, если не указан `--update-mihomo`.

`m-ui update` обновляет m-ui с сохранением всех настроек. Перед обновлением создаётся снимок каталога данных в `data/backups/`; хранятся три последних снимка.

В релизах есть `m-ui-linux-<architecture>.tar.gz` для `386`, `amd64`, `arm64`, `armv5`, `armv6`, `armv7` и `s390x`, а также `m-ui-windows-amd64.zip`.

## Docker

Образ Docker собран для Linux amd64 и содержит m-ui и проверенное ядро Mihomo фиксированной версии. Compose использует сеть хоста, поэтому порты входов, добавленных в панели, работают без отдельного проброса портов.

```bash
git clone https://github.com/Xenofan-git/M-UI-Fusion.git
cd M-UI-Fusion
cp .env.example .env
docker compose up -d --build
docker compose logs m-ui
```

Если `MUI_PASSWORD` и `MUI_PATH` пусты, при первом запуске они генерируются, а адрес и учётные данные один раз выводятся в журнал. Каждый релиз также публикует `ghcr.io/xenofan-git/m-ui-fusion:<tag>` и `latest`; если образ вам доступен, вместо сборки можно выполнить `docker compose pull`. Данные хранятся в томах `m-ui-data` и `m-ui-core`; не запускайте `docker compose down -v`, если не хотите их удалить.

## TLS-сертификаты

При первой интерактивной установке можно выбрать сертификат Let's Encrypt для домена, краткосрочный сертификат Let's Encrypt для IPv4, существующую пару сертификат/ключ или пропустить TLS. После установки выполните:

```bash
m-ui ssl
```

В меню можно выпустить сертификаты для домена и IP, получить сертификат для домена и wildcard через Cloudflare DNS API, если порт 80 недоступен, а также продлить, отозвать, посмотреть и применить существующий сертификат. Если файл сертификата содержит только конечный сертификат, m-ui сам дополняет цепочку: клиенты вроде Mihomo Party и FlClash такие сертификаты отклоняют.

## Команды управления

После подключения к серверу по SSH вызовите меню управления с правами администратора:

```bash
sudo m-ui
```

Введите номер нужного пункта и нажмите Enter:

```text
1. Запустить
2. Остановить
3. Перезапустить
4. Состояние
5. Журналы
6. Настройки
7. Изменить настройки панели
8. Сбросить учётные данные
9. Сбросить путь панели
10. Включить автозапуск
11. Отключить автозапуск
12. Обновить
13. Удалить
14. TLS-сертификаты
15. Очистить журналы
0. Выход
```

```text
sudo m-ui             interactive menu
sudo m-ui start | stop | restart | status | logs
sudo m-ui settings | configure | set-port
sudo m-ui reset-credentials | reset-path
sudo m-ui update | update-menu | ssl
sudo m-ui enable | disable | clear-logs | uninstall
sudo m-ui --lang <code>    menu language, e.g. m-ui --lang ru
```

Меню поддерживает те же 11 языков, что и панель, и запоминает выбор. Установщик остаётся на английском.

## Документация

Wiki доступна на английском и упрощённом китайском:

* [Installation](https://github.com/RomanovCaesar/m-ui/wiki/Installation), [Panel Configuration](https://github.com/RomanovCaesar/m-ui/wiki/Configuration)
* [Migrating from 3x-ui](https://github.com/RomanovCaesar/m-ui/wiki/Migrating-from-3x-ui)
* [Inbounds and Clients](https://github.com/RomanovCaesar/m-ui/wiki/Inbounds), [Mihomo Settings](https://github.com/RomanovCaesar/m-ui/wiki/Mihomo-Settings)
* [Subscriptions](https://github.com/RomanovCaesar/m-ui/wiki/Subscriptions), [Subscription Templates](https://github.com/RomanovCaesar/m-ui/wiki/Subscription-Templates)
* [Multi-control](https://github.com/RomanovCaesar/m-ui/wiki/Multi-control), [Cloudflare WARP](https://github.com/RomanovCaesar/m-ui/wiki/Cloudflare-WARP), [VPNGate](https://github.com/RomanovCaesar/m-ui/wiki/VPNGate)
* [Maintenance](https://github.com/RomanovCaesar/m-ui/wiki/Maintenance), [API](https://github.com/RomanovCaesar/m-ui/wiki/API), [Common Questions](https://github.com/RomanovCaesar/m-ui/wiki/Common-questions-and-problems)

## Разработка

Запуск из исходников в Windows; панель открывается по адресу `http://127.0.0.1:2053`, учётная запись `admin` / `admin`:

```powershell
.\scripts\run.ps1
```

Сборка бинарных файлов для Windows и Linux amd64 или всех архивов релиза:

```powershell
.\scripts\build.ps1
.\scripts\build-release.ps1
```

Проверка: `go test ./...` и `go vet ./...`. Версия внедряется через `-X main.version=...` из `MUI_VERSION` или текущего тега Git. Структура исходников и процесс релиза описаны в [Development and Releases](https://github.com/RomanovCaesar/m-ui/wiki/Development), интерфейс — в [`LIQUID-GLASS.md`](LIQUID-GLASS.md).

## Благодарности

* [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo): прокси-ядро и модель конфигурации
* [MHSanaei/3x-ui](https://github.com/MHSanaei/3x-ui): плотность интерфейса и логика работы
* [Sub-Store](https://github.com/sub-store-org/Sub-Store): эталонное поведение форматов подписок для клиентов
* [liquid-glass-webgl](https://github.com/martin65536/liquid-glass-webgl): элементы управления Liquid Glass (Apache-2.0, см. [`NOTICE`](NOTICE))
* Иконки [Lucide](https://lucide.dev) и [Material Symbols](https://github.com/google/material-design-icons), шрифты [Geist](https://github.com/vercel/geist-font) и [Roboto](https://github.com/googlefonts/roboto-classic): темы shadcn и Material Design 3 (ISC, Apache-2.0 и OFL-1.1, см. [`NOTICE`](NOTICE))

## Лицензия

m-ui распространяется по лицензии [GNU General Public License version 3](LICENSE). Код преобразования ссылок Mihomo сохраняет указание на GPL-3.0 в [`internal/mihomoconvert/NOTICE.md`](internal/mihomoconvert/NOTICE.md).

Подробное описание редактора маршрутизации и выбора категорий: [docs/ROUTING-LISTS.ru.md](docs/ROUTING-LISTS.ru.md).

---

## English

> [!IMPORTANT]
> **This is the [Xenofan-git/M-UI-Fusion](https://github.com/Xenofan-git/M-UI-Fusion) variant of [RomanovCaesar/m-ui](https://github.com/RomanovCaesar/m-ui), based on upstream v0.3.3.**
> It adds **native Mihomo Sniffer** controls under **Mihomo Settings → Basics → Sniffer**, including HTTP, TLS, QUIC, DNS mapping, pure-IP parsing, and destination-override settings.
> These settings are saved in `state.json` and written directly to generated `config.yaml`; an external watchdog/patching service is **not** required. See [Sniffer documentation](docs/sniffer.md).
>
> **Install or update this fork:** See the [SSH install and upgrade guide (English)](docs/INSTALL.en.md) / [Russian](docs/INSTALL.ru.md), download a [verified release](https://github.com/Xenofan-git/M-UI-Fusion/releases), or build from source. The fork's installer now downloads **our release** and verifies SHA-256; back up the live binary and state before updating.

**Separate Balancers tab:** Outbounds shows proxy nodes only. **Balancers** is available only within **Mihomo Settings → Balancers**, with manual group creation and a subscription-based group wizard and automatic node reconciliation. [Balancer guide (Russian)](docs/BALANCERS.ru.md).

**Inbound VPN node URL subscriptions:** Inside **Mihomo Settings → Balancers**, the **Add balancer from subscription** wizard imports provider nodes into Outbounds, supports Base64/share-links and Mihomo YAML, manual sync, optional group linking and scheduled updates. [Documentation (Russian)](docs/OUTBOUND-SUBSCRIPTIONS.ru.md).

**Stable release v1.0.0:** adaptive Smart Health Monitor, Mihomo Watchdog, persistent health diagnostics, subscription recovery and refined routing/balancer management. See the [complete bilingual release notes](docs/releases/v1.0.0.md).

## Quick installation with one command (Linux)

Connect to your server over SSH and run one command:

```bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then command -v apt-get >/dev/null || { echo "Install curl and CA certificates with your package manager" >&2; exit 1; }; "${admin[@]}" apt-get update; "${admin[@]}" apt-get install -y --no-install-recommends curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.0/install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f" --version v1.0.0'
```

The installer automatically detects the architecture (AMD64, ARM64 and other supported architectures), verifies the M-UI Fusion binary's SHA-256, installs Mihomo and starts the panel. On a new installation it offers TLS setup and prints the panel URL, username and password. By default the panel listens on all interfaces: restrict access to a trusted network or firewall, and never expose an HTTP panel to the public internet. For protected SSH tunnel access, backups, upgrades and rollback, see the [full guide](docs/INSTALL.en.md).

When an existing installation is detected, the installer offers **1 — update while preserving settings; 2 — clean reinstall with a backup; 3 — remove binaries and service while retaining data; 0 — cancel.** For automation explicitly pass `--update`, `--reinstall`, or `--remove`. The installer verifies the HTTP/HTTPS login page and, with the default LAN binding, the assigned IPv4 address before reporting success.

On minimal Debian/Ubuntu, including LXC, the bootstrap installs curl and CA certificates if needed; the installer installs remaining missing dependencies. LXC requires a running systemd, an assigned IP and GitHub access. Ordinary SOCKS5/HTTP does not require privileged containers. Use a routed VPN such as Tailscale, or configured HTTPS and authorized firewall rules, for remote access. The installer never disables the firewall or opens public ports automatically.

## Build this fork

Use Go **1.26.10** or later with its required security fixes:

```bash
git clone https://github.com/Xenofan-git/M-UI-Fusion.git
cd M-UI-Fusion
# Go selects the target CPU architecture from the current machine.
# For cross-compilation, set GOARCH=arm64, GOARCH=amd64, etc.
GOOS=linux CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=v1.0.0" -o m-ui-linux-fusion .
```

GitHub Actions also runs tests and builds the ARM64 binary after each change to `main`. Production upgrade should only be performed after backing up `state.json`, `config.yaml`, and the currently installed binary and testing the new binary.

---

## M-UI Fusion features and documentation (based on m-ui)

# m-ui

[![Release](https://img.shields.io/github/v/release/Xenofan-git/M-UI-Fusion.svg)](https://github.com/Xenofan-git/M-UI-Fusion/releases)
[![Build](https://img.shields.io/github/actions/workflow/status/Xenofan-git/M-UI-Fusion/release.yml.svg)](https://github.com/Xenofan-git/M-UI-Fusion/actions)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Xenofan-git/M-UI-Fusion.svg)](https://github.com/Xenofan-git/M-UI-Fusion/blob/main/go.mod)
[![Downloads](https://img.shields.io/github/downloads/Xenofan-git/M-UI-Fusion/total.svg)](https://github.com/Xenofan-git/M-UI-Fusion/releases/latest)
[![License](https://img.shields.io/github/license/Xenofan-git/M-UI-Fusion.svg)](https://github.com/Xenofan-git/M-UI-Fusion/blob/main/LICENSE)

A server management panel powered by [Mihomo](https://github.com/MetaCubeX/mihomo). Its workflow follows 3x-ui, its interface comes in three themes (shadcn by default, Material Design 3 and Apple's Liquid Glass), and its configuration model is Mihomo's native YAML. The panel is available in 11 languages.

> [!IMPORTANT]
> Use this project only on servers and networks that you own or are authorized to administer. Follow local law, upstream provider terms, and the policies of the services you access.

For complete documentation, visit the [m-ui Wiki](https://github.com/RomanovCaesar/m-ui/wiki). The [original m-ui Telegram channel](https://t.me/MihomoUI) belongs to the upstream project; M-UI Fusion updates are published in this repository.

<p align="center">
  <img src="./media/screenshots/en/inbounds.png" alt="Inbounds and clients" width="900">
</p>

## Features

**Panel and Mihomo**
* Dashboard with system, traffic, connection, and Mihomo status; Mihomo starts automatically with the panel
* Native Mihomo YAML generation and validation, raw configuration preview and download
* Mihomo version switching from official MetaCubeX releases, and GeoIP / GeoSite / MetaDB updates
* Full backup and restore: settings, inbounds, Multi-control identity (opt-in), cross-panel cache, subscription templates, and Multi-control client devices
* **Migrate from 3x-ui in one click:** import `x-ui.db` (v2.9.3–v3.10.2) or an Xray `config.json`; inbounds, clients with their quotas, expiry and traffic, outbounds, balancers, and routing rules are added next to what the panel already has, and a downloadable conversion log lists anything Mihomo cannot do
* Interface in English, Simplified Chinese, Traditional Chinese, Japanese, Russian, Persian, Vietnamese, Spanish, Turkish, Ukrainian, and Brazilian Portuguese

**Inbounds and clients**
* `mixed`, `socks`, `http`, `shadowsocks`, `snell`, `vmess`, `vless`, `trojan`, `hysteria2`, `tuic`, `anytls`, `mieru`, `sudoku`, `shadowquic`, `trusttunnel`, and `hysteria2-realm` listeners
* TLS, Reality, ShadowTLS, RestTLS, TLSMirror, JLS, Trojan SS, XHTTP, mKCP, Mekya, and obfuscation settings
* Per-client credentials, traffic quotas, expiry, traffic reset schedules, auto-renewal on expiry, and online state; inbound-level limits too
* Share links, QR codes, inbound import from Mihomo listener YAML, and bulk traffic reset

**Subscriptions**
* Browser subscription page with usage, quota, expiry, nodes, and one-click import into Clash Caesar
* **Subscription templates:** every subscription is a complete client profile built from the built-in China / Russia / Iran template or your own Mihomo template
* Full profiles for Mihomo/Clash, Stash, sing-box, Surge, Surfboard, Loon, Quantumult X, and Egern; node lists for V2Box, V2RayNG, Shadowrocket, and other share-link clients
* Per-user subscription tokens and an optional dedicated subscription port

**Mihomo Settings**
* Basics: routing mode, direct IP version, IPv6, TCP concurrency, statistics, logs, and basic routing
* Outbounds (including Snell, WireGuard, and OpenVPN) and policy groups, with a form editor, native YAML, and share-link conversion
* Ordered routing rules, including `AND` rules
* Cloudflare WARP outbounds and VPNGate residential exits by country and ISP

**Multi-control**
* Peer-to-peer panel network with signed identities and no master node
* Encrypted inbound synchronization between trusted panels
* Cross-panel subscription aggregation
* Client devices: [Clash Caesar](https://github.com/RomanovCaesar/clash-caesar) imports the network file, signs in once with the panel admin account, and can then see every panel and pull any panel's or the merged subscription through whichever panel it can reach

## Screenshots

<table>
  <tr><td width="50%"><img src="./media/screenshots/en/dashboard.png" alt="Overview"><br><sub>Overview</sub></td><td width="50%"><img src="./media/screenshots/en/client-edit.png" alt="Client: quota, expiry, traffic reset and auto-renewal"><br><sub>Client: quota, expiry, traffic reset and auto-renewal</sub></td></tr>
  <tr><td width="50%"><img src="./media/screenshots/en/outbounds.png" alt="Outbounds and proxy groups"><br><sub>Outbounds and proxy groups</sub></td><td width="50%"><img src="./media/screenshots/en/routing.png" alt="Routing rules"><br><sub>Routing rules</sub></td></tr>
  <tr><td width="50%"><img src="./media/screenshots/en/xray-import.png" alt="Import from Xray / 3x-ui"><br><sub>Import from Xray / 3x-ui</sub></td><td width="50%"><img src="./media/screenshots/en/theme-shadcn-dark.png" alt="shadcn theme, dark"><br><sub>shadcn theme, dark</sub></td></tr>
  <tr><td width="50%"><img src="./media/screenshots/en/theme-md3.png" alt="Material Design 3 theme"><br><sub>Material Design 3 theme</sub></td><td width="50%"><img src="./media/screenshots/en/theme-liquid.png" alt="Liquid Glass theme"><br><sub>Liquid Glass theme</sub></td></tr>
</table>

## Linux installation

On Linux with systemd or OpenRC, run the same command:

```bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then command -v apt-get >/dev/null || { echo "Install curl and CA certificates with your package manager" >&2; exit 1; }; "${admin[@]}" apt-get update; "${admin[@]}" apt-get install -y --no-install-recommends curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.0/install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f" --version v1.0.0'
```

The installer picks an unused five-digit panel port and generates a 16-character panel path, a 14-character username, and a 16-character password. It prints the access URL and credentials once at the end. You can set a fixed port; optionally add `--listen-ip SERVER_LOCAL_IP` after replacing the placeholder with an address assigned to your server:

```bash
sudo bash /tmp/m-ui-fusion-install.sh --version v1.0.0 --no-ssl \
  --port 34567
```

m-ui is installed under `/usr/local/m-ui`, with its data in `/usr/local/m-ui/data`. The installer also downloads a Mihomo core for the current architecture; an existing core is kept unless you pass `--update-mihomo`.

`m-ui update` upgrades m-ui and keeps all settings. Before updating, it snapshots the data directory into `data/backups/` and keeps the newest 3 snapshots.

Releases contain `m-ui-linux-<architecture>.tar.gz` for `386`, `amd64`, `arm64`, `armv5`, `armv6`, `armv7`, and `s390x`, plus `m-ui-windows-amd64.zip`.

## Docker

The Docker image targets Linux amd64 and contains m-ui plus a pinned, checksum-verified Mihomo core. The Compose file uses host networking, so inbound ports added in the panel work without extra port mappings.

```bash
git clone https://github.com/Xenofan-git/M-UI-Fusion.git
cd M-UI-Fusion
cp .env.example .env
docker compose up -d --build
docker compose logs m-ui
```

If `MUI_PASSWORD` and `MUI_PATH` are empty, the first start generates them and prints the URL and credentials once in the log. Releases publish `ghcr.io/xenofan-git/m-ui-fusion:<tag>` and `latest`; use `docker compose pull` instead of building when the image is available to you. Data lives in the `m-ui-data` and `m-ui-core` volumes; do not run `docker compose down -v` unless you want to delete it.

## TLS certificates

The first interactive installation offers a Let's Encrypt domain certificate, a short-lived Let's Encrypt IPv4 certificate, an existing certificate pair, or skipping TLS. After installation, run:

```bash
m-ui ssl
```

The menu can issue domain and IP certificates, use the Cloudflare DNS API for domain and wildcard certificates when port 80 is unavailable, renew, revoke, list, and apply an existing certificate pair. m-ui completes certificate files that contain only the leaf certificate, because clients such as Mihomo Party and FlClash reject them.

## Management commands

After connecting to the server via SSH, open the management menu with administrator privileges:

```bash
sudo m-ui
```

Select one of the following numbers and press Enter:

```text
1. Start
2. Stop
3. Restart
4. Status
5. Logs
6. Settings
7. Configure panel
8. Reset credentials
9. Reset panel path
10. Enable autostart
11. Disable autostart
12. Update
13. Uninstall
14. TLS certificates
15. Clear logs
0. Exit
```

```text
sudo m-ui             interactive menu
sudo m-ui start | stop | restart | status | logs
sudo m-ui settings | configure | set-port
sudo m-ui reset-credentials | reset-path
sudo m-ui update | update-menu | ssl
sudo m-ui enable | disable | clear-logs | uninstall
sudo m-ui --lang <code>    menu language, e.g. m-ui --lang zh-cn
```

The menu speaks the same 11 languages as the panel and remembers your choice. The installer stays in English.

## Documentation

* [Installation](https://github.com/RomanovCaesar/m-ui/wiki/Installation) and [Panel Configuration](https://github.com/RomanovCaesar/m-ui/wiki/Configuration)
* [Migrating from 3x-ui](https://github.com/RomanovCaesar/m-ui/wiki/Migrating-from-3x-ui)
* [Inbounds and Clients](https://github.com/RomanovCaesar/m-ui/wiki/Inbounds) and [Mihomo Settings](https://github.com/RomanovCaesar/m-ui/wiki/Mihomo-Settings)
* [Subscriptions](https://github.com/RomanovCaesar/m-ui/wiki/Subscriptions) and [Subscription Templates](https://github.com/RomanovCaesar/m-ui/wiki/Subscription-Templates)
* [Multi-control](https://github.com/RomanovCaesar/m-ui/wiki/Multi-control), [Cloudflare WARP](https://github.com/RomanovCaesar/m-ui/wiki/Cloudflare-WARP), and [VPNGate](https://github.com/RomanovCaesar/m-ui/wiki/VPNGate)
* [Maintenance](https://github.com/RomanovCaesar/m-ui/wiki/Maintenance), [API](https://github.com/RomanovCaesar/m-ui/wiki/API), and [Common Questions](https://github.com/RomanovCaesar/m-ui/wiki/Common-questions-and-problems)

## Development

Run from source on Windows; the panel opens at `http://127.0.0.1:2053` with the account `admin` / `admin`:

```powershell
.\scripts\run.ps1
```

Build Windows and Linux amd64 binaries, or all release archives:

```powershell
.\scripts\build.ps1
.\scripts\build-release.ps1
```

Validate with `go test ./...` and `go vet ./...`. The version is injected with `-X main.version=...` from `MUI_VERSION` or the current Git tag. See [Development and Releases](https://github.com/RomanovCaesar/m-ui/wiki/Development) for the source layout and release flow, and [`LIQUID-GLASS.md`](LIQUID-GLASS.md) for the interface.

## Acknowledgements

* [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo): the proxy core and configuration model
* [MHSanaei/3x-ui](https://github.com/MHSanaei/3x-ui): interface density and workflow
* [Sub-Store](https://github.com/sub-store-org/Sub-Store): reference behavior for client subscription formats
* [liquid-glass-webgl](https://github.com/martin65536/liquid-glass-webgl): the Liquid Glass controls (Apache-2.0, see [`NOTICE`](NOTICE))
* [Lucide](https://lucide.dev) and [Material Symbols](https://github.com/google/material-design-icons) icons, [Geist](https://github.com/vercel/geist-font) and [Roboto](https://github.com/googlefonts/roboto-classic) fonts: the shadcn and Material Design 3 themes (ISC, Apache-2.0 and OFL-1.1, see [`NOTICE`](NOTICE))

## License

m-ui is licensed under the [GNU General Public License version 3](LICENSE). The Mihomo sharing-link conversion code keeps its GPL-3.0 attribution in [`internal/mihomoconvert/NOTICE.md`](internal/mihomoconvert/NOTICE.md).
