// Edited by nc.ai 1.2.13 on Papasha 2026-11-14 22:55:00
// Edited by nc.ai 0.8.5.2 on macbook 2026-10-12 20:40:28
// Edited by nc.ai 0.8.5.4 on new-admin-pc 2026-10-13 10:04:30
// Edited by nc.ai 0.8.5.6 on macbook 2026-10-13 21:42:31
// Edited by nc.ai 0.8.6.3 on Papasha 2026-10-16 14:15:46
// Edited by nc.ai 0.8.7.7 on macbook 2026-10-16 22:21:12
// Edited by nc.ai 0.8.8.0 on new-admin-pc 2026-10-19 08:01:34
// Edited by nc.ai 1.0.0 on Papasha 2026-10-31 10:38:44
// Edited by nc.ai 1.0.6 on new-admin-pc 2026-11-02 10:31:10
// Edited by nc.ai 1.1.10 on macbook 2026-11-08 21:13:24
// Edited by nc.ai 1.1.15 on new-admin-pc 2026-11-11 10:48:51
// Edited by nc.ai 1.1.15 on macbook 2026-11-11 21:30:05
// Edited by nc.ai 1.1.17 on new-admin-pc 2026-11-12 09:48:50
// Edited by nc.ai 1.2.4 on macbook 2026-11-12 20:10:09
// Edited by nc.ai 1.2.10 on Papasha 2026-11-14 11:17:59
// Edited by nc.ai 1.3.7 on macbook 2026-12-20 21:22:03
// Edited by nc.ai 1.3.7 on Papasha 2026-12-22 20:53:45
package main

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	stdruntime "runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"notcursor.ai/app/internal/agent"
	"notcursor.ai/app/internal/appmeta"
	"notcursor.ai/app/internal/chatstore"
	"notcursor.ai/app/internal/chime"
	"notcursor.ai/app/internal/config"
	"notcursor.ai/app/internal/costing"
	"notcursor.ai/app/internal/dockicon"
	"notcursor.ai/app/internal/egress"
	"notcursor.ai/app/internal/fsx"
	"notcursor.ai/app/internal/gitrepo"
	"notcursor.ai/app/internal/gitx"
	"notcursor.ai/app/internal/llm"
	"notcursor.ai/app/internal/llm/providers/anthropic"
	"notcursor.ai/app/internal/llm/providers/deepseek"
	"notcursor.ai/app/internal/llm/providers/kimi"
	"notcursor.ai/app/internal/llm/providers/local"
	"notcursor.ai/app/internal/llm/providers/openrouter"
	"notcursor.ai/app/internal/llm/providers/qwen"
	"notcursor.ai/app/internal/llm/providers/yandex"
	"notcursor.ai/app/internal/llm/providers/zai"
	"notcursor.ai/app/internal/mcp"
	"notcursor.ai/app/internal/netx"
	"notcursor.ai/app/internal/pilot"
	"notcursor.ai/app/internal/projindex"
	"notcursor.ai/app/internal/projmem"
	"notcursor.ai/app/internal/providernews"
	"notcursor.ai/app/internal/redact"
	"notcursor.ai/app/internal/rules"
	"notcursor.ai/app/internal/shell"
	"notcursor.ai/app/internal/sshx"
	"notcursor.ai/app/internal/tools"
	"notcursor.ai/app/internal/update"
	"notcursor.ai/app/internal/workspace"
)

// App is the Wails-bound application façade.
type App struct {
	ctx context.Context

	cfg   *config.Store
	ws    *workspace.Manager
	tools *tools.Registry
	mcp   *mcp.Manager
	pilot *pilot.Runtime
	// pilotMu защищает ленивое создание a.pilot: UI и инструменты агента
	// могут прийти одновременно, второй Runtime означал бы второй HUD.
	pilotMu sync.Mutex
	llm   llm.Provider
	chats *chatstore.Store

	mu      sync.Mutex
	rulesMu sync.RWMutex
	cancels map[string]context.CancelFunc
	runGens map[string]uint64
	// cloneMu / cloneCancel — активный CloneRepo; CancelClone обрывает git/HTTP.
	cloneMu        sync.Mutex
	cloneCancel    context.CancelFunc
	cloneCancelGen uint64
	// activeRuns — сессии с идущими прогонами (число = сколько параллельных
	// дорожек работает в сессии); зеркалится в running.json, чтобы build.sh не
	// перезапускал клиент посреди работы.
	runMarkerLock sync.Mutex
	activeRuns    map[string]int
	// runProjects — проект прогона (key: sessionID+"/"+runID). Events несут его
	// в UI, чтобы вопрос/ответ из другого проекта можно было показать в его чате.
	runProjects map[string]string
	// steerChans — канал «вслед» каждого активного прогона (key: sessionID+"/"+runID).
	// lastRunKey — последний активный runKey по сессии: куда SteerRun шлёт сообщение.
	steerChans map[string]chan llm.Message
	lastRunKey map[string]string
	// runActive is true while an agent run is in flight: the local health probe
	// must not send its own generation and compete for the model slot.
	runActive bool
	// updMu guards the last successful update check (см. cachedUpdate).
	updMu   sync.Mutex
	updInfo update.Info
	updAt   time.Time
	// updateSeenMu/lastUpdateVersion — чтобы фоновая перепроверка не показывала
	// одну и ту же плашку об обновлении каждые полчаса.
	updateSeenMu      sync.Mutex
	lastUpdateVersion string
	// priceNoticeSeen remembers the last failure notice per provider: a flaky
	// price endpoint should not repeat the same line in the chat.
	priceNoticeMu   sync.Mutex
	priceNoticeSeen map[string]priceNoticeMemo
	// deepSeekRetireNoticed guards the one-time chat notice about V4 Pro retirement.
	deepSeekRetireNoticed bool
	// startupNotice explains why the app (re)started; empty for a clean start.
	startupNotice map[string]any
	// sessionStickyModel keeps the last non-vision Auto model per chat session
	// so consecutive turns reuse one provider cache namespace.
	sessionStickyModel map[string]string
	approveMu          sync.Mutex
	pendingApprove     map[string]chan bool // key: sessionID+"/"+callID
	pendingApproveName map[string]string    // same key -> tool name
	pendingAsk         map[string]chan string
	// allowTools — «разрешить и не спрашивать»: инструменты, которые больше не
	// подтверждаем ни в одном чате/проекте (ключ — имя инструмента). Список
	// лежит в settings.json и переживает перезапуск; сбрасывается, когда
	// подтверждения снова включают в Settings.
	allowTools map[string]bool
	sessionID  string
	history    []llm.Message
	term       *shell.Session
	sshDir     string

	ideMu   sync.Mutex
	ideFile string
	ideLine int

	cursorRules rules.Bundle

	zaiBalMu sync.Mutex
	zaiBal   zai.AccountBalance

	orBalMu sync.Mutex
	orBal   openrouter.AccountBalance

	dsBalMu sync.Mutex
	dsBal   deepseek.AccountBalance

	kimiBalMu sync.Mutex
	kimiBal   kimi.AccountBalance

	// netMu guards the LLM connection-drop counters (Settings → Network).
	netMu        sync.Mutex
	netDrops     int
	netLastDrop  string
	netLastDropA time.Time

	// draftMu guards the composer drafts file (неотправленный текст на сессию).
	draftMu sync.Mutex
}

func NewApp() *App {
	return &App{
		cfg:                config.NewStore(),
		ws:                 workspace.NewManager(),
		history:            []llm.Message{},
		cancels:            map[string]context.CancelFunc{},
		runGens:            map[string]uint64{},
		runProjects:        map[string]string{},
		steerChans:         map[string]chan llm.Message{},
		lastRunKey:         map[string]string{},
		sessionStickyModel: map[string]string{},
		pendingApprove:     map[string]chan bool{},
		pendingApproveName: map[string]string{},
		pendingAsk:         map[string]chan string{},
		allowTools:         map[string]bool{},
	}
}

// reloadAllowedTools подтягивает «разрешить и не спрашивать» из settings.json:
// список живёт на диске, поэтому не сбрасывается при перезапуске приложения.
func (a *App) reloadAllowedTools() {
	names := a.cfg.AllowedToolNames()
	a.approveMu.Lock()
	a.allowTools = make(map[string]bool, len(names))
	for _, name := range names {
		if name = strings.TrimSpace(name); name != "" {
			a.allowTools[name] = true
		}
	}
	a.approveMu.Unlock()
}

// setRunActive отмечает, что идёт прогон агента: health-проба локального сервера
// в это время не должна слать свой generation и отбирать слот у модели.
func (a *App) setRunActive(on bool) {
	a.mu.Lock()
	a.runActive = on
	a.mu.Unlock()
}

func (a *App) runInFlight() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.runActive
}

// clearSessionStickyModels drops Auto-models session sticky so a manual model
// change (or new chat) is not overridden by the previous pick.
func (a *App) clearSessionStickyModels() {
	a.mu.Lock()
	a.sessionStickyModel = map[string]string{}
	a.mu.Unlock()
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Прошлый процесс не оставил прогонов: маркер мог остаться только при падении.
	a.clearStaleRunMarker()
	_ = a.cfg.Load()
	a.reloadAllowedTools()
	a.applyHTTPConfig()
	a.applyEgressConfig()
	a.detectStartupNotice()
	a.applyDeepSeekStartupDefaults()
	sshDir, err := a.cfg.SSHDir()
	if err == nil {
		a.sshDir = sshDir
	}
	if base, err := a.cfg.AppDataDir(); err == nil {
		a.chats, _ = chatstore.New(base)
	}
	a.tools = tools.NewRegistry(a.ws, a.sshDir)
	a.tools.SwitchProject = a.resolveProjectSwitch
	a.tools.CreateProject = a.createProjectForAgent
	a.tools.Chats = a.chats
	a.tools.Shell = shell.ResolveShell(a.cfg.Get().Shell)
	a.mcp = mcp.NewManager()
	a.ensurePilot()
	a.bindPilotTools()
	a.mcp.SetCredentialSource(mcpCredentialSource{cfg: a.cfg})
	a.mcp.OnEvent = func(msg string) { a.logAgentLine("mcp " + msg) }
	a.syncMCPFromConfig()
	a.tools.MCPCall = func(ctx context.Context, name, argsJSON string) (string, error) {
		if a.mcp == nil {
			return "", fmt.Errorf("MCP is not configured")
		}
		started := time.Now()
		out, err := a.mcp.Call(ctx, name, argsJSON)
		took := time.Since(started).Round(time.Millisecond)
		if err != nil {
			// Временные состояния сервера (нет индекса/графа) — не ошибка, а
			// пояснение для пользователя и подсказка модели построить индекс.
			if note, ok := mcp.NotReadyExplanation(err); ok {
				a.logAgentLine(fmt.Sprintf("mcp call %s: not-ready after %s: %v", name, took, err))
				return note, nil
			}
			a.logAgentLine(fmt.Sprintf("mcp call %s failed after %s: %v", name, took, err))
			return out, err
		}
		a.logAgentLine(fmt.Sprintf("mcp call %s ok in %s (%d chars)", name, took, len(out)))
		return out, nil
	}
	a.refreshProvider()
	// Drop legacy in-app Git passwords (auth is OS git / ~/.ssh now).
	if s := a.cfg.Get(); s.GitUsername != "" || s.GitPassword != "" {
		_ = a.cfg.SetGitAuth("", "")
	}

	for _, p := range a.cfg.Get().RecentProjects {
		a.restoreProject(p)
	}
	// Re-activate the project that was open when the app was closed, so the
	// chat shown on startup matches where the user left off.
	if last := a.cfg.LastProject(); last != "" {
		for _, p := range a.cfg.Get().RecentProjects {
			if p == last {
				a.restoreProject(p)
				break
			}
		}
	}
	a.loadRules()
	// Проект открыт — теперь у MCP-серверов без своего cwd есть рабочий каталог.
	a.syncMCPFromConfig()
	// Включённые MCP-серверы поднимаем сразу, а не на первом прогоне: к первому
	// заданию они уже готовы, и инструменты графа доступны с первого шага.
	if a.mcp != nil {
		a.mcp.EnsureStartedBackground()
	}
	costing.ApplyPersisted(a.cfg)
	a.applyUpdateSource()
	go a.priceRefreshLoop()
	go a.autoCheckUpdate()
	go a.backgroundLoop()
	// Список проектов поднимается из RecentProjects с дисковым I/O: фронтенд мог
	// запросить его, пока открыты ещё не все. Просим UI обновить сайдбар.
	runtime.EventsEmit(a.ctx, "projects:changed", nil)
}

// autoCheckUpdate — тихая проверка обновлений после старта. Сеть не должна
// задерживать запуск, а ошибки не показываем: пользователь всегда может
// проверить вручную («Settings → Проверить обновления»).
// RepoCheck — состояние репозитория проекта для фоновой проверки.
type RepoCheck struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Branch  string `json:"branch,omitempty"`
	Changed int    `json:"changed"`
	Ahead   int    `json:"ahead"`
	Behind  int    `json:"behind"`
	Err     string `json:"err,omitempty"`
}

// backgroundLoop — тихие фоновые проверки: новости провайдеров и репозитории
// проектов раз в 8 часов. Первые 2 минуты после старта не трогаем: пусть
// приложение поднимется и UI успеет загрузиться.
func (a *App) backgroundLoop() {
	select {
	case <-a.ctx.Done():
		return
	case <-time.After(2 * time.Minute):
	}
	// Первую проверку репозиториев делаем сразу после старта — она дешёвая и
	// не ходит в сеть; новости ждут своего 8-часового слота.
	a.backgroundRepoCheck()
	lastNews := time.Now()
	lastRepos := time.Now()
	lastUpdate := time.Now()
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-a.ctx.Done():
			return
		case now := <-ticker.C:
			// Перепроверка обновлений: локальное зеркало может быть недоступно
			// минуту-другую (VPN, Wi-Fi), и без повтора приложение остаётся на
			// GitHub до перезапуска.
			if now.Sub(lastUpdate) >= 30*time.Minute {
				lastUpdate = now
				a.checkUpdateAndNotify()
			}
			if now.Sub(lastNews) >= 8*time.Hour {
				lastNews = now
				a.backgroundNewsRefresh()
			}
			if now.Sub(lastRepos) >= 8*time.Hour {
				lastRepos = now
				a.backgroundRepoCheck()
			}
		}
	}
}

func (a *App) backgroundNewsRefresh() {
	if _, err := a.GetProviderNews(true); err == nil {
		runtime.EventsEmit(a.ctx, "news:updated", nil)
	}
}

func (a *App) backgroundRepoCheck() {
	for _, p := range a.ws.List() {
		if p.Workspace {
			// Путь рабочего пространства — служебный ключ, не репозиторий. Папки
			// из него проверяются, только если они сами открыты как проекты.
			continue
		}
		ch := checkRepo(p.Name, p.Path)
		if ch.Err != "" || ch.Behind <= 0 {
			continue
		}
		// Грязное дерево или свои коммиты не трогаем: автопул мог бы съесть
		// незакоммиченное или сделать merge.
		if ch.Changed > 0 || ch.Ahead > 0 {
			a.appendServiceMessage(p.Path, fmt.Sprintf(
				"Фоновая проверка: репозиторий «%s» отстаёт на %d коммитов, но есть локальные изменения/коммиты — автоматически не обновлял.",
				p.Name, ch.Behind))
			runtime.EventsEmit(a.ctx, "chat:updated", p.Path)
			continue
		}
		if err := pullRepo(p.Path); err != nil {
			a.appendServiceMessage(p.Path, fmt.Sprintf(
				"Фоновая проверка: не удалось обновить «%s» (%v).", p.Name, err))
			runtime.EventsEmit(a.ctx, "chat:updated", p.Path)
		}
		// Успешное обновление — молча: файлы подтянуты, «репо обновился» не пишем.
	}
}

// pullRepo — fast-forward обновление рабочей копии, скрыто и без интерактива.
func pullRepo(path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", path, "pull", "--ff-only", "--quiet")
	gitx.ConfigureCmd(cmd)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("%v: %s", err, msg)
		}
		return err
	}
	return nil
}

// appendServiceMessage добавляет служебную строку в активный чат проекта.
func (a *App) appendServiceMessage(projectPath, text string) {
	if a.chats == nil {
		return
	}
	b, err := a.chats.List(projectPath)
	if err != nil {
		return
	}
	sess, err := a.chats.Get(projectPath, b.ActiveID)
	if err != nil || sess == nil {
		return
	}
	items := sess.ItemsJSON
	if strings.TrimSpace(items) == "" {
		items = "[]"
	}
	var arr []json.RawMessage
	if err := json.Unmarshal([]byte(items), &arr); err != nil {
		return
	}
	msg, _ := json.Marshal(map[string]string{"kind": "system", "content": text})
	arr = append(arr, msg)
	raw, err := json.Marshal(arr)
	if err != nil {
		return
	}
	sess.ItemsJSON = string(raw)
	_ = a.chats.SaveSession(projectPath, sess)
}

// checkRepo подтягивает изменения (скрыто, без интерактивных запросов) и читает
// локальное состояние: ветка, изменения, ahead/behind по upstream.
func checkRepo(name, path string) RepoCheck {
	out := RepoCheck{Name: name, Path: path}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	fetch := exec.CommandContext(ctx, "git", "-C", path, "fetch", "--quiet")
	gitx.ConfigureCmd(fetch)
	fetch.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	_ = fetch.Run()

	status := exec.CommandContext(ctx, "git", "-C", path, "status", "--porcelain=v1", "-sb")
	gitx.ConfigureCmd(status)
	status.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	b, err := status.Output()
	if err != nil {
		out.Err = err.Error()
		return out
	}
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		if i == 0 && strings.HasPrefix(line, "## ") {
			head := strings.TrimPrefix(line, "## ")
			out.Branch = head
			if idx := strings.Index(head, " ["); idx >= 0 {
				out.Branch = head[:idx]
				rest := strings.Trim(head[idx+2:], "]")
				for _, part := range strings.Split(rest, ",") {
					part = strings.TrimSpace(part)
					if strings.HasPrefix(part, "ahead ") {
						out.Ahead, _ = strconv.Atoi(strings.TrimPrefix(part, "ahead "))
					}
					if strings.HasPrefix(part, "behind ") {
						out.Behind, _ = strconv.Atoi(strings.TrimPrefix(part, "behind "))
					}
				}
			}
			continue
		}
		out.Changed++
	}
	return out
}

func (a *App) autoCheckUpdate() {
	select {
	case <-time.After(4 * time.Second):
	case <-a.ctx.Done():
		return
	}
	a.checkUpdateAndNotify()
}

// checkUpdateAndNotify проверяет обновления и трогает UI только если появилась
// версия, о которой мы ещё не сообщали: фоновую перепроверку (раз в 30 минут)
// иначе пришлось бы показывать одной и той же плашкой.
//
// Сам перепровод нужен из-за локального зеркала: разовый обрыв маршрута до
// домашнего Gitea раньше оставлял приложение «на GitHub» до перезапуска.
func (a *App) checkUpdateAndNotify() {
	info := a.checkUpdate()
	if !info.Available {
		return
	}
	a.updateSeenMu.Lock()
	seen := a.lastUpdateVersion
	a.lastUpdateVersion = info.Latest
	a.updateSeenMu.Unlock()
	if seen == info.Latest {
		return
	}
	runtime.EventsEmit(a.ctx, "update:available", info)
}

// checkUpdate сверяет текущую версию с последним релизом: сначала со своего
// зеркала (если оно включено), иначе — с GitHub.
func (a *App) checkUpdate() update.Info {
	ctx, cancel := context.WithTimeout(a.ctx, 60*time.Second)
	defer cancel()
	info, _ := update.Check(ctx, appmeta.Version, stdruntime.GOOS, stdruntime.GOARCH)
	if info.MirrorError != "" {
		// Зеркало настроено, но ответ пришёл с GitHub: пишем причину, иначе
		// фолбэк не виден и медленное скачивание выглядит необъяснимым.
		a.logAgentLine(fmt.Sprintf("update mirror failed err=%s (source=%s)", info.MirrorError, info.Source))
	}
	if info.Source != "" {
		a.logAgentLine(fmt.Sprintf("update check source=%s latest=%s available=%t", info.Source, info.Latest, info.Available))
	}
	if info.Latest != "" {
		a.updMu.Lock()
		if info.Available {
			a.updInfo, a.updAt = info, time.Now()
		} else {
			// Свежая проверка сказала «нечего ставить» — прошлый «доступен
			// апдейт» больше не держим, иначе «Скачать» из старого баннера
			// переустановит то же самое.
			a.updInfo = update.Info{}
		}
		a.updMu.Unlock()
	}
	return info
}

// cachedUpdate — недавний (5 минут) успешный результат проверки. Нужен, чтобы
// установка не ходила в сеть второй раз: api.github.com из России то отвечает,
// то висит, и раньше «Скачать» падало на повторной проверке.
func (a *App) cachedUpdate() (update.Info, bool) {
	a.updMu.Lock()
	defer a.updMu.Unlock()
	if a.updInfo.Available && a.updInfo.AssetURL != "" && time.Since(a.updAt) < 5*time.Minute {
		return a.updInfo, true
	}
	return update.Info{}, false
}

// CheckUpdate — ручная проверка обновлений (кнопка в настройках).
func (a *App) CheckUpdate() update.Info { return a.checkUpdate() }

// LocalBuildHash — sha256 работающей сборки (коротко) — для диагностики в UI.
// Сравнивается с подписью <архив>.sha256 в релизе, поэтому перезаливка файла
// под тем же номером версии тоже видна как обновление.
func (a *App) LocalBuildHash() string {
	h := update.LocalExeHash()
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

// InstallUpdate скачивает и ставит обновление, после чего завершает приложение:
// подмену файлов и перезапуск делает отдельный процесс-подменщик, поэтому
// приложению обязательно надо выйти (иначе exe/.app останутся занятыми).
//
// Установка завершает приложение, а прогон агента живёт в этом же процессе:
// обновление во время работы обрывало его и теряло уже сгенерированный, но ещё
// не сохранённый ответ (в чате оставались только системные строки). Поэтому при
// живом прогоне установку не запускаем, а просим дождаться конца или нажать «Стоп».
func (a *App) InstallUpdate() error {
	info, ok := a.cachedUpdate()
	if !ok {
		info = a.checkUpdate()
	}
	if !info.Available {
		if info.Error != "" {
			return fmt.Errorf("не удалось проверить обновления (%s). Проверьте связь с GitHub или скачайте файл вручную: %s", info.Error, update.ReleasePage)
		}
		return fmt.Errorf("обновлений нет — установлена последняя версия (%s)", info.Current)
	}
	if busy := a.runningSessions(); len(busy) > 0 {
		return fmt.Errorf(
			"идёт прогон (%d шт.) — обновление остановит приложение, а вместе с ним и прогон: ответ будет потерян. Дождитесь завершения или нажмите «Стоп», затем повторите",
			len(busy),
		)
	}
	stage, err := update.Install(a.ctx, info, func(done, total int64) {
		runtime.EventsEmit(a.ctx, "update:progress", map[string]any{"done": done, "total": total})
	})
	if err != nil {
		return err
	}
	runtime.EventsEmit(a.ctx, "update:installing", map[string]any{
		"version": info.Latest,
		"stage":   stage,
	})
	// Даём интерфейсу показать «перезапускаю…», затем выходим.
	go func() {
		time.Sleep(1500 * time.Millisecond)
		runtime.Quit(a.ctx)
	}()
	return nil
}

// runningSessions returns the ids of sessions that have a live agent run right now.
// activeRuns живёт под runMarkerLock (markRunStart/markRunEnd) — раньше здесь
// брался a.mu, то есть карта читалась не под тем замком: проверка «идёт работа»
// могла увидеть пустой список и не предупредить перед выходом.
func (a *App) runningSessions() []string {
	if a == nil {
		return nil
	}
	a.runMarkerLock.Lock()
	defer a.runMarkerLock.Unlock()
	out := make([]string, 0, len(a.activeRuns))
	for sid, n := range a.activeRuns {
		if n > 0 {
			out = append(out, sid)
		}
	}
	return out
}

// applyDeepSeekStartupDefaults: DeepSeek → flash model + Auto-Models on.
func (a *App) applyDeepSeekStartupDefaults() {
	if a.cfg.Provider() != config.ProviderDeepSeek {
		return
	}
	_ = a.cfg.SetDeepSeekModel("deepseek-flash")
	_ = a.cfg.SetAutoModels(true)
}

func (a *App) domReady(ctx context.Context) {
	a.noticeDeepSeekProRetired()
	s := a.cfg.Get()
	if s.WindowMaximised {
		runtime.WindowMaximise(ctx)
	} else if s.WindowPosSet {
		runtime.WindowSetPosition(ctx, s.WindowX, s.WindowY)
	}
	// Страховка от гонки со startup: список проектов мог ещё догружаться, когда
	// фронтенд запросил его впервые. Пусть UI перечитает.
	runtime.EventsEmit(a.ctx, "projects:changed", nil)
}

// noticeDeepSeekProRetired tells the chat once per launch that V4 Pro is retired.
func (a *App) noticeDeepSeekProRetired() {
	if a.deepSeekRetireNoticed || !appmeta.DeepSeekProRetired(time.Now()) {
		return
	}
	a.deepSeekRetireNoticed = true
	a.emit(agent.Event{Type: "notice", Content: "Система: DeepSeek V4 Pro выведена из эксплуатации — доступны V4 Flash и V4 Flash Vision; запросы Pro тарифицируются как Flash"})
}

func (a *App) saveWindowGeometry() {
	if a.ctx == nil || a.cfg == nil {
		return
	}
	w, h := runtime.WindowGetSize(a.ctx)
	x, y := runtime.WindowGetPosition(a.ctx)
	max := runtime.WindowIsMaximised(a.ctx)
	_ = a.cfg.SetWindowGeometry(w, h, x, y, max)
}

// priceRefreshLoop loads persisted sheets, then refreshes when due:
// DeepSeek and OpenRouter at most once per Beijing day after 13:05 Beijing;
// Z.ai weekly. The loop checks every 15 minutes.
func (a *App) priceRefreshLoop() {
	costing.ApplyPersisted(a.cfg)
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	a.emitPriceNotices(costing.RefreshIfDue(ctx, a.cfg, false))
	t := time.NewTicker(15 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.emitPriceNotices(costing.RefreshIfDue(context.Background(), a.cfg, false))
		}
	}
}

