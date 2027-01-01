<!-- Edited by nc.ai 1.1.15 on macbook 2026-11-11 21:22:13 -->
<!-- Edited by nc.ai 1.2.11 on Papasha 2026-11-14 11:53:05 -->
# Техническое задание: NotCursor.ai

**Версия:** 0.3.1 (документ) · **состояние продукта:** 2.0.2
**Дата:** 2026-09-06 · **обновлено:** 2026-12-25
**Репозиторий:** https://github.com/PTah/nc.ai (публичное зеркало; приватные зеркала — в `git remote -v`)
**Статус:** этапы 1–5 закрыты; текущая линия 2.0.2. Открыто: нотаризация macOS и подпись Windows-exe, LSP и
распил `App.tsx`; Remote LLM Egress (§3.3) — реализован (клиент + `nc-egress`).
**Pilot (§3.4):** агент через ИИ умеет всё, что человек делает за этим
компьютером в любой программе, игре, на рабочем столе и в прочих областях.
В 2.0.0 сделаны P0–P6 (сессия, захват, ввод, vision `ui`, controller `realtime`, поток/голос).
Как пользоваться — [`docs/pilot.md`](pilot.md). Контракт — [`docs/pilot-api.md`](pilot-api.md).
Сводка «что сделано» — §4 и §4.1, актуальные планы — [`docs/roadmap.md`](roadmap.md).

Легенда статусов: `[x]` сделано · `[~]` частично · `[ ]` не сделано.

---

## 1. Цель продукта

**NotCursor.ai** — лёгкий нативный IDE-агент (аналог Cursor), который:

- запускается за доли секунды;
- лёгкий релизный бинарь (порядок десятков МБ; размер может расти с функционалом);
- компилируется в **Windows `.exe`** и **macOS `.app`**;
- даёт UI «как в Cursor»: проекты, дерево файлов, чат с ИИ-агентом, терминал;
- выполняет действия агента локально: файлы, PowerShell/shell, Git/Gitea, SSH;
- **Pilot (§3.4):** через ИИ умеет всё, что человек делает за этим компьютером —
  в любой программе, игре, на рабочем столе и в прочих областях, куда человек
  доходит глазами, мышью и клавиатурой. Не каталог интеграций под каждую программу.

Стек: **Go (бэкенд)** + **React/TypeScript + Tailwind (фронтенд)** через **Wails v2** (системный WebView вместо Chromium).

---

## 2. Нефункциональные требования

| Требование | Целевое значение |
|---|---|
| Холодный старт | < 500 мс на типичном SSD (Windows/macOS) |
| Размер релизного бинарника | ориентир — десятки МБ без встроенных моделей; жёсткого потолка нет |
| Платформы | Windows 10/11 x64, macOS (arm64/x64) |
| Сеть | Исходящие HTTPS к AI-провайдерам (напрямую или через Remote LLM Egress, §3.3); SSH к серверам; Git remote |
| Офлайн | UI, FS, shell, git, ssh — без сети; чат ИИ требует ключ/endpoint (и, при egress — доступный VPN/туннель к VPS) |
| Секреты | API keys и SSH private keys только в локальном защищённом хранилище, не в репозитории; на VPS — отдельный туннельный секрет, без хранения ключей провайдеров по умолчанию |
| Лицензия кода проекта | определяется владельцем репозитория |

---

## 3. Архитектура

```
┌────────────────────────────────────────────────────────────┐
│  Frontend (Wails WebView)                                  │
│  React + TS + Tailwind + Xterm.js                          │
│  • Projects sidebar  • File tree  • Chat  • Terminal       │
└───────────────────────────┬────────────────────────────────┘
                            │ Wails bindings / Events (SSE-like)
┌───────────────────────────▼────────────────────────────────┐
│  Go App (Wails runtime)                                    │
│  ┌─────────────┐ ┌────────────┐ ┌──────────┐ ┌───────────┐ │
│  │ Agent Loop  │ │ Providers  │ │ Tools    │ │ Workspace │ │
│  │ (orchestr.) │ │ DeepSeek…  │ │ FS/Shell │ │ Projects  │ │
│  └──────┬──────┘ └─────▲──────┘ │ Git/SSH  │ └───────────┘ │
│         │              │        └──────────┘               │
│         └──────────────┘ tool_calls → execute → feedback   │
│  Pilot (§3.4): Capture → Policy → Input (экран / мышь / клавиатура) │
│  Providers → напрямую HTTPS  или  Remote LLM Egress (§3.3) │
└────────────────────────────────────────────────────────────┘
```

### 3.1. Frontend

