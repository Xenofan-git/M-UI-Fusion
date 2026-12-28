# Настройки TProxy / TProxy Settings

## RU
Новая вкладка после настроек Mihomo. По умолчанию выключена. На нативном
Linux с root, `ip`, `nft`, `ss` и поддержкой nftables TProxy выберите
выделенный частный LAN/Wi-Fi интерфейс и его IPv4-подсеть. Интерфейсы
маршрута по умолчанию исключены в обычном режиме; одноинтерфейсная схема ниже требует явного разрешения. Tailscale и распространённые VPN-интерфейсы исключены.
Выберите всех клиентов либо конкретные MAC-адреса и нажмите «Включить /
применить». При первом включении Mihomo перезапускается. Существующие
правила и группы используются без изменений. Системный трафик хоста
не перехватывается; локальные и tailnet-адреса остаются отдельными.
Внешний TCP/UDP IPv4 перехватывается через loopback 17893. Внешний
IPv6 и непроксируемые протоколы выбранных клиентов блокируются, пока
действуют правила. Локальный DNS (включая DNS, выданный DHCP) сохраняется
неизменным, внешние IPv4 DNS-запросы перехватываются. Это не обещание
отсутствия DNS-утечек или полного IPv6-туннелирования, а также не гарантия
отсутствия короткого окна до восстановления правил при загрузке ОС. Правило policy routing ограничено входящим LAN-интерфейсом, sysctl и проверки обратного пути не изменяются. При смене интерфейса сначала отключите TProxy.
Динамический MAC надо обновлять в списке клиентов. Подтверждайте фактические
маршруты на своём устройстве.

При отключении удаляются только таблица `inet mui_fusion_tproxy_v1`, 
собственный маршрут и правило. Перед ручным откатом на версию без
поддержки TProxy отключите его через панель; если панель недоступна,
остановите службу и используйте: `/usr/local/m-ui/m-ui tproxy-stop --data-dir /usr/local/m-ui/data`.
Не очищайте системный ruleset. Настройки сохраняются при обычном
обновлении, при импорте backup активное состояние сбрасывается до
выключенного. Docker и другие платформы не поддерживаются.

## EN
TProxy Settings follows Mihomo Settings and is off by default. Select a
dedicated private LAN/Wi-Fi interface and IPv4 subnet on native root Linux
with nftables TProxy, ip, nft and ss. Uplinks and known VPN interfaces
are excluded. Choose all clients or specific MAC addresses. First enable
restarts Mihomo; existing routing and groups are reused.
The internal listener is loopback-only (17893). Selected clients'
external TCP/UDP IPv4 flows are intercepted; local addresses and
Tailscale are excluded. External IPv6 and other non-proxied external
traffic are blocked while rules are installed. Local DHCP-provided DNS
is unchanged; external IPv4 DNS queries are intercepted. This is not a
DNS-leak guarantee or IPv6 tunneling, nor a guarantee of no brief window
before rule restoration during system startup. Policy routing is limited to the ingress LAN interface; reverse-path checks and sysctls are unchanged. Disable TProxy before switching interfaces. Randomized MAC addresses
must be refreshed. Verify real client connectivity.

Disable removes only the owned nftables table and exact policy entries.
Disable before an older binary rollback; if necessary stop the panel and
run `/usr/local/m-ui/m-ui tproxy-stop --data-dir /usr/local/m-ui/data`.
Imported backups restore the selection disabled. Docker and non-Linux
platforms are not supported.


## Один кабель LAN/WAN / Single-cable LAN/WAN

Используйте только в доверенной локальной сети, когда модем и клиенты
подключены к одному физическому интерфейсу, но DHCP раздаёт клиентам IP
устройства M-UI как шлюз. Включите явную опцию «Один кабель LAN/WAN»,
выберите частный IPv4-интерфейс и его шлюз модема. До применения отключите
ICMP redirects: `net.ipv4.conf.all.send_redirects=0` и
`net.ipv4.conf.<interface>.send_redirects=0`, включая постоянную настройку
при загрузке. M-UI не меняет DHCP, sysctl и системный маршрут модема.
IPv4-клиенты перехватываются только в выбранной подсети; шлюз модема и
локальные адреса обходятся. Не допускайте прямой IPv6-маршрут через RA
модема, если весь клиентский интернет должен идти через VPN. Трафик,
который клиент отправляет напрямую модему, M-UI не видит.
«Выход TProxy» назначает выбранный существующий VPN/балансировщик только
прозрачному входу; «Общие правила» сохраняют прежнюю маршрутизацию.
При двух WAN создайте отдельные VPN-группы и две fallback-группы с
разным порядком приоритета. Привязка самих выходов к WAN настраивается
отдельно; TProxy не заменяет управление шлюзами и DHCP.

Use only on a trusted LAN where clients and the modem share one physical
interface and DHCP advertises the M-UI host as clients' gateway. Explicitly
enable Single-cable LAN/WAN and select the private IPv4 network and modem
gateway. Disable ICMP redirects persistently for both `all` and the chosen
interface before activation. M-UI does not modify DHCP, sysctls or the modem's
route. Only the configured IPv4 client subnet is intercepted; local destinations
and the modem gateway source are excluded. Disable direct IPv6 router
advertisements if all client traffic must use VPN. Traffic sent directly by
clients to the modem never reaches M-UI. TProxy outbound selects an existing
VPN/group solely for the transparent listener; Global rules preserves legacy
routing. Configure WAN bindings and prioritized fallback groups separately.


### Режимы WAN по интерфейсам / WAN interface modes