// priceNoticeRepeat suppresses identical failure notices: one flaky endpoint
// must not paint the same line in the chat every 15 minutes.
const priceNoticeRepeat = 6 * time.Hour

// priceNoticeMemo is the last failure notice emitted for a provider.
type priceNoticeMemo struct {
	text string
	at   time.Time
}

// priceNotice builds a chat system notice for a price check result. The raw Go
// error goes through costing.DescribeFetchError, and when the price sheet is
// still there from an earlier day the notice says which day is in use.
func priceNotice(provider string, updated bool, errMsg string, pricesFrom time.Time) string {
	switch {
	case errMsg != "":
		msg := fmt.Sprintf("Система: проверка цен %s не прошла — %s", provider, costing.DescribeFetchError(errMsg))
		if !pricesFrom.IsZero() {
			msg += fmt.Sprintf(". Расчёт идёт по прайсу от %s", pricesFrom.Local().Format("02.01.2006 15:04:05"))
		}
		return msg
	case updated:
		return fmt.Sprintf("Система: проверка цен %s выполнена — обновлено", provider)
	default:
		return fmt.Sprintf("Система: проверка цен %s выполнена — без изменений", provider)
	}
}

// reportPriceCheck emits one notice per provider check.
func (a *App) reportPriceCheck(provider string, updated bool, errMsg string, pricesFrom time.Time) {
	text := priceNotice(provider, updated, errMsg, pricesFrom)
	if errMsg == "" {
		a.forgetPriceNotice(provider)
	} else if !a.priceNoticeMayRepeat(provider, text) {
		return
	}
	a.emit(agent.Event{Type: "notice", Content: text})
}

func (a *App) priceNoticeMayRepeat(provider, text string) bool {
	a.priceNoticeMu.Lock()
	defer a.priceNoticeMu.Unlock()
	if a.priceNoticeSeen == nil {
		a.priceNoticeSeen = map[string]priceNoticeMemo{}
	}
	if prev, ok := a.priceNoticeSeen[provider]; ok && prev.text == text && time.Since(prev.at) < priceNoticeRepeat {
		return false
	}
	a.priceNoticeSeen[provider] = priceNoticeMemo{text: text, at: time.Now()}
	return true
}

func (a *App) forgetPriceNotice(provider string) {
	a.priceNoticeMu.Lock()
	defer a.priceNoticeMu.Unlock()
	delete(a.priceNoticeSeen, provider)
}

func (a *App) emitPriceNotices(r costing.RefreshResult) {
	if r.DeepSeekChecked {
		a.reportPriceCheck("DeepSeek", r.DeepSeekUpdated, r.DeepSeekErr, a.cfg.DeepSeekPricesCheckedAt())
	}
	if r.ZaiChecked {
		a.reportPriceCheck("z.ai", r.ZaiUpdated, r.ZaiErr, a.cfg.ZaiPricesCheckedAt())
	}
	if r.OpenRouterChecked {
		a.reportPriceCheck("OpenRouter", r.OpenRouterUpdated, r.OpenRouterErr, a.cfg.OpenRouterPricesCheckedAt())
	}
}

// RefreshProviderPrices forces a re-fetch of DeepSeek + Z.ai + OpenRouter price data.
func (a *App) RefreshProviderPrices() map[string]any {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	r := costing.RefreshIfDue(ctx, a.cfg, true)
	a.emitPriceNotices(r)
	return map[string]any{
		"deepseekChecked":   r.DeepSeekChecked,
		"deepseekUpdated":   r.DeepSeekUpdated,
		"deepseekError":     r.DeepSeekErr,
		"zaiChecked":        r.ZaiChecked,
		"zaiUpdated":        r.ZaiUpdated,
		"zaiError":          r.ZaiErr,
		"openrouterChecked": r.OpenRouterChecked,
		"openrouterUpdated": r.OpenRouterUpdated,
		"openrouterError":   r.OpenRouterErr,
	}
}

func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	a.ctx = ctx
	// Если идёт прогон или в поле ввода остался неотправленный текст — спросить,
	// а не закрывать молча: это выглядит как «вылет» и теряет набранное
	// (инцидент 13.10.2026 21:48:16).
	if a.confirmExitIfBusy() {
		return true
	}
	a.prepareExit(ctx)
	return false
}

// RequestExit — пункт меню «Exit»: выходим через runtime.Quit, чтобы выход
// проходил OnBeforeClose. Тот спрашивает про активный прогон и неотправленный
// текст и только после подтверждения гасит приложение — иначе «Выход» молча
// обрывал работу и терял ещё не сохранённый ответ.
func (a *App) RequestExit() {
	if a.ctx == nil {
		return
	}
	runtime.Quit(a.ctx)
}

// confirmExitIfBusy спрашивает подтверждение, если идёт прогон или в поле ввода
// есть неотправленный текст. Возвращает true, если пользователь отменил выход.
func (a *App) confirmExitIfBusy() bool {
	runs := len(a.runningSessions())
	hasDraft := a.hasPendingDraft()
	if runs == 0 && !hasDraft {
		return false
	}
	var msg string
	switch {
	case runs > 0 && hasDraft:
		msg = fmt.Sprintf("Идёт работа (%d прогон(а)) и в поле ввода есть неотправленный текст. Если выйти сейчас, прогон оборвётся, а недописанный ответ и шаги инструментов будут потеряны. Всё равно выйти?", runs)
	case runs > 0:
		msg = fmt.Sprintf("Идёт работа (%d прогон(а)). Если выйти сейчас, прогон оборвётся, а недописанный ответ и шаги инструментов будут потеряны. Всё равно выйти?", runs)
	default:
		msg = "В поле ввода есть неотправленный текст. Если выйти сейчас, он пропадёт. Всё равно выйти?"
	}
	// Нативный диалог закрытия тоже «вопрос» — даём UI сигнал проиграть
	// звук внимания (тот же «лопнувший пузырь», что и у остальных вопросов).
	runtime.EventsEmit(a.ctx, "ask:sound")
	res, err := runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
		Type:          runtime.QuestionDialog,
		Title:         "NotCursor",
		Message:       msg,
		Buttons:       []string{"Выйти", "Отмена"},
		DefaultButton: "Отмена",
		CancelButton:  "Отмена",
	})
	return err != nil || res != "Выйти"
}

// prepareExit — пометить прерванные ответы и остановить фоновую работу до
// отмены прогонов, затем сохранить состояние. Без этого маркер уже пуст и в
// транскрипте останется молча обрезанный ответ.
func (a *App) prepareExit(ctx context.Context) {
	a.markInterruptedRuns()
	a.stopBackgroundWork()
	_ = a.cfg.SetRunState(appmeta.Version, true)
	a.saveWindowGeometry()
	a.saveLastProject()
}

// composerDraftsPath — файл с неотправленными текстами (по сессии).
func (a *App) composerDraftsPath() (string, error) {
	dir, err := a.cfg.AppDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "composer-drafts.json"), nil
}

func (a *App) readComposerDrafts() map[string]string {
	m := map[string]string{}
	path, err := a.composerDraftsPath()
	if err != nil {
		return m
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return m
	}
	_ = json.Unmarshal(data, &m)
	return m
}

// SaveComposerDraft сохраняет неотправленный текст сессии, чтобы закрытие или
// перезапуск приложения не теряли набранное. Пустой текст удаляет черновик.
func (a *App) SaveComposerDraft(sessionID, text string) error {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil
	}
	text = strings.TrimSpace(text)
	a.draftMu.Lock()
	defer a.draftMu.Unlock()
	m := a.readComposerDrafts()
	if text == "" {
		delete(m, sessionID)
	} else {
		const maxDraft = 200_000
		if len(text) > maxDraft {
			text = text[:maxDraft]
		}
		m[sessionID] = text
	}
	path, err := a.composerDraftsPath()
	if err != nil {
		return err
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return fsx.WriteFileAtomic(path, data, 0o600)
}

// ComposerDrafts отдаёт сохранённые черновики — фронт восстанавливает их при старте.
func (a *App) ComposerDrafts() map[string]string {
	a.draftMu.Lock()
	defer a.draftMu.Unlock()
	return a.readComposerDrafts()
}

// hasPendingDraft — есть ли хоть один неотправленный текст.
func (a *App) hasPendingDraft() bool {
	a.draftMu.Lock()
	defer a.draftMu.Unlock()
	for _, t := range a.readComposerDrafts() {
		if strings.TrimSpace(t) != "" {
			return true
		}
	}
	return false
}

func (a *App) shutdown(ctx context.Context) {
	a.ctx = ctx
	a.markInterruptedRuns()
	a.stopBackgroundWork()
	_ = a.cfg.SetRunState(appmeta.Version, true)
	a.saveWindowGeometry()
	a.saveLastProject()
}

// stopBackgroundWork гасит фоновые команды агента и интерактивный терминал:
// иначе после закрытия окна в системе остаются висеть сборки и серверы.
func (a *App) stopBackgroundWork() {
	if a.tools != nil && a.tools.Jobs != nil {
		a.tools.Jobs.KillAll()
	}
	if a.mcp != nil {
		a.mcp.CloseAll()
	}
	a.stopPilot()
	a.StopTerminal()
}

// syncMCPFromConfig переписывает конфиги MCP в менеджер. Stdio-серверу без
// своего cwd подставляется корень активной папки проекта: серверы, привязанные
// к каталогу (SpannerCG ищет .spannercg/ от рабочего каталога), должны видеть
// проект, а не папку, из которой запущено приложение.
func (a *App) syncMCPFromConfig() {
	if a.mcp == nil || a.cfg == nil {
		return
	}
	raw := a.cfg.MCPServers()
	root := a.mcpWorkspaceRoot()
	prevCWD := map[string]string{}
	for _, c := range a.mcp.Configs() {
		prevCWD[c.ID] = c.CWD
	}
	var restart []string
	running := map[string]bool{}
	for _, id := range a.mcp.RunningIDs() {
		running[id] = true
	}
	cfgs := make([]mcp.ServerConfig, 0, len(raw))
	for _, s := range raw {
		implicit := strings.TrimSpace(s.CWD) == "" && !strings.EqualFold(s.Transport, "http")
		if implicit && prevCWD[s.ID] != root {
			// Рабочий каталог по умолчанию сменился вместе с проектом: сессию
			// со старым cwd гасим и поднимаем заново уже в новой папке.
			if running[s.ID] {
				restart = append(restart, s.ID)
			}
			_ = a.mcp.Stop(s.ID)
		}
		cwd := s.CWD
		if implicit && root != "" {
			cwd = root
		}
		cfgs = append(cfgs, mcp.ServerConfig{
			ID: s.ID, Label: s.Label, Enabled: s.Enabled, Transport: s.Transport,
			Command: s.Command, Args: s.Args, Env: s.Env, CWD: cwd,
			URL: s.URL, Headers: s.Headers, ClientID: s.ClientID, AllowPrivate: s.AllowPrivate,
			TimeoutSec: s.TimeoutSec, EnabledTools: s.EnabledTools,
		})
	}
	a.mcp.SetConfigs(cfgs)
	if len(restart) > 0 {
		a.mcp.StartBackground(restart)
	}
}

// mcpWorkspaceRoot — каталог проекта, который получают MCP-серверы без своего cwd.
func (a *App) mcpWorkspaceRoot() string {
	if a.ws == nil {
		return ""
	}
	if root, err := a.ws.ActiveRoot(); err == nil && root != "" {
		return root
	}
	root, _ := a.ws.PrimaryRoot()
	return root
}

func cfgMCPFromMCP(c mcp.ServerConfig) config.MCPServerSettings {
	c.Normalize()
	return config.MCPServerSettings{
		ID: c.ID, Label: c.Label, Enabled: c.Enabled, Transport: c.Transport,
		Command: c.Command, Args: c.Args, Env: c.Env, CWD: c.CWD,
		URL: c.URL, Headers: c.Headers, ClientID: c.ClientID, AllowPrivate: c.AllowPrivate,
		TimeoutSec: c.TimeoutSec, EnabledTools: c.EnabledTools,
	}
}

// mcpCredentialSource — адаптер хранилища секретов (keychain / Credential
// Manager) для OAuth-токенов MCP. В settings.json токены не попадают.
type mcpCredentialSource struct{ cfg *config.Store }

func (s mcpCredentialSource) LoadMCPOAuth(id string) (mcp.Credentials, bool) {
	raw := strings.TrimSpace(s.cfg.MCPOAuthSecret(id))
	if raw == "" {
		return mcp.Credentials{}, false
	}
	var c mcp.Credentials
	if err := json.Unmarshal([]byte(raw), &c); err != nil || c.AccessToken == "" {
		return mcp.Credentials{}, false
	}
	return c, true
}

func (s mcpCredentialSource) SaveMCPOAuth(id string, c mcp.Credentials) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return s.cfg.SetMCPOAuthSecret(id, string(raw))
}

func (s mcpCredentialSource) ClearMCPOAuth(id string) error {
	return s.cfg.SetMCPOAuthSecret(id, "")
}

// StartMCPLogin проводит OAuth-вход для hosted MCP-сервера: открывает браузер,
// ждёт редирект на локальный порт, сохраняет токен в секреты и перезапускает
// сервер. Возвращает человекочитаемый статус для UI.
func (a *App) StartMCPLogin(serverID string) (string, error) {
	cfg, ok := a.mcpConfig(serverID)
	if !ok {
		return "", fmt.Errorf("MCP-сервер %q не найден", serverID)
	}
	if strings.EqualFold(cfg.Transport, "stdio") {
		return "", fmt.Errorf("MCP-сервер %q локальный (stdio) — вход по OAuth ему не нужен", serverID)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	if _, err := mcp.AuthorizeServer(ctx, cfg, mcpCredentialSource{cfg: a.cfg}, mcp.AuthOptions{
		OpenURL: func(u string) error {
			if a.ctx == nil {
				return fmt.Errorf("окно приложения ещё не готово")
			}
			runtime.BrowserOpenURL(a.ctx, u)
			return nil
		},
	}); err != nil {
		a.logAgentLine("mcp oauth: " + err.Error())
		return "", err
	}
	restartCtx, cancelStart := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancelStart()
	if _, err := a.mcp.Start(restartCtx, serverID); err != nil {
		return "токен сохранён, но сервер не поднялся", nil
	}
	return "подключено", nil
}

// MCPAuthStatus сообщает, есть ли для сервера сохранённый OAuth-токен.
func (a *App) MCPAuthStatus(serverID string) bool {
	raw := strings.TrimSpace(a.cfg.MCPOAuthSecret(serverID))
	return raw != ""
}

// MCPLogoutOAuth удаляет сохранённый токен сервера (выход).
func (a *App) MCPLogoutOAuth(serverID string) error {
	if err := a.cfg.SetMCPOAuthSecret(serverID, ""); err != nil {
		return err
	}
	a.mcp.Stop(serverID)
	return nil
}

// mcpConfig находит конфиг сервера по id в менеджере (там уже нормализованные).
func (a *App) mcpConfig(serverID string) (mcp.ServerConfig, bool) {
	for _, c := range a.mcp.Configs() {
		if c.ID == serverID {
			return c, true
		}
	}
	return mcp.ServerConfig{}, false
}

// GetMCPServers returns configured MCP servers (settings).
func (a *App) GetMCPServers() []config.MCPServerSettings {
	return a.cfg.MCPServers()
}

// SaveMCPServers persists the MCP registry and refreshes the manager.
func (a *App) SaveMCPServers(list []config.MCPServerSettings) error {
	if err := a.cfg.SetMCPServers(list); err != nil {
		return err
	}
	a.syncMCPFromConfig()
	return nil
}

// MCPStatuses returns live status cards for Settings → MCP.
func (a *App) MCPStatuses() []mcp.Status {
	if a.mcp == nil {
		return nil
	}
	a.syncMCPFromConfig()
	return a.mcp.Statuses()
}

// StartMCPServer starts one server (initialize + tools/list).
func (a *App) StartMCPServer(id string) (mcp.Status, error) {
	if a.mcp == nil {
		return mcp.Status{}, fmt.Errorf("MCP is not configured")
	}
	a.syncMCPFromConfig()
	// Explicit start from the UI: clear the crash-loop backoff, the human asked.
	a.mcp.ResetBackoff(id)
	return a.mcp.Start(a.ctx, id)
}

// StopMCPServer stops one server process.
func (a *App) StopMCPServer(id string) mcp.Status {
	if a.mcp == nil {
		return mcp.Status{ID: id, State: "stopped"}
	}
	return a.mcp.Stop(id)
}

// MCPPresets returns built-in coding MCP recipes (code-graph / memory).
func (a *App) MCPPresets() []mcp.Preset {
	return mcp.Presets()
}

// ApplyMCPPreset installs the package (pip/npm/uvx/npx), writes Settings → MCP
// and returns {servers, install}. Tools allowlist = SuggestedTools (user can trim).
func (a *App) ApplyMCPPreset(presetID string) (map[string]any, error) {
	p, ok := mcp.PresetByID(presetID)
	if !ok {
		return map[string]any{"servers": a.cfg.MCPServers()}, fmt.Errorf("unknown MCP preset %q", presetID)
	}
	ctx, cancel := context.WithTimeout(a.ctx, 6*time.Minute)
	defer cancel()
	cfg, inst, err := mcp.EnsureInstalled(ctx, presetID)
	if err != nil {
		return map[string]any{
			"servers": a.cfg.MCPServers(),
			"install": mcp.InstallResult{PresetID: presetID, OK: false, Message: err.Error()},
		}, err
	}
	if len(p.SuggestedTools) > 0 {
		cfg.EnabledTools = append([]string(nil), p.SuggestedTools...)
	}
	cfg.Enabled = true
	cfg.Label = p.Server.Label
	if cfg.Label == "" {
		cfg.Label = p.Label
	}
	srv := cfgMCPFromMCP(cfg)
	list := a.cfg.MCPServers()
	replaced := false
	for i := range list {
		if strings.EqualFold(list[i].ID, srv.ID) {
			list[i] = srv
			replaced = true
			break
		}
	}
	if !replaced {
		list = append(list, srv)
	}
	if err := a.SaveMCPServers(list); err != nil {
		return map[string]any{"servers": list, "install": inst}, err
	}
	// Best-effort probe so tools/list fills the UI card; sync allowlist to real names.
	if a.mcp != nil {
		if st, startErr := a.mcp.Start(ctx, srv.ID); startErr != nil {
			inst.Message = strings.TrimSpace(inst.Message + " · старт: " + startErr.Error())
		} else {
			if synced := syncEnabledTools(list, srv.ID, st.Tools, p.SuggestedTools); synced {
				_ = a.SaveMCPServers(list)
			}
			inst.Message = strings.TrimSpace(inst.Message + " · сервер запущен, tools в карточке")
		}
	}
	return map[string]any{
		"servers":   list,
		"install":   inst,
		"usageHint": p.UsageHint,
	}, nil
}

// syncEnabledTools keeps suggested names that exist on the server; if none match,
// enables up to 8 discovered tools so the agent can use the server immediately.
func syncEnabledTools(list []config.MCPServerSettings, id string, discovered, suggested []string) bool {
	have := map[string]bool{}
	for _, t := range discovered {
		have[t] = true
	}
	var keep []string
	for _, t := range suggested {
		if have[t] {
			keep = append(keep, t)
		}
	}
	if len(keep) == 0 {
		for i, t := range discovered {
			if i >= 8 {
				break
			}
			keep = append(keep, t)
		}
	}
	if len(keep) == 0 {
		return false
	}
	for i := range list {
		if strings.EqualFold(list[i].ID, id) {
			list[i].EnabledTools = keep
			return true
		}
	}
	return false
}

// InstallMCPPreset only downloads/resolves the binary (no settings change).
func (a *App) InstallMCPPreset(presetID string) (mcp.InstallResult, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 6*time.Minute)
	defer cancel()
	_, inst, err := mcp.EnsureInstalled(ctx, presetID)
	return inst, err
}

// mcpUsageHint collects UsageHint from presets whose servers are enabled AND
// actually running. A server that failed to start must not tell the model to
// use tools it doesn't have.
func (a *App) mcpUsageHint() string {
	live := map[string]bool{}
	if a.mcp != nil {
		for _, id := range a.mcp.RunningIDs() {
			live[id] = true
		}
	}
	var lines []string
	for _, s := range a.cfg.MCPServers() {
		if !s.Enabled || len(s.EnabledTools) == 0 || !live[s.ID] {
			continue
		}
		if p, ok := mcp.PresetByID(s.ID); ok && strings.TrimSpace(p.UsageHint) != "" {
			lines = append(lines, "- "+p.Label+": "+p.UsageHint)
		}
	}
	return strings.Join(lines, "\n")
}

// deployMarkerName is dropped by build.ps1 before a deploy restart, so the next
// launch can say "restart after deploy" instead of guessing "crash".
const deployMarkerName = "deploy.marker"

// detectStartupNotice figures out why we are starting and marks the run as
// in-flight. A deploy marker wins, then a version change ("update"), then a
// previous run that never reached shutdown/beforeClose (crash / killed).
func (a *App) detectStartupNotice() {
	s := a.cfg.Get()
	prev := strings.TrimSpace(s.LastRunVersion)
	isDeploy := a.takeDeployMarker()
	switch {
	case isDeploy:
		notice := map[string]any{"reason": "deploy", "toVersion": appmeta.Version}
		if prev != "" && prev != appmeta.Version {
			notice["fromVersion"] = prev
		}
		a.startupNotice = notice
	case prev != "" && prev != appmeta.Version:
		a.startupNotice = map[string]any{
			"reason":      "update",
			"fromVersion": prev,
			"toVersion":   appmeta.Version,
		}
	case prev != "" && !s.CleanExit:
		a.startupNotice = map[string]any{
			"reason":    "unclean",
			"toVersion": appmeta.Version,
		}
	}
	_ = a.cfg.SetRunState(appmeta.Version, false)
}

// takeDeployMarker consumes (and removes) the deploy marker left by build.ps1.
func (a *App) takeDeployMarker() bool {
	base, err := a.cfg.AppDataDir()
	if err != nil {
		return false
	}
	marker := filepath.Join(base, deployMarkerName)
	if _, err := os.Stat(marker); err != nil {
		return false
	}
	_ = os.Remove(marker)
	return true
}

// StartupNotice reports why the app (re)started — empty map for a clean start.
// The UI shows it once as a banner: "update 0.6.23 → 0.6.24" or "unclean exit".
func (a *App) StartupNotice() map[string]any {
	if a.startupNotice == nil {
		return map[string]any{}
	}
	return a.startupNotice
}

func (a *App) saveLastProject() {
	if root, err := a.ws.ActiveRoot(); err == nil && root != "" {
		_ = a.cfg.SetLastProject(root)
	}
}

func (a *App) refreshProvider() {
	a.llm = a.buildProviderFor(a.cfg.Provider(), a.cfg.ActiveModel())
}

// buildProviderFor собирает клиент провайдера из настроек, не трогая a.llm:
// нужен и для глобального провайдера, и для провайдера конкретного чата.
func (a *App) buildProviderFor(provider, model string) llm.Provider {
	key := a.cfg.APIKey(provider)
	switch {
	case provider == config.ProviderZAI:
		if model == "" {
			model = zai.DefaultModel
		}
		return zai.NewWithBaseURL(key, model, zai.BaseURLFor(a.cfg.ZaiEndpoint()))
	case provider == config.ProviderOpenRouter:
		if model == "" {
			model = openrouter.DefaultModel
		}
		return openrouter.New(key, model)
	case provider == config.ProviderQwen:
		if model == "" {
			model = qwen.DefaultModel
		}
		return qwen.NewWithBaseURL(key, model, a.cfg.QwenBaseURL())
	case provider == config.ProviderKimi:
		if model == "" {
			model = kimi.DefaultModel
		}
		return kimi.New(key, model)
	case provider == config.ProviderYandex:
		if model == "" {
			model = yandex.DefaultModel
		}
		return yandex.New(key, a.cfg.YandexFolderID(), model)
	case config.IsLocalProvider(provider):
		epID := config.LocalEndpointID(provider)
		ep, ok := a.cfg.LocalEndpointByID(epID)
		if ok && config.EndpointProtocol(ep.Protocol) == config.ProtocolAnthropic {
			// Профиль на Anthropic Messages API: api.anthropic.com или роутер
			// бесплатного тарифа (Selora, Atria) с /v1/messages.
			return anthropic.New(ep.BaseURL, key, model)
		}
		c := local.New(a.cfg.LocalBaseURL(), key, model)
		if ok {
			c.SetNumCtx(ep.NumCtx)
			c.SetReasoningEffort(ep.ReasoningEffort)
		}
		return c
	default:
		if model == "" {
			model = deepseek.DefaultModel
		}
		return deepseek.New(key, model)
	}
}

// runMarkerPath — файл со списком активных прогонов (для build.sh и для
// «сиротских» маркеров после падения приложения).
func runMarkerPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "NotCursor", "running.json"), nil
}

func (a *App) runMarkerMu() *sync.Mutex {
	return &a.runMarkerLock
}

