[English](/README.md) | [简体中文](/README.zh_CN.md) | [繁體中文](/README.zh_TW.md) | [日本語](/README.ja.md) | [Русский](/README.ru.md) | [فارسی](/README.fa.md) | [Tiếng Việt](/README.vi.md) | [Español](/README.es.md) | [Türkçe](/README.tr.md) | [Українська](/README.uk.md) | [Português (Brasil)](/README.pt_BR.md)

<p align="center">
  <img src="./media/m-ui_logo.png" alt="M-UI Fusion (original m-ui logo)" width="420">
</p>


# M-UI Fusion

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

## Docker

На Debian и Ubuntu поддерживаются AMD64 и ARM64. [Установка одной командой](README.md#docker-на-debianubuntu-amd64-и-arm64) загружает готовый образ `ghcr.io/xenofan-git/m-ui-fusion:v1.0.3` и устанавливает Docker Engine, только если он отсутствует. Docker Compose и локальная сборка не нужны.

Обновление, переустановка, резервные копии, восстановление и настройка доступа описаны в [русской Wiki](https://github.com/Xenofan-git/M-UI-Fusion/wiki/Docker-RU).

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