Один композиционный layout (как Cursor):

1. **Слева постоянно** — список проектов (recent / pinned / open).
2. **Слева опционально** — дерево файлов активного workspace.
3. **Центр** — чат с агентом (streaming, tool call cards, diffs).
4. **Снизу** — интегрированный терминал (**Xterm.js** + PTY через Go).
5. Позже: редактор файлов / diff viewer (этап 2+).

### 3.2. Backend (Go)

Модули:

| Пакет | Назначение |
|---|---|
| `app.go`, `main.go` | Wails App, lifecycle, bindings |
| `internal/workspace` | проекты, дерево, поиск, иконки |
| `internal/tools` | реестр инструментов, executor, фоновые jobs, patch, todos, lints |
| `internal/shell` | PowerShell / bash / cmd через PTY |
| `internal/gitx` | git через системный git CLI (hide-window на Windows) |
| `internal/sshx` | SSH-сессии, ключи (`golang.org/x/crypto/ssh`) |
| `internal/llm` | канон (OpenAI Chat Completions + tools), SSE-хелперы, лимиты |
| `internal/llm/providers` | `deepseek`, `zai`, `openrouter`, `qwen`, `local` (OpenAI-совместимые), `anthropic` |
| `internal/agent` | agent loop, авто-роутинг модели, compact, stall-watchdog, todo-nudge |
| `internal/config` | settings.json, профили эндпоинтов (протокол, reasoning, num_ctx) |
| `internal/secrets` | Credential Manager / Keychain + file fallback |
| `internal/chatstore` | сессии чатов, архив, проектные бандлы, миграция |
| `internal/costing` | каталог цен, refresh у провайдеров, peak info |
| `internal/update` | автообновление с GitHub (exe + sha256) |
| `internal/rules` | `.cursorrules` / `.cursor/rules`, turn-rules |
| `internal/netx` | SSRF-защита, `fetch_url` |
| `internal/appmeta`, `dockicon`, `chime`, `redact`, `fsx`, `providernews` | метаданные, иконка в доке, звук, редакция секретов, атомарная запись, новости провайдеров |

Исходная таблица (этап 1) упоминала `internal/fsops`, `internal/gitea`, `go-git` — по факту
файловые операции живут в `internal/tools`, git — через системный `git` в `internal/gitx`,
а Gitea — как обычный git-remote (HTTP API не понадобился).

### 3.3. Remote LLM Egress: локальный агент + исходящий ИИ с VPS

#### 3.3.1. Зачем

На домашнем/офисном роутере часто режут или «ломают» HTTPS к облачным ИИ (DPI, geo, списки
доменов Cursor / Gemini / OpenAI / Anthropic и т.п.). Вместо бесконечных allowlist на роутере
исходящие запросы к API провайдеров уходят **с Ubuntu VPS** (через уже поднятый VPN), а на
локальном ПК остаётся полноценный агент: UI, agent loop, файлы, PowerShell, git.

Цель для пользователя: «чат как раньше», инструменты как на Windows, а до провайдера пакеты
идут с IP VPS.

#### 3.3.2. Выбранная модель (обязательно): Local Agent + Remote Egress

```text
┌──────────────────────────── Local PC (Windows / macOS) ───────────────────────────┐
│  UI (Wails)                                                                       │
│  Agent loop  ──► tools: FS / PowerShell / git / ssh / MCP  (всё ЛОКАЛЬНО)         │
│       │                                                                           │
│       │  только HTTP(S) к LLM API (тело запроса, SSE-ответ)                       │
│       ▼                                                                           │
│  Egress client  ════ VPN / mTLS tunnel ════╗                                      │
└────────────────────────────────────────────╫──────────────────────────────────────┘
                                             ▼
┌──────────────────────────── Ubuntu VPS (egress-daemon) ───────────────────────────┐
│  Принимает туннель → открывает HTTPS к api.*.com / openrouter / …                 │
│  Стримит ответ обратно в туннель                                                  │
│  НЕ исполняет tools, НЕ видит workspace, НЕ знает содержимое диска пользователя    │
└───────────────────────────────────────────────────────────────────────────────────┘
                                             │
                                             ▼
                                    AI Provider APIs
```

| Слой | Где живёт | Почему |
|---|---|---|
| UI, сессии, настройки | локально | как сейчас |
| Agent loop (сбор messages, tool_calls, компакция) | **локально** | иначе tools уедут на Linux и «Windows-лицо» сломается |
| Исполнение tools (`get_env_info`, shell, FS, git) | **локально** | `runtime.GOOS`, пути `C:\…`, PowerShell — настоящие |
| TLS/HTTPS к провайдеру ИИ | **VPS** | обход DPI/фильтра на роутере дома |
| `web_search` / `fetch_url` / обновления / git push | **по умолчанию локально**; опционально тот же egress (отдельный флаг) | иначе «агент Windows» ходит в веб с DC-IP, а в shell — home IP |