// markRunStart отмечает, что в сессии идёт прогон.
func (a *App) markRunStart(sid string) {
	a.runMarkerMu().Lock()
	defer a.runMarkerMu().Unlock()
	if a.activeRuns == nil {
		a.activeRuns = map[string]int{}
	}
	a.activeRuns[sid]++
	a.writeRunMarker()
}

// markRunEnd снимает отметку (одну параллельную дорожку) и удаляет файл,
// когда прогонов в сессии не осталось.
func (a *App) markRunEnd(sid string) {
	a.runMarkerMu().Lock()
	defer a.runMarkerMu().Unlock()
	if a.activeRuns[sid] <= 1 {
		delete(a.activeRuns, sid)
	} else {
		a.activeRuns[sid]--
	}
	a.writeRunMarker()
}

// writeRunMarker вызывается под runMarkerLock.
func (a *App) writeRunMarker() {
	path, err := runMarkerPath()
	if err != nil {
		return
	}
	if len(a.activeRuns) == 0 {
		_ = os.Remove(path)
		return
	}
	ids := make([]string, 0, len(a.activeRuns))
	for id := range a.activeRuns {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	raw, err := json.MarshalIndent(map[string]any{
		"pid":      os.Getpid(),
		"started":  time.Now().Format(time.RFC3339),
		"sessions": ids,
	}, "", "  ")
	if err != nil {
		return
	}
	_ = fsx.WriteFileAtomic(path, append(raw, '\n'), 0o600)
}

// clearStaleRunMarker убирает маркер прошлого процесса: при старте прогонов нет.
// Если приложение упало посреди прогона, обрезанный ответ в транскрипте надо
// пометить — иначе он выглядит как обычный законченный.
func (a *App) clearStaleRunMarker() {
	if path, err := runMarkerPath(); err == nil {
		a.markSessionsInterrupted(markerSessions(path))
		_ = os.Remove(path)
	}
	a.runMarkerLock.Lock()
	a.activeRuns = map[string]int{}
	a.runMarkerLock.Unlock()
}

// interruptedNotice — заметка в транскрипте, когда прогон оборвался из-за
// закрытия приложения (хвост ответа мог не дойти).
const interruptedNotice = "⚠️ Ответ прерван закрытием приложения — напишите «продолжи», чтобы дописать."

// appendMCPNotice добавляет системную заметку в конец транскрипта сессии
// (аналог appendInterruptedNotice, но с произвольным текстом и идемпотентно).
func (a *App) appendMCPNotice(sid, text string) {
	if a.chats == nil || strings.TrimSpace(text) == "" {
		return
	}
	project, err := a.chats.FindProject(sid)
	if err != nil || project == "" {
		return
	}
	sess, err := a.chats.Get(project, sid)
	if err != nil || sess == nil {
		return
	}
	updated, changed := appendSystemNotice(sess.ItemsJSON, text)
	if !changed {
		return
	}
	sess.ItemsJSON = updated
	_ = a.chats.SaveSession(project, sess)
}

// appendSystemNotice добавляет {kind:"system", content:text} в конец itemsJSON.
// Идемпотентно: если последний элемент уже содержит этот текст, ничего не меняем.
func appendSystemNotice(itemsJSON, text string) (string, bool) {
	if strings.TrimSpace(itemsJSON) == "" || strings.TrimSpace(text) == "" {
		return itemsJSON, false
	}
	var items []any
	if err := json.Unmarshal([]byte(itemsJSON), &items); err != nil || len(items) == 0 {
		return itemsJSON, false
	}
	if last, ok := items[len(items)-1].(map[string]any); ok {
		if txt, _ := last["content"].(string); strings.Contains(txt, text) {
			return itemsJSON, false
		}
	}
	items = append(items, map[string]any{"kind": "system", "content": text})
	out, err := json.Marshal(items)
	if err != nil {
		return itemsJSON, false
	}
	return string(out), true
}

// logMCPState пишет состояние каждого MCP-сервера в agent.log — после сбоя
// видно, кто «stopped», кто «error» и почему (раньше в логе была только одна
// строка «mcp: N tool(s) live», и «остановлен» объяснить было нельзя).
func (a *App) logMCPState() {
	if a.mcp == nil {
		return
	}
	for _, st := range a.mcp.Statuses() {
		a.logAgentLine(fmt.Sprintf("mcp server id=%s state=%s tools=%d enabled=%d err=%s",
			st.ID, st.State, st.ToolCount, st.EnabledCount, strings.TrimSpace(st.Error)))
	}
}

// appendInterruptedNotice добавляет заметку в конец транскрипта. Идемпотентно:
// если последняя запись — уже эта заметка, второй раз не пишем. Возвращает
// новый JSON и признак, что что-то изменилось.
func appendInterruptedNotice(itemsJSON string) (string, bool) {
	if strings.TrimSpace(itemsJSON) == "" {
		return itemsJSON, false
	}
	var items []any
	if err := json.Unmarshal([]byte(itemsJSON), &items); err != nil || len(items) == 0 {
		return itemsJSON, false
	}
	if last, ok := items[len(items)-1].(map[string]any); ok {
		if txt, _ := last["content"].(string); strings.Contains(txt, interruptedNotice) {
			return itemsJSON, false
		}
	}
	items = append(items, map[string]any{"kind": "system", "content": interruptedNotice})
	data, err := json.Marshal(items)
	if err != nil {
		return itemsJSON, false
	}
	return string(data), true
}

// markerSessions читает список сессий с активными прогонами из running.json.
func markerSessions(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var m struct {
		Sessions []string `json:"sessions"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil
	}
	return m.Sessions
}

// markInterruptedRuns помечает сессии, чьи прогоны обрываются сейчас (вызов из
// beforeClose/shutdown — строго до отмены прогонов, иначе маркер уже пуст).
func (a *App) markInterruptedRuns() {
	a.runMarkerLock.Lock()
	ids := make([]string, 0, len(a.activeRuns))
	for id, n := range a.activeRuns {
		if n > 0 {
			ids = append(ids, id)
		}
	}
	a.runMarkerLock.Unlock()
	a.markSessionsInterrupted(ids)
}

// markSessionsInterrupted дописывает в транскрипт каждой сессии заметку о
// прерванном ответе.
func (a *App) markSessionsInterrupted(ids []string) {
	if a.chats == nil || len(ids) == 0 {
		return
	}
	for _, sid := range ids {
		sid = strings.TrimSpace(sid)
		if sid == "" {
			continue
		}
		project, err := a.chats.FindProject(sid)
		if err != nil || project == "" {
			continue
		}
		sess, err := a.chats.Get(project, sid)
		if err != nil || sess == nil {
			continue
		}
		updated, changed := appendInterruptedNotice(sess.ItemsJSON)
		if !changed {
			continue
		}
		sess.ItemsJSON = updated
		if err := a.chats.SaveSession(project, sess); err == nil {
			a.logAgentLine("run interrupted by app close: " + sid)
		}
	}
}

// ActiveRuns возвращает сессии с идущими прогонами (для внешних скриптов и UI).
func (a *App) ActiveRuns() []string {
	a.runMarkerLock.Lock()
	defer a.runMarkerLock.Unlock()
	ids := make([]string, 0, len(a.activeRuns))
	for id := range a.activeRuns {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// firstLineOf — первая строка текста, усечённая до limit символов (для логов).
func firstLineOf(s string, limit int) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	if limit <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	return string(r[:limit]) + "…"
}

func (a *App) logAgentLine(line string) {
	// В лог пишем то же, что показываем в чате: пароли и логины из окна ввода
	// не должны оседать ни в транскрипте, ни в agent.log.
	line = redact.Display(line)
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	dir = filepath.Join(dir, "NotCursor")
	_ = os.MkdirAll(dir, 0o700)
	f, err := os.OpenFile(filepath.Join(dir, "agent.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().Format("02.01.2006 15:04:05"), line)
}

// LogUIError пишет в agent.log сбои фронтенда (восстановление чата, потеря
// транскрипта). Без этого пустой чат после перезагрузки WebView не оставлял
// никакого следа: пользователь видел «история пуста», а в логах — тишина.
func (a *App) LogUIError(where, message string) {
	where = strings.TrimSpace(where)
	if where == "" {
		where = "ui"
	}
	a.logAgentLine(fmt.Sprintf("[ui] %s: %s", where, truncateRunes(message, 500)))
}

func (a *App) emit(evt agent.Event) {
	if a.ctx == nil {
		return
	}
	// Отображаемый текст маскируем сильнее, чем контекст модели: пароли и логины
	// из команд/файлов остаются рабочими, но в чат не попадают.
	evt.Content = redact.Display(evt.Content)
	runtime.EventsEmit(a.ctx, "agent:event", evt)
}

func (a *App) emitFor(sessionID string, evt agent.Event) {
	evt.SessionID = sessionID
	a.emit(evt)
}

func (a *App) emitRun(sessionID, runID string, evt agent.Event) {
	evt.SessionID = sessionID
	evt.RunID = runID
	// Проект прогона: UI по нему понимает, что событие пришло из другого
	// проекта/чата, и переключается туда (см. RunAgentInSession).
	if evt.Project == "" && sessionID != "" {
		a.mu.Lock()
		evt.Project = a.runProjects[sessionID+"/"+runID]
		a.mu.Unlock()
	}
	a.emit(evt)
}

var runIDSeq uint64

func newRunID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), atomic.AddUint64(&runIDSeq, 1))
}

func (a *App) emitTerm(data string) {
	if a.ctx == nil {
		return
	}
	runtime.EventsEmit(a.ctx, "terminal:data", data)
}

// --- meta / settings ---

func (a *App) AppInfo() map[string]string {
	return map[string]string{
		"name":    appmeta.Name,
		"version": appmeta.Version,
		"stage":   "2-multi-provider",
	}
}

// WelcomeInfo is shown once after installing a newer build.
type WelcomeInfo struct {
	Show       bool     `json:"show"`
	Name       string   `json:"name"`
	Version    string   `json:"version"`
	Eyebrow    string   `json:"eyebrow"`
	VersionLbl string   `json:"versionLabel"`
	WhatsNew   string   `json:"whatsNew"`
	Continue   string   `json:"continueLabel"`
	Highlights []string `json:"highlights"`
	Locale     string   `json:"locale"`
}

// GetWelcome returns splash data when LastSeenVersion != current app version.
// lang is a BCP-47 tag from the UI (navigator.language), e.g. "ru-RU" or "en-US".
func (a *App) GetWelcome(lang string) WelcomeInfo {
	cur := appmeta.Version
	seen := a.cfg.LastSeenVersion()
	copy := appmeta.CopyFor(lang)
	return WelcomeInfo{
		Show:       seen != cur,
		Name:       appmeta.Name,
		Version:    cur,
		Eyebrow:    copy.Eyebrow,
		VersionLbl: copy.Version,
		WhatsNew:   copy.WhatsNew,
		Continue:   copy.Continue,
		Highlights: appmeta.HighlightsFor(lang),
		Locale:     lang,
	}
}

// AckWelcome marks the current version as seen so the splash does not reappear.
func (a *App) AckWelcome() error {
	return a.cfg.SetLastSeenVersion(appmeta.Version)
}

// ListModelPrices returns curated USD/1M rates ordered weak → strong.
func (a *App) ListModelPrices() []costing.ModelPrice {
	return costing.Catalog()
}

// GetDeepSeekPeakInfo reports whether DeepSeek is in peak hours now (lang for tooltip).
func (a *App) GetDeepSeekPeakInfo(lang string) costing.PeakInfo {
	return costing.DeepSeekPeakInfoNow(lang, time.Now(), time.Local)
}

func (a *App) GetSettings() map[string]any {
	s := a.cfg.Get()
	provider := a.cfg.Provider()
	appData, _ := a.cfg.AppDataDir()
	netDrops, netLastDrop, netLastDropAt := a.networkStats()
	mirrorOn, mirrorURL := a.cfg.UpdateMirror()
	egressOn, egressEndpoint, egressExtra := a.cfg.EgressConfig()
	localEps := make([]map[string]any, 0, len(s.LocalEndpoints))
	for _, ep := range a.cfg.LocalEndpoints() {
		localEps = append(localEps, map[string]any{
			"id":              ep.ID,
			"name":            ep.Name,
			"baseUrl":         ep.BaseURL,
			"model":           ep.Model,
			"protocol":        ep.Protocol,
			"reasoningEffort": ep.ReasoningEffort,
			"numCtx":          ep.NumCtx,
			"keySet":          a.cfg.HasAPIKey(config.MakeLocalProvider(ep.ID)),
		})
	}
	localKeyProvider := provider
	if !config.IsLocalProvider(localKeyProvider) {
		localKeyProvider = config.MakeLocalProvider(config.DefaultLocalEndpointID)
	}
	return map[string]any{
		"activeProvider":       provider,
		"fallbackProvider":     s.FallbackProvider,
		"fallbackModel":        s.FallbackModel,
		"deepseekModel":        s.DeepSeekModel,
		"deepseekProRetired":   appmeta.DeepSeekProRetired(time.Now()),
		"deepseekKeySet":       a.cfg.HasAPIKey(config.ProviderDeepSeek),
		"zaiModel":             orDefault(s.ZaiModel, zai.DefaultModel),
		"zaiKeySet":            a.cfg.HasAPIKey(config.ProviderZAI),
		"zaiEndpoint":          a.cfg.ZaiEndpoint(),
		"openrouterModel":      orDefault(s.OpenRouterModel, openrouter.DefaultModel),
		"openrouterKeySet":     a.cfg.HasAPIKey(config.ProviderOpenRouter),
		"qwenModel":            orDefault(s.QwenModel, qwen.DefaultModel),
		"qwenKeySet":           a.cfg.HasAPIKey(config.ProviderQwen),
		"qwenEndpoint":         a.cfg.QwenEndpoint(),
		"kimiModel":            orDefault(s.KimiModel, kimi.DefaultModel),
		"kimiKeySet":           a.cfg.HasAPIKey(config.ProviderKimi),
		"yandexModel":          orDefault(s.YandexModel, yandex.DefaultModel),
		"yandexKeySet":         a.cfg.HasAPIKey(config.ProviderYandex),
		"yandexFolderId":       a.cfg.YandexFolderID(),
		"localBaseUrl":         a.cfg.LocalBaseURL(),
		"localModel":           a.cfg.LocalModel(),
		"localKeySet":          a.cfg.HasAPIKey(localKeyProvider),
		"localEndpoints":       localEps,
		"secretsBackend":       a.cfg.SecretsBackendLabel(),
		"shell":                s.Shell,
		"shellResolved":        shell.ResolveShell(s.Shell),
		"shellDetected":        shell.DetectDefaultShell(),
		"recentProjects":       s.RecentProjects,
		"showTerminal":         s.ShowTerminal,
		"showFiles":            a.cfg.FilesVisible(),
		"endSound":             a.cfg.EndSoundEnabled(),
		"showSettings":         s.ShowSettings,
		"theme":                a.cfg.Theme(),
		"uiFont":               a.cfg.UiFont(),
		"monoFont":             a.cfg.MonoFont(),
		"agentMaxSteps":        a.cfg.MaxAgentSteps(),
		"agentWarnSteps":       a.cfg.AgentWarnSteps(),
		"agentNarration":       a.cfg.AgentNarrationMode(),
		"webToolsProvider":     a.cfg.WebToolsProviderName(),
		"agentStallMinutes":    int(a.cfg.AgentStallLimit().Minutes()),
		"httpProtocol":         a.cfg.HTTPProtocolMode(),
		"http2PingSec":         int(a.cfg.HTTP2Ping().Seconds()),
		"egressOn":             egressOn,
		"egressEndpoint":       egressEndpoint,
		"egressExtraHosts":     egressExtra,
		"egressHasToken":       a.cfg.HasEgressToken(),
		"egressActive":         llm.EgressEnabled(),
		"updateMirrorOn":       mirrorOn,
		"updateMirrorUrl":      mirrorURL,
		"updateMirrorHasToken": a.cfg.UpdateMirrorToken() != "",
		"agentRetryCount":      a.cfg.AgentRetryCount(),
		"agentRetryBudgetSec":  int(a.cfg.AgentRetryBudget().Seconds()),
		"netDrops":             netDrops,
		"netLastDrop":          netLastDrop,
		"netLastDropAt":        netLastDropAt,
		"autoModels":           a.cfg.AutoModels(),
		"localLite":            a.cfg.LocalLiteEnabled(),
		"localSkipRules":       a.cfg.LocalSkipRulesEnabled(),
		"toolConfirm":          a.cfg.ToolConfirmEnabled(),
		"planMode":             a.cfg.PlanModeEnabled(),
		"newsAI":               a.cfg.NewsAIEnabled(),
		"subagentsEnabled":     a.cfg.SubagentsEnabled(),
		"subagentsMaxSteps":    a.cfg.SubagentsMaxSteps(),
		"subagentsAllowWrite":  a.cfg.SubagentsAllowWrite(),
		"subagentsMaxPerRun":   a.cfg.SubagentsMaxPerRun(),
		"subagentsParallel":    a.cfg.SubagentsParallel(),
		"mcpServers":           a.cfg.MCPServers(),
		"pilotEnabled":         a.cfg.PilotEnabled(),
		"visionModel":          deepseek.VisionModel,
		"appDataDir":           appData,
		"layoutProjectsW":      nonzero(s.LayoutProjectsW, 200),
		"layoutTreeW":          nonzero(s.LayoutTreeW, 220),
		"layoutSettingsW":      nonzero(s.LayoutSettingsW, 230),
		"layoutTerminalH":      nonzero(s.LayoutTerminalH, 160),
		"layoutComposerH":      nonzero(s.LayoutComposerH, 150),
		// 0 = fill the whole chat pane (no artificial max-width).
		"layoutChatMaxW": s.LayoutChatMaxW,
	}
}

func orDefault(v, def string) string {
	if v != "" {
		return v
	}
	return def
}

func nonzero(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

// loadRules re-scans Cursor rules (global + active project) and caches them.
func (a *App) loadRules() rules.Bundle {
	b := rules.Load(a.ws.Roots()...)
	a.rulesMu.Lock()
	a.cursorRules = b
	a.rulesMu.Unlock()
	return b
}

// GetCursorRules returns the cached Cursor rules bundle for the UI.
// CursorRulesStatus — как каждое правило попадёт в промпт текущего запроса.
// hintText — текст запроса/вложений: по нему подбираются правила с globs.
func (a *App) CursorRulesStatus(hintText string) ([]rules.Status, error) {
	b := a.loadRules()
	return b.Statuses(rules.ExtractHintPaths(strings.TrimSpace(hintText))), nil
}

func (a *App) GetCursorRules() rules.Bundle {
	a.rulesMu.RLock()
	defer a.rulesMu.RUnlock()
	return a.cursorRules
}

// ReloadCursorRules re-scans rules on demand (e.g. after editing them in Cursor).
func (a *App) ReloadCursorRules() rules.Bundle {
	return a.loadRules()
}

// allowedCursorRulePath returns true if abs is under a known Cursor rules directory
// (global ~/.cursor/rules or the open project's .cursor/rules).
func (a *App) allowedCursorRulePath(abs string) bool {
	abs = filepath.Clean(abs)
	a.rulesMu.RLock()
	b := a.cursorRules
	a.rulesMu.RUnlock()
	dirs := []string{}
	if b.GlobalDir != "" {
		dirs = append(dirs, filepath.Clean(b.GlobalDir))
	}
	if b.ProjectDir != "" {
		dirs = append(dirs, filepath.Clean(b.ProjectDir))
	}
	for _, d := range b.ProjectDirs {
		if d != "" {
			dirs = append(dirs, filepath.Clean(d))
		}
	}
	for _, d := range dirs {
		if d == "" {
			continue
		}
		rel, err := filepath.Rel(d, abs)
		if err != nil {
			continue
		}
		if rel == "." || (!strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)) {
			return true
		}
	}
	// Legacy single-file rules next to rules dirs / project root.
	for _, r := range append(append([]rules.Rule{}, b.Global...), b.Project...) {
		if filepath.Clean(filepath.FromSlash(r.Path)) == abs {
			return true
		}
	}
	return false
}

// ReadCursorRule returns the raw text of a Cursor rule file (absolute path).
func (a *App) ReadCursorRule(absPath string) (string, error) {
	abs := filepath.Clean(filepath.FromSlash(strings.TrimSpace(absPath)))
	if abs == "" || abs == "." {
		return "", fmt.Errorf("empty rule path")
	}
	if !a.allowedCursorRulePath(abs) {
		return "", fmt.Errorf("rule path not allowed")
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	if len(data) > 512*1024 {
		data = data[:512*1024]
	}
	return string(data), nil
}

// WriteCursorRule overwrites a Cursor rule file (absolute path) and reloads the cache.
func (a *App) WriteCursorRule(absPath, content string) error {
	abs := filepath.Clean(filepath.FromSlash(strings.TrimSpace(absPath)))
	if abs == "" || abs == "." {
		return fmt.Errorf("empty rule path")
	}
	if !a.allowedCursorRulePath(abs) {
		return fmt.Errorf("rule path not allowed")
	}
	ext := strings.ToLower(filepath.Ext(abs))
	base := strings.ToLower(filepath.Base(abs))
	if ext != ".mdc" && ext != ".md" && base != ".cursorrules" && base != "agents.md" {
		return fmt.Errorf("unsupported rule extension")
	}
	if len(content) > 512*1024 {
		return fmt.Errorf("rule too large")
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		return err
	}
	a.loadRules()
	return nil
}

// BalanceWallet is one currency wallet of the active provider (USD, CNY).
// DeepSeek answers /user/balance with both at once, and the UI shows both:
// a yuan top-up must be visible even when the dollar wallet is near zero.
type BalanceWallet struct {
	Currency  string  `json:"currency"`
	Available float64 `json:"available"`
	Granted   float64 `json:"granted"`
	ToppedUp  float64 `json:"toppedUp"`
}

// UsageStats is the top-bar spend counter (active provider all-time + active chat).
// Typed struct (not map[string]any) so Wails/WebKit on macOS reliably
// delivers numeric fields to the frontend.
type UsageStats struct {
	Provider            string          `json:"provider"`
	CostUsd             float64         `json:"costUsd"`
	InputTokens         int             `json:"inputTokens"`
	OutputTokens        int             `json:"outputTokens"`
	CacheHitTokens      int             `json:"cacheHitTokens"`
	CacheMissTokens     int             `json:"cacheMissTokens"`
	ChatCostUsd         float64         `json:"chatCostUsd"`
	ChatInputTokens     int             `json:"chatInputTokens"`
	ChatOutputTokens    int             `json:"chatOutputTokens"`
	ChatCacheHitTokens  int             `json:"chatCacheHitTokens"`
	ChatCacheMissTokens int             `json:"chatCacheMissTokens"`
	BalanceOk           bool            `json:"balanceOk"`
	BalanceUsd          float64         `json:"balanceUsd"`
	BalanceDetail       string          `json:"balanceDetail"`
	BalanceToppedUp     float64         `json:"balanceToppedUp"`
	BalanceGranted      float64         `json:"balanceGranted"`
	Balances            []BalanceWallet `json:"balances"`
}

// GetUsageStats returns spend for the active provider plus the active chat spend.
func (a *App) GetUsageStats() UsageStats {
	provider := a.cfg.Provider()
	cost, in, out, hit, miss := a.cfg.ProviderUsage(provider)
	outStats := UsageStats{
		Provider:        provider,
		CostUsd:         cost,
		InputTokens:     in,
		OutputTokens:    out,
		CacheHitTokens:  hit,
		CacheMissTokens: miss,
	}
	if provider == config.ProviderZAI {
		a.zaiBalMu.Lock()
		bal := a.zaiBal
		a.zaiBalMu.Unlock()
		outStats.BalanceOk = bal.OK
		outStats.BalanceUsd = bal.AvailableUSD
		outStats.BalanceDetail = bal.Detail
	}
	if provider == config.ProviderOpenRouter {
		a.orBalMu.Lock()
		bal := a.orBal
		a.orBalMu.Unlock()
		outStats.BalanceOk = bal.OK
		outStats.BalanceUsd = bal.AvailableUSD
		outStats.BalanceDetail = bal.Detail
	}
	if provider == config.ProviderDeepSeek {
		a.dsBalMu.Lock()
		bal := a.dsBal
		a.dsBalMu.Unlock()
		outStats.BalanceOk = bal.OK
		outStats.BalanceUsd = bal.AvailableUSD
		outStats.BalanceDetail = bal.Detail
		outStats.BalanceToppedUp = bal.ToppedUpUSD
		outStats.BalanceGranted = bal.GrantedUSD
		outStats.Balances = dsWallets(bal)
	}
	if provider == config.ProviderKimi {
		a.kimiBalMu.Lock()
		bal := a.kimiBal
		a.kimiBalMu.Unlock()
		outStats.BalanceOk = bal.OK
		outStats.BalanceUsd = bal.AvailableUSD
		outStats.BalanceDetail = bal.Detail
		outStats.BalanceToppedUp = bal.CashUSD
		outStats.BalanceGranted = bal.VoucherUSD
	}
	if a.chats == nil {
		return outStats
	}
	a.mu.Lock()
	sid := a.sessionID
	a.mu.Unlock()
	if sid == "" {
		return outStats
	}
	if sess, err := a.chats.Get(a.projectKey(), sid); err == nil && sess != nil {
		chatCost, chatIn, chatOut, chatHit, chatMiss := sess.ProviderUsage(provider)
		outStats.ChatCostUsd = chatCost
		outStats.ChatInputTokens = chatIn
		outStats.ChatOutputTokens = chatOut
		outStats.ChatCacheHitTokens = chatHit
		outStats.ChatCacheMissTokens = chatMiss
	}
	return outStats
}

func (a *App) SaveShowTerminal(show bool) error {
	if err := a.cfg.SetShowTerminal(show); err != nil {
		return err
	}
	if !show {
		a.StopTerminal()
	}
	return nil
}

// SaveShell sets the interactive/one-shot shell executable path (empty = auto-detect).
func (a *App) SaveShell(path string) error {
	if err := a.cfg.SetShell(path); err != nil {
		return err
	}
	if a.tools != nil {
		a.tools.Shell = shell.ResolveShell(path)
	}
	// Restart interactive terminal so the new shell takes effect.
	if a.term != nil {
		root, _ := a.ws.PrimaryRoot()
		a.ensureTerminal(root)
	}
	return nil
}

// DetectDefaultShell returns the OS-preferred shell path (pwsh/PS5 or $SHELL).
func (a *App) DetectDefaultShell() string {
	return shell.DetectDefaultShell()
}

func (a *App) SaveShowFiles(show bool) error {
	return a.cfg.SetShowFiles(show)
}

func (a *App) SaveShowSettings(show bool) error {
	return a.cfg.SetShowSettings(show)
}

// SaveEndSound remembers whether the chime plays when the agent finishes.
func (a *App) SaveEndSound(on bool) error {
	return a.cfg.SetEndSound(on)
}

// GetProviderNews returns the cached provider digest (DeepSeek, Z.AI,
// OpenRouter, Qwen). force=true refreshes it; otherwise the cache is refreshed
// only when it is older than providernews.StaleAfter.
func (a *App) GetProviderNews(force bool) (providernews.Payload, error) {
	prev, err := providernews.Load()
	if err != nil {
		return providernews.Payload{}, err
	}
	payload := providernews.PayloadOf(prev, time.Now())
	linksStale := providernews.NeedsLinkMigration(prev) && time.Since(prev.UpdatedAt) > 10*time.Minute
	if !force && !payload.Stale && !linksStale && len(prev.Items) > 0 {
		return payload, nil
	}
	fresh, rerr := providernews.Refresh(context.Background(), prev)
	if rerr != nil {
		a.logAgentLine("news refresh failed: " + rerr.Error())
		return payload, rerr
	}
	// Сбой отдельного источника не валит обновление (лента просто остаётся
	// прежней), но в логе это должно быть видно: иначе «не ответили: …» в UI
	// ничем не подтвердить.
	for _, se := range fresh.Errors {
		a.logAgentLine(fmt.Sprintf("news source %s failed: %s", se.Provider, se.Message))
	}
	analyzed, notice := a.analyzeNewsItems(&fresh)
	out := providernews.PayloadOf(fresh, time.Now())
	if notice != "" {
		a.logAgentLine("news analysis notice: " + notice)
		out.AnalysisNotice = notice
	} else if analyzed > 0 {
		out.AnalysisNotice = fmt.Sprintf("ИИ-анализ готов: %d записей", analyzed)
	}
	return out, nil
}

// analyzeNewsItems (опция NewsAI) прогоняет новые записи новостей через текущий
// ИИ и пишет краткий вывод в Item.Analysis. Ошибки провайдера не роняют обновление
// новостей — запись просто останется без анализа до следующего «Обновить».
func (a *App) analyzeNewsItems(snap *providernews.Snapshot) (int, string) {
	if a.llm == nil {
		return 0, "ИИ не настроен: нет клиента провайдера"
	}
	if !a.cfg.NewsAIEnabled() {
		return 0, ""
	}
	if err := a.requireProviderReady(); err != nil {
		return 0, "ИИ недоступен: " + err.Error()
	}
	ctx, cancel := context.WithTimeout(a.ctx, 120*time.Second)
	defer cancel()
	// Анализируем ВСЕ записи без анализа, а не только «новые»: иначе после
	// включения галочки на уже загруженном дайджесте не появляется ничего.
	left := 6
	changed := false
	done := 0
	lastErr := ""
	for i := range snap.Items {
		it := &snap.Items[i]
		if it.Analysis != "" {
			continue
		}
		if left <= 0 {
			break
		}
		body := a.newsItemPrompt(snap, it)
		text, aerr := a.askNewsAnalysis(ctx, body)
		left--
		if aerr != nil {
			lastErr = aerr.Error()
			// В лог — иначе «нет кнопки ИИ» выглядит необъяснимым: анализ не
			// сложился (обрыв, лимит, перезапуск) и запись осталась без вывода.
			a.logAgentLine(fmt.Sprintf("news analysis %s failed: %v", it.ID, aerr))
			continue
		}
		it.Analysis = text
		changed = true
		done++
	}
	if changed {
		_ = providernews.Save(*snap)
	}
	if done == 0 && lastErr != "" {
		return 0, "ИИ не дал анализа: " + lastErr
	}
	return done, ""
}

// newsItemPrompt собирает запрос по одной записи: провайдер, дата, заголовок и,
// когда есть, текст источника (или актуальный список моделей для каталожной записи).
func (a *App) newsItemPrompt(snap *providernews.Snapshot, it *providernews.Item) string {
	body := fmt.Sprintf("%s\n\nНовость (%s, %s): %s", newsProjectContext(a), it.Provider, it.Date, it.Title)
	if strings.HasPrefix(it.ID, "catalog|") {
		if list := snap.ModelLists[it.Provider]; len(list) > 0 {
			body += "\nАктуальный список моделей " + it.Provider + ": " + strings.Join(list, ", ")
		}
	} else if strings.HasPrefix(it.URL, "http") {
		body += "\n\nТекст источника:\n" + fetchArticleText(it.URL)
	}
	return body
}

// askNewsAnalysis — один запрос к текущему провайдеру за ИИ-выводом по новости.
func (a *App) askNewsAnalysis(ctx context.Context, body string) (string, error) {
	mt := 320
	req := &llm.ChatRequest{
		Messages: []llm.Message{
			{Role: "system", Content: newsAnalysisSystemPrompt},
			{Role: "user", Content: body},
		},
		MaxTokens: &mt,
		Thinking:  map[string]any{"type": "disabled"},
	}
	resp, err := a.llm.ChatCompletion(ctx, req)
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("провайдер вернул пустой ответ")
	}
	text := strings.TrimSpace(resp.Choices[0].Message.Content)
	if text == "" {
		return "", fmt.Errorf("провайдер вернул пустой ответ")
	}
	return text, nil
}

// AnalyzeProviderNewsItem готовит ИИ-вывод для одной записи дайджеста по клику на
// «… ИИ». Кнопка есть у каждой записи, но анализ мог не сложиться при обновлении
// (обрыв провайдера, лимит в 6 записей, перезапуск приложения на обновлении) — тогда
// его можно получить вручную, не дожидаясь суточного обновления дайджеста.
func (a *App) AnalyzeProviderNewsItem(id string) (providernews.Payload, error) {
	id = strings.TrimSpace(id)
	snap, err := providernews.Load()
	if err != nil {
		return providernews.Payload{}, err
	}
	payload := providernews.PayloadOf(snap, time.Now())
	if id == "" {
		return payload, fmt.Errorf("не указана запись новости")
	}
	if !a.cfg.NewsAIEnabled() {
		return payload, fmt.Errorf("ИИ-анализ новостей выключен в настройках")
	}
	if a.llm == nil {
		return payload, fmt.Errorf("ИИ не настроен: нет клиента провайдера")
	}
	if err := a.requireProviderReady(); err != nil {
		return payload, fmt.Errorf("ИИ недоступен: %w", err)
	}
	var target *providernews.Item
	for i := range snap.Items {
		if snap.Items[i].ID == id {
			target = &snap.Items[i]
			break
		}
	}
	if target == nil {
		return payload, fmt.Errorf("запись не найдена в дайджесте — обновите новости")
	}
	if target.Analysis != "" {
		return payload, nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 120*time.Second)
	defer cancel()
	text, aerr := a.askNewsAnalysis(ctx, a.newsItemPrompt(&snap, target))
	if aerr != nil {
		a.logAgentLine(fmt.Sprintf("news analysis %s failed: %v", id, aerr))
		return payload, aerr
	}
	target.Analysis = text
	if err := providernews.Save(snap); err != nil {
		return payload, err
	}
	a.logAgentLine(fmt.Sprintf("news analysis %s ok (%d chars)", id, len(text)))
	return providernews.PayloadOf(snap, time.Now()), nil
}

// newsAnalysisSystemPrompt просит ИИ оценить новость по четырём вопросам, которые
// важны пользователю NotCursor, а не пересказать заголовок.
const newsAnalysisSystemPrompt = "Ты — внутренний аналитик новостей десктоп-приложения NotCursor " +
	"(кодинг-агент на Go/Wails; работает с DeepSeek, Z.AI, OpenRouter, Qwen, Yandex и локальными " +
	"моделями). Оцени новость по четырём пунктам и ответь кратко по-русски в 2–4 предложениях: " +
	"(1) касается ли это функциональности, полезной агенту — tools, vision, файлы, reasoning; " +
	"(2) меняются ли цены или доступность; (3) убирается или добавляется ли модель и чем её " +
	"заменить; (4) нужно ли это пользователю NotCursor и как именно использовать. " +
	"Не выдумывай детали, которых нет в источнике; если текст пуст — прямо скажи, что по " +
	"заголовку можно только предположить."

// newsProjectContext даёт модели минимум фактов о текущем состоянии приложения.
func newsProjectContext(a *App) string {
	return fmt.Sprintf("Контекст проекта: активный провайдер %s, модель %s. NotCursor по умолчанию "+
		"использует дешёвые модели и эскалирует на сильную при сложной работе.", a.cfg.Provider(), a.cfg.ActiveModel())
}

// fetchArticleText читает страницу источника и обрезает до разумного объёма.
// Пустая строка — источник недоступен (анализ тогда идёт по заголовку). Ждём не
// дольше 10 секунд: один зависший сайт не должен держать весь дайджест.
func fetchArticleText(url string) string {
	ch := make(chan string, 1)
	go func() {
		txt, err := netx.FetchURL(url)
		if err != nil {
			ch <- ""
			return
		}
		if len(txt) > 6000 {
			txt = txt[:6000] + "…"
		}
		ch <- txt
	}()
	select {
	case s := <-ch:
		return s
	case <-time.After(10 * time.Second):
		return ""
	}
}

// MarkProviderNewsRead remembers that the user looked at the digest.
func (a *App) MarkProviderNewsRead() error {
	return providernews.MarkRead()
}

// MarkProviderNewsItemSeen запоминает, что пользователь открыл ИИ-анализ одной
// записи дайджеста: зелёная подсветка кнопки «… ИИ» гаснет до конца жизни записи.
func (a *App) MarkProviderNewsItemSeen(id string) error {
	return providernews.MarkSeen(id)
}

// GetEndSound returns the built-in end-of-run chime as a data URL. The clip is
// embedded into the binary, so both the macOS and the Windows build have it.
func (a *App) GetEndSound() string {
	return chime.DataURL()
}

// GetAskSound returns the built-in "attention" pop as a data URL. The UI plays
// it when the app asks a question (tool approval, an out-of-project change,
// ask_user, or the close confirmation). Embedded into the binary.
func (a *App) GetAskSound() string {
	return chime.PopDataURL()
}

// SaveLayoutSizes persists inner pane widths/heights (projects/tree/settings/terminal/chat column).
func (a *App) SaveLayoutSizes(projectsW, treeW, settingsW, terminalH, chatMaxW int) error {
	return a.cfg.SetLayoutSizes(projectsW, treeW, settingsW, terminalH, chatMaxW)
}

// SaveComposerHeight persists the resizable chat input area height.
func (a *App) SaveComposerHeight(h int) error {
	return a.cfg.SetComposerH(h)
}

// SaveWindowGeometry flushes the OS window size/position (also on close).
func (a *App) SaveWindowGeometry() error {
	a.saveWindowGeometry()
	return nil
}

func (a *App) SaveDeepSeekKey(apiKey string) error {
	if err := a.cfg.SetDeepSeekAPIKey(apiKey); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) ClearDeepSeekKey() error {
	if err := a.cfg.ClearAPIKey(config.ProviderDeepSeek); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

// SaveFallbackProvider задаёт резервного провайдера ("" — выключить фолбэк).
func (a *App) SaveFallbackProvider(provider string) error {
	if err := a.cfg.SetFallbackProvider(provider); err != nil {
		return err
	}
	if p := strings.TrimSpace(provider); p != "" {
		a.logAgentLine("fallback provider saved: " + p)
	}
	return nil
}

// SaveFallbackModel задаёт модель резервного провайдера ("" — его дефолтная).
func (a *App) SaveFallbackModel(model string) error {
	return a.cfg.SetFallbackModel(model)
}

func (a *App) SaveDeepSeekModel(model string) error {
	if appmeta.DeepSeekProRetired(time.Now()) && strings.EqualFold(strings.TrimSpace(model), "deepseek-v4-pro") {
		// Only when retirement date is set in appmeta (Pro currently remains on the API).
		model = "deepseek-flash"
	}
	if err := a.cfg.SetDeepSeekModel(model); err != nil {
		return err
	}
	a.clearSessionStickyModels()
	a.refreshProvider()
	return nil
}

func (a *App) SaveZaiKey(apiKey string) error {
	if err := a.cfg.SetZaiAPIKey(apiKey); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) ClearZaiKey() error {
	if err := a.cfg.ClearAPIKey(config.ProviderZAI); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) SaveZaiModel(model string) error {
	if err := a.cfg.SetZaiModel(model); err != nil {
		return err
	}
	a.clearSessionStickyModels()
	a.refreshProvider()
	return nil
}

func (a *App) SaveZaiEndpoint(endpoint string) error {
	if err := a.cfg.SetZaiEndpoint(endpoint); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) SaveOpenRouterKey(apiKey string) error {
	if err := a.cfg.SetOpenRouterAPIKey(apiKey); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) ClearOpenRouterKey() error {
	if err := a.cfg.ClearAPIKey(config.ProviderOpenRouter); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) ClearAllProviderKeys() error {
	if err := a.cfg.ClearAllAPIKeys(); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) SaveOpenRouterModel(model string) error {
	if err := a.cfg.SetOpenRouterModel(model); err != nil {
		return err
	}
	a.clearSessionStickyModels()
	a.refreshProvider()
	return nil
}

func (a *App) SaveQwenKey(apiKey string) error {
	if err := a.cfg.SetQwenAPIKey(apiKey); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) ClearQwenKey() error {
	if err := a.cfg.ClearAPIKey(config.ProviderQwen); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) SaveQwenModel(model string) error {
	if err := a.cfg.SetQwenModel(model); err != nil {
		return err
	}
	a.clearSessionStickyModels()
	a.refreshProvider()
	return nil
}

func (a *App) SaveQwenEndpoint(endpoint string) error {
	if err := a.cfg.SetQwenEndpoint(endpoint); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) SaveKimiKey(apiKey string) error {
	if err := a.cfg.SetKimiAPIKey(apiKey); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) ClearKimiKey() error {
	if err := a.cfg.ClearAPIKey(config.ProviderKimi); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) SaveKimiModel(model string) error {
	if err := a.cfg.SetKimiModel(model); err != nil {
		return err
	}
	a.clearSessionStickyModels()
	a.refreshProvider()
	return nil
}

func (a *App) SaveYandexKey(apiKey string) error {
	if err := a.cfg.SetYandexAPIKey(apiKey); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) ClearYandexKey() error {
	if err := a.cfg.ClearAPIKey(config.ProviderYandex); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) SaveYandexModel(model string) error {
	if err := a.cfg.SetYandexModel(model); err != nil {
		return err
	}
	a.clearSessionStickyModels()
	a.refreshProvider()
	return nil
}

func (a *App) SaveYandexFolderID(folderID string) error {
	if err := a.cfg.SetYandexFolderID(folderID); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) SaveLocalKey(apiKey string) error {
	if err := a.cfg.SetLocalAPIKey(apiKey); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) ClearLocalKey() error {
	p := a.cfg.Provider()
	if !config.IsLocalProvider(p) {
		p = config.MakeLocalProvider(config.DefaultLocalEndpointID)
	}
	if err := a.cfg.ClearAPIKey(p); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) SaveLocalModel(model string) error {
	if err := a.cfg.SetLocalModel(model); err != nil {
		return err
	}
	a.clearSessionStickyModels()
	a.refreshProvider()
	return nil
}

func (a *App) SaveLocalBaseURL(baseURL string) error {
	if err := a.cfg.SetLocalBaseURL(baseURL); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

// UpsertLocalEndpoint creates or updates a LAN/local server profile
// (протокол — OpenAI Chat Completions или Anthropic Messages).
func (a *App) UpsertLocalEndpoint(id, name, baseURL, model, protocol, reasoningEffort string, numCtx int) (map[string]any, error) {
	ep, err := a.cfg.UpsertLocalEndpoint(config.LocalEndpoint{
		ID: id, Name: name, BaseURL: baseURL, Model: model,
		Protocol: protocol, ReasoningEffort: reasoningEffort, NumCtx: numCtx,
	})
	if err != nil {
		return nil, err
	}
	if config.IsLocalProvider(a.cfg.Provider()) && config.LocalEndpointID(a.cfg.Provider()) == ep.ID {
		a.refreshProvider()
	}
	return map[string]any{
		"id": ep.ID, "name": ep.Name, "baseUrl": ep.BaseURL, "model": ep.Model,
		"protocol": ep.Protocol, "reasoningEffort": ep.ReasoningEffort, "numCtx": ep.NumCtx,
		"keySet": a.cfg.HasAPIKey(config.MakeLocalProvider(ep.ID)),
	}, nil
}

// RemoveLocalEndpoint deletes a local server profile (keeps at least one).
func (a *App) RemoveLocalEndpoint(id string) error {
	if err := a.cfg.RemoveLocalEndpoint(id); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

// DuplicateLocalEndpoint clones a profile under a new id.
func (a *App) DuplicateLocalEndpoint(id string) (map[string]any, error) {
	ep, err := a.cfg.DuplicateLocalEndpoint(id)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"id": ep.ID, "name": ep.Name, "baseUrl": ep.BaseURL, "model": ep.Model,
		"protocol": ep.Protocol, "reasoningEffort": ep.ReasoningEffort, "numCtx": ep.NumCtx,
		"keySet": false,
	}, nil
}

// ListLocalModels fetches model ids from the active local endpoint. Unlike the
// cloud providers there is no built-in fallback: an unreachable LAN server comes
// back as Source "error" with the reason, and the UI shows an empty list.
func (a *App) ListLocalModels() ModelCatalog {
	infos, err := a.listLocalModelInfos()
	if err != nil {
		return modelCatalog(nil, "error", err.Error(), nil)
	}
	out := make([]string, 0, len(infos))
	for _, m := range infos {
		out = append(out, m.ID)
	}
	source, errMsg := "api", ""
	if len(out) == 0 {
		source, errMsg = "error", "сервер ответил без моделей"
	}
	return modelCatalog(out, source, errMsg, nil)
}

// ListLocalModelsFor fetches models for a specific local endpoint id.
func (a *App) ListLocalModelsFor(endpointID string) ([]string, error) {
	infos, err := a.listLocalModelInfosFor(endpointID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(infos))
	for _, m := range infos {
		out = append(out, m.ID)
	}
	return out, nil
}

func (a *App) listLocalModelInfos() ([]local.ModelInfo, error) {
	return a.listLocalModelInfosFor(config.LocalEndpointID(a.cfg.Provider()))
}

func (a *App) listLocalModelInfosFor(endpointID string) ([]local.ModelInfo, error) {
	ep, ok := a.cfg.LocalEndpointByID(endpointID)
	if !ok {
		ep = config.LocalEndpoint{
			ID:      config.DefaultLocalEndpointID,
			BaseURL: a.cfg.LocalBaseURL(),
			Model:   a.cfg.LocalModel(),
		}
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if config.EndpointProtocol(ep.Protocol) == config.ProtocolAnthropic {
		ids, err := anthropic.New(ep.BaseURL, a.cfg.APIKey(config.MakeLocalProvider(ep.ID)), ep.Model).ListModels(ctx)
		if err != nil {
			return nil, err
		}
		infos := make([]local.ModelInfo, 0, len(ids))
		for _, id := range ids {
			infos = append(infos, local.ModelInfo{ID: id})
		}
		return infos, nil
	}
	client := local.New(ep.BaseURL, a.cfg.APIKey(config.MakeLocalProvider(ep.ID)), ep.Model)
	return client.ListModelInfos(ctx)
}

// PreferLocalModel keeps the saved model when listed; otherwise first available or saved.
func (a *App) PreferLocalModel(available []string) string {
	cur := strings.TrimSpace(a.cfg.LocalModel())
	for _, m := range available {
		if strings.TrimSpace(m) == cur && cur != "" {
			return cur
		}
	}
	if len(available) > 0 {
		return strings.TrimSpace(available[0])
	}
	return cur
}

// ProbeLocalHealth runs a quick VRAM + ping check for the active Local endpoint.
// Safe to call when another provider is active — returns critical with a hint.
func (a *App) ProbeLocalHealth() map[string]any {
	out := func(rep local.HealthReport) map[string]any {
		return map[string]any{
			"level":           string(rep.Level),
			"label":           rep.Label,
			"detail":          rep.Detail,
			"model":           rep.Model,
			"pingMs":          rep.PingMs,
			"tokPerSec":       rep.TokPerSec,
			"prefillMs":       rep.PrefillMs,
			"decodeTokPerSec": rep.DecodeTokPerSec,
			"vramLoaded":      rep.VRAMLoaded,
			"sizeVram":        rep.SizeVRAM,
			"loadMs":          rep.LoadMs,
			"hint":            rep.Hint,
			"error":           rep.Error,
		}
	}
	if !config.IsLocalProvider(a.cfg.Provider()) {
		return out(local.HealthReport{
			Level:  local.HealthCritical,
			Label:  "Local off",
			Detail: "Сейчас выбран не Local-провайдер. Переключитесь на Local, чтобы проверить сервер.",
		})
	}
	epID := config.LocalEndpointID(a.cfg.Provider())
	ep, ok := a.cfg.LocalEndpointByID(epID)
	if !ok {
		ep = config.LocalEndpoint{
			ID:      config.DefaultLocalEndpointID,
			BaseURL: a.cfg.LocalBaseURL(),
			Model:   a.cfg.LocalModel(),
		}
	}
	// Anthropic-профиль: VRAM и загрузка модели тут не применимы — просто
	// проверяем, что ключ и /v1/models отвечают.
	if config.EndpointProtocol(ep.Protocol) == config.ProtocolAnthropic {
		if a.runInFlight() {
			return out(local.HealthReport{
				Level:  local.HealthWarn,
				Label:  "Anthropic занят",
				Detail: "Идёт прогон агента — пинг пропущен. Статус обновится после ответа.",
				Model:  ep.Model,
			})
		}
		ctx := a.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		ids, err := anthropic.New(ep.BaseURL, a.cfg.APIKey(config.MakeLocalProvider(ep.ID)), ep.Model).ListModels(ctx)
		if err != nil {
			return out(local.HealthReport{
				Level:  local.HealthCritical,
				Label:  "Anthropic недоступен",
				Detail: err.Error(),
				Model:  ep.Model,
				Error:  err.Error(),
			})
		}
		return out(local.HealthReport{
			Level:  local.HealthOK,
			Label:  "Anthropic OK",
			Detail: fmt.Sprintf("Messages API отвечает, моделей: %d.", len(ids)),
			Model:  ep.Model,
		})
	}
	client := local.New(ep.BaseURL, a.cfg.APIKey(config.MakeLocalProvider(ep.ID)), ep.Model)
	if a.runInFlight() {
		// Ollama serves one model slot: a probe while the agent is generating
		// waits in the queue, blows the 45s budget and painted a false
		// "Local down" badge during long local answers.
		return out(local.HealthReport{
			Level:  local.HealthWarn,
			Label:  "Local занят",
			Detail: "Идёт прогон агента — пинг пропущен, чтобы не конкурировать за слот модели. Статус обновится после ответа.",
			Model:  ep.Model,
		})
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	return out(client.ProbeHealth(ctx))
}

// ModelLabel is one selectable model: the id goes to the API, the label goes to
// the UI (DeepSeek ids are opaque — "deepseek-flash" is V4.1 Flash).
// Category/Tools are filled for providers with a big mixed catalogue (OpenRouter)
// so the list can be grouped and the UI can warn about a mismatched pick.
type ModelLabel struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Category string `json:"category,omitempty"`
	Tools    bool   `json:"tools,omitempty"`
}

// ModelGroup is one category bucket of a catalog, ready for the UI (optgroups).
type ModelGroup struct {
	Category string   `json:"category"`
	Label    string   `json:"label"`
	Models   []string `json:"models"`
}

// ModelCatalog is what Settings → "Refresh models" gets back: the selectable
// models with UI labels, where the list came from, and the fetch error (if any),
// so a failed refresh never looks like a silent success.
//
// Source is one of "api" (GET /models answered), "no-key" (nothing to ask with)
// or "error" (the request failed and the built-in catalog is shown instead).
type ModelCatalog struct {
	Models []ModelLabel `json:"models"`
	Groups []ModelGroup `json:"groups,omitempty"`
	Source string       `json:"source"`
	Error  string       `json:"error"`
}

// modelCatalogGroups builds the UI answer for a catalog that carries categories
// (OpenRouter): ordered rows plus the same ids grouped per category.
func modelCatalogGroups(catalog []openrouter.CatalogItem, source, errMsg string) ModelCatalog {
	models := make([]ModelLabel, 0, len(catalog))
	for _, it := range catalog {
		id := strings.TrimSpace(it.ID)
		if id == "" {
			continue
		}
		models = append(models, ModelLabel{
			ID:       id,
			Label:    id,
			Category: it.Category,
			Tools:    it.Tools,
		})
	}
	groups := make([]ModelGroup, 0, len(openrouter.CategoryOrder))
	for _, g := range openrouter.GroupIDs(catalog) {
		groups = append(groups, ModelGroup{
			Category: g.Category,
			Label:    openrouter.CategoryLabelRU(g.Category),
			Models:   g.Models,
		})
	}
	return ModelCatalog{Models: models, Groups: groups, Source: source, Error: errMsg}
}

// modelCatalog builds the UI answer for a provider. display maps an API id to a
// human label; pass nil when the ids are readable as they are.
func modelCatalog(ids []string, source, errMsg string, display func(string) string) ModelCatalog {
	models := make([]ModelLabel, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		label := id
		if display != nil {
			if l := strings.TrimSpace(display(id)); l != "" {
				label = l
			}
		}
		models = append(models, ModelLabel{ID: id, Label: label})
	}
	return ModelCatalog{Models: models, Source: source, Error: errMsg}
}

// catalogSource reports where a provider catalog came from and what went wrong.
// msg is the human reason for a failed request (already including the status).
func catalogSource(err error, count int) (string, string) {
	if err != nil {
		return "error", err.Error()
	}
	if count == 0 {
		return "error", "API вернул пустой список моделей"
	}
	return "api", ""
}

// modelNames renders ids as "DeepSeek V4.1 Flash (deepseek-flash)" for chat notices.
func modelNames(ids []string) string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if label := deepseek.DisplayName(id); label != id {
			out = append(out, label+" ("+id+")")
			continue
		}
		out = append(out, id)
	}
	return strings.Join(out, ", ")
}

// ListDeepSeekModels returns the model catalog from GET /models for the saved
// DeepSeek key, plus the source and the error, so the UI can tell a real refresh
// from the built-in fallback. After V4 Pro retirement the pro id is dropped.
func (a *App) ListDeepSeekModels() ModelCatalog {
	key := a.cfg.APIKey(config.ProviderDeepSeek)
	var (
		ids []string
		err error
	)
	if key != "" {
		client := deepseek.New(key, a.cfg.Get().DeepSeekModel)
		ctx := a.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		items, listErr := client.ListModels(ctx)
		err = listErr
		ids = make([]string, 0, len(items))
		for _, m := range items {
			ids = append(ids, m.ID)
		}
	}
	source, errMsg := "no-key", ""
	if key != "" {
		source, errMsg = catalogSource(err, len(ids))
	}
	if source != "api" {
		ids = append([]string{}, deepseek.FallbackModels()...)
	}
	ids = deepseek.OrderModels(deepseek.MergeKnownModels(ids))
	if appmeta.DeepSeekProRetired(time.Now()) {
		filtered := make([]string, 0, len(ids))
		for _, id := range ids {
			if strings.EqualFold(id, "deepseek-v4-pro") {
				continue
			}
			filtered = append(filtered, id)
		}
		ids = filtered
	}
	// Track the provider catalog: new/retired models surface as a chat notice.
	// Only a real API answer updates the snapshot — a fallback list must not
	// mark the catalog as "seen", otherwise a later real change goes unnoticed.
	if source == "api" {
		added, removed := deepseek.ModelDiff(a.cfg.DeepSeekModelsSeen(), ids)
		if len(added) > 0 || len(removed) > 0 {
			parts := make([]string, 0, 2)
			if len(added) > 0 {
				parts = append(parts, "новые: "+modelNames(added))
			}
			if len(removed) > 0 {
				parts = append(parts, "больше не доступны: "+modelNames(removed))
			}
			a.emit(agent.Event{Type: "notice", Content: "Система: список моделей DeepSeek изменился — " + strings.Join(parts, "; ")})
			_ = a.cfg.SetDeepSeekModelsSeen(ids)
		}
	}
	return modelCatalog(ids, source, errMsg, deepseek.DisplayName)
}

// PreferDeepSeekModel keeps the saved model when still listed; otherwise flash / first.
func (a *App) PreferDeepSeekModel(available []string) string {
	return deepseek.PreferModel(available, a.cfg.Get().DeepSeekModel)
}

// ListZaiModels returns model ids from GET {base}/models for the saved Z.ai key.
// Official free-tier ids are always merged in (API catalog often omits them).
// Source/Error tell the UI whether the answer really came from the API.
func (a *App) ListZaiModels() ModelCatalog {
	key := a.cfg.APIKey(config.ProviderZAI)
	var (
		out []string
		err error
	)
	if key == "" {
		out = append([]string{}, zai.FallbackModels()...)
	} else {
		client := zai.NewWithBaseURL(key, a.cfg.Get().ZaiModel, zai.BaseURLFor(a.cfg.ZaiEndpoint()))
		ctx := a.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		items, listErr := client.ListModels(ctx)
		err = listErr
		out = make([]string, 0, len(items))
		for _, m := range items {
			out = append(out, m.ID)
		}
	}
	source, errMsg := "no-key", ""
	if key != "" {
		source, errMsg = catalogSource(err, len(out))
	}
	if source != "api" {
		out = append([]string{}, zai.FallbackModels()...)
	}
	return modelCatalog(zai.OrderModels(zai.MergeFreeModels(out)), source, errMsg, nil)
}

// PreferZaiModel keeps the saved model when it is still available; otherwise
// prefers free-tier, then the first id in the list.
func (a *App) PreferZaiModel(available []string) string {
	return zai.PreferModel(available, a.cfg.Get().ZaiModel)
}

// GetZaiBalance best-effort remaining credits / Coding Plan quota for the saved key.
func (a *App) GetZaiBalance() zai.AccountBalance {
	key := a.cfg.APIKey(config.ProviderZAI)
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	bal := zai.FetchBalance(ctx, key, a.cfg.ZaiEndpoint())
	a.zaiBalMu.Lock()
	a.zaiBal = bal
	a.zaiBalMu.Unlock()
	return bal
}

// ListOpenRouterModels returns the whole OpenRouter catalogue in the order and
// grouping Settings shows it: curated agent models first, then the rest by
// category (coding / reasoning / general / pictures / audio / video). Every row
// carries its category and whether it supports tools, so the UI can group the
// list and warn when the picked model does not fit the task.
func (a *App) ListOpenRouterModels() ModelCatalog {
	key := a.cfg.APIKey(config.ProviderOpenRouter)
	if key == "" {
		return modelCatalogGroups(openrouter.Catalog(nil, 0), "no-key", "")
	}
	client := openrouter.New(key, a.cfg.Get().OpenRouterModel)
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	items, err := client.ListModels(ctx)
	source, errMsg := catalogSource(err, len(items))
	if source != "api" {
		return modelCatalogGroups(openrouter.Catalog(nil, 0), source, errMsg)
	}
	catalog := openrouter.Catalog(items, 50)
	ids := make([]string, 0, len(catalog))
	for _, it := range catalog {
		ids = append(ids, it.ID)
	}
	// Feed the selectable ids and their live prices into costing so the
	// Model prices view lists every model the dropdown offers, not just the
	// curated snapshot.
	costing.SetOpenRouterCatalog(ids, openRouterPricesFrom(items))
	return modelCatalogGroups(catalog, source, "")
}

// openRouterPricesFrom converts the GET /models pricing into costing.Prices
// (USD per 1M tokens); ids without a usable price are simply omitted.
func openRouterPricesFrom(items []openrouter.ModelInfo) map[string]costing.Prices {
	out := make(map[string]costing.Prices, len(items))
	for _, m := range items {
		if m.ID == "" {
			continue
		}
		in, hit, comp, ok := m.PricePer1M()
		if !ok {
			continue
		}
		out[m.ID] = costing.Prices{InputMiss: in, InputHit: hit, Completion: comp}
	}
	return out
}

// PreferOpenRouterModel keeps the saved model when still available; else default flash.
func (a *App) PreferOpenRouterModel(available []string) string {
	return openrouter.PreferModel(available, a.cfg.Get().OpenRouterModel)
}

// ListQwenModels fetches DashScope /models (curated fallback on error).
func (a *App) ListQwenModels() ModelCatalog {
	key := a.cfg.APIKey(config.ProviderQwen)
	if key == "" {
		return modelCatalog(qwen.OrderModels(qwen.FallbackModels()), "no-key", "", nil)
	}
	client := qwen.NewWithBaseURL(key, a.cfg.Get().QwenModel, a.cfg.QwenBaseURL())
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	items, err := client.ListModels(ctx)
	source, errMsg := catalogSource(err, len(items))
	if source != "api" {
		return modelCatalog(qwen.OrderModels(qwen.FallbackModels()), source, errMsg, nil)
	}
	return modelCatalog(qwen.OrderModels(qwen.MergeCurated(qwen.FilterModels(items, 60))), source, "", nil)
}

// PreferQwenModel keeps the saved model when still available; else qwen-plus.
func (a *App) PreferQwenModel(available []string) string {
	return qwen.PreferModel(available, a.cfg.Get().QwenModel)
}

// ListKimiModels fetches Moonshot GET /models (curated fallback on error).
func (a *App) ListKimiModels() ModelCatalog {
	key := a.cfg.APIKey(config.ProviderKimi)
	if key == "" {
		return modelCatalog(kimi.OrderModels(kimi.FallbackModels()), "no-key", "", kimi.DisplayName)
	}
	client := kimi.New(key, a.cfg.Get().KimiModel)
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	items, err := client.ListModels(ctx)
	source, errMsg := catalogSource(err, len(items))
	if source != "api" {
		return modelCatalog(kimi.OrderModels(kimi.FallbackModels()), source, errMsg, kimi.DisplayName)
	}
	return modelCatalog(kimi.OrderModels(kimi.MergeCurated(kimi.FilterModels(items, 60))), source, "", kimi.DisplayName)
}

// PreferKimiModel keeps the saved model when still available; else kimi-k3.1-pro.
func (a *App) PreferKimiModel(available []string) string {
	return kimi.PreferModel(available, a.cfg.Get().KimiModel)
}

// ListYandexModels fetches AI Studio /models (curated fallback on error).
func (a *App) ListYandexModels() ModelCatalog {
	key := a.cfg.APIKey(config.ProviderYandex)
	if key == "" {
		return modelCatalog(yandex.OrderModels(yandex.FallbackModels()), "no-key", "", nil)
	}
	client := yandex.New(key, a.cfg.YandexFolderID(), a.cfg.Get().YandexModel)
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	items, err := client.ListModels(ctx)
	source, errMsg := catalogSource(err, len(items))
	if source != "api" {
		return modelCatalog(yandex.OrderModels(yandex.FallbackModels()), source, errMsg, nil)
	}
	return modelCatalog(yandex.OrderModels(yandex.MergeCurated(yandex.FilterModels(items, 60))), source, "", nil)
}

// PreferYandexModel keeps the saved model when still available; else yandexgpt.
func (a *App) PreferYandexModel(available []string) string {
	return yandex.PreferModel(available, a.cfg.Get().YandexModel)
}

// GetOpenRouterBalance best-effort remaining prepaid credits for the saved key.
func (a *App) GetOpenRouterBalance() openrouter.AccountBalance {
	key := a.cfg.APIKey(config.ProviderOpenRouter)
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	bal := openrouter.FetchBalance(ctx, key)
	a.orBalMu.Lock()
	a.orBal = bal
	a.orBalMu.Unlock()
	return bal
}

// GetDeepSeekBalance returns GET /user/balance for the saved DeepSeek key.
func (a *App) GetDeepSeekBalance() deepseek.AccountBalance {
	key := a.cfg.APIKey(config.ProviderDeepSeek)
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	bal := deepseek.FetchBalance(ctx, key)
	// Баланс пишем в agent.log — после сбоя видно, был ли он низким, даже если
	// шапку никто не читал (инцидент 13.10.2026: баланс ушёл в ноль, а в логе
	// об этом не было ни строки).
	if bal.Source == "balance" {
		parts := make([]string, 0, len(bal.Wallets()))
		for _, w := range bal.Wallets() {
			parts = append(parts, fmt.Sprintf("%s total=%.4f grant=%.4f topup=%.4f",
				w.Currency, w.Available, w.Granted, w.ToppedUp))
		}
		a.logAgentLine(fmt.Sprintf("balance %s available=%t", strings.Join(parts, " | "), bal.IsAvailable))
	}
	a.dsBalMu.Lock()
	a.dsBal = bal
	a.dsBalMu.Unlock()
	return bal
}

// GetKimiBalance returns GET /users/me/balance for the saved Kimi key.
func (a *App) GetKimiBalance() kimi.AccountBalance {
	key := a.cfg.APIKey(config.ProviderKimi)
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	bal := kimi.FetchBalance(ctx, key)
	if bal.Source == "balance" {
		a.logAgentLine(fmt.Sprintf("kimi balance avail=%.4f voucher=%.4f cash=%.4f",
			bal.AvailableUSD, bal.VoucherUSD, bal.CashUSD))
	}
	a.kimiBalMu.Lock()
	a.kimiBal = bal
	a.kimiBalMu.Unlock()
	return bal
}

func (a *App) SaveActiveProvider(provider string) error {
	if err := a.cfg.SetActiveProvider(provider); err != nil {
		return err
	}
	a.refreshProvider()
	return nil
}

func (a *App) SaveAutoModels(on bool) error {
	if err := a.cfg.SetAutoModels(on); err != nil {
		return err
	}
	if !on {
		a.clearSessionStickyModels()
	}
	return nil
}

func (a *App) SaveToolConfirm(on bool) error {
	if on {
		// Подтверждения снова включены — забываем все «не спрашивать», чтобы
		// диалог действительно появлялся.
		a.clearAllowedTools()
	}
	return a.cfg.SetToolConfirm(on)
}

func (a *App) SavePlanMode(on bool) error {
	return a.cfg.SetPlanMode(on)
}

func (a *App) SaveNewsAI(on bool) error {
	return a.cfg.SetNewsAI(on)
}

func (a *App) SaveMaxCostUSD(v float64) error {
	return a.cfg.SetMaxCostUSD(v)
}

func (a *App) SaveSubagentsEnabled(on bool) error {
	return a.cfg.SetSubagentsEnabled(on)
}

func (a *App) SaveSubagentsMaxSteps(n int) error {
	return a.cfg.SetSubagentsMaxSteps(n)
}

func (a *App) SaveSubagentsAllowWrite(on bool) error {
	return a.cfg.SetSubagentsAllowWrite(on)
}

func (a *App) SaveSubagentsMaxPerRun(n int) error {
	return a.cfg.SetSubagentsMaxPerRun(n)
}

func (a *App) SaveSubagentsParallel(n int) error {
	return a.cfg.SetSubagentsParallel(n)
}

func (a *App) SaveLocalLite(on bool) error {
	return a.cfg.SetLocalLite(on)
}

// SaveLocalSkipRules — не подключать проектные правила на Local-серверах.
func (a *App) SaveLocalSkipRules(on bool) error {
	return a.cfg.SetLocalSkipRules(on)
}

// SetIDEContext records the file open in the in-app editor for the next agent turn.
func (a *App) SetIDEContext(path string, line int) {
	a.ideMu.Lock()
	a.ideFile = strings.TrimSpace(path)
	a.ideLine = line
	a.ideMu.Unlock()
}

func (a *App) ideContextText() string {
	a.ideMu.Lock()
	path := a.ideFile
	line := a.ideLine
	a.ideMu.Unlock()
	if path == "" {
		return ""
	}
	if line <= 0 {
		return "active_file=" + path
	}
	return fmt.Sprintf("active_file=%s\ncursor_line=%d", path, line)
}

// ResolveToolApproval answers a pending tool_ask (HITL) for the agent loop.
func (a *App) ResolveToolApproval(sessionID, callID string, allow bool) {
	key := strings.TrimSpace(sessionID) + "/" + strings.TrimSpace(callID)
	a.approveMu.Lock()
	ch := a.pendingApprove[key]
	delete(a.pendingApprove, key)
	a.approveMu.Unlock()
	if ch == nil {
		return
	}
	select {
	case ch <- allow:
	default:
	}
}

// ResolveUserAsk answers a pending ask_user tool call.
func (a *App) ResolveUserAsk(sessionID, callID, answer string) {
	key := strings.TrimSpace(sessionID) + "/" + strings.TrimSpace(callID)
	a.approveMu.Lock()
	ch := a.pendingAsk[key]
	delete(a.pendingAsk, key)
	a.approveMu.Unlock()
	if ch == nil {
		return
	}
	select {
	case ch <- answer:
	default:
	}
}

// AllowToolForSession запоминает «разрешить и не спрашивать» для одного
// инструмента во всех чатах: диалог подтверждения больше не повторяется для
// него и после перезапуска (или до повторного включения подтверждений).
func (a *App) AllowToolForSession(sessionID, name string) {
	key := toolAllowKey(sessionID, name)
	a.logAgentLine(fmt.Sprintf("[approve] store name=%q key=%q", name, key))
	if key == "" {
		return
	}
	a.approveMu.Lock()
	if a.allowTools == nil {
		a.allowTools = map[string]bool{}
	}
	a.allowTools[key] = true
	// Разрешаем заодно все уже висящие подтверждения этого же инструмента:
	// агент мог отправить несколько опасных вызовов одним пакетом — иначе после
	// «не спрашивать» всплыли бы ещё несколько таких же диалогов.
	for k, tool := range a.pendingApproveName {
		if tool != key {
			continue
		}
		if ch := a.pendingApprove[k]; ch != nil {
			select {
			case ch <- true:
			default:
			}
		}
	}
	names := make([]string, 0, len(a.allowTools))
	for k := range a.allowTools {
		names = append(names, k)
	}
	a.approveMu.Unlock()
	sort.Strings(names)
	if a.cfg != nil {
		_ = a.cfg.SetAllowedToolNames(names)
	}
}

// toolAllowed — пользователь уже разрешил этот инструмент в этом чате.
func (a *App) toolAllowed(sessionID, name string) bool {
	key := toolAllowKey(sessionID, name)
	if key == "" {
		return false
	}
	a.approveMu.Lock()
	defer a.approveMu.Unlock()
	return a.allowTools[key]
}

// clearAllowedTools забывает все ответы «разрешить и не спрашивать».
func (a *App) clearAllowedTools() {
	a.approveMu.Lock()
	a.allowTools = map[string]bool{}
	a.approveMu.Unlock()
	if a.cfg != nil {
		_ = a.cfg.SetAllowedToolNames(nil)
	}
}

func toolAllowKey(sessionID, name string) string {
	tool := strings.TrimSpace(name)
	if tool == "" {
		return ""
	}
	// Область — инструмент целиком (во всех чатах и проектах): иначе в соседнем
	// чате тот же инструмент переспрашивается заново и «не спрашивать» не работает.
	return tool
}

// scopeMutations сообщает, меняет ли вызов данные за границами проекта
// (Set-Content в чужой папке, Remove-Item вне проекта и т. п.). Читающие
// команды вне проекта возвращают false — их подтверждать не нужно.
func scopeMutations(runTools *tools.Registry, name, argsJSON string) bool {
	if runTools == nil {
		return false
	}
	issue := runTools.CommandScopeIssue(name, argsJSON)
	return issue != nil && issue.Mutating
}

// Approval waiting: сколько ждём ответа в диалоге «Разрешить инструмент?».
// Раньше ждали до watchdog'а (10 мин) и получали невнятное «инструмент не
// завершился» — хотя на самом деле ждали пользователя.
const (
	approvalWaitLimit = 5 * time.Minute
	approvalWaitHuman = "5 мин"
)

// waitToolApproval waits for the user's answer to a tool_ask dialog.
func (a *App) waitToolApproval(ctx context.Context, sessionID, callID, name, argsJSON string) (bool, error) {
	key := strings.TrimSpace(sessionID) + "/" + strings.TrimSpace(callID)
	ch := make(chan bool, 1)
	a.approveMu.Lock()
	if old := a.pendingApprove[key]; old != nil {
		select {
		case old <- false:
		default:
		}
	}
	a.pendingApprove[key] = ch
	a.pendingApproveName[key] = name
	a.approveMu.Unlock()
	defer func() {
		a.approveMu.Lock()
		if a.pendingApprove[key] == ch {
			delete(a.pendingApprove, key)
			delete(a.pendingApproveName, key)
		}
		a.approveMu.Unlock()
	}()

	_ = name
	_ = argsJSON
	select {
	case allow := <-ch:
		return allow, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

func (a *App) waitUserAsk(ctx context.Context, sessionID, callID, question string, options []string) (string, error) {
	key := strings.TrimSpace(sessionID) + "/" + strings.TrimSpace(callID)
	ch := make(chan string, 1)
	a.approveMu.Lock()
	if old := a.pendingAsk[key]; old != nil {
		select {
		case old <- "":
		default:
		}
	}
	a.pendingAsk[key] = ch
	a.approveMu.Unlock()
	defer func() {
		a.approveMu.Lock()
		if a.pendingAsk[key] == ch {
			delete(a.pendingAsk, key)
		}
		a.approveMu.Unlock()
	}()
	_ = question
	_ = options
	select {
	case ans := <-ch:
		if strings.TrimSpace(ans) == "" {
			return "", fmt.Errorf("user dismissed the question")
		}
		return ans, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (a *App) SaveTheme(theme string) error {
	return a.cfg.SetTheme(theme)
}

func (a *App) SaveUiFont(id string) error {
	return a.cfg.SetUiFont(id)
}

func (a *App) SaveMonoFont(id string) error {
	return a.cfg.SetMonoFont(id)
}

func (a *App) SaveAgentMaxSteps(steps int) error {
	return a.cfg.SetAgentMaxSteps(steps)
}

// SaveAgentWarnSteps stores the step count that triggers a long-run notice.
func (a *App) SaveAgentWarnSteps(steps int) error {
	return a.cfg.SetAgentWarnSteps(steps)
}

// SaveAgentStallMin stores how many minutes of silence on a step are tolerated
// before the run is aborted with an explanation (-1 = watchdog off).
func (a *App) SaveAgentStallMin(min int) error {
	return a.cfg.SetAgentStallMin(min)
}

// applyHTTPConfig применяет сетевые настройки провайдеров (Settings → Network):
// протокол (h2 / http1.1) и h2 keepalive. Вызывается на старте и при сохранении.
func (a *App) applyHTTPConfig() {
	mode := llm.HTTPProtocol(a.cfg.HTTPProtocolMode())
	llm.SetHTTPProtocol(mode)
	ping := a.cfg.HTTP2Ping()
	llm.SetHTTP2Keepalive(ping)
	a.logAgentLine(fmt.Sprintf("llm http protocol=%s keepalive=%s", mode, ping))
}

// applyEgressConfig включает или выключает Remote LLM Egress (CONNECT через VPS).
// При включении без токена/endpoint — fail-closed: egress не активен, прямой
// выход тоже не подставляем «молча» в обход настройки (запросы упадут, пока
// пользователь не починит туннель или не выключит режим).
func (a *App) applyEgressConfig() {
	on, endpoint, _ := a.cfg.EgressConfig()
	token := a.cfg.EgressToken()
	if !on {
		llm.ClearEgressProxy()
		a.logAgentLine("llm egress=off")
		return
	}
	endpoint = egress.NormalizeEndpoint(endpoint)
	if endpoint == "" || strings.TrimSpace(token) == "" {
		// Fail-closed: не уходим на домашний IP «молча».
		llm.SetEgressRequired(true)
		a.logAgentLine(fmt.Sprintf("llm egress=required-but-misconfigured endpoint=%q token=%t", endpoint, token != ""))
		return
	}
	if err := llm.SetEgressProxy(endpoint, token); err != nil {
		llm.SetEgressRequired(true)
		a.logAgentLine(fmt.Sprintf("llm egress=error %v", err))
		return
	}
	a.logAgentLine(fmt.Sprintf("llm egress=on endpoint=%s", endpoint))
}

// SaveEgress сохраняет Remote LLM Egress (Settings → Network).
// token: пустая строка при уже сохранённом токене означает «не менять»;
// чтобы сбросить токен — clearToken=true.
func (a *App) SaveEgress(on bool, endpoint, token, extraHosts string, clearToken bool) error {
	if err := a.cfg.SetEgress(on, endpoint, extraHosts); err != nil {
		return err
	}
	if clearToken {
		if err := a.cfg.SetEgressToken(""); err != nil {
			return err
		}
	} else if strings.TrimSpace(token) != "" {
		if err := a.cfg.SetEgressToken(token); err != nil {
			return err
		}
	}
	a.applyEgressConfig()
	return nil
}

// ProbeEgress проверяет CONNECT к daemon'у (без расхода API-ключа).
func (a *App) ProbeEgress(endpoint, token string) map[string]any {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		_, endpoint, _ = a.cfg.EgressConfig()
	}
	token = strings.TrimSpace(token)
	if token == "" {
		token = a.cfg.EgressToken()
	}
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	r := egress.Probe(ctx, endpoint, token, "api.deepseek.com")
	return map[string]any{
		"ok":      r.OK,
		"latency": r.Latency,
		"error":   r.Error,
		"target":  r.Target,
	}
}

// SaveAgentNarration выбирает режим пояснений агента (Settings → Agent):
// "auto" — по обстановке (по умолчанию), "always" — рассказывать значимые шаги,
// "never" — молчать и выдавать только результат.
func (a *App) SaveAgentNarration(mode string) error {
	return a.cfg.SetAgentNarrationMode(mode)
}

// SaveWebToolsProvider выбирает движок веб-поиска и загрузки страниц (Settings → Agent):
// "auto" — DeepSeek Search & Fetch при наличии ключа DeepSeek, иначе DuckDuckGo;
// "deepseek" — только DeepSeek (с откатом на DuckDuckGo при ошибках API);
// "duckduckgo" — скрейп выдачи и прямой GET.
func (a *App) SaveWebToolsProvider(v string) error {
	return a.cfg.SetWebToolsProvider(v)
}

// SaveHTTPProtocol выбирает протокол для запросов к провайдерам:
// "auto" — HTTP/2, если сервер умеет; "http11" — только HTTP/1.1 (h2 выключен).
// Второй режим помогает, когда CDN/DPI рвут длинные SSE-потоки:
// «connection reset by peer» в середине ответа.
func (a *App) SaveHTTPProtocol(mode string) error {
	if err := a.cfg.SetHTTPProtocolMode(mode); err != nil {
		return err
	}
	a.applyHTTPConfig()
	return nil
}

// SaveHTTP2PingSec задаёт HTTP/2 keepalive: через сколько секунд тишины
// отправлять PING (0 = по умолчанию, <0 = выключить). PING держит соединение
// живым на стороне роутера/NAT/DPI и быстрее замечает мёртвый поток.
func (a *App) SaveHTTP2PingSec(sec int) error {
	if err := a.cfg.SetHTTP2Ping(sec); err != nil {
		return err
	}
	a.applyHTTPConfig()
	return nil
}

// applyUpdateSource применяет настройку зеркала обновлений (Settings →
// Обновления). При включённом зеркале проверка и скачивание идут сначала с него,
// а при любой ошибке (нет сети до дома, зеркало недоступно) — с GitHub.
// По умолчанию зеркала нет: публичная сборка знает только GitHub.
func (a *App) applyUpdateSource() {
	on, url := a.cfg.UpdateMirror()
	if !on {
		update.ConfigureMirror(nil)
		a.logAgentLine("update source=github")
		return
	}
	token := a.cfg.UpdateMirrorToken()
	update.ConfigureMirror(&update.Mirror{BaseURL: url, Token: token})
	a.logAgentLine(fmt.Sprintf("update source=mirror url=%s token=%t", url, token != ""))
}

// SaveUpdateMirror включает своё зеркало релизов, сохраняет его адрес и
// необязательный токен (для приватного зеркала). Пустой адрес — снова GitHub.
func (a *App) SaveUpdateMirror(on bool, url, token string) error {
	if err := a.cfg.SetUpdateMirror(on, url); err != nil {
		return err
	}
	if err := a.cfg.SetUpdateMirrorToken(token); err != nil {
		return err
	}
	a.applyUpdateSource()
	return nil
}

// SaveAgentRetryCount stores how many reconnect attempts one step makes after a
// dropped stream (0 = default).
func (a *App) SaveAgentRetryCount(n int) error {
	return a.cfg.SetAgentRetryCount(n)
}

// SaveAgentRetryBudgetSec stores the total wait budget of one reconnect series.
func (a *App) SaveAgentRetryBudgetSec(sec int) error {
	return a.cfg.SetAgentRetryBudgetSec(sec)
}

// noteNetworkDrop считает обрывы соединения с LLM (переподключения) для
// диагностики в Settings → Network и пишет строку в agent.log.
func (a *App) noteNetworkDrop(_ int, err error) {
	text := ""
	if err != nil {
		text = err.Error()
	}
	a.netMu.Lock()
	a.netDrops++
	a.netLastDrop = text
	a.netLastDropA = time.Now()
	a.netMu.Unlock()
}

// ResetNetworkStats обнуляет счётчик обрывов связи.
func (a *App) ResetNetworkStats() {
	a.netMu.Lock()
	a.netDrops = 0
	a.netLastDrop = ""
	a.netLastDropA = time.Time{}
	a.netMu.Unlock()
}

// networkStats отдаёт счётчик обрывов, последнюю ошибку и её время (для UI).
func (a *App) networkStats() (int, string, string) {
	a.netMu.Lock()
	defer a.netMu.Unlock()
	at := ""
	if !a.netLastDropA.IsZero() {
		at = a.netLastDropA.Format("15:04:05")
	}
	return a.netDrops, a.netLastDrop, at
}

// SaveGitAuth is deprecated: Git uses OS credential helpers / SSH keys.
// Calling it clears any leftover in-app secrets.
func (a *App) SaveGitAuth(_, _ string) error {
	return a.cfg.SetGitAuth("", "")
}

// --- workspace ---

// restoreProject возвращает в список проект из RecentProjects после запуска:
// обычную папку или рабочее пространство из нескольких папок.
func (a *App) restoreProject(path string) {
	if def, ok := a.cfg.GetWorkspace(path); ok {
		// Недоступная папка (отключённый диск) не должна ронять всё пространство:
		// берём только те, что на месте.
		var alive []string
		for _, r := range def.Roots {
			if st, err := os.Stat(r); err == nil && st.IsDir() {
				alive = append(alive, r)
			}
		}
		if len(alive) == 0 {
			return
		}
		_ = os.MkdirAll(def.Key, 0o700)
		if _, err := a.ws.UpsertWorkspace(def.Key, def.Name, alive); err == nil {
			_, _ = a.ws.Open(def.Key)
		}
		return
	}
	_, _ = a.ws.Open(path)
	a.applyPersistedRoots(path)
}

// applyPersistedRoots re-attaches extra folders to a workspace after restart.
func (a *App) applyPersistedRoots(anchor string) {
	for _, r := range a.cfg.GetProjectRoots(anchor) {
		_, _ = a.ws.AddRoot(anchor, r)
	}
}

func (a *App) persistProjectRoots(anchor string, roots []string) error {
	if def, ok := a.cfg.GetWorkspace(anchor); ok {
		def.Roots = append([]string{}, roots...)
		return a.cfg.SaveWorkspace(def)
	}
	extra := make([]string, 0, len(roots))
	for _, r := range roots {
		if r != "" && r != anchor {
			extra = append(extra, r)
		}
	}
	return a.cfg.SetProjectRoots(anchor, extra)
}

func (a *App) projectByPath(path string) *workspace.Project {
	for _, p := range a.ws.List() {
		if p.Path == path {
			return &p
		}
	}
	return nil
}

// resolveProjectSwitch резолвит проект для тула switch_project и отдаёт маркер,
// по которому раннер завершает прогон, а приложение переключает проект.
func (a *App) resolveProjectSwitch(ctx context.Context, name, handoff string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("project is required")
	}
	projects := a.ws.List()
	var target string
	names := make([]string, 0, len(projects))
	for _, p := range projects {
		names = append(names, p.Name)
		if strings.EqualFold(p.Name, name) || strings.EqualFold(p.Path, name) {
			target = p.Path
			break
		}
	}
	if target == "" {
		if st, err := os.Stat(name); err == nil && st.IsDir() {
			target = name
		}
	}
	if target == "" {
		return "", fmt.Errorf("проект %q не найден; доступные: %s", name, strings.Join(names, ", "))
	}
	payload, _ := json.Marshal(map[string]any{
		"__switch_project__": map[string]any{"path": target, "handoff": handoff},
	})
	return string(payload), nil
}

// GitHosts отдаёт список хостингов для настроек, с флагом наличия токена
// (сами токены в UI и логи не уходят).
func (a *App) GitHosts() []map[string]any {
	out := []map[string]any{}
	for _, h := range a.cfg.GitHostsList() {
		out = append(out, map[string]any{
			"name":         h.Name,
			"kind":         h.Kind,
			"baseUrl":      h.BaseURL,
			"sshBase":      h.SSHBase,
			"owner":        h.Owner,
			"pushToCreate": h.PushToCreate,
			"default":      h.Default,
			"hasToken":     a.cfg.GitTokenFor(h.Name) != "",
		})
	}
	return out
}

// SaveGitHosts сохраняет список хостингов (имя, тип, адреса, владелец).
func (a *App) SaveGitHosts(hosts []config.GitHost) error {
	if err := a.cfg.SetGitHosts(hosts); err != nil {
		return err
	}
	a.logAgentLine(fmt.Sprintf("git hosts saved: %d", len(hosts)))
	return nil
}

// SaveGitTokenFor сохраняет токен хостинга (нужен только для создания репозитория
// по API; push идут через обычный git на машине).
func (a *App) SaveGitTokenFor(host, token string) error {
	return a.cfg.SetGitTokenFor(host, token)
}

// createProjectForAgent — тул create_project: папка → git init с первым коммитом
// → пустой репозиторий на Gitea/GitHub → push → проект в дашборде. Возвращает
// маркер switch_project, чтобы прогон переехал в новый проект.
//
// Ошибка хостинга не отменяет локальную часть: проект уже создан и открыт, а в
// ответе будет сказано, что именно не получилось (нет токена, нет прав, занято
// имя) — так пользователь не теряет работу из-за сети.
func (a *App) createProjectForAgent(ctx context.Context, args tools.CreateProjectArgs) (string, error) {
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return "", fmt.Errorf("name is required")
	}
	if strings.ContainsAny(name, `/\:*?"<>| `) {
		return "", fmt.Errorf("имя проекта %q содержит недопустимые символы: пробелы и / \\ : * ? \" < > |", name)
	}
	parent := strings.TrimSpace(args.Dir)
	if parent == "" {
		parent = a.projectDialogDir()
	}
	p, err := a.ws.NewFolder(parent, name)
	if err != nil {
		return "", err
	}
	if absParent, err := filepath.Abs(parent); err == nil {
		_ = a.cfg.SetLastProjectParent(absParent)
	}

	notes := []string{}
	if _, err := a.tools.Git.InitRepo(p.Path, name, args.Description); err != nil {
		return "", fmt.Errorf("репозиторий создан в %s, но git init не удался: %w", p.Path, err)
	}
	notes = append(notes, "локальный репозиторий создан, первый коммит сделан")

	remoteURL := ""
	// Хостинг ищем по имени из настроек («Home», «kalinamall», «github»). Если не
	// указан — берём помеченный default.
	hostName := strings.TrimSpace(args.Remote)
	host, hostOK := gitrepo.Host{}, false
	if hostName != "" && !strings.EqualFold(hostName, "none") && !strings.EqualFold(hostName, "local") {
		if h, ok := a.cfg.GitHostByName(hostName); ok {
			host = hostFromConfig(h)
			hostOK = true
		} else if h, ok := a.cfg.DefaultGitHost(); ok {
			host = hostFromConfig(h)
			hostOK = true
			notes = append(notes, fmt.Sprintf("хостинг %q не найден — взял по умолчанию (%s)", hostName, host.Name))
		} else {
			notes = append(notes, fmt.Sprintf("хостинг %q не найден в настройках; проект остался локальным", hostName))
		}
	} else if hostName == "" {
		if h, ok := a.cfg.DefaultGitHost(); ok {
			host = hostFromConfig(h)
			hostOK = true
		}
	}
	if hostOK {
		owner := host.OwnerOr(args.Owner)
		token := a.cfg.GitTokenFor(host.Name)
		sshURL, httpsURL := host.RepoURLs(owner, name)
		created := false
		if token != "" {
			res, err := gitrepo.NewClient().Create(ctx, gitrepo.Request{
				Kind:        host.KindOf(),
				BaseURL:     host.BaseURL,
				Token:       token,
				Owner:       owner,
				Name:        name,
				Description: args.Description,
				Private:     args.Private,
			})
			if err != nil {
				notes = append(notes, fmt.Sprintf("репозиторий на %s не создан: %v", host.Name, err))
			} else {
				created = true
				if s := strings.TrimSpace(res.SSHURL); s != "" {
					sshURL = s
				}
				if c := strings.TrimSpace(res.CloneURL); c != "" {
					httpsURL = c
				}
				if page := strings.TrimSpace(res.HTMLURL); page != "" {
					notes = append(notes, "страница: "+page)
				}
			}
		} else if host.PushToCreate {
			// Gitea умеет создавать репозиторий первым push-ем: токен не нужен,
			// работает по уже настроенным на машине ключам.
			created = true
			notes = append(notes, "хостинг без токена — репозиторий создаю первым push-ем")
		} else {
			notes = append(notes, fmt.Sprintf("у хостинга %s нет токена и не включено создание push-ем — "+
				"репозиторий не создан, проект остался локальным", host.Name))
		}
		if created {
			remoteURL = sshURL
			if remoteURL == "" {
				remoteURL = httpsURL
			}
			if remoteURL == "" {
				notes = append(notes, "не удалось собрать адрес репозитория (проверьте baseUrl/sshBase хостинга)")
			} else {
				notes = append(notes, fmt.Sprintf("origin → %s", remoteURL))
			}
		}
	}

	if remoteURL != "" {
		if err := a.tools.Git.AddRemote(p.Path, "origin", remoteURL); err != nil {
			notes = append(notes, "remote не добавлен: "+err.Error())
		} else if out, err := a.tools.Git.PushIn(p.Path, "origin", "master"); err != nil {
			notes = append(notes, "push не прошёл: "+firstLine(out+"; "+err.Error()))
		} else {
			notes = append(notes, "ветка master запушена в origin")
		}
	}

	a.logAgentLine("create_project: " + p.Path + " → " + strings.Join(notes, "; "))
	handoff := fmt.Sprintf("Проект %s создан (%s). Дальше работаем в нём: %s.",
		name, p.Path, strings.Join(notes, "; "))
	payload, _ := json.Marshal(map[string]any{
		"__switch_project__": map[string]any{"path": p.Path, "handoff": handoff},
		"summary":            handoff,
		"repoUrl":            remoteURL,
	})
	return string(payload), nil
}

// hostFromConfig превращает настройку хостинга в gitrepo.Host.
func hostFromConfig(h config.GitHost) gitrepo.Host {
	return gitrepo.Host{
		Name:         h.Name,
		Kind:         h.Kind,
		BaseURL:      h.BaseURL,
		SSHBase:      h.SSHBase,
		Owner:        h.Owner,
		PushToCreate: h.PushToCreate,
	}
}

// firstLine обрезает длинный вывод git до одной строки для сообщений.
func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len([]rune(s)) > 200 {
		s = string([]rune(s)[:200])
	}
	return s
}

