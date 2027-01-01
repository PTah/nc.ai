// Edited by nc.ai 0.8.5.2 on macbook 2026-10-12 20:40:10
// Edited by nc.ai 0.8.9.0 on new-admin-pc 2026-10-19 16:20:35
// Edited by nc.ai 1.1.15 on macbook 2026-11-11 21:30:05
// Edited by nc.ai 1.1.17 on new-admin-pc 2026-11-12 09:48:38
// Edited by nc.ai 1.2.5 on macbook 2026-11-12 20:28:47
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"notcursor.ai/app/internal/costing"
	"notcursor.ai/app/internal/fsx"
	"notcursor.ai/app/internal/secrets"
)

const appDirName = "NotCursor"

// Provider ids persisted in Settings.ActiveProvider.
const (
	ProviderDeepSeek   = "deepseek"
	ProviderZAI        = "zai"
	ProviderOpenRouter = "openrouter"
	ProviderQwen       = "qwen"
	ProviderKimi       = "kimi"
	ProviderYandex     = "yandex"
	ProviderLocal      = "local"
)

// MCPServerSettings is one MCP server card in Settings (no secrets in JSON).
type MCPServerSettings struct {
	ID        string            `json:"id"`
	Label     string            `json:"label,omitempty"`
	Enabled   bool              `json:"enabled"`
	Transport string            `json:"transport,omitempty"`
	Command   string            `json:"command,omitempty"`
	Args      []string          `json:"args,omitempty"`
	Env       map[string]string `json:"env,omitempty"`
	CWD       string            `json:"cwd,omitempty"`
	// URL — адрес hosted-сервера (transport=http). Токены сюда не пишем:
	// авторизация — отдельным хранилищем секретов.
	URL string `json:"url,omitempty"`
	// Headers — статические заголовки запроса, кроме Authorization
	// (его подставляет UI из хранилища секретов).
	Headers map[string]string `json:"headers,omitempty"`
	// ClientID — OAuth client_id для провайдеров без динамической регистрации
	// (DCR). Пусто — регистрируемся сами, если сервер это умеет.
	ClientID     string   `json:"clientId,omitempty"`
	AllowPrivate bool     `json:"allowPrivate,omitempty"`
	TimeoutSec   int      `json:"timeoutSec,omitempty"`
	EnabledTools []string `json:"enabledTools,omitempty"`
}

// Qwen (DashScope) endpoints persisted in Settings.QwenEndpoint.
const (
	QwenEndpointIntl      = "intl"
	QwenEndpointCn        = "cn"
	QwenEndpointTokenPlan = "token-plan"
)

// DashScope OpenAI-compatible roots (kept in sync with internal/llm/providers/qwen).
const (
	QwenIntlBaseURL      = "https://dashscope-intl.aliyuncs.com/compatible-mode/v1"
	QwenCnBaseURL        = "https://dashscope.aliyuncs.com/compatible-mode/v1"
	QwenTokenPlanBaseURL = "https://token-plan.maas.qwencloudapi.com/compatible-mode/v1"
)

// DefaultQwenBaseURL is the international DashScope compatible-mode root.
const DefaultQwenBaseURL = QwenIntlBaseURL

// qwenBaseURLFor maps a stored endpoint id to the compatible-mode root.
func qwenBaseURLFor(endpoint string) string {
	switch normalizeQwenEndpoint(endpoint) {
	case QwenEndpointCn:
		return QwenCnBaseURL
	case QwenEndpointTokenPlan:
		return QwenTokenPlanBaseURL
	default:
		return QwenIntlBaseURL
	}
}

// DefaultLocalBaseURL is the Ollama OpenAI-compatible root on localhost.
const DefaultLocalBaseURL = "http://127.0.0.1:11434/v1"

// DefaultAgentStallMin — сколько минут тишины на шаге терпим по умолчанию,
// прежде чем оборвать прогон (0 в настройках = это значение, отрицательное = выкл).
const DefaultAgentStallMin = 10

// DefaultAgentMaxSteps caps the tool-using agent loop when the user has not set
// a value. Real diagnostics jobs (scan several switches, grep a big tree) need
// far more than the earlier 40/80 steps.
const DefaultAgentMaxSteps = 120

// DefaultAgentWarnSteps is when a long run starts telling the user that it is
// still working and what it is doing.
const DefaultAgentWarnSteps = 120

// DefaultAgentRetryCount / DefaultAgentRetryBudgetSec — сколько переподключений
// делаем после сетевого обрыва внутри одного шага и сколько суммарно готовы на
// них ждать. Провайдеры за CDN (api.deepseek.com → CloudFront) рвут длинные
// SSE-потоки, поэтому и то и другое настраивается в Settings → Network.
const (
	DefaultAgentRetryCount     = 3
	DefaultAgentRetryBudgetSec = 180

	// Верхние границы для тех же настроек (защита от опечаток в UI).
	maxAgentRetryCount     = 10
	maxAgentRetryBudgetSec = 900
)

// HTTP protocol modes for provider requests (Settings → Network).
const (
	// HTTPProtocolAuto — ALPN-переговоры: HTTP/2, если сервер его поддерживает.
	HTTPProtocolAuto = "auto"
	// HTTPProtocolHTTP11 — только HTTP/1.1: h2 выключен (лечит обрывы
	// длинных потоков через CDN/DPI).
	HTTPProtocolHTTP11 = "http11"
)

// Режимы пояснений агента (Settings → Agent → «Пояснять шаги»).
const (
	// NarrationAuto — по обстановке: короткая строка только для значимых
	// находок (поставленный/снятый диагноз, найденная причина, смена подхода).
	NarrationAuto = "auto"
	// NarrationAlways — рассказывать каждый значимый шаг.
	NarrationAlways = "always"
	// NarrationNever — не пояснять шаги вообще, только итоговый результат.
	NarrationNever = "never"
)

// HTTP/2 keepalive (Settings → Network): PING после стольких секунд тишины.
const (
	DefaultHTTP2PingSec = 20
	minHTTP2PingSec     = 5
	maxHTTP2PingSec     = 120
)

// updateMirrorSecretID — идентификатор токена зеркала в системном хранилище
// секретов (нужен только для приватного зеркала; публичному — не требуется).
const updateMirrorSecretID = "update-mirror-token"

// egressSecretID — shared Bearer для Remote LLM Egress (CONNECT к nc-egress на VPS).
const egressSecretID = "egress-token"

