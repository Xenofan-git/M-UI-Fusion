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

**Стабильный релиз v1.0.3:** одноинтерфейсный LAN/WAN TProxy, выбор основного и резервного WAN с автоматическим возвратом, индивидуальные маршруты клиентов по MAC с названиями и стилизованный список выбора исходящих. [Что нового](docs/releases/v1.0.3.md). Все возможности v1.0.2, включая отдельные интервалы SOCKS5 (5–3600 с), сохраняются.

## Быстрая установка одной командой (Linux)

Подключитесь к своему серверу по SSH и выполните одну команду:

```bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then command -v apt-get >/dev/null || { echo "Install curl and CA certificates with your package manager" >&2; exit 1; }; "${admin[@]}" apt-get update; "${admin[@]}" apt-get install -y --no-install-recommends curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f" --version v1.0.3'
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

Полная документация нашего проекта находится в [M-UI Fusion Wiki](https://github.com/Xenofan-git/M-UI-Fusion/wiki) на русском и английском языках. Начните с [пошаговой первой настройки](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Quick-Start-RU). Канал [MihomoUI в Telegram](https://t.me/MihomoUI) относится к оригинальному проекту; новости M-UI Fusion публикуются в нашем GitHub.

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
* **Настройки TProxy** (нативный Linux, выключены по умолчанию): прозрачная маршрутизация внешнего IPv4 TCP/UDP для выбранного LAN/Wi-Fi-интерфейса и клиентов, без дополнительного ядра. Однокабельная схема, режимы WAN и индивидуальные маршруты по MAC поддерживаются при явной настройке. [Руководство](docs/TPROXY.md).
* **Smart Health Monitor:** независимые интервалы для выбранных SOCKS5; остальные исходящие проверяются по общему расписанию. [Настройка](docs/SOCKS5-PRIORITY.md).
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

### Требования и поддерживаемые системы

- Linux с работающим systemd или OpenRC, доступом к GitHub и репозиториям пакетов; запуск от root либо через sudo.
- Debian/Ubuntu, VPS, обычные ПК и ARM-платы, виртуальные машины, непривилегированные LXC-контейнеры Proxmox.
- Полный цикл проверен на Debian и Ubuntu (AMD64/ARM64), в том числе в Proxmox VE 9.3.1 ARM64. Для обычных HTTP/SOCKS5/Mixed-входов не нужен привилегированный контейнер, nesting или TUN; для TUN и прозрачной маршрутизации могут понадобиться дополнительные разрешения.
- Релизные архивы Linux: amd64, arm64, 386, armv5, armv6, armv7, s390x. Отдельно доступен Windows AMD64 ZIP (Linux-установщик для Windows не предназначен).

### Установка пошагово

1. Подключитесь по SSH к целевому серверу или откройте консоль своего LXC. Запустите команду быстрой установки выше. На минимальном Debian/Ubuntu она установит отсутствующие curl и CA-сертификаты, затем установщик сам установит остальные необходимые зависимости.
2. Установщик определит архитектуру, проверит систему инициализации, свободное место и наличие существующей установки. Скачает релизный архив, сверит SHA256SUMS, установит M-UI Fusion и Mihomo.
3. При чистой установке автоматически выбирается свободный пятизначный порт, создаются случайные путь панели (16 символов), логин (14 символов) и пароль (16 символов).
4. Выберите вариант TLS: сертификат Let's Encrypt для домена, краткосрочный сертификат для IP, собственные сертификат и ключ или пропуск (4, по умолчанию). Для публичного HTTPS заранее настройте DNS/маршрутизацию и разрешите необходимые порты. Не открывайте HTTP-панель в интернет.
5. Установщик создаст системную службу, включит автозапуск, проверит ответ страницы авторизации и, при стандартной привязке, назначенный IPv4-адрес. Успех сообщается только после проверки готовности панели.
6. Сохраните итоговый блок: версия панели и ядра, архитектура, среда, состояние службы, IP, порт, URL с полным путём, логин, пароль новой установки, состояние TLS и результаты проверок. Используйте именно выданный URL; пароль не публикуйте.

### Установка с собственными параметрами

Если нужно указать порт или режим доступа, скачайте установщик отдельным файлом в защищённый временный каталог. Команды ниже выполняются в Bash на целевом Linux; от root уберите sudo. Для минимальной системы без curl используйте быструю команду выше или предварительно установите curl и ca-certificates через пакетный менеджер.

~~~bash
workdir=$(mktemp -d)
curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 \
  https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/install.sh \
  -o "$workdir/install.sh" &&
bash -n "$workdir/install.sh" &&
sudo bash "$workdir/install.sh" --version v1.0.3 --port 34567 --access lan --no-ssl
~~~

Порт 34567 — пример. Параметр --access lan привязывает панель к 0.0.0.0 (по умолчанию при новой установке), --access local — к 127.0.0.1. Можно явно указать --listen-ip с назначенным IP. --no-ssl пропускает настройку TLS; для публичного доступа используйте HTTPS. Для доступа через Tailscale или другую VPN необходим действующий маршрут до панели. При привязке к loopback используйте SSH-туннель. Установщик не отключает firewall и не создаёт маршруты VPN.

### Обновление, переустановка и деинсталляция

Повторный запуск команды быстрой установки обнаруживает существующую панель, даже если остались только её данные, и показывает меню:

| Пункт | Действие | Что происходит |
|---|---|---|
| 1 | Обновить | Замена панели с сохранением данных, авторизации, адреса и настроек; существующее ядро Mihomo сохраняется по умолчанию. |
| 2 | Переустановить | Новая конфигурация и учётные данные, прежний каталог данных сохраняется отдельно в data.before-reinstall.*. |
| 3 | Удалить | Останавливает и отключает службу, удаляет её файл, бинарники M-UI и комплектного Mihomo, менеджер и его ссылку. Данные и резервные копии остаются. |
| 0 / Enter | Отмена | Ничего не меняет. |

Для неинтерактивного запуска используйте один явный параметр действия. После скачивания скрипта в предыдущем разделе можно выполнить одну из команд (не все подряд):

~~~bash
sudo bash "$workdir/install.sh" --version v1.0.3 --update
sudo bash "$workdir/install.sh" --version v1.0.3 --reinstall
sudo bash "$workdir/install.sh" --version v1.0.3 --remove
~~~

При обновлении установщик сохраняет настройки, создаёт проверенный снимок конфигурации в /usr/local/m-ui/data/backups/ (по умолчанию три последних), проверяет готовность панели и выполняет откат при обнаруженной ошибке. Рекомендуется заранее экспортировать резервную копию панели и сохранить внешние TLS-ключи отдельно. Не используйте --no-backup без необходимости.

**Обновление через интерфейс:** нажмите «Обновить панель». Новая сборка определяется по SHA-256, даже если номер релиза не изменился. Если сборка уже актуальна, повторная установка не требуется. Для старых сборок без этого механизма выполните однократное обновление официальным установщиком из файлов релиза. Скачивайте install.sh из файлов выбранного релиза. Перед откатом на версию без TProxy отключите TProxy.

**Удаление с сохранением данных:** рекомендуемый способ — пункт 3 установщика или --remove. Каталог /usr/local/m-ui/data не удаляется. Чтобы вернуть панель с прежними настройками, повторно скачайте официальный установщик и выполните --update. Другие службы, системные зависимости, VPN и внешние сертификаты не удаляются.

**Полная деинсталляция с удалением данных:** пока установлен менеджер, выполните sudo m-ui uninstall (или пункт 13 меню sudo m-ui). Подтвердите удаление, затем отдельно подтвердите удаление данных только если они больше не нужны. Ответ N на второй запрос сохраняет данные. Удаление данных необратимо без отдельной резервной копии. Этот пункт относится к стандартной установке /usr/local/m-ui, а не Docker. Для удаления с сохранением конфигурации предпочтителен проверяющий результат --remove.

### Проверка и управление

~~~bash
sudo m-ui
sudo m-ui status
sudo m-ui logs
sudo /usr/local/m-ui/m-ui version
sudo systemctl is-active m-ui
sudo systemctl is-enabled m-ui
~~~

Последние две команды — для systemd; для OpenRC используйте rc-service m-ui status и rc-update show. После удаления служба должна быть неактивна, а бинарники отсутствовать. При сохранении данных проверьте наличие /usr/local/m-ui/data/state.json. После установки откройте выданный URL с другого устройства разрешённой сети и проверьте авторизацию. Локальная проверка не гарантирует доступ через внешний firewall, NAT или DNS.

Подробные инструкции: [установка, обновление и восстановление](docs/INSTALL.ru.md) · [релиз v1.0.3](https://github.com/Xenofan-git/M-UI-Fusion/releases/tag/v1.0.3) · [контрольные суммы архивов](https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/SHA256SUMS) · [контрольные суммы бинарников Linux](https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/BINARY-SHA256SUMS).

## Docker на Debian/Ubuntu (AMD64 и ARM64)

Установщик Docker — отдельный от нативного Linux/LXC. Он загружает готовый образ `ghcr.io/xenofan-git/m-ui-fusion:v1.0.3`, сам подбирает архитектуру и устанавливает отсутствующие зависимости, включая Docker Engine. Compose не нужен. Работающий Docker не обновляется и не перезапускается.

~~~bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then . /etc/os-release; case "$ID" in debian|ubuntu) ;; *) echo "Install curl and CA certificates with your package manager" >&2; exit 1;; esac; "${admin[@]}" apt-get -o Acquire::Retries=3 -o DPkg::Lock::Timeout=120 update; "${admin[@]}" apt-get -o DPkg::Lock::Timeout=120 install -y --no-install-recommends --no-upgrade --no-remove curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/docker-install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f"'
~~~

Команда относится к Docker-пакету стабильного [релиза v1.0.3](https://github.com/Xenofan-git/M-UI-Fusion/releases/tag/v1.0.3). Если файл `docker-install.sh` ещё не появился в релизе, дождитесь публикации. После установки откройте полный URL из итогового блока и сохраните выданные учётные данные. При повторном запуске выберите обновление, чистую переустановку с резервной копией, удаление с сохранением данных или отмену.

[Управление, резервные копии, восстановление и доступ](docs/DOCKER.md#русский) · [Docker в Wiki](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Docker-RU).

## TLS-сертификаты

При первой интерактивной установке можно выбрать сертификат Let's Encrypt для домена, краткосрочный сертификат Let's Encrypt для IPv4, существующую пару сертификат/ключ или пропустить TLS. После установки выполните:

```bash
sudo m-ui ssl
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