func (a *App) ListProjects() []workspace.Project {
	list := a.ws.List()
	for i := range list {
		list[i].Locked = a.cfg.IsProjectLocked(list[i].Path)
	}
	return list
}

// SetProjectLocked puts a workspace on lock (or takes it off). While locked the
// chat cannot send messages and the agent will not run there, so unrelated
// remarks are not sent into the wrong project.
func (a *App) SetProjectLocked(path string, locked bool) error {
	if err := a.cfg.SetProjectLocked(path, locked); err != nil {
		return err
	}
	runtime.EventsEmit(a.ctx, "projects:changed", nil)
	return nil
}

// PickProjectDir asks for an existing folder to open as a project.
func (a *App) PickProjectDir() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Open Project",
		DefaultDirectory: a.projectDialogDir(),
	})
}

// PickProjectParentDir asks for the folder that will contain a new project.
func (a *App) PickProjectParentDir() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Create Project — папка для нового проекта",
		DefaultDirectory: a.projectDialogDir(),
	})
}

// DefaultProjectParentDir is where a new project goes when the user has not
// picked a folder yet — the dialog prefills this value.
func (a *App) DefaultProjectParentDir() string {
	return a.projectDialogDir()
}

// projectDialogDir picks the starting folder for the project dialogs: the last
// folder a project was created in, else the parent of the active project, else
// the home directory.
func (a *App) projectDialogDir() string {
	if dir := strings.TrimSpace(a.cfg.LastProjectParent()); dir != "" {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return dir
		}
	}
	if root, err := a.ws.PrimaryRoot(); err == nil && root != "" {
		return filepath.Dir(root)
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return ""
}