type Settings struct {
	// ActiveProvider selects which LLM backend is used ("deepseek" | "zai" | "openrouter" | "local").
	ActiveProvider string `json:"activeProvider,omitempty"`

	// FallbackProvider/FallbackModel — второй провайдер на случай, когда основной
	// упёрся в длинный лимит (429) или перегружен. Пусто = фолбэка нет.
	FallbackProvider string `json:"fallbackProvider,omitempty"`
	FallbackModel    string `json:"fallbackModel,omitempty"`

	// GitHosts — список хостингов для нового репозитория: имя (Home, kalinamall,
	// github), тип, адреса и владелец. Имя хостинга агент указывает в
	// create_project, поэтому «пуш в Home» однозначен.
	GitHosts []GitHost `json:"gitHosts,omitempty"`

	DeepSeekAPIKey string `json:"deepseekApiKey"`
	DeepSeekModel  string `json:"deepseekModel"`

	ZaiAPIKey string `json:"zaiApiKey,omitempty"`
	ZaiModel  string `json:"zaiModel,omitempty"`
	// ZaiEndpoint: "paas" (pay-as-you-go, default) or "coding" (GLM Coding Plan).
	ZaiEndpoint string `json:"zaiEndpoint,omitempty"`

	OpenRouterAPIKey string `json:"openrouterApiKey,omitempty"`
	OpenRouterModel  string `json:"openrouterModel,omitempty"`

	QwenAPIKey string `json:"qwenApiKey,omitempty"`
	QwenModel  string `json:"qwenModel,omitempty"`
	// QwenEndpoint: "intl" (default), "cn" (mainland), or "token-plan" (QwenCloud Token Plan).
	QwenEndpoint string `json:"qwenEndpoint,omitempty"`

	KimiAPIKey string `json:"kimiApiKey,omitempty"`
	KimiModel  string `json:"kimiModel,omitempty"`

	YandexAPIKey string `json:"yandexApiKey,omitempty"`
	YandexModel  string `json:"yandexModel,omitempty"`
	// YandexFolderID is the Yandex Cloud catalog (folder) id for AI Studio.
	YandexFolderID string `json:"yandexFolderId,omitempty"`

	// LocalBaseURL / LocalModel are legacy flat fields kept in sync with the
	// active (or first) entry in LocalEndpoints for older settings.json readers.
	LocalBaseURL string `json:"localBaseUrl,omitempty"`
	LocalModel   string `json:"localModel,omitempty"`
	// LocalAPIKey is legacy; live tokens live in the OS secret store under "local" / "local:<id>".
	LocalAPIKey string `json:"localApiKey,omitempty"`
	// LocalEndpoints is the list of OpenAI-compatible LAN/local servers.
	LocalEndpoints []LocalEndpoint `json:"localEndpoints,omitempty"`

	Shell          string   `json:"shell"`
	RecentProjects []string `json:"recentProjects"`
	LastProject    string   `json:"lastProject,omitempty"`
	// LockedProjects — workspaces on a "lock": no messages can be sent there and
	// the agent never runs, so different projects are not mixed by accident.
	LockedProjects []string `json:"lockedProjects,omitempty"`
	// ProjectRoots persists extra folders merged into a workspace (keyed by the
	// workspace anchor path). The anchor itself is not duplicated here.
	ProjectRoots map[string][]string `json:"projectRoots,omitempty"`
	// Workspaces — именованные рабочие пространства из нескольких папок
	// (как .code-workspace в Cursor). Ключ — служебная папка в AppData, в ней нет
	// кода: она нужна только как стабильный идентификатор чатов и замка.
	Workspaces []WorkspaceDef `json:"workspaces,omitempty"`
	// LastProjectParent is the folder the user last created a project in; the
	// open/create dialogs start from it.
	LastProjectParent string `json:"lastProjectParent,omitempty"`

	// LastRunVersion + CleanExit let the next launch explain a (re)start:
	// a version change means "update", an unclean exit means a crash/kill.
	LastRunVersion string `json:"lastRunVersion,omitempty"`
	CleanExit      bool   `json:"cleanExit,omitempty"`
	GitUsername    string `json:"gitUsername"`
	GitPassword    string `json:"gitPassword"`
	SSHUser        string `json:"sshUser"`
	ShowTerminal   bool   `json:"showTerminal"`
	// ShowFiles: nil = default true (visible). Explicit false remembers Hide files.
	ShowFiles *bool `json:"showFiles,omitempty"`
	// EndSound: nil = default true (play the chime when the agent finishes).
	// Explicit false remembers "Звук в конце работы" turned off.
	EndSound *bool `json:"endSound,omitempty"`
	// ShowSettings remembers the right settings pane visibility.
	ShowSettings bool `json:"showSettings"`

	// Theme: "dark" (default) or "light".
	Theme string `json:"theme,omitempty"`

	// UiFont: interface (sans) font id — "default" | "verdana" | "tahoma" | "arial" | "system".
	UiFont string `json:"uiFont,omitempty"`
	// MonoFont: monospace font id — "default" | "lucida" | "consolas" | "courier" | "cascadia".
	MonoFont string `json:"monoFont,omitempty"`

	// AgentMaxSteps caps the tool-using agent loop. 0 means the default
	// (config.DefaultAgentMaxSteps), negative means "no cap" — the run then
	// only warns after AgentWarnSteps.
	AgentMaxSteps int `json:"agentMaxSteps,omitempty"`

	// AgentWarnSteps is the step count after which a long run emits a warning
	// notice (0 = default, negative = never warn).
	AgentWarnSteps int `json:"agentWarnSteps,omitempty"`

	// AgentNarration — насколько подробно агент комментирует ход работы:
	// "" / "auto" (по обстановке: пояснять только значимые находки),
	// "always" (короткая строка на каждый значимый шаг), "never" (только результат).
	AgentNarration string `json:"agentNarration,omitempty"`

	// AgentStallMin — сколько минут тишины на шаге терпим, прежде чем оборвать
	// прогон с разбором. 0 = по умолчанию (DefaultAgentStallMin), -1 = выключено.
	AgentStallMin int `json:"agentStallMin,omitempty"`

	// AgentRetryCount — сколько раз переподключаемся к провайдеру после
	// сетевого обрыва внутри шага. 0 = DefaultAgentRetryCount.
	AgentRetryCount int `json:"agentRetryCount,omitempty"`

	// AgentRetryBudgetSec — суммарный лимит ожидания серии повторов, сек.
	// 0 = DefaultAgentRetryBudgetSec.
	AgentRetryBudgetSec int `json:"agentRetryBudgetSec,omitempty"`

	// HTTPProtocol — протокол для запросов к провайдерам: "" / "auto" (HTTP/2,
	// если сервер умеет) или "http11" (только HTTP/1.1, h2 выключен).
	HTTPProtocol string `json:"httpProtocol,omitempty"`

	// HTTP2PingSec — HTTP/2 keepalive: через сколько секунд тишины (ни одного
	// кадра от сервера) отправляем PING. 0 = DefaultHTTP2PingSec, -1 = выключено.
	HTTP2PingSec int `json:"http2PingSec,omitempty"`

	// EgressOn — Remote LLM Egress: HTTPS к провайдерам через nc-egress на VPS
	// (Settings → Network). Agent loop и tools остаются локально.
	EgressOn bool `json:"egressOn,omitempty"`
	// EgressEndpoint — host:port daemon'а в VPN, например 10.8.0.1:7788.
	EgressEndpoint string `json:"egressEndpoint,omitempty"`
	// EgressExtraHosts — доп. хосты allowlist на стороне UI (подсказка; enforce на daemon).
	EgressExtraHosts string `json:"egressExtraHosts,omitempty"`

	// UpdateMirrorOn — качать обновления со своего зеркала (Settings → Обновления).
	// По умолчанию выключено: остальные пользователи ходят на GitHub.
	UpdateMirrorOn bool `json:"updateMirrorOn,omitempty"`
	// UpdateMirrorURL — корень репозитория на зеркале, например
	// http://192.168.x.x:3000/PapaTramp/nc.ai. Личная настройка машины:
	// в репозиторий и в публичную сборку не попадает.
	UpdateMirrorURL string `json:"updateMirrorUrl,omitempty"`

	// AutoModels enables per-turn model routing (DeepSeek flash/pro/vision;
	// Z.ai free flash → glm-5.3; OpenRouter flash → coder on complex tasks).
	AutoModels bool `json:"autoModels,omitempty"`

	// ToolConfirm asks the user before dangerous tools (write_file, run_terminal,
	// git_push, ssh_exec). Default true when unset on first run — see ToolConfirmEnabled.
	ToolConfirm *bool `json:"toolConfirm,omitempty"`

	// WebToolsProvider selects the engine behind web_search / fetch_url:
	// "" / "auto" — DeepSeek Search & Fetch when a DeepSeek key exists, else
	// DuckDuckGo + direct GET; "deepseek" — DeepSeek only (with fallback);
	// "duckduckgo" — always the scrape.
	WebToolsProvider string `json:"webToolsProvider,omitempty"`

	// AllowedTools — инструменты, для которых пользователь сказал «Разрешить и
	// не спрашивать». Хранятся на диске, чтобы не спрашивать заново после
	// каждого перезапуска приложения (раньше список жил только в памяти).
	AllowedTools []string `json:"allowedTools,omitempty"`

	// PlanMode: explore-only (no writes/shell/git push/ssh).
	PlanMode bool `json:"planMode,omitempty"`

	// NewsAI: после «Обновить» в новостях автоматически анализировать новые
	// записи через текущего ИИ и показывать «что это значит и как использовать».
	// Default false: каждый анализ — один запрос к провайдеру.
	NewsAI bool `json:"newsAI,omitempty"`

	// MaxCostUSD — потолок расходов на один прогон в долларах; 0 = без потолка.
	MaxCostUSD float64 `json:"maxCostUsd,omitempty"`

	// SubagentsEnabled — родитель может звать инструмент task (вложенный прогон).
	// По умолчанию выкл. до обкатки (см. docs/roadmap.md §3).
	SubagentsEnabled bool `json:"subagentsEnabled,omitempty"`

	// SubagentsMaxSteps — лимит шагов у ребёнка (0 = DefaultSubagentsMaxSteps).
	SubagentsMaxSteps int `json:"subagentsMaxSteps,omitempty"`

	// SubagentsAllowWrite — разрешить ребёнку write/patch (по умолчанию только чтение).
	SubagentsAllowWrite bool `json:"subagentsAllowWrite,omitempty"`

	// SubagentsMaxPerRun — сколько task за один родительский прогон (0 = default).
	SubagentsMaxPerRun int `json:"subagentsMaxPerRun,omitempty"`
	// SubagentsParallel — сколько task-подагентов гоняем одновременно (0/1 =
	// по очереди). Ставим 2–3, только если слотов модели/квоты хватает.
	SubagentsParallel int `json:"subagentsParallel,omitempty"`

	// MCPServers — реестр внешних MCP-серверов (см. docs/mcp.md). Секреты не здесь.
	MCPServers []MCPServerSettings `json:"mcpServers,omitempty"`

	// PilotEnabled включает runtime управления экраном (docs/pilot-api.md).
	// По умолчанию выкл.: нет HUD и явного Start — нет захвата и ввода.
	PilotEnabled bool `json:"pilotEnabled,omitempty"`

	// LocalLite: short system prompt + reduced tools for weak local LLMs.
	// Default false — full prompt/tools work better on capable coder models (7B+).
	// Nil = unset → off (see LocalLiteEnabled).
	LocalLite *bool `json:"localLite,omitempty"`

	// LocalSkipRules: не подключать проектные правила на Local (правила проекта
	// занимают десятки КБ и на маленьком окне контекста вытесняют задачу).
	// Nil = unset → off (see LocalSkipRulesEnabled).
	LocalSkipRules *bool `json:"localSkipRules,omitempty"`

	// Main window geometry (logical pixels). Zero width/height → defaults.
	WindowWidth     int  `json:"windowWidth,omitempty"`
	WindowHeight    int  `json:"windowHeight,omitempty"`
	WindowX         int  `json:"windowX,omitempty"`
	WindowY         int  `json:"windowY,omitempty"`
	WindowPosSet    bool `json:"windowPosSet,omitempty"`
	WindowMaximised bool `json:"windowMaximised,omitempty"`

	// Inner layout sizes (px). Zero → CSS defaults.
	LayoutProjectsW int `json:"layoutProjectsW,omitempty"`
	LayoutTreeW     int `json:"layoutTreeW,omitempty"`
	LayoutSettingsW int `json:"layoutSettingsW,omitempty"`
	LayoutTerminalH int `json:"layoutTerminalH,omitempty"`
	LayoutComposerH int `json:"layoutComposerH,omitempty"`
	LayoutChatMaxW  int `json:"layoutChatMaxW,omitempty"`

	// All-time API usage counters (legacy combined + per-provider).
	TotalCostUSD         float64 `json:"totalCostUsd"`
	TotalInputTokens     int     `json:"totalInputTokens"`
	TotalOutputTokens    int     `json:"totalOutputTokens"`
	TotalCacheHitTokens  int     `json:"totalCacheHitTokens,omitempty"`
	TotalCacheMissTokens int     `json:"totalCacheMissTokens,omitempty"`

	DeepSeekCostUSD         float64 `json:"deepseekCostUsd,omitempty"`
	DeepSeekInputTokens     int     `json:"deepseekInputTokens,omitempty"`
	DeepSeekOutputTokens    int     `json:"deepseekOutputTokens,omitempty"`
	DeepSeekCacheHitTokens  int     `json:"deepseekCacheHitTokens,omitempty"`
	DeepSeekCacheMissTokens int     `json:"deepseekCacheMissTokens,omitempty"`

	ZaiCostUSD         float64 `json:"zaiCostUsd,omitempty"`
	ZaiInputTokens     int     `json:"zaiInputTokens,omitempty"`
	ZaiOutputTokens    int     `json:"zaiOutputTokens,omitempty"`
	ZaiCacheHitTokens  int     `json:"zaiCacheHitTokens,omitempty"`
	ZaiCacheMissTokens int     `json:"zaiCacheMissTokens,omitempty"`

	OpenRouterCostUSD         float64 `json:"openrouterCostUsd,omitempty"`
	OpenRouterInputTokens     int     `json:"openrouterInputTokens,omitempty"`
	OpenRouterOutputTokens    int     `json:"openrouterOutputTokens,omitempty"`
	OpenRouterCacheHitTokens  int     `json:"openrouterCacheHitTokens,omitempty"`
	OpenRouterCacheMissTokens int     `json:"openrouterCacheMissTokens,omitempty"`

	QwenCostUSD         float64 `json:"qwenCostUsd,omitempty"`
	QwenInputTokens     int     `json:"qwenInputTokens,omitempty"`
	QwenOutputTokens    int     `json:"qwenOutputTokens,omitempty"`
	QwenCacheHitTokens  int     `json:"qwenCacheHitTokens,omitempty"`
	QwenCacheMissTokens int     `json:"qwenCacheMissTokens,omitempty"`

	KimiCostUSD         float64 `json:"kimiCostUsd,omitempty"`
	KimiInputTokens     int     `json:"kimiInputTokens,omitempty"`
	KimiOutputTokens    int     `json:"kimiOutputTokens,omitempty"`
	KimiCacheHitTokens  int     `json:"kimiCacheHitTokens,omitempty"`
	KimiCacheMissTokens int     `json:"kimiCacheMissTokens,omitempty"`

	YandexCostUSD         float64 `json:"yandexCostUsd,omitempty"`
	YandexInputTokens     int     `json:"yandexInputTokens,omitempty"`
	YandexOutputTokens    int     `json:"yandexOutputTokens,omitempty"`
	YandexCacheHitTokens  int     `json:"yandexCacheHitTokens,omitempty"`
	YandexCacheMissTokens int     `json:"yandexCacheMissTokens,omitempty"`

	LocalCostUSD         float64 `json:"localCostUsd,omitempty"`
	LocalInputTokens     int     `json:"localInputTokens,omitempty"`
	LocalOutputTokens    int     `json:"localOutputTokens,omitempty"`
	LocalCacheHitTokens  int     `json:"localCacheHitTokens,omitempty"`
	LocalCacheMissTokens int     `json:"localCacheMissTokens,omitempty"`

	// LastSeenVersion is the app version for which Welcome was already shown.
	LastSeenVersion string `json:"lastSeenVersion,omitempty"`

	// Cached official price sheets (weekly refresh from provider docs).
	DeepSeekPeakPrices        map[string]costing.Prices `json:"deepseekPeakPrices,omitempty"`
	DeepSeekPeakWindows       []costing.PeakWindow      `json:"deepseekPeakWindows,omitempty"`
	DeepSeekPricesCheckedAt   string                    `json:"deepseekPricesCheckedAt,omitempty"` // RFC3339 UTC
	ZaiPrices                 map[string]costing.Prices `json:"zaiPrices,omitempty"`
	ZaiPricesCheckedAt        string                    `json:"zaiPricesCheckedAt,omitempty"`
	OpenRouterPrices          map[string]costing.Prices `json:"openrouterPrices,omitempty"`
	OpenRouterPricesCheckedAt string                    `json:"openrouterPricesCheckedAt,omitempty"`
	// DeepSeekModelsSeen is the last catalog returned by GET /models; used to
	// notify the chat when DeepSeek adds or retires models.
	DeepSeekModelsSeen []string `json:"deepSeekModelsSeen,omitempty"`
}

