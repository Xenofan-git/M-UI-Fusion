# Индивидуальные интервалы SOCKS5 / Individual SOCKS5 intervals

## Русский

1. Добавьте SOCKS5 в **Исходящие**; укажите корректный сервер и порт, при необходимости авторизацию и UDP.
2. В **Настройки Mihomo → Smart Health Monitor** включите сам монитор.
3. Раскройте «Приоритет проверки SOCKS5» и включите его переключатель.
4. Нажмите «Добавить SOCKS5», выберите существующий тег и интервал в секундах (5–3600, например 15). Добавляйте только нужные исходящие, затем нажмите «Сохранить настройки монитора».
5. Смотрите доступность, время последней и следующей проверки. Удалите строку, чтобы вернуться к общему расписанию; выключение приоритета не удаляет сохранённые значения.

Дубли запрещены: если все SOCKS5 уже выбраны, кнопка добавления неактивна. Остальные исходящие, включая SOCKS5 без индивидуального интервала, работают по общему адаптивному графику (по умолчанию 180/60/10 с). Индивидуальные проверки выполняются независимо, не перезапуская Mihomo; фактическое время зависит от длительности запроса и ограниченного параллелизма. Контроль доступности использует реальный запрос через прокси, не ICMP и не отдельную UDP-пробу. Для fallback расставьте участников по приоритету; первая строка «Основной» — предпочтительный, «Текущий исходящий» — фактический выбор ядра. Группу нужно назначить правилом маршрутизации.

## English

1. Add a SOCKS5 under **Outbounds**, including the correct server, port, authentication and UDP option as applicable.
2. Enable Smart Health Monitor under **Mihomo Settings**.
3. Expand **SOCKS5 check priority** and enable its switch.
4. Click Add SOCKS5, select an existing tag and set 5–3600 seconds (e.g. 15). Add only desired tags and Save monitor settings.
5. Check health and last/next probe times. Remove an entry to restore the normal schedule; disabling priority retains chosen values.

Duplicate tags are prevented; Add is disabled when every SOCKS5 is selected. All other outbounds retain the adaptive schedule (default 180/60/10 s). Independent checks are limited-concurrency real proxied requests and do not restart Mihomo; timing depends on probe duration. This is not ICMP or a separate UDP check. In fallback groups, arrange priority; Primary denotes preferred first member while Current outbound reflects actual selection. A routing rule must assign the group.
