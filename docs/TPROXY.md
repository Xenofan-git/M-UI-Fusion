# Настройки TProxy / TProxy Settings

## RU
Новая вкладка после настроек Mihomo. По умолчанию выключена. На нативном
Linux с root, `ip`, `nft`, `ss` и поддержкой nftables TProxy выберите
выделенный частный LAN/Wi-Fi интерфейс и его IPv4-подсеть. Интерфейсы
маршрута по умолчанию, Tailscale и распространённые VPN-интерфейсы исключены.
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