**Запрещённая (для этой цели) модель — Full Remote Agent:** крутить loop на VPS и удалённо
дергать Windows-tools. Она даёт лишнюю задержку на каждый tool, огромную поверхность атаки
(удалённое исполнение команд) и почти неизбежные утечки Linux (пути, shell, таймауты, сбои
туннеля). Для обхода DPI она **не нужна**.

#### 3.3.3. Компоненты

| Компонент | Роль |
|---|---|
| **Egress client** (в `NotCursor.exe`) | Перехватывает исходящие вызовы `internal/llm` (и опционально netx) и шлёт их в туннель вместо прямого `http.Transport` |
| **Egress daemon** (`nc-egress` на Ubuntu) | Один долгоживущий процесс: принимает туннель, резолвит DNS **на VPS**, делает HTTPS к allowlist хостов провайдеров, стримит байты обратно |
| **VPN** | Уже есть у пользователя (WireGuard / OpenVPN / …). Daemon слушает **только** на VPN-интерфейсе / private IP, не на публичном `0.0.0.0` |
| **Auth туннеля** | mTLS или pre-shared token + взаимная проверка; без «открытого прокси в интернет» |

Настройки (черновик UI): Settings → Network → **Remote LLM Egress**:
`enabled`, `endpoint` (host:port в VPN), режим `off | llm-only | llm+web`, статус
(connected / degraded / direct-fallback).

#### 3.3.4. Протокол туннеля (черновик контракта)

- Один бинарный/framed канал (HTTP/2 или WebSocket поверх TLS внутри VPN, либо raw mTLS + length-prefixed frames).
- Кадр запроса: `id`, `method`, `url`, `headers` (санитизированные), `body` (стрим), `timeout`.
- Кадр ответа: `id`, `status`, `headers`, `body` chunks (для SSE — без буферизации всего ответа).
- Отмена: клиент шлёт `cancel(id)` при Stop в UI; daemon рвёт upstream.
- Keepalive + измерение RTT; при обрыве VPN — либо пауза с reconnect, либо явный fallback на direct
  (настройка, по умолчанию **не** молчаливый fallback на домашний IP во время прогона — иначе
  провайдер видит прыжок IP mid-session).

Daemon — **не** общий открытый HTTP-прокси: только HTTPS к allowlist (`api.deepseek.com`,
`openrouter.ai`, `api.anthropic.com`, … + пользовательский список). SSRF с локальной машины через
daemon на `169.254.169.254` / LAN VPS — запрещён (те же идеи, что в `internal/netx`).

#### 3.3.5. Что видит «кто» и как не выглядеть «агентом на Linux VPS»

Развести наблюдателей — иначе «маскировка» бессмысленна.

| Кто смотрит | Что видит | Как держать Windows-лицо |
|---|---|---|
| **Модель ИИ** (текст tools / system) | Результаты `get_env_info`, пути файлов, вывод shell | Tools **только локально** → `os=windows`, `C:\…`, PowerShell. Не подменять и не «рисовать» Linux |
| **Провайдер API** (антифрод, WAF) | Src IP (ASN VPS), TLS/JA3, HTTP/2 fingerprint, заголовки, частота, гео ключа vs IP | См. §3.3.6 — IP датацентра **нельзя** выдать за домашний Windows; цель — стабильный «серверный клиент», а не обман ASN |
| **Домашний DPI / роутер** | Куда ходит локальный ПК | Локально только VPN-пир; доменов ИИ с домашнего WAN быть не должно при `llm-only` |
| **Админ VPS / хостер** | Исходящие к api.*, объём, время | Шифрование туннеля; ключи провайдеров по возможности **не** хранить на диске VPS (см. ниже) |

**Правила маскировки «как Windows-агент» (для модели и логов):**

1. Agent loop и tools — на локальной ОС; `get_env_info` не трогать ради «легенды».
2. В промпт/rules **не** писать, что есть VPS/egress (лишний сигнал модели).
3. Пути, line endings, shell в tool-результатах — только локальные факты.
4. User-Agent / клиентские заголовки к API — **единые** с прямым режимом приложения
   (тот же `NotCursor…`), не «curl/linux» и не случайный Chrome. Менять UA «под браузер»
   без смены TLS-отпечатка — хуже, чем честный desktop-agent UA.
