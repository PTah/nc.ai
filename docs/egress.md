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

# секрет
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

Доп. хосты роутеров: `-extra api.selora.ai,api.my-router.example`.

### 2. В NotCursor (локально)

Settings → Network → **Remote LLM Egress**:

1. Включить.
2. Endpoint: `10.8.0.1:7788` (адрес daemon в VPN).
3. Тот же токен, что в `/etc/nc-egress/token`.
4. «Проверить туннель» → OK + latency.
5. Save.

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
| `-token` / `NC_EGRESS_TOKEN` | Bearer |
| `-token-file` | файл с токеном |
| `-extra` | доп. хосты allowlist через запятую |

Публичный `0.0.0.0` без VPN/firewall — не ставить: это открытый прокси в интернет.