// MarshalJSON never writes API keys or git passwords to disk.
func (s Settings) MarshalJSON() ([]byte, error) {
	type persist Settings
	p := persist(s)
	p.DeepSeekAPIKey = ""
	p.ZaiAPIKey = ""
	p.OpenRouterAPIKey = ""
	p.QwenAPIKey = ""
	p.KimiAPIKey = ""
	p.YandexAPIKey = ""
	p.LocalAPIKey = ""
	p.GitPassword = ""
	return json.Marshal(p)
}

type Store struct {
	mu       sync.RWMutex
	settings Settings
	path     string
	baseDir  string
	sec      *secrets.Store
	keys     map[string]string
	fileOnly bool
}

func NewStore() *Store {
	return &Store{
		settings: Settings{
			ActiveProvider:  ProviderDeepSeek,
			DeepSeekModel:   "deepseek-flash",
			ZaiModel:        "glm-4.7-flash",
			ZaiEndpoint:     "paas",
			OpenRouterModel: "qwen/qwen3-coder-flash:floor",
			QwenModel:       "qwen-plus",
			QwenEndpoint:    QwenEndpointIntl,
			KimiModel:       "kimi-k3.1-pro",
			YandexModel:     "yandexgpt",
			LocalBaseURL:    DefaultLocalBaseURL,
			Shell:           "",
			AgentMaxSteps:   DefaultAgentMaxSteps,
			AgentWarnSteps:  DefaultAgentWarnSteps,
			AgentStallMin:   DefaultAgentStallMin,
			AutoModels:      true,
		},
		keys: map[string]string{},
	}
}

// NewStoreForTest writes settings + secrets under dir and never uses the OS vault.
func NewStoreForTest(dir string) *Store {
	s := NewStore()
	s.baseDir = dir
	s.path = filepath.Join(dir, "settings.json")
	s.fileOnly = true
	return s
}

func (s *Store) AppDataDir() (string, error) {
	if strings.TrimSpace(s.baseDir) != "" {
		if err := os.MkdirAll(s.baseDir, 0o700); err != nil {
			return "", err
		}
		return s.baseDir, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, appDirName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

func (s *Store) SSHDir() (string, error) {
	base, err := s.AppDataDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "ssh")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

func (s *Store) configPath() (string, error) {
	if s.path != "" {
		return s.path, nil
	}
	base, err := s.AppDataDir()
	if err != nil {
		return "", err
	}
	s.path = filepath.Join(base, "settings.json")
	return s.path, nil
}

func (s *Store) Load() error {
	path, err := s.configPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s.Save()
		}
		return err
	}
	s.mu.Lock()
	if err := json.Unmarshal(data, &s.settings); err != nil {
		s.mu.Unlock()
		return err
	}
	if s.settings.ActiveProvider == "" {
		s.settings.ActiveProvider = ProviderDeepSeek
	} else {
		s.settings.ActiveProvider = normalizeProvider(s.settings.ActiveProvider)
	}
	if s.settings.ZaiModel == "" {
		s.settings.ZaiModel = "glm-4.7-flash"
	}
	if s.settings.ZaiEndpoint == "" {
		s.settings.ZaiEndpoint = "paas"
	} else {
		s.settings.ZaiEndpoint = normalizeZaiEndpoint(s.settings.ZaiEndpoint)
	}
	if s.settings.DeepSeekModel == "" {
		s.settings.DeepSeekModel = "deepseek-flash"
	}
	if s.settings.OpenRouterModel == "" {
		s.settings.OpenRouterModel = "qwen/qwen3-coder-flash:floor"
	}
	if s.settings.QwenModel == "" {
		s.settings.QwenModel = "qwen-plus"
	}
	s.settings.QwenEndpoint = normalizeQwenEndpoint(s.settings.QwenEndpoint)
	if s.settings.KimiModel == "" {
		s.settings.KimiModel = "kimi-k3.1-pro"
	}
	endpointsChanged := s.ensureLocalEndpointsLocked()
	// Legacy default was the bare name "powershell"; empty now means auto-detect (pwsh → PS5).
	if strings.EqualFold(strings.TrimSpace(s.settings.Shell), "powershell") {
		s.settings.Shell = ""
	}
	// Migrate pre-multi-provider totals into DeepSeek bucket once.
	if s.settings.DeepSeekCostUSD == 0 && s.settings.DeepSeekInputTokens == 0 &&
		s.settings.DeepSeekOutputTokens == 0 && s.settings.ZaiCostUSD == 0 &&
		(s.settings.TotalCostUSD != 0 || s.settings.TotalInputTokens != 0 || s.settings.TotalOutputTokens != 0) {
		s.settings.DeepSeekCostUSD = s.settings.TotalCostUSD
		s.settings.DeepSeekInputTokens = s.settings.TotalInputTokens
		s.settings.DeepSeekOutputTokens = s.settings.TotalOutputTokens
	}
	if err := s.ensureSecretsLocked(); err != nil {
		s.mu.Unlock()
		return err
	}
	migrated := s.migrateLegacyKeysLocked() || endpointsChanged
	s.mu.Unlock()
	if migrated {
		return s.Save()
	}
	return nil
}

func (s *Store) Save() error {
	path, err := s.configPath()
	if err != nil {
		return err
	}
	s.mu.RLock()
	data, err := json.MarshalIndent(&s.settings, "", "  ")
	s.mu.RUnlock()
	if err != nil {
		return err
	}
	return fsx.WriteFileAtomic(path, data, 0o600)
}

func (s *Store) Get() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings
}

func (s *Store) SetDeepSeekAPIKey(key string) error {
	return s.setAPIKey(ProviderDeepSeek, key)
}