5. DNS к провайдерам — на VPS (иначе DNS-leak с дома может светить цель даже при VPN).
6. Часовой пояс / locale в заголовках — не выставлять Linux-серверные `UTC`/`C`, если вообще
   шлём такие заголовки; лучше не слать лишнего.
7. `web_search`/`fetch_url`: если включён тот же egress — ок для единообразия IP; если нет —
   модель может «видеть» разные IP в разных инструментах (редко, но в ошибках/метаданных бывает).

**Чего нельзя добиться (честные пределы):**

- IP VPS в датацентре **не** выглядит как домашний Windows за NAT. ASN/geo/datacenter-флаги
  у Cloudflare/провайдеров это видят. Egress решает **DPI дома**, а не «притвориться резидентом».
- Если нужен именно residential IP — это уже другой продукт (резидентский прокси), не Ubuntu VPS.
- Полностью скрыть от хостера VPS факт исходящих к AI API нельзя — виден трафик по объёму и SNI
  (если не используем эгресс через ещё один слой; усложнение вне MVP).

#### 3.3.6. Риски egress и митигации

| Риск | Последствие | Митигация |
|---|---|---|
| Провайдер режет DC IP / ASN VPS | 403, challenge, бан ключа | Выбор VPS в «тихой» юрисдикции; несколько egress-нод; мониторинг; не шарить один IP на много аккаунтов; помнить: VPS ≠ residential |
| Прыжок IP mid-session (VPN упал → direct) | Антифрод, разрыв стрима | Запрет silent fallback; статус в UI; пауза прогона с reconnect |
| Утечка ключей на VPS | Компрометация API keys | **Режим A (предпочтительный):** ключ остаётся локально, daemon — TCP/TLS forwarder без терминации HTTPS к API (CONNECT / transparent stream), на VPS тело не расшифровывается. **Режим B:** daemon terminate TLS и видит plaintext — ключ либо в RAM на сессию, либо не хранится; диск VPS без `secrets.json` |
| Открытый прокси / SSRF через daemon | VPS как атакующий узел | Auth, allowlist хостов, запрет RFC1918/metadata, bind только VPN IP |
| Отпечаток TLS (JA3) «Go на Linux» vs «Go на Windows» | Слабый сигнал антифрода | Один стек (свой daemon на Go) стабилен; не мимикрировать под Chrome; не плодить разные клиенты |
| Задержка VPN + лишний hop | Медленный стрим, stall-watchdog | Отдельные таймауты для egress; метрики RTT в UI; watchdog уже есть — пороги чуть мягче в режиме egress |
| DPI режет сам VPN | Egress бесполезен | Вне скоупа приложения; запасной транспорт VPN — зона пользователя |
| Логи daemon пишут URL/промпты | Утечка содержимого чатов на VPS | По умолчанию: access-лог без body; DEBUG только временно; ротация |
| Синхронизация allowlist доменов | Новый провайдер не ходит | Allowlist в конфиге клиента + обновляемый список; unknown host — отказ с понятной ошибкой |
| Legal / ToS провайдера | Блокировка аккаунта | В ТЗ фиксируем техническую цель (стабильный egress с доверенного хоста пользователя). Соблюдение ToS конкретного API — ответственность владельца ключа; в UI — краткая пометка |
| Путаница «агент на VPS» в саппорте/доках | Ложные ожидания | Везде формулировка **Remote LLM Egress**, не «remote agent» |

#### 3.3.7. Режимы ключей (детализация)

**Режим A — forward / CONNECT (предпочтителен для MVP+):**  
Клиент на ПК устанавливает TLS к `api.provider.com` **сам**, но TCP-сессия идёт через daemon
(как HTTPS proxy CONNECT или tunneled TCP). На VPS видны IP/порт/SNI (зависит от стека), но
не API key и не текст промпта. Максимально близко к «просто другой выход в интернет».

**Режим B — reverse HTTP gateway:**  
Клиент отдаёт daemon уже HTTP-запрос (URL + headers + body); daemon сам делает TLS к API.
Нужен, если домашний DPI ломает именно ClientHello к доменам ИИ даже внутри «плохого» VPN,
или если нужен единый кеш/лимитер на VPS. Цена: daemon видит секреты → жёстче security baseline
(tmpfs, no swap, memory-only key, audit).

MVP допускает начать с **B**, если проще врезать в текущий `http.Transport`, но целевой
безопасный режим — **A**.

#### 3.3.8. Критерии приёмки (когда будем делать)