// CreateProject creates the folder <parentDir>/<name> and opens it as a
// project, so a new project can start without an existing folder on disk.
// An empty parentDir falls back to DefaultProjectParentDir.
func (a *App) CreateProject(parentDir, name string) (*workspace.Project, error) {
	parent := strings.TrimSpace(parentDir)
	if parent == "" {
		parent = a.projectDialogDir()
	}
	p, err := a.ws.NewFolder(parent, name)
	if err != nil {
		return nil, err
	}
	if absParent, err := filepath.Abs(parent); err == nil {
		_ = a.cfg.SetLastProjectParent(absParent)
	}
	return a.OpenProject(p.Path)
}

// RemoveTodos убирает пункты плана вручную (ПКМ по пункту ToDo в чате).
func (a *App) RemoveTodos(ids []string) ([]map[string]any, error) {
	items := a.tools.Todos.Remove(ids)
	a.emitTodos(items)
	return todoRows(items), nil
}

// ClearTodos убирает выполненные пункты (completedOnly=true) или весь план.
func (a *App) ClearTodos(completedOnly bool) ([]map[string]any, error) {
	items := a.tools.Todos.Clear(completedOnly)
	a.emitTodos(items)
	return todoRows(items), nil
}

func (a *App) emitTodos(items []tools.Todo) {
	data, err := json.Marshal(items)
	if err != nil {
		return
	}
	if items == nil {
		data = []byte("[]")
	}
	a.emitFor(a.sessionID, agent.Event{Type: "todos", Content: string(data)})
}