Для одноинтерфейсной схемы можно явно назначить существующие выходы каждому
физическому интерфейсу через `/api/tproxy` (авторизованный JSON POST). В
поле `wanOptions` задаются пары `{interface, mode, outbound}`, где
`mode` — `manual` или `auto-primary`. Например:

```json
[
  {"interface":"eth0","mode":"manual","outbound":"VPN eth0"},
  {"interface":"eth1","mode":"manual","outbound":"VPN eth1"},
  {"interface":"eth0","mode":"auto-primary","outbound":"Auto eth0"},
  {"interface":"eth1","mode":"auto-primary","outbound":"Auto eth1"}
]
```

Сначала создайте VPN-выходы или группы, закреплённые за нужными каналами,
и fallback-группы с ручным выходом соответствующего интерфейса первым.
Каждый автоматический fallback должен содержать не менее двух настроенных
ручных выходов. Сопоставление не меняет системную маршрутизацию модемов;
оно позволяет выбрать режим только для клиентов TProxy. При заполненном
сопоставлении в списке панели отображаются исключительно варианты WAN
по интерфейсам, без отдельных серверов подписки. Старый клиент API,
не передающий `wanOptions`, сохраняет уже настроенное сопоставление;
для его удаления передайте пустой массив и выберите допустимый выход.
В старой одноинтерфейсной конфигурации без сопоставления сохраняется
ранее выбранный выход; список узлов не показывается.

In a single-cable setup, provide explicit interface/mode/outbound associations
through the authenticated JSON POST `/api/tproxy`. Each manual option refers
to an existing non-direct VPN/group; each auto-primary option refers to a
fallback group whose first member is that interface's manual option and
whose remaining members are other configured manual options. The WAN
association only selects the dedicated TProxy listener's outbound; configure
the actual interface bindings separately. Once provisioned, the UI shows only
interface modes, never individual subscription servers. Older API clients
that omit `wanOptions` retain the saved mapping; an explicit empty array
clears it. A legacy one-arm configuration without a mapping keeps its saved
outbound and shows a setup hint rather than the subscription's node list.

### Индивидуальные маршруты / Individual client routes

В разделе «Все клиенты» откройте «Индивидуальный маршрут». Добавьте MAC
(можно выбрать обнаруженное устройство или ввести адрес вручную), название
и исходящий маршрут. В списке сначала общий режим/текущий интерфейс, затем
балансировщики, затем отдельные исходящие. Сохраните настройки TProxy.
Назначение текущего интерфейса оставляет общие правила; явное подключение
переопределяет общие правила на локальном WAN. В делегированном WAN
(например, отдельный SOCKS5 другого прокси) применяются правила делегата;
чтобы разрешить локальные индивидуальные маршруты для ручного WAN,
используйте localClientRoutes: true. Автоматический режим возвращает
исключения при возврате на локальный канал. IP клиента может изменяться,
но MAC должен быть видим на входящем Ethernet-сегменте. Маршрутизатор с NAT
скрывает MAC клиентов; случайные MAC необходимо обновлять вручную.

При двух каналах задайте автогруппы типа fallback с ручными выходами
в порядке предпочтения и interval/timeout/url в настройках балансировщика.
Проверки WAN выполняет Mihomo независимо от Smart Health Monitor; M-UI
сверяет фактический выбор каждую секунду. Для категорий, требующих выбора
между локальными правилами и делегированным прокси, в каждом ручном
WAN задайте ruleTargets, например {"DIRECT":"DIRECT","RUSSIA":"Russia"}
для локального и {"DIRECT":"VPN eth1","RUSSIA":"VPN eth1"} для делегированного.
Для каждого автоматического варианта задайте ruleTargets, ссылающиеся на
существующие группы select, участники которых совпадают с ручными
целями в порядке приоритета этого WAN. См. тесты tproxy Linux и браузерные
сценарии. Не используйте фиктивные или циклические ссылки.

Under All clients, open Individual route. Add a visible or manually
entered MAC, friendly name and outbound target. The order is current
interface/global rules, balancers, then standalone outbounds. Save TProxy
settings. Choosing the current interface retains global rules; an explicit
target overrides those rules on a local-policy WAN. A delegated WAN
(for example a separate proxy's SOCKS5) follows its own routing rules;
use localClientRoutes: true on a manual WAN to permit local client overrides.
On failback to the local WAN, automatic mode restores those overrides.
The client IP may change, but its MAC must be visible on the incoming
Ethernet segment. NAT hides client MACs; update randomized MACs manually.

Configure fallback groups with manual exits in priority order and their
interval/timeout/url. Mihomo checks WAN reachability separately from Smart
Health Monitor; M-UI reconciles the actual choice every second. For categories
that need either local or delegated policy, each manual WAN can specify
ruleTargets, e.g. {"DIRECT":"DIRECT","RUSSIA":"Russia"} for local routing
and {"DIRECT":"VPN eth1","RUSSIA":"VPN eth1"} for delegated routing.
Each automatic WAN's ruleTargets must reference existing select groups
whose members match those manual rule targets in the WAN's priority order.
See the isolated Linux and browser acceptance fixtures. Do not use
invented or circular references.

### Current outgoing interface / Текущий исходящий интерфейс

The read-only indicator below the WAN strategy shows the applied manual WAN or the live selection of the automatic WAN group (refreshes every five seconds while the TProxy tab is visible). It does not change the configured priority or guarantee Internet reachability.

Строка под стратегией WAN показывает применённый ручной интерфейс или фактический выбор автоматической группы (обновление каждые пять секунд на открытой вкладке TProxy). Она не изменяет приоритет и не является проверкой доступности интернета.