func (s *Store) SetDeepSeekModel(model string) error {
	s.mu.Lock()
	s.settings.DeepSeekModel = model
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetZaiAPIKey(key string) error {
	return s.setAPIKey(ProviderZAI, key)
}

func (s *Store) SetZaiModel(model string) error {
	s.mu.Lock()
	s.settings.ZaiModel = model
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetZaiEndpoint(endpoint string) error {
	s.mu.Lock()
	s.settings.ZaiEndpoint = normalizeZaiEndpoint(endpoint)
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetOpenRouterAPIKey(key string) error {
	return s.setAPIKey(ProviderOpenRouter, key)
}

func (s *Store) SetOpenRouterModel(model string) error {
	s.mu.Lock()
	s.settings.OpenRouterModel = model
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetQwenAPIKey(key string) error {
	return s.setAPIKey(ProviderQwen, key)
}

func (s *Store) SetQwenModel(model string) error {
	s.mu.Lock()
	s.settings.QwenModel = model
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetQwenEndpoint(endpoint string) error {
	s.mu.Lock()
	s.settings.QwenEndpoint = normalizeQwenEndpoint(endpoint)
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetKimiAPIKey(key string) error {
	return s.setAPIKey(ProviderKimi, key)
}

func (s *Store) SetKimiModel(model string) error {
	s.mu.Lock()
	s.settings.KimiModel = model
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetYandexAPIKey(key string) error {
	return s.setAPIKey(ProviderYandex, key)
}

func (s *Store) SetYandexModel(model string) error {
	s.mu.Lock()
	s.settings.YandexModel = model
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetYandexFolderID(folderID string) error {
	s.mu.Lock()
	s.settings.YandexFolderID = strings.TrimSpace(folderID)
	s.mu.Unlock()
	return s.Save()
}

// YandexFolderID returns the stored Yandex Cloud folder id.
func (s *Store) YandexFolderID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return strings.TrimSpace(s.settings.YandexFolderID)
}

// QwenEndpoint returns the normalized stored DashScope / Token Plan route.
func (s *Store) QwenEndpoint() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return normalizeQwenEndpoint(s.settings.QwenEndpoint)
}

// QwenBaseURL returns the compatible-mode root for the stored endpoint.
func (s *Store) QwenBaseURL() string {
	return qwenBaseURLFor(s.QwenEndpoint())
}

func normalizeQwenEndpoint(endpoint string) string {
	switch strings.TrimSpace(strings.ToLower(endpoint)) {
	case QwenEndpointCn:
		return QwenEndpointCn
	case QwenEndpointTokenPlan:
		return QwenEndpointTokenPlan
	default:
		return QwenEndpointIntl
	}
}

func (s *Store) SetLocalAPIKey(key string) error {
	p := s.Provider()
	if !IsLocalProvider(p) {
		p = MakeLocalProvider(DefaultLocalEndpointID)
	}
	return s.setAPIKey(p, key)
}

func (s *Store) SetLocalModel(model string) error {
	s.mu.Lock()
	s.ensureLocalEndpointsLocked()
	model = strings.TrimSpace(model)
	if ep := s.activeLocalEndpointLocked(); ep != nil {
		ep.Model = model
	} else if len(s.settings.LocalEndpoints) > 0 {
		s.settings.LocalEndpoints[0].Model = model
	}
	s.syncLegacyLocalFieldsLocked()
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetLocalBaseURL(baseURL string) error {
	s.mu.Lock()
	s.ensureLocalEndpointsLocked()
	url := normalizeLocalBaseURL(baseURL)
	if ep := s.activeLocalEndpointLocked(); ep != nil {
		ep.BaseURL = url
	} else if len(s.settings.LocalEndpoints) > 0 {
		s.settings.LocalEndpoints[0].BaseURL = url
	}
	s.syncLegacyLocalFieldsLocked()
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) LocalBaseURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if ep := s.activeLocalEndpointLocked(); ep != nil {
		return normalizeLocalBaseURL(ep.BaseURL)
	}
	if len(s.settings.LocalEndpoints) > 0 {
		return normalizeLocalBaseURL(s.settings.LocalEndpoints[0].BaseURL)
	}
	return normalizeLocalBaseURL(s.settings.LocalBaseURL)
}

func (s *Store) LocalModel() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if ep := s.activeLocalEndpointLocked(); ep != nil {
		return strings.TrimSpace(ep.Model)
	}
	if len(s.settings.LocalEndpoints) > 0 {
		return strings.TrimSpace(s.settings.LocalEndpoints[0].Model)
	}
	return strings.TrimSpace(s.settings.LocalModel)
}

func normalizeLocalBaseURL(u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return DefaultLocalBaseURL
	}
	if !strings.Contains(u, "://") {
		u = "http://" + u
	}
	return strings.TrimRight(u, "/")
}

func (s *Store) ZaiEndpoint() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return normalizeZaiEndpoint(s.settings.ZaiEndpoint)
}

func normalizeZaiEndpoint(e string) string {
	switch e {
	case "coding":
		return "coding"
	default:
		return "paas"
	}
}

// Provider returns the normalized active provider id.
func (s *Store) Provider() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return normalizeProvider(s.settings.ActiveProvider)
}

func (s *Store) SetActiveProvider(provider string) error {
	s.mu.Lock()
	p := normalizeProvider(provider)
	if IsLocalProvider(p) {
		s.ensureLocalEndpointsLocked()
		id := LocalEndpointID(p)
		if s.indexLocalEndpointLocked(id) < 0 && len(s.settings.LocalEndpoints) > 0 {
			p = MakeLocalProvider(s.settings.LocalEndpoints[0].ID)
		}
		s.syncLegacyLocalFieldsLocked()
	}
	s.settings.ActiveProvider = p
	s.mu.Unlock()
	return s.Save()
}

// ActiveAPIKey returns the API key for the active provider.
func (s *Store) ActiveAPIKey() string {
	return s.APIKey(s.Provider())
}

// FallbackProvider — провайдер на случай длинного лимита у основного ("" = нет).
func (s *Store) FallbackProvider() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return strings.TrimSpace(s.settings.FallbackProvider)
}

// FallbackModel — модель фолбэк-провайдера ("" = его модель по умолчанию).
func (s *Store) FallbackModel() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return strings.TrimSpace(s.settings.FallbackModel)
}

// SetFallbackProvider сохраняет фолбэк-провайдера; пусто — выключает фолбэк.
func (s *Store) SetFallbackProvider(provider string) error {
	s.mu.Lock()
	s.settings.FallbackProvider = strings.TrimSpace(provider)
	s.mu.Unlock()
	return s.Save()
}

// SetFallbackModel сохраняет модель фолбэка (пусто — модель провайдера по умолчанию).
func (s *Store) SetFallbackModel(model string) error {
	s.mu.Lock()
	s.settings.FallbackModel = strings.TrimSpace(model)
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) APIKey(provider string) string {
	id := secretID(provider)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keys == nil {
		s.keys = map[string]string{}
	}
	if v, ok := s.keys[id]; ok {
		return v
	}
	if err := s.ensureSecretsLocked(); err != nil {
		return ""
	}
	v, err := s.sec.Get(id)
	if err != nil {
		return ""
	}
	s.keys[id] = v
	return v
}

func (s *Store) HasAPIKey(provider string) bool {
	return strings.TrimSpace(s.APIKey(provider)) != ""
}

func (s *Store) ClearAPIKey(provider string) error {
	return s.setAPIKey(provider, "")
}

func (s *Store) ClearAllAPIKeys() error {
	var first error
	for _, id := range []string{ProviderDeepSeek, ProviderZAI, ProviderOpenRouter, ProviderQwen, ProviderKimi, ProviderYandex} {
		if err := s.setAPIKey(id, ""); err != nil && first == nil {
			first = err
		}
	}
	for _, ep := range s.LocalEndpoints() {
		if err := s.setAPIKey(MakeLocalProvider(ep.ID), ""); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (s *Store) SecretsBackendLabel() string {
	return secrets.BackendLabel()
}

func secretID(provider string) string {
	p := normalizeProvider(provider)
	switch {
	case p == ProviderZAI:
		return secrets.IDZai
	case p == ProviderOpenRouter:
		return secrets.IDOpenRouter
	case p == ProviderQwen:
		return secrets.IDQwen
	case p == ProviderKimi:
		return secrets.IDKimi
	case p == ProviderYandex:
		return secrets.IDYandex
	case IsLocalProvider(p):
		return LocalSecretID(LocalEndpointID(p))
	default:
		return secrets.IDDeepSeek
	}
}

func (s *Store) ensureSecretsLocked() error {
	if s.sec != nil {
		return nil
	}
	dir, err := s.AppDataDir()
	if err != nil {
		return err
	}
	if s.fileOnly {
		s.sec = secrets.OpenFileOnly(dir)
	} else {
		s.sec = secrets.Open(dir)
	}
	if s.keys == nil {
		s.keys = map[string]string{}
	}
	return nil
}

func (s *Store) migrateLegacyKeysLocked() bool {
	if s.sec == nil {
		return false
	}
	changed := false
	move := func(id, raw string, clear func()) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		if err := s.sec.Set(id, raw); err != nil {
			return
		}
		s.keys[id] = raw
		clear()
		changed = true
	}
	move(secrets.IDDeepSeek, s.settings.DeepSeekAPIKey, func() { s.settings.DeepSeekAPIKey = "" })
	move(secrets.IDZai, s.settings.ZaiAPIKey, func() { s.settings.ZaiAPIKey = "" })
	move(secrets.IDOpenRouter, s.settings.OpenRouterAPIKey, func() { s.settings.OpenRouterAPIKey = "" })
	move(secrets.IDQwen, s.settings.QwenAPIKey, func() { s.settings.QwenAPIKey = "" })
	move(secrets.IDKimi, s.settings.KimiAPIKey, func() { s.settings.KimiAPIKey = "" })
	move(secrets.IDYandex, s.settings.YandexAPIKey, func() { s.settings.YandexAPIKey = "" })
	move(secrets.IDLocal, s.settings.LocalAPIKey, func() { s.settings.LocalAPIKey = "" })
	if strings.TrimSpace(s.settings.GitPassword) != "" {
		s.settings.GitPassword = ""
		changed = true
	}
	for _, id := range []string{secrets.IDDeepSeek, secrets.IDZai, secrets.IDOpenRouter, secrets.IDQwen, secrets.IDKimi, secrets.IDYandex, secrets.IDLocal} {
		if s.keys[id] != "" {
			continue
		}
		if v, err := s.sec.Get(id); err == nil && v != "" {
			s.keys[id] = v
		}
	}
	return changed
}

func (s *Store) setAPIKey(provider, key string) error {
	id := secretID(provider)
	key = strings.TrimSpace(key)
	s.mu.Lock()
	if err := s.ensureSecretsLocked(); err != nil {
		s.mu.Unlock()
		return err
	}
	var err error
	if key == "" {
		err = s.sec.Delete(id)
		delete(s.keys, id)
	} else {
		err = s.sec.Set(id, key)
		if err == nil {
			s.keys[id] = key
		}
	}
	s.settings.DeepSeekAPIKey = ""
	s.settings.ZaiAPIKey = ""
	s.settings.OpenRouterAPIKey = ""
	s.settings.QwenAPIKey = ""
	s.settings.KimiAPIKey = ""
	s.settings.YandexAPIKey = ""
	s.settings.LocalAPIKey = ""
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.Save()
}

// ActiveModel returns the model id for the active provider.
func (s *Store) ActiveModel() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p := normalizeProvider(s.settings.ActiveProvider)
	switch {
	case p == ProviderZAI:
		return s.settings.ZaiModel
	case p == ProviderOpenRouter:
		return s.settings.OpenRouterModel
	case p == ProviderQwen:
		if s.settings.QwenModel == "" {
			return "qwen-plus"
		}
		return s.settings.QwenModel
	case p == ProviderKimi:
		if s.settings.KimiModel == "" {
			return "kimi-k3.1-pro"
		}
		return s.settings.KimiModel
	case p == ProviderYandex:
		if s.settings.YandexModel == "" {
			return "yandexgpt"
		}
		return s.settings.YandexModel
	case IsLocalProvider(p):
		if ep := s.activeLocalEndpointLocked(); ep != nil {
			return strings.TrimSpace(ep.Model)
		}
		return strings.TrimSpace(s.settings.LocalModel)
	default:
		return s.settings.DeepSeekModel
	}
}