1. При `egress=off` поведение байт-в-байт как сейчас (регрессии нет).
2. При `egress=llm-only` tcpdump/роутер дома **не** видит DNS/SNI к API провайдеров; видит только VPN.
3. `get_env_info` и `run_terminal` на Windows-ПК по-прежнему отдают Windows/PowerShell.
4. Streaming SSE / tool loop работают end-to-end через туннель; Stop отменяет upstream.
5. Обрыв VPN → явный статус и останов/пауза прогона, без тихого ухода на home IP.
6. Daemon недоступен из публичного интернета без VPN-кредов; SSRF-тест на metadata — отказ.
7. Документация: установка daemon одной командой на Ubuntu, пример WireGuard, allowlist, troubleshooting.

#### 3.3.9. Вне скоупа этой фичи

- Полноценный remote agent / remote desktop / «IDE на сервере».
- Резидентские прокси и обход антифрода провайдеров «в лоб».
- Маскировка ASN датацентра под home ISP.
- Обход ToS / multi-accounting / сокрытие факта автоматизации от провайдера.

### 3.4. Pilot: универсальное управление экраном

**Цель (подтверждена 2026-12-25):** агент через ИИ умеет всё, что человек делает за этим
компьютером — в любой программе, игре, на рабочем столе и в прочих областях, куда человек
доходит глазами, мышью и клавиатурой. Новая программа **не** требует плагина или MCP-сервера
под неё. Отказ «нет интеграции» — ошибка архитектуры.

Это **не** расширение tool-loop Agent. Кодинг-агент остаётся на файлах, shell, git, SSH, MCP.
Pilot — отдельный runtime: увидеть экран → решить → нажать то же, что нажал бы человек.

Два контура:

| Контур | Что делает | Темп |
|---|---|---|
| **Agent** (есть) | код, файлы, команды, git | секунды на шаг |
| **Pilot** (новое) | любое действие на экране, как человек | `ui` — программы и стол; `realtime` — игры |

Режимы отличаются темпом, не списком разрешённых программ. Браузерный Playwright MCP —
частный ускоритель, не замена Pilot.

Обязательные свойства:

- полный HID человека: навести, клик любой кнопкой, drag, колесо, текст, аккорд,
  удержание клавиши/кнопки, относительный обзор в игре, Alt+Tab, ожидание кадра;
- захват того, что видит монитор (окно / монитор / стол), сырые кадры в кольце;
  JPEG/PNG только на границе с облачной vision-моделью или превью UI;
- Agent может только `pilot_start` / `pilot_stop` / `pilot_status`, сам не кликает;
- одна сессия на процесс; любой стоп — `release_all`; живой ввод пользователя главнее;
- HUD и явный Start обязательны; скрытого режима нет;
- субагенты Pilot не стартуют.

Вне скоупа Pilot: память чужого процесса, обход античита, скрытый бот в онлайне,
управление другим ПК. Если синтетический ввод режет защита игры — честный отказ.

Как пользоваться: [`docs/pilot.md`](pilot.md).
Контракт API, состояния, кадр, Intent/Op, безопасность, тесты: [`docs/pilot-api.md`](pilot-api.md).
Разбор «почему не браузер и не скрин→клик»: [`docs/reports/2026-12-25-computer-use.md`](reports/2026-12-25-computer-use.md).

Порядок внедрения — этапы P0–P6 в [`docs/roadmap.md`](roadmap.md). P0–P6 уже в коде.
Качество в шутере упирается в модель, не в каркас.

#### 3.4.1. Критерии приёмки (2.0.0: каркас закрыт, качество решений наращивает Policy)

1. Человек может выполнить задачу руками в незнакомой программе — Pilot выполняет её
   без плагина под эту программу.
2. То же для рабочего стола: окна, панель задач, диалоги файлов.
3. В простой офлайн-игре: движение, удержание клавиш, обзор, стоп без залипших клавиш.
4. Stop / Esc×2 / перехват мыши всегда отпускают ввод.
5. Кадры не попадают в `agent.log` и историю кодинг-чата.
6. Без HUD и явного Start захват и синтетический ввод не работают.

---

## 4. Этапы разработки

### Этап 1 — MVP «как Cursor» + DeepSeek — **закрыт**

- [x] ТЗ и документация протоколов (`/docs`)
- [x] Каркас Wails (Go + React TS + Tailwind)
- [x] Layout: projects / file tree / chat / terminal
- [x] DeepSeek provider: `POST https://api.deepseek.com/chat/completions`
- [x] Streaming SSE в UI — текстовые дельты и thinking идут в ленту; стримят все
  провайдеры: DeepSeek, Z.ai, Qwen, OpenRouter, Anthropic и Local / custom