func todoRows(items []tools.Todo) []map[string]any {
	rows := make([]map[string]any, 0, len(items))
	for _, t := range items {
		rows = append(rows, map[string]any{"id": t.ID, "content": t.Content, "status": t.Status})
	}
	return rows
}

// CloneRepo клонирует репозиторий в выбранную папку и сразу открывает его как
// проект. Для GitHub сначала REST zipball, затем SSH/HTTPS. CancelClone обрывает.
func (a *App) CloneRepo(rawURL, parentDir string) (map[string]any, error) {
	ctx, cancel := context.WithCancel(context.Background())
	a.cloneMu.Lock()
	if a.cloneCancel != nil {
		a.cloneCancel()
	}
	a.cloneCancelGen++
	gen := a.cloneCancelGen
	a.cloneCancel = cancel
	a.cloneMu.Unlock()
	defer func() {
		cancel()
		a.cloneMu.Lock()
		if a.cloneCancelGen == gen {
			a.cloneCancel = nil
		}
		a.cloneMu.Unlock()
	}()

	res, err := func() (*gitx.CloneResult, error) {
		// Прогресс клонирования — в диалог: скачивание zipball, распаковка, git clone.
		// Без этого на большом репозитории видно только «Клонирую…» и непонятно,
		// работает оно или повисло.
		a.tools.Git.OnProgress = func(p gitx.Progress) {
			runtime.EventsEmit(a.ctx, "clone:progress", map[string]any{
				"phase":   p.Phase,
				"percent": p.Percent,
				"detail":  p.Detail,
			})
		}
		defer func() { a.tools.Git.OnProgress = nil }()
		return a.tools.Git.Clone(ctx, rawURL, parentDir)
	}()
	if err != nil {
		return nil, err
	}
	runtime.EventsEmit(a.ctx, "clone:progress", map[string]any{
		"phase": "open", "percent": -1, "detail": "открываю проект",
	})
	p, err := a.OpenProject(res.Path)
	if err != nil {
		return nil, fmt.Errorf("репозиторий склонирован в %s, но проект не открылся: %w", res.Path, err)
	}
	if abs, err := filepath.Abs(strings.TrimSpace(parentDir)); err == nil {
		_ = a.cfg.SetLastProjectParent(abs)
	}
	return map[string]any{
		"path":   p.Path,
		"name":   p.Name,
		"method": res.Method,
		"url":    res.UsedURL,
	}, nil
}

// CancelClone обрывает текущий CloneRepo (git clone / скачивание zipball) и
// чистит недокачанную папку на стороне gitx.
func (a *App) CancelClone() {
	a.cloneMu.Lock()
	cancel := a.cloneCancel
	a.cloneMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// CloneTargetPath — предпросмотр папки, куда ляжет репозиторий (для диалога Clone).
func (a *App) CloneTargetPath(rawURL, parentDir string) (string, error) {
	return a.tools.Git.CloneTarget(rawURL, parentDir)
}

func (a *App) OpenProject(path string) (*workspace.Project, error) {
	p, err := a.ws.Open(path)
	if err != nil {
		return nil, err
	}
	_ = a.cfg.AddRecentProject(p.Path)
	_ = a.cfg.SetLastProject(p.Path)
	a.applyPersistedRoots(p.Path)
	if updated := a.projectByPath(p.Path); updated != nil {
		p = updated
	}
	a.loadRules()
	// Другой проект — другой рабочий каталог для MCP-серверов без своего cwd.
	a.syncMCPFromConfig()
	return p, nil
}

// workspaceBrief — компактная карта символов для промпта: одна на проект или по
// блоку на каждую папку рабочего пространства (бюджет делится поровну).
func workspaceBrief(folders []workspace.Folder, budget int) string {
	switch len(folders) {
	case 0:
		return ""
	case 1:
		idx, err := projindex.Default().Get(folders[0].Path)
		if err != nil {
			return ""
		}
		return projindex.Brief(idx, budget)
	}
	per := budget / len(folders)
	if per < 500 {
		per = 500
	}
	parts := make([]string, 0, len(folders))
	for _, f := range folders {
		idx, err := projindex.Default().Get(f.Path)
		if err != nil {
			continue
		}
		if b := projindex.Brief(idx, per); b != "" {
			parts = append(parts, "### "+f.Name+"\n"+b)
		}
	}
	return strings.Join(parts, "\n\n")
}

// workspaceFoldersBlock объясняет модели устройство рабочего пространства из
// нескольких папок. Для одной папки пусто — поведение проекта не меняется.
func workspaceFoldersBlock(folders []workspace.Folder) string {
	if len(folders) < 2 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<workspace_folders>\nThis workspace has %d separate folders (projects). Every path in tools starts with the folder name, e.g. %s/README.md.\n", len(folders), folders[0].Name)
	for _, f := range folders {
		fmt.Fprintf(&b, "- %s = %s\n", f.Name, filepath.ToSlash(f.Path))
	}
	b.WriteString("Search tools (grep, glob, find_files, find_symbol, project_search) cover all folders; pass path=<folder> to narrow.\n")
	b.WriteString("run_terminal requires cwd = the folder to run in (e.g. cwd=\"" + folders[0].Name + "\"). git_* take repo = folder name; git_status/git_diff without repo show every folder; commit and push one repository at a time.\n")
	b.WriteString("</workspace_folders>")
	return b.String()
}

// workspacesDir — где лежат служебные папки-ключи рабочих пространств.
func (a *App) workspacesDir() (string, error) {
	base, err := a.cfg.AppDataDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "workspaces")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// workspaceKeyDirOwned — папка действительно служебная (лежит прямо в
// <AppData>/workspaces): только такую можно удалять вместе с пространством.
func (a *App) workspaceKeyDirOwned(path string) bool {
	base, err := a.workspacesDir()
	if err != nil {
		return false
	}
	return filepath.Clean(filepath.Dir(path)) == filepath.Clean(base)
}

// defaultWorkspaceName — имя по умолчанию из названий папок: «api + web + docs».
func defaultWorkspaceName(roots []string) string {
	names := make([]string, 0, 3)
	for i, r := range roots {
		if i == 3 {
			names = append(names, "…")
			break
		}
		names = append(names, filepath.Base(r))
	}
	return strings.Join(names, " + ")
}

// CreateWorkspace создаёт рабочее пространство из нескольких папок и открывает
// его: один чат, в котором агент видит все папки сразу. Папки на диске не
// копируются и не меняются — пространство хранит только их список.
func (a *App) CreateWorkspace(name string, roots []string) (*workspace.Project, error) {
	clean, err := workspace.CleanRoots(roots)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = defaultWorkspaceName(clean)
	}
	base, err := a.workspacesDir()
	if err != nil {
		return nil, err
	}
	id := make([]byte, 6)
	if _, err := crand.Read(id); err != nil {
		return nil, err
	}
	key := filepath.Join(base, "ws-"+hex.EncodeToString(id))
	if err := os.MkdirAll(key, 0o700); err != nil {
		return nil, err
	}
	if err := a.cfg.SaveWorkspace(config.WorkspaceDef{Key: key, Name: name, Roots: clean}); err != nil {
		_ = os.RemoveAll(key)
		return nil, err
	}
	if _, err := a.ws.UpsertWorkspace(key, name, clean); err != nil {
		_ = a.cfg.RemoveWorkspace(key)
		_ = os.RemoveAll(key)
		return nil, err
	}
	return a.OpenProject(key)
}

// UpdateWorkspace меняет имя и список папок существующего рабочего пространства.
func (a *App) UpdateWorkspace(key, name string, roots []string) (*workspace.Project, error) {
	def, ok := a.cfg.GetWorkspace(key)
	if !ok {
		return nil, fmt.Errorf("рабочее пространство не найдено: %s", key)
	}
	clean, err := workspace.CleanRoots(roots)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = defaultWorkspaceName(clean)
	}
	p, err := a.ws.UpsertWorkspace(def.Key, name, clean)
	if err != nil {
		return nil, err
	}
	def.Name, def.Roots = name, clean
	if err := a.cfg.SaveWorkspace(def); err != nil {
		return nil, err
	}
	a.loadRules()
	runtime.EventsEmit(a.ctx, "projects:changed", nil)
	return p, nil
}

// PickProjectRootDir asks for a folder to merge into the active workspace.
func (a *App) PickProjectRootDir() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Add folder to workspace",
		DefaultDirectory: a.projectDialogDir(),
	})
}

// AddProjectRoot merges an existing folder into a workspace.
func (a *App) AddProjectRoot(projectPath, root string) (*workspace.Project, error) {
	p, err := a.ws.AddRoot(projectPath, root)
	if err != nil {
		return nil, err
	}
	_ = a.persistProjectRoots(p.Path, p.Roots)
	return p, nil
}

// AddProjectRoots merges several folders into a workspace за один заход: диалог
// выбора папки у Wails одиночный, поэтому пачка приходит либо из «Выбрать ещё…»
// в интерфейсе, либо из drag&drop, где в окно падают сразу несколько путей.
func (a *App) AddProjectRoots(projectPath string, roots []string) (*workspace.Project, error) {
	var out *workspace.Project
	for _, root := range roots {
		p, err := a.ws.AddRoot(projectPath, root)
		if err != nil {
			if out == nil && len(roots) == 1 {
				return nil, err
			}
			continue // одна недоступная папка не отменяет остальные
		}
		out = p
	}
	if out == nil {
		return nil, fmt.Errorf("ни одну папку не удалось добавить")
	}
	_ = a.persistProjectRoots(out.Path, out.Roots)
	return out, nil
}