// SetActiveModel persists the model for the currently active provider.
func (s *Store) SetActiveModel(model string) error {
	s.mu.Lock()
	p := normalizeProvider(s.settings.ActiveProvider)
	switch {
	case p == ProviderZAI:
		s.settings.ZaiModel = model
	case p == ProviderOpenRouter:
		s.settings.OpenRouterModel = model
	case p == ProviderQwen:
		s.settings.QwenModel = model
	case p == ProviderKimi:
		s.settings.KimiModel = model
	case p == ProviderYandex:
		s.settings.YandexModel = model
	case IsLocalProvider(p):
		model = strings.TrimSpace(model)
		if ep := s.activeLocalEndpointLocked(); ep != nil {
			ep.Model = model
		}
		s.syncLegacyLocalFieldsLocked()
	default:
		s.settings.DeepSeekModel = model
	}
	s.mu.Unlock()
	return s.Save()
}

func normalizeProvider(p string) string {
	p = strings.TrimSpace(strings.ToLower(p))
	switch {
	case p == ProviderZAI:
		return ProviderZAI
	case p == ProviderOpenRouter:
		return ProviderOpenRouter
	case p == ProviderQwen:
		return ProviderQwen
	case p == ProviderKimi:
		return ProviderKimi
	case p == ProviderYandex:
		return ProviderYandex
	case IsLocalProvider(p):
		return MakeLocalProvider(LocalEndpointID(p))
	default:
		return ProviderDeepSeek
	}
}

func (s *Store) AutoModels() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.AutoModels
}

func (s *Store) SetAutoModels(on bool) error {
	s.mu.Lock()
	s.settings.AutoModels = on
	s.mu.Unlock()
	return s.Save()
}

// ToolConfirmEnabled reports whether dangerous tools require UI approval.
// Default is true when the setting was never persisted.
func (s *Store) ToolConfirmEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.ToolConfirm == nil {
		return true
	}
	return *s.settings.ToolConfirm
}

func (s *Store) SetToolConfirm(on bool) error {
	s.mu.Lock()
	v := on
	s.settings.ToolConfirm = &v
	s.mu.Unlock()
	return s.Save()
}

// AllowedToolNames returns tools remembered as «Разрешить и не спрашивать».
func (s *Store) AllowedToolNames() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, 0, len(s.settings.AllowedTools))
	out = append(out, s.settings.AllowedTools...)
	return out
}

// SetAllowedToolNames persists the «Разрешить и не спрашивать» tool list.
func (s *Store) SetAllowedToolNames(names []string) error {
	s.mu.Lock()
	s.settings.AllowedTools = append([]string(nil), names...)
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) PlanModeEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.PlanMode
}

// NewsAIEnabled — анализировать новые записи новостей провайдеров через ИИ.
func (s *Store) NewsAIEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.NewsAI
}

// SetNewsAI persists the news-analysis toggle.
func (s *Store) SetNewsAI(on bool) error {
	s.mu.Lock()
	s.settings.NewsAI = on
	s.mu.Unlock()
	return s.Save()
}

// MaxCostUSD — потолок расходов на один прогон (0 = без потолка).
func (s *Store) MaxCostUSD() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.MaxCostUSD
}

// SetMaxCostUSD persists the per-run cost cap.
func (s *Store) SetMaxCostUSD(v float64) error {
	s.mu.Lock()
	s.settings.MaxCostUSD = v
	s.mu.Unlock()
	return s.Save()
}

// WebToolsProviderName returns the canonical web-tools provider:
// "auto" (default), "deepseek" or "duckduckgo".
func (s *Store) WebToolsProviderName() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return normalizeWebTools(s.settings.WebToolsProvider)
}

// SetWebToolsProvider persists the web-tools provider; unknown values fall back
// to "auto" instead of failing the whole settings save.
func (s *Store) SetWebToolsProvider(v string) error {
	s.mu.Lock()
	s.settings.WebToolsProvider = normalizeWebTools(v)
	s.mu.Unlock()
	return s.Save()
}

// normalizeWebTools maps empty/legacy/unknown values to a known provider.
// The default is DuckDuckGo: the DeepSeek API is billed per request, so it must
// be an explicit choice, never a silent default (docs/exchange-protocols/deepseek.md §14).
func normalizeWebTools(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "deepseek":
		return "deepseek"
	case "auto":
		return "auto"
	default:
		return "duckduckgo"
	}
}

func (s *Store) SetPlanMode(on bool) error {
	s.mu.Lock()
	s.settings.PlanMode = on
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) PilotEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.PilotEnabled
}

func (s *Store) SetPilotEnabled(on bool) error {
	s.mu.Lock()
	s.settings.PilotEnabled = on
	s.mu.Unlock()
	return s.Save()
}

// DefaultSubagentsMaxSteps — лимит шагов подагента, если в настройках 0.
const DefaultSubagentsMaxSteps = 12

// DefaultSubagentsMaxPerRun — сколько task за один родительский прогон.
const DefaultSubagentsMaxPerRun = 3

// DefaultSubagentsParallel — подагенты по очереди: параллельность включают
// осознанно, когда модель держит несколько одновременных запросов.
const DefaultSubagentsParallel = 1

func (s *Store) SubagentsEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.SubagentsEnabled
}

func (s *Store) SetSubagentsEnabled(on bool) error {
	s.mu.Lock()
	s.settings.SubagentsEnabled = on
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SubagentsMaxSteps() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.SubagentsMaxSteps <= 0 {
		return DefaultSubagentsMaxSteps
	}
	return s.settings.SubagentsMaxSteps
}

func (s *Store) SetSubagentsMaxSteps(n int) error {
	s.mu.Lock()
	s.settings.SubagentsMaxSteps = n
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SubagentsAllowWrite() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.SubagentsAllowWrite
}

func (s *Store) SetSubagentsAllowWrite(on bool) error {
	s.mu.Lock()
	s.settings.SubagentsAllowWrite = on
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SubagentsMaxPerRun() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.SubagentsMaxPerRun <= 0 {
		return DefaultSubagentsMaxPerRun
	}
	return s.settings.SubagentsMaxPerRun
}

func (s *Store) SetSubagentsMaxPerRun(n int) error {
	s.mu.Lock()
	s.settings.SubagentsMaxPerRun = n
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SubagentsParallel() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.SubagentsParallel <= 0 {
		return DefaultSubagentsParallel
	}
	if s.settings.SubagentsParallel > 8 {
		return 8
	}
	return s.settings.SubagentsParallel
}

func (s *Store) SetSubagentsParallel(n int) error {
	s.mu.Lock()
	s.settings.SubagentsParallel = n
	s.mu.Unlock()
	return s.Save()
}

// MCPServers returns a copy of configured MCP servers.
func (s *Store) MCPServers() []MCPServerSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]MCPServerSettings, len(s.settings.MCPServers))
	copy(out, s.settings.MCPServers)
	return out
}

// SetMCPServers replaces the MCP server list.
func (s *Store) SetMCPServers(list []MCPServerSettings) error {
	s.mu.Lock()
	cp := make([]MCPServerSettings, len(list))
	copy(cp, list)
	s.settings.MCPServers = cp
	s.mu.Unlock()
	return s.Save()
}

// LocalLiteEnabled reports whether Local uses the short prompt + reduced tools.
// Default false when unset (full agent works better on qwen-coder 7B/14B).
func (s *Store) LocalLiteEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.LocalLite == nil {
		return false
	}
	return *s.settings.LocalLite
}

func (s *Store) SetLocalLite(on bool) error {
	s.mu.Lock()
	v := on
	s.settings.LocalLite = &v
	s.mu.Unlock()
	return s.Save()
}

// LocalSkipRulesEnabled reports whether Local runs skip project rules.
// Правила проекта — десятки КБ: на маленьком окне контекста они вытесняют
// собственно задачу. Nil = unset → off.
func (s *Store) LocalSkipRulesEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.LocalSkipRules == nil {
		return false
	}
	return *s.settings.LocalSkipRules
}

func (s *Store) SetLocalSkipRules(on bool) error {
	s.mu.Lock()
	v := on
	s.settings.LocalSkipRules = &v
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetGitAuth(user, pass string) error {
	s.mu.Lock()
	s.settings.GitUsername = user
	s.settings.GitPassword = pass
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetShowTerminal(show bool) error {
	s.mu.Lock()
	s.settings.ShowTerminal = show
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetShell(path string) error {
	s.mu.Lock()
	s.settings.Shell = strings.TrimSpace(path)
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) FilesVisible() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.ShowFiles == nil {
		return true
	}
	return *s.settings.ShowFiles
}

func (s *Store) SetShowFiles(show bool) error {
	s.mu.Lock()
	v := show
	s.settings.ShowFiles = &v
	s.mu.Unlock()
	return s.Save()
}

// EndSoundEnabled reports whether the chime plays when the agent finishes.
// Default is true: the sound is on until the user turns it off.
func (s *Store) EndSoundEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.EndSound == nil {
		return true
	}
	return *s.settings.EndSound
}

func (s *Store) SetEndSound(on bool) error {
	s.mu.Lock()
	v := on
	s.settings.EndSound = &v
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetShowSettings(show bool) error {
	s.mu.Lock()
	s.settings.ShowSettings = show
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) LastSeenVersion() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.LastSeenVersion
}

func (s *Store) SetLastSeenVersion(ver string) error {
	s.mu.Lock()
	s.settings.LastSeenVersion = strings.TrimSpace(ver)
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) DeepSeekPeakPrices() map[string]costing.Prices {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return clonePriceMap(s.settings.DeepSeekPeakPrices)
}

func (s *Store) DeepSeekPeakWindows() []costing.PeakWindow {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.settings.DeepSeekPeakWindows) == 0 {
		return nil
	}
	out := make([]costing.PeakWindow, len(s.settings.DeepSeekPeakWindows))
	copy(out, s.settings.DeepSeekPeakWindows)
	return out
}