- [x] Function calling / tools: read/write file, list dir, run shell
- [x] Локальный shell (PowerShell на Windows)
- [x] git: status, diff, commit, push (системный `git`, не go-git)
- [x] SSH: connect, exec, keypair, known_hosts
- [x] Хранение API key локально (Credential Manager / Keychain)

### Этап 2 — Паритет агента — **закрыт**

- [x] Полный toolset (search, apply_patch, multi-file edit, glob/grep/find_files, run jobs, web)
- [~] Diff preview + approve/reject — подтверждение вызовов (`toolConfirm`, allow/deny) есть,
  отдельного diff-вьюера нет
- [x] Контекст проекта (карта проекта, `@file`-хинты, поиск по дереву)
- [x] Несколько чатов / сессий (сессии, архив, переименование)
- [x] OpenRouter + OpenAI-совместимые + Ollama (профили Local / custom)

### Этап 3 — Провайдеры и качество — **закрыт**

- [x] Anthropic Messages API (адаптер в `internal/llm/providers/anthropic`, профиль `protocol: anthropic`)
- [x] Z.ai / GLM
- [~] Кэш контекста DeepSeek — `prompt_cache_hit/miss` учитываются в usage и цене,
  управление кэшем (стабильный префикс промпта) не делали
- [x] Политики безопасности tools (sandbox путей, подтверждение разрушительных вызовов)

### Этап 4 — Полировка продукта — **закрыт, кроме подписей**

- [x] Автообновления (GitHub releases + sha256), тема и шрифты, шорткаты
- [ ] macOS notarization / Windows code signing — стабильная подпись `NotCursor Local` заведена (1.1.15, лечит сброс «Локальной сети»); нотаризации Apple Developer ID и подписи Windows-exe по-прежнему нет
- [x] Оптимизация размера бинарника (релизный exe ≈ 12 МБ, WebView системный)

### Этап 5 — Субагенты (вложенные прогоны) — **закрыт (0.8.4.0; параллельные — 1.2.0)**

- [x] Планировка — [`docs/roadmap.md`](roadmap.md)
- [x] Инструмент `task` + вложенный прогон (read-only, последовательно)
- [x] События и карточка подагента в ленте
- [x] Конфигурация, лимиты шагов, отмена вместе с родителем
- [x] Выбор модели для подагента (Auto/Lite)

### 4.1. Текущая линия — что сделано

- [x] **Pilot 2.0.0** — P0–P6: сессия, захват, ввод `ui`/`realtime`, vision `ui`, controller,
  поток/голос с запасным still. Контракт [`docs/pilot-api.md`](pilot-api.md).

- [x] MCP Streamable HTTP + OAuth (discovery → DCR → PKCE → локальный редирект → refresh), hosted-серверы по ссылке, пресет Semgrep + `docs/security-review.md` (1.1.16)
- [x] Единый разбор `429` у всех провайдеров + резервный провайдер/модель (`fallbackProvider`), UI-поля резерва и `clientId` (1.1.17–1.1.18)
- [x] Параллельные подагенты `SubagentsParallel` (1–8), Anthropic extended thinking с подписью в tool-loop, `cmd/indexprobe` (1.2.0)
- [x] `create_project` — новый репозиторий одной фразой (папка + `git init` + репо на хостинге + push + проект в дашборде) и «Git-хостинги» в настройках (1.2.6–1.2.7)
- [x] Кнопка «вниз» в ленте + надёжный автодоскролл при росте контента (todo, статус, тул-карточки) (1.2.10)
- [x] Очередь чата: «Отправить» дописывает запрос **вслед** идущему прогону (канал `Runner.Steer`, без прерывания), «Параллельно» — отдельной дорожкой; `ask_user` помечает рекомендованный вариант (1.2.11)
- [x] `cmd/migratechat` — перенос чатов между проектами из CLI (`-list`, `-from/-to`, `-move`) со счётчиками расхода (1.2.11)

### Что осталось за рамками этапов

Порядок и состав следующих шагов зафиксированы в [`docs/roadmap.md`](roadmap.md)
(раздел «Ближайшие шаги»).