// PathIsDir — проверка для drag&drop: в окно могут уронить и файл, и папку.
func (a *App) PathIsDir(path string) bool {
	st, err := os.Stat(strings.TrimSpace(path))
	return err == nil && st.IsDir()
}

// RemoveProjectRoot detaches a folder from a workspace.
func (a *App) RemoveProjectRoot(projectPath, root string) (*workspace.Project, error) {
	p, err := a.ws.RemoveRoot(projectPath, root)
	if err != nil {
		return nil, err
	}
	_ = a.persistProjectRoots(p.Path, p.Roots)
	return p, nil
}

// ProjectHasChats reports whether the project has non-empty chat sessions on disk.
func (a *App) ProjectHasChats(path string) (bool, error) {
	if a.chats == nil {
		return false, nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false, err
	}
	return a.chats.HasMeaningfulChats(abs)
}

// CloseProject removes a project from the open list.
// chatAction: "" (no chat file / already handled), "delete", or "archive".
// Returns the newly active project (may be nil).
func (a *App) CloseProject(path, chatAction string) (*workspace.Project, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	wasActive := false
	if root, err := a.ws.ActiveRoot(); err == nil && root == abs {
		wasActive = true
		a.StopAgentSession("")
	}
	switch strings.ToLower(strings.TrimSpace(chatAction)) {
	case "delete":
		if a.chats != nil {
			if err := a.chats.DeleteBundle(abs); err != nil {
				return nil, err
			}
		}
	case "archive":
		if a.chats != nil {
			if _, err := a.chats.ArchiveAllSessions(abs); err != nil {
				return nil, err
			}
		}
	case "", "none", "keep":
		// leave chat files on disk
	default:
		return nil, fmt.Errorf("unknown chat action: %s", chatAction)
	}
	next, err := a.ws.Close(abs)
	if err != nil {
		return nil, err
	}
	_ = a.cfg.RemoveRecentProject(abs)
	_ = a.cfg.SetProjectRoots(abs, nil)
	if _, ok := a.cfg.GetWorkspace(abs); ok {
		// Рабочее пространство целиком живёт в настройках: папки с кодом остаются
		// на диске, удаляется только определение и служебная папка-ключ.
		_ = a.cfg.RemoveWorkspace(abs)
		if a.workspaceKeyDirOwned(abs) {
			_ = os.RemoveAll(abs)
		}
	}
	if wasActive {
		a.mu.Lock()
		a.history = nil
		a.sessionID = ""
		a.mu.Unlock()
		if next != nil {
			a.loadRules()
			_ = a.loadActiveIntoMemory()
		} else {
			a.loadRules()
		}
	}
	return next, nil
}

func (a *App) ListDir(rel string) ([]workspace.Entry, error) {
	return a.ws.ListDir(rel)
}

func (a *App) ReadFile(rel string) (string, error) {
	return a.ws.ReadFile(rel)
}

func (a *App) WriteFile(rel, content string) error {
	return a.ws.WriteFile(rel, content)
}

// --- chat sessions (multitasking) ---

func (a *App) projectKey() string {
	root, err := a.ws.ActiveRoot()
	if err != nil {
		return ""
	}
	return root
}

func (a *App) loadActiveIntoMemory() error {
	if a.chats == nil {
		a.mu.Lock()
		a.history = nil
		a.sessionID = ""
		a.mu.Unlock()
		return nil
	}
	b, err := a.chats.List(a.projectKey())
	if err != nil {
		return err
	}
	sess, err := a.chats.Get(a.projectKey(), b.ActiveID)
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.sessionID = sess.ID
	a.history = append([]llm.Message{}, sess.History...)
	a.mu.Unlock()
	return nil
}

// ChatTranscript — транскрипт чата вместе с идентификатором его сессии. Пара
// «сессия + транскрипт» обязана приходить одним вызовом: если id брать из одного
// источника, а элементы из другого, транскрипт чужого проекта уедет в этот чат
// (и потом перезапишет его при автосохранении).
type ChatTranscript struct {
	SessionID string `json:"sessionId"`
	Project   string `json:"project"`
	ItemsJSON string `json:"itemsJson"`
	// HistoryLen — сколько сообщений (llm.Message) лежит в истории сессии.
	// Нужен фронту, чтобы отличить «чат действительно пуст» от «транскрипт
	// потерялся при перезагрузке WebView, а история на диске цела».
	HistoryLen int `json:"historyLen"`
}

// LoadChatTranscript возвращает активный чат указанного проекта (пусто — текущий)
// вместе с id сессии, к которой этот транскрипт принадлежит. Используйте его
// вместо пары ListChatSessions + LoadChat.
func (a *App) LoadChatTranscript(projectPath string) (*ChatTranscript, error) {
	if a.chats == nil {
		return &ChatTranscript{ItemsJSON: "[]"}, nil
	}
	if strings.TrimSpace(projectPath) == "" {
		projectPath = a.projectKey()
	}
	b, err := a.chats.List(projectPath)
	if err != nil {
		return nil, err
	}
	sess, err := a.chats.Get(projectPath, b.ActiveID)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.sessionID = sess.ID
	a.history = append([]llm.Message{}, sess.History...)
	a.mu.Unlock()
	items := sess.ItemsJSON
	if strings.TrimSpace(items) == "" {
		items = "[]"
	}
	return &ChatTranscript{SessionID: sess.ID, Project: projectPath, ItemsJSON: items, HistoryLen: len(sess.History)}, nil
}

// RestoreItemsFromHistory пересобирает транскрипт чата из истории сессии
// (llm.Message). Нужен, когда itemsJson пуст/битый, а история на диске жива:
// после перезагрузки WebView пользователь должен увидеть прежний диалог, а не
// «история пуста». Карточки инструментов не восстанавливаются — только реплики.
func (a *App) RestoreItemsFromHistory(projectPath, sessionID string) (string, error) {
	if a.chats == nil {
		return "[]", fmt.Errorf("chat store unavailable")
	}
	if strings.TrimSpace(projectPath) == "" {
		projectPath = a.projectKey()
	}
	sess, err := a.chats.Get(projectPath, sessionID)
	if err != nil {
		return "[]", err
	}
	return chatstore.ItemsFromHistory(sess.History), nil
}

// ListChatSessions returns all chat tabs for the given project (empty — the open one).
func (a *App) ListChatSessions(projectPath string) (*chatstore.ProjectBundle, error) {
	if a.chats == nil {
		return &chatstore.ProjectBundle{Sessions: nil}, nil
	}
	if strings.TrimSpace(projectPath) == "" {
		projectPath = a.projectKey()
	}
	b, err := a.chats.List(projectPath)
	if err != nil {
		return nil, err
	}
	_ = a.loadActiveIntoMemory()
	return b, nil
}

// NewChatSession creates a new empty chat tab and makes it active.
func (a *App) NewChatSession(title string) (*chatstore.Session, error) {
	if a.chats == nil {
		return nil, fmt.Errorf("chat store unavailable")
	}
	sess, err := a.chats.NewSession(a.projectKey(), title)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.sessionID = sess.ID
	a.history = nil
	a.mu.Unlock()
	return sess, nil
}

// SwitchChatSession activates a tab and returns its UI transcript JSON.
func (a *App) SwitchChatSession(sessionID string) (string, error) {
	if a.chats == nil {
		return "[]", nil
	}
	if err := a.chats.SetActive(a.projectKey(), sessionID); err != nil {
		return "[]", err
	}
	sess, err := a.chats.Get(a.projectKey(), sessionID)
	if err != nil {
		return "[]", err
	}
	a.mu.Lock()
	a.sessionID = sess.ID
	a.history = append([]llm.Message{}, sess.History...)
	a.mu.Unlock()
	if sess.ItemsJSON == "" {
		return "[]", nil
	}
	return sess.ItemsJSON, nil
}

// RenameChatSession changes the title of one chat tab.
func (a *App) RenameChatSession(sessionID, title string) error {
	if a.chats == nil {
		return fmt.Errorf("chat store unavailable")
	}
	return a.chats.RenameSession(a.projectKey(), sessionID, title)
}

// SetSessionModel сохраняет модель, выбранную для этого чата ("" — как в настройках/Auto).
func (a *App) SetSessionModel(sessionID, model string) error {
	if a.chats == nil {
		return fmt.Errorf("chat store unavailable")
	}
	return a.chats.SetSessionModel(a.projectKey(), sessionID, model)
}

// SetSessionProvider сохраняет провайдера, выбранного для этого чата
// ("" — провайдер проекта).
func (a *App) SetSessionProvider(sessionID, providerID string) error {
	if a.chats == nil {
		return fmt.Errorf("chat store unavailable")
	}
	sid := strings.TrimSpace(sessionID)
	if sid == "" {
		return fmt.Errorf("session is required")
	}
	return a.chats.SetSessionProvider(a.projectKey(), sid, providerID)
}

// ArchiveChatSession moves a chat tab into the archive folder and returns the
// transcript JSON of the new active session.
func (a *App) ArchiveChatSession(sessionID, title string) (string, error) {
	if a.chats == nil {
		return "[]", fmt.Errorf("chat store unavailable")
	}
	a.StopAgentSession(sessionID)
	b, err := a.chats.ArchiveSession(a.projectKey(), sessionID, title)
	if err != nil {
		return "[]", err
	}
	if b.ActiveID == "" {
		return "[]", nil
	}
	sess, err := a.chats.Get(a.projectKey(), b.ActiveID)
	if err != nil {
		return "[]", err
	}
	a.mu.Lock()
	a.sessionID = sess.ID
	a.history = append([]llm.Message{}, sess.History...)
	a.mu.Unlock()
	if sess.ItemsJSON == "" {
		return "[]", nil
	}
	return sess.ItemsJSON, nil
}

// ListArchivedChats returns chats from %AppData%/Roaming/NotCursor/chat_archive.
func (a *App) ListArchivedChats() ([]chatstore.ArchivedChat, error) {
	if a.chats == nil {
		return nil, nil
	}
	return a.chats.ListArchived()
}

// LoadArchivedChat returns one archived chat with its full transcript and
// history. The list only carries metadata to keep the UI responsive.
func (a *App) LoadArchivedChat(fileName string) (*chatstore.ArchivedChat, error) {
	if a.chats == nil {
		return nil, fmt.Errorf("chat store unavailable")
	}
	return a.chats.LoadArchived(fileName)
}

// AppDataDir returns the app data root (Windows: %AppData%\Roaming\NotCursor).
func (a *App) AppDataDir() (string, error) {
	return a.cfg.AppDataDir()
}

// DeleteChatSession removes a tab; returns the new active transcript JSON.
func (a *App) DeleteChatSession(sessionID string) (string, error) {
	if a.chats == nil {
		return "[]", nil
	}
	a.StopAgentSession(sessionID)
	if err := a.chats.DeleteSession(a.projectKey(), sessionID); err != nil {
		return "[]", err
	}
	b, err := a.chats.List(a.projectKey())
	if err != nil {
		return "[]", err
	}
	return a.SwitchChatSession(b.ActiveID)
}

func (a *App) ClearChat() {
	a.mu.Lock()
	sid := a.sessionID
	a.history = nil
	a.mu.Unlock()
	a.clearSessionStickyModels()
	a.StopAgentSession(sid)
	if a.chats != nil {
		_ = a.chats.Clear(a.projectKey())
		_ = a.loadActiveIntoMemory()
	}
}

// LoadChat returns persisted UI transcript JSON for the active (or given) project.
func (a *App) LoadChat(projectPath string) (string, error) {
	if a.chats == nil {
		return "[]", nil
	}
	if projectPath == "" {
		projectPath = a.projectKey()
	}
	b, err := a.chats.List(projectPath)
	if err != nil {
		return "[]", err
	}
	sess, err := a.chats.Get(projectPath, b.ActiveID)
	if err != nil {
		return "[]", err
	}
	a.mu.Lock()
	a.sessionID = sess.ID
	a.history = append([]llm.Message{}, sess.History...)
	a.mu.Unlock()
	if sess.ItemsJSON == "" {
		return "[]", nil
	}
	return sess.ItemsJSON, nil
}

// SaveChat persists UI transcript + current LLM history for the active session.
func (a *App) SaveChat(itemsJSON string) error {
	if a.chats == nil {
		return nil
	}
	a.mu.Lock()
	hist := append([]llm.Message{}, a.history...)
	sid := a.sessionID
	a.mu.Unlock()
	if sid == "" {
		return a.chats.Save(&chatstore.State{
			Project:   a.projectKey(),
			ItemsJSON: itemsJSON,
			History:   hist,
		})
	}
	sess, err := a.chats.Get(a.projectKey(), sid)
	if err != nil {
		return a.chats.Save(&chatstore.State{
			Project:   a.projectKey(),
			ItemsJSON: itemsJSON,
			History:   hist,
		})
	}
	sess.ItemsJSON = itemsJSON
	sess.History = hist
	if t := titleFromItemsJSON(itemsJSON); t != "" && isDefaultChatTitle(sess.Title) {
		sess.Title = t
	}
	return a.chats.SaveSession(a.projectKey(), sess)
}

// SaveChatSession persists a specific session transcript from the UI (multitasking).
func (a *App) SaveChatSession(sessionID, itemsJSON string) error {
	if a.chats == nil || sessionID == "" {
		return nil
	}
	// The chat may belong to another project: a run started in project A keeps
	// streaming while the user watches project B, and the UI then saves A's
	// transcript from that other context. Never write it into the open project.
	proj := a.projectKey()
	sess, err := a.chats.Get(proj, sessionID)
	if err != nil {
		owner, ferr := a.chats.FindProject(sessionID)
		if ferr != nil || owner == "" {
			return err
		}
		proj = owner
		if sess, err = a.chats.Get(proj, sessionID); err != nil {
			return err
		}
	}
	// The session must be the one requested: chatstore no longer falls back
	// silently, but double-check here as a hard barrier.
	if sess.ID != sessionID {
		return fmt.Errorf("session id mismatch: %s != %s", sess.ID, sessionID)
	}
	// Race protection: an empty transcript (e.g. while switching projects)
	// must never overwrite existing history.
	if !isMeaningfulItemsJSON(itemsJSON) && isMeaningfulItemsJSON(sess.ItemsJSON) {
		return nil
	}
	// Диагностика перекрёстной записи: если входящий транскрипт говорит о
	// вопросах, которых нет в истории этой сессии, — кто-то сохраняет чужой чат.
	// Не блокируем (история могла ужаться при компактификации), но пишем в лог.
	if lastUser := lastUserTextFromItemsJSON(itemsJSON); lastUser != "" && !historyHasUserText(sess.History, lastUser) {
		a.logAgentLine(fmt.Sprintf("chat save: transcript of session %s mentions a question that is not in its history (%q) — cross-project write?", sessionID, truncateRunes(lastUser, 60)))
	}
	sess.ItemsJSON = itemsJSON
	a.mu.Lock()
	if a.sessionID == sessionID {
		sess.History = append([]llm.Message{}, a.history...)
	}
	a.mu.Unlock()
	if t := titleFromItemsJSON(itemsJSON); t != "" && isDefaultChatTitle(sess.Title) {
		sess.Title = t
	}
	return a.chats.SaveSession(proj, sess)
}

func isMeaningfulItemsJSON(s string) bool {
	t := strings.TrimSpace(s)
	return t != "" && t != "[]" && t != "null"
}

// lastUserTextFromItemsJSON — последний вопрос пользователя в транскрипте чата.
func lastUserTextFromItemsJSON(itemsJSON string) string {
	type peek struct {
		Kind    string `json:"kind"`
		Content string `json:"content"`
	}
	var items []peek
	if err := json.Unmarshal([]byte(itemsJSON), &items); err != nil {
		return ""
	}
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].Kind == "user" && strings.TrimSpace(items[i].Content) != "" {
			return strings.TrimSpace(items[i].Content)
		}
	}
	return ""
}