func (s *Store) DeepSeekPricesCheckedAt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return parseRFC3339(s.settings.DeepSeekPricesCheckedAt)
}

func (s *Store) SetDeepSeekPricing(peak map[string]costing.Prices, windows []costing.PeakWindow, checkedAt time.Time) error {
	s.mu.Lock()
	s.settings.DeepSeekPeakPrices = clonePriceMap(peak)
	if len(windows) > 0 {
		w := make([]costing.PeakWindow, len(windows))
		copy(w, windows)
		s.settings.DeepSeekPeakWindows = w
	}
	if !checkedAt.IsZero() {
		s.settings.DeepSeekPricesCheckedAt = checkedAt.UTC().Format(time.RFC3339)
	}
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) ZaiPrices() map[string]costing.Prices {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return clonePriceMap(s.settings.ZaiPrices)
}

func (s *Store) ZaiPricesCheckedAt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return parseRFC3339(s.settings.ZaiPricesCheckedAt)
}

func (s *Store) SetZaiPricing(sheet map[string]costing.Prices, checkedAt time.Time) error {
	s.mu.Lock()
	s.settings.ZaiPrices = clonePriceMap(sheet)
	if !checkedAt.IsZero() {
		s.settings.ZaiPricesCheckedAt = checkedAt.UTC().Format(time.RFC3339)
	}
	s.mu.Unlock()
	return s.Save()
}

// DeepSeekModelsSeen returns the last catalog from GET /models (may be empty).
func (s *Store) DeepSeekModelsSeen() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, len(s.settings.DeepSeekModelsSeen))
	copy(out, s.settings.DeepSeekModelsSeen)
	return out
}

// SetDeepSeekModelsSeen stores the latest catalog snapshot.
func (s *Store) SetDeepSeekModelsSeen(models []string) error {
	s.mu.Lock()
	seen := make([]string, len(models))
	copy(seen, models)
	s.settings.DeepSeekModelsSeen = seen
	s.mu.Unlock()
	return s.Save()
}

// OpenRouterModel returns the saved OpenRouter model id.
func (s *Store) OpenRouterModel() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.OpenRouterModel
}

func (s *Store) OpenRouterPrices() map[string]costing.Prices {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return clonePriceMap(s.settings.OpenRouterPrices)
}

func (s *Store) OpenRouterPricesCheckedAt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return parseRFC3339(s.settings.OpenRouterPricesCheckedAt)
}

func (s *Store) SetOpenRouterPricing(sheet map[string]costing.Prices, checkedAt time.Time) error {
	s.mu.Lock()
	s.settings.OpenRouterPrices = clonePriceMap(sheet)
	if !checkedAt.IsZero() {
		s.settings.OpenRouterPricesCheckedAt = checkedAt.UTC().Format(time.RFC3339)
	}
	s.mu.Unlock()
	return s.Save()
}

func clonePriceMap(in map[string]costing.Prices) map[string]costing.Prices {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]costing.Prices, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func parseRFC3339(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}

func (s *Store) SetTheme(theme string) error {
	switch theme {
	case "light", "dark":
	default:
		theme = "dark"
	}
	s.mu.Lock()
	s.settings.Theme = theme
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) Theme() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.Theme == "light" {
		return "light"
	}
	return "dark"
}

func normalizeUiFont(id string) string {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case "verdana", "tahoma", "arial", "system":
		return strings.ToLower(strings.TrimSpace(id))
	default:
		return "default"
	}
}

func normalizeMonoFont(id string) string {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case "lucida", "consolas", "courier", "cascadia":
		return strings.ToLower(strings.TrimSpace(id))
	default:
		return "default"
	}
}

func (s *Store) SetUiFont(id string) error {
	id = normalizeUiFont(id)
	s.mu.Lock()
	s.settings.UiFont = id
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) UiFont() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return normalizeUiFont(s.settings.UiFont)
}

func (s *Store) SetMonoFont(id string) error {
	id = normalizeMonoFont(id)
	s.mu.Lock()
	s.settings.MonoFont = id
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) MonoFont() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return normalizeMonoFont(s.settings.MonoFont)
}

// MaxAgentSteps returns the stored hard cap: 0 = default, negative = no cap
// (the run only warns after AgentWarnSteps).
func (s *Store) MaxAgentSteps() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.AgentMaxSteps == 0 {
		return DefaultAgentMaxSteps
	}
	return s.settings.AgentMaxSteps
}

// AgentWarnSteps returns the step count after which a long run reports a
// warning. 0 = default, negative = warnings off.
func (s *Store) AgentWarnSteps() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.settings.AgentWarnSteps == 0 {
		return DefaultAgentWarnSteps
	}
	return s.settings.AgentWarnSteps
}

func (s *Store) SetAgentWarnSteps(steps int) error {
	if steps < 0 {
		steps = -1
	}
	if steps > 5000 {
		steps = 5000
	}
	s.mu.Lock()
	s.settings.AgentWarnSteps = steps
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetAgentMaxSteps(steps int) error {
	if steps == 0 {
		steps = DefaultAgentMaxSteps
	}
	if steps < 0 {
		// -1 = unlimited: keep the marker, the runner treats it as "no cap".
		steps = -1
	}
	if steps > 5000 {
		steps = 5000
	}
	s.mu.Lock()
	s.settings.AgentMaxSteps = steps
	s.mu.Unlock()
	return s.Save()
}

// AgentStallLimit возвращает лимит тишины на шаге: 0 = значение по умолчанию,
// отрицательное = watchdog выключен.
func (s *Store) AgentStallLimit() time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()
	min := s.settings.AgentStallMin
	if min == 0 {
		min = DefaultAgentStallMin
	}
	if min < 0 {
		return 0
	}
	if min > 240 {
		min = 240
	}
	return time.Duration(min) * time.Minute
}

func (s *Store) SetAgentStallMin(min int) error {
	if min < 0 {
		min = -1 // -1 = выключено
	}
	if min > 240 {
		min = 240
	}
	s.mu.Lock()
	s.settings.AgentStallMin = min
	s.mu.Unlock()
	return s.Save()
}

// AgentRetryCount — сколько переподключений делаем после сетевого обрыва шага
// (0 = DefaultAgentRetryCount, максимум 10).
func (s *Store) AgentRetryCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := s.settings.AgentRetryCount
	if n <= 0 {
		return DefaultAgentRetryCount
	}
	if n > maxAgentRetryCount {
		return maxAgentRetryCount
	}
	return n
}

func (s *Store) SetAgentRetryCount(n int) error {
	if n < 0 {
		n = 0 // 0 = значение по умолчанию
	}
	if n > maxAgentRetryCount {
		n = maxAgentRetryCount
	}
	s.mu.Lock()
	s.settings.AgentRetryCount = n
	s.mu.Unlock()
	return s.Save()
}

// AgentRetryBudget — суммарное время ожидания серии повторов (0 = дефолт).
func (s *Store) AgentRetryBudget() time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sec := s.settings.AgentRetryBudgetSec
	if sec <= 0 {
		sec = DefaultAgentRetryBudgetSec
	}
	if sec > maxAgentRetryBudgetSec {
		sec = maxAgentRetryBudgetSec
	}
	return time.Duration(sec) * time.Second
}

func (s *Store) SetAgentRetryBudgetSec(sec int) error {
	if sec < 0 {
		sec = 0 // 0 = значение по умолчанию
	}
	if sec > maxAgentRetryBudgetSec {
		sec = maxAgentRetryBudgetSec
	}
	s.mu.Lock()
	s.settings.AgentRetryBudgetSec = sec
	s.mu.Unlock()
	return s.Save()
}

// HTTPProtocolMode — протокол для запросов к провайдерам: HTTPProtocolAuto
// (по умолчанию) или HTTPProtocolHTTP11.
func (s *Store) HTTPProtocolMode() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return NormalizeHTTPProtocol(s.settings.HTTPProtocol)
}

// HTTP2Ping — интервал h2 keepalive (PING после стольких секунд тишины).
// 0 = DefaultHTTP2PingSec, отрицательное значение = выключено.
func (s *Store) HTTP2Ping() time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sec := s.settings.HTTP2PingSec
	switch {
	case sec < 0:
		return 0
	case sec == 0:
		sec = DefaultHTTP2PingSec
	case sec < minHTTP2PingSec:
		sec = minHTTP2PingSec
	case sec > maxHTTP2PingSec:
		sec = maxHTTP2PingSec
	}
	return time.Duration(sec) * time.Second
}

// SetHTTP2Ping сохраняет интервал h2 keepalive: 0 = по умолчанию, <0 = выключить.
func (s *Store) SetHTTP2Ping(sec int) error {
	if sec > 0 {
		if sec < minHTTP2PingSec {
			sec = minHTTP2PingSec
		}
		if sec > maxHTTP2PingSec {
			sec = maxHTTP2PingSec
		}
	}
	s.mu.Lock()
	s.settings.HTTP2PingSec = sec
	s.mu.Unlock()
	return s.Save()
}

// SetHTTPProtocolMode сохраняет выбор протокола; неизвестное значение → auto.
func (s *Store) SetHTTPProtocolMode(mode string) error {
	s.mu.Lock()
	s.settings.HTTPProtocol = NormalizeHTTPProtocol(mode)
	s.mu.Unlock()
	return s.Save()
}

// NormalizeHTTPProtocol приводит значение к одному из известных режимов.
func NormalizeHTTPProtocol(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case HTTPProtocolHTTP11, "http1.1", "http/1.1", "h1", "http1":
		return HTTPProtocolHTTP11
	default:
		return HTTPProtocolAuto
	}
}

// EgressConfig возвращает настройки Remote LLM Egress (токен — отдельно).
func (s *Store) EgressConfig() (on bool, endpoint, extraHosts string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.EgressOn, strings.TrimSpace(s.settings.EgressEndpoint), strings.TrimSpace(s.settings.EgressExtraHosts)
}

// SetEgress сохраняет включение и адрес daemon'а. Пустой endpoint при on=true
// допустим: applyEgressConfig включит fail-closed (без прямого выхода с home IP).
func (s *Store) SetEgress(on bool, endpoint, extraHosts string) error {
	endpoint = strings.TrimSpace(endpoint)
	extraHosts = strings.TrimSpace(extraHosts)
	s.mu.Lock()
	s.settings.EgressOn = on
	s.settings.EgressEndpoint = endpoint
	s.settings.EgressExtraHosts = extraHosts
	s.mu.Unlock()
	return s.Save()
}

