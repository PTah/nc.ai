<!-- Edited by nc.ai 0.8.5.4 on new-admin-pc 2026-10-13 10:29:40 -->
<!-- Edited by nc.ai 1.3.7 on Papasha 2026-12-22 20:55:13 -->
# MCP-серверы для кода (NotCursor)

Как программа работает с пресетами Settings → MCP (с 0.8.5.1).

## Автоустановка

Кнопка пресета вызывает `ApplyMCPPreset`:

1. `EnsureInstalled` — pip / npm -g / uvx prefetch / npx (без глобальной установки).
2. Пишет сервер в `settings.json` → `mcpServers` (command, args, enabledTools).
3. Пробует `Start` (initialize + tools/list).
4. В agent loop tools попадают как `mcp__<id>__<tool>` только из **enabledTools**.

| Пресет | Откуда | Установка | Запуск |
|---|---|---|---|
| Codebase Memory | [npm](https://www.npmjs.com/package/codebase-memory-mcp) | `npm install -g codebase-memory-mcp` | `codebase-memory-mcp` |
| Code Review Graph | [PyPI](https://pypi.org/project/code-review-graph/) | `pip install --user code-review-graph` | `code-review-graph serve` |
| CodeGraph MCP | [npm `@agntk/codegraph-mcp`](https://www.npmjs.com/package/@agntk/codegraph-mcp) | не нужно (npx) | `npx -y @agntk/codegraph-mcp` |
| Cognee | [docs](https://docs.cognee.ai/cognee-mcp/mcp-local-setup) | кэш `uvx` | `uvx cognee-mcp@latest` |
| SpannerCG | [npm `@google-cloud/spannercg`](https://www.npmjs.com/package/@google-cloud/spannercg) | не нужно (npx) | `npx -y @google-cloud/spannercg serve --mcp` |

На машине нужны: **Node.js** (npm/npx), **Python 3.10+** (pip), **uv** (для Cognee).
Для SpannerCG нужен Node.js **22.16+** (в нём `node:sqlite`).

## SpannerCG локально (без Cloud Spanner)

SpannerCG умеет работать целиком локально: граф хранится в SQLite `.spannercg/` внутри проекта,
облако (`Cloud Spanner`) нужно только для общей базы команды.

1. Один раз в корне проекта: `npx -y @google-cloud/spannercg index .` — 10–20 с на средний репозиторий,
   создаёт `.spannercg/spannercg.db` (папку стоит добавить в `.gitignore`).
2. Пресет `SpannerCG` в Settings → MCP поднимает `serve --mcp`; файловый watcher дальше сам
   подтягивает изменения.
3. У сервера один инструмент — `spannercg_explore`: в один вызов отдаёт исходники нужных символов
   с номерами строк (`<n>\t<строка>`, как `read_file`), call path и blast radius. Вернувшийся
   исходник считается прочитанным, повторно читать файл не нужно.

Сервер ищет `.spannercg/` от своего рабочего каталога, поэтому MCP-серверы без явного `cwd` в
настройках запускаются из корня активной папки проекта (`ws.ActiveRoot()`), а при переключении
проекта такие сессии перезапускаются в новой папке.

## Порядок для агента

Системный промпт (если есть MCP tools) + подсказки пресетов:

1. Индекс / build графа (если ещё нет).
2. Запрос к графу / памяти (`search_graph`, `query_graph_tool`, …).
3. `read_file` по найденным путям.
4. `apply_patch` / правки.
5. Широкий `grep` — только если граф не помог.

Не встраиваем embeddings/Joern в ядро NotCursor — только внешний процесс MCP.