- **MCP** — stdio MVP в 0.8.5.0; Streamable HTTP + OAuth с 1.1.16, пресеты (Semgrep) и security-review — см. [`docs/mcp.md`](mcp.md).
- **Субагенты** — MVP в 0.8.4.0 (`task`, Settings → Subagents); параллельные подагенты (`SubagentsParallel`, 1–8) — с 1.2.0.
- **Провайдер на каждый чат** — модель на чат уже есть; провайдер всё ещё один на приложение.
- **Нотаризация macOS / подпись Windows-exe** — стабильная локальная подпись `NotCursor Local` есть (1.1.15); Apple Developer ID и подпись exe — открыто.
- **LSP-подсказки и распил `App.tsx`** — diff viewer вынесен в `frontend/src/DiffView.tsx` (1.2.0); LSP и разбиение `App.tsx` на хуки — открыто.
- **macOS-артефакты** — собираются на маке и доливаются в тот же релиз (общий номер версии); Windows — на Windows-машине.
- **Remote LLM Egress** — §3.3: клиент в Settings → Network, daemon `cmd/nc-egress`, docs/egress.md (1.3.0).
- **Pilot (§3.4)** — универсальное управление экраном как человек. В 2.0.0 — P0–P6.

---

## 5. Провайдеры ИИ (сводка)

Подробные контракты: [`docs/exchange-protocols/`](./exchange-protocols/).

| Провайдер | Base URL | Endpoint | Формат | Статус |
|---|---|---|---|---|
| **DeepSeek** | `https://api.deepseek.com` | `POST /chat/completions` | OpenAI-совместимый | работает, стримит |
| Z.ai (GLM) | `https://open.bigmodel.cn/api/paas/v4` | `POST /chat/completions` | OpenAI-like | работает, стримит |
| OpenRouter | `https://openrouter.ai/api/v1` | `POST /chat/completions` | OpenAI + extensions | работает, стримит |
| Qwen (DashScope) | `https://dashscope…/compatible-mode/v1` | `POST /chat/completions` | OpenAI-совместимый | работает, стримит |
| Local / custom | любой OpenAI-совместимый хост (`http://127.0.0.1:11434/v1`, LAN, публичные роутеры бесплатных тарифов) | `POST /chat/completions` | OpenAI-совместимый | работает, стримит |
| Anthropic | `https://api.anthropic.com` или роутер (Selora, Atria) | `POST /v1/messages` | **свой** Messages API (профиль `protocol: anthropic`) | работает, стримит |
| OpenAI | `https://api.openai.com/v1` | `POST /chat/completions` | OpenAI | работает как профиль Local / custom |

Внутренний канонический формат приложения — **OpenAI Chat Completions + tools**.  
Anthropic и прочие отличия конвертируются адаптерами в `internal/llm/providers`.

---

## 6. Agent loop (обязательный контракт)

1. UI отправляет user message + workspace context.
2. Go собирает `messages` + `tools` + `model`.
3. Provider отвечает текстом и/или `tool_calls`.
4. Go исполняет tools (FS / shell / git / ssh).
5. Результаты tools возвращаются ролью `tool`.
6. Цикл повторяется до `finish_reason=stop` или лимита шагов.
7. Streaming дельт уходит во фронтенд событиями Wails.

См. [`docs/exchange-protocols/tools-and-agent-loop.md`](./exchange-protocols/tools-and-agent-loop.md).

---

## 7. Инструменты агента (фактический состав)

| Tool | Описание |
|---|---|
| `read_file` / `write_file` | чтение и запись файла (offset/limit при чтении) |
| `list_dir` / `glob` / `find_files` / `grep` | навигация по дереву и поиск (по имени и по содержимому) |
| `apply_patch` / `delete_file` / `move_file` | точечные правки, удаление, переименование |
| `run_terminal` / `command_status` | команда в shell/PowerShell workspace; фоновые jobs и опрос |
| `get_env_info` | ОС, arch, shell, версии go/node/python (запускается скрыто) |
| `read_lints` | `go vet` / диагностика по изменённым файлам |
| `todo_write` | план прогона (ToDo-панель в ленте) |
| `ask_user` / `web_search` / `fetch_url` | вопрос пользователю, поиск в вебе, чтение URL (с SSRF-защитой) |
| `git_status` / `git_diff` / `git_log` | состояние репозитория |
| `git_commit` / `git_push` | коммит (только указанные файлы) и push в remote |
| `ssh_exec` / `ssh_keygen` | команда на удалённом хосте, генерация ключа |
| `pilot_start` / `pilot_stop` / `pilot_status` | план §3.4: запуск/стоп/статус сессии Pilot; кликов у Agent нет |

Все пути — относительно workspace root, с запретом выхода за sandbox; разрушительные вызовы
можно подтверждать вручную (`toolConfirm` в настройках). Инструменты `pilot_*` sandbox
проекта не расширяют: они только стартуют отдельную сессию Pilot (§3.4).

---

## 8. UI / UX требования (этап 1)