// EgressToken — Bearer для CONNECT к nc-egress (пусто — не задан).
func (s *Store) EgressToken() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if v, ok := s.keys[egressSecretID]; ok {
		return v
	}
	if err := s.ensureSecretsLocked(); err != nil {
		return ""
	}
	v, err := s.sec.Get(egressSecretID)
	if err != nil {
		return ""
	}
	s.keys[egressSecretID] = v
	return v
}

// SetEgressToken сохраняет токен туннеля (пусто — удалить).
func (s *Store) SetEgressToken(token string) error {
	token = strings.TrimSpace(token)
	s.mu.Lock()
	if err := s.ensureSecretsLocked(); err != nil {
		s.mu.Unlock()
		return err
	}
	var err error
	if token == "" {
		err = s.sec.Delete(egressSecretID)
		delete(s.keys, egressSecretID)
	} else {
		err = s.sec.Set(egressSecretID, token)
		if err == nil {
			s.keys[egressSecretID] = token
		}
	}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return nil
}

// HasEgressToken — токен задан (для UI, без раскрытия значения).
func (s *Store) HasEgressToken() bool {
	return strings.TrimSpace(s.EgressToken()) != ""
}

// AgentNarrationMode — режим пояснений агента: NarrationAuto (по умолчанию),
// NarrationAlways или NarrationNever.
func (s *Store) AgentNarrationMode() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return NormalizeNarration(s.settings.AgentNarration)
}

// SetAgentNarrationMode сохраняет режим пояснений; неизвестное значение → auto.
func (s *Store) SetAgentNarrationMode(mode string) error {
	s.mu.Lock()
	s.settings.AgentNarration = NormalizeNarration(mode)
	s.mu.Unlock()
	return s.Save()
}

// NormalizeNarration приводит значение к одному из известных режимов.
func NormalizeNarration(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case NarrationAlways, "all", "verbose", "всегда":
		return NarrationAlways
	case NarrationNever, "off", "silent", "none", "никогда":
		return NarrationNever
	default:
		return NarrationAuto
	}
}

// UpdateMirror возвращает настройки своего зеркала релизов: включено ли и адрес.
// Публичный релиз зеркала не знает — это личная настройка машины владельца.
func (s *Store) UpdateMirror() (bool, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url := strings.TrimRight(strings.TrimSpace(s.settings.UpdateMirrorURL), "/")
	return s.settings.UpdateMirrorOn && url != "", url
}

// SetUpdateMirror сохраняет настройки зеркала. Пустой адрес выключает зеркало,
// тогда обновления снова берутся только с GitHub.
func (s *Store) SetUpdateMirror(on bool, rawURL string) error {
	rawURL = strings.TrimRight(strings.TrimSpace(rawURL), "/")
	if rawURL == "" {
		on = false
	}
	s.mu.Lock()
	s.settings.UpdateMirrorOn = on
	s.settings.UpdateMirrorURL = rawURL
	s.mu.Unlock()
	return s.Save()
}

// UpdateMirrorToken возвращает токен приватного зеркала (пусто — не задан).
func (s *Store) UpdateMirrorToken() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if v, ok := s.keys[updateMirrorSecretID]; ok {
		return v
	}
	if err := s.ensureSecretsLocked(); err != nil {
		return ""
	}
	v, err := s.sec.Get(updateMirrorSecretID)
	if err != nil {
		return ""
	}
	s.keys[updateMirrorSecretID] = v
	return v
}

// SetUpdateMirrorToken сохраняет токен приватного зеркала (пусто — удалить).
func (s *Store) SetUpdateMirrorToken(token string) error {
	token = strings.TrimSpace(token)
	s.mu.Lock()
	if err := s.ensureSecretsLocked(); err != nil {
		s.mu.Unlock()
		return err
	}
	var err error
	if token == "" {
		err = s.sec.Delete(updateMirrorSecretID)
		delete(s.keys, updateMirrorSecretID)
	} else {
		err = s.sec.Set(updateMirrorSecretID, token)
		if err == nil {
			s.keys[updateMirrorSecretID] = token
		}
	}
	s.mu.Unlock()
	return err
}

// mcpOAuthSecretPrefix — ключ секрета на каждый MCP-сервер с OAuth:
// "mcp.oauth.<id>". Значение — JSON с access/refresh токенами.
const mcpOAuthSecretPrefix = "mcp.oauth."

// GitHost — один хостинг git: имя для человека («Home»), тип (gitea/github),
// адреса и владелец по умолчанию. Токен сюда не пишется — он в секретах под
// ключом "git-token-<имя>", и нужен только для создания репозитория по API;
// сами push/commit идут через обычный git на машине (SSH-ключи, credential
// helper) и токена не требуют.
type GitHost struct {
	Name         string `json:"name"`
	Kind         string `json:"kind"`              // gitea | github
	BaseURL      string `json:"baseUrl,omitempty"` // https://git.example.com
	SSHBase      string `json:"sshBase,omitempty"` // git@git.example.com:2222 или ssh://git@host:2222
	Owner        string `json:"owner,omitempty"`   // владелец/организация по умолчанию
	PushToCreate bool   `json:"pushToCreate,omitempty"`
	Default      bool   `json:"default,omitempty"` // куда выкладывать, если не сказано
}

// GitHostsList возвращает копию списка хостингов.
func (s *Store) GitHostsList() []GitHost {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]GitHost, len(s.settings.GitHosts))
	copy(out, s.settings.GitHosts)
	return out
}

// SetGitHosts сохраняет список хостингов (имена приводятся к trim).
func (s *Store) SetGitHosts(hosts []GitHost) error {
	clean := make([]GitHost, 0, len(hosts))
	for _, h := range hosts {
		h.Name = strings.TrimSpace(h.Name)
		h.Kind = strings.ToLower(strings.TrimSpace(h.Kind))
		h.BaseURL = strings.TrimRight(strings.TrimSpace(h.BaseURL), "/")
		h.SSHBase = strings.TrimSpace(h.SSHBase)
		h.Owner = strings.TrimSpace(h.Owner)
		if h.Name == "" || h.Kind == "" {
			continue
		}
		clean = append(clean, h)
	}
	s.mu.Lock()
	s.settings.GitHosts = clean
	s.mu.Unlock()
	return s.Save()
}

// GitHostByName ищет хостинг по имени (регистр не важен).
func (s *Store) GitHostByName(name string) (GitHost, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, h := range s.GitHostsList() {
		if strings.ToLower(h.Name) == name {
			return h, true
		}
	}
	return GitHost{}, false
}

// DefaultGitHost — хостинг с флагом default; если флага нет, берём первый.
func (s *Store) DefaultGitHost() (GitHost, bool) {
	hosts := s.GitHostsList()
	for _, h := range hosts {
		if h.Default {
			return h, true
		}
	}
	if len(hosts) > 0 {
		return hosts[0], true
	}
	return GitHost{}, false
}

// GitTokenFor читает токен хостинга из системного хранилища секретов.
func (s *Store) GitTokenFor(host string) string {
	key := "git-token-" + strings.ToLower(strings.TrimSpace(host))
	if key == "git-token-" {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if v, ok := s.keys[key]; ok {
		return v
	}
	if err := s.ensureSecretsLocked(); err != nil {
		return ""
	}
	v, err := s.sec.Get(key)
	if err != nil {
		return ""
	}
	s.keys[key] = v
	return v
}

// SetGitTokenFor сохраняет токен хостинга ("" — удалить).
func (s *Store) SetGitTokenFor(host, token string) error {
	name := strings.ToLower(strings.TrimSpace(host))
	if name == "" {
		return fmt.Errorf("пустое имя хостинга")
	}
	key := "git-token-" + name
	s.mu.Lock()
	if err := s.ensureSecretsLocked(); err != nil {
		s.mu.Unlock()
		return err
	}
	var serr error
	if strings.TrimSpace(token) == "" {
		serr = s.sec.Delete(key)
		delete(s.keys, key)
	} else {
		serr = s.sec.Set(key, strings.TrimSpace(token))
		if serr == nil {
			s.keys[key] = strings.TrimSpace(token)
		}
	}
	s.mu.Unlock()
	return serr
}

// MCPOAuthSecret возвращает сохранённый JSON OAuth-токенов сервера (пусто — нет).
func (s *Store) MCPOAuthSecret(serverID string) string {
	key := mcpOAuthSecretPrefix + serverID
	s.mu.Lock()
	defer s.mu.Unlock()
	if v, ok := s.keys[key]; ok {
		return v
	}
	if err := s.ensureSecretsLocked(); err != nil {
		return ""
	}
	v, err := s.sec.Get(key)
	if err != nil {
		return ""
	}
	s.keys[key] = v
	return v
}

// SetMCPOAuthSecret сохраняет JSON OAuth-токенов сервера (пусто — удалить).
func (s *Store) SetMCPOAuthSecret(serverID, value string) error {
	key := mcpOAuthSecretPrefix + serverID
	s.mu.Lock()
	if err := s.ensureSecretsLocked(); err != nil {
		s.mu.Unlock()
		return err
	}
	var err error
	if value == "" {
		err = s.sec.Delete(key)
		delete(s.keys, key)
	} else {
		err = s.sec.Set(key, value)
		if err == nil {
			s.keys[key] = value
		}
	}
	s.mu.Unlock()
	return err
}

func (s *Store) SetWindowGeometry(width, height, x, y int, maximised bool) error {
	s.mu.Lock()
	// While maximised, keep the last normal size/position for restore after restart.
	if !maximised {
		if width > 0 {
			s.settings.WindowWidth = width
		}
		if height > 0 {
			s.settings.WindowHeight = height
		}
		s.settings.WindowX = x
		s.settings.WindowY = y
		s.settings.WindowPosSet = true
	}
	s.settings.WindowMaximised = maximised
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetLayoutSizes(projectsW, treeW, settingsW, terminalH, chatMaxW int) error {
	s.mu.Lock()
	if projectsW > 0 {
		s.settings.LayoutProjectsW = projectsW
	}
	if treeW > 0 {
		s.settings.LayoutTreeW = treeW
	}
	if settingsW > 0 {
		s.settings.LayoutSettingsW = settingsW
	}
	if terminalH > 0 {
		s.settings.LayoutTerminalH = terminalH
	}
	// 0 means “fill chat pane”; always persist the value from the UI snapshot.
	if chatMaxW >= 0 {
		s.settings.LayoutChatMaxW = chatMaxW
	}
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetComposerH(h int) error {
	if h < 110 {
		h = 110
	}
	if h > 480 {
		h = 480
	}
	s.mu.Lock()
	s.settings.LayoutComposerH = h
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) LastProject() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.LastProject
}

// SetRunState records the last seen version and whether this run is ending
// gracefully, so the next launch can tell an update from a crash/kill.
func (s *Store) SetRunState(version string, clean bool) error {
	s.mu.Lock()
	s.settings.LastRunVersion = version
	s.settings.CleanExit = clean
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) SetLastProject(path string) error {
	if path == "" {
		return nil
	}
	s.mu.Lock()
	s.settings.LastProject = path
	s.mu.Unlock()
	return s.Save()
}

// LastProjectParent returns the folder the user last created a project in.
func (s *Store) LastProjectParent() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings.LastProjectParent
}

// SetLastProjectParent remembers the folder used by "Create project", so the
// next project starts in the same place.
func (s *Store) SetLastProjectParent(path string) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	s.mu.Lock()
	s.settings.LastProjectParent = path
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) AddRecentProject(path string) error {
	s.mu.Lock()
	out := []string{path}
	for _, p := range s.settings.RecentProjects {
		if p != path {
			out = append(out, p)
		}
	}
	if len(out) > 20 {
		out = out[:20]
	}
	s.settings.RecentProjects = out
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) RemoveRecentProject(path string) error {
	s.mu.Lock()
	out := make([]string, 0, len(s.settings.RecentProjects))
	for _, p := range s.settings.RecentProjects {
		if p != path {
			out = append(out, p)
		}
	}
	s.settings.RecentProjects = out
	s.mu.Unlock()
	return s.Save()
}

