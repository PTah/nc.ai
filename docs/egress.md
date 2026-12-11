# Remote LLM Egress

Исходящие запросы к API провайдеров (DeepSeek, OpenRouter, Anthropic, …) уходят
с Ubuntu VPS через `nc-egress`, а agent loop, файлы и PowerShell остаются на
локальном ПК. Зачем и какие риски — [`TZ.md` §3.3](TZ.md).

Режим: **HTTP CONNECT** (ключи и тела промптов на VPS не расшифровываются).

## Быстрый путь

### 1. На VPS (Ubuntu)

```bash
# бинарь (с машины разработки)
GOOS=linux GOARCH=amd64 go build -o nc-egress ./cmd/nc-egress
scp nc-egress user@vps:/usr/local/bin/

# секрет — придумываете сами (это не API-ключ DeepSeek/OpenRouter)
sudo mkdir -p /etc/nc-egress
openssl rand -hex 24 | sudo tee /etc/nc-egress/token >/dev/null
sudo chmod 600 /etc/nc-egress/token

# слушать только VPN-IP (пример WireGuard 10.8.0.1)
sudo nc-egress -listen 10.8.0.1:7788 -token-file /etc/nc-egress/token
```

systemd (кратко):

```ini
[Unit]
Description=NotCursor LLM egress
After=network-online.target

[Service]
ExecStart=/usr/local/bin/nc-egress -listen 10.8.0.1:7788 -token-file /etc/nc-egress/token
Restart=on-failure
User=nc-egress
NoNewPrivileges=true

[Install]
WantedBy=multi-user.target
```

### 2. В NotCursor (локально)

Settings → **Сеть** → **Remote LLM Egress**:

1. Включить.
2. Endpoint: `10.8.0.1:7788` (адрес daemon в VPN).
3. Egress token: **тот же** секрет, что записан в `/etc/nc-egress/token` на VPS
   (`sudo cat /etc/nc-egress/token` — скопировать в поле).
4. Extra allowlist hosts — только если нужен хост **вне** встроенного списка
   (см. ниже); для DeepSeek/OpenRouter/Z.ai и т.п. поле можно оставить пустым.
5. «Проверить туннель» → OK + latency.
6. Save settings.

## FAQ

### Откуда брать токен?

Токен **не выдаёт** DeepSeek, OpenRouter и никто извне. Это **общий секрет между
вами**: вы генерируете его на VPS (`openssl rand -hex 24` → файл
`/etc/nc-egress/token`) и **тот же** строковый секрет вставляете в
Settings → Сеть → Egress token. Daemon сверяет `Proxy-Authorization: Bearer …`
при каждом CONNECT; без совпадения туннель не откроется.

Это **не** API key провайдера. Ключи провайдеров по-прежнему только в
«Модели и ключи» на локальном ПК (и уходят к API внутри TLS, который VPS не
расшифровывает).

### Что такое Extra allowlist hosts?

На VPS daemon пускает CONNECT **только** на заранее разрешённые хосты
(защита от превращения VPS в открытый прокси). Встроенный список уже включает
основные API: `api.deepseek.com`, `openrouter.ai`, `api.z.ai`, `api.anthropic.com`,
Qwen/Kimi/Yandex и др. (см. `internal/egress/allowlist.go`).

**Extra allowlist hosts** — доп. имена через запятую, если вы ходите на
свой/редкий роутер, которого нет в дефолте (например `api.my-router.example`).
То же на стороне daemon: флаг `-extra api.my-router.example` (или запись в
юнит systemd). Поле в UI — подсказка/заметка; **enforce** делает daemon на VPS.
Если extra только в UI, а на VPS `-extra` не задан — CONNECT на новый хост
получит `403 host not allowed`.

Обычным провайдерам из Settings поле **не нужно**.

### Как связаны локальный агент и VPS?

Провайдера выбираете локально (DeepSeek / OpenRouter / …). NotCursor сам
собирает HTTPS-запрос. Вместо прямого dial он делает `CONNECT host:443` на
`nc-egress` по VPN; daemon открывает TCP к API **с IP VPS** и гоняет байты.
Agent loop и tools (PowerShell, файлы) на VPS **не** переезжают.

## Проверка

| Симптом | Ожидание |
|---|---|
| `tcpdump` на домашнем WAN | нет DNS/SNI к `api.deepseek.com` и т.п.; есть только VPN |
| `get_env_info` в чате | `os=windows` (или macOS), не linux |
| daemon выключен, egress On | ошибка чата, **не** тихий выход с home IP |
| Ollama `127.0.0.1:11434` | ходит напрямую, без VPS |

## Флаги `nc-egress`

| Флаг | Значение |
|---|---|
| `-listen` | адрес bind (по умолчанию `127.0.0.1:7788`) |
| `-token` / `NC_EGRESS_TOKEN` | Bearer (тот же, что в Settings) |
| `-token-file` | файл с токеном |
| `-extra` | доп. хосты allowlist через запятую |

Публичный `0.0.0.0` без VPN/firewall — не ставить: это открытый прокси в интернет.