- Тёмная рабочая тема IDE (не маркетинговый лендинг).
- Projects sidebar всегда виден.
- File tree сворачиваемый.
- Chat: markdown, code blocks, карточки tool calls.
- Terminal: Xterm.js, resize, copy/paste, clear.
- Settings: DeepSeek API key, default model, shell path, Gitea remote defaults.

---

## 9. Конфигурация и секреты

Пути (черновик):

- Windows: `%APPDATA%/NotCursor/`
- macOS: `~/Library/Application Support/NotCursor/`

Файлы:

- `settings.json` — несекретные настройки
- `secrets.enc` — API keys (DPAPI на Windows / Keychain на macOS — этап 2; на этапе 1 допускается локальный encrypted file)
- `projects.json` — список проектов
- `ssh/` — ключи, созданные приложением (права 0600)

`.env` в репозиторий **не** коммитить. Пример: `.env.example`.

---

## 10. Сборка и дистрибуция

```bash
# Dev
wails dev

# Release Windows
wails build -platform windows/amd64

# Release macOS
wails build -platform darwin/universal
```

Целевой артефакт: один бинарник / `.app` без bundling Node runtime.

---

## 11. Критерии приёмки этапа 1

Этап 1 принят начиная с 0.6.x — все пункты ниже выполняются в 0.7.1:

1. Приложение стартует на Windows через Wails. ✅
2. Можно добавить проект (папку) и видеть дерево файлов. ✅
3. В Settings сохраняется DeepSeek API key. ✅
4. Чат стримит ответ от DeepSeek. ✅
5. Агент через tools может изменить файл в проекте. ✅
6. Терминал выполняет PowerShell-команду в корне проекта. ✅
7. `git_commit` + `git_push` работают с Gitea remote. ✅
8. SSH: генерация ключа + `ssh_exec` на тестовый хост. ✅
9. Документация протоколов лежит в `/docs/exchange-protocols`. ✅

---

## 12. Риски и решения

| Риск | Митигация | Состояние |
|---|---|---|
| Anthropic ≠ OpenAI wire format | Внутренний OpenAI-канон + адаптер | закрыто: `internal/llm/providers/anthropic` |
| PTY на Windows сложнее | `conpty` / wrapper; fallback на pipes | закрыто (терминал работает) |
| go-git ≠ 100% git CLI | Hybrid: go-git для обычных операций, shell git как fallback | закрыто иначе: везде системный `git` (`internal/gitx`) |
| Утечка API key | secrets store, redaction в логах | закрыто (Credential Manager / Keychain, `internal/redact`) |
| Размер сильно вырос | strip, без лишних CGO; UPX — осторожно | держим: релизный exe ≈ 12 МБ |
| Лимиты бесплатных тарифов (5 RPM / 200 RPD) | собственный разбор `429` + ожидание | закрыто: `internal/llm/ratelimit.go` |
| DPI/фильтр роутера режет API ИИ | Remote LLM Egress (§3.3): HTTPS к провайдеру с VPS, agent/tools локально | сделано (1.3.0) |
| «Агент на Linux» светится в tools | Loop и tools не переносить на VPS; egress только для LLM HTTP | заложено в §3.3.2 |
| DC IP / антифрод провайдера | Не обещать residential; стабильный egress, без mid-session IP flip | ограничение зафиксировано в §3.3.5–3.3.6 |
| Утечка API key на VPS | Целевой режим CONNECT/forward без terminate TLS на daemon | §3.3.7 |
| Pilot видит весь стол и может жать что угодно | HUD, явный Start, takeover, `release_all`, кадры не в лог | заложено в §3.4 |
| «Нет интеграции под программу» | Универсальный HID + зрение, не плагин на продукт | требование §3.4 |
| Античит / ToS онлайн-игры | Не обходить; предупреждение; честный отказ | ограничение §3.4 |

---

## 13. Глоссарий

- **Provider** — HTTP-клиент к LLM API.
- **Tool** — функция, которую модель может вызвать.
- **Agent loop** — цикл model ↔ tools до финального ответа.
- **Workspace** — корневая папка открытого проекта.
- **Remote LLM Egress** — исходящий канал к API провайдеров через VPS; agent и tools остаются на локальном ПК (§3.3).
- **Egress daemon (`nc-egress`)** — процесс на Ubuntu VPS, принимающий туннель и открывающий HTTPS к allowlist API.
- **Full Remote Agent** — отвергнутая модель, где loop крутится на VPS (для обхода DPI не нужна и ломает Windows-лицо).
- **Pilot** — runtime управления экраном: захват кадров, политика ИИ, ввод мыши и клавиатуры (§3.4).
- **HID** — клавиатура и мышь; полный набор действий человека за компьютером.