// IsProjectLocked reports whether the workspace at path is on lock: the chat
// cannot send messages there and the agent will not run.
func (s *Store) IsProjectLocked(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.settings.LockedProjects {
		if sameLockPath(p, path) {
			return true
		}
	}
	return false
}

// SetProjectLocked puts a workspace on lock (or takes it off) and persists it.
func (s *Store) SetProjectLocked(path string, locked bool) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	s.mu.Lock()
	out := make([]string, 0, len(s.settings.LockedProjects)+1)
	for _, p := range s.settings.LockedProjects {
		if !sameLockPath(p, path) {
			out = append(out, p)
		}
	}
	if locked {
		out = append(out, filepath.Clean(path))
	}
	s.settings.LockedProjects = out
	s.mu.Unlock()
	return s.Save()
}

// sameLockPath compares workspace paths, case-insensitively on Windows.
func sameLockPath(a, b string) bool {
	ca, cb := filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(ca, cb)
	}
	return ca == cb
}

// GetProjectRoots returns the extra folders persisted for a workspace anchor.
func (s *Store) GetProjectRoots(path string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]string{}, s.settings.ProjectRoots[path]...)
}

// SetProjectRoots persists the extra folders merged into a workspace.
func (s *Store) SetProjectRoots(path string, roots []string) error {
	s.mu.Lock()
	if s.settings.ProjectRoots == nil {
		s.settings.ProjectRoots = map[string][]string{}
	}
	if len(roots) == 0 {
		delete(s.settings.ProjectRoots, path)
	} else {
		s.settings.ProjectRoots[path] = append([]string{}, roots...)
	}
	s.mu.Unlock()
	return s.Save()
}

// WorkspaceDef описывает рабочее пространство: имя и список реальных папок.
type WorkspaceDef struct {
	Key   string   `json:"key"` // путь служебной папки (идентификатор чатов)
	Name  string   `json:"name"`
	Roots []string `json:"roots"`
}

// GetWorkspace возвращает определение рабочего пространства по ключу.
func (s *Store) GetWorkspace(key string) (WorkspaceDef, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, w := range s.settings.Workspaces {
		if sameLockPath(w.Key, key) {
			w.Roots = append([]string{}, w.Roots...)
			return w, true
		}
	}
	return WorkspaceDef{}, false
}

// SaveWorkspace добавляет или обновляет рабочее пространство и сохраняет настройки.
func (s *Store) SaveWorkspace(def WorkspaceDef) error {
	if strings.TrimSpace(def.Key) == "" {
		return fmt.Errorf("workspace key is empty")
	}
	def.Roots = append([]string{}, def.Roots...)
	s.mu.Lock()
	replaced := false
	for i, w := range s.settings.Workspaces {
		if sameLockPath(w.Key, def.Key) {
			s.settings.Workspaces[i] = def
			replaced = true
			break
		}
	}
	if !replaced {
		s.settings.Workspaces = append(s.settings.Workspaces, def)
	}
	s.mu.Unlock()
	return s.Save()
}

// RemoveWorkspace удаляет рабочее пространство из настроек (папки на диске не трогает).
func (s *Store) RemoveWorkspace(key string) error {
	s.mu.Lock()
	out := make([]WorkspaceDef, 0, len(s.settings.Workspaces))
	for _, w := range s.settings.Workspaces {
		if !sameLockPath(w.Key, key) {
			out = append(out, w)
		}
	}
	s.settings.Workspaces = out
	s.mu.Unlock()
	return s.Save()
}

// AddUsage accumulates all-time spend for the given provider and the legacy combined total.
func (s *Store) AddUsage(provider string, costUSD float64, inputTokens, outputTokens, cacheHit, cacheMiss int) error {
	s.mu.Lock()
	s.settings.TotalCostUSD += costUSD
	s.settings.TotalInputTokens += inputTokens
	s.settings.TotalOutputTokens += outputTokens
	s.settings.TotalCacheHitTokens += cacheHit
	s.settings.TotalCacheMissTokens += cacheMiss
	switch {
	case normalizeProvider(provider) == ProviderZAI:
		s.settings.ZaiCostUSD += costUSD
		s.settings.ZaiInputTokens += inputTokens
		s.settings.ZaiOutputTokens += outputTokens
		s.settings.ZaiCacheHitTokens += cacheHit
		s.settings.ZaiCacheMissTokens += cacheMiss
	case normalizeProvider(provider) == ProviderOpenRouter:
		s.settings.OpenRouterCostUSD += costUSD
		s.settings.OpenRouterInputTokens += inputTokens
		s.settings.OpenRouterOutputTokens += outputTokens
		s.settings.OpenRouterCacheHitTokens += cacheHit
		s.settings.OpenRouterCacheMissTokens += cacheMiss
	case normalizeProvider(provider) == ProviderQwen:
		s.settings.QwenCostUSD += costUSD
		s.settings.QwenInputTokens += inputTokens
		s.settings.QwenOutputTokens += outputTokens
		s.settings.QwenCacheHitTokens += cacheHit
		s.settings.QwenCacheMissTokens += cacheMiss
	case normalizeProvider(provider) == ProviderKimi:
		s.settings.KimiCostUSD += costUSD
		s.settings.KimiInputTokens += inputTokens
		s.settings.KimiOutputTokens += outputTokens
		s.settings.KimiCacheHitTokens += cacheHit
		s.settings.KimiCacheMissTokens += cacheMiss
	case normalizeProvider(provider) == ProviderYandex:
		s.settings.YandexCostUSD += costUSD
		s.settings.YandexInputTokens += inputTokens
		s.settings.YandexOutputTokens += outputTokens
		s.settings.YandexCacheHitTokens += cacheHit
		s.settings.YandexCacheMissTokens += cacheMiss
	case IsLocalProvider(provider):
		s.settings.LocalCostUSD += costUSD
		s.settings.LocalInputTokens += inputTokens
		s.settings.LocalOutputTokens += outputTokens
		s.settings.LocalCacheHitTokens += cacheHit
		s.settings.LocalCacheMissTokens += cacheMiss
	default:
		s.settings.DeepSeekCostUSD += costUSD
		s.settings.DeepSeekInputTokens += inputTokens
		s.settings.DeepSeekOutputTokens += outputTokens
		s.settings.DeepSeekCacheHitTokens += cacheHit
		s.settings.DeepSeekCacheMissTokens += cacheMiss
	}
	s.mu.Unlock()
	return s.Save()
}

// ProviderUsage returns persisted totals for one provider.
func (s *Store) ProviderUsage(provider string) (cost float64, in, out, cacheHit, cacheMiss int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	switch {
	case normalizeProvider(provider) == ProviderZAI:
		return s.settings.ZaiCostUSD, s.settings.ZaiInputTokens, s.settings.ZaiOutputTokens,
			s.settings.ZaiCacheHitTokens, s.settings.ZaiCacheMissTokens
	case normalizeProvider(provider) == ProviderOpenRouter:
		return s.settings.OpenRouterCostUSD, s.settings.OpenRouterInputTokens, s.settings.OpenRouterOutputTokens,
			s.settings.OpenRouterCacheHitTokens, s.settings.OpenRouterCacheMissTokens
	case normalizeProvider(provider) == ProviderQwen:
		return s.settings.QwenCostUSD, s.settings.QwenInputTokens, s.settings.QwenOutputTokens,
			s.settings.QwenCacheHitTokens, s.settings.QwenCacheMissTokens
	case normalizeProvider(provider) == ProviderKimi:
		return s.settings.KimiCostUSD, s.settings.KimiInputTokens, s.settings.KimiOutputTokens,
			s.settings.KimiCacheHitTokens, s.settings.KimiCacheMissTokens
	case normalizeProvider(provider) == ProviderYandex:
		return s.settings.YandexCostUSD, s.settings.YandexInputTokens, s.settings.YandexOutputTokens,
			s.settings.YandexCacheHitTokens, s.settings.YandexCacheMissTokens
	case IsLocalProvider(provider):
		return s.settings.LocalCostUSD, s.settings.LocalInputTokens, s.settings.LocalOutputTokens,
			s.settings.LocalCacheHitTokens, s.settings.LocalCacheMissTokens
	default:
		return s.settings.DeepSeekCostUSD, s.settings.DeepSeekInputTokens, s.settings.DeepSeekOutputTokens,
			s.settings.DeepSeekCacheHitTokens, s.settings.DeepSeekCacheMissTokens
	}
}