// historyHasUserText проверяет, что вопрос из транскрипта действительно был в
// истории модели у этой сессии.
func historyHasUserText(hist []llm.Message, text string) bool {
	want := strings.TrimSpace(text)
	for _, m := range hist {
		if m.Role != "user" {
			continue
		}
		if strings.Contains(strings.TrimSpace(m.Content), want) {
			return true
		}
	}
	return false
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// titleFromItemsJSON — короткое имя чата по первому вопросу в транскрипте.
func titleFromItemsJSON(itemsJSON string) string {
	type peek struct {
		Kind    string `json:"kind"`
		Content string `json:"content"`
	}
	var items []peek
	if err := json.Unmarshal([]byte(itemsJSON), &items); err != nil {
		return ""
	}
	for _, it := range items {
		if it.Kind == "user" && strings.TrimSpace(it.Content) != "" {
			return ShortChatTitle(it.Content)
		}
	}
	return ""
}

func (a *App) StopAgent() {
	a.mu.Lock()
	sid := a.sessionID
	a.mu.Unlock()
	a.StopAgentSession(sid)
}

func (a *App) StopAgentSession(sessionID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	denyPending := func(sid string) {
		a.approveMu.Lock()
		defer a.approveMu.Unlock()
		for key, ch := range a.pendingApprove {
			if sid != "" && !strings.HasPrefix(key, sid+"/") {
				continue
			}
			select {
			case ch <- false:
			default:
			}
			delete(a.pendingApprove, key)
		}
		for key, ch := range a.pendingAsk {
			if sid != "" && !strings.HasPrefix(key, sid+"/") {
				continue
			}
			select {
			case ch <- "":
			default:
			}
			delete(a.pendingAsk, key)
		}
	}
	if sessionID == "" {
		for id, c := range a.cancels {
			if c != nil {
				c()
			}
			delete(a.cancels, id)
		}
		denyPending("")
		return
	}
	prefix := sessionID + "/"
	for id, c := range a.cancels {
		if strings.HasPrefix(id, prefix) {
			if c != nil {
				c()
			}
			delete(a.cancels, id)
		}
	}
	denyPending(sessionID)
}

// RunAgent starts the agent loop for the currently open chat (legacy entry point).
func (a *App) RunAgent(userMessage string) error {
	return a.RunAgentWithAttachments(userMessage, nil)
}

// RunAgentWithAttachments accepts pasted/dropped images and files (multimodal + text inline).
func (a *App) RunAgentWithAttachments(userMessage string, attachments []agent.Attachment) error {
	a.mu.Lock()
	sid := a.sessionID
	a.mu.Unlock()
	if sid == "" {
		return fmt.Errorf("чат не открыт: некуда отправлять запрос")
	}
	return a.RunAgentInSession(sid, newRunID(), userMessage, attachments)
}

// SteerRun дописывает сообщение «вслед» в активный прогон сессии, не прерывая
// его: луп прогона подхватит сообщение между шагами. Возвращает "ok", "no-run"
// (нет активного прогона) или "timeout" (прогон завис и канал не разгружается).
func (a *App) SteerRun(sessionID, userMessage string) (string, error) {
	redact.Remember(redact.Secrets(userMessage)...)
	sid := strings.TrimSpace(sessionID)
	if sid == "" {
		return "no-run", nil
	}
	a.mu.Lock()
	runKey := a.lastRunKey[sid]
	ch := a.steerChans[runKey]
	a.mu.Unlock()
	if ch == nil {
		return "no-run", nil
	}
	select {
	case ch <- llm.Message{Role: "user", Content: userMessage}:
		return "ok", nil
	case <-time.After(5 * time.Second):
		return "timeout", nil
	}
}

// RunAgentInSession запускает агента для конкретного чата. Прогон привязан к
// паре (проект, сессия): свои события, свои инструменты, своё дерево файлов и
// своя сохранённая история — даже если пользователь уже смотрит другой проект.
//
// Раньше прогон брал «активную» сессию и её историю из глобального состояния
// (a.sessionID / a.history): при двух открытых проектах ответ мог уехать в
// чужой чат и вовсе не попасть в транскрипт (сохранялась только история
// модели). Теперь проект определяется по самой сессии, а запуск без открытого
// чата падает с внятной ошибкой вместо молчаливой подмены.
func (a *App) RunAgentInSession(sessionID, runID, userMessage string, attachments []agent.Attachment) error {
	// Логины и пароли, присланные в окне ввода, запоминаем: дальше они маскируются
	// в отображаемом тексте, логах и транскрипте (модель по-прежнему получает
	// оригинал). Инцидент 16.10.2026: пароль из чата уехал в переписку внутри
	// команды, которую агент составил.
	redact.Remember(redact.Secrets(userMessage)...)
	for _, at := range attachments {
		redact.Remember(redact.Secrets(at.Text)...)
	}
	if err := a.requireProviderReady(); err != nil {
		return err
	}
	if a.llm == nil {
		return fmt.Errorf("LLM provider is not configured")
	}
	sid := strings.TrimSpace(sessionID)
	if sid == "" {
		return fmt.Errorf("чат не открыт: запуск агента требует сессию")
	}
	runID = strings.TrimSpace(runID)
	if runID == "" {
		runID = newRunID()
	}
	runKey := sid + "/" + runID
	a.mu.Lock()
	activeSid := a.sessionID
	activeHist := append([]llm.Message{}, a.history...)
	a.mu.Unlock()

	// Pin the project for the whole run: the user may switch projects while the
	// agent works, and a late save must never land in the other project's file.
	projKey := ""
	hist := []llm.Message(nil)
	if a.chats != nil {
		if key, err := a.chats.FindProject(sid); err == nil {
			projKey = key
		}
		if projKey != "" {
			sess, err := a.chats.Get(projKey, sid)
			if err != nil || sess == nil {
				return fmt.Errorf("чат %s не найден в проекте %s", sid, projKey)
			}
			hist = append([]llm.Message{}, sess.History...)
		}
	}
	if projKey == "" {
		// Чат ещё не успел попасть в стор, но это активный чат — берём память.
		if activeSid != sid {
			return fmt.Errorf("чат %s не найден ни в одном проекте", sid)
		}
		projKey = a.projectKey()
		hist = activeHist
	}
	if projKey == "" {
		return fmt.Errorf("проект не выбран: некуда запускать агента")
	}
	// Замок проекта: в него нельзя писать и агент там не запускается.
	if a.cfg.IsProjectLocked(projKey) {
		return fmt.Errorf("проект на замке — снимите замок, чтобы писать в него")
	}
	_, _ = a.ws.ActiveRoot()
	// Cursor-подобное имя чата: пока он «Chat N», берём короткое название из
	// первого вопроса. Сохраняем здесь, чтобы имя пережило перезапуск и не
	// зависело от того, успел ли UI перерисовать вкладку.
	a.autoTitleSession(projKey, sid, userMessage)

	steer := make(chan llm.Message, 8)
	a.mu.Lock()
	// Параллельные запросы в одном чате живут под разными runKey; новый запрос
	// не отменяет уже идущий (в отличие от прежнего «один чат — один прогон»).
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancels[runKey] = cancel
	a.runGens[runKey]++
	gen := a.runGens[runKey]
	a.steerChans[runKey] = steer
	a.lastRunKey[sid] = runKey
	a.mu.Unlock()
	// Проект приколот к прогону: события несут его в UI, чтобы вопрос или ответ
	// из другого проекта открывался в своём чате, а не поверх чужого разговора.
	a.mu.Lock()
	if a.runProjects == nil {
		a.runProjects = map[string]string{}
	}
	a.runProjects[runKey] = projKey
	a.mu.Unlock()
	// Маркер — сразу, до тяжёлой подготовки (дерево, индекс символов по всем
	// папкам workspace, MCP до 20 с). Иначе UI уже «занят», а ActiveRuns ещё
	// пуст: watchdog через ~6 с пишет «прогон завершён, сигнал не дошёл» и
	// выкидывает очередь, хотя бэкенд только индексирует папки.
	a.markRunStart(sid)
	handedOff := false
	defer func() {
		if !handedOff {
			a.markRunEnd(sid)
		}
	}()

	hasImages := false
	attNames := make([]string, 0, len(attachments))
	for _, att := range attachments {
		if att.Name != "" {
			attNames = append(attNames, att.Name)
		}
		if att.IsImage {
			hasImages = true
		}
	}
	// Правила — папок проекта этого прогона (а не того, что открыт сейчас), и всех
	// папок, если это рабочее пространство из нескольких.
	bundle := rules.Load(a.ws.Scoped(projKey).Roots()...)
	hints := rules.ExtractHintPaths(userMessage, attNames...)
	cfg := a.cfg.Get()
	// Провайдер чата (если выбран вручную) — иначе провайдер проекта.
	sessProvider := ""
	sessModel := ""
	if a.chats != nil {
		if s, gerr := a.chats.Get(projKey, sid); gerr == nil && s != nil {
			sessProvider = strings.TrimSpace(s.ProviderID)
			sessModel = strings.TrimSpace(s.Model)
		}
	}
	provider := a.cfg.Provider()
	runProvider := a.llm
	if sessProvider != "" && sessProvider != provider {
		provider = sessProvider
		runProvider = a.buildProviderFor(sessProvider, sessModel)
	}
	autoModels := cfg.AutoModels
	localLite := false
	localSkipRules := false
	var localModels []agent.LocalModelInfo
	if config.IsLocalProvider(provider) {
		localLite = a.cfg.LocalLiteEnabled()
		localSkipRules = a.cfg.LocalSkipRulesEnabled()
		if infos, err := a.listLocalModelInfos(); err == nil {
			for _, m := range infos {
				localModels = append(localModels, agent.NewLocalModelInfo(m.ID, m.Capabilities))
			}
		}
	}

	a.mu.Lock()
	sticky := a.sessionStickyModel[sid]
	a.mu.Unlock()

	// Своя модель чата: если пользователь выбрал её вручную и она сохранена в
	// сессии, она блокирует автовыбор (и Vision-эскалацию не отменяет — картинки
	// по-прежнему уходят в vision-модель).
	if sessModel != "" {
		sticky = sessModel
	}
	prefModel := a.cfg.ActiveModel()
	if sessModel != "" {
		prefModel = sessModel
	}
	// Свой провайдер чата без своей модели: не подсовываем модель другого
	// провайдера — пусть клиент возьмёт свой дефолт.
	if provider != a.cfg.Provider() && sessModel == "" {
		prefModel = ""
	}

	projectMap := ""
	treeLimit := 350
	briefBudget := 1600
	if localLite {
		treeLimit = 120
		briefBudget = 700
	}
	wsRun := a.ws.Scoped(projKey)
	if tree, err := wsRun.ProjectTree(treeLimit); err == nil {
		projectMap = tree
	}
	// Project brief: root/pkg/entry/big files from the symbol index. It answers
	// the usual "where does X live" before the model spends a single tool call;
	// the tree below stays as the literal path list.
	memText := ""
	runFolders := wsRun.Folders()
	if brief := workspaceBrief(runFolders, briefBudget); brief != "" {
		if projectMap != "" {
			projectMap = brief + "\n\n<workspace_tree>\n" + projectMap + "\n</workspace_tree>"
		} else {
			projectMap = brief
		}
	}
	if block := workspaceFoldersBlock(runFolders); block != "" {
		projectMap = block + "\n\n" + projectMap
	}
	if key, rerr := wsRun.ActiveRoot(); rerr == nil {
		// Facts saved by earlier runs: not a tool call, just context. Empty when
		// nothing was remembered yet. Ключ памяти — проект/рабочее пространство
		// целиком, а пути заметок разворачиваются по папкам.
		memBudget := 1200
		if localLite {
			memBudget = 500
		}
		memText = projmem.BriefWith(key, memBudget, func(ref string) string {
			p, err := wsRun.Resolve(ref)
			if err != nil {
				return ""
			}
			return p
		})
	}

	// Every run gets its own tool registry copy pinned to the run's project:
	// switching to another project mid-run must not redirect file writes,
	// commands or git to the newly opened workspace.
	runTools := a.tools
	if a.tools != nil {
		runTools = a.tools.ForRun(projKey)
		// Веб-инструменты: тот же ключ DeepSeek, что у чата (ключи лежат в
		// системном хранилище секретов, не в settings.json), и выбранный движок.
		// Копия реестра на прогон — смена настройки подхватится со следующего сообщения.
		runTools.DeepSeekKey = a.cfg.APIKey(config.ProviderDeepSeek)
		runTools.WebTools = a.cfg.WebToolsProviderName()
	}

	// Правила проекта (десятки КБ) на маленьком окне контекста вытесняют задачу.
	rulesText := bundle.SelectStableForPrompt()
	turnRulesText := bundle.SelectTurnRules(hints)
	if localSkipRules {
		rulesText, turnRulesText = "", ""
	}

	// Тип локального сервера (Ollama или OpenAI-совместимый) — от него зависят
	// подсказки про окно контекста: у Lemonade/LM Studio окно задаётся на сервере.
	localServerKind := ""
	if c, ok := runProvider.(*local.Client); ok {
		localServerKind = c.ServerKind()
	}

	runner := &agent.Runner{
		Provider:            runProvider,
		Tools:               runTools,
		MaxSteps:            a.cfg.MaxAgentSteps(),
		WarnSteps:           a.cfg.AgentWarnSteps(),
		Narration:           a.cfg.AgentNarrationMode(),
		StallLimit:          a.cfg.AgentStallLimit(),
		RetryCount:          a.cfg.AgentRetryCount(),
		RetryBudget:         a.cfg.AgentRetryBudget(),
		OnNetworkRetry:      a.noteNetworkDrop,
		Logf:                a.logAgentLine,
		RulesText:           rulesText,
		TurnRulesText:       turnRulesText,
		StickyModel:         sticky,
		ProjectMap:          projectMap,
		MemoryText:          memText,
		IDEContext:          a.ideContextText(),
		PlanMode:            a.cfg.PlanModeEnabled(),
		AutoModels:          autoModels,
		LocalLite:           localLite,
		LocalModels:         localModels,
		LocalNumCtx:         a.cfg.LocalNumCtx(),
		LocalServerKind:     localServerKind,
		ProviderID:          provider,
		PreferredModel:      prefModel,
		UserText:            userMessage,
		HasImages:           hasImages,
		HintPathCount:       len(hints),
		SubagentsEnabled:    a.cfg.SubagentsEnabled(),
		SubagentsMaxSteps:   a.cfg.SubagentsMaxSteps(),
		SubagentsAllowWrite: a.cfg.SubagentsAllowWrite(),
		SubagentsMaxPerRun:  a.cfg.SubagentsMaxPerRun(),
		SubagentsParallel:   a.cfg.SubagentsParallel(),
		PilotEnabled:        a.cfg.PilotEnabled(),
	}
	// Канал «вслед»: SteerRun шлёт сюда сообщения, а луп прогона забирает их
	// между шагами. Прогон при этом не прерывается.
	runner.Steer = steer
	// Резервный провайдер: один переход, когда основной упёрся в длинный лимит
	// или перегружен. Тот же провайдер и Local с картинками в резерв не берём.
	if fb := strings.TrimSpace(a.cfg.FallbackProvider()); fb != "" && fb != provider {
		if !(strings.HasPrefix(fb, "local") && hasImages) {
			runner.FallbackProvider = a.buildProviderFor(fb, a.cfg.FallbackModel())
			runner.FallbackModel = a.cfg.FallbackModel()
			runner.FallbackID = fb
			a.logAgentLine("fallback provider: " + fb)
		}
	}
	if a.mcp != nil {
		a.syncMCPFromConfig()
		// Поднимаем серверы синхронно, но с коротким потолком: инструменты должны
		// быть у модели с первого шага, а мёртвый сервер не должен стопорить старт.
		startCtx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
		a.mcp.EnsureStarted(startCtx)
		cancel()
		specs := a.mcp.ToolSpecs()
		runner.ExtraTools = specs
		if len(specs) > 0 {
			runner.MCPUsageHint = a.mcpUsageHint()
		} else if a.mcp.HasEnabled() {
			// Инструментов нет (сервер ещё поднимается или упал) — заметка в чат,
			// чтобы не выглядело, будто агент «не пользуется MCP».
			a.appendMCPNotice(sid, "ℹ️ MCP-сервер ещё поднимается (или недоступен) — инструменты появятся со следующего шага.")
		}
		a.logMCPState()
	}
	// Низкий баланс: предупреждаем заранее, чтобы обрыв не был сюрпризом.
	if a.cfg.Provider() == config.ProviderDeepSeek {
		a.dsBalMu.Lock()
		bal := a.dsBal
		a.dsBalMu.Unlock()
		if bal.OK && !bal.HasToppedUp(1) {
			a.appendMCPNotice(sid, "⚠️ Пополнение DeepSeek меньше 1 на всех кошельках (USD и CNY) — ответ может оборваться, если баланс кончится. Пополните счёт.")
		}
	}
	if a.cfg.Provider() == config.ProviderKimi {
		a.kimiBalMu.Lock()
		bal := a.kimiBal
		a.kimiBalMu.Unlock()
		if bal.OK && bal.AvailableUSD < 1 {
			a.appendMCPNotice(sid, "⚠️ Баланс Kimi меньше $1 — ответ может оборваться, если баланс кончится. Пополните счёт на platform.kimi.ai.")
		}
	}
	if localSkipRules {
		a.emitRun(sid, runID, agent.Event{
			Type:    "notice",
			Content: "Local: проектные правила не подключены (галочка «Не подключать проектные правила» в Settings → Local).",
		})
	}
	// ApproveTool is always wired; it decides per call whether a prompt is
	// needed, so toggling "Confirm dangerous tools" applies immediately.
	runner.ApproveTool = func(ctx context.Context, callID, name, argsJSON, reason string) (bool, error) {
		allowed := a.toolAllowed(sid, name)
		a.logAgentLine(fmt.Sprintf("[approve] name=%q allowed=%v confirm=%v reason=%q", name, allowed, a.cfg.ToolConfirmEnabled(), reason))
		if allowed {
			// Пользователь уже сказал «разрешить и не спрашивать» для этого
			// инструмента.
			return true, nil
		}
		if !a.cfg.ToolConfirmEnabled() {
			// Галочка выключена: спрашиваем только за реальные изменения вне
			// проекта. Чтение (Get-Content, dir, git log) за его пределами —
			// не повод дёргать пользователя диалогом.
			if reason == "" || !scopeMutations(runTools, name, argsJSON) {
				return true, nil
			}
		}
		// Запрос подтверждения обязан нести свой sessionID: без него фронтенд
		// приписывал запрос активному чату (или выбрасывал, если активного нет),
		// ответ уходил не туда, и прогон молча висел до watchdog'а.
		a.emitRun(sid, runID, agent.Event{Type: "tool_ask", Name: name, Content: argsJSON, CallID: callID, Reason: reason})
		// Диалог может «потеряться» (свернутое окно, другой проект, закрытый чат) —
		// не держим шаг до watchdog'а: ждём ограниченное время и говорим внятно.
		askCtx, cancelAsk := context.WithTimeout(ctx, approvalWaitLimit)
		defer cancelAsk()
		allow, err := a.waitToolApproval(askCtx, sid, callID, name, argsJSON)
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return false, fmt.Errorf("подтверждение не получено за %s — «%s» не запускался", approvalWaitHuman, name)
		}
		return allow, err
	}
	if runTools != nil {
		runTools.AskUser = func(ctx context.Context, callID, question string, options []string, recommended int) (string, error) {
			payload, _ := json.Marshal(map[string]any{"question": question, "options": options, "recommended": recommended})
			a.emitRun(sid, runID, agent.Event{Type: "tool_ask", Name: "ask_user", Content: string(payload), CallID: callID})
			return a.waitUserAsk(ctx, sid, callID, question, options)
		}
	}

	var costUSD float64
	var inTokens, outTokens, cacheHit, cacheMiss int
	capHit := false
	runner.OnUsage = func(model string, u *llm.Usage) {
		if u == nil {
			return
		}
		costUSD += costing.Cost(model, u)
		inTokens += costing.InputTokens(u)
		outTokens += max(u.CompletionTokens, 0)
		cacheHit += max(u.PromptCacheHitTokens, 0)
		cacheMiss += max(u.PromptCacheMissTokens, 0)
		// Потолок расходов на прогон: останавливаемся с паузой. История
		// сохраняется, продолжить — отправить сообщение.
		if capUSD := a.cfg.MaxCostUSD(); capUSD > 0 && costUSD >= capUSD && !capHit {
			capHit = true
			a.emitRun(sid, runID, agent.Event{Type: "notice", Content: fmt.Sprintf(
				"Достигнут потолок $%.2f на прогон — остановился. Отправь сообщение, чтобы продолжить.", capUSD)})
			cancel()
		}
		// Live preview in the top bar (provider totals not yet persisted until the run ends).
		baseCost, baseIn, baseOut, baseHit, baseMiss := a.cfg.ProviderUsage(provider)
		chatCost, chatIn, chatOut, chatHit, chatMiss := 0.0, 0, 0, 0, 0
		if a.chats != nil {
			if sess, err := a.chats.Get(projKey, sid); err == nil && sess != nil {
				chatCost, chatIn, chatOut, chatHit, chatMiss = sess.ProviderUsage(provider)
			}
		}
		balOK, balUSD, balDetail, balWallets := a.usageBalanceSnapshot(provider)
		a.emitRun(sid, runID, agent.Event{Type: "usage", Content: usagePayload(
			provider,
			baseCost+costUSD, baseIn+inTokens, baseOut+outTokens, baseHit+cacheHit, baseMiss+cacheMiss,
			chatCost+costUSD, chatIn+inTokens, chatOut+outTokens, chatHit+cacheHit, chatMiss+cacheMiss,
			balOK, balUSD, balDetail, balWallets,
		)})
	}

	handedOff = true
	go func() {
		defer a.markRunEnd(sid)
		a.setRunActive(true)
		defer a.setRunActive(false)
		dockicon.BeginAgent()
		defer dockicon.EndAgent()

		stillCurrent := func() bool {
			a.mu.Lock()
			defer a.mu.Unlock()
			return a.runGens[runKey] == gen
		}

		// Видимая длина потока этого прогона (уже с маской redact.Display).
		// Агент считает AnswerLen по сырому тексту, а в чат уходят дельты с
		// маской (секрет → «***»), поэтому сырое и видимое расходятся на длину
		// замаскированного, и диагностика доставки ложно ругалась на «потерю»
		// (напр. 2735 vs 2701). Копим видимое и на done отдаём как AnswerLen,
		// тогда UI-сравнение ловит только реальную потерю между бэкендом и чатом.
		displayLen := 0
		emit := func(evt agent.Event) {
			if !stillCurrent() {
				// Диагностику не глушим: если прогон устарел (запущен новый или
				// пользователь нажал Stop), в логе должно остаться объяснение,
				// иначе «тишина» в чате остаётся без причины.
				switch evt.Type {
				case "notice", "error", "reconnect":
					a.logAgentLine(fmt.Sprintf(
						"dropped %s (устаревший прогон) session=%s: %s",
						evt.Type, sid, firstLineOf(evt.Content, 200),
					))
				}
				return
			}
			switch evt.Type {
			case "delta":
				displayLen += len([]rune(redact.Display(evt.Content)))
			case "delta_clear", "tool_start":
				displayLen = 0
			case "done":
				evt.AnswerLen = displayLen
				displayLen = 0
			}
			if evt.Type == "model" && evt.Content != "" {
				// Автовыбор модели — транзиентный: он относится только к текущему
				// прогону. В настройки (ActiveModel) и в глобальный провайдер его
				// не пишем — иначе «агент в соседнем чате выбрал Pro» утекает в
				// другие чаты и проекты.
				a.logAgentLine(fmt.Sprintf("model=%s session=%s reason=%q", evt.Content, sid, evt.Name))
			}
			a.emitRun(sid, runID, evt)
		}
		// Паника в прогоне раньше оставляла UI «занятым» без done/error — тот же
		// симптом, что и у watchdog. Сообщаем в чат и закрываем дорожку.
		defer func() {
			if rec := recover(); rec != nil {
				msg := fmt.Sprintf("внутренний сбой прогона: %v", rec)
				a.logAgentLine(msg)
				if stillCurrent() {
					a.emitRun(sid, runID, agent.Event{Type: "error", Content: msg})
					a.emitRun(sid, runID, agent.Event{Type: "persist", Content: "1"})
				}
			}
		}()
		var newHist []llm.Message
		var err error
		runStart := time.Now()
		if len(attachments) > 0 {
			newHist, err = runner.RunWithAttachments(ctx, hist, userMessage, attachments, emit)
		} else {
			newHist, err = runner.Run(ctx, hist, userMessage, emit)
		}
		if ps := runner.SwitchRequested(); ps != nil && err == nil {
			// Агент завершил прогон просьбой перейти в другой проект: отдаём
			// фронту путь и handoff, дальше он откроет проект и запустит новый
			// прогон там.
			payload, _ := json.Marshal(map[string]string{"path": ps.Path, "handoff": ps.Handoff})
			a.emitRun(sid, runID, agent.Event{Type: "project_switch", Content: string(payload)})
		}
		a.mu.Lock()
		current := a.runGens[runKey] == gen
		if current {
			if a.sessionID == sid && err == nil {
				a.history = newHist
			}
			delete(a.cancels, runKey)
			delete(a.runProjects, runKey)
			delete(a.steerChans, runKey)
			if a.lastRunKey[sid] == runKey {
				delete(a.lastRunKey, sid)
			}
		}
		a.mu.Unlock()
		if !current {
			return
		}

		// Итог: сколько времени занял запрос. Строка появляется после ответа и
		// не сворачивается вместе с промежуточными шагами.
		if err == nil {
			// Прогон закончился ответом — план не должен висеть «в работе»:
			// закрываем оставшиеся пункты, иначе ToDo показывает «3/4».
			if a.tools != nil && a.tools.Todos != nil {
				if items := a.tools.Todos.Close(); len(items) > 0 {
					a.emitTodos(items)
				}
			}
			a.emitRun(sid, runID, agent.Event{
				Type:    "notice",
				Content: "⏱ Работа заняла " + agent.FormatElapsed(time.Since(runStart)),
			})
		}

		// Persist LLM history only on success; on error keep the previous state
		// so a retry does not duplicate the failed user message.
		if a.chats != nil && err == nil {
			if sess, gerr := a.chats.Get(projKey, sid); gerr == nil {
				sess.History = newHist
				_ = a.chats.SaveSession(projKey, sess)
			}
		}
		if inTokens+outTokens > 0 || cacheHit+cacheMiss > 0 {
			_ = a.cfg.AddUsage(provider, costUSD, inTokens, outTokens, cacheHit, cacheMiss)
			if a.chats != nil {
				_, _ = a.chats.AddUsage(projKey, sid, provider, costUSD, inTokens, outTokens, cacheHit, cacheMiss)
			}
		}
		if locked := runner.LockedModel(); locked != "" && !agent.IsVisionModel(locked) {
			// Автовыбор не сохраняем: после прогона чат снова стартует со своей
			// (или дефолтной) модели, а не с той, на которую эскалировал агент.
			_ = locked
		}
		totCost, totIn, totOut, totHit, totMiss := a.cfg.ProviderUsage(provider)
		chatCost, chatIn, chatOut, chatHit, chatMiss := 0.0, 0, 0, 0, 0
		if a.chats != nil {
			if sess, gerr := a.chats.Get(projKey, sid); gerr == nil && sess != nil {
				chatCost, chatIn, chatOut, chatHit, chatMiss = sess.ProviderUsage(provider)
			}
		}
		balOK, balUSD, balDetail, balWallets := a.usageBalanceSnapshot(provider)
		a.emitRun(sid, runID, agent.Event{Type: "usage", Content: usagePayload(
			provider,
			totCost, totIn, totOut, totHit, totMiss,
			chatCost, chatIn, chatOut, chatHit, chatMiss,
			balOK, balUSD, balDetail, balWallets,
		)})
		a.emitRun(sid, runID, agent.Event{Type: "persist", Content: "1"})
	}()
	return nil
}

// dsWallets lists DeepSeek wallets per currency (USD and CNY) for the UI.
func dsWallets(bal deepseek.AccountBalance) []BalanceWallet {
	if !bal.OK {
		return nil
	}
	src := bal.Wallets()
	out := make([]BalanceWallet, 0, len(src))
	for _, w := range src {
		out = append(out, BalanceWallet{
			Currency:  w.Currency,
			Available: w.Available,
			Granted:   w.Granted,
			ToppedUp:  w.ToppedUp,
		})
	}
	return out
}

func usagePayload(provider string, totalCost float64, totalIn, totalOut, totalHit, totalMiss int, chatCost float64, chatIn, chatOut, chatHit, chatMiss int, balOK bool, balUSD float64, balDetail string, balWallets []BalanceWallet) string {
	b, _ := json.Marshal(map[string]any{
		"provider":            provider,
		"costUsd":             totalCost,
		"inputTokens":         totalIn,
		"outputTokens":        totalOut,
		"cacheHitTokens":      totalHit,
		"cacheMissTokens":     totalMiss,
		"chatCostUsd":         chatCost,
		"chatInputTokens":     chatIn,
		"chatOutputTokens":    chatOut,
		"chatCacheHitTokens":  chatHit,
		"chatCacheMissTokens": chatMiss,
		"balanceOk":           balOK,
		"balanceUsd":          balUSD,
		"balanceDetail":       balDetail,
		"balances":            balWallets,
	})
	return string(b)
}

func (a *App) usageBalanceSnapshot(provider string) (ok bool, usd float64, detail string, wallets []BalanceWallet) {
	switch provider {
	case config.ProviderZAI:
		a.zaiBalMu.Lock()
		bal := a.zaiBal
		a.zaiBalMu.Unlock()
		return bal.OK, bal.AvailableUSD, bal.Detail, nil
	case config.ProviderOpenRouter:
		a.orBalMu.Lock()
		bal := a.orBal
		a.orBalMu.Unlock()
		return bal.OK, bal.AvailableUSD, bal.Detail, nil
	case config.ProviderDeepSeek:
		a.dsBalMu.Lock()
		bal := a.dsBal
		a.dsBalMu.Unlock()
		return bal.OK, bal.AvailableUSD, bal.Detail, dsWallets(bal)
	case config.ProviderKimi:
		a.kimiBalMu.Lock()
		bal := a.kimiBal
		a.kimiBalMu.Unlock()
		return bal.OK, bal.AvailableUSD, bal.Detail, nil
	default:
		return false, 0, "", nil
	}
}

// requireProviderReady checks credentials / base URL for the active provider.
func (a *App) requireProviderReady() error {
	switch {
	case config.IsLocalProvider(a.cfg.Provider()):
		if strings.TrimSpace(a.cfg.LocalBaseURL()) == "" {
			return fmt.Errorf("Local Base URL is not set")
		}
		if strings.TrimSpace(a.cfg.LocalModel()) == "" {
			return fmt.Errorf("Local model is not set — выберите модель или введите id вручную")
		}
		return nil
	case a.cfg.Provider() == config.ProviderZAI:
		if a.cfg.ActiveAPIKey() == "" {
			return fmt.Errorf("Z.ai API key is not set")
		}
	case a.cfg.Provider() == config.ProviderOpenRouter:
		if a.cfg.ActiveAPIKey() == "" {
			return fmt.Errorf("OpenRouter API key is not set")
		}
	case a.cfg.Provider() == config.ProviderQwen:
		if a.cfg.ActiveAPIKey() == "" {
			return fmt.Errorf("Qwen (DashScope) API key is not set")
		}
	case a.cfg.Provider() == config.ProviderKimi:
		if a.cfg.ActiveAPIKey() == "" {
			return fmt.Errorf("Kimi API key is not set")
		}
	case a.cfg.Provider() == config.ProviderYandex:
		if a.cfg.ActiveAPIKey() == "" {
			return fmt.Errorf("Yandex AI Studio API key is not set")
		}
		if a.cfg.YandexFolderID() == "" {
			return fmt.Errorf("Yandex folder id is not set")
		}
	default:
		if a.cfg.ActiveAPIKey() == "" {
			return fmt.Errorf("DeepSeek API key is not set")
		}
	}
	return nil
}

// loadActiveIntoMemoryUnlocked assumes caller may or may not hold lock — only used carefully.
func (a *App) loadActiveIntoMemoryUnlocked() error {
	if a.chats == nil {
		return nil
	}
	b, err := a.chats.List(a.projectKey())
	if err != nil {
		return err
	}
	sess, err := a.chats.Get(a.projectKey(), b.ActiveID)
	if err != nil {
		return err
	}
	a.sessionID = sess.ID
	a.history = append([]llm.Message{}, sess.History...)
	return nil
}

// ChatOnce is a simple non-agent ping (no tools) for connectivity checks.
func (a *App) ChatOnce(userMessage string) (string, error) {
	if a.llm == nil {
		return "", fmt.Errorf("LLM provider is not configured")
	}
	if err := a.requireProviderReady(); err != nil {
		return "", err
	}
	maxTokens := 64
	chatReq := &llm.ChatRequest{
		Messages: []llm.Message{
			{Role: "user", Content: userMessage},
		},
		MaxTokens: &maxTokens,
		Thinking:  map[string]any{"type": "disabled"},
	}
	// GLM models (esp. 5.3+) always think; client maps disabled→low, but need room for CoT.
	if a.cfg.Provider() == config.ProviderZAI {
		maxTokens = 512
		chatReq.MaxTokens = &maxTokens
		chatReq.Thinking = map[string]any{"type": "enabled"}
		chatReq.ReasoningEffort = "low"
	}
	resp, err := a.llm.ChatCompletion(a.ctx, chatReq)
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("empty response")
	}
	msg := resp.Choices[0].Message
	if s := strings.TrimSpace(msg.Content); s != "" {
		return s, nil
	}
	// Thinking-only replies (common on GLM free flash with low max_tokens).
	if a.cfg.Provider() == config.ProviderZAI {
		return "ok", nil
	}
	return "", nil
}

// --- terminal ---

func (a *App) ensureTerminal(cwd string) {
	if a.term != nil {
		a.term.Stop()
	}
	shellPath := shell.ResolveShell(a.cfg.Get().Shell)
	if a.tools != nil {
		a.tools.Shell = shellPath
	}
	a.term = shell.NewSession(cwd, shellPath, a.emitTerm)
	_ = a.term.Start()
}

func (a *App) StartTerminal() error {
	root, err := a.ws.PrimaryRoot()
	if err != nil {
		root = ""
	}
	a.ensureTerminal(root)
	return nil
}

func (a *App) StopTerminal() {
	if a.term != nil {
		a.term.Stop()
		a.term = nil
	}
}

func (a *App) TerminalWrite(data string) error {
	if a.term == nil {
		if err := a.StartTerminal(); err != nil {
			return err
		}
	}
	return a.term.Write(data)
}

func (a *App) TerminalResize(cols, rows int) error {
	if a.term == nil {
		return nil
	}
	return a.term.Resize(cols, rows)
}

func (a *App) RunShell(command string) (map[string]any, error) {
	root, _ := a.ws.PrimaryRoot()
	shellPath := shell.ResolveShell(a.cfg.Get().Shell)
	res, err := shell.Run(a.ctx, command, root, shellPath, 0)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"stdout":   res.Stdout,
		"stderr":   res.Stderr,
		"exitCode": res.ExitCode,
	}, nil
}

// --- ssh helpers for UI ---

func (a *App) SSHKeygen(name string) (string, error) {
	svc := sshx.New(a.sshDir)
	return svc.Keygen(name)
}

func (a *App) SSHListKeys() ([]string, error) {
	svc := sshx.New(a.sshDir)
	return svc.ListKeys()
}