**Docker:** [Установка и обслуживание в Wiki](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Docker-RU).

**[Наша Wiki M-UI Fusion](https://github.com/Xenofan-git/M-UI-Fusion/wiki) · [Первая настройка с нуля](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Quick-Start-RU) · [Подписки на узлы](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Subscriptions-RU) · [Балансировщики](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Balancers-RU) · [Smart Health](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Smart-Health-RU) · [Watchdog](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Watchdog-RU)**

Wiki доступна на английском и упрощённом китайском:

* [Installation](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Installation-RU), [Panel Configuration](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Panel-Settings-RU)
* [Migrating from 3x-ui](https://github.com/RomanovCaesar/m-ui/wiki/Migrating-from-3x-ui) — справка оригинального проекта для унаследованных функций
* [Inbounds and Clients](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Connections-RU), [Mihomo Settings](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Routing-RU)
* [Subscriptions](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Client-Subscriptions-RU), [Subscription Templates](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Client-Subscriptions-RU)
* [Multi-control](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Client-Subscriptions-RU), [Cloudflare WARP](https://github.com/RomanovCaesar/m-ui/wiki/Cloudflare-WARP), [VPNGate](https://github.com/RomanovCaesar/m-ui/wiki/VPNGate) — справка оригинального проекта для унаследованных функций
* [Maintenance](https://github.com/Xenofan-git/M-UI-Fusion/wiki/SSH-Management-RU), [API](https://github.com/RomanovCaesar/m-ui/wiki/API), [Common Questions](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Troubleshooting-RU) — справка оригинального проекта для унаследованных функций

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

**Stable v1.0.3:** single-cable LAN/WAN TProxy, primary/backup WAN selection with automatic recovery, named per-client MAC routes and a themed outbound picker. [What’s new](docs/releases/v1.0.3.md). All v1.0.2 features, including per-SOCKS5 health intervals (5–3600 s), remain available.

## Quick installation with one command (Linux)

Connect to your server over SSH and run one command:

```bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then command -v apt-get >/dev/null || { echo "Install curl and CA certificates with your package manager" >&2; exit 1; }; "${admin[@]}" apt-get update; "${admin[@]}" apt-get install -y --no-install-recommends curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f" --version v1.0.3'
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
GOOS=linux CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=v1.0.3" -o m-ui-linux-fusion .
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

For complete documentation, visit our [M-UI Fusion Wiki](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Home-EN) in Russian and English. Start with the [first setup guide](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Quick-Start-EN). The [original m-ui Telegram channel](https://t.me/MihomoUI) belongs to the upstream project; M-UI Fusion updates are published in this repository.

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

### Requirements and supported systems

- Linux with running systemd or OpenRC, package repositories and GitHub access, and root or authorized sudo access.
- Debian/Ubuntu, VPS, PCs and ARM boards, VMs, and unprivileged Proxmox LXC containers.
- Lifecycle tested on Debian and Ubuntu AMD64/ARM64, including Proxmox VE 9.3.1 ARM64. Ordinary HTTP/SOCKS5/Mixed listeners do not require privileged containers, nesting or TUN; transparent routing and TUN may require additional permissions.
- Linux release archives: amd64, arm64, 386, armv5, armv6, armv7, s390x. A separate Windows AMD64 ZIP is available (the Linux installer is not for Windows).

### Step-by-step installation

1. Connect via SSH or open the target LXC console. Run the quick-install command above. On minimal Debian/Ubuntu it installs curl and CA certificates if needed; the installer handles remaining missing dependencies.
2. The installer detects architecture, checks the init system, disk headroom and existing installation, downloads the release archive, verifies SHA256SUMS, and installs M-UI Fusion and Mihomo.
3. A fresh installation generates an unused five-digit port, a random 16-character panel path, 14-character username and 16-character password.
4. Choose TLS: Let's Encrypt domain certificate, short-lived IP certificate, existing certificate/key, or skip (option 4, default). Public HTTPS needs suitable DNS, routing and permitted ports. Never expose the HTTP panel publicly.
5. The installer registers the service, enables autostart, and checks the login page and, with the default binding, its assigned IPv4 address. It reports success only after readiness checks.
6. Save the final summary: panel/core version, architecture, environment, service state, IP, port, full access URL, username, new-install password, TLS and check results. Use the complete URL and keep credentials private.

### Installation with custom options

Download the official release installer into a private temporary directory when using a fixed port or access mode. Run these Bash commands on the target Linux host; omit sudo when already root. On a minimal system without curl, use the quick command above or install curl and ca-certificates first.

~~~bash
workdir=$(mktemp -d)
curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 \
  https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/install.sh \
  -o "$workdir/install.sh" &&
bash -n "$workdir/install.sh" &&
sudo bash "$workdir/install.sh" --version v1.0.3 --port 34567 --access lan --no-ssl
~~~

Port 34567 is an example. --access lan binds to 0.0.0.0 (the fresh-install default); --access local binds to 127.0.0.1. --listen-ip selects an assigned address. --no-ssl skips TLS setup; use HTTPS for public access. Tailscale or other VPN access requires a valid route to the panel. Use SSH forwarding for loopback. The installer does not disable firewalls or create VPN routes.

### Update, reinstall and uninstall

Re-running the quick-install command detects an existing installation, including retained data, and opens this menu:

| Option | Action | Result |
|---|---|---|
| 1 | Update | Replaces the panel while retaining data, credentials, address and settings; the existing Mihomo core is kept by default. |
| 2 | Clean reinstall | Creates new settings and credentials; the previous data directory is retained under data.before-reinstall.*. |
| 3 | Remove | Stops and disables the service, removes its unit, panel and bundled Mihomo binaries, manager and link; retains data and backups. |
| 0 / Enter | Cancel | No changes. |

For noninteractive operation pass one explicit action. After downloading the script above, run **one** of these commands, not all in sequence:

~~~bash
sudo bash "$workdir/install.sh" --version v1.0.3 --update
sudo bash "$workdir/install.sh" --version v1.0.3 --reinstall
sudo bash "$workdir/install.sh" --version v1.0.3 --remove
~~~

Updates preserve settings, create a verified configuration snapshot in /usr/local/m-ui/data/backups/ (three retained by default), verify readiness and roll back on detected failure. Export a separate backup and save external TLS keys before updating. Avoid --no-backup unless necessary.

**Web update:** click Update panel. The new updater compares SHA-256 even when the release number stays the same. An identical build is not offered again. Older builds need one update using the official release installer. Do not fetch an installer from an older source snapshot of the v1.0.3 tag: published release assets may be newer.

**Uninstall while retaining data:** option 3 or --remove is recommended. /usr/local/m-ui/data remains. To restore the panel with previous settings, download the official installer again and use --update. Other services, system packages, VPNs and external certificates are not removed.

**Full uninstall including data:** while the manager remains installed, use sudo m-ui uninstall (or option 13 in sudo m-ui). Confirm removal, then separately confirm deleting the data only if it is no longer needed. Answer N to retain it. Deleting data is irreversible without a separate backup. This applies to the standard /usr/local/m-ui installation, not Docker. Prefer the verified --remove path when retaining data.

### Verification and management

~~~bash
sudo m-ui
sudo m-ui status
sudo m-ui logs
sudo /usr/local/m-ui/m-ui version
sudo systemctl is-active m-ui
sudo systemctl is-enabled m-ui
~~~

The last two commands are for systemd; on OpenRC use rc-service m-ui status and rc-update show. After removal the service must be inactive and binaries absent. When retaining data, verify /usr/local/m-ui/data/state.json remains. After installation, open the reported URL from another authorized device and check authentication. Local readiness does not guarantee external firewall, NAT or DNS reachability.

[Full installation and recovery guide](docs/INSTALL.en.md) · [Release v1.0.3](https://github.com/Xenofan-git/M-UI-Fusion/releases/tag/v1.0.3) · [Archive checksums](https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/SHA256SUMS) · [Linux binary checksums](https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/BINARY-SHA256SUMS).

## Docker on Debian/Ubuntu (AMD64 and ARM64)

Use a separate installer for Docker, not the native Linux/LXC installer. It pulls `ghcr.io/xenofan-git/m-ui-fusion:v1.0.3` for the host architecture and installs missing dependencies, including Docker Engine. Compose is not required. A working Docker installation is not upgraded or restarted.

~~~bash
bash -c 'set -eu; export PATH="$PATH:/usr/sbin:/sbin"; admin=(); if ((EUID != 0)); then command -v sudo >/dev/null || { echo "Run as root or use an authorized sudo account" >&2; exit 1; }; admin=(sudo); fi; if ! command -v curl >/dev/null || { [ ! -s /etc/ssl/certs/ca-certificates.crt ] && [ ! -s /etc/pki/tls/certs/ca-bundle.crt ] && [ ! -s /etc/ssl/cert.pem ]; }; then . /etc/os-release; case "$ID" in debian|ubuntu) ;; *) echo "Install curl and CA certificates with your package manager" >&2; exit 1;; esac; "${admin[@]}" apt-get -o Acquire::Retries=3 -o DPkg::Lock::Timeout=120 update; "${admin[@]}" apt-get -o DPkg::Lock::Timeout=120 install -y --no-install-recommends --no-upgrade --no-remove curl ca-certificates; fi; f=$(mktemp); trap "rm -f -- $(printf %q "$f")" EXIT; curl -fsSL --proto "=https" --proto-redir "=https" --retry 3 https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/docker-install.sh -o "$f"; bash -n "$f"; "${admin[@]}" bash "$f"'
~~~

This command uses the Docker asset from [release v1.0.3](https://github.com/Xenofan-git/M-UI-Fusion/releases/tag/v1.0.3). If `docker-install.sh` is not listed there yet, wait for publication. Open the full URL from the installer summary and keep the new credentials private. Rerun the command to update, reinstall with a backup, remove while retaining data, or cancel.

[Management, backups, recovery and access](docs/DOCKER.md#english) · [Docker Wiki](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Docker-EN).

## TLS certificates

The first interactive installation offers a Let's Encrypt domain certificate, a short-lived Let's Encrypt IPv4 certificate, an existing certificate pair, or skipping TLS. After installation, run:

```bash
sudo m-ui ssl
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

**Docker:** [Installation and maintenance in the Wiki](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Docker-EN).

**[Our M-UI Fusion Wiki](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Home-EN) · [First setup](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Quick-Start-EN) · [Outbound subscriptions](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Subscriptions-EN) · [Balancers](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Balancers-EN) · [Smart Health](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Smart-Health-EN) · [Watchdog](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Watchdog-EN)**

* [Installation](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Installation-EN) and [Panel Configuration](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Panel-Settings-EN)
* [Migrating from 3x-ui](https://github.com/RomanovCaesar/m-ui/wiki/Migrating-from-3x-ui) — upstream reference for inherited features
* [Inbounds and Clients](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Connections-EN) and [Mihomo Settings](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Routing-EN)
* [Subscriptions](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Client-Subscriptions-EN) and [Subscription Templates](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Client-Subscriptions-EN)
* [Multi-control](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Client-Subscriptions-EN), [Cloudflare WARP](https://github.com/RomanovCaesar/m-ui/wiki/Cloudflare-WARP), and [VPNGate](https://github.com/RomanovCaesar/m-ui/wiki/VPNGate) — upstream reference for inherited features
* [Maintenance](https://github.com/Xenofan-git/M-UI-Fusion/wiki/SSH-Management-EN), [API](https://github.com/RomanovCaesar/m-ui/wiki/API), and [Common Questions](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Troubleshooting-EN) — upstream reference for inherited features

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
