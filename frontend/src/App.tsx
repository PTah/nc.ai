// Edited by nc.ai 0.8.3.3 on macbook 2026-10-11 19:43:36
// Edited by nc.ai 0.8.3.3 on new-admin-pc 2026-10-12 17:40:55
// Edited by nc.ai 0.8.5.2 on macbook 2026-10-12 20:41:23
// Edited by nc.ai 0.8.5.4 on new-admin-pc 2026-10-13 10:22:44
// Edited by nc.ai 0.8.5.5 on macbook 2026-10-13 21:20:40
// Edited by nc.ai 0.8.6.2 on new-admin-pc 2026-10-14 11:08:06
// Edited by nc.ai 0.8.6.3 on Papasha 2026-10-16 14:11:12
// Edited by nc.ai 0.8.7.7 on macbook 2026-10-16 22:21:22
// Edited by nc.ai 0.8.7.7 on Papasha 2026-10-16 22:57:44
// Edited by nc.ai 0.8.8.0 on macbook 2026-10-18 19:13:02
// Edited by nc.ai 0.8.8.0 on new-admin-pc 2026-10-19 08:01:50
// Edited by nc.ai 0.8.9.2 on macbook 2026-10-19 20:43:46
// Edited by nc.ai 0.8.9.6 on Papasha 2026-10-24 16:55:21
// Edited by nc.ai 0.8.9.7 on new-admin-pc 2026-10-28 09:22:39
// Edited by nc.ai 0.8.9.7 on macbook 2026-10-29 21:54:33
// Edited by nc.ai 0.9.4 on new-admin-pc 2026-10-30 08:59:19
// Edited by nc.ai 1.0.0 on Papasha 2026-10-31 10:38:49
// Edited by nc.ai 1.0.1 on macbook 2026-10-31 22:48:36
// Edited by nc.ai 1.0.3 on Papasha 2026-11-01 12:09:40
// Edited by nc.ai 1.0.6 on new-admin-pc 2026-11-02 10:32:15
// Edited by nc.ai 1.1.3 on macbook 2026-11-08 18:53:16
// Edited by nc.ai 1.1.15 on new-admin-pc 2026-11-11 10:49:01
// Edited by nc.ai 1.1.15 on macbook 2026-11-11 21:30:10
// Edited by nc.ai 1.1.17 on new-admin-pc 2026-11-12 09:49:52
// Edited by nc.ai 1.2.5 on macbook 2026-11-12 20:30:12
// Edited by nc.ai 1.2.9 on Papasha 2026-11-13 21:45:22
// Edited by nc.ai 1.2.14 on macbook 2026-11-15 00:24:27
// Edited by nc.ai 1.2.15 on Papasha 2026-11-21 11:15:34
// Edited by nc.ai 1.2.17 on macbook 2026-11-28 08:52:17
// Edited by nc.ai 1.3.4 on Papasha 2026-12-20 13:55:51
import {FormEvent, MouseEvent as ReactMouseEvent, ReactNode, useCallback, useEffect, useMemo, useRef, useState} from 'react'
import {Terminal} from '@xterm/xterm'
import {FitAddon} from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'
import './App.css'
import { DiffBlock, looksLikeDiff } from './DiffView'
import {
  AppInfo,
  ArchiveChatSession,
  AckWelcome,
  ChatOnce,
  ClearAllProviderKeys,
  ClearChat,
  ClearDeepSeekKey,
  ClearLocalKey,
  ClearOpenRouterKey,
  ClearZaiKey,
  CloseProject,
  CreateProject,
  DefaultProjectParentDir,
  DeleteChatSession,
  CancelClone,
  CloneRepo,
  CloneTargetPath,
  AddProjectRoots,
  CreateWorkspace,
  UpdateWorkspace,
  PickProjectRootDir,
  PathIsDir,
  ClearTodos,
  RemoveTodos,
  SetSessionModel,
  SetSessionProvider,
  CursorRulesStatus,
  DetectDefaultShell,
  GetDeepSeekBalance,
  GetDeepSeekPeakInfo,
  GetSettings,
  GetUsageStats,
  GetWelcome,
  ListArchivedChats,
  LoadArchivedChat,
  ListChatSessions,
  ListDir,
  ListModelPrices,
  NewChatSession,
  OpenProject,
  PickProjectDir,
  PickProjectParentDir,
  ReadCursorRule,
  ReadFile,
  ReloadCursorRules,
  RenameChatSession,
  RequestExit,
  RunAgentInSession,
  RunShell,
  SaveDeepSeekKey,
  SaveDeepSeekModel,
  SaveLocalBaseURL,
  SaveLocalKey,
  SaveLocalModel,
  SaveZaiKey,
  SaveZaiModel,
  SaveZaiEndpoint,
  SaveOpenRouterKey,
  SaveOpenRouterModel,
  ListZaiModels,
  PreferZaiModel,
  ListDeepSeekModels,
  PreferDeepSeekModel,
  GetZaiBalance,
  ListLocalModels,
  PreferLocalModel,
  ProbeLocalHealth,
  UpsertLocalEndpoint,
  RemoveLocalEndpoint,
  DuplicateLocalEndpoint,
  ListOpenRouterModels,
  PreferOpenRouterModel,
  GetOpenRouterBalance,
  SaveQwenKey,
  ClearQwenKey,
  SaveQwenModel,
  SaveQwenEndpoint,
  ListQwenModels,
  PreferQwenModel,
  SaveKimiKey,
  ClearKimiKey,
  SaveKimiModel,
  ListKimiModels,
  PreferKimiModel,
  GetKimiBalance,
  SaveYandexKey,
  ClearYandexKey,
  SaveYandexModel,
  SaveYandexFolderID,
  ListYandexModels,
  PreferYandexModel,
  CheckUpdate,
  InstallUpdate,
  LocalBuildHash,
  ProjectHasChats,
  SaveActiveProvider,
  SaveAutoModels,
  SaveFallbackProvider,
  SaveFallbackModel,
  SaveLocalLite,
  SaveLocalSkipRules,
  SaveToolConfirm,
  SavePlanMode,
  SaveNewsAI,
  SaveSubagentsEnabled,
  SaveSubagentsMaxSteps,
  SaveSubagentsAllowWrite,
  SaveSubagentsMaxPerRun,
  SaveSubagentsParallel,
  RestoreItemsFromHistory,
  LogUIError,
  SaveMCPServers,
  GitHosts,
  SaveGitHosts,
  SaveGitTokenFor,
  StartMCPLogin,
  MCPLogoutOAuth,
  MCPStatuses,
  MCPPresets,
  ApplyMCPPreset,
  StartMCPServer,
  StopMCPServer,
  SetIDEContext,
  ResolveUserAsk,
  ResolveToolApproval,
  AllowToolForSession,
  SaveAgentMaxSteps,
  SaveMaxCostUSD,
  SaveAgentRetryBudgetSec,
  SaveAgentRetryCount,
  SaveAgentWarnSteps,
  SaveAgentStallMin,
  SaveAgentNarration,
  SaveWebToolsProvider,
  ComposerDrafts,
  SaveComposerDraft,
  SaveComposerHeight,
  SaveHTTP2PingSec,
  SaveHTTPProtocol,
  SaveEgress,
  ProbeEgress,
  ResetNetworkStats,
  SaveShowTerminal,
  GetEndSound,
  GetAskSound,
  SaveEndSound,
  GetProviderNews,
  MarkProviderNewsRead,
  MarkProviderNewsItemSeen,
  AnalyzeProviderNewsItem,
  SaveShowFiles,
  SaveShowSettings,
  SaveLayoutSizes,
  SaveShell,
  SaveTheme,
  SaveUiFont,
  SaveUpdateMirror,
  SaveMonoFont,
  SaveChat,
  SaveChatSession,
  LoadChatTranscript,
  StartTerminal,
  StartupNotice,
  SteerRun,
  StopAgentSession,
  ActiveRuns,
  StopTerminal,
  SuggestChatTitle,
  SwitchChatSession,
  TerminalResize,
  TerminalWrite,
  WriteCursorRule,
  WriteFile,
  ListProjects,
  SetProjectLocked,
} from '../wailsjs/go/main/App'
import {EventsOn, EventsOff, ClipboardSetText, BrowserOpenURL, OnFileDrop, OnFileDropOff} from '../wailsjs/runtime/runtime'
import BrandMark from './BrandMark'
import Markdown from './Markdown'
import ProjectIcon from './ProjectIcon'
import LockIcon from './LockIcon'
import {applyChatFindMarks, clearChatFindMarks, focusChatFindHit, type ChatFindHit} from './chatFind'
import {fmtDate, fmtDateTime} from './datetime'

type Project = { name: string; path: string; opened?: string; iconUrl?: string; roots?: string[]; locked?: boolean; workspace?: boolean }

/** Папка, в которой живёт код проекта (терминал, `cd`): у workspace путь — служебный, код в первой папке. */
function projectCodeDir(p: {path: string; roots?: string[]; workspace?: boolean}): string {
  return p.workspace && p.roots && p.roots.length > 0 ? p.roots[0] : p.path
}

/** Последняя часть пути для подписей папок workspace. */
function folderBaseName(p: string): string {
  const parts = p.replace(/[\\/]+$/, '').split(/[\\/]/)
  return parts[parts.length - 1] || p
}
type FileEntry = { name: string; path: string; isDir: boolean }
type ChatItem =
  | { kind: 'user' | 'assistant' | 'system'; content: string; attachments?: ChatAttPreview[]; at?: number }
  | { kind: 'reasoning'; content: string; seconds?: number }
  | { kind: 'progress'; content: string }
  | { kind: 'tool'; name: string; args: string; result?: string; phase: 'running' | 'done'; ok?: boolean; interrupted?: boolean }
  | {
      kind: 'subagent'
      callId: string
      description: string
      phase: 'running' | 'done'
      steps: number
      currentTool?: string
      summary?: string
      files?: string[]
      tokens?: number
      ok?: boolean
    }
  | { kind: 'file'; path: string; content: string }

/** One entry of the provider news digest. */
type ProviderNewsItem = {
  id: string
  provider: string
  title: string
  date?: string
  url: string
  /** ИИ-вывод: что запись значит и как использовать (опция NewsAI). */
  analysis?: string
  /** Запись пришла в последнем обновлении дайджеста. */
  new?: boolean
  /** ИИ-анализ этой записи уже открывали — подсветку больше не показываем. */
  seen?: boolean
}

/** Snapshot returned by App.GetProviderNews. */
type ProviderNewsPayload = {
  items: ProviderNewsItem[]
  updatedAt?: string
  newCount: number
  stale: boolean
  errors?: { provider: string; message: string }[]
  /** Что произошло с ИИ-анализом: «готово N» или причина, почему нет. */
  analysisNotice?: string
}



/** Snapshot of a running agent turn (agent:event "progress"). */
type RunProgressInfo = {
  phase: string
  text: string
  elapsed: string
  seconds: number
  step: number
  total: number
  tools: number
  done: string
  current: string
  action: string
  task: string
}

/** One "expand/collapse every block" click. n makes repeated clicks visible. */
type ExpandSignal = { open: boolean; n: number }

type ChatAttPreview = {
  name: string
  mime?: string
  isImage: boolean
  dataUrl?: string
}

type PendingAtt = ChatAttPreview & {
  id: string
  text?: string
}

type ChatSessionMeta = {
  id: string
  title: string
  model?: string
  providerId?: string
}

// RuleStatus — как правило попадёт в промпт (см. internal/rules.Status).
type RuleStatus = {
  name: string
  source: string
  path: string
  description?: string
  globs?: string
  alwaysApply?: boolean
  state: 'always' | 'turn' | 'catalog' | 'skipped' | string
  reason: string
}

type ArchiveChat = {
  id: string
  fileName: string
  projectName: string
  title: string
  archivedAt: string
  messageCount: number
  items: ChatItem[]
}

type TodoItem = {id: string; content: string; status: string; blockedBy?: string}

type EditorState = {path: string; content: string; orig: string}

type QueuedMsg = {
  id: string
  text: string
  atts: PendingAtt[]
}

type RunStartResult = 'started' | 'busy' | 'invalid' | 'error'

function formatArchiveAt(raw: unknown): string {
  if (!raw) return ''
  return fmtDateTime(raw)
}

function mapArchivedFromGo(raw: unknown, withItems = false): ArchiveChat | null {
  if (!raw || typeof raw !== 'object') return null
  const r = raw as Record<string, unknown>
  const id = String(r.id || r.fileName || '')
  if (!id) return null
  let items: ChatItem[] = []
  if (withItems) {
    const itemsJson = String(r.itemsJson || '[]')
    try {
      const parsed = JSON.parse(itemsJson || '[]')
      if (Array.isArray(parsed)) items = parsed as ChatItem[]
    } catch {
      items = []
    }
  }
  const messageCount = Number(r.messageCount) || items.length
  return {
    id,
    fileName: String(r.fileName || ''),
    projectName: String(r.projectName || '(unknown)'),
    title: String(r.title || 'Chat'),
    archivedAt: formatArchiveAt(r.archivedAt),
    messageCount,
    items,
  }
}

type AgentEvent = {
  type: string
  content?: string
  name?: string
  ok?: boolean
  sessionId?: string
  callId?: string
  runId?: string
  parentCallId?: string
  /** Почему вызов требует подтверждения (например, команда заходит в другой проект). */
  reason?: string
  /** Проект, которому принадлежит прогон: по нему UI переключается на нужный чат. */
  project?: string
  /** Длина итогового текста ответа по данным бэкенда (символов). */
  answerLen?: number
}

type UsageSnapshot = {
  provider: string
  costUsd: number
  inputTokens: number
  outputTokens: number
  cacheHitTokens: number
  cacheMissTokens: number
  chatCostUsd: number
  chatInputTokens: number
  chatOutputTokens: number
  chatCacheHitTokens: number
  chatCacheMissTokens: number
  balanceOk: boolean
  balanceUsd: number
  balanceDetail: string
  balanceToppedUp: number
  balanceGranted: number
  balances: BalanceWallet[]
}

/** Кошелёк провайдера: DeepSeek отдаёт долларовый и юаневый счёт одновременно. */
type BalanceWallet = {
  currency: string
  available: number
  granted: number
  toppedUp: number
}

type RuleInfo = {
  source: string
  path: string
  name: string
  description: string
  alwaysApply: boolean
  globs: string
  content: string
}

type RulesBundle = {
  globalDir: string
  projectDir: string
  global: RuleInfo[]
  project: RuleInfo[]
}

const emptyUsage: UsageSnapshot = {
  provider: 'deepseek',
  costUsd: 0,
  inputTokens: 0,
  outputTokens: 0,
  cacheHitTokens: 0,
  cacheMissTokens: 0,
  chatCostUsd: 0,
  chatInputTokens: 0,
  chatOutputTokens: 0,
  chatCacheHitTokens: 0,
  chatCacheMissTokens: 0,
  balanceOk: false,
  balanceUsd: 0,
  balanceDetail: '',
  balanceToppedUp: 0,
  balanceGranted: 0,
  balances: [],
}

type ProviderId = string

type LocalEndpointRow = {
  id: string
  name: string
  baseUrl: string
  model: string
  protocol?: string
  reasoningEffort?: string
  numCtx: number
  keySet: boolean
}

const LOCAL_BASE_DEFAULT = 'http://127.0.0.1:11434/v1'

// ANTHROPIC_BASE_DEFAULT — адрес по умолчанию для профиля с протоколом Anthropic.
const ANTHROPIC_BASE_DEFAULT = 'https://api.anthropic.com'

// LOCAL_PROTOCOLS — форматы общения с эндпоинтом (поле protocol в профиле).
const LOCAL_PROTOCOLS: {id: string; label: string}[] = [
  {id: '', label: 'OpenAI-совместимый (Chat Completions)'},
  {id: 'anthropic', label: 'Anthropic Messages (Claude)'},
]

// REASONING_EFFORTS — отправлять ли reasoning_effort (по умолчанию нет).
const REASONING_EFFORTS: {id: string; label: string}[] = [
  {id: '', label: 'не отправлять'},
  {id: 'low', label: 'low'},
  {id: 'medium', label: 'medium'},
  {id: 'high', label: 'high'},
]

const LOCAL_PRESETS: {id: string; label: string; url: string}[] = [
  {id: 'ollama', label: 'Ollama', url: 'http://127.0.0.1:11434/v1'},
  {id: 'lmstudio', label: 'LM Studio', url: 'http://127.0.0.1:1234/v1'},
  {id: 'lemonade', label: 'Lemonade (AMD)', url: 'http://127.0.0.1:8000/api/v1'},
  {id: 'custom', label: 'Custom', url: ''},
]

// Settings category quick-nav: maps a category id to the (possibly multiple)
// section-label texts that belong to it. Only the active provider's section
// is rendered, so "models" jumps to whichever is visible. Kept in sync with
// the nc-section-label headers inside the settings aside.
const SETTINGS_CATS: Record<string, string[]> = {
  provider: ['Provider'],
  models: ['DeepSeek', 'OpenRouter', 'Qwen (DashScope)', 'Yandex AI Studio', 'Custom servers', 'Z.ai'],
  agent: ['Agent', 'MCP'],
  network: ['Network'],
  interface: ['Interface'],
  updates: ['Обновления'],
  system: ['Shell', 'Git & SSH', 'Cursor Rules', 'Новости провайдеров'],
  news: ['Новости провайдеров'],
}

const DEEPSEEK_MODELS = [
  'deepseek-flash',
] as const

const ZAI_MODELS_FALLBACK = [
  'glm-4.7-flash',
  'glm-4.5-flash',
  'glm-5.3',
  'glm-5.3-flash',
  'glm-5.2',
  'glm-5.1',
  'glm-5',
  'glm-4.7',
  'glm-4.6',
  'glm-4.5',
] as const

const OPENROUTER_MODELS_FALLBACK = [
  'qwen/qwen3-coder-flash',
  'qwen/qwen3-coder-flash:floor',
  'qwen/qwen3-coder-next',
  'qwen/qwen3-coder-next:floor',
  'qwen/qwen3-coder',
  'qwen/qwen3-coder:floor',
  'qwen/qwen3-coder-30b-a3b-instruct',
  'qwen/qwen3-coder-30b-a3b-instruct:floor',
  'qwen/qwen3-vl-8b-instruct',
] as const

const QWEN_MODELS_FALLBACK = [
  'qwen-plus',
  'qwen-turbo',
  'qwen-max',
  'qwen3-coder-plus',
  'qwen3-coder-flash',
  'qwen-vl-max',
  'qwen-vl-plus',
]

const KIMI_MODELS_FALLBACK = [
  'kimi-k3.1-pro',
  'kimi-k3.1-pro-highspeed',
  'kimi-k3',
  'kimi-k2.7-code',
  'kimi-k2.7-code-highspeed',
  'kimi-k2.6',
] as const

const YANDEX_MODELS_FALLBACK = [
  'yandexgpt-lite',
  'yandexgpt',
  'qwen3-235b-a22b-fp8',
  'gpt-oss-120b',
] as const

type ZaiEndpointId = 'coding' | 'paas'

function isLocalProvider(id: string): boolean {
  return id === 'local' || id.startsWith('local:')
}

function providerLabelOf(id: ProviderId): string {
  if (id === 'zai') return 'Z.ai'
  if (id === 'openrouter') return 'OpenRouter'
  if (id === 'qwen') return 'Qwen'
  if (id === 'kimi') return 'Kimi'
  if (id === 'yandex') return 'Yandex'
  if (isLocalProvider(id)) return 'Custom'
  return 'DeepSeek'
}

function parseProvider(v: unknown): ProviderId {
  const s = String(v ?? '').trim()
  if (s === 'zai' || s === 'openrouter' || s === 'qwen' || s === 'kimi' || s === 'yandex') return s
  if (isLocalProvider(s)) return s === 'local' ? 'local:default' : s
  return 'deepseek'
}

/** Дата и время в ленте: «20.09.2026 14:15:12» (локальное время). */
function fmtAnswerTime(ms?: number): string {
  if (!ms || !Number.isFinite(ms)) return ''
  return fmtDateTime(ms)
}

/**
 * Раскрытие блока в ленте: авто-скролл реагирует только на новые сообщения, а
 * раскрытый <details> раньше «уезжал» ниже видимой части ответа. После
 * открытия подтягиваем блок в видимую область — целиком, если он помещается,
 * иначе показываем его начало.
 */
function revealOpenBlock(e: {currentTarget: HTMLDetailsElement}) {
  const el = e.currentTarget
  if (!el.open) return
  requestAnimationFrame(() => {
    const scroller = el.closest('.nc-thread')
    if (!(scroller instanceof HTMLElement)) return
    const sRect = scroller.getBoundingClientRect()
    const eRect = el.getBoundingClientRect()
    const below = eRect.bottom - sRect.bottom
    if (below <= 0) return // блок и так виден целиком
    const fits = eRect.height + 16 <= sRect.height
    const above = sRect.top - eRect.top
    scroller.scrollTop += fits ? below : -above
  })
}

/** Размер в человекочитаемом виде (для баннера обновления). */
function fmtBytes(n?: number): string {
  if (!n || n <= 0) return ''
  const units = ['Б', 'КБ', 'МБ', 'ГБ']
  let v = n
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v < 10 && i > 0 ? v.toFixed(1) : Math.round(v)} ${units[i]}`
}

/** Человеческий текст о причине (пере)запуска: и для баннера, и для строки в ленте. */
function startupNoticeText(n: Record<string, any>): string {
  if (!n || typeof n.reason !== 'string') return ''
  if (n.reason === 'deploy') {
    return n.fromVersion
      ? `Приложение перезапущено деплоем (обновление ${String(n.fromVersion)} → ${String(n.toVersion || '')}).`
      : `Приложение перезапущено деплоем (версия ${String(n.toVersion || '')}).`
  }
  if (n.reason === 'update') {
    return `Приложение перезапущено после обновления ${String(n.fromVersion || '?')} → ${String(n.toVersion || '')}.`
  }
  return 'Приложение было перезапущено: предыдущий сеанс завершился аварийно (принудительная остановка или сбой).'
}

function localPresetId(url: string): string {
  const u = url.trim().replace(/\/+$/, '')
  for (const p of LOCAL_PRESETS) {
    if (p.id !== 'custom' && p.url.replace(/\/+$/, '') === u) return p.id
  }
  return 'custom'
}

// stripUrlContext removes the "context" query parameter from every http(s) link
// in a chunk of text. Share links pasted into the chat often carry it; it is not
// needed to open the page, so the input stays short before it reaches the agent.
function stripUrlContext(text: string): string {
  return text.replace(/https?:\/\/[^\s<>"'`]+/gi, (raw) => {
    try {
      const u = new URL(raw)
      if (!u.searchParams.has('context')) return raw
      u.searchParams.delete('context')
      return u.toString()
    } catch {
      return raw
    }
  })
}

function modelOptions(list: readonly string[], current: string): string[] {
  if (!current || list.includes(current)) return [...list]
  return [current, ...list]
}

/** Unwrap Wails/Error prefixes for chat system lines. */
function formatConnectError(e: unknown): string {
  let msg = String(e ?? 'unknown error')
  msg = msg.replace(/^Error:\s*/i, '').trim()
  if (/перегружена/i.test(msg) || /1305/.test(msg) || /temporarily overloaded/i.test(msg)) {
    return 'Модель перегружена, попробуйте позднее…'
  }
  if (/лимит запросов/i.test(msg) || /1302/.test(msg) || /rate limit/i.test(msg)) {
    return 'Превышен лимит запросов, попробуйте позднее…'
  }
  return msg.startsWith('Connect failed') ? msg : `Connect failed: ${msg}`
}

/**
 * Stage cards and the live status line are opt-in: they show up only when the
 * request asks for interim results (see PROGRESS_ASK_RE) or after the agent has
 * been silent for SILENT_PROGRESS_MS.
 */
const SILENT_PROGRESS_MS = 120000

// Requests that explicitly want stage-by-stage reporting.
const PROGRESS_ASK_RE = new RegExp([
  'промежуточн',
  'по\\s+этапам',
  'этапами',
  'показывай\\s+(?:мне\\s+)?(?:этап|прогресс|статус|что\\s+делаешь)',
  'что\\s+(?:делаешь|делаете|продвигается)',
  'о\\s+ходе\\s+работ',
  'отчёт\\s+о\\s+работе',
  'interim\\s+results?',
  'progress\\s+updates?',
  'status\\s+updates?',
  'step\\s+by\\s+step',
].join('|'), 'i')

function wantsInterimProgress(text: string): boolean {
  return PROGRESS_ASK_RE.test(text || '')
}

function asList<T>(v: T[] | null | undefined): T[] {
  return Array.isArray(v) ? v : []
}

/**
 * Settings → Refresh models must never look like a silent success: every
 * provider catalog comes back with a source, and this turns it into one line.
 * fallback=false for Custom — a LAN server has no built-in model list to fall
 * back to, so the note must not promise one.
 */
function catalogNote(providerId: string, source: string, err: string, count: number, fallback: boolean): string {
  const label = providerLabelOf(providerId)
  if (source === 'no-key') return `Ключ ${label} не задан — показан встроенный список моделей.`
  if (source === 'error') {
    return `Не удалось получить список моделей: ${err || 'нет ответа от API'}.${fallback ? ' Показан встроенный список.' : ''}`
  }
  if (count === 0) return `${label}: API вернул пустой список моделей.`
  return `Список из API — моделей: ${count}.`
}

/** Сколько id моделей выводить в чат — хвост сворачивается в «… ещё N». */
const MODEL_NOTICE_MAX = 40

/**
 * Чатовая копия результата «Refresh models»: в отличие от строки под кнопкой,
 * несёт и сами id, чтобы было видно, что список реально перечитался.
 */
function catalogChatNotice(providerId: string, note: string, ids: string[]): string {
  const head = `Модели ${providerLabelOf(providerId)}: ${note}`
  if (ids.length === 0) return head
  const shown = ids.slice(0, MODEL_NOTICE_MAX)
  const rest = ids.length - shown.length
  return `${head}\n${shown.join(', ')}${rest > 0 ? ` … ещё ${rest}` : ''}`
}

/** Catalog answers are keyed by provider; every local endpoint shares one key. */
function catalogNoteKey(providerId: string): string {
  return isLocalProvider(providerId) ? 'local' : providerId
}

/** One provider /models answer: ids for logic, labels for the UI, source + error. */
type ProviderCatalog = {
  ids: string[]
  labels: Record<string, string>
  categories: Record<string, string>
  tools: Record<string, boolean>
  groups: CatalogGroup[]
  source: string
  error: string
}

/** CatalogGroup is one category bucket from the provider (OpenRouter). */
type CatalogGroup = {
  category: string
  label: string
  models: string[]
}

function readCatalog(res: {
  models?: {id?: string; label?: string; category?: string; tools?: boolean}[] | null
  groups?: {category?: string; label?: string; models?: string[]}[] | null
  source?: string
  error?: string
} | null | undefined): ProviderCatalog {
  const ids: string[] = []
  const labels: Record<string, string> = {}
  const categories: Record<string, string> = {}
  const tools: Record<string, boolean> = {}
  for (const row of asList(res?.models)) {
    const id = String(row?.id || '').trim()
    if (!id || ids.includes(id)) continue
    ids.push(id)
    labels[id] = String(row?.label || '').trim() || id
    const cat = String(row?.category || '').trim()
    if (cat) categories[id] = cat
    tools[id] = Boolean(row?.tools)
  }
  const groups: CatalogGroup[] = []
  for (const g of asList(res?.groups)) {
    const category = String(g?.category || '').trim()
    const models = asList(g?.models).map((m) => String(m || '').trim()).filter(Boolean)
    if (!category || models.length === 0) continue
    groups.push({category, label: String(g?.label || '').trim() || category, models})
  }
  return {ids, labels, categories, tools, groups, source: String(res?.source || ''), error: String(res?.error || '')}
}

/** CATEGORY_LABEL_RU mirrors the server-side labels for chat warnings. */
const CATEGORY_LABEL_RU: Record<string, string> = {
  coding: 'Кодинг',
  reasoning: 'Рассуждения',
  general: 'Общие чаты',
  image: 'Картинки',
  audio: 'Аудио',
  video: 'Видео',
  other: 'Прочее',
}

/** IMAGE_REQUEST_RE spots «нарисуй картинку» style asks in RU/EN. */
const IMAGE_REQUEST_RE =
  /(нарису|сгенерируй\s+(?:картин|изображ|график|постер|иллюстрац)|сделай\s+(?:картин|изображ)|картинк|изображение|иллюстрац|\bdraw\b|\bimage\s+of\b|generate\s+an?\s+image|\bmidjourney\b|\bflux\b)/i

/**
 * modelFitWarning explains, in one line, why the picked OpenRouter model is a bad
 * fit for the work at hand — or returns '' when there is nothing to warn about.
 * The project runs a coding agent, so a non-coding model is only worth keeping
 * when the user deliberately wants it (the list shows them, grouped).
 */
function modelFitWarning(
  id: string,
  category: string,
  toolsOK: boolean,
  userText: string,
): string {
  const model = id.trim()
  if (!model) return ''
  const cat = category || 'general'
  const looksLikeImage = IMAGE_REQUEST_RE.test(userText)
  const parts: string[] = []
  if (cat === 'image' || cat === 'audio' || cat === 'video') {
    const label = CATEGORY_LABEL_RU[cat] || cat
    parts.push(
      `«${label}» — эта модель работает с медиа и не подходит для кодинга: агент не сможет править файлы и запускать команды.`,
    )
  } else if (!toolsOK) {
    parts.push('Модель не поддерживает tool calling — агент (файлы, команды, граф) на ней не заработает.')
  } else if (cat !== 'coding' && cat !== 'reasoning') {
    parts.push(
      `Категория «${CATEGORY_LABEL_RU[cat] || cat}» — для кодинга лучше модель из группы «Кодинг»: она точнее на правках и дешевле на длинных прогонах.`,
    )
  }
  if (looksLikeImage && cat !== 'image' && cat !== 'video') {
    parts.push(
      'По запросу похоже, что нужна генерация картинки — текстом её не сделать, нужна модель из группы «Картинки».',
    )
  }
  if (parts.length === 0) return ''
  return `⚠ ${model}: ${parts.join(' ')}`
}

// joinProjectPath renders "parent/name" for the create-project preview, using
// the separator of the parent path (backslash on Windows).
function joinProjectPath(parent: string, name: string): string {
  const sep = parent.includes('\\') ? '\\' : '/'
  return parent.replace(/[\\/]+$/, '') + sep + name
}

function formatDuration(totalSec: number): string {
  const s = Math.max(0, Math.floor(totalSec))
  const h = Math.floor(s / 3600)
  const m = Math.floor(s / 60) % 60
  const sec = s % 60
  const pad = (n: number) => String(n).padStart(2, '0')
  return h > 0 ? `${h}:${pad(m)}:${pad(sec)}` : `${m}:${pad(sec)}`
}

function parseRunProgress(raw: unknown): RunProgressInfo | null {
  if (!raw || typeof raw !== 'object') return null
  const o = raw as Record<string, unknown>
  const text = String(o.text || '').trim()
  if (!text) return null
  return {
    phase: String(o.phase || 'step'),
    text,
    elapsed: String(o.elapsed || ''),
    seconds: Number(o.seconds) || 0,
    step: Number(o.step) || 0,
    total: Number(o.total) || 0,
    tools: Number(o.tools) || 0,
    done: String(o.done || ''),
    current: String(o.current || ''),
    action: String(o.action || ''),
    task: String(o.task || ''),
  }
}

function normalizeRules(b: Partial<RulesBundle> | null | undefined): RulesBundle {
  return {
    globalDir: String(b?.globalDir || ''),
    projectDir: String(b?.projectDir || ''),
    global: asList(b?.global),
    project: asList(b?.project),
  }
}

/** Mirrors Go shouldApplyFull with empty path hints (always-on for this project). */
function isAppliedRule(r: RuleInfo): boolean {
  if (r.alwaysApply) return true
  const name = String(r.name || '').toLowerCase()
  if (name === 'agents.md' || name === '.cursorrules') return true
  const hasDesc = Boolean(String(r.description || '').trim())
  const hasGlobs = Boolean(String(r.globs || '').trim())
  return !hasDesc && !hasGlobs
}

function rulesCounts(b: RulesBundle): {total: number; applied: number} {
  const all = [...asList(b.global), ...asList(b.project)]
  return {total: all.length, applied: all.filter(isAppliedRule).length}
}

function makeUserItem(text: string, atts: PendingAtt[]): ChatItem {
  const previewAtts: ChatAttPreview[] = atts.map((a) => ({
    name: a.name,
    mime: a.mime,
    isImage: a.isImage,
    dataUrl: a.isImage ? a.dataUrl : undefined,
  }))
  return {
    kind: 'user',
    content: text || (atts.some((a) => a.isImage) ? '(изображение)' : '(файл)'),
    attachments: previewAtts.length ? previewAtts : undefined,
  }
}

// EN/RU credential keys. RU stems cover cases like логином/паролем/пользователя.
const USER_SECRET_ASSIGN =
  '(?:password|passwd|passphrase|pwd|secret|token|api[_-]?key|apikey|access[_-]?key|private[_-]?key|credential|bearer|session[_-]?id|cookie|login|username|user|парол[а-яё]*|логин[а-яё]*|пользовател[а-яё]*)'
// Same, but without the very generic bare "user" for the "ключ значение" form,
// и без голого "login": в обычной фразе это ловит следующее слово наугад.
const USER_SECRET_SPACE =
  '(?:password|passwd|passphrase|pwd|secret|token|api[_-]?key|apikey|access[_-]?key|private[_-]?key|credential|bearer|session[_-]?id|cookie|username|парол[а-яё]*|логин[а-яё]*|пользовател[а-яё]*)'

function maskUserValue(v: string): string {
  if (v.length >= 2 && (v[0] === '"' || v[0] === "'") && v[v.length - 1] === v[0]) {
    return v[0] + '***' + v[0]
  }
  return '***'
}

/** Маскирует логины/пароли в сообщении пользователя только для показа в чате.
 *  Модель получает оригинальный текст — значение остаётся рабочим, но не светится. */
function redactUserForDisplay(s: string): string {
  if (!s) return s
  let out = s
  // NAME=value / NAME: value
  out = out.replace(
    new RegExp(`(${USER_SECRET_ASSIGN})(\\s*[:=]\\s*)("[^"]*"|'[^']*'|[^\\s;&|]+)`, 'gi'),
    (m, key: string, op: string, val: string) => key + op + maskUserValue(val),
  )
  // «логином papatramp», «пароль 'СуперВася'», «user bob» (в т.ч. падежи)
  out = out.replace(
    new RegExp(`(^|[^A-Za-zА-Яа-яЁё])(${USER_SECRET_SPACE})([\\s:=]+)("[^"]*"|'[^']*'|[^\\s,;:]+)`, 'gi'),
    (m, pre: string, key: string, sep: string, val: string) => pre + key + sep + maskUserValue(val),
  )
  // $env:NAME=value / $NAME=value
  out = out.replace(
    /((?:\$env:|\$)[A-Za-z_][A-Za-z0-9_]*)\s*[:=]\s*("[^"]*"|'[^']*'|[^\s;&|]+)/g,
    (m, name: string, val: string) => name + '=' + maskUserValue(val),
  )
  // ALL-CAPS имена (ZP='...', DATABASE_URL=...) со «секретным» значением.
  out = out.replace(
    /(^|[^A-Za-zА-Яа-яЁё])([A-Z][A-Z0-9_]{1,})(\s*[:=]\s*)("[^"]*"|'[^']*'|[^\s;&|]+)/g,
    (m, pre: string, key: string, op: string, val: string) =>
      looksSecretishValue(val.replace(/^["']|["']$/g, '')) ? pre + key + op + maskUserValue(val) : m,
  )
  return out
}

/** Значение похоже на секрет (цифры/символы), а не на обычное слово. */
function looksSecretishValue(v: string): boolean {
  if (v.length < 4) return false
  for (const ch of v) {
    if ((ch >= '0' && ch <= '9') || '[]{}(!@#$%^&*+=|;:<>?~`\'"'.includes(ch)) return true
  }
  return false
}

function pickNum(u: Record<string, unknown>, ...keys: string[]): number {
  for (const k of keys) {
    const v = u[k]
    if (v == null || v === '') continue
    const n = typeof v === 'number' ? v : Number(v)
    if (Number.isFinite(n)) return n
  }
  return 0
}

function eventText(v: unknown): string {
  if (v == null) return ''
  if (typeof v === 'string') return v
  if (typeof v === 'object') {
    try {
      return JSON.stringify(v)
    } catch {
      return ''
    }
  }
  return String(v)
}

function usageFromUnknown(raw: unknown): UsageSnapshot | null {
  let u: Record<string, unknown> | null = null
  if (typeof raw === 'string') {
    const t = raw.trim()
    if (!t || t === '[object Object]') return null
    try {
      const parsed = JSON.parse(t) as unknown
      if (parsed && typeof parsed === 'object') u = parsed as Record<string, unknown>
    } catch {
      return null
    }
  } else if (raw && typeof raw === 'object') {
    u = raw as Record<string, unknown>
  }
  if (!u) return null
  return {
    provider: String(u.provider || u.Provider || ''),
    costUsd: pickNum(u, 'costUsd', 'CostUsd', 'CostUSD'),
    inputTokens: pickNum(u, 'inputTokens', 'InputTokens'),
    outputTokens: pickNum(u, 'outputTokens', 'OutputTokens'),
    cacheHitTokens: pickNum(u, 'cacheHitTokens', 'CacheHitTokens'),
    cacheMissTokens: pickNum(u, 'cacheMissTokens', 'CacheMissTokens'),
    chatCostUsd: pickNum(u, 'chatCostUsd', 'ChatCostUsd', 'ChatCostUSD'),
    chatInputTokens: pickNum(u, 'chatInputTokens', 'ChatInputTokens'),
    chatOutputTokens: pickNum(u, 'chatOutputTokens', 'ChatOutputTokens'),
    chatCacheHitTokens: pickNum(u, 'chatCacheHitTokens', 'ChatCacheHitTokens'),
    chatCacheMissTokens: pickNum(u, 'chatCacheMissTokens', 'ChatCacheMissTokens'),
    balanceOk: Boolean(u.balanceOk ?? u.BalanceOk),
    balanceUsd: pickNum(u, 'balanceUsd', 'BalanceUsd'),
    balanceDetail: String(u.balanceDetail || u.BalanceDetail || ''),
    balanceToppedUp: pickNum(u, 'balanceToppedUp', 'BalanceToppedUp'),
    balanceGranted: pickNum(u, 'balanceGranted', 'BalanceGranted'),
    balances: parseWallets(u.balances ?? u.Balances),
  }
}

/** Кошельки из usage-события: DeepSeek присылает USD и CNY отдельными записями. */
function parseWallets(raw: unknown): BalanceWallet[] {
  if (!Array.isArray(raw)) return []
  const out: BalanceWallet[] = []
  for (const item of raw) {
    if (!item || typeof item !== 'object') continue
    const w = item as Record<string, unknown>
    const currency = String(w.currency ?? w.Currency ?? '').trim().toUpperCase()
    if (!currency) continue
    out.push({
      currency,
      available: pickNum(w, 'available', 'Available'),
      granted: pickNum(w, 'granted', 'Granted'),
      toppedUp: pickNum(w, 'toppedUp', 'ToppedUp'),
    })
  }
  return out
}

/** Токены в компактном виде: 12400 → «12.4k». */
function fmtTok(n: number): string {
  if (!Number.isFinite(n) || n <= 0) return '0'
  if (n < 1000) return String(Math.round(n))
  if (n < 100000) return `${(n / 1000).toFixed(1)}k`
  return `${Math.round(n / 1000)}k`
}

/**
 * Сетевые сбои проверки обновлений (api.github.com из России часто висит или
 * блокируется) показываем по-человечески, а не текстом ошибки Go.
 */
function friendlyUpdateError(raw: string): string {
  const t = raw.toLowerCase()
  const netish = [
    'timeout awaiting response headers',
    'context deadline exceeded',
    'i/o timeout',
    'no such host',
    'connection refused',
    'connection reset',
    'proxyconnect',
    'tls handshake',
    'unexpected eof',
  ].some((sign) => t.includes(sign))
  if (!netish) return raw
  return 'нет связи с GitHub (api.github.com недоступен или не отвечает). Можно скачать релиз вручную: https://github.com/PTah/nc.ai/releases/latest'
}

/**
 * Откуда взялось обновление. При включённом зеркале это важно: если оно не
 * ответило, фолбэк уходит на GitHub и качается заметно медленнее — раньше это
 * было совсем не видно ни в баннере, ни в настройках.
 */
function updateSourceNote(info: Record<string, any> | null | undefined): string {
  const src = info && typeof info.source === 'string' ? info.source : ''
  if (src === 'mirror') return ' Источник: своё зеркало (LAN).'
  if (src !== 'github') return ''
  const err = typeof info?.mirrorError === 'string' ? info.mirrorError : ''
  return err
    ? ` Источник: GitHub — зеркало не ответило (${err}), скачивание будет медленнее.`
    : ' Источник: GitHub.'
}

/** Деньги в долларах: 0.0123 → «$0.0123». */
function fmtUsd(c: number): string {
  return `$${Number(c || 0).toFixed(4)}`
}

/** Символ валюты кошелька: доллар — «$», юань — «¥», прочее — код перед числом. */
function curSymbol(currency: string): string {
  const c = (currency || '').toUpperCase()
  if (c === 'CNY') return '¥'
  if (c === 'USD' || c === '') return '$'
  return `${c} `
}

/** Баланс в валюте кошелька: целые суммы без лишних нулей, мелкие — до 3 знаков. */
function fmtBal(c: number, currency = 'USD'): string {
  const v = Number(c || 0)
  const sym = curSymbol(currency)
  if (v === 0) return `${sym}0.00`
  return `${sym}${v.toFixed(Math.abs(v) >= 1 ? 2 : 3)}`
}

/** Все кошельки одной строкой: «$0.90 + ¥100.00». */
function fmtWallets(wallets: BalanceWallet[]): string {
  return wallets.map((w) => fmtBal(w.available, w.currency)).join(' + ')
}

function cacheHitPct(hit: number, miss: number): number | null {
  const h = Math.max(0, hit || 0)
  const m = Math.max(0, miss || 0)
  const total = h + m
  if (total <= 0) return null
  return Math.round((100 * h) / total)
}

function fmtCachePct(hit: number, miss: number): string {
  const pct = cacheHitPct(hit, miss)
  if (pct == null) return 'cache —'
  return `cache ${pct}%`
}

function fmtPrice1M(c: number, free?: boolean): string {
  if (free || c === 0) return '$0'
  return `$${Number(c).toFixed(3)}`
}

type WelcomeState = {
  show: boolean
  name: string
  version: string
  eyebrow: string
  versionLabel: string
  whatsNew: string
  continueLabel: string
  highlights: string[]
}

type ModelPriceRow = {
  provider: string
  model: string
  inputUsd: number
  outputUsd: number
  cacheHitUsd?: number
  strength: number
  note?: string
  free?: boolean
}

function toolTitle(name: string, phase: 'running' | 'done', ok?: boolean): string {
  const labels: Record<string, string> = {
    read_file: 'Читаю файл',
    write_file: 'Пишу файл',
    apply_patch: 'Правлю файл',
    list_dir: 'Смотрю каталог',
    grep: 'Ищу по содержимому',
    find_files: 'Ищу файл',
    glob: 'Ищу по маске',
    delete_file: 'Удаляю',
    move_file: 'Перемещаю файл',
    todo_write: 'Обновляю план',
    ask_user: 'Спрашиваю вас',
    command_status: 'Проверяю фоновую задачу',
    read_lints: 'Читаю диагностику',
    web_search: 'Ищу в сети',
    fetch_url: 'Открываю страницу',
    get_env_info: 'Смотрю окружение',
    run_terminal: 'Запускаю команду',
    git_status: 'Смотрю git status',
    git_diff: 'Смотрю git diff',
    git_log: 'Смотрю историю коммитов',
    git_commit: 'Коммичу',
    git_push: 'Пушу',
    ssh_exec: 'Выполняю по SSH',
    ssh_keygen: 'Создаю SSH-ключ',
  }
  const base = labels[name] || name
  if (phase === 'running') return `${base}…`
  if (ok === false) return `${base} — ошибка`
  return base
}

/** Copies text to the clipboard: webview API first, Wails runtime as fallback. */
async function copyText(text: string): Promise<boolean> {
  if (!text) return false
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch { /* fall through to the Wails clipboard */ }
  try {
    return await ClipboardSetText(text)
  } catch {
    return false
  }
}

/**
 * Actions under an agent answer. Now only "copy the whole answer", like the
 * double-sheet button in other chat apps.
 */
function MessageActions({text}: {text: string}) {
  const [copied, setCopied] = useState(false)
  const timer = useRef<number>(0)
  useEffect(() => () => window.clearTimeout(timer.current), [])
  const onCopy = async () => {
    if (!(await copyText(text))) return
    setCopied(true)
    window.clearTimeout(timer.current)
    timer.current = window.setTimeout(() => setCopied(false), 1500)
  }
  return (
    <div className="nc-msg-actions">
      <button
        type="button"
        className={`nc-msg-action${copied ? ' copied' : ''}`}
        title={copied ? 'Скопировано' : 'Копировать ответ'}
        aria-label={copied ? 'Скопировано' : 'Копировать ответ'}
        onClick={onCopy}
      >
        {copied ? <span className="nc-msg-action-text">Скопировано</span> : (
          <svg className="nc-msg-action-icon" viewBox="0 0 16 16" aria-hidden="true">
            <rect x="5.5" y="1.5" width="9" height="10" rx="1.6" />
            <path d="M10.5 14.5H3.1a1.6 1.6 0 0 1-1.6-1.6V5.4" />
          </svg>
        )}
      </button>
    </div>
  )
}

/** Russian plural: plural(1, ['файл','файла','файлов']) → 'файл'. */
function plural(n: number, forms: [string, string, string]): string {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return forms[0]
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return forms[1]
  return forms[2]
}

/** Counted noun per tool, so summaries read like "5 файлов, 4 поиска". */
const TOOL_NOUNS: Record<string, [string, string, string]> = {
  read_file: ['файл', 'файла', 'файлов'],
  write_file: ['файл записан', 'файла записано', 'файлов записано'],
  apply_patch: ['правка', 'правки', 'правок'],
  delete_file: ['удаление', 'удаления', 'удалений'],
  move_file: ['перенос', 'переноса', 'переносов'],
  list_dir: ['каталог', 'каталога', 'каталогов'],
  grep: ['поиск', 'поиска', 'поисков'],
  glob: ['маска', 'маски', 'масок'],
  find_files: ['поиск файла', 'поиска файла', 'поисков файла'],
  run_terminal: ['команда', 'команды', 'команд'],
  command_status: ['проверка задачи', 'проверки задачи', 'проверок задачи'],
  read_lints: ['проверка линтов', 'проверки линтов', 'проверок линтов'],
  get_env_info: ['проверка окружения', 'проверки окружения', 'проверок окружения'],
  web_search: ['веб-поиск', 'веб-поиска', 'веб-поисков'],
  fetch_url: ['страница', 'страницы', 'страниц'],
  todo_write: ['план', 'плана', 'планов'],
  ask_user: ['вопрос к вам', 'вопроса к вам', 'вопросов к вам'],
  git_status: ['git status', 'git status', 'git status'],
  git_diff: ['git diff', 'git diff', 'git diff'],
  git_log: ['просмотр истории', 'просмотра истории', 'просмотров истории'],
  git_commit: ['коммит', 'коммита', 'коммитов'],
  git_push: ['пуш', 'пуша', 'пушей'],
  ssh_exec: ['SSH-команда', 'SSH-команды', 'SSH-команд'],
  ssh_keygen: ['SSH-ключ', 'SSH-ключа', 'SSH-ключей'],
}

/** "3 инструмента" — counter on collapsed activity rows. */
function summarizeSteps(n: number): string {
  return `${n} ${plural(n, ['инструмент', 'инструмента', 'инструментов'])}`
}

/** Short label of what a tool worked on: file name, query or command. */
function toolArgValue(argsJSON: string): string {
  try {
    const raw = JSON.parse(argsJSON || '{}') as Record<string, unknown>
    for (const key of ['path', 'file', 'rel', 'abs', 'query', 'pattern', 'command', 'url', 'name', 'title']) {
      const v = raw[key]
      if (typeof v === 'string' && v.trim()) {
        const s = v.trim()
        if (['path', 'file', 'rel', 'abs'].includes(key)) {
          return s.replace(/\\/g, '/').split('/').filter(Boolean).pop() || s
        }
        return s.split(/\r?\n/)[0].slice(0, 60)
      }
    }
  } catch { /* raw args */ }
  return ''
}

/** Verb for a finished activity group: "Исследовал", "Поправил", "Выполнил"… */
function summaryVerb(names: string[]): string {
  const hasEdit = names.some((n) => ['apply_patch', 'write_file', 'delete_file', 'move_file'].includes(n))
  const hasRead = names.some((n) => ['read_file', 'grep', 'glob', 'list_dir', 'find_files', 'web_search', 'fetch_url'].includes(n))
  const hasRun = names.some((n) => n.startsWith('git_') || n === 'run_terminal' || n.startsWith('ssh_'))
  if (hasEdit && hasRead) return 'Разобрал и поправил'
  if (hasEdit) return 'Поправил'
  if (hasRead && !hasRun) return 'Исследовал'
  if (hasRun) return 'Выполнил'
  return 'Сделал'
}

/** Пояснения в Settings — свёрнуты под треугольником, чтобы не забивать форму. */
function SettingsHelp({ children, title = 'Пояснение' }: { children: ReactNode; title?: string }) {
  return (
    <details className="nc-settings-help">
      <summary>{title}</summary>
      <div className="nc-help">{children}</div>
    </details>
  )
}

function AskUserDialog({
  sessionId, callId, args, answer, setAnswer, onDone,
}: {
  sessionId: string
  callId: string
  args: string
  answer: string
  setAnswer: (s: string) => void
  onDone: () => void
}) {
  let question = 'Вопрос агента'
  let options: string[] = []
  let recommended = -1
  try {
    const p = JSON.parse(args || '{}') as {question?: string; options?: string[]; recommended?: number}
    if (p.question) question = p.question
    if (Array.isArray(p.options)) options = p.options.map(String).filter(Boolean)
    if (typeof p.recommended === 'number') recommended = p.recommended
  } catch { /* raw */ }
  // Если модель не выставила индекс, но пометила вариант словами «рекомендую»,
  // подсвечиваем его: у оператора всегда должен быть один предложенный ответ.
  if (recommended < 0 || recommended >= options.length) {
    recommended = options.findIndex((o) => /рекоменд/i.test(o))
  }
  function reply(text: string) {
    const t = text.trim()
    if (!t) return
    onDone()
    ResolveUserAsk(sessionId, callId, t)
  }
  return (
    <>
      <h2 id="nc-tool-ask-title">{question}</h2>
      <p className="nc-help">Агенту нужно ваше решение, прежде чем продолжить.</p>
      {options.length > 0 && (
        <div className="nc-ask-opts">
          {options.map((o, i) => (
            <button
              key={o}
              type="button"
              className={i === recommended ? 'recommended' : undefined}
              onClick={() => reply(o)}
            >
              {o}
              {i === recommended && <span className="nc-ask-rec">рекомендую</span>}
            </button>
          ))}
        </div>
      )}
      <textarea
        className="nc-ask-text"
        value={answer}
        onChange={(e) => setAnswer(e.target.value)}
        placeholder="Свой ответ"
        rows={3}
      />
      <div className="nc-close-project-actions">
        <button type="button" onClick={() => reply(answer)} disabled={!answer.trim()}>Ответить</button>
        <button type="button" className="nc-ghost" onClick={() => { onDone(); ResolveUserAsk(sessionId, callId, '') }}>Отмена</button>
      </div>
    </>
  )
}

/**
 * growLastAssistant дотягивает последний ответ в транскрипте до буфера дельт.
 * Буфер обновляется синхронно на каждой дельте, поэтому он не короче элемента
 * чата: если последний чанк (или несколько) не успел доехать до элемента, текст
 * дописывается отсюда на завершении прогона (done) и при обрыве (error). Только
 * в сторону роста — более длинный текст в чате не затирается.
 */
function growLastAssistant(items: ChatItem[], buf: string): ChatItem[] {
  if (!buf) return items
  for (let i = items.length - 1; i >= 0; i--) {
    const it = items[i]
    if (it.kind !== 'assistant') continue
    if (it.content.length >= buf.length) return items
    const copy = [...items]
    copy[i] = {...it, content: buf}
    return copy
  }
  return items
}

/**
 * Steps persisted with phase "running" can only be leftovers of a process that
 * was killed (crash or a deploy restart) — nothing is running in a fresh app.
 * Mark them so the chat does not look like it is still working.
 */
function markInterruptedSteps(items: ChatItem[]): {items: ChatItem[]; changed: boolean} {
  let changed = false
  const out = items.map((m) => {
    if (m.kind === 'tool' && m.phase === 'running') {
      changed = true
      return {...m, phase: 'done' as const, ok: false, interrupted: true}
    }
    return m
  })
  return {items: changed ? out : items, changed}
}

function ToolCard({item, onReviewReturn}: {item: Extract<ChatItem, {kind: 'tool'}>; onReviewReturn?: (text: string) => void}) {
  const [accepted, setAccepted] = useState(false)
  const findings = useMemo(() => {
    if (item.name !== 'task' || !item.result) return [] as {category?: string; severity?: string; file?: string; message?: string}[]
    try {
      const j = JSON.parse(item.result) as {findings?: {category?: string; severity?: string; file?: string; message?: string}[]}
      return Array.isArray(j.findings) ? j.findings : []
    } catch {
      return []
    }
  }, [item.name, item.result])
  const title = item.interrupted ? 'прервано: приложение было перезапущено' : toolTitle(item.name, item.phase, item.ok)
  const hasBody = Boolean(item.args || item.result)
  return (
    <div className={`nc-msg tool ${item.phase}${item.ok === false ? ' fail' : ''}${item.interrupted ? ' interrupted' : ''}`}>
      <div className="nc-tool-line">
        <span className="nc-tool-icon">{item.phase === 'running' ? '◉' : item.interrupted ? '⚠' : item.ok === false ? '✗' : '✓'}</span>
        <span className="nc-tool-title">{title}</span>
        <span className="nc-tool-name">{item.name}</span>
      </div>
      {hasBody && (
        <details className="nc-tool-details" onToggle={revealOpenBlock}>
          <summary>подробности</summary>
          {item.args ? <pre className="nc-tool-pre"><span className="nc-k">args</span>{'\n'}{item.args}</pre> : null}
          {item.result != null ? (
            looksLikeDiff(item.result)
              ? <DiffBlock text={item.result} />
              : <pre className="nc-tool-pre"><span className="nc-k">result</span>{'\n'}{item.result}</pre>
          ) : null}
        </details>
      )}
      {findings.length > 0 ? (
        <div className="nc-review">
          <div className="nc-review-title">Ревью: {findings.length} замечаний</div>
          <ul className="nc-review-list">
            {findings.map((f, i) => (
              <li key={i}>
                <span className={`nc-sev nc-sev-${f.severity || 'low'}`}>{f.severity || 'info'}</span>
                {f.file ? <code>{f.file}</code> : null}
                <span> {f.message}</span>
              </li>
            ))}
          </ul>
          {accepted ? (
            <span className="nc-review-done">✓ принято</span>
          ) : (
            <div className="nc-review-actions">
              <button type="button" className="nc-ghost" onClick={() => setAccepted(true)}>Принять</button>
              <button
                type="button"
                className="nc-ghost"
                disabled={!onReviewReturn}
                onClick={() => {
                  const text = 'Верни на доработку по ревью:\n' + findings
                    .map((f) => `- [${f.severity || 'info'}] ${f.file ? f.file + ': ' : ''}${f.message || ''}`)
                    .join('\n')
                  onReviewReturn?.(text)
                }}
              >
                Вернуть
              </button>
            </div>
          )}
        </div>
      ) : null}
    </div>
  )
}

function SubagentCard({item}: {item: Extract<ChatItem, {kind: 'subagent'}>}) {
  const icon = item.phase === 'running' ? '◉' : item.ok === false ? '✗' : '✓'
  const meta = [
    item.steps ? `${item.steps} ш.` : '',
    item.tokens ? `${item.tokens} tok` : '',
    item.currentTool && item.phase === 'running' ? item.currentTool : '',
  ].filter(Boolean).join(' · ')
  return (
    <details className={`nc-msg subagent ${item.phase}${item.ok === false ? ' fail' : ''}`} open={item.phase === 'running'}>
      <summary className="nc-subagent-sum">
        <span className="nc-tool-icon">{icon}</span>
        <span className="nc-tool-title">Подагент: {item.description || 'задача'}</span>
        {meta ? <span className="nc-tool-name">{meta}</span> : null}
      </summary>
      {item.files && item.files.length > 0 ? (
        <p className="nc-help">файлы: {item.files.slice(0, 12).join(', ')}{item.files.length > 12 ? '…' : ''}</p>
      ) : null}
      {item.summary ? (
        <div className="nc-subagent-summary">
          <Markdown content={item.summary} />
        </div>
      ) : null}
    </details>
  )
}

function summarizeTools(tools: Extract<ChatItem, {kind: 'tool'}>[]): string {
  const counts: Record<string, number> = {}
  let failed = 0
  for (const t of tools) {
    counts[t.name] = (counts[t.name] || 0) + 1
    if (t.ok === false) failed++
  }
  const parts: string[] = []
  for (const [name, n] of Object.entries(counts)) {
    const forms = TOOL_NOUNS[name] || [name, name, name]
    parts.push(`${n} ${plural(n, forms)}`)
  }
  // Anchor the summary with the last object the agent touched: "… · progress.go".
  let anchor = ''
  for (let i = tools.length - 1; i >= 0; i--) {
    const v = toolArgValue(tools[i].args)
    if (v) { anchor = v; break }
  }
  let s = `${summaryVerb(Object.keys(counts))} · ${parts.join(', ')}`
  if (anchor) s += ` · ${anchor}`
  if (failed) s += ` · ${failed} ${plural(failed, ['ошибка', 'ошибки', 'ошибок'])}`
  return s
}

type DisplayRow =
  | { key: string; kind: 'item'; item: ChatItem }
  | { key: string; kind: 'tool_group'; tools: Extract<ChatItem, {kind: 'tool'}>[]; summary: string }
  | { key: string; kind: 'process'; rows: DisplayRow[] }
  // Весь виток между запросом пользователя и финальным ответом — под одним
  // треугольником «Промежуточные результаты».
  | { key: string; kind: 'turn_steps'; rows: DisplayRow[]; steps: number }
  // Синтетическая строка: завершённый план задач встаёт в поток как обычный блок.
  | { key: string; kind: 'todos' }

/**
 * Global "expand/collapse every block" click. The signal is a counter, so two
 * clicks in a row still reach blocks that are already mounted.
 */
function useExpandSignal(expand?: ExpandSignal) {
  const [open, setOpen] = useState(false)
  const seen = useRef(0)
  useEffect(() => {
    if (!expand || expand.n === 0 || expand.n === seen.current) return
    seen.current = expand.n
    setOpen(expand.open)
  }, [expand])
  return [open, setOpen] as const
}

function ToolGroup({
  summary, tools, expand, autoOpen,
}: {
  summary: string
  tools: Extract<ChatItem, {kind: 'tool'}>[]
  expand?: ExpandSignal
  autoOpen?: boolean
}) {
  const [open, setOpen] = useExpandSignal(expand)
  useEffect(() => {
    if (autoOpen) setOpen(true)
  }, [autoOpen])
  return (
    <details
      className="nc-msg tool-group"
      open={open}
      onToggle={(e) => { setOpen(e.currentTarget.open); revealOpenBlock(e) }}
    >
      <summary className="nc-tool-group-sum">
        <span className="nc-tool-icon">✓</span>
        <span className="nc-tool-title">{summary}</span>
        <span className="nc-tool-name">{summarizeSteps(tools.length)}</span>
      </summary>
      <div className="nc-tool-group-body">
        {tools.map((t, idx) => <ToolCard key={idx} item={t} />)}
      </div>
    </details>
  )
}

/**
 * Model reasoning. The header doubles as the "how long did it think" line:
 * "Думаю… 12 с" while the block is still streaming, "Думал 8 с" once it is done.
 */
function ThinkingBlock({
  content, collapsed, seconds, startedAt, expand,
}: {
  content: string
  collapsed?: boolean
  seconds?: number
  startedAt?: number
  expand?: ExpandSignal
}) {
  const [open, setOpen] = useState(!collapsed)
  const prevCollapsed = useRef(collapsed)
  const [, setTick] = useState(0)
  const running = startedAt != null
  useEffect(() => {
    if (collapsed !== prevCollapsed.current) {
      prevCollapsed.current = collapsed
      setOpen(!collapsed)
    }
  }, [collapsed])
  useEffect(() => {
    if (!running) return
    const id = window.setInterval(() => setTick((n) => n + 1), 1000)
    return () => window.clearInterval(id)
  }, [running])
  useEffect(() => {
    if (expand && expand.n > 0) setOpen(expand.open)
  }, [expand])
  const elapsed = running ? Math.max(1, Math.round((Date.now() - (startedAt as number)) / 1000)) : 0
  const label = running
    ? `Думаю… ${elapsed} с`
    : seconds != null
      ? `Думал ${seconds} с`
      : 'Размышления'
  return (
    <details
      className="nc-msg reasoning"
      open={open}
      onToggle={(e) => { setOpen(e.currentTarget.open); revealOpenBlock(e) }}
    >
      <summary className="nc-think-sum" title="Показать рассуждения модели">
        {label}
      </summary>
      <div className="nc-think-body">
        <Markdown content={content} />
      </div>
    </details>
  )
}

/**
 * Agent todo plan. Lives inside the answer stream (not pinned above it) and
 * collapses behind a triangle once every item is done or cancelled — like
 * "Thinking…" and tool groups.
 */
// todoSetKey — «отпечаток» набора пунктов (без статусов): по нему понимаем, что
// человек убрал из чата именно этот план, а не просто у пунктов поменялись галочки.
function todoSetKey(todos: TodoItem[]): string {
  return todos.map((t) => t.id).slice().sort().join('|')
}

function todoPanelFromRows(rows: unknown): TodoItem[] {
  return asList(rows as {id?: string; content?: string; status?: string}[]).map((t) => ({
    id: String(t?.id || ''),
    content: String(t?.content || ''),
    status: String(t?.status || 'pending'),
  }))
}

function TodoPanel({todos, expand, busy, onContext}: {todos: TodoItem[]; expand?: ExpandSignal; busy?: boolean; onContext?: (e: ReactMouseEvent, id?: string) => void}) {
  const hasOpen = todos.some((t) => t.status !== 'completed' && t.status !== 'cancelled')
  const [open, setOpen] = useState(hasOpen)
  const prevOpen = useRef(hasOpen)
  useEffect(() => {
    if (hasOpen !== prevOpen.current) {
      prevOpen.current = hasOpen
      setOpen(hasOpen)
    }
  }, [hasOpen])
  // План раскрыт, пока идёт прогон, и сворачивается, когда агент закончил:
  // выполненный (или брошенный) список не должен висеть раскрытым.
  useEffect(() => {
    setOpen(Boolean(busy))
  }, [busy])
  useEffect(() => {
    if (expand && expand.n > 0) setOpen(expand.open)
  }, [expand])
  const done = todos.filter((t) => t.status === 'completed').length
  return (
    <details
      className="nc-msg todos"
      open={open}
      onToggle={(e) => { setOpen(e.currentTarget.open); revealOpenBlock(e) }}
      onContextMenu={(e) => onContext?.(e)}
    >
      <summary className="nc-think-sum" title="План задач агента (todo_write) — ПКМ: убрать блок или пункты">
        Todo · {done}/{todos.length}
      </summary>
      <ul className="nc-todos">
        {todos.map((t) => (
          <li key={t.id} className={`nc-todo ${t.status}`} onContextMenu={(e) => onContext?.(e, t.id)}>
            <span className="nc-todo-st">{t.status === 'completed' ? '✓' : t.status === 'in_progress' ? '▶' : t.status === 'cancelled' ? '×' : '○'}</span>
            {t.content}
            {t.blockedBy && t.status !== 'completed' && t.status !== 'cancelled' ? (
              <span className="nc-todo-blocked" title={`Ждёт задачу ${t.blockedBy}`}>⛔ ждёт</span>
            ) : null}
          </li>
        ))}
      </ul>
    </details>
  )
}

// Ограничивает размер одного элемента транскрипта перед сохранением на диск:
// гигантские tool-выводы и data:-картинки раздувают файл чата до мегабайт и
// тормозят сохранение/перерисовку. Полные данные остаются в agent.log и на диске,
// а в сохранённой истории — усечённый фрагмент с пометкой.
const MAX_ITEM_TEXT = 200_000
const MAX_ATT_DATAURL = 200_000

function clampText(s: string | undefined, max: number): string | undefined {
  if (!s || s.length <= max) return s
  return s.slice(0, max) + `\n… [сокращено при сохранении: ${s.length.toLocaleString('ru-RU')} символов]`
}

function shrinkItemsForStorage(list: ChatItem[]): ChatItem[] {
  return list.map((it) => {
    switch (it.kind) {
      case 'user':
        return {
          ...it,
          content: clampText(it.content, MAX_ITEM_TEXT) ?? it.content,
          attachments: it.attachments?.map((a) => ({
            ...a,
            dataUrl: a.dataUrl && a.dataUrl.length > MAX_ATT_DATAURL ? undefined : a.dataUrl,
          })),
        }
      case 'assistant':
      case 'system':
      case 'reasoning':
      case 'progress':
      case 'file':
        return {...it, content: clampText(it.content, MAX_ITEM_TEXT) ?? it.content}
      case 'tool':
        return {...it, args: clampText(it.args, MAX_ITEM_TEXT) ?? it.args, result: clampText(it.result, MAX_ITEM_TEXT)}
      default:
        return it
    }
  })
}

/** Consecutive completed tools collapse into one summary group (both live and finished). */
function buildDisplayRows(items: ChatItem[], compact = false, finalVisible = true, live = false): DisplayRow[] {
  const list = asList(items)
  if (live) {
    // Живой виток (после последнего сообщения пользователя) — строго append-only:
    // никаких перегруппировок и свёрток. Иначе строка running → done → tool_group →
    // process пересоздаётся на каждом шаге, и блоки в ленте прыгают.
    let lastUser = -1
    for (let i = list.length - 1; i >= 0; i--) {
      if (list[i].kind === 'user') { lastUser = i; break }
    }
    if (lastUser < 0) {
      return list.map((m, idx) => ({key: `live-${idx}`, kind: 'item', item: m}))
    }
    const rows = buildDisplayRows(list.slice(0, lastUser), true, finalVisible)
    rows.push({key: `i-${lastUser}`, kind: 'item', item: list[lastUser]})
    list.slice(lastUser + 1).forEach((m, idx) => {
      rows.push({key: `live-${idx}`, kind: 'item', item: m})
    })
    return rows
  }
  const rows: DisplayRow[] = []
  let i = 0
  while (i < list.length) {
    const m = list[i]
    if (m.kind === 'tool' && m.phase === 'done') {
      const group: Extract<ChatItem, {kind: 'tool'}>[] = []
      while (i < list.length && list[i].kind === 'tool' && (list[i] as Extract<ChatItem, {kind: 'tool'}>).phase === 'done') {
        group.push(list[i] as Extract<ChatItem, {kind: 'tool'}>)
        i++
      }
      rows.push({key: `g-${i - group.length}`, kind: 'tool_group', tools: group, summary: summarizeTools(group)})
      continue
    }
    rows.push({key: `i-${i}`, kind: 'item', item: m})
    i++
  }
  const collapsed = collapseProcess(rows)
  // Свёрнутый виток нужен только у завершённого ответа; живьём шаги остаются
  // видны — но одним блоком «Думал и исследовал», без череды заголовков.
  return compact ? collapseTurnSteps(collapsed, finalVisible) : collapsed
}

/** Ключи строк-хвоста не должны совпадать с ключами головы того же списка. */
function rekeyRows(rows: DisplayRow[], prefix: string): DisplayRow[] {
  return rows.map((row) => ({...row, key: prefix + row.key}) as DisplayRow)
}

function isProcessRow(r: DisplayRow): boolean {
  return r.kind === 'tool_group' || (r.kind === 'item' && r.item.kind === 'reasoning')
}

/**
 * Сливает подряд идущие «Думал» и «Исследовал» в один блок. Работает и живьём
 * (иначе во время прогона висит череда заголовков «Думал / Исследовал / Думал»),
 * и у завершённого витка.
 */
function collapseProcess(rows: DisplayRow[]): DisplayRow[] {
  const out: DisplayRow[] = []
  let i = 0
  while (i < rows.length) {
    if (isProcessRow(rows[i])) {
      const group: DisplayRow[] = []
      while (i < rows.length && isProcessRow(rows[i])) {
        group.push(rows[i])
        i++
      }
      out.push({key: `proc-${group[0].key}`, kind: 'process', rows: group})
      continue
    }
    out.push(rows[i])
    i++
  }
  return out
}

function isUserRow(r: DisplayRow): boolean {
  return r.kind === 'item' && r.item.kind === 'user'
}

/** Сколько «шагов» (инструментов и размышлений) в наборе строк. */
function countTurnSteps(rows: DisplayRow[]): number {
  let steps = 0
  for (const r of rows) {
    switch (r.kind) {
      case 'tool_group':
        steps += r.tools.length
        break
      case 'process':
      case 'turn_steps':
        steps += countTurnSteps(r.rows)
        break
      case 'item':
        if (r.item.kind === 'tool' && r.item.phase === 'done') steps += 1
        if (r.item.kind === 'reasoning') steps += 1
        break
    }
  }
  return steps
}

/**
 * Свернуть промежуточные шаги витка под один треугольник. Виток — всё между
 * сообщением пользователя и следующим его сообщением; финальный ответ агента
 * (последний непустой assistant) остаётся на виду, если он в этом же куске
 * (`finalVisible`). Вызов пользователя не сворачивается никогда.
 */
function collapseTurnSteps(rows: DisplayRow[], finalVisible: boolean): DisplayRow[] {
  const out: DisplayRow[] = []
  let i = 0
  // Кусок может начинаться не с сообщения пользователя: якорь ToDo разрезает
  // виток, поэтому в хвосте витка первые строки — те же промежуточные шаги.
  while (i < rows.length && !isUserRow(rows[i])) i++
  if (i > 0) {
    out.push(...splitTurnSteps(rows.slice(0, i), finalVisible))
  }
  while (i < rows.length) {
    if (!isUserRow(rows[i])) {
      out.push(rows[i])
      i++
      continue
    }
    out.push(rows[i])
    i++
    const turn: DisplayRow[] = []
    while (i < rows.length && !isUserRow(rows[i])) {
      turn.push(rows[i])
      i++
    }
    out.push(...splitTurnSteps(turn, finalVisible))
  }
  return out
}

function splitTurnSteps(turn: DisplayRow[], finalVisible: boolean): DisplayRow[] {
  if (turn.length === 0) return turn
  let answerAt = -1
  for (let i = turn.length - 1; i >= 0; i--) {
    const r = turn[i]
    if (r.kind === 'item' && r.item.kind === 'assistant' && r.item.content.trim() !== '') {
      // В хвостовом куске финальный ответ остаётся на виду; в головном тоже, если
      // он оказался последней строкой куска. Прятать ответ агента нельзя ни при
      // каком раскладе — лучше показать лишнюю черновую реплику.
      if (finalVisible || i === turn.length - 1) answerAt = i
      break
    }
  }
  const head = answerAt >= 0 ? turn.slice(0, answerAt) : turn.slice()
  const tail = answerAt >= 0 ? turn.slice(answerAt) : []
  const steps = countTurnSteps(head)
  // Сворачивать нечего: либо в витке только ответ, либо шагов не было.
  if (head.length === 0 || steps === 0) return turn
  return [{key: `steps-${head[0].key}`, kind: 'turn_steps', rows: head, steps}, ...tail]
}

/** Строка внутри свёрнутого витка: те же блоки, что и в ленте. */
function IntermediateRow({row}: {row: DisplayRow}) {
  // Группа «Исследовал…» уже свёрнута снаружи — её содержимое показываем ровно
  // на один уровень, чтобы не плодить треугольники.
  if (row.kind === 'process') {
    return (
      <>
        {row.rows.map((r) => (
          <IntermediateRow key={r.key} row={r} />
        ))}
      </>
    )
  }
  if (row.kind === 'turn_steps') return <IntermediateGroup rows={row.rows} steps={row.steps} />
  if (row.kind === 'tool_group') return <ToolGroup summary={row.summary} tools={row.tools} />
  if (row.kind === 'todos') return null
  const m = row.item
  if (m.kind === 'tool') return <ToolCard item={m} />
  if (m.kind === 'subagent') return <SubagentCard item={m} />
  if (m.kind === 'reasoning') {
    return <ThinkingBlock content={m.content} seconds={m.seconds} collapsed />
  }
  if (m.kind === 'file') {
    return (
      <div className="nc-msg file">
        <div className="nc-role">файл · {m.path}</div>
        <pre className="nc-file-body">{m.content}</pre>
      </div>
    )
  }
  if (m.kind === 'progress') {
    const first = (m.content || '').split('\n')[0] || 'этап'
    return (
      <details className="nc-msg progress">
        <summary className="nc-progress-sum">{first}</summary>
        <pre className="nc-progress-body">{m.content}</pre>
      </details>
    )
  }
  return (
    <div className={`nc-msg ${m.kind}`}>
      <div className="nc-role">{m.kind === 'user' ? 'Вы' : m.kind === 'assistant' ? 'Агент' : 'Система'}</div>
      {m.kind === 'assistant' ? <Markdown content={m.content} /> : <pre>{m.content}</pre>}
    </div>
  )
}

/** Один треугольник на весь виток: размышления, инструменты и черновики ответов. */
function IntermediateGroup({rows, steps, expand}: {rows: DisplayRow[]; steps: number; expand?: ExpandSignal}) {
  const [open, setOpen] = useExpandSignal(expand)
  return (
    <details
      className="nc-msg process-group nc-inter"
      open={open}
      onToggle={(e) => {
        setOpen(e.currentTarget.open)
        revealOpenBlock(e)
      }}
    >
      <summary
        className="nc-tool-group-sum"
        title="Промежуточные шаги: размышления, инструменты, черновики ответов"
      >
        <span className="nc-tool-icon">☰</span>
        <span className="nc-tool-title">Промежуточные результаты</span>
        <span className="nc-tool-name">{steps > 0 ? summarizeSteps(steps) : 'шаги'}</span>
      </summary>
      <div className="nc-process-body">
        {rows.map((r) => (
          <IntermediateRow key={r.key} row={r} />
        ))}
      </div>
    </details>
  )
}

function summarizeProcess(rows: DisplayRow[]): {title: string; steps: number} {
  let reasoning = 0
  let steps = 0
  for (const r of rows) {
    if (r.kind === 'tool_group') {
      steps += r.tools.length
    } else if (r.kind === 'item' && r.item.kind === 'reasoning') {
      reasoning++
    }
  }
  let title = 'Размышления'
  if (steps > 0) title = reasoning > 0 ? 'Думал и исследовал' : 'Исследовал'
  return {title, steps}
}

function ProcessGroup({
  rows, expand, autoOpen,
}: {
  rows: DisplayRow[]
  expand?: ExpandSignal
  autoOpen?: boolean
}) {
  const {title, steps} = summarizeProcess(rows)
  const [open, setOpen] = useExpandSignal(expand)
  useEffect(() => {
    if (autoOpen) setOpen(true)
  }, [autoOpen])
  // Живьём виток шумный: «Думал», «Исследовал», «Думал»… Собираем все
  // рассуждения в один блок, а все инструменты — в один, чтобы вместо череды
  // заголовков осталось максимум два.
  const reasoning: Extract<ChatItem, {kind: 'reasoning'}>[] = []
  const tools: Extract<ChatItem, {kind: 'tool'}>[] = []
  for (const r of rows) {
    if (r.kind === 'item' && r.item.kind === 'reasoning') reasoning.push(r.item)
    else if (r.kind === 'tool_group') tools.push(...r.tools)
  }
  const seconds = reasoning.reduce((sum, r) => sum + (r.seconds || 0), 0)
  const reasoningText = reasoning.map((r) => r.content).filter(Boolean).join('\n\n')
  return (
    <details
      className="nc-msg process-group"
      open={open}
      onToggle={(e) => { setOpen(e.currentTarget.open); revealOpenBlock(e) }}
    >
      <summary className="nc-tool-group-sum">
        <span className="nc-tool-icon">✓</span>
        <span className="nc-tool-title">{title}</span>
        <span className="nc-tool-name">{steps > 0 ? summarizeSteps(steps) : 'размышления'}</span>
      </summary>
      <div className="nc-process-body">
        {reasoningText ? (
          <ThinkingBlock content={reasoningText} seconds={seconds || undefined} collapsed />
        ) : null}
        {tools.length > 0 ? <ToolGroup summary={summarizeTools(tools)} tools={tools} /> : null}
      </div>
    </details>
  )
}

function parseAgentEvent(...args: unknown[]): AgentEvent | null {
  for (const arg of args) {
    let raw: unknown = arg
    if (typeof raw === 'string') {
      try {
        raw = JSON.parse(raw)
      } catch {
        continue
      }
    }
    if (!raw || typeof raw !== 'object') continue
    const o = raw as Record<string, unknown>
    const inner = o.data && typeof o.data === 'object' ? (o.data as Record<string, unknown>) : o
    const type = String(inner.type ?? inner.Type ?? '')
    if (!type) continue
    return {
      type,
      content: eventText(inner.content ?? inner.Content),
      name: inner.name != null ? String(inner.name) : inner.Name != null ? String(inner.Name) : '',
      ok: Boolean(inner.ok ?? inner.OK),
      sessionId: eventText(inner.sessionId ?? inner.SessionID ?? inner.SessionId),
      callId: eventText(inner.callId ?? inner.CallID ?? inner.CallId),
      runId: eventText(inner.runId ?? inner.RunID ?? inner.RunId),
      reason: eventText(inner.reason ?? inner.Reason),
      project: eventText(inner.project ?? inner.Project),
      answerLen: Number(inner.answerLen ?? inner.AnswerLen ?? 0) || 0,
    }
  }
  return null
}

type UiDensity = 'auto' | 'compact' | 'normal' | 'comfortable'

const DENSITY_STORAGE_KEY = 'nc.uiDensity'

function normalizeDensity(id: string): UiDensity {
  switch (String(id || '').toLowerCase()) {
    case 'compact':
    case 'normal':
    case 'comfortable':
      return String(id).toLowerCase() as UiDensity
    default:
      return 'auto'
  }
}

/** Читает сохранённую плотность интерфейса; приватный режим webview — не ошибка. */
function readDensity(): UiDensity {
  try {
    return normalizeDensity(window.localStorage.getItem(DENSITY_STORAGE_KEY) || 'auto')
  } catch {
    return 'auto'
  }
}

/** Сохраняет выбор плотности (переживает перезапуск приложения). */
function storeDensity(next: UiDensity): void {
  try {
    if (next === 'auto') window.localStorage.removeItem(DENSITY_STORAGE_KEY)
    else window.localStorage.setItem(DENSITY_STORAGE_KEY, next)
  } catch {
    /* ignore */
  }
}

// cloneStageLabel — человеческий текст этапа для диалога клонирования.
function cloneStageLabel(p: {phase: string; percent: number; detail: string} | null): string {
  if (!p || !p.phase) return 'Готовлюсь к клонированию…'
  const detail = p.detail ? ` ${p.detail}` : ''
  switch (p.phase) {
    case 'download':
      return `Скачиваю архив GitHub:${detail}`
    case 'unpack':
      return `Распаковываю:${detail}`
    case 'git':
      return `git clone:${detail}`
    case 'open':
      return 'Открываю проект…'
    default:
      return p.detail || 'Клонирую…'
  }
}

function normalizeUiFont(id: string): string {
  switch (String(id || '').toLowerCase()) {
    case 'verdana':
    case 'tahoma':
    case 'arial':
    case 'system':
      return String(id).toLowerCase()
    default:
      return 'default'
  }
}

function normalizeMonoFont(id: string): string {
  switch (String(id || '').toLowerCase()) {
    case 'lucida':
    case 'consolas':
    case 'courier':
    case 'cascadia':
      return String(id).toLowerCase()
    default:
      return 'default'
  }
}

function monoFontStack(id: string): string {
  switch (normalizeMonoFont(id)) {
    case 'lucida':
      return '"Lucida Console", "Lucida Sans Typewriter", monospace'
    case 'consolas':
      return 'Consolas, "Courier New", monospace'
    case 'courier':
      return '"Courier New", Courier, monospace'
    case 'cascadia':
      return '"Cascadia Mono", "Cascadia Code", Consolas, monospace'
    default:
      return 'Menlo, Consolas, "Courier New", monospace'
  }
}

export default function App() {
  const [info, setInfo] = useState({name: 'NotCursor.ai', version: '0.6.3', stage: ''})
  const [usage, setUsage] = useState<UsageSnapshot>(emptyUsage)
  const [welcome, setWelcome] = useState<WelcomeState | null>(null)
  const [toolAsk, setToolAsk] = useState<{sessionId: string; callId: string; name: string; args: string; reason?: string} | null>(null)
  const [showPrices, setShowPrices] = useState(false)
  const [showArchives, setShowArchives] = useState(false)
  const [showAbout, setShowAbout] = useState(false)
  const [archives, setArchives] = useState<ArchiveChat[]>([])
  const [archiveProjectFilter, setArchiveProjectFilter] = useState('')
  const [archiveView, setArchiveView] = useState<ArchiveChat | null>(null)
  const [appDataDir, setAppDataDir] = useState('')
  const [secretsBackend, setSecretsBackend] = useState('')
  const [modelPrices, setModelPrices] = useState<ModelPriceRow[]>([])
  const [pricesLoading, setPricesLoading] = useState(false)
  const [rulesInfo, setRulesInfo] = useState<RulesBundle>({globalDir: '', projectDir: '', global: [], project: []})
  const [rulesDlg, setRulesDlg] = useState<RuleStatus[] | null>(null)
  const [rulesStatusRows, setRulesStatusRows] = useState<RuleStatus[]>([])
  const [shellPath, setShellPath] = useState('')
  const [shellDetected, setShellDetected] = useState('')
  const [shellSaving, setShellSaving] = useState(false)
  const [ruleEdit, setRuleEdit] = useState<{
    path: string
    name: string
    source: string
    text: string
    saving: boolean
    error: string
  } | null>(null)
  const [projectCtx, setProjectCtx] = useState<{x: number; y: number; path: string; name: string; workspace?: boolean} | null>(null)
  const [closeProjectDlg, setCloseProjectDlg] = useState<{path: string; name: string} | null>(null)
  const [projectMenu, setProjectMenu] = useState(false)
  const [menuPos, setMenuPos] = useState<{left: number; top: number} | null>(null)
  const [newProject, setNewProject] = useState<{name: string; parent: string} | null>(null)
  const [newProjectErr, setNewProjectErr] = useState('')
  const [newProjectBusy, setNewProjectBusy] = useState(false)
  // Диалог клонирования: ссылка, куда клонировать, предпросмотр пути и ошибка
  // (в ней перечислены попытки API/SSH/HTTPS, если доступа нет).
  const [cloneDlg, setCloneDlg] = useState<{url: string; parent: string} | null>(null)
  const [cloneTarget, setCloneTarget] = useState('')
  const [cloneErr, setCloneErr] = useState('')
  const [cloneBusy, setCloneBusy] = useState(false)
  // Прогресс клонирования из событий бэкенда: этап + процент + подробность
  // (мегабайты / файлы / проценты git). Без него в диалоге висело «Клонирую…».
  const [cloneProgress, setCloneProgress] = useState<{phase: string; percent: number; detail: string} | null>(null)
  // Диалог рабочего пространства (как .code-workspace в Cursor): имя + список
  // папок. key пуст — создаём новое, иначе правим существующее. Выбор папки у
  // Wails одиночный, поэтому диалог остаётся открытым: «Добавить папку…» можно
  // нажимать сколько нужно, либо бросать папки в окно.
  const [wsDlg, setWsDlg] = useState<{key: string; name: string; roots: string[]; err: string; busy: boolean} | null>(null)
  const cloneGenRef = useRef(0)
  const cloneAbortRef = useRef(false)
  const [pendingCloseChatId, setPendingCloseChatId] = useState<string | null>(null)
  const [projects, setProjects] = useState<Project[]>([])
  const [active, setActive] = useState<Project | null>(null)
  const [files, setFiles] = useState<FileEntry[]>([])
  const [expanded, setExpanded] = useState<Record<string, FileEntry[]>>({})
  const [showTree, setShowTree] = useState(true)
  const [showTerm, setShowTerm] = useState(false)
  const [showSettings, setShowSettings] = useState(false)
  // Settings category quick-nav (sticky pill bar at the top of the panel).
  const [settingsCat, setSettingsCat] = useState<string>('provider')
  // Provider news digest (DeepSeek / Z.AI / OpenRouter / Qwen).
  const [news, setNews] = useState<ProviderNewsPayload | null>(null)
  const [newsBusy, setNewsBusy] = useState(false)
  const [newsError, setNewsError] = useState('')
  const [layout, setLayout] = useState({
    projectsW: 200,
    treeW: 220,
    settingsW: 230,
    terminalH: 160,
    composerH: 150,
    chatMaxW: 0, // 0 = на всю ширину панели чата
  })
  const layoutRef = useRef(layout)
  const [sessions, setSessions] = useState<ChatSessionMeta[]>([])
  const [activeSessionId, setActiveSessionId] = useState('')
  const [itemsBySession, setItemsBySession] = useState<Record<string, ChatItem[]>>({})
  // Чей прогон: сессия → путь проекта. Нужен, чтобы спиннер у проекта не пропадал,
  // когда открыт другой проект (прогон на бэке продолжается).
  const [runProjectBySession, setRunProjectBySession] = useState<Record<string, string>>({})
  // Parallel runs inside one chat session: each run gets a client-generated
  // runId and its own transcript lane. The lane merges into the session
  // transcript when that run finishes.
  const [runLanes, setRunLanes] = useState<Record<string, Record<string, ChatItem[]>>>({})
  const [runOrder, setRunOrder] = useState<Record<string, string[]>>({})
  const [runCountBySession, setRunCountBySession] = useState<Record<string, number>>({})
  // Прогон завершился в проекте: держим галочку у названия, пока человек этот
  // проект не откроет или не запустит в нём новую работу. Иначе при нескольких
  // проектах не видно, где прогон закончился, а где его ещё не начинали.
  const [runDoneByProject, setRunDoneByProject] = useState<Record<string, number>>({})
  // Какие чаты уже получили автоимя: не гоняем генерацию повторно для одного чата.
  const autoTitleRef = useRef<Record<string, boolean>>({})
  // «Занято» — производная от счётчика дорожек, а не отдельная карта: две карты
  // расходились, и чат оставался занятым навсегда. Тогда очередь не уходила
  // («Отправить» молча ничего не делал), а Stop было нечего останавливать.
  const busyBySession = useMemo<Record<string, boolean>>(() => {
    const out: Record<string, boolean> = {}
    for (const [sid, n] of Object.entries(runCountBySession)) {
      if (n > 0) out[sid] = true
    }
    return out
  }, [runCountBySession])
  // Drafts, pending attachments and queued messages are per chat session, so a
  // question typed in project A can never be sent from project B.
  const [drafts, setDrafts] = useState<Record<string, {text: string; atts: PendingAtt[]}>>({})
  // Восстанавливаем неотправленный текст при старте (то, что человек печатал до
  // закрытия приложения) — чтобы перезапуск не «съедал» набранное.
  useEffect(() => {
    void ComposerDrafts().then((m) => {
      const map = (m || {}) as Record<string, string>
      setDrafts((prev) => {
        const next = {...prev}
        for (const [sid, text] of Object.entries(map)) {
          if (text && !next[sid]) next[sid] = {text, atts: []}
        }
        return next
      })
    })
  }, [])
  // Последний дебаунс (400 мс) может не успеть при закрытии — дописываем по beforeunload.
  useEffect(() => {
    const flush = () => {
      for (const [sid, d] of Object.entries(drafts)) {
        if (d && d.text.trim()) void SaveComposerDraft(sid, d.text)
      }
    }
    window.addEventListener('beforeunload', flush)
    return () => window.removeEventListener('beforeunload', flush)
  }, [drafts])
  const [queues, setQueues] = useState<Record<string, QueuedMsg[]>>({})
  const [progressBySession, setProgressBySession] = useState<Record<string, RunProgressInfo>>({})
  const [progressAskedBySession, setProgressAskedBySession] = useState<Record<string, boolean>>({})
  const [runStartedAt, setRunStartedAt] = useState<Record<string, number>>({})
  // Restart banner: why the app (re)started, and whether stale steps were marked.
  const [startupNotice, setStartupNotice] = useState<Record<string, any>>({})
  const [noticeDismissed, setNoticeDismissed] = useState(false)
  const [updateInfo, setUpdateInfo] = useState<Record<string, any> | null>(null)
  const [updateDismissed, setUpdateDismissed] = useState(false)
  const [updatePhase, setUpdatePhase] = useState<'idle' | 'downloading' | 'installing'>('idle')
  const [updateProgress, setUpdateProgress] = useState<{done: number; total: number}>({done: 0, total: 0})
  const [updateError, setUpdateError] = useState('')
  // Результат ручной проверки: отдельная строка, чтобы «Проверить обновления» не
  // выглядела кнопкой без реакции — раньше ответ «обновлений нет» тонул в nc-help.
  const [updateChecking, setUpdateChecking] = useState(false)
  const [updateStatus, setUpdateStatus] = useState('')
  const [updateStatusOk, setUpdateStatusOk] = useState(false)
  const [localBuildHash, setLocalBuildHash] = useState('')
  // Источник обновлений (Settings → Обновления): GitHub или своё зеркало.
  const [updateMirrorOn, setUpdateMirrorOn] = useState(false)
  const [updateMirrorUrl, setUpdateMirrorUrl] = useState('')
  const [updateMirrorToken, setUpdateMirrorToken] = useState('')
  const [updateMirrorHasToken, setUpdateMirrorHasToken] = useState(false)
  // Откуда пришла последняя проверка обновлений и почему не с зеркала —
  // иначе фолбэк на GitHub не виден (Settings → Обновления).
  const [updateCheckSource, setUpdateCheckSource] = useState('')
  const [updateMirrorError, setUpdateMirrorError] = useState('')
  const updatePercent =
    updateProgress.total > 0
      ? Math.min(100, Math.round((updateProgress.done / updateProgress.total) * 100))
      : 0
  const [interruptedSeen, setInterruptedSeen] = useState(false)
  const [dragOver, setDragOver] = useState(false)
  const [retryVisible, setRetryVisible] = useState(false)
  const [editingTabId, setEditingTabId] = useState('')
  const [editingTitle, setEditingTitle] = useState('')
  const [activeProvider, setActiveProvider] = useState<ProviderId>('deepseek')
  const activeProviderRef = useRef<ProviderId>('deepseek')
  activeProviderRef.current = activeProvider
  const activeProjectRef = useRef<Project | null>(null)
  activeProjectRef.current = active
  // Переключение проекта/чата для обработчика agent:event: он регистрируется один
  // раз и захватывает замыкание первого рендера, поэтому напрямую звать функции
  // нельзя — они бы видели устаревшее состояние. Отсюда ref-обёртки.
  const openProjectRef = useRef<(path: string) => Promise<void>>(async () => {})
  const switchSessionRef = useRef<(id: string) => Promise<void>>(async () => {})
  const createSessionRef = useRef<() => Promise<string>>(async () => '')
  const restoreChatRef = useRef<(p: string) => Promise<void>>(async () => {})
  openProjectRef.current = openProject
  switchSessionRef.current = switchSession
  createSessionRef.current = createSession
  restoreChatRef.current = restoreChat
  const [deepseekKey, setDeepseekKey] = useState('')
  const [zaiKey, setZaiKey] = useState('')
  const [openrouterKey, setOpenrouterKey] = useState('')
  const [qwenKey, setQwenKey] = useState('')
  const [kimiKey, setKimiKey] = useState('')
  const [yandexKey, setYandexKey] = useState('')
  const [localKey, setLocalKey] = useState('')
  const [deepseekModel, setDeepseekModel] = useState('deepseek-flash')
  const [deepseekModels, setDeepseekModels] = useState<string[]>([...DEEPSEEK_MODELS])
  const [deepseekModelLabels, setDeepseekModelLabels] = useState<Record<string, string>>({})
  // Per-provider "Refresh models" outcome (provider key → one readable line).
  // The ref mirrors the state so the header hint can read it in the same tick.
  const [modelsNotes, setModelsNotes] = useState<Record<string, string>>({})
  const modelsNotesRef = useRef<Record<string, string>>({})
  // Which provider's «Refresh models» button is in flight (provider key → true):
  // the click must look alive even when the answer text repeats the previous one.
  const [modelsBusy, setModelsBusy] = useState<Record<string, boolean>>({})
  const [zaiModel, setZaiModel] = useState('glm-4.7-flash')
  const [openrouterModel, setOpenrouterModel] = useState('qwen/qwen3-coder-flash:floor')
  const [qwenModel, setQwenModel] = useState('qwen-plus')
  const [qwenEndpoint, setQwenEndpoint] = useState<'intl' | 'cn' | 'token-plan'>('intl')
  const [kimiModel, setKimiModel] = useState('kimi-k3.1-pro')
  const [kimiModels, setKimiModels] = useState<string[]>([...KIMI_MODELS_FALLBACK])
  const [kimiModelLabels, setKimiModelLabels] = useState<Record<string, string>>({})
  const [yandexModel, setYandexModel] = useState('yandexgpt')
  const [yandexFolderId, setYandexFolderId] = useState('')
  const [localModel, setLocalModel] = useState('')
  const [localBaseUrl, setLocalBaseUrl] = useState(LOCAL_BASE_DEFAULT)
  const [localModels, setLocalModels] = useState<string[]>([])
  const [localEndpoints, setLocalEndpoints] = useState<LocalEndpointRow[]>([])
  const [localEpName, setLocalEpName] = useState('Custom')
  const [localHealth, setLocalHealth] = useState<{
    level: string
    label: string
    detail: string
    kind: string
  } | null>(null)
  const localHealthTimer = useRef<number | null>(null)
  const [zaiEndpoint, setZaiEndpoint] = useState<ZaiEndpointId>('paas')
  const [zaiModels, setZaiModels] = useState<string[]>([...ZAI_MODELS_FALLBACK])
  const [openrouterModels, setOpenrouterModels] = useState<string[]>([...OPENROUTER_MODELS_FALLBACK])
  // Category buckets from the provider catalog (OpenRouter): the Settings list
  // renders them as optgroups, and the filter narrows the list to one group.
  const [openrouterGroups, setOpenrouterGroups] = useState<CatalogGroup[]>([])
  const [openrouterTools, setOpenrouterTools] = useState<Record<string, boolean>>({})
  const [openrouterCategories, setOpenrouterCategories] = useState<Record<string, string>>({})
  const [orCategoryFilter, setOrCategoryFilter] = useState<string>('all')
  const [qwenModels, setQwenModels] = useState<string[]>([...QWEN_MODELS_FALLBACK])
  const [yandexModels, setYandexModels] = useState<string[]>([...YANDEX_MODELS_FALLBACK])
  const [zaiBalance, setZaiBalance] = useState<{ok: boolean; availableUsd: number; detail: string; source: string} | null>(null)
  const [orBalance, setOrBalance] = useState<{ok: boolean; availableUsd: number; detail: string; source: string} | null>(null)
  const [dsBalance, setDsBalance] = useState<{
    ok: boolean
    availableUsd: number
    grantedUsd: number
    toppedUpUsd: number
    currency: string
    balances: BalanceWallet[]
    detail: string
    source: string
  } | null>(null)
  const [kimiBalance, setKimiBalance] = useState<{
    ok: boolean
    availableUsd: number
    voucherUsd: number
    cashUsd: number
    detail: string
    source: string
  } | null>(null)
  const [autoModels, setAutoModels] = useState(true)
  // Резервный провайдер: используется один раз, когда основной упёрся в
  // длинный лимит (429) или перегружен. Пусто — резерва нет.
  const [fallbackProvider, setFallbackProvider] = useState('')
  const [fallbackModel, setFallbackModel] = useState('')
  // End-of-run chime: on by default, the clip is embedded in the binary.
  const [endSound, setEndSound] = useState(true)
  const endSoundRef = useRef(true)
  const chimeRef = useRef<HTMLAudioElement | null>(null)
  const askSoundRef = useRef<HTMLAudioElement | null>(null)
  useEffect(() => {
    endSoundRef.current = endSound
  }, [endSound])
  const [localLite, setLocalLite] = useState(false)
  const [localSkipRules, setLocalSkipRules] = useState(false)
  const [ctxUsage, setCtxUsage] = useState<{used: number; limit: number} | null>(null)
  const [toolConfirm, setToolConfirm] = useState(true)
  const [planMode, setPlanMode] = useState(false)
  const [newsAI, setNewsAI] = useState(false)
  /** Записи, для которых ИИ-анализ запрошен вручную и ещё не вернулся. */
  const [newsPending, setNewsPending] = useState<Set<string>>(() => new Set())
  const [newsAnalysisOpen, setNewsAnalysisOpen] = useState<Set<string>>(() => new Set())
  const [subagentsEnabled, setSubagentsEnabled] = useState(false)
  const [subagentsMaxSteps, setSubagentsMaxSteps] = useState(12)
  const [subagentsAllowWrite, setSubagentsAllowWrite] = useState(false)
  const [subagentsMaxPerRun, setSubagentsMaxPerRun] = useState(3)
  const [subagentsParallel, setSubagentsParallel] = useState(1)
  const [mcpServers, setMcpServers] = useState<Array<Record<string, any>>>([])
  // Адрес для добавления hosted-сервера (transport=http) в Settings → MCP.
  const [mcpNewUrl, setMcpNewUrl] = useState('')
  // Итог OAuth-входа: id сервера → сообщение (ошибка или «подключено»).
  const [mcpAuthMsg, setMcpAuthMsg] = useState<Record<string, string>>({})
  // Git-хостинги для тула create_project (имя → тип/адреса/владелец).
  const [gitHosts, setGitHosts] = useState<Array<Record<string, any>>>([])
  const [gitMsg, setGitMsg] = useState('')
  const updateGitHost = (idx: number, patch: Record<string, any>) => {
    setGitHosts((list) => list.map((h, i) => (i === idx ? { ...h, ...patch } : h)))
  }
  const [mcpStatuses, setMcpStatuses] = useState<Array<Record<string, any>>>([])
  const [mcpPresets, setMcpPresets] = useState<Array<Record<string, any>>>([])
  // ✓ у пресета: сервер установлен и реально работает (state=running), иначе ↓.
  const mcpPresetMark = (id: string): {ok: boolean} => {
    const installed = asList(mcpServers).some((s) => String(s.id) === id)
    const st = asList(mcpStatuses).find((x) => String(x.id) === id) || {}
    return {ok: installed && String(st.state || '') === 'running'}
  }
  const [mcpBusy, setMcpBusy] = useState('')
  const [mcpNote, setMcpNote] = useState('')
  const [todosBySession, setTodosBySession] = useState<Record<string, TodoItem[]>>({})
  // Скрытые блоки ToDo: sessionId → набор id, который человек убрал из чата.
  const [todosHidden, setTodosHidden] = useState<Record<string, string>>({})
  const [todoCtx, setTodoCtx] = useState<{x: number; y: number; id?: string} | null>(null)
  // ПКМ по выделенному тексту сообщения → «Цитировать» в поле ввода.
  const [quoteCtx, setQuoteCtx] = useState<{x: number; y: number; text: string; sid: string} | null>(null)
  // Место в ленте, куда «уезжает» завершённый план задач (индекс элемента чата).
  const [todosFlowAnchor, setTodosFlowAnchor] = useState<Record<string, number>>({})
  const [editor, setEditor] = useState<EditorState | null>(null)
  const [askAnswer, setAskAnswer] = useState('')
  const [deepseekPeak, setDeepseekPeak] = useState<{peak: boolean; tooltip: string}>({peak: false, tooltip: ''})
  const [maxSteps, setMaxSteps] = useState(120)
  const [maxCostUSD, setMaxCostUSD] = useState(0)
  const [warnSteps, setWarnSteps] = useState(120)
  // Пояснения агента: auto — только значимые находки, always — каждый шаг, never — только результат.
  const [narration, setNarration] = useState<'auto' | 'always' | 'never'>('auto')
  // Веб-поиск и загрузка страниц: по умолчанию DuckDuckGo, DeepSeek включается явно.
  const [webTools, setWebTools] = useState<'auto' | 'deepseek' | 'duckduckgo'>('duckduckgo')
  const [stallMinutes, setStallMinutes] = useState(10)
  const [stallOff, setStallOff] = useState(false)
  // Сеть (Settings → Network): протокол к провайдерам, повторы и диагностика.
  const [httpProtocol, setHttpProtocol] = useState<'auto' | 'http11'>('auto')
  const [http2PingSec, setHttp2PingSec] = useState(20)
  const [egressOn, setEgressOn] = useState(false)
  const [egressEndpoint, setEgressEndpoint] = useState('')
  const [egressToken, setEgressToken] = useState('')
  const [egressHasToken, setEgressHasToken] = useState(false)
  const [egressExtraHosts, setEgressExtraHosts] = useState('')
  const [egressActive, setEgressActive] = useState(false)
  const [egressProbe, setEgressProbe] = useState('')
  const [retryCount, setRetryCount] = useState(3)
  const [retryBudgetSec, setRetryBudgetSec] = useState(180)
  const [netDrops, setNetDrops] = useState(0)
  const [netLastDrop, setNetLastDrop] = useState('')
  const [netLastDropAt, setNetLastDropAt] = useState('')
  const unlimitedSteps = maxSteps < 0
  const [deepseekKeySet, setDeepseekKeySet] = useState(false)
  const [zaiKeySet, setZaiKeySet] = useState(false)
  const [openrouterKeySet, setOpenrouterKeySet] = useState(false)
  const [qwenKeySet, setQwenKeySet] = useState(false)
  const [kimiKeySet, setKimiKeySet] = useState(false)
  const [yandexKeySet, setYandexKeySet] = useState(false)
  const [localKeySet, setLocalKeySet] = useState(false)
  const [theme, setTheme] = useState<'dark' | 'light'>('dark')
  const [uiFont, setUiFont] = useState('default')
  // Плотность интерфейса: 'auto' считает масштаб от ширины окна (13–16" плотнее,
  // большой монитор — как раньше), остальные режимы фиксируют масштаб руками.
  // Живёт в localStorage: это вкус конкретного экрана, синхронизировать между
  // машинами нечего.
  const [density, setDensity] = useState<UiDensity>(() => readDensity())
  const [monoFont, setMonoFont] = useState('default')
  const [termCmd, setTermCmd] = useState('')
  const [chatFindOpen, setChatFindOpen] = useState(false)
  const [chatFindQuery, setChatFindQuery] = useState('')
  const [chatFindIndex, setChatFindIndex] = useState(0)
  const [chatFindCount, setChatFindCount] = useState(0)
  const [modelsRefreshing, setModelsRefreshing] = useState(false)
  const [modelsRefreshHint, setModelsRefreshHint] = useState('')
  const chatRef = useRef<HTMLDivElement>(null)
  // Следуем за низом ленты только пока пользователь у низа: иначе чтение
  // выше «дёргалось» вниз на каждом новом чанке ответа.
  const stickToBottomRef = useRef(true)
  // Идёт программный «плавный скролл вниз»: во время анимации не показываем
  // кнопку заново (иначе она мигнёт, пока scrollTop ещё далеко от низа).
  const smoothScrollRef = useRef(false)
  // Прошлое значение busy для доскролла: нужен переход true→false, чтобы
  // «довести» ленту до низа в конце ответа (отдельно от persist на 29xx).
  const scrollPrevBusyRef = useRef(false)
  // Кнопка «к последнему сообщению»: видна, когда пользователь ушёл вверх по
  // ленте; точка-индикатор — когда внизу появилось новое сообщение.
  const [showScrollDown, setShowScrollDown] = useState(false)
  const [scrollDownHasNew, setScrollDownHasNew] = useState(false)
  const chatFindInputRef = useRef<HTMLInputElement>(null)
  const composerRef = useRef<HTMLTextAreaElement>(null)
  const draftSaveTimerRef = useRef<number | undefined>(undefined)
  const chatFindOpenRef = useRef(false)
  const chatFindRunAt = useRef(0)
  const chatFindHitsRef = useRef<ChatFindHit[]>([])
  const chatFindIndexRef = useRef(0)
  const chatFindQueryDebounced = useRef('')
  const termRef = useRef<HTMLDivElement>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const xtermRef = useRef<Terminal | null>(null)
  const fitRef = useRef<FitAddon | null>(null)
  const assistantBuf = useRef<Record<string, string>>({})
  const finishedRunKeysRef = useRef<Set<string>>(new Set())
  const activeSessionRef = useRef('')
  const restoreRetryRef = useRef(0)
  const noticeQueueRef = useRef<string[]>([])
  // Куда вернуть пользователя после ответа на вопрос агента (tool_ask из
  // другого проекта/чата переключает на себя — после ответа возвращаем назад).
  const askReturnRef = useRef<{project: string; session: string} | null>(null)
  const returnAfterAsk = useCallback(() => {
    const back = askReturnRef.current
    askReturnRef.current = null
    if (!back || !back.session) return
    const curProject = activeProjectRef.current?.path || ''
    if (back.session === activeSessionRef.current && back.project === curProject) return
    void (async () => {
      try {
        if (back.project && back.project !== curProject) await openProjectRef.current(back.project)
        await switchSessionRef.current(back.session)
      } catch { /* возврат не критичен */ }
    })()
  }, [])
  const lastRequestRef = useRef<{text: string; atts: PendingAtt[]} | null>(null)
  const lastModelRef = useRef<Record<string, string>>({})
  const busyBySessionRef = useRef<Record<string, boolean>>({})
  // registeredRunsRef: runId, о которых фронт уже знает (завёл дорожку). Нужен,
  // чтобы setRunLaneItems не заводил дубликат, когда событие пришло раньше, чем
  // useEffect доcинхронил состояние — иначе «Stop» гаснет или дорожка двоится.
  const registeredRunsRef = useRef<Record<string, boolean>>({})
  // finishedAtRef: когда по сессии последний раз приходил done/error. Нужен
  // watchdog'у, чтобы не «воскрешать» busy сразу после штатного завершения:
  // ActiveRuns ещё мгновение отдаёт сессию, и раньше это давало ложную запись
  // «сигнал о завершении не дошёл» после КАЖДОГО ответа.
  const finishedAtRef = useRef<Record<string, number>>({})
  const queuesRef = useRef<Record<string, QueuedMsg[]>>({})
  const itemsBySessionRef = useRef<Record<string, ChatItem[]>>({})
  const runLanesRef = useRef<Record<string, Record<string, ChatItem[]>>>({})

  /**
   * Сохраняет транскрипт чата на диск. Элементы берём только по ключу сессии из
   * itemsBySessionRef: пара «сессия → её элементы» всегда из одного источника.
   * Если передавать элементы «со стороны» (как делал restoreChat, смешивая
   * ListChatSessions одного проекта с LoadChat другого), транскрипт одного проекта
   * уезжает в чат другого и при автосохранении затирает его.
   */
  const persistSession = useCallback((sessionId: string) => {
    if (!sessionId) return Promise.resolve()
    const list = itemsBySessionRef.current[sessionId]
    if (!list || list.length === 0) return Promise.resolve()
    return SaveChatSession(sessionId, JSON.stringify(shrinkItemsForStorage(list))).catch(() => undefined)
  }, [])
  // Сколько последних элементов ленты рендерим: очень длинные чаты (мегабайты
  // текста/картинок) иначе создают тысячи DOM-узлов и подвешивают WebView2.
  const [chatRenderWindow, setChatRenderWindow] = useState(400)
  const progressAskedRef = useRef<Record<string, boolean>>({})
  // lastOutputAt: when this session last produced a visible answer (delta/done).
  // silentNoticeRef: one "still working" card per silent stretch.
  const lastOutputAtRef = useRef<Record<string, number>>({})
  const silentNoticeRef = useRef<Record<string, boolean>>({})
  // reasoningStartAt: when the streaming reasoning block of a session began, so
  // the transcript can say "Думал 8 с" instead of just "Размышления".
  const reasoningStartRef = useRef<Record<string, number>>({})
  const projectMenuRef = useRef<HTMLDivElement | null>(null)
  const runAgentRef = useRef<(
    sid: string,
    text: string,
    atts: PendingAtt[],
    skipUserMessage?: boolean,
    force?: boolean,
  ) => Promise<RunStartResult>>(async () => 'invalid')
  const reconcileRunsRef = useRef<(sid: string) => Promise<boolean>>(async () => false)
  const [statusTick, setStatusTick] = useState(0)
  // "Развернуть всё / Свернуть всё" applies to every activity block at once.
  const [expandSignal, setExpandSignal] = useState<ExpandSignal>({open: false, n: 0})
  const [allBlocksOpen, setAllBlocksOpen] = useState(false)

  const model =
    activeProvider === 'zai'
      ? zaiModel
      : activeProvider === 'openrouter'
        ? openrouterModel
        : activeProvider === 'qwen'
          ? qwenModel
          : activeProvider === 'kimi'
            ? kimiModel
            : activeProvider === 'yandex'
              ? yandexModel
              : isLocalProvider(activeProvider)
                ? localModel
                : deepseekModel
  const keySet =
    activeProvider === 'zai'
      ? zaiKeySet
      : activeProvider === 'openrouter'
        ? openrouterKeySet
        : activeProvider === 'qwen'
          ? qwenKeySet
          : activeProvider === 'kimi'
            ? kimiKeySet
            : activeProvider === 'yandex'
              ? Boolean(yandexKeySet && yandexFolderId.trim())
              : isLocalProvider(activeProvider)
                ? Boolean(localBaseUrl.trim() && localModel.trim())
                : deepseekKeySet
  const providerLabel = providerLabelOf(activeProvider)
  // Варианты резерва: те же провайдеры, что в «Active», кроме активного —
  // одинаковый провайдер в резерв не ставится (app.go).
  const fallbackChoices = [
    { id: 'deepseek', label: 'DeepSeek' },
    { id: 'zai', label: 'Z.ai (GLM)' },
    { id: 'openrouter', label: 'OpenRouter' },
    { id: 'qwen', label: 'Qwen (DashScope)' },
    { id: 'kimi', label: 'Kimi (Moonshot)' },
    { id: 'yandex', label: 'Yandex AI Studio' },
    ...localEndpoints.map((ep) => ({ id: `local:${ep.id}`, label: `Custom: ${ep.name}` })),
  ].filter((p) => p.id !== activeProvider)
  const showBalance = activeProvider === 'zai' || activeProvider === 'openrouter' || activeProvider === 'deepseek' || activeProvider === 'kimi'
  const providerReadyLabel =
    isLocalProvider(activeProvider)
      ? keySet
        ? 'Custom ready'
        : localModel.trim()
          ? 'Custom: set Base URL'
          : 'Custom: set model'
      : activeProvider === 'yandex'
        ? yandexKeySet && yandexFolderId.trim()
          ? 'Yandex ready'
          : yandexKeySet
            ? 'Yandex: set folder id'
            : 'no Yandex key'
        : keySet
          ? `${providerLabel} key OK`
          : `no ${providerLabel} key`

  const baseItems = asList(activeSessionId ? itemsBySession[activeSessionId] : undefined)
  const laneIds = activeSessionId ? asList(runOrder[activeSessionId]) : []
  const laneItems = useMemo(
    () => laneIds.flatMap((id) => asList(runLanes[activeSessionId]?.[id])),
    [activeSessionId, runOrder, runLanes],
  )
  const items = useMemo(() => [...baseItems, ...laneItems], [baseItems, laneItems])
  const busy = Boolean(activeSessionId && busyBySession[activeSessionId])
  // Иконка программы: анимируем, пока в приложении идёт хоть один прогон.
  const anyRunActive = Object.values(busyBySession).some(Boolean)
  // Everything the composer shows is bound to the active chat session: question
  // text, attachments, queue and todo list never leak into another project.
  const draft = activeSessionId ? drafts[activeSessionId] : undefined
  const input = draft?.text ?? ''
  const pendingAtts = asList(draft?.atts)
  const queue = asList(activeSessionId ? queues[activeSessionId] : undefined)
  const queueCount = queue.length
  const todos = asList(activeSessionId ? todosBySession[activeSessionId] : undefined)
  // Скрытие ToDo: человек убрал блок из чата, запоминаем набор id. Пока набор
  // тот же — не показываем (статусы могут меняться, блок не должен всплывать);
  // новый план агента (другие id) показывается сам.
  const todosVisible = todos.length > 0 && (!activeSessionId || todosHidden[activeSessionId] !== todoSetKey(todos))
  const todoCtxItem = todoCtx?.id ? todos.find((t) => t.id === todoCtx.id) : undefined
  const statusText = busy
    ? queueCount > 0 ? `думает… · очередь ${queueCount}` : 'думает…'
    : queueCount > 0 ? `в очереди: ${queueCount}` : ''
  const {total: rulesTotal, applied: rulesApplied} = rulesCounts(rulesInfo)

  // Пока прогон идёт и в плане остались открытые пункты, панель плана
  // закреплена внизу ленты. Как только все пункты закрыты (или прогон
  // закончился), план занимает место в потоке на момент закрытия и дальше
  // скроллится с текстом — выполненный список не висит в самом низу окна.
  const todosClosed = todos.length > 0
    && !todos.some((t) => t.status !== 'completed' && t.status !== 'cancelled')
  const todosBusyRef = useRef(false)
  const todosClosedRef = useRef(false)
  useEffect(() => {
    if (!activeSessionId) return
    const wasBusy = todosBusyRef.current
    const wasClosed = todosClosedRef.current
    todosBusyRef.current = busy
    todosClosedRef.current = todosClosed
    const pin = (at: number) => {
      setTodosFlowAnchor((prev) => (prev[activeSessionId] !== undefined
        ? prev
        : {...prev, [activeSessionId]: at}))
    }
    const unpin = () => {
      setTodosFlowAnchor((prev) => {
        if (prev[activeSessionId] === undefined) return prev
        const next = {...prev}
        delete next[activeSessionId]
        return next
      })
    }
    // Закрытый план встаёт в поток сразу: иначе список 7/7 продолжает висеть
    // внизу, пока агент ещё пишет ответ.
    if (todosClosed) {
      pin(items.length)
      return
    }
    // Новый прогон или план снова открыт — прежнее место не подходит.
    if ((busy && !wasBusy) || wasClosed) {
      unpin()
      return
    }
    if (wasBusy && !busy) pin(items.length)
  }, [busy, todosClosed, activeSessionId, items.length])

  const todoFlowAt = todosVisible && activeSessionId && (!busy || todosClosed)
    ? todosFlowAnchor[activeSessionId]
    : undefined

  // ПКМ по блоку ToDo: убрать пункт, выполненные или весь план из чата.
  function openTodoCtx(e: ReactMouseEvent, id?: string) {
    e.preventDefault()
    e.stopPropagation()
    setTodoCtx({x: e.clientX, y: e.clientY, id})
  }

  // ПКМ по выделенному тексту сообщения → «Цитировать».
  function openQuoteCtx(e: ReactMouseEvent) {
    const sel = window.getSelection()
    const text = (sel ? sel.toString() : '').trim()
    if (!text) return
    const sid = activeSessionRef.current
    if (!sid) return
    e.preventDefault()
    e.stopPropagation()
    setQuoteCtx({x: e.clientX, y: e.clientY, text, sid})
  }

  function doQuote() {
    if (!quoteCtx) return
    const quoted = quoteCtx.text.split('\n').map((line) => `> ${line}`).join('\n')
    const cur = input
    setInput((cur ? cur + '\n\n' : '') + quoted + '\n\n', quoteCtx.sid)
    setQuoteCtx(null)
    window.setTimeout(() => composerRef.current?.focus(), 0)
  }

  function hideTodosFromChat() {
    if (!activeSessionId) return
    setTodosHidden((prev) => ({...prev, [activeSessionId]: todoSetKey(todos)}))
  }

  function setTodosForActive(rows: unknown) {
    const sid = activeSessionRef.current
    if (!sid) return
    const list = todoPanelFromRows(rows)
    setTodosBySession((prev) => ({...prev, [sid]: list}))
  }

  async function removeTodoItem(id: string) {
    try {
      setTodosForActive(await RemoveTodos([id]))
    } catch {
      /* список уже мог быть очищен агентом — молча оставляем как есть */
    }
  }

  async function clearTodos(completedOnly: boolean) {
    try {
      setTodosForActive(await ClearTodos(completedOnly))
    } catch {
      /* ignore */
    }
  }

  // Своя модель чата: сохраняется в сессии и действует только на этот чат.
  const activeChatModel = asList(sessions).find((s) => s.id === activeSessionId)?.model || ''
  const activeChatProvider = asList(sessions).find((s) => s.id === activeSessionId)?.providerId || ''
  const chatProvider = activeChatProvider || activeProvider
  // Разбивка правил: что применено всегда, что подключилось к этому запросу,
  // что лежит в каталоге, а что не отдаём модели.
  async function openRulesBreakdown() {
    try {
      const list = await CursorRulesStatus(lastUserHint())
      setRulesDlg(asList(list as RuleStatus[]))
      setRulesStatusRows(asList(list as RuleStatus[]))
    } catch {
      setRulesDlg([])
    }
  }

  async function saveChatModel(next: string) {
    const sid = activeSessionRef.current
    if (!sid) return
    try {
      await SetSessionModel(sid, next)
      setSessions((prev) => prev.map((s) => (s.id === sid ? {...s, model: next} : s)))
    } catch {
      /* ignore */
    }
  }

  function toggleNewsAnalysis(id: string) {
    const willOpen = !newsAnalysisOpen.has(id)
    setNewsAnalysisOpen((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
    if (!willOpen) return
    // Прочитали анализ — гасим зелёную подсветку «новое» сразу и запоминаем
    // отметку на бэкенде, чтобы она не вернулась после перезапуска.
    setNews((prev) => {
      if (!prev) return prev
      let changed = false
      const items = prev.items.map((it) => {
        if (it.id !== id || it.seen) return it
        changed = true
        return {...it, seen: true}
      })
      return changed ? {...prev, items} : prev
    })
    void MarkProviderNewsItemSeen(id).catch(() => undefined)
  }

  /**
   * Кнопка «… ИИ» у записи без готового анализа: запрашиваем его вручную. Так
   * закрывается дыра, когда при обновлении дайджеста анализ не сложился (обрыв
   * провайдера, лимит в 6 записей, перезапуск на обновлении) — раньше кнопки у
   * такой записи не было вовсе, и понять причину было нельзя.
   */
  async function requestNewsAnalysis(id: string) {
    if (newsPending.has(id)) return
    setNewsPending((prev) => new Set(prev).add(id))
    setNewsError('')
    try {
      const fresh = await AnalyzeProviderNewsItem(id)
      if (fresh) setNews(fresh)
      // Открываем готовый вывод и сразу помечаем запись прочитанной.
      toggleNewsAnalysis(id)
    } catch (e) {
      setNewsError(`ИИ-анализ не получился: ${e instanceof Error ? e.message : String(e)}`)
    } finally {
      setNewsPending((prev) => {
        const next = new Set(prev)
        next.delete(id)
        return next
      })
    }
  }

  async function saveChatProvider(next: string) {
    const sid = activeSessionRef.current
    if (!sid) return
    try {
      await SetSessionProvider(sid, next)
      setSessions((prev) => prev.map((s) => (s.id === sid ? {...s, providerId: next} : s)))
    } catch {
      /* ignore */
    }
  }
  // Якорь ToDo может стоять в самом конце витка (план закрылся последним шагом,
  // а то и после ответа). Тогда финальный ответ оказывается в «голове», и его
  // нельзя прятать в «Промежуточные результаты» — иначе ответа в ленте не видно.
  const todoAt = typeof todoFlowAt === 'number' ? Math.min(todoFlowAt, items.length) : -1
  // Ограничиваем число рендеримых сообщений: очень длинные чаты иначе создают
  // тысячи DOM-узлов и подвешивают WebView2. Полная история остаётся на диске;
  // лишнее можно догрузить кнопкой «Показать раньше».
  const hiddenItems = Math.max(0, items.length - chatRenderWindow)
  const displayRows = useMemo(() => {
    const start = Math.max(0, items.length - chatRenderWindow)
    const list = start > 0 ? items.slice(start) : items
    const tAt = todoAt >= start ? todoAt - start : -1
    const tail = tAt >= 0 ? list.slice(tAt) : []
    const tailHasAnswer = tail.some((it) => it.kind === 'assistant' && String(it.content || '').trim() !== '')
    if (tAt < 0) return buildDisplayRows(list, !busy, true, busy)
    return [
      ...buildDisplayRows(list.slice(0, tAt), true, !tailHasAnswer),
      {key: '__todos', kind: 'todos'} as DisplayRow,
      ...rekeyRows(buildDisplayRows(tail, !busy, true, busy), 'tail-'),
    ]
  }, [items, busy, todoAt, chatRenderWindow])

  const setInput = useCallback((value: string, sid = activeSessionRef.current) => {
    if (!sid) return
    setDrafts((prev) => ({...prev, [sid]: {text: value, atts: prev[sid]?.atts ?? []}}))
    // Автосохранение неотправленного текста: закрытие/перезапуск приложения не
    // должно терять набранное (инцидент 13.10.2026).
    if (draftSaveTimerRef.current) window.clearTimeout(draftSaveTimerRef.current)
    draftSaveTimerRef.current = window.setTimeout(() => {
      void SaveComposerDraft(sid, value)
    }, 400)
  }, [])
  const setPendingAtts = useCallback((
    updater: PendingAtt[] | ((prev: PendingAtt[]) => PendingAtt[]),
    sid = activeSessionRef.current,
  ) => {
    if (!sid) return
    setDrafts((prev) => {
      const cur = prev[sid] || {text: '', atts: []}
      const atts = typeof updater === 'function' ? updater(cur.atts) : updater
      return {...prev, [sid]: {...cur, atts}}
    })
  }, [])
  const setQueue = useCallback((
    updater: QueuedMsg[] | ((prev: QueuedMsg[]) => QueuedMsg[]),
    sid = activeSessionRef.current,
  ) => {
    if (!sid) return
    setQueues((prev) => {
      const cur = prev[sid] || []
      const next = typeof updater === 'function' ? updater(cur) : updater
      return {...prev, [sid]: next}
    })
  }, [])

  // Only the *active* chat can run: the backend agent loop works on the active
  // session, so a question queued in project A waits until A is opened again —
  // it is never fired into whatever project happens to be in front.
  const flushQueue = useCallback(async (sid: string) => {
    if (!sid || sid !== activeSessionRef.current) return false
    const first = asList(queuesRef.current[sid])[0]
    if (!first) return false
    const res = await runAgentRef.current(sid, first.text, first.atts)
    if (res === 'started') {
      setQueues((prev) => ({
        ...prev,
        [sid]: asList(prev[sid]).filter((q) => q.id !== first.id),
      }))
      return true
    }
    if (res === 'busy') {
      // «Занято» на экране может быть остатком потерянного события завершения:
      // сверяемся с бэкендом, чтобы очередь не стояла из-за фантомного прогона.
      void reconcileRunsRef.current(sid)
      return false
    }
    // 'error'/'invalid': the question is already visible in the transcript with
    // an error and a Retry button, so consume it from the pending queue instead
    // of retrying it in a loop.
    setQueues((prev) => ({
      ...prev,
      [sid]: asList(prev[sid]).filter((q) => q.id !== first.id),
    }))
    return true
  }, [])

  // Plays the embedded end-of-run chime (settings item "Звук в конце работы").
  const playEndSound = useCallback(() => {
    if (!endSoundRef.current) return
    const audio = chimeRef.current
    if (!audio) return
    try {
      audio.currentTime = 0
      void audio.play()?.catch(() => undefined)
    } catch { /* автовоспроизведение запрещено — работе агента не мешаем */ }
  }, [])

  // Chime means "everything is finished": play it only when no other chat is
  // still running and nothing is waiting in a queue. Otherwise it fires for one
  // chat while another chat (or a queued follow-up) keeps working — exactly the
  // "sound, but the app is still busy" confusion.
  const noWorkLeft = useCallback((finishedSid: string) => {
    const busyElsewhere = Object.entries(busyBySessionRef.current)
      .some(([id, isBusy]) => Boolean(isBusy) && id !== finishedSid)
    if (busyElsewhere) return false
    return !Object.values(queuesRef.current).some((q) => asList(q).length > 0)
  }, [])

  // Load the clip once: it is embedded in the binary (works on macOS and Windows).
  useEffect(() => {
    let alive = true
    GetEndSound()
      .then((url) => {
        if (!alive || !url) return
        const audio = new Audio(url)
        audio.preload = 'auto'
        chimeRef.current = audio
      })
      .catch(() => undefined)
    return () => { alive = false }
  }, [])

  // Attention pop: a big soap bubble bursting. Played whenever the app asks a
  // question — tool approval, an out-of-project change, ask_user, or the close
  // confirmation — so a blocking prompt never waits silently in the background.
  const playAskSound = useCallback(() => {
    const audio = askSoundRef.current
    if (!audio) return
    try {
      audio.currentTime = 0
      void audio.play()?.catch(() => undefined)
    } catch { /* автовоспроизведение запрещено — вопрос всё равно на экране */ }
  }, [])

  // Load the attention clip once (embedded in the binary, same as the chime).
  useEffect(() => {
    let alive = true
    GetAskSound()
      .then((url) => {
        if (!alive || !url) return
        const audio = new Audio(url)
        audio.preload = 'auto'
        askSoundRef.current = audio
      })
      .catch(() => undefined)
    return () => { alive = false }
  }, [])

  // Every fresh question modal (ask_user or a tool approval) gets one pop.
  useEffect(() => {
    if (toolAsk) playAskSound()
  }, [toolAsk, playAskSound])

  // Shared "run is over" cleanup. A run may finish for a project that is not on
  // screen any more — then the transcript is saved right away, from that chat's
  // own project (backend resolves the owner), so the answer is never lost.
  useEffect(() => {
    busyBySessionRef.current = busyBySession
  }, [busyBySession])
  useEffect(() => {
    queuesRef.current = queues
  }, [queues])
  useEffect(() => {
    itemsBySessionRef.current = itemsBySession
  }, [itemsBySession])

  useEffect(() => {
    progressAskedRef.current = progressAskedBySession
  }, [progressAskedBySession])

  // Live "what is the agent doing now" line and the "Этап" cards are opt-in:
  // they appear only when the request asked for interim results, or when the
  // agent has produced no visible output for two minutes.
  const runInfo = activeSessionId ? progressBySession[activeSessionId] : undefined
  const runStarted = activeSessionId ? runStartedAt[activeSessionId] : 0
  const progressAsked = Boolean(activeSessionId && progressAskedBySession[activeSessionId])
  const nowMs = statusTick || Date.now()
  const lastOutputMs = activeSessionId ? (lastOutputAtRef.current[activeSessionId] || runStarted || nowMs) : nowMs
  const silentForMs = busy ? Math.max(0, nowMs - lastOutputMs) : 0
  const runElapsedSec = runStarted
    ? Math.max(0, Math.floor((nowMs - runStarted) / 1000))
    : runInfo?.seconds ?? 0
  // The live line under the composer is always visible while the agent works.
  const showRunStatus = busy
  const openTodos = todos.filter((t) => t.status !== 'completed' && t.status !== 'cancelled')
  const activeTodo = todos.find((t) => t.status === 'in_progress') || openTodos[0]
  const runStatusElapsed = runElapsedSec > 0 ? formatDuration(runElapsedSec) : runInfo?.elapsed || '0:00'
  const runStatusStep = runInfo
    ? (runInfo.total > 0 ? `шаг ${runInfo.step}/${runInfo.total}` : `шаг ${runInfo.step}`)
    : ''

  // Tick once a second while a run is in flight so the two-minute silence
  // threshold (and the elapsed timer) trip without waiting for an event.
  useEffect(() => {
    if (!busy) return
    setStatusTick(Date.now())
    const id = window.setInterval(() => setStatusTick(Date.now()), 1000)
    return () => window.clearInterval(id)
  }, [busy])

  // When the agent goes quiet for two minutes, post a single "still working"
  // stage card — even if the user did not ask for interim results.
  useEffect(() => {
    if (!busy || !activeSessionId) return
    if (progressAsked || silentForMs < SILENT_PROGRESS_MS) return
    if (silentNoticeRef.current[activeSessionId]) return
    silentNoticeRef.current[activeSessionId] = true
    const text = runInfo?.text
      || `Работа идёт: ${formatDuration(Math.floor(silentForMs / 1000))} без вывода результата`
    setSessionItems(activeSessionId, (m) => [...m, {kind: 'progress', content: text}])
  }, [busy, activeSessionId, progressAsked, silentForMs, runInfo])

  const itemsRef = useRef(items)
  const prevBusyRef = useRef(busy)
  useEffect(() => {
    itemsRef.current = items
  }, [items])
  useEffect(() => {
    if (prevBusyRef.current && !busy) {
      if (activeSessionId) void persistSession(activeSessionId)
    }
    prevBusyRef.current = busy
  }, [busy, items, activeSessionId, persistSession])
  useEffect(() => {
    const flush = () => {
      if (activeSessionRef.current) {
        void persistSession(activeSessionRef.current)
      }
    }
    window.addEventListener('beforeunload', flush)
    return () => window.removeEventListener('beforeunload', flush)
  }, [])

  useEffect(() => {
    activeSessionRef.current = activeSessionId
  }, [activeSessionId])

  const setSessionItems = useCallback((sessionId: string, updater: (prev: ChatItem[]) => ChatItem[]) => {
    if (!sessionId) return
    setItemsBySession((prev) => ({
      ...prev,
      [sessionId]: updater(asList(prev[sessionId])),
    }))
  }, [])

  const setRunLaneItems = useCallback((sessionId: string, runId: string, updater: (prev: ChatItem[]) => ChatItem[]) => {
    if (!sessionId || !runId) return
    const key = `${sessionId}|${runId}`
    // Самовосстановление: если прогон пережил перезагрузку WebView, а события всё
    // ещё идут, дорожка (runOrder/busy) может отсутствовать. Тогда ответ рисуется,
    // но Stop неактивен и «идёт прогон» блокирует выход — поднимаем busy из потока.
    if (!registeredRunsRef.current[key]) {
      registeredRunsRef.current[key] = true
      setRunOrder((prev) => prev[sessionId]?.includes(runId)
        ? prev
        : {...prev, [sessionId]: [...asList(prev[sessionId]), runId]})
      setRunCountBySession((prev) => ({...prev, [sessionId]: (prev[sessionId] || 0) + 1}))
    }
    // runLanesRef — единственный источник правды по содержимому дорожек:
    // обновляем его синхронно, а состояние зеркалим. Иначе finishRunLane,
    // читая ref, синхронизированный через useEffect, мог получить устаревший
    // снимок и «потерять» хвост ответа при завершении параллельного прогона.
    const prev = runLanesRef.current
    const lanes = prev[sessionId] || {}
    const nextLanes = {...lanes, [runId]: updater(asList(lanes[runId]))}
    const next = {...prev, [sessionId]: nextLanes}
    runLanesRef.current = next
    setRunLanes(next)
  }, [])

  // finishRunLane merges one finished run's lane into the session transcript and
  // drops it from the active-lane list. The session stays busy while other lanes
  // of the same chat are still running.
  const finishRunLane = useCallback((sessionId: string, runId: string) => {
    if (!sessionId) return
    delete registeredRunsRef.current[`${sessionId}|${runId}`]
    const prev = runLanesRef.current
    const lane = asList(prev[sessionId]?.[runId])
    const lanes = {...(prev[sessionId] || {})}
    delete lanes[runId]
    const next = {...prev, [sessionId]: lanes}
    runLanesRef.current = next
    setRunLanes(next)
    setRunOrder((prev) => ({...prev, [sessionId]: asList(prev[sessionId]).filter((id) => id !== runId)}))
    if (lane.length > 0) {
      setSessionItems(sessionId, (prev) => [...prev, ...lane])
    }
    setRunCountBySession((prev) => ({
      ...prev,
      [sessionId]: Math.max(0, (prev[sessionId] || 0) - 1),
    }))
  }, [setSessionItems])

  // Shared "run is over" cleanup. A run may finish for a project that is not on
  // screen any more — then the transcript is saved right away, from that chat's
  // own project (backend resolves the owner), so the answer is never lost.
  const finishRunUI = useCallback((sid: string, runId?: string) => {
    if (!sid) return
    finishedAtRef.current[sid] = Date.now()
    const key = runId ? `${sid}|${runId}` : sid
    if (runId) {
      if (finishedRunKeysRef.current.has(key)) return
      finishedRunKeysRef.current.add(key)
    }
    assistantBuf.current[key] = ''
    lastOutputAtRef.current[key] = Date.now()
    silentNoticeRef.current[key] = false
    const remaining = Math.max(0, (runCountBySession[sid] || 0) - 1)
    if (runId) {
      finishRunLane(sid, runId)
    } else {
      setRunCountBySession((prev) => (prev[sid] ? {...prev, [sid]: 0} : prev))
    }
    if (remaining === 0) {
      // Прогон в этом проекте закончился: ставим галочку у названия проекта, пока
      // человек его не откроет. Прогон мог идти в фоне, пока на экране другой
      // проект — именно там раньше и было не понять, где работа уже завершена.
      const donePath = runProjectBySession[sid]
        || (sid === activeSessionRef.current ? activeProjectRef.current?.path || '' : '')
      if (donePath) setRunDoneByProject((prev) => ({...prev, [donePath]: Date.now()}))
      setProgressBySession((prev) => {
        if (!prev[sid]) return prev
        const next = {...prev}
        delete next[sid]
        return next
      })
      setRunStartedAt((prev) => {
        if (!prev[sid]) return prev
        const next = {...prev}
        delete next[sid]
        return next
      })
    }
    if (sid !== activeSessionRef.current) {
      // Прогон чужого (фонового) чата: сохраняем именно его транскрипт.
      window.setTimeout(() => { void persistSession(sid) }, 700)
    }
  }, [finishRunLane, runCountBySession, runProjectBySession])

  // abandonRuns закрывает все дорожки сессии, когда бэкенд подтверждает, что
  // прогонов там уже нет. Потерянное событие завершения ('done'/'error') иначе
  // оставляло чат «занятым» навсегда: очередь не уходила, а Stop было нечего
  // останавливать — со стороны это выглядело как «кнопки не реагируют».
  const abandonRuns = useCallback((sid: string) => {
    const lanes = Object.keys(runLanesRef.current[sid] || {})
    for (const runId of lanes) {
      finishRunLane(sid, runId)
      delete registeredRunsRef.current[`${sid}|${runId}`]
    }
    setRunCountBySession((prev) => (prev[sid] ? {...prev, [sid]: 0} : prev))
    setRunOrder((prev) => (prev[sid]?.length ? {...prev, [sid]: []} : prev))
  }, [finishRunLane])

  // reconcileRuns сверяет «занято» на экране с реальными прогонами на бэкенде
  // (ActiveRuns). false — расхождения нет (или проверить не удалось).
  const reconcileRuns = useCallback(async (sid: string) => {
    if (!sid || !busyBySessionRef.current[sid]) return false
    let live: string[] = []
    try {
      live = asList(await ActiveRuns())
    } catch {
      return false // биндинг недоступен — сверка не критична
    }
    if (!busyBySessionRef.current[sid]) return false
    if (live.includes(sid)) return false
    const hadLanes = Object.keys(runLanesRef.current[sid] || {}).length > 0
    abandonRuns(sid)
    // В чат НЕ пишем ничего: пользователю эта строка ничего не даёт и всплывает
    // после обычных ответов (гонка с доставкой done). Диагностика — в agent.log:
    // при hadLanes закрыли дорожку, иначе просто сняли залипший busy.
    void LogUIError(
      'reconcile-runs',
      hadLanes
        ? `backend свободен, а UI считал сессию занятой (sid=${sid}) — дорожка закрыта, частичный текст сохранён`
        : `backend свободен, а UI считал сессию занятой (sid=${sid}) — busy снят без потери дорожек`,
    ).catch(() => undefined)
    return true
  }, [abandonRuns, setSessionItems])
  reconcileRunsRef.current = reconcileRuns

  // Watchdog: раз в 3 с сверяем экран с бэкендом в ОБЕ стороны.
  //  - busy на экране, а бэкенд свободен (2 раза подряд) — событие завершения
  //    потеряно, закрываем дорожки сами (очередь и Stop иначе висят до перезапуска).
  //  - бэкенд говорит «идёт прогон», а экран уже сбросил busy (перезагрузка WebView
  //    посреди прогона) — возвращаем busy, чтобы Stop был активен и выход не
  //    зависал на «идёт прогон» без возможности остановиться.
  useEffect(() => {
    let cancelled = false
    const zeros: Record<string, number> = {}
    const tick = async () => {
      let live: string[] = []
      try {
        live = asList(await ActiveRuns())
      } catch {
        return
      }
      if (cancelled) return
      const liveSet = new Set(live)
      for (const sid of liveSet) {
        if (busyBySessionRef.current[sid]) continue
        // Только что пришёл done/error, а ActiveRuns ещё мгновение отдаёт сессию:
        // не воскрешаем busy, иначе через 6 с получим ложное «сигнал не дошёл».
        if (Date.now() - (finishedAtRef.current[sid] || 0) < 15000) continue
        setRunCountBySession((prev) => ({...prev, [sid]: Math.max(1, prev[sid] || 0)}))
      }
      const busyIds = Object.keys(busyBySessionRef.current).filter((sid) => busyBySessionRef.current[sid])
      for (const sid of busyIds) {
        if (liveSet.has(sid)) {
          zeros[sid] = 0
          continue
        }
        zeros[sid] = (zeros[sid] || 0) + 1
        if (zeros[sid] >= 2) {
          zeros[sid] = 0
          void reconcileRuns(sid)
        }
      }
    }
    const timer = window.setInterval(tick, 3000)
    return () => {
      cancelled = true
      window.clearInterval(timer)
    }
  }, [reconcileRuns])

  // Closes the streaming reasoning block and stamps how long the model thought.
  const closeReasoningIn = useCallback((key: string, apply: (updater: (prev: ChatItem[]) => ChatItem[]) => void) => {
    const started = reasoningStartRef.current[key]
    if (!started) return
    delete reasoningStartRef.current[key]
    const seconds = Math.max(1, Math.round((Date.now() - started) / 1000))
    apply((prev) => {
      const copy = [...prev]
      const last = copy[copy.length - 1]
      if (last && last.kind === 'reasoning' && last.seconds == null) {
        copy[copy.length - 1] = {...last, seconds}
        return copy
      }
      return prev
    })
  }, [])

  useEffect(() => {
    if (!activeSessionId || noticeQueueRef.current.length === 0) return
    const q = noticeQueueRef.current
    noticeQueueRef.current = []
    setSessionItems(activeSessionId, (m) => [...m, ...q.map((t) => ({kind: 'system' as const, content: t}))])
  }, [activeSessionId, setSessionItems])

  const refreshFiles = useCallback(async (root = '.') => {
    try {
      setFiles(asList(await ListDir(root)))
    } catch {
      setFiles([])
    }
  }, [])

  const applyUsageStats = useCallback(async () => {
    try {
      const next = usageFromUnknown(await GetUsageStats())
      if (next) setUsage(next)
    } catch {
      /* ignore */
    }
  }, [])

  function lastUserRequest(items: ChatItem[]): {text: string; atts: PendingAtt[]} | null {
    for (let i = items.length - 1; i >= 0; i--) {
      const it = items[i]
      if (it.kind === 'user') {
        const atts: PendingAtt[] = asList(it.attachments).map((a, idx) => ({
          id: `retry-${i}-${idx}`,
          name: a.name,
          mime: a.mime || '',
          isImage: a.isImage,
          dataUrl: a.isImage ? a.dataUrl : undefined,
          text: '',
        }))
        return {text: it.content, atts}
      }
    }
    return null
  }

  function applyRetryState(items: ChatItem[]) {
    const list = asList(items)
    const last = list[list.length - 1]
    if (last && last.kind === 'system' && last.content.startsWith('Error:')) {
      setRetryVisible(true)
      const req = lastUserRequest(list)
      if (req) lastRequestRef.current = req
    } else {
      setRetryVisible(false)
    }
  }

  async function refreshRules(notify = false) {
    try {
      const b = await ReloadCursorRules()
      setRulesInfo(normalizeRules(b))
      void refreshRuleStatuses()
      if (notify && activeSessionId) {
        const g = Array.isArray(b?.global) ? b.global.length : 0
        const p = Array.isArray(b?.project) ? b.project.length : 0
        setSessionItems(activeSessionId, (m) => [...m, {
          kind: 'system',
          content: `📋 Правила перечитаны и применены: ${g} глобальных, ${p} проектных. Действуют со следующего запроса агента.`,
        }])
      }
    } catch {
      setRulesInfo(normalizeRules(null))
      setRulesStatusRows([])
    }
  }

  // Правда о правилах: какие тела реально уходят в промпт (always + подошедшие по
  // globs), а какие не отдаём вовсе. Счётчик в шапке считал «applied» по
  // frontmatter и включал в него мета-правила Cursor — отсюда расхождение.
  const lastUserHint = () => {
    const lastUser = [...items].reverse().find((it) => it.kind === 'user')
    return lastUser ? String((lastUser as {content?: string}).content || '') : ''
  }
  async function refreshRuleStatuses() {
    try {
      setRulesStatusRows(asList((await CursorRulesStatus(lastUserHint())) as RuleStatus[]))
    } catch {
      setRulesStatusRows([])
    }
  }

  useEffect(() => {
    layoutRef.current = layout
  }, [layout])

  const persistLayout = useCallback((next = layoutRef.current) => {
    SaveLayoutSizes(next.projectsW, next.treeW, next.settingsW, next.terminalH, next.chatMaxW).catch(() => undefined)
    SaveComposerHeight(next.composerH).catch(() => undefined)
  }, [])

  const beginResize = useCallback((
    kind: 'projects' | 'tree' | 'settings' | 'terminal' | 'composer' | 'chat',
    e: ReactMouseEvent,
    chatSide: 'left' | 'right' = 'right',
  ) => {
    e.preventDefault()
    e.stopPropagation()
    const startX = e.clientX
    const startY = e.clientY
    const start = layoutRef.current
    const clamp = (v: number, min: number, max: number) => Math.max(min, Math.min(max, Math.round(v)))
    const onMove = (ev: MouseEvent) => {
      let next = layoutRef.current
      if (kind === 'projects') {
        next = {...start, projectsW: clamp(start.projectsW + (ev.clientX - startX), 140, 420)}
      } else if (kind === 'tree') {
        next = {...start, treeW: clamp(start.treeW + (ev.clientX - startX), 140, 480)}
      } else if (kind === 'settings') {
        next = {...start, settingsW: clamp(start.settingsW - (ev.clientX - startX), 180, 420)}
      } else if (kind === 'composer') {
        next = {...start, composerH: clamp(start.composerH - (ev.clientY - startY), 110, 480)}
      } else if (kind === 'chat') {
        const delta = ev.clientX - startX
        const signed = chatSide === 'left' ? -delta : delta
        const maxW = Math.max(640, Math.floor(window.innerWidth - 80))
        let base = start.chatMaxW
        if (base <= 0) {
          const el = document.querySelector('.nc-thread-inner') as HTMLElement | null
          base = el ? Math.round(el.getBoundingClientRect().width) : Math.min(1200, maxW)
        }
        next = {...start, chatMaxW: clamp(base + signed, 420, maxW)}
      } else {
        const maxH = Math.max(160, Math.floor(window.innerHeight * 0.75))
        next = {...start, terminalH: clamp(start.terminalH - (ev.clientY - startY), 90, maxH)}
      }
      layoutRef.current = next
      setLayout(next)
    }
    const onUp = () => {
      window.removeEventListener('mousemove', onMove)
      window.removeEventListener('mouseup', onUp)
      persistLayout(layoutRef.current)
    }
    window.addEventListener('mousemove', onMove)
    window.addEventListener('mouseup', onUp)
  }, [persistLayout])

  const setSettingsVisible = useCallback((next: boolean | ((v: boolean) => boolean)) => {
    setShowSettings((prev) => {
      const value = typeof next === 'function' ? next(prev) : next
      SaveShowSettings(value).catch(() => undefined)
      return value
    })
  }, [])

  // Cache-first load; force=true refreshes the feeds and clears the "new" badge.
  const loadProviderNews = useCallback(async (force: boolean) => {
    setNewsBusy(true)
    setNewsError('')
    try {
      const payload = await GetProviderNews(force)
      setNews(payload)
      if (force) void MarkProviderNewsRead().catch(() => undefined)
    } catch (e) {
      setNewsError(String((e as Error)?.message || e))
    } finally {
      setNewsBusy(false)
    }
  }, [])

  useEffect(() => {
    if (!showSettings) return
    void loadProviderNews(false)
  }, [showSettings, loadProviderNews])

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme)
  }, [theme])

  useEffect(() => {
    document.documentElement.setAttribute('data-ui-font', uiFont)
  }, [uiFont])

  useEffect(() => {
    document.documentElement.setAttribute('data-mono-font', monoFont)
    const stack = monoFontStack(monoFont)
    try {
      if (xtermRef.current) {
        xtermRef.current.options.fontFamily = stack
        fitRef.current?.fit()
      }
    } catch {
      /* ignore */
    }
  }, [monoFont])

  const applyTheme = useCallback(async (next: 'dark' | 'light') => {
    setTheme(next)
    document.documentElement.setAttribute('data-theme', next)
    try {
      await SaveTheme(next)
    } catch {
      /* ignore */
    }
  }, [])

  // Settings → category quick-nav: clicking a pill scrolls the matching
  // section label into view. We look up the label by its visible text, so no
  // section markup needs to change. The labels match the Russian/English
  // headers rendered in the settings panel (see the nc-section-label blocks).
  const scrollToSettingsCat = useCallback((cat: string) => {
    setSettingsCat(cat)
    const labels = SETTINGS_CATS[cat]
    if (!labels) return
    // Скролл только в .nc-settings-body. offsetTop относительно offsetParent
    // (часто весь aside с шапкой) давал сдвиг на высоту topbar — «Провайдер»
    // перескакивал Active/Резерв и резал начало раздела.
    const root =
      (document.querySelector('.nc-settings-body') as HTMLElement | null) ??
      (document.querySelector('.nc-settings') as HTMLElement | null)
    if (!root) return
    const nodes = Array.from(root.querySelectorAll<HTMLElement>('.nc-section-label'))
    const target = nodes.find((n) => labels.includes(n.textContent?.trim() || ''))
    if (!target) return
    const cRect = root.getBoundingClientRect()
    const tRect = target.getBoundingClientRect()
    const top = tRect.top - cRect.top + root.scrollTop - 8
    root.scrollTo({ top: Math.max(0, top), behavior: 'smooth' })
  }, [])

  // Select у края overflow-панели: WebView2 клипает выпадающий список.
  // Перед открытием поднимаем поле в центр видимой области body.
  useEffect(() => {
    if (!showSettings) return
    const root = document.querySelector('.nc-settings-body')
    if (!root) return
    const onFocusIn = (e: Event) => {
      const el = e.target as HTMLElement | null
      if (!el || el.tagName !== 'SELECT') return
      window.requestAnimationFrame(() => {
        el.scrollIntoView({ block: 'center', behavior: 'smooth' })
      })
    }
    root.addEventListener('focusin', onFocusIn)
    return () => root.removeEventListener('focusin', onFocusIn)
  }, [showSettings])

  const applyUiFont = useCallback(async (next: string) => {
    const id = normalizeUiFont(next)
    setUiFont(id)
    document.documentElement.setAttribute('data-ui-font', id)
    try {
      await SaveUiFont(id)
    } catch {
      /* ignore */
    }
  }, [])

  const applyDensity = useCallback((next: string) => {
    const id = normalizeDensity(next)
    setDensity(id)
    storeDensity(id)
  }, [])

  const applyMonoFont = useCallback(async (next: string) => {
    const id = normalizeMonoFont(next)
    setMonoFont(id)
    document.documentElement.setAttribute('data-mono-font', id)
    try {
      await SaveMonoFont(id)
    } catch {
      /* ignore */
    }
  }, [])

  useEffect(() => {
    const lang = navigator.language || navigator.languages?.[0] || 'en'
    const refreshPeak = () => {
      GetDeepSeekPeakInfo(lang)
        .then((p) => {
          if (!p || typeof p !== 'object') return
          setDeepseekPeak({
            peak: Boolean((p as {peak?: boolean}).peak),
            tooltip: String((p as {tooltip?: string}).tooltip || ''),
          })
        })
        .catch(() => undefined)
    }
    refreshPeak()
    const peakTimer = window.setInterval(refreshPeak, 60_000)
    // Баланс обновляем периодически: раньше он брался только на старте,
    // при смене провайдера и по Test connect/Refresh balance — и красный
    // «topup < $1» мог не успеть появиться во время долгой сессии.
    // Провайдеры с API остатка: DeepSeek, OpenRouter, Z.ai — опрашиваем тот,
    // что выбран сейчас, чтобы не тратить лишние запросы.
    const balTimer = window.setInterval(() => {
      switch (activeProviderRef.current) {
        case 'deepseek':
          void refreshDeepSeekBalance()
          break
        case 'openrouter':
          void refreshOpenRouterBalance()
          break
        case 'zai':
          void refreshZaiBalance()
          break
      }
    }, 5 * 60_000)
    try {
      AppInfo().then((v) => setInfo(v as typeof info)).catch(() => undefined)
      void applyUsageStats()
      GetWelcome(lang).then((w) => {
        if (!w || typeof w !== 'object') return
        const show = Boolean((w as {show?: boolean}).show)
        if (!show) return
        setWelcome({
          show: true,
          name: String((w as {name?: string}).name || 'NotCursor.ai'),
          version: String((w as {version?: string}).version || ''),
          eyebrow: String((w as {eyebrow?: string}).eyebrow || 'Welcome'),
          versionLabel: String((w as {versionLabel?: string}).versionLabel || 'version'),
          whatsNew: String((w as {whatsNew?: string}).whatsNew || "What's new"),
          continueLabel: String((w as {continueLabel?: string}).continueLabel || 'Continue'),
          highlights: asList(
            Array.isArray((w as {highlights?: unknown}).highlights)
              ? ((w as {highlights: unknown[]}).highlights)
              : undefined,
          ).map(String).filter(Boolean).slice(0, 5),
        })
      }).catch(() => undefined)
      StartupNotice().then((n) => {
        if (n && typeof n === 'object' && typeof (n as Record<string, any>).reason === 'string') {
          const note = n as Record<string, any>
          setStartupNotice(note)
        }
      }).catch(() => undefined)
      LocalBuildHash().then((h) => setLocalBuildHash(String(h || ''))).catch(() => undefined)
      GetSettings().then((s) => {
        if (!s) return
        savedConfigRef.current = s as unknown as Record<string, any>
        const provider = parseProvider(s.activeProvider)
        setActiveProvider(provider)
        setFallbackProvider(typeof s.fallbackProvider === 'string' ? s.fallbackProvider : '')
        setFallbackModel(typeof s.fallbackModel === 'string' ? s.fallbackModel : '')
        setDeepseekKeySet(Boolean(s.deepseekKeySet))
        setZaiKeySet(Boolean(s.zaiKeySet))
        setOpenrouterKeySet(Boolean(s.openrouterKeySet))
        setQwenKeySet(Boolean(s.qwenKeySet))
        setKimiKeySet(Boolean(s.kimiKeySet))
        setYandexKeySet(Boolean(s.yandexKeySet))
        setLocalKeySet(Boolean(s.localKeySet))
        if (typeof s.secretsBackend === 'string' && s.secretsBackend) setSecretsBackend(s.secretsBackend)
        if (typeof s.deepseekModel === 'string' && s.deepseekModel) setDeepseekModel(s.deepseekModel)
        if (typeof s.zaiModel === 'string' && s.zaiModel) setZaiModel(s.zaiModel)
        if (typeof s.openrouterModel === 'string' && s.openrouterModel) setOpenrouterModel(s.openrouterModel)
        if (typeof s.qwenModel === 'string' && s.qwenModel) setQwenModel(s.qwenModel)
        if (s.qwenEndpoint === 'cn' || s.qwenEndpoint === 'intl' || s.qwenEndpoint === 'token-plan') {
          setQwenEndpoint(s.qwenEndpoint)
        }
        if (typeof s.kimiModel === 'string' && s.kimiModel) setKimiModel(s.kimiModel)
        if (typeof s.yandexModel === 'string' && s.yandexModel) setYandexModel(s.yandexModel)
        if (typeof s.yandexFolderId === 'string') setYandexFolderId(s.yandexFolderId)
        if (typeof s.localModel === 'string') setLocalModel(s.localModel)
        if (typeof s.localBaseUrl === 'string' && s.localBaseUrl) setLocalBaseUrl(s.localBaseUrl)
        {
          const eps = Array.isArray(s.localEndpoints) ? s.localEndpoints : []
          const rows: LocalEndpointRow[] = eps.map((raw: any) => ({
            id: String(raw?.id || 'default'),
            name: String(raw?.name || raw?.id || 'Custom'),
            baseUrl: String(raw?.baseUrl || LOCAL_BASE_DEFAULT),
            model: String(raw?.model || ''),
            protocol: String(raw?.protocol || ''),
            reasoningEffort: String(raw?.reasoningEffort || ''),
            numCtx: Math.max(0, Number(raw?.numCtx || 0) || 0),
            keySet: Boolean(raw?.keySet),
          }))
          setLocalEndpoints(rows.length ? rows : [{
            id: 'default', name: 'Custom', baseUrl: LOCAL_BASE_DEFAULT, model: '', numCtx: 0, keySet: Boolean(s.localKeySet),
          }])
          const activeId = isLocalProvider(provider) ? provider.slice('local:'.length) : 'default'
          const cur = rows.find((r) => r.id === activeId) || rows[0]
          if (cur) setLocalEpName(cur.name)
        }
        setZaiEndpoint(s.zaiEndpoint === 'coding' ? 'coding' : 'paas')
        if (s.deepseekKeySet || provider === 'deepseek') void refreshDeepSeekModels()
        if (provider === 'deepseek' && s.deepseekKeySet) void refreshDeepSeekBalance()
        if (s.zaiKeySet || provider === 'zai') void refreshZaiModels()
        if (provider === 'zai' && s.zaiKeySet) void refreshZaiBalance()
        if (s.openrouterKeySet || provider === 'openrouter') void refreshOpenRouterModels()
        if (s.qwenKeySet || provider === 'qwen') void refreshQwenModels()
        if (s.kimiKeySet || provider === 'kimi') void refreshKimiModels()
        if (provider === 'kimi' && s.kimiKeySet) void refreshKimiBalance()
        if (s.yandexKeySet || provider === 'yandex') void refreshYandexModels()
        if (provider === 'openrouter' && s.openrouterKeySet) void refreshOpenRouterBalance()
        if (isLocalProvider(provider)) void refreshLocalModels({applyPreferred: true})
        setAutoModels(Boolean(s.autoModels))
        setEndSound(s.endSound !== false)
        setLocalLite(Boolean(s.localLite))
        setLocalSkipRules(Boolean(s.localSkipRules))
        setToolConfirm(s.toolConfirm !== false)
        setPlanMode(Boolean(s.planMode))
        setNewsAI(Boolean(s.newsAI))
        setSubagentsEnabled(Boolean(s.subagentsEnabled))
        if (typeof s.subagentsMaxSteps === 'number' && s.subagentsMaxSteps > 0) {
          setSubagentsMaxSteps(s.subagentsMaxSteps)
        }
        setSubagentsAllowWrite(Boolean(s.subagentsAllowWrite))
        if (typeof s.subagentsMaxPerRun === 'number' && s.subagentsMaxPerRun > 0) {
          setSubagentsMaxPerRun(s.subagentsMaxPerRun)
        }
        if (typeof s.subagentsParallel === 'number' && s.subagentsParallel > 0) {
          setSubagentsParallel(s.subagentsParallel)
        }
        if (Array.isArray(s.mcpServers)) setMcpServers(s.mcpServers as Array<Record<string, any>>)
        void GitHosts().then((v) => setGitHosts(asList(v as Array<Record<string, any>>))).catch(() => undefined)
        void MCPStatuses().then((v) => setMcpStatuses(asList(v as Array<Record<string, any>>))).catch(() => undefined)
        void MCPPresets().then((v) => setMcpPresets(asList(v as Array<Record<string, any>>))).catch(() => undefined)
        if (typeof s.appDataDir === 'string' && s.appDataDir) setAppDataDir(s.appDataDir)
        if (typeof s.agentMaxSteps === 'number' && s.agentMaxSteps !== 0) setMaxSteps(s.agentMaxSteps)
        if (typeof s.maxCostUsd === 'number') setMaxCostUSD(s.maxCostUsd)
        {
          const raw = s as Record<string, any>
          setNarration(raw.agentNarration === 'always' ? 'always' : raw.agentNarration === 'never' ? 'never' : 'auto')
          setWebTools(raw.webToolsProvider === 'deepseek' ? 'deepseek' : raw.webToolsProvider === 'auto' ? 'auto' : 'duckduckgo')
          setHttpProtocol(raw.httpProtocol === 'http11' ? 'http11' : 'auto')
          const ping = Number(raw.http2PingSec)
          setHttp2PingSec(Number.isFinite(ping) && ping !== 0 ? ping : 20)
          setEgressOn(!!raw.egressOn)
          setEgressEndpoint(typeof raw.egressEndpoint === 'string' ? raw.egressEndpoint : '')
          setEgressExtraHosts(typeof raw.egressExtraHosts === 'string' ? raw.egressExtraHosts : '')
          setEgressHasToken(!!raw.egressHasToken)
          setEgressActive(!!raw.egressActive)
          setEgressToken('')
          const rc = Number(raw.agentRetryCount)
          if (Number.isFinite(rc) && rc > 0) setRetryCount(rc)
          const rb = Number(raw.agentRetryBudgetSec)
          if (Number.isFinite(rb) && rb > 0) setRetryBudgetSec(rb)
        }
        const stall = Number((s as Record<string, any>).agentStallMinutes)
        if (Number.isFinite(stall)) {
          if (stall > 0) {
            setStallMinutes(stall)
            setStallOff(false)
          } else {
            setStallOff(true)
          }
        }
        if (typeof s.agentWarnSteps === 'number' && s.agentWarnSteps !== 0) {
          // negative in settings = warnings off; the field shows 0 for that
          setWarnSteps(s.agentWarnSteps < 0 ? 0 : s.agentWarnSteps)
        }
        {
          const raw = s as Record<string, any>
          const drop = Number(raw.netDrops)
          setNetDrops(Number.isFinite(drop) && drop > 0 ? drop : 0)
          setNetLastDrop(typeof raw.netLastDrop === 'string' ? raw.netLastDrop : '')
          setNetLastDropAt(typeof raw.netLastDropAt === 'string' ? raw.netLastDropAt : '')
          setUpdateMirrorOn(Boolean(raw.updateMirrorOn))
          setUpdateMirrorUrl(typeof raw.updateMirrorUrl === 'string' ? raw.updateMirrorUrl : '')
          setUpdateMirrorHasToken(Boolean(raw.updateMirrorHasToken))
        }
        setShowTerm(Boolean(s.showTerminal))
        if (typeof s.showFiles === 'boolean') setShowTree(s.showFiles)
        if (typeof s.showSettings === 'boolean') setShowSettings(s.showSettings)
        if (typeof s.shell === 'string') setShellPath(s.shell)
        else setShellPath('')
        if (typeof s.shellDetected === 'string' && s.shellDetected) setShellDetected(s.shellDetected)
        else if (typeof s.shellResolved === 'string' && s.shellResolved) setShellDetected(s.shellResolved)
        else void DetectDefaultShell().then((p) => setShellDetected(String(p || ''))).catch(() => undefined)
        if (s.theme === 'light' || s.theme === 'dark') {
          setTheme(s.theme)
          document.documentElement.setAttribute('data-theme', s.theme)
        }
        {
          const ui = normalizeUiFont(String(s.uiFont || ''))
          setUiFont(ui)
          document.documentElement.setAttribute('data-ui-font', ui)
          const mono = normalizeMonoFont(String(s.monoFont || ''))
          setMonoFont(mono)
          document.documentElement.setAttribute('data-mono-font', mono)
        }
        setLayout({
          projectsW: Number(s.layoutProjectsW) || 200,
          treeW: Number(s.layoutTreeW) || 220,
          settingsW: Number(s.layoutSettingsW) || 230,
          terminalH: Number(s.layoutTerminalH) || 160,
          composerH: Number(s.layoutComposerH) || 150,
          chatMaxW: (() => {
            const raw = Number(s.layoutChatMaxW)
            // 0 / missing = fill pane; migrate old narrow defaults (760/960).
            if (!Number.isFinite(raw) || raw <= 0 || raw === 760 || raw === 960) return 0
            return raw
          })(),
        })
      }).catch(() => undefined)
      ListProjects().then(async (v) => {
        const list = asList(v)
        setProjects(list)
        if (list.length === 0) return
        // The backend restores the last active project at startup. Pick it from
        // the recent list instead of always activating the first entry.
        let target: (typeof list)[number] | undefined
        try {
          const b = await ListChatSessions('')
          const projPath = String((b as any)?.project || '')
          if (projPath) target = list.find((p: any) => p.path === projPath)
        } catch {
          target = undefined
        }
        if (!target) target = list[0]
        setActive(target)
        void refreshFiles('.')
      }).catch(() => undefined)
      ReloadCursorRules().then((b) => { setRulesInfo(normalizeRules(b)); void refreshRuleStatuses() }).catch(() => undefined)
    } catch {
      // window.go / runtime may be missing until Wails injects bindings
    }

    let offAgent: (() => void) | undefined
    let offTerm: (() => void) | undefined
    let offUpdate: (() => void) | undefined
    let offUpdateProgress: (() => void) | undefined
    let offUpdateInstall: (() => void) | undefined
    let offProjects: (() => void) | undefined
    let offAskSound: (() => void) | undefined
    let offClone: (() => void) | undefined
    try {
      offAgent = EventsOn('agent:event', (...args: unknown[]) => {
        try {
          const ev = parseAgentEvent(...args)
          if (!ev) return
          if (ev.type === 'usage') {
            const next = usageFromUnknown(ev.content)
            if (next) setUsage(next)
            else void applyUsageStats()
            return
          }
          if (ev.type === 'context') {
            try {
              const j = JSON.parse(String(ev.content || '{}'))
              setCtxUsage({used: Number(j?.used || 0) || 0, limit: Number(j?.limit || 0) || 0})
            } catch {
              /* индикатор контекста не критичен */
            }
            return
          }
          const sid = ev.sessionId || activeSessionRef.current
          const runId = ev.runId || ''
          const key = runId ? `${sid}|${runId}` : sid
          // Events belonging to a parallel run go into that run's lane; other
          // events keep landing in the session transcript as before.
          const apply = (updater: (prev: ChatItem[]) => ChatItem[]) => {
            if (runId) setRunLaneItems(sid, runId, updater)
            else setSessionItems(sid, updater)
          }
          if (ev.type === 'notice') {
            const text = String(ev.content || '').trim()
            if (!text) return
            if (sid) apply((m) => [...m, {kind: 'system' as const, content: text}])
            else noticeQueueRef.current = [...noticeQueueRef.current, text]
            return
          }
          if (ev.type === 'model') {
            const nextModel = String(ev.content || '').trim()
            const reason = String(ev.name || '').trim()
            if (nextModel) {
              const prov = activeProviderRef.current
              if (isLocalProvider(prov)) setLocalModel(nextModel)
              else if (prov === 'zai' || nextModel.startsWith('glm')) setZaiModel(nextModel)
              else if (prov === 'qwen' || nextModel.startsWith('qwen-')) setQwenModel(nextModel)
              else if (prov === 'yandex' || nextModel.startsWith('yandexgpt') || nextModel.includes('gpt://')) setYandexModel(nextModel)
              else if (prov === 'openrouter' || nextModel.includes('/')) setOpenrouterModel(nextModel)
              else setDeepseekModel(nextModel)
              const prev = lastModelRef.current[key]
              lastModelRef.current[key] = nextModel
              if (prev && prev !== nextModel) {
                apply((m) => [...m, {
                  kind: 'system',
                  content: reason
                    ? `⚙ модель: ${prev} → ${nextModel} (${reason})`
                    : `⚙ модель: ${prev} → ${nextModel}`,
                }])
              }
            }
            return
          }
          if (!sid) return
          if (ev.type === 'project_switch') {
            // Агент завершил прогон просьбой перейти в другой проект: открываем
            // его, создаём чат и запускаем новый прогон с handoff.
            void (async () => {
              try {
                const data = JSON.parse(String(ev.content || '{}')) as {path?: string; handoff?: string}
                if (!data.path) return
                await openProjectRef.current(String(data.path))
                const created = await createSessionRef.current()
                if (created) {
                  void runAgentRef.current(
                    created,
                    String(data.handoff || 'Продолжай в этом проекте.'),
                    [],
                    false,
                    false,
                  )
                }
              } catch {
                /* переключение не критично */
              }
            })()
            return
          }
          if (ev.type === 'tool_ask') {
            // Вопрос мог прийти из другого проекта или чата (прогон там ещё идёт).
            // Переключаемся туда: иначе диалог висит поверх чужого разговора и
            // непонятно, о чём вообще речь. Но запоминаем, где был пользователь,
            // чтобы вернуть его туда после ответа.
            if (!askReturnRef.current) {
              askReturnRef.current = {
                project: activeProjectRef.current?.path || '',
                session: activeSessionRef.current || '',
              }
            }
            const askProject = String(ev.project || '').trim()
            const shownProject = activeProjectRef.current?.path || ''
            if (askProject && askProject !== shownProject) {
              void (async () => {
                try {
                  await openProjectRef.current(askProject)
                  await switchSessionRef.current(sid)
                } catch {
                  /* переключение не критично — диалог покажем всё равно */
                }
              })()
            } else if (sid && sid !== activeSessionRef.current) {
              void switchSessionRef.current(sid).catch(() => undefined)
            }
            setToolAsk({
              sessionId: sid,
              callId: String(ev.callId || ''),
              name: ev.name || 'tool',
              args: ev.content || '',
              reason: ev.reason || '',
            })
            return
          }
          if (ev.type === 'delta_clear') {
            assistantBuf.current[key] = ''
            apply((prev) => {
              const copy = [...prev]
              const last = copy[copy.length - 1]
              if (last && last.kind === 'assistant') {
                copy.pop()
                return copy
              }
              return prev
            })
            return
          }
          if (ev.type === 'delta') {
            closeReasoningIn(key, apply)
            lastOutputAtRef.current[key] = Date.now()
            silentNoticeRef.current[key] = false
            assistantBuf.current[key] = (assistantBuf.current[key] || '') + (ev.content || '')
            const text = assistantBuf.current[key]
            apply((prev) => {
              const copy = [...prev]
              const last = copy[copy.length - 1]
              const at = Date.now()
              if (last && last.kind === 'assistant') {
                copy[copy.length - 1] = {...last, kind: 'assistant', content: text, at}
                return copy
              }
              return [...copy, {kind: 'assistant', content: text, at}]
            })
          } else if (ev.type === 'reasoning') {
            if (!reasoningStartRef.current[key]) reasoningStartRef.current[key] = Date.now()
            apply((prev) => {
              const copy = [...prev]
              const last = copy[copy.length - 1]
              if (last && last.kind === 'reasoning') {
                copy[copy.length - 1] = {kind: 'reasoning', content: last.content + (ev.content || '')}
                return copy
              }
              return [...copy, {kind: 'reasoning', content: ev.content || ''}]
            })
          } else if (ev.type === 'todos') {
            try {
              const parsed = JSON.parse(ev.content || '[]')
              if (Array.isArray(parsed)) {
                const list = parsed.map((t: {id?: string; content?: string; status?: string}) => ({
                  id: String(t.id || ''),
                  content: String(t.content || ''),
                  status: String(t.status || 'pending'),
                }))
                setTodosBySession((prev) => ({...prev, [sid]: list}))
              }
            } catch { /* ignore */ }
          } else if (ev.type === 'progress') {
            let parsed: RunProgressInfo | null = null
            try {
              parsed = parseRunProgress(JSON.parse(ev.content || '{}'))
            } catch {
              parsed = null
            }
            // Сырой ev.content никогда не показываем: это всегда JSON от Go.
            // Если разобрать не удалось — просто пропускаем событие.
            if (!parsed) return
            setProgressBySession((prev) => ({...prev, [sid]: parsed as RunProgressInfo}))
            // Heartbeats only refresh the live status line; milestones are the
            // ones worth keeping in the transcript — and only when the request
            // asked for stages, or the agent has been silent for two minutes.
            const asked = Boolean(progressAskedRef.current[sid])
            const silent = Date.now() - (lastOutputAtRef.current[key] || Date.now()) >= SILENT_PROGRESS_MS
            if (parsed.phase !== 'heartbeat' && parsed.phase !== 'start' && (asked || silent)) {
              // Не копим «этап»-карточки: очередная заменяет предыдущую —
              // текст этапа и так содержит накопительные итоги.
              apply((prev) => {
                const copy = prev.slice()
                const last = copy[copy.length - 1]
                if (last && last.kind === 'progress') {
                  copy[copy.length - 1] = {kind: 'progress', content: parsed.text}
                } else {
                  copy.push({kind: 'progress', content: parsed.text})
                }
                return copy
              })
            }
          } else if (ev.type === 'tool_start') {
            closeReasoningIn(key, apply)
            assistantBuf.current[key] = ''
            // task → карточка подагента (не обычный tool card).
            if (ev.name === 'task') {
              let desc = 'подагент'
              try {
                const parsed = JSON.parse(ev.content || '{}') as {description?: string}
                if (parsed.description) desc = String(parsed.description)
              } catch { /* ignore */ }
              apply((prev) => [...prev, {
                kind: 'subagent',
                callId: ev.callId || `task-${prev.length}`,
                description: desc,
                phase: 'running',
                steps: 0,
              }])
            } else {
              apply((prev) => [...prev, {
                kind: 'tool',
                name: ev.name || 'tool',
                args: ev.content || '',
                phase: 'running',
              }])
            }
          } else if (ev.type === 'subrun_start') {
            const cid = ev.parentCallId || ev.callId || ''
            apply((prev) => {
              const copy = [...prev]
              for (let i = copy.length - 1; i >= 0; i--) {
                const it = copy[i]
                if (it.kind === 'subagent' && it.phase === 'running' && (!cid || it.callId === cid)) {
                  copy[i] = {
                    ...it,
                    callId: cid || it.callId,
                    description: ev.name || it.description,
                  }
                  return copy
                }
              }
              return [...copy, {
                kind: 'subagent',
                callId: cid || `sub-${copy.length}`,
                description: ev.name || 'подагент',
                phase: 'running',
                steps: 0,
              }]
            })
          } else if (ev.type === 'subrun_step') {
            const cid = ev.parentCallId || ev.callId || ''
            const isErr = ev.name === 'error'
            apply((prev) => {
              const copy = [...prev]
              for (let i = copy.length - 1; i >= 0; i--) {
                const it = copy[i]
                if (it.kind === 'subagent' && (!cid || it.callId === cid)) {
                  copy[i] = {
                    ...it,
                    steps: it.steps + (isErr ? 0 : 1),
                    currentTool: isErr ? it.currentTool : (ev.name || it.currentTool),
                    ok: isErr ? false : it.ok,
                  }
                  return copy
                }
              }
              return copy
            })
          } else if (ev.type === 'subrun_end') {
            const cid = ev.parentCallId || ev.callId || ''
            let summary = ev.content || ''
            let files: string[] | undefined
            let tokens: number | undefined
            try {
              const parsed = JSON.parse(ev.content || '{}') as {
                summary?: string
                files?: string[]
                tokens?: number
                steps?: number
              }
              if (parsed.summary) summary = parsed.summary
              if (parsed.files) files = parsed.files
              if (typeof parsed.tokens === 'number') tokens = parsed.tokens
            } catch { /* plain text */ }
            apply((prev) => {
              const copy = [...prev]
              for (let i = copy.length - 1; i >= 0; i--) {
                const it = copy[i]
                if (it.kind === 'subagent' && (!cid || it.callId === cid)) {
                  copy[i] = {
                    ...it,
                    phase: 'done',
                    ok: ev.ok !== false,
                    summary,
                    files: files || it.files,
                    tokens: tokens ?? it.tokens,
                    currentTool: undefined,
                    description: ev.name || it.description,
                  }
                  return copy
                }
              }
              return copy
            })
          } else if (ev.type === 'tool_end') {
            setToolAsk((prev) => {
              if (prev && prev.sessionId === sid && ev.callId && prev.callId === ev.callId) return null
              if (prev && prev.sessionId === sid && !ev.callId && prev.name === (ev.name || '')) return null
              return prev
            })
            // task обычно закрыт через subrun_end; при ранней ошибке (disabled/limit)
            // subrun_end нет — добиваем карточку здесь.
            if (ev.name === 'task') {
              const cid = ev.callId || ''
              apply((prev) => {
                const copy = [...prev]
                for (let i = copy.length - 1; i >= 0; i--) {
                  const it = copy[i]
                  if (it.kind === 'subagent' && it.phase === 'running' && (!cid || it.callId === cid)) {
                    copy[i] = {
                      ...it,
                      phase: 'done',
                      ok: ev.ok !== false,
                      summary: it.summary || ev.content || '',
                      currentTool: undefined,
                    }
                    return copy
                  }
                }
                return copy
              })
            } else apply((prev) => {
              const copy = [...prev]
              for (let i = copy.length - 1; i >= 0; i--) {
                const it = copy[i]
                if (it.kind === 'tool' && it.phase === 'running' && it.name === (ev.name || it.name)) {
                  copy[i] = {
                    kind: 'tool',
                    name: it.name,
                    args: it.args,
                    result: ev.content || '',
                    phase: 'done',
                    ok: ev.ok,
                  }
                  return copy
                }
              }
              return [...copy, {
                kind: 'tool',
                name: ev.name || 'tool',
                args: '',
                result: ev.content || '',
                phase: 'done',
                ok: ev.ok,
              }]
            })
          } else if (ev.type === 'reconnect') {
            apply((prev) => [...prev, {kind: 'system', content: ev.content || 'reconnecting…'}])
          } else if (ev.type === 'done' || ev.type === 'persist') {
            // Хвост ответа мог не доехать до элемента чата (последний чанк): на
            // завершении доводим элемент из буфера дельт — только в сторону роста,
            // чтобы не затереть более длинный текст. Нужен только для done.
            const buf = ev.type === 'done' ? assistantBuf.current[key] || '' : ''
            if (buf) apply((prev) => growLastAssistant(prev, buf))
            // Диагностика доставки: бэкенд сообщает длину ответа, сравниваем с тем,
            // что реально дошло. Расхождение = потеря на пути к чату, а не в модели.
            const declared = ev.type === 'done' ? Number(ev.answerLen || 0) : 0
            if (declared > 0 && buf.length + 20 < declared) {
              apply((prev) => [...prev, {
                kind: 'system',
                content: `⚠ Диагностика: бэкенд выдал ${declared} симв., до чата дошло ${buf.length}. Текст целиком есть у модели — это потеря при доставке, сообщите разработчику.`,
              }])
            }
            closeReasoningIn(key, apply)
            finishRunUI(sid, runId)
            if (ev.type === 'done' && noWorkLeft(sid)) playEndSound()
            if (sid === activeSessionRef.current) setRetryVisible(false)
            void applyUsageStats()
            if (activeProviderRef.current === 'deepseek') void refreshDeepSeekBalance()
            if (activeProviderRef.current === 'kimi') void refreshKimiBalance()
          } else if (ev.type === 'error') {
            // Обрыв или отмена посреди ответа: уже показанный текст должен остаться
            // в чате, поэтому сначала дотягиваем элемент из буфера дельт, потом
            // закрываем прогон и пишем ошибку.
            const errBuf = assistantBuf.current[key] || ''
            if (errBuf) apply((prev) => growLastAssistant(prev, errBuf))
            finishRunUI(sid, runId)
            const errContent = ev.content || 'unknown'
            const canceled = /context canceled|context cancelled/i.test(errContent)
            if (canceled) {
              apply((prev) => [...prev, {kind: 'system', content: 'Остановлено'}])
              if (sid === activeSessionRef.current) setRetryVisible(false)
              return
            }
            apply((prev) => {
              const next: ChatItem[] = [...prev, {kind: 'system', content: `Error: ${errContent}`}]
              if (/402|Insufficient Balance/i.test(errContent)) {
                next.push({kind: 'system', content: 'Пополните баланс провайдера и нажмите Reconnect.'})
              }
              return next
            })
            if (sid === activeSessionRef.current) setRetryVisible(true)
          }
        } catch (err) {
          console.error('agent event', err)
        }
      })

      offTerm = EventsOn('terminal:data', (data: string) => {
        try {
          if (typeof data === 'string') xtermRef.current?.write(data)
        } catch {
          /* ignore */
        }
      })

      // Обновления: backend проверяет релиз на старте и присылает событие,
      // а прогресс загрузки/установки приходит отдельными событиями.
      offUpdate = EventsOn('update:available', (info: unknown) => {
        const rec = info && typeof info === 'object' ? (info as Record<string, any>) : null
        if (!rec || rec.available !== true) return
        setUpdateInfo(rec)
        setUpdateCheckSource(typeof rec.source === 'string' ? rec.source : '')
        setUpdateMirrorError(typeof rec.mirrorError === 'string' ? rec.mirrorError : '')
        setUpdateDismissed(false)
        setUpdatePhase('idle')
        setUpdateError('')
      })
      offUpdateProgress = EventsOn('update:progress', (p: unknown) => {
        const rec = p && typeof p === 'object' ? (p as Record<string, any>) : {}
        setUpdatePhase('downloading')
        setUpdateProgress({done: Number(rec.done) || 0, total: Number(rec.total) || 0})
      })
      offUpdateInstall = EventsOn('update:installing', () => setUpdatePhase('installing'))
      offProjects = EventsOn('projects:changed', () => {
        void ListProjects().then((v) => {
          const list = asList(v)
          setProjects(list)
          setActive((cur) => (cur && list.some((p) => p.path === cur.path) ? cur : list[0] ?? cur))
        }).catch(() => undefined)
      })
      // Native close confirmation is a question too — backend pings us to play
      // the same attention pop before the OS dialog appears.
      offAskSound = EventsOn('ask:sound', () => playAskSound())
      // Прогресс клонирования: этап, процент и подробность из gitx.
      offClone = EventsOn('clone:progress', (p: unknown) => {
        const rec = p && typeof p === 'object' ? (p as Record<string, any>) : {}
        setCloneProgress({
          phase: String(rec.phase || ''),
          percent: typeof rec.percent === 'number' ? rec.percent : -1,
          detail: String(rec.detail || ''),
        })
      })
    } catch {
      // runtime bindings not ready
    }

    return () => {
      window.clearInterval(peakTimer)
      window.clearInterval(balTimer)
      try {
        EventsOff('agent:event')
        EventsOff('terminal:data')
        EventsOff('update:available')
        EventsOff('update:progress')
        EventsOff('update:installing')
        offAgent?.()
        offTerm?.()
        offUpdate?.()
        offUpdateProgress?.()
        offUpdateInstall?.()
        EventsOff('projects:changed')
        EventsOff('ask:sound')
        EventsOff('clone:progress')
        offProjects?.()
        offAskSound?.()
        offClone?.()
      } catch {
        /* ignore */
      }
    }
  }, [setSessionItems, applyUsageStats, finishRunUI, playAskSound])

  useEffect(() => {
    const offNews = EventsOn('news:updated', () => { void loadProviderNews(false) })
    const offChat = EventsOn('chat:updated', (p: unknown) => {
      const path = String(p || '')
      if (!path || path !== String(activeProjectRef.current?.path || '')) return
      void restoreChatRef.current(path)
    })
    return () => { offNews?.(); offChat?.() }
  }, [])

  useEffect(() => {
    if (chatFindOpen) return
    const el = chatRef.current
    if (!el) return
    if (!stickToBottomRef.current) {
      // Пользователь читает историю: не дёргаем вниз, только помечаем, что
      // внизу появилось новое сообщение (точка на кнопке «вниз»).
      setScrollDownHasNew(true)
      setShowScrollDown(true)
      return
    }
    // Один scroll на кадр: несколько синхронных «прыжков вниз» за рендер дают
    // дёрганье, когда шапка/статус меняют высоту.
    const raf = requestAnimationFrame(() => { el.scrollTop = el.scrollHeight })
    return () => cancelAnimationFrame(raf)
  }, [items, busy, activeSessionId, chatFindOpen])

  const scrollChatToBottom = useCallback(() => {
    const el = chatRef.current
    if (!el) return
    stickToBottomRef.current = true
    smoothScrollRef.current = true
    setShowScrollDown(false)
    setScrollDownHasNew(false)
    el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' })
  }, [])

  // Доскролл вниз, пока лента «приклеена» к низу. Зовётся из эффекта на items и
  // из ResizeObserver: высота ленты растёт не только от новых сообщений (todo,
  // статус, раскрытие инструментов, картинки), и без этого окно «уезжает вверх».
  const pinIfStick = useCallback(() => {
    if (!stickToBottomRef.current) return
    const el = chatRef.current
    if (!el) return
    el.scrollTop = el.scrollHeight
  }, [])

  // ResizeObserver на внутренний контейнер ленты и сам скроллер: любое изменение
  // высоты контента или высоты окна → доскролл вниз, если мы у низа.
  const threadInnerRef = useRef<HTMLDivElement | null>(null)
  const stickObserverRef = useRef<ResizeObserver | null>(null)
  const setThreadInnerRef = useCallback((node: HTMLDivElement | null) => {
    stickObserverRef.current?.disconnect()
    stickObserverRef.current = null
    threadInnerRef.current = node
    if (!node || typeof ResizeObserver === 'undefined') return
    const ro = new ResizeObserver(() => pinIfStick())
    ro.observe(node)
    if (node.parentElement) ro.observe(node.parentElement)
    stickObserverRef.current = ro
  }, [pinIfStick])
  useEffect(() => () => { stickObserverRef.current?.disconnect() }, [])

  // Прогон завершился: если пользователь не отлистывал историю — доводим ленту
  // до самого низа. Финальный блок может дорастать уже после последнего чанка
  // стрима (подсветка кода, картинки, раскрытие markdown), поэтому «доводим»
  // несколько раз, пока раскладка не успокоится. Если читал историю — не
  // трогаем, кнопка «вниз» уже показывает, что внизу есть новое.
  useEffect(() => {
    const wasBusy = scrollPrevBusyRef.current
    scrollPrevBusyRef.current = busy
    if (!wasBusy || busy) return
    if (!stickToBottomRef.current) return
    const pin = () => {
      const el = chatRef.current
      if (!el || !stickToBottomRef.current) return
      smoothScrollRef.current = false
      el.scrollTop = el.scrollHeight
    }
    pin()
    const t1 = window.setTimeout(pin, 120)
    const t2 = window.setTimeout(pin, 480)
    setShowScrollDown(false)
    setScrollDownHasNew(false)
    return () => {
      window.clearTimeout(t1)
      window.clearTimeout(t2)
    }
  }, [busy])

  useEffect(() => {
    chatFindOpenRef.current = chatFindOpen
  }, [chatFindOpen])

  useEffect(() => {
    chatFindIndexRef.current = chatFindIndex
  }, [chatFindIndex])

  useEffect(() => {
    if (!chatFindOpen) {
      const el = chatRef.current
      if (el) clearChatFindMarks(el)
      chatFindHitsRef.current = []
      chatFindQueryDebounced.current = ''
      setChatFindCount(0)
      return
    }
    const id = window.requestAnimationFrame(() => {
      chatFindInputRef.current?.focus()
      chatFindInputRef.current?.select()
    })
    return () => window.cancelAnimationFrame(id)
  }, [chatFindOpen])

  // Debounced find: typing must not re-scan on every key.
  // CSS Highlight API keeps the scan cheap; debounce still avoids storms.
  useEffect(() => {
    if (!chatFindOpen) return
    const root = chatRef.current
    if (!root) return
    const q = chatFindQuery
    const queryChanged = q !== chatFindQueryDebounced.current
    // Pause after typing; slower while the agent streams new DOM.
    const delay = queryChanged ? 180 : busy ? 400 : 100
    const id = window.setTimeout(() => {
      chatFindRunAt.current = performance.now()
      chatFindQueryDebounced.current = q
      const res = applyChatFindMarks(root, q)
      chatFindHitsRef.current = res.hits
      setChatFindCount(res.count)
      focusChatFindHit(res.hits, chatFindIndexRef.current, {
        scroll: queryChanged,
        smooth: false,
      })
    }, delay)
    return () => window.clearTimeout(id)
  }, [chatFindOpen, chatFindQuery, items, busy, activeSessionId])

  // Navigation (↑/↓, F3) only moves the current highlight — no re-scan.
  useEffect(() => {
    if (!chatFindOpen) return
    focusChatFindHit(chatFindHitsRef.current, chatFindIndex, {scroll: true, smooth: false})
  }, [chatFindOpen, chatFindIndex])

  // Drain this session's queue when its own agent is idle. The message is only
  // removed after the run actually started (or was surfaced as an error with a
  // Retry button), so a race (project switch, session still finishing) can never
  // swallow a question — and a transient busy/refusal is retried instead of
  // leaving the queue stuck.
  useEffect(() => {
    if (!activeSessionId || busy) return
    if (queue.length === 0) return
    let cancelled = false
    let timer: number | undefined
    const tick = () => {
      if (cancelled) return
      void flushQueue(activeSessionId).then((ok) => {
        if (cancelled) return
        const idle = !busyBySessionRef.current[activeSessionId]
        const left = asList(queuesRef.current[activeSessionId]).length > 0
        if (idle && left) {
          timer = window.setTimeout(tick, ok ? 120 : 300)
        }
      })
    }
    timer = window.setTimeout(tick, 150)
    return () => {
      cancelled = true
      if (timer) window.clearTimeout(timer)
    }
  }, [activeSessionId, busy, queue, flushQueue])

  async function refreshArchives() {
    try {
      const rows = await ListArchivedChats()
      const mapped = asList(rows).map((r) => mapArchivedFromGo(r)).filter((c): c is ArchiveChat => c != null)
      setArchives(mapped)
      return mapped
    } catch {
      setArchives([])
      return [] as ArchiveChat[]
    }
  }

  // Persist active chat after quiet period.
  // Guards: never save an empty transcript, and never save a session that is
  // not part of the currently open project (stale id from a project switch
  // would otherwise overwrite the other project's chat).
  useEffect(() => {
    if (!active || !activeSessionId || items.length === 0) return
    if (!sessions.some((s) => s.id === activeSessionId)) return
    const t = window.setTimeout(() => {
      void persistSession(activeSessionId)
    }, 1500)
    return () => window.clearTimeout(t)
  }, [items, active, activeSessionId, sessions, persistSession])

  async function refreshSessions(projectPath?: string) {
    try {
      const path = projectPath || activeProjectRef.current?.path || ''
      const bundle = await ListChatSessions(path)
      const list = asList(bundle?.sessions).map((s) => ({
        id: String(s.id),
        title: String(s.title || 'Chat'),
        model: String((s as {model?: string}).model || ''),
        providerId: String((s as {providerId?: string}).providerId || ''),
      }))
      setSessions(list)
      const aid = String(bundle?.activeId || list[0]?.id || '')
      if (aid) setActiveSessionId(aid)
      return {list, activeId: aid, bundle}
    } catch {
      return {list: [] as ChatSessionMeta[], activeId: '', bundle: null}
    }
  }

  // Восстановление чата должно быть НЕразрушающим: раньше любая ошибка в цепочке
  // (ListChatSessions → LoadChatTranscript → JSON.parse → applyUsageStats) уходила
  // в общий catch и молча обнуляла состояние — пустые вкладки, пустой чат, «как
  // будто заданий не было». Теперь: ошибку показываем, состояние не трогаем,
  // а пустой транскрипт при живой истории пересобираем из истории сессии.
  async function loadTranscriptOnce(projectPath: string) {
    const bundle = await ListChatSessions(projectPath)
    const list = asList((bundle as any)?.sessions).map((s: any) => ({
      id: String(s.id || ''),
      title: String(s.title || ''),
      model: String(s.model || ''),
    }))
    const transcript = await LoadChatTranscript(projectPath)
    const activeId = String(transcript?.sessionId || (bundle as any)?.activeId || list[0]?.id || '')
    let items: ChatItem[] = []
    try {
      const parsed = JSON.parse(transcript?.itemsJson || '[]')
      if (Array.isArray(parsed) && parsed.length > 0) items = parsed as ChatItem[]
    } catch (e) {
      void LogUIError('restore-chat', `itemsJson не разобрался: ${String(e)}`).catch(() => undefined)
    }
    // Транскрипт пуст, а история сессии на диске жива (типичный случай после
    // мягкой перезагрузки WebView): пересобираем реплики из истории.
    const historyLen = Number((transcript as any)?.historyLen || 0)
    if (items.length === 0 && activeId && historyLen > 0) {
      try {
        const rebuilt = await RestoreItemsFromHistory(projectPath, activeId)
        const parsed = JSON.parse(rebuilt || '[]')
        if (Array.isArray(parsed) && parsed.length > 0) {
          items = parsed as ChatItem[]
          void LogUIError('restore-chat', `транскрипт пуст — восстановил ${parsed.length} реплик из истории (${historyLen} сообщений)`).catch(() => undefined)
          items = [...items, {kind: 'system', content: `↩ Чат восстановлен из истории сессии (${parsed.length} реплик): транскрипт на диске оказался пустым.`}] as ChatItem[]
        }
      } catch (e) {
        void LogUIError('restore-chat', `пересборка из истории не удалась: ${String(e)}`).catch(() => undefined)
      }
    }
    return {list, activeId, items}
  }

  async function restoreChat(projectPath: string) {
    let attempt: {list: ChatSessionMeta[]; activeId: string; items: ChatItem[]} | null = null
    let lastErr: unknown = null
    for (let i = 0; i < 2 && !attempt; i++) {
      try {
        attempt = await loadTranscriptOnce(projectPath)
      } catch (e) {
        lastErr = e
        // Один повтор: после перезагрузки WebView бэкенд может быть занят
        // записью большого транскрипта или стартом прогона.
        await new Promise((r) => window.setTimeout(r, 350))
      }
    }
    if (!attempt) {
      const msg = `⚠ Не удалось восстановить чат: ${String(lastErr)}. История на диске цела — повторим автоматически.`
      void LogUIError('restore-chat', `restore failed: ${String(lastErr)}`).catch(() => undefined)
      if (activeSessionId && itemsBySessionRef.current[activeSessionId]?.length) {
        setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: msg}])
      }
      // Транзиентный сбой (бэкенд занят большим сохранением/стартом прогона)
      // лечится повтором — но не бесконечно.
      if (restoreRetryRef.current < 3) {
        restoreRetryRef.current += 1
        window.setTimeout(() => void restoreChat(projectPath), 1200 * restoreRetryRef.current)
      }
      return
    }
    restoreRetryRef.current = 0
    const {list, activeId, items} = attempt
    // У идущего прогона текст в памяти свежее, чем на диске: запись отложенная,
    // и disk-версия отстаёт на чанк (а то и на половину ответа). Раньше сюда
    // подставлялся disk-вариант, и переход в идущий чат откатывал ответ к
    // последнему сохранённому чанку — в чате оставался обрыв посреди фразы.
    const hasLive = Boolean(activeId && busyBySessionRef.current[activeId])
    const liveItems = activeId ? itemsBySessionRef.current[activeId] : undefined
    const loaded: ChatItem[] = items.length > 0
      ? items
      : [{kind: 'system', content: 'Чат с агентом. История пуста — задайте задачу. Можно вставить скриншот (Ctrl+V) или перетащить файл.'}]
    const base = hasLive && liveItems && liveItems.length > 0 ? liveItems : loaded
    const staged = hasLive ? {items: base, changed: false} : markInterruptedSteps(base)
    if (staged.changed) setInterruptedSeen(true)
    const chatItems = staged.items
    setSessions(list)
    if (activeId) {
      setItemsBySession((prev) => ({...prev, [activeId]: chatItems}))
      setActiveSessionId(activeId)
      applyRetryState(chatItems)
    } else if (list[0]) {
      setItemsBySession((prev) => ({...prev, [list[0].id]: chatItems}))
      setActiveSessionId(list[0].id)
      applyRetryState(chatItems)
    }
    // Статистика/каталог моделей — отдельно: их сбой не должен стирать чат.
    void applyUsageStats().catch((e) => {
      void LogUIError('restore-usage', String(e)).catch(() => undefined)
    })
  }

  async function switchSession(id: string) {
    if (!id || id === activeSessionId) return
    stickToBottomRef.current = true // в другом чате показываем актуальный низ
    smoothScrollRef.current = false
    setShowScrollDown(false)
    setScrollDownHasNew(false)
    if (activeSessionId) {
      try {
        await persistSession(activeSessionId)
      } catch { /* ignore */ }
    }
    try {
      const raw = await SwitchChatSession(id)
      let loadedItems: ChatItem[] = []
      try {
        const parsed = JSON.parse(raw || '[]')
        if (Array.isArray(parsed) && parsed.length > 0) loadedItems = parsed as ChatItem[]
      } catch (e) {
        void LogUIError('switch-chat', `itemsJson не разобрался: ${String(e)}`).catch(() => undefined)
      }
      if (loadedItems.length === 0) {
        // Транскрипт пуст, но история сессии может быть жива — пересобираем.
        try {
          const rebuilt = JSON.parse((await RestoreItemsFromHistory(active?.path || '', id)) || '[]')
          if (Array.isArray(rebuilt) && rebuilt.length > 0) {
            loadedItems = rebuilt as ChatItem[]
            void LogUIError('switch-chat', `транскрипт пуст — восстановил ${rebuilt.length} реплик из истории`).catch(() => undefined)
          }
        } catch (e) {
          void LogUIError('switch-chat', `пересборка из истории не удалась: ${String(e)}`).catch(() => undefined)
        }
      }
      if (loadedItems.length === 0) {
        loadedItems = [{kind: 'system', content: 'Новый чат. Задайте задачу или вставьте файл/скриншот.'}]
      }
      // См. restoreChat: диск не должен затирать чат, в котором идёт прогон.
      const hasLive = Boolean(busyBySessionRef.current[id])
      const liveItems = itemsBySessionRef.current[id]
      const base = hasLive && liveItems && liveItems.length > 0 ? liveItems : loadedItems
      const staged = hasLive ? {items: base, changed: false} : markInterruptedSteps(base)
      if (staged.changed) setInterruptedSeen(true)
      const chatItems = staged.items
      setActiveSessionId(id)
      setItemsBySession((prev) => ({...prev, [id]: chatItems}))
      applyRetryState(chatItems)
      setSessions((prev) => prev.map((s) => s.id === id ? s : s))
      await refreshSessions()
      setActiveSessionId(id)
      await applyUsageStats()
    } catch (e) {
      setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
    }
  }

  async function createSession(): Promise<string> {
    if (activeSessionId) {
      try { await persistSession(activeSessionId) } catch { /* ignore */ }
    }
    const sess = await NewChatSession('')
    const id = String(sess.id)
    const empty: ChatItem[] = [{kind: 'system', content: 'Новый чат. Можно вести параллельные задачи в разных вкладках.'}]
    setSessions((prev) => [...prev, {id, title: String(sess.title || 'Chat'), model: ''}])
    setItemsBySession((prev) => ({...prev, [id]: empty}))
    setActiveSessionId(id)
    await refreshSessions()
    setActiveSessionId(id)
    await applyUsageStats()
    // Новый чат — курсор сразу в поле ввода задания.
    focusComposer()
    return id
  }

  function startRename(id: string, title: string) {
    setEditingTabId(id)
    setEditingTitle(title || 'Chat')
  }

  async function commitRename(id: string) {
    const title = editingTitle.trim()
    setEditingTabId('')
    if (!title) return
    setSessions((prev) => prev.map((s) => s.id === id ? {...s, title} : s))
    try {
      await RenameChatSession(id, title)
    } catch (e) {
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
    }
  }

  /** Дефолтное имя чата («Chat», «Chat 7», пусто) — только такое заменяем сами. */
  function isDefaultChatTitle(title: string): boolean {
    const t = String(title || '').trim()
    return t === '' || /^chat(\s+\d+)?$/i.test(t)
  }

  /**
   * Короткое имя чата по первому вопросу, как в Cursor: «Chat 3» → «Разбор
   * NDIS-портов». Ставим сразу, чтобы вкладка не ждала сохранения; бэкенд делает
   * то же самое при старте прогона, поэтому имя не потеряется.
   */
  async function maybeAutoTitleChat(sid: string, text: string) {
    if (!sid || !text.trim() || autoTitleRef.current[sid]) return
    const cur = asList(sessions).find((s) => s.id === sid)
    if (cur && !isDefaultChatTitle(cur.title)) return
    autoTitleRef.current[sid] = true
    try {
      const title = String(await SuggestChatTitle(text) || '').trim()
      if (!title) return
      setSessions((prev) => prev.map((s) => (s.id === sid && isDefaultChatTitle(s.title) ? {...s, title} : s)))
      await RenameChatSession(sid, title)
    } catch {
      /* имя чата — удобство: молчим, прогон важнее */
    } finally {
      delete autoTitleRef.current[sid]
    }
  }

  async function removeSession(id: string) {
    if (sessions.length <= 1) {
      // Do not silently wipe the last chat: this branch is unreachable from
      // the tab UI (x is hidden for a single tab). Keep the data safe.
      return
    }
    const raw = await DeleteChatSession(id)
    const parsed = JSON.parse(raw || '[]')
    const {activeId} = await refreshSessions()
    const chatItems: ChatItem[] = Array.isArray(parsed) && parsed.length > 0
      ? parsed as ChatItem[]
      : [{kind: 'system', content: 'Чат с агентом.'}]
    if (activeId) {
      setItemsBySession((prev) => {
        const next = {...prev}
        delete next[id]
        next[activeId] = chatItems
        return next
      })
      setActiveSessionId(activeId)
    }
  }

  async function confirmCloseChat() {
    const id = pendingCloseChatId
    setPendingCloseChatId(null)
    if (!id) return
    try {
      await removeSession(id)
    } catch (e) {
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
    }
  }

  async function openRuleEditor(r: RuleInfo) {
    try {
      const text = await ReadCursorRule(r.path)
      setRuleEdit({path: r.path, name: r.name, source: r.source, text, saving: false, error: ''})
    } catch (e) {
      setRuleEdit({
        path: r.path,
        name: r.name,
        source: r.source,
        text: r.content || '',
        saving: false,
        error: String(e),
      })
    }
  }

  async function saveRuleEditor() {
    if (!ruleEdit) return
    setRuleEdit((prev) => prev ? {...prev, saving: true, error: ''} : prev)
    try {
      await WriteCursorRule(ruleEdit.path, ruleEdit.text)
      setRuleEdit(null)
      await refreshRules(true)
    } catch (e) {
      setRuleEdit((prev) => prev ? {...prev, saving: false, error: String(e)} : prev)
    }
  }

  async function archiveChat() {
    if (!activeSessionId) return
    const sess = sessions.find((s) => s.id === activeSessionId)
    const title = sess?.title || 'Chat'
    try {
      const raw = await ArchiveChatSession(activeSessionId, title)
      const parsed = JSON.parse(raw || '[]')
      const chatItems: ChatItem[] = Array.isArray(parsed) && parsed.length > 0
        ? parsed as ChatItem[]
        : [{kind: 'system', content: 'Новый чат. Задайте задачу или вставьте файл/скриншот.'}]
      const {activeId} = await refreshSessions()
      if (activeId) {
        setItemsBySession((prev) => {
          const next = {...prev}
          delete next[activeSessionId]
          next[activeId] = chatItems
          return next
        })
        setActiveSessionId(activeId)
      }
      void refreshArchives()
    } catch (e) {
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
    }
  }

  function readFileAsPending(file: File): Promise<PendingAtt> {
    return new Promise((resolve, reject) => {
      const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
      const isImage = file.type.startsWith('image/') || /\.(png|jpe?g|gif|webp|bmp)$/i.test(file.name)
      if (isImage) {
        const reader = new FileReader()
        reader.onload = () => resolve({
          id,
          name: file.name || 'image.png',
          mime: file.type || 'image/png',
          isImage: true,
          dataUrl: String(reader.result || ''),
        })
        reader.onerror = () => reject(reader.error)
        reader.readAsDataURL(file)
        return
      }
      // text-ish files inline; binary kept as name-only hint
      const textLike = file.type.startsWith('text/')
        || /\.(txt|md|json|ya?ml|toml|csv|go|ts|tsx|js|jsx|py|rs|java|c|cpp|h|cs|html|css|xml|sql|sh|ps1|log)$/i.test(file.name)
        || file.type === 'application/json'
        || file.type === 'application/xml'
      if (textLike && file.size <= 512_000) {
        const reader = new FileReader()
        reader.onload = () => resolve({
          id,
          name: file.name || 'file.txt',
          mime: file.type || 'text/plain',
          isImage: false,
          text: String(reader.result || ''),
        })
        reader.onerror = () => reject(reader.error)
        reader.readAsText(file)
        return
      }
      // Офисные/ODF-контейнеры: отправляем байты бэку, он распакует текст
      // (xlsx/docx/pptx/odt) — иначе до модели доезжало только имя файла.
      const extractable = /\.(xlsx|xlsm|docx|pptx|odt|ods|odp|fodt|fods|fodp|pdf)$/i.test(file.name)
      if (extractable && file.size <= 5_000_000) {
        const reader = new FileReader()
        reader.onload = () => resolve({
          id,
          name: file.name || 'file',
          mime: file.type || 'application/octet-stream',
          isImage: false,
          dataUrl: String(reader.result || ''),
        })
        reader.onerror = () => reject(reader.error)
        reader.readAsDataURL(file)
        return
      }
      resolve({
        id,
        name: file.name || 'file.bin',
        mime: file.type || 'application/octet-stream',
        isImage: false,
        text: `(binary file ${file.name}, ${file.size} bytes — save into the workspace and use tools)`,
      })
    })
  }

  async function addFiles(fileList: FileList | File[]) {
    const arr = Array.from(fileList || [])
    if (!arr.length) return
    const next: PendingAtt[] = []
    for (const f of arr) {
      try {
        next.push(await readFileAsPending(f))
      } catch {
        /* skip bad file */
      }
    }
    if (next.length) setPendingAtts((p) => [...p, ...next])
  }

  useEffect(() => {
    void restoreChat('')
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // Global in-app hotkeys: Ctrl-F chat find, Esc close find, Ctrl-Shift-T terminal, Ctrl-Shift-S settings.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const mod = e.ctrlKey || e.metaKey
      if (mod && !e.altKey && !e.shiftKey && e.code === 'KeyF') {
        e.preventDefault()
        setChatFindOpen((open) => {
          if (open) {
            setChatFindQuery('')
            setChatFindIndex(0)
            return false
          }
          return true
        })
        return
      }
      if (chatFindOpenRef.current && e.key === 'Escape') {
        e.preventDefault()
        setChatFindOpen(false)
        setChatFindQuery('')
        setChatFindIndex(0)
        return
      }
      if (chatFindOpenRef.current && e.code === 'F3') {
        e.preventDefault()
        setChatFindIndex((i) => (e.shiftKey ? i - 1 : i + 1))
        return
      }
      if (e.ctrlKey && e.shiftKey && e.code === 'KeyT') {
        e.preventDefault()
        void toggleTerminal(!showTerm)
        return
      }
      if (e.ctrlKey && e.shiftKey && e.code === 'KeyS') {
        e.preventDefault()
        setSettingsVisible((v) => !v)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [showTerm])

  useEffect(() => {
    if (!showTerm) {
      StopTerminal().catch(() => undefined)
      if (xtermRef.current) {
        xtermRef.current.dispose()
        xtermRef.current = null
        fitRef.current = null
      }
      return
    }
    const syncPtySize = () => {
      const t = xtermRef.current
      if (!t) return
      TerminalResize(t.cols, t.rows).catch(() => undefined)
    }
    if (!termRef.current || xtermRef.current) {
      requestAnimationFrame(() => {
        try {
          fitRef.current?.fit()
          syncPtySize()
        } catch {
          /* ignore */
        }
      })
      return
    }
    try {
      const term = new Terminal({
        convertEol: true,
        cursorBlink: true,
        fontSize: 13,
        fontFamily: monoFontStack(monoFont),
        theme: {background: '#0d0d0d', foreground: '#c8f7c5'},
      })
      const fit = new FitAddon()
      term.loadAddon(fit)
      term.open(termRef.current)
      try {
        fit.fit()
        TerminalResize(term.cols, term.rows).catch(() => undefined)
      } catch {
        /* container may still be 0-sized */
      }
      term.onData((data) => {
        TerminalWrite(data).catch(() => undefined)
      })
      xtermRef.current = term
      fitRef.current = fit
      StartTerminal()
        .then(() => syncPtySize())
        .catch(() => undefined)
      const onResize = () => {
        try {
          fit.fit()
          syncPtySize()
        } catch {
          /* ignore */
        }
      }
      window.addEventListener('resize', onResize)
      return () => window.removeEventListener('resize', onResize)
    } catch (err) {
      console.error('terminal init failed', err)
    }
  }, [showTerm])

  useEffect(() => {
    if (!showTerm || !termRef.current) return
    const fitNow = () => {
      try {
        fitRef.current?.fit()
        const t = xtermRef.current
        if (t) TerminalResize(t.cols, t.rows).catch(() => undefined)
      } catch {
        /* ignore */
      }
    }
    const id = requestAnimationFrame(fitNow)
    const ro = typeof ResizeObserver !== 'undefined' ? new ResizeObserver(() => fitNow()) : null
    ro?.observe(termRef.current)
    return () => {
      cancelAnimationFrame(id)
      ro?.disconnect()
    }
  }, [showTerm, layout.terminalH])

  useEffect(() => {
    if (!projectCtx && !todoCtx && !quoteCtx) return
    const onDown = (e: MouseEvent) => {
      const t = e.target as Node | null
      const menu = document.querySelector('.nc-ctx-menu')
      if (menu && t && menu.contains(t)) return
      setProjectCtx(null)
      setTodoCtx(null)
      setQuoteCtx(null)
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setProjectCtx(null)
        setTodoCtx(null)
        setQuoteCtx(null)
      }
    }
    window.addEventListener('mousedown', onDown)
    window.addEventListener('keydown', onKey)
    return () => {
      window.removeEventListener('mousedown', onDown)
      window.removeEventListener('keydown', onKey)
    }
  }, [projectCtx, todoCtx, quoteCtx])

  useEffect(() => {
    if (!projectMenu) return
    const onDown = (e: MouseEvent) => {
      const t = e.target as Node | null
      if (t && projectMenuRef.current?.contains(t)) return
      setProjectMenu(false)
      setMenuPos(null)
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setProjectMenu(false)
        setMenuPos(null)
      }
    }
    window.addEventListener('mousedown', onDown)
    window.addEventListener('keydown', onKey)
    return () => {
      window.removeEventListener('mousedown', onDown)
      window.removeEventListener('keydown', onKey)
    }
  }, [projectMenu])

  async function openPicked() {
    setProjectMenu(false)
    try {
      const dir = await PickProjectDir()
      if (!dir) return
      await openProject(dir)
    } catch (e) {
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
    }
  }

  // "Create project" starts from the folder the user created a project in last
  // (backend default), so the common case is: type a name, press Создать.
  async function openNewProject() {
    setProjectMenu(false)
    setNewProjectErr('')
    let parent = ''
    try {
      parent = await DefaultProjectParentDir()
    } catch {
      /* pick the folder manually */
    }
    setNewProject({name: '', parent})
  }

  async function pickNewProjectParent() {
    try {
      const dir = await PickProjectParentDir()
      if (!dir) return
      setNewProject((prev) => (prev ? {...prev, parent: dir} : prev))
    } catch (e) {
      setNewProjectErr(String(e))
    }
  }

  async function createNewProject() {
    if (!newProject) return
    setNewProjectBusy(true)
    setNewProjectErr('')
    try {
      const p = await CreateProject(newProject.parent, newProject.name)
      setNewProject(null)
      await openProject(p.path)
    } catch (e) {
      setNewProjectErr(String(e))
    } finally {
      setNewProjectBusy(false)
    }
  }

  function closeNewProject() {
    if (newProjectBusy) return
    setNewProject(null)
    setNewProjectErr('')
  }

  function openCloneDlg() {
    setProjectMenu(false)
    setCloneDlg({url: '', parent: ''})
    setCloneTarget('')
    setCloneErr('')
    setCloneBusy(false)
  }

  function openArchivesView() {
    setProjectMenu(false)
    setArchiveView(null)
    setArchiveProjectFilter('')
    setShowArchives(true)
    void refreshArchives()
  }

  async function openArchivedChat(c: ArchiveChat) {
    if (!c.fileName) {
      setArchiveView(c)
      return
    }
    try {
      const raw = await LoadArchivedChat(c.fileName)
      const full = mapArchivedFromGo(raw, true)
      if (full) setArchiveView(full)
    } catch {
      // Метаданные уже на экране — показываем их, если полный чат не загрузился.
      setArchiveView(c)
    }
  }

  function toggleShowFiles() {
    setProjectMenu(false)
    setShowTree((v) => {
      const next = !v
      SaveShowFiles(next).catch(() => undefined)
      return next
    })
  }

  function openModelPricesView() {
    setProjectMenu(false)
    setShowPrices(true)
    if (modelPrices.length === 0) {
      setPricesLoading(true)
      ListModelPrices()
        .then((rows) => {
          const list = asList(rows).map((r) => {
            const o = (r || {}) as unknown as Record<string, unknown>
            return {
              provider: String(o.provider || o.Provider || ''),
              model: String(o.model || o.Model || ''),
              inputUsd: Number(o.inputUsd ?? o.InputUSD ?? 0) || 0,
              outputUsd: Number(o.outputUsd ?? o.OutputUSD ?? 0) || 0,
              cacheHitUsd: Number(o.cacheHitUsd ?? o.CacheHitUSD ?? 0) || 0,
              strength: Number(o.strength ?? o.Strength ?? 0) || 0,
              note: String(o.note || o.Note || ''),
              free: Boolean(o.free ?? o.Free),
            } as ModelPriceRow
          })
          setModelPrices(list)
        })
        .catch(() => setModelPrices([]))
        .finally(() => setPricesLoading(false))
    }
  }

  /** Menu → Settings открывает панель настроек, Menu → Hide Settings закрывает (Ctrl+Shift+S — как раньше). */
  function toggleSettingsView() {
    setProjectMenu(false)
    setSettingsVisible((v) => !v)
  }

  function openAbout() {
    setProjectMenu(false)
    setShowAbout(true)
  }

  function exitApp() {
    // RequestExit спрашивает так же, как крестик окна: активный прогон или
    // неотправленный текст не теряются молча.
    void RequestExit()
  }

  /** Диалог «New workspace»: пустой или с заранее заданными папками. */
  function openWorkspaceDlg(seed: string[] = []) {
    setProjectMenu(false)
    setProjectCtx(null)
    setWsDlg({key: '', name: '', roots: seed, err: '', busy: false})
  }

  /**
   * Пункт меню «Workspace…»: у открытого workspace правит его папки; у обычного
   * проекта создаёт новый workspace, уже с папкой(ами) этого проекта — сам проект
   * и его чаты при этом не меняются.
   */
  function openWorkspaceFromActive() {
    setProjectMenu(false)
    if (!active) return
    if (active.workspace) {
      editWorkspace(active)
      return
    }
    const seed = (active.roots && active.roots.length > 0 ? active.roots : [active.path])
    openWorkspaceDlg(seed)
  }

  function editWorkspace(p: Project) {
    setProjectMenu(false)
    setProjectCtx(null)
    setWsDlg({key: p.path, name: p.name, roots: [...(p.roots ?? [])], err: '', busy: false})
  }

  function wsAddRoots(dirs: string[]) {
    setWsDlg((prev) => {
      if (!prev) return prev
      const have = new Set(prev.roots.map((r) => r.toLowerCase()))
      const next = [...prev.roots]
      for (const d of dirs) {
        if (d && !have.has(d.toLowerCase())) {
          have.add(d.toLowerCase())
          next.push(d)
        }
      }
      return {...prev, roots: next, err: ''}
    })
  }

  async function wsPickFolder() {
    try {
      const dir = await PickProjectRootDir()
      if (dir) wsAddRoots([dir])
    } catch (e) {
      setWsDlg((prev) => (prev ? {...prev, err: String(e)} : prev))
    }
  }

  function wsRemoveRoot(root: string) {
    setWsDlg((prev) => (prev ? {...prev, roots: prev.roots.filter((r) => r !== root), err: ''} : prev))
  }

  function wsMoveRoot(root: string, delta: -1 | 1) {
    setWsDlg((prev) => {
      if (!prev) return prev
      const i = prev.roots.indexOf(root)
      const j = i + delta
      if (i < 0 || j < 0 || j >= prev.roots.length) return prev
      const next = [...prev.roots]
      ;[next[i], next[j]] = [next[j], next[i]]
      return {...prev, roots: next}
    })
  }

  async function saveWorkspaceDlg() {
    if (!wsDlg || wsDlg.busy) return
    if (wsDlg.roots.length === 0) {
      setWsDlg({...wsDlg, err: 'Добавьте хотя бы одну папку'})
      return
    }
    setWsDlg({...wsDlg, busy: true, err: ''})
    try {
      if (wsDlg.key) {
        const p = await UpdateWorkspace(wsDlg.key, wsDlg.name, wsDlg.roots)
        setProjects(asList(await ListProjects()))
        if (active?.path === p.path) {
          setActive(p)
          setExpanded({})
          await refreshFiles('.')
          void refreshRules()
        }
        setWsDlg(null)
        return
      }
      const p = await CreateWorkspace(wsDlg.name, wsDlg.roots)
      setWsDlg(null)
      await openProject(p.path)
    } catch (e) {
      setWsDlg((prev) => (prev ? {...prev, busy: false, err: String(e)} : prev))
    }
  }

  /**
   * Папки, брошенные в окно. Открыт диалог workspace — добавляем в него; открыт
   * workspace — дописываем в него; обычный проект не трогаем, а предлагаем
   * собрать workspace из его папки и брошенных.
   */
  async function dropFoldersIntoWorkspace(paths: string[]) {
    if (paths.length === 0) return
    const dirs: string[] = []
    for (const p of paths) {
      try {
        if (await PathIsDir(p)) dirs.push(p)
      } catch {
        /* путь не читается — пропускаем */
      }
    }
    if (dirs.length === 0) return
    if (wsDlg) {
      wsAddRoots(dirs)
      return
    }
    if (active?.workspace) {
      try {
        const p = await AddProjectRoots(active.path, dirs)
        setActive(p)
        setProjects(asList(await ListProjects()))
        await refreshFiles('.')
        void refreshRules()
      } catch (e) {
        if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
      }
      return
    }
    const base = active ? (active.roots && active.roots.length > 0 ? active.roots : [active.path]) : []
    openWorkspaceDlg([...base, ...dirs.filter((d) => !base.includes(d))])
  }

  function closeCloneDlg() {
    cloneGenRef.current += 1
    if (cloneBusy) {
      void CancelClone()
    }
    setCloneDlg(null)
    setCloneErr('')
    setCloneTarget('')
    setCloneBusy(false)
  }

  async function pickCloneParent() {
    try {
      const dir = await PickProjectDir()
      if (!dir) return
      setCloneDlg((prev) => (prev ? {...prev, parent: dir} : prev))
    } catch {
      /* отмена выбора папки — не ошибка */
    }
  }

  // Папку (или несколько) можно бросить в окно — станет корнем рабочей области.
  // Слушатель вешаем один раз, обработчик берём из ref, чтобы не перевешивать его
  // на каждый рендер.
  const dropFoldersRef = useRef<(paths: string[]) => Promise<void>>(async () => {})
  useEffect(() => {
    dropFoldersRef.current = dropFoldersIntoWorkspace
  })
  useEffect(() => {
    try {
      OnFileDrop((_x: number, _y: number, paths: string[]) => {
        void dropFoldersRef.current(paths)
      }, false)
    } catch {
      // runtime bindings not ready
    }
    return () => {
      try {
        OnFileDropOff()
      } catch {
        /* ignore */
      }
    }
  }, [])

  async function runClone() {
    if (!cloneDlg || cloneBusy) return
    const url = cloneDlg.url.trim()
    const parent = cloneDlg.parent
    if (!url || !parent) return
    const gen = ++cloneGenRef.current
    setCloneBusy(true)
    setCloneErr('')
    setCloneProgress(null)
    try {
      const res = await CloneRepo(url, parent)
      if (cloneGenRef.current !== gen) return
      setCloneDlg(null)
      setCloneTarget('')
      const path = String((res as {path?: string})?.path || '')
      if (path) await openProject(path)
      setProjects(asList(await ListProjects()))
    } catch (e) {
      if (cloneGenRef.current !== gen) return
      const msg = String(e)
      if (/клонирование отменено/i.test(msg)) {
        setCloneDlg(null)
        setCloneTarget('')
        return
      }
      setCloneErr(msg)
    } finally {
      if (cloneGenRef.current === gen) {
        setCloneBusy(false)
        setCloneProgress(null)
      }
    }
  }

  // Предпросмотр папки: считаем на бэкенде, чтобы имя репозитория разбиралось
  // там же, где идёт клонирование.
  useEffect(() => {
    if (!cloneDlg) return
    const url = cloneDlg.url.trim()
    if (!url || !cloneDlg.parent) {
      setCloneTarget('')
      return
    }
    let alive = true
    const timer = window.setTimeout(() => {
      void CloneTargetPath(url, cloneDlg.parent)
        .then((path) => {
          if (alive) setCloneTarget(String(path || ''))
        })
        .catch(() => {
          if (alive) setCloneTarget('')
        })
    }, 250)
    return () => {
      alive = false
      window.clearTimeout(timer)
    }
  }, [cloneDlg])

  async function toggleProjectLock(path: string, locked: boolean) {
    try {
      await SetProjectLocked(path, locked)
      setProjects((list) => asList(list).map((p) => (p.path === path ? {...p, locked} : p)))
    } catch {
      /* the projects:changed event will resync the list anyway */
    }
  }

  // Клик по проекту = «сейчас пишу запрос»: курсор сразу в поле ввода, в конец
  // уже набранного текста. Без этого фокус остаётся на кнопке проекта в списке,
  // и первое же слово уходит в никуда. Отложенный вызов — чтобы фокус встал после
  // перерисовки (активная сессия и черновик подставляются по ходу открытия).
  function focusComposer() {
    window.setTimeout(() => {
      const el = composerRef.current
      if (!el || el.disabled) return
      el.focus({preventScroll: true})
      const end = el.value.length
      try { el.setSelectionRange(end, end) } catch { /* ignore */ }
    }, 0)
  }

  async function openProject(path: string) {
    // Проект открыли — галочка «прогон завершён» своё отработала.
    setRunDoneByProject((prev) => {
      if (!(path in prev)) return prev
      const next = {...prev}
      delete next[path]
      return next
    })
    if (active && activeSessionId) {
      try { await persistSession(activeSessionId) } catch { /* ignore */ }
    }
    const p = await OpenProject(path)
    setActive(p)
    setProjects(asList(await ListProjects()))
    await refreshFiles('.')
    await restoreChat(p.path)
    void refreshRules()
    if (showTerm) {
      xtermRef.current?.writeln(`\r\n$ cd ${projectCodeDir(p)}`)
      await StartTerminal()
    }
    focusComposer()
  }

  async function finishCloseProject(path: string, chatAction: '' | 'delete' | 'archive') {
    const wasActive = active?.path === path
    if (wasActive && activeSessionId) {
      try { await persistSession(activeSessionId) } catch { /* ignore */ }
    }
    const next = await CloseProject(path, chatAction)
    setProjects(asList(await ListProjects()))
    setProjectCtx(null)
    setCloseProjectDlg(null)
    if (chatAction === 'archive') void refreshArchives()
    if (!wasActive) return
    if (next && next.path) {
      setActive(next)
      setExpanded({})
      await refreshFiles('.')
      await restoreChat(next.path)
      void refreshRules()
      if (showTerm) {
        xtermRef.current?.writeln(`\r\n$ cd ${projectCodeDir(next)}`)
        await StartTerminal()
      }
      return
    }
    setActive(null)
    setFiles([])
    setExpanded({})
    setSessions([])
    setActiveSessionId('')
    setItemsBySession({})
    setRunCountBySession({})
  }

  async function requestCloseProject(path: string, name: string) {
    setProjectCtx(null)
    try {
      const has = await ProjectHasChats(path)
      if (has) {
        setCloseProjectDlg({path, name})
        return
      }
      await finishCloseProject(path, '')
    } catch (e) {
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
    }
  }

  async function toggleDir(path: string) {
    if (expanded[path]) {
      setExpanded((e) => {
        const n = {...e}
        delete n[path]
        return n
      })
      return
    }
    const kids = asList(await ListDir(path))
    setExpanded((e) => ({...e, [path]: kids}))
  }

  async function openFile(path: string) {
    try {
      const content = await ReadFile(path)
      setEditor({path, content, orig: content})
      void SetIDEContext(path, 1)
    } catch (e) {
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
    }
  }

  async function saveEditor() {
    if (!editor) return
    try {
      await WriteFile(editor.path, editor.content)
      setEditor({...editor, orig: editor.content})
      void SetIDEContext(editor.path, 1)
    } catch (e) {
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
    }
  }

  async function refreshZaiBalance() {
    try {
      const b = await GetZaiBalance()
      if (!b || typeof b !== 'object') {
        setZaiBalance(null)
        return
      }
      setZaiBalance({
        ok: Boolean((b as {ok?: boolean}).ok),
        availableUsd: Number((b as {availableUsd?: number}).availableUsd) || 0,
        detail: String((b as {detail?: string}).detail || ''),
        source: String((b as {source?: string}).source || ''),
      })
      void applyUsageStats()
    } catch {
      setZaiBalance({ok: false, availableUsd: 0, detail: 'Не удалось запросить баланс', source: 'none'})
    }
  }

  async function refreshOpenRouterBalance() {
    try {
      const b = await GetOpenRouterBalance()
      if (!b || typeof b !== 'object') {
        setOrBalance(null)
        return
      }
      setOrBalance({
        ok: Boolean((b as {ok?: boolean}).ok),
        availableUsd: Number((b as {availableUsd?: number}).availableUsd) || 0,
        detail: String((b as {detail?: string}).detail || ''),
        source: String((b as {source?: string}).source || ''),
      })
      void applyUsageStats()
    } catch {
      setOrBalance({ok: false, availableUsd: 0, detail: 'Не удалось запросить баланс', source: 'none'})
    }
  }

  async function refreshDeepSeekBalance() {
    try {
      const b = await GetDeepSeekBalance()
      if (!b || typeof b !== 'object') {
        setDsBalance(null)
        return
      }
      const row = b as {
        ok?: boolean
        availableUsd?: number
        grantedUsd?: number
        toppedUpUsd?: number
        currency?: string
        balances?: unknown
        detail?: string
        source?: string
      }
      setDsBalance({
        ok: Boolean(row.ok),
        availableUsd: Number(row.availableUsd) || 0,
        grantedUsd: Number(row.grantedUsd) || 0,
        toppedUpUsd: Number(row.toppedUpUsd) || 0,
        currency: String(row.currency || ''),
        balances: parseWallets(row.balances),
        detail: String(row.detail || ''),
        source: String(row.source || ''),
      })
      void applyUsageStats()
    } catch {
      setDsBalance({
        ok: false,
        availableUsd: 0,
        grantedUsd: 0,
        toppedUpUsd: 0,
        currency: '',
        balances: [],
        detail: 'Не удалось запросить баланс',
        source: 'none',
      })
    }
  }

  async function refreshKimiBalance() {
    try {
      const b = await GetKimiBalance()
      if (!b || typeof b !== 'object') {
        setKimiBalance(null)
        return
      }
      const row = b as {
        ok?: boolean
        availableUsd?: number
        voucherUsd?: number
        cashUsd?: number
        detail?: string
        source?: string
      }
      setKimiBalance({
        ok: Boolean(row.ok),
        availableUsd: Number(row.availableUsd) || 0,
        voucherUsd: Number(row.voucherUsd) || 0,
        cashUsd: Number(row.cashUsd) || 0,
        detail: String(row.detail || ''),
        source: String(row.source || ''),
      })
      void applyUsageStats()
    } catch {
      setKimiBalance({
        ok: false,
        availableUsd: 0,
        voucherUsd: 0,
        cashUsd: 0,
        detail: 'Не удалось запросить баланс',
        source: 'none',
      })
    }
  }

  function noteModels(providerId: string, note: string) {
    const key = catalogNoteKey(providerId)
    modelsNotesRef.current = {...modelsNotesRef.current, [key]: note}
    setModelsNotes(modelsNotesRef.current)
  }

  function markModelsBusy(rawProviderId: string, on: boolean) {
    const key = catalogNoteKey(rawProviderId)
    setModelsBusy((prev) => (prev[key] === on ? prev : {...prev, [key]: on}))
  }

  /** Manual «Refresh models» also writes the poll result into the active chat. */
  function notifyModelsToChat(providerId: string, note: string, ids: string[]) {
    const text = catalogChatNotice(providerId, note, ids)
    const sid = activeSessionRef.current
    if (!sid) {
      noticeQueueRef.current = [...noticeQueueRef.current, text]
      return
    }
    setSessionItems(sid, (m) => [...m, {kind: 'system', content: text}])
  }

  async function refreshDeepSeekModels(opts?: {applyPreferred?: boolean; notify?: boolean}) {
    markModelsBusy('deepseek', true)
    try {
      const cat = readCatalog(await ListDeepSeekModels())
      const note = catalogNote('deepseek', cat.source, cat.error, cat.ids.length, true)
      noteModels('deepseek', note)
      if (opts?.notify) notifyModelsToChat('deepseek', note, cat.ids)
      if (cat.ids.length === 0) return cat.ids
      setDeepseekModels(cat.ids)
      setDeepseekModelLabels(cat.labels)
      if (opts?.applyPreferred) {
        let next = ''
        try {
          next = String(await PreferDeepSeekModel(cat.ids) || '').trim()
        } catch {
          next = cat.ids[0] || ''
        }
        if (next && next !== deepseekModel) {
          setDeepseekModel(next)
          await SaveDeepSeekModel(next)
        }
      }
      return cat.ids
    } catch (e) {
      const note = `Не удалось запросить список моделей ${providerLabelOf('deepseek')}: ${formatConnectError(e)}`
      noteModels('deepseek', note)
      if (opts?.notify) notifyModelsToChat('deepseek', note, [])
      return [] as string[]
    } finally {
      markModelsBusy('deepseek', false)
    }
  }

  async function refreshZaiModels(opts?: {applyPreferred?: boolean; notify?: boolean}) {
    markModelsBusy('zai', true)
    try {
      const cat = readCatalog(await ListZaiModels())
      const note = catalogNote('zai', cat.source, cat.error, cat.ids.length, true)
      noteModels('zai', note)
      if (opts?.notify) notifyModelsToChat('zai', note, cat.ids)
      if (cat.ids.length === 0) return cat.ids
      setZaiModels(cat.ids)
      if (opts?.applyPreferred) {
        let next = ''
        try {
          next = String(await PreferZaiModel(cat.ids) || '').trim()
        } catch {
          next = cat.ids[0] || ''
        }
        if (next && next !== zaiModel) {
          setZaiModel(next)
          await SaveZaiModel(next)
        }
      }
      return cat.ids
    } catch (e) {
      const note = `Не удалось запросить список моделей ${providerLabelOf('zai')}: ${formatConnectError(e)}`
      noteModels('zai', note)
      if (opts?.notify) notifyModelsToChat('zai', note, [])
      return [] as string[]
    } finally {
      markModelsBusy('zai', false)
    }
  }

  async function refreshOpenRouterModels(opts?: {applyPreferred?: boolean; notify?: boolean}) {
    markModelsBusy('openrouter', true)
    try {
      const cat = readCatalog(await ListOpenRouterModels())
      const note = catalogNote('openrouter', cat.source, cat.error, cat.ids.length, true)
      noteModels('openrouter', note)
      if (opts?.notify) notifyModelsToChat('openrouter', note, cat.ids)
      if (cat.ids.length === 0) return cat.ids
      setOpenrouterModels(cat.ids)
      setOpenrouterGroups(cat.groups)
      setOpenrouterTools(cat.tools)
      setOpenrouterCategories(cat.categories)
      if (opts?.applyPreferred) {
        let next = ''
        try {
          next = String(await PreferOpenRouterModel(cat.ids) || '').trim()
        } catch {
          next = cat.ids[0] || ''
        }
        if (next && next !== openrouterModel) {
          setOpenrouterModel(next)
          await SaveOpenRouterModel(next)
        }
      }
      return cat.ids
    } catch (e) {
      const note = `Не удалось запросить список моделей ${providerLabelOf('openrouter')}: ${formatConnectError(e)}`
      noteModels('openrouter', note)
      if (opts?.notify) notifyModelsToChat('openrouter', note, [])
      return [] as string[]
    } finally {
      markModelsBusy('openrouter', false)
    }
  }

  async function refreshQwenModels(opts?: {applyPreferred?: boolean; notify?: boolean}) {
    markModelsBusy('qwen', true)
    try {
      const cat = readCatalog(await ListQwenModels())
      const note = catalogNote('qwen', cat.source, cat.error, cat.ids.length, true)
      noteModels('qwen', note)
      if (opts?.notify) notifyModelsToChat('qwen', note, cat.ids)
      if (cat.ids.length === 0) return cat.ids
      setQwenModels(cat.ids)
      if (opts?.applyPreferred) {
        let next = ''
        try {
          next = String(await PreferQwenModel(cat.ids) || '').trim()
        } catch {
          next = cat.ids[0] || ''
        }
        if (next && next !== qwenModel) {
          setQwenModel(next)
          await SaveQwenModel(next)
        }
      }
      return cat.ids
    } catch (e) {
      const note = `Не удалось запросить список моделей ${providerLabelOf('qwen')}: ${formatConnectError(e)}`
      noteModels('qwen', note)
      if (opts?.notify) notifyModelsToChat('qwen', note, [])
      return [] as string[]
    } finally {
      markModelsBusy('qwen', false)
    }
  }

    async function refreshKimiModels(opts?: {applyPreferred?: boolean; notify?: boolean}) {
    markModelsBusy('kimi', true)
    try {
      const cat = readCatalog(await ListKimiModels())
      const note = catalogNote('kimi', cat.source, cat.error, cat.ids.length, true)
      noteModels('kimi', note)
      if (opts?.notify) notifyModelsToChat('kimi', note, cat.ids)
      if (cat.ids.length === 0) return cat.ids
      setKimiModels(cat.ids)
      setKimiModelLabels(cat.labels)
      if (opts?.applyPreferred) {
        let next = ''
        try {
          next = String(await PreferKimiModel(cat.ids) || '')
        } catch {
          next = ''
        }
        if (next) {
          setKimiModel(next)
          await SaveKimiModel(next)
        }
      }
      return cat.ids
    } finally {
      markModelsBusy('kimi', false)
    }
  }

async function refreshYandexModels(opts?: {applyPreferred?: boolean; notify?: boolean}) {
    markModelsBusy('yandex', true)
    try {
      const cat = readCatalog(await ListYandexModels())
      const note = catalogNote('yandex', cat.source, cat.error, cat.ids.length, true)
      noteModels('yandex', note)
      if (opts?.notify) notifyModelsToChat('yandex', note, cat.ids)
      if (cat.ids.length === 0) return cat.ids
      setYandexModels(cat.ids)
      if (opts?.applyPreferred) {
        let next = ''
        try {
          next = String(await PreferYandexModel(cat.ids) || '').trim()
        } catch {
          next = cat.ids[0] || ''
        }
        if (next && next !== yandexModel) {
          setYandexModel(next)
          await SaveYandexModel(next)
        }
      }
      return cat.ids
    } catch (e) {
      const note = `Не удалось запросить список моделей ${providerLabelOf('yandex')}: ${formatConnectError(e)}`
      noteModels('yandex', note)
      if (opts?.notify) notifyModelsToChat('yandex', note, [])
      return [] as string[]
    } finally {
      markModelsBusy('yandex', false)
    }
  }

  async function refreshLocalModels(opts?: {applyPreferred?: boolean; notify?: boolean}) {
    markModelsBusy('local', true)
    try {
      const cat = readCatalog(await ListLocalModels())
      const note = catalogNote('local', cat.source, cat.error, cat.ids.length, false)
      noteModels('local', note)
      if (cat.source === 'error') {
        if (cat.error && activeSessionId) {
          setSessionItems(activeSessionId, (m) => [
            ...m,
            {kind: 'system', content: `Custom models: ${cat.error}`},
          ])
        }
        void refreshLocalHealth()
        return cat.ids
      }
      if (cat.ids.length === 0) return cat.ids
      setLocalModels(cat.ids)
      if (opts?.notify) notifyModelsToChat('local', note, cat.ids)
      if (opts?.applyPreferred) {
        let next = ''
        try {
          next = String(await PreferLocalModel(cat.ids) || '').trim()
        } catch {
          next = cat.ids[0] || ''
        }
        if (next && next !== localModel) {
          setLocalModel(next)
          await SaveLocalModel(next)
        }
      }
      void refreshLocalHealth()
      return cat.ids
    } catch (e) {
      const note = `Не удалось запросить список моделей Custom: ${formatConnectError(e)}`
      noteModels('local', note)
      if (opts?.notify) notifyModelsToChat('local', note, [])
      if (activeSessionId) {
        setSessionItems(activeSessionId, (m) => [
          ...m,
          {kind: 'system', content: `Custom models: ${formatConnectError(e)}`},
        ])
      }
      void refreshLocalHealth()
      return [] as string[]
    } finally {
      markModelsBusy('local', false)
    }
  }

  async function refreshLocalHealth() {
    if (!isLocalProvider(activeProvider)) {
      setLocalHealth(null)
      return
    }
    try {
      const h = await ProbeLocalHealth()
      if (!h) return
      setLocalHealth({
        level: String(h.level || 'critical'),
        label: String(h.label || 'Local ?'),
        detail: String(h.detail || ''),
        kind: String(h.kind || ''),
      })
    } catch (e) {
      setLocalHealth({
        level: 'critical',
        label: 'Local down',
        detail: formatConnectError(e),
        kind: '',
      })
    }
  }

  useEffect(() => {
    if (!isLocalProvider(activeProvider)) {
      setLocalHealth(null)
      if (localHealthTimer.current != null) {
        window.clearInterval(localHealthTimer.current)
        localHealthTimer.current = null
      }
      return
    }
    void refreshLocalHealth()
    if (localHealthTimer.current != null) {
      window.clearInterval(localHealthTimer.current)
    }
    localHealthTimer.current = window.setInterval(() => {
      void refreshLocalHealth()
    }, 120000)
    return () => {
      if (localHealthTimer.current != null) {
        window.clearInterval(localHealthTimer.current)
        localHealthTimer.current = null
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [activeProvider, localBaseUrl, localModel])

  async function refreshActiveProviderModels() {
    if (modelsRefreshing) return
    setModelsRefreshing(true)
    setModelsRefreshHint('')
    try {
      let list: string[] = []
      if (activeProvider === 'deepseek') {
        list = await refreshDeepSeekModels({applyPreferred: true, notify: true})
      } else if (activeProvider === 'zai') {
        list = await refreshZaiModels({applyPreferred: true, notify: true})
      } else if (activeProvider === 'openrouter') {
        list = await refreshOpenRouterModels({applyPreferred: true, notify: true})
      } else if (activeProvider === 'qwen') {
        list = await refreshQwenModels({applyPreferred: true, notify: true})
      } else if (activeProvider === 'kimi') {
        list = await refreshKimiModels({applyPreferred: true, notify: true})
      } else if (activeProvider === 'yandex') {
        list = await refreshYandexModels({applyPreferred: true, notify: true})
      } else {
        list = await refreshLocalModels({applyPreferred: true, notify: true})
      }
      const note = modelsNotesRef.current[catalogNoteKey(activeProvider)]
      setModelsRefreshHint(
        note
          ? `${providerLabel}: ${note}`
          : list.length > 0
            ? `${providerLabel}: ${list.length} моделей`
            : `${providerLabel}: список пуст / ошибка`,
      )
    } finally {
      setModelsRefreshing(false)
      window.setTimeout(() => setModelsRefreshHint(''), 3500)
    }
  }

  async function applyProvider(next: ProviderId) {
    setActiveProvider(next)
    try {
      await SaveActiveProvider(next)
      if (isLocalProvider(next)) {
        // keep AutoModels setting — local uses weak↔strong catalog when on
        const id = next.startsWith('local:') ? next.slice(6) : 'default'
        const ep = localEndpoints.find((x) => x.id === id)
        if (ep) {
          setLocalEpName(ep.name)
          setLocalBaseUrl(ep.baseUrl || LOCAL_BASE_DEFAULT)
          setLocalModel(ep.model || '')
          setLocalKeySet(ep.keySet)
        }
        void refreshLocalModels({applyPreferred: true})
        void applyUsageStats()
      } else if (next === 'zai') {
        setLocalHealth(null)
        void refreshZaiModels({applyPreferred: true})
        void refreshZaiBalance().then(() => applyUsageStats())
      } else if (next === 'openrouter') {
        setLocalHealth(null)
        void refreshOpenRouterModels({applyPreferred: true})
        void refreshOpenRouterBalance().then(() => applyUsageStats())
      } else if (next === 'qwen') {
        setLocalHealth(null)
        void refreshQwenModels({applyPreferred: true})
        void applyUsageStats()
      } else if (next === 'kimi') {
        setLocalHealth(null)
        void refreshKimiModels({applyPreferred: true})
        void refreshKimiBalance().then(() => applyUsageStats())
      } else if (next === 'yandex') {
        setLocalHealth(null)
        void refreshYandexModels({applyPreferred: true})
        void applyUsageStats()
      } else {
        setLocalHealth(null)
        void refreshDeepSeekModels({applyPreferred: true})
        void refreshDeepSeekBalance().then(() => applyUsageStats())
      }
    } catch {
      /* ignore */
    }
  }

  async function applyModel(next: string) {
    if (activeProvider === 'zai') {
      setZaiModel(next)
      if (autoModels) {
        setAutoModels(false)
        void SaveAutoModels(false)
      }
      void SaveZaiModel(next)
      return
    }
    if (activeProvider === 'openrouter') {
      setOpenrouterModel(next)
      if (autoModels) {
        setAutoModels(false)
        void SaveAutoModels(false)
      }
      void SaveOpenRouterModel(next)
      return
    }
    if (isLocalProvider(activeProvider)) {
      setLocalModel(next)
      if (autoModels) {
        setAutoModels(false)
        void SaveAutoModels(false)
      }
      void SaveLocalModel(next)
      return
    }
    if (activeProvider === 'qwen') {
      setQwenModel(next)
      if (autoModels) {
        setAutoModels(false)
        void SaveAutoModels(false)
      }
      void SaveQwenModel(next)
      return
    }
    if (activeProvider === 'kimi') {
      setKimiModel(next)
      if (autoModels) {
        setAutoModels(false)
        void SaveAutoModels(false)
      }
      void SaveKimiModel(next)
      return
    }
    if (activeProvider === 'yandex') {
      setYandexModel(next)
      if (autoModels) {
        setAutoModels(false)
        void SaveAutoModels(false)
      }
      void SaveYandexModel(next)
      return
    }
    setDeepseekModel(next)
    if (autoModels) {
      setAutoModels(false)
      void SaveAutoModels(false)
    }
    void SaveDeepSeekModel(next)
  }

  // Raw config as it was last loaded or saved. Needed to tell which button-only
  // settings really changed: «Save settings» is the only writer for API keys,
  // agent limits and subagent limits, while provider/model/theme controls save
  // themselves on change and therefore never show up as pending.
  const savedConfigRef = useRef<Record<string, any> | null>(null)

  /**
   * pendingSettingsChanges lists what the «Save settings» button would write
   * differently from the last saved config. Both sides are normalised exactly the
   * way saveSettings() does it, so the list never shows a phantom change.
   */
  function pendingSettingsChanges(): string[] {
    const s = savedConfigRef.current
    if (!s) return []
    const out: string[] = []
    const num = (v: unknown): number => {
      const n = Number(v)
      return Number.isFinite(n) ? n : NaN
    }
    const clamp = (v: number, lo: number, hi: number): number => Math.min(hi, Math.max(lo, v))
    const differs = (a: number, b: number): boolean => (Number.isNaN(a) && Number.isNaN(b) ? false : a !== b)

    for (const [label, value] of [
      ['ключ DeepSeek', deepseekKey],
      ['ключ Z.ai', zaiKey],
      ['ключ OpenRouter', openrouterKey],
      ['ключ Qwen', qwenKey],
      ['ключ Kimi', kimiKey],
      ['ключ Yandex', yandexKey],
      ['ключ Custom', localKey],
    ] as const) {
      if (value.trim()) out.push(label)
    }

    // Лимит шагов агента: -1 = без лимита, 0/пусто на диске → 120.
    {
      const write = (v: number) => (v < 0 ? -1 : Number(v) || 120)
      const raw = num(s.agentMaxSteps)
      const snap = Number.isFinite(raw) && raw !== 0 ? raw : 120
      if (differs(write(maxSteps), write(snap))) out.push('лимит шагов агента')
    }
    // Предупреждение о шагах: 0 в поле = предупреждения выключены (-1 на диске).
    {
      const write = (v: number) => (v > 0 ? Number(v) : -1)
      const raw = num(s.agentWarnSteps)
      const snap = Number.isFinite(raw) && raw !== 0 ? (raw < 0 ? 0 : raw) : 120
      if (differs(write(warnSteps), write(snap))) out.push('предупреждение о шагах')
    }
    // Стоп при простое: выключено → -1, иначе 1..240 минут.
    {
      const write = (off: boolean, mins: number) => (off ? -1 : clamp(Number(mins) || 10, 1, 240))
      const raw = num(s.agentStallMinutes)
      const snapOff = Number.isFinite(raw) && raw <= 0
      const snapMin = Number.isFinite(raw) && raw > 0 ? raw : 10
      if (differs(write(stallOff, stallMinutes), write(snapOff, snapMin))) out.push('стоп при простое')
    }
    // Повторы запросов и бюджет: 0 отключает, отсутствие значения на диске → дефолт.
    {
      const rawC = num(s.agentRetryCount)
      const snapC = Number.isFinite(rawC) && rawC > 0 ? rawC : 3
      if (differs(clamp(Number(retryCount) || 0, 0, 10), clamp(snapC, 0, 10))) out.push('повторы запросов')
      const rawB = num(s.agentRetryBudgetSec)
      const snapB = Number.isFinite(rawB) && rawB > 0 ? rawB : 180
      if (differs(clamp(Number(retryBudgetSec) || 0, 0, 900), clamp(snapB, 0, 900))) {
        out.push('бюджет повторов')
      }
    }
    // HTTP/2 keepalive: 0 в поле = выключено.
    {
      const write = (v: number) => clamp(Number(v) || 0, -1, 120)
      const raw = num(s.http2PingSec)
      const snap = Number.isFinite(raw) && raw !== 0 ? raw : 20
      if (differs(write(http2PingSec), write(snap))) out.push('HTTP/2 ping')
    }
    // Лимиты подагентов: 0/пусто на диске → 12 шагов и 3 за прогон.
    {
      const rawS = num(s.subagentsMaxSteps)
      const snapS = Number.isFinite(rawS) && rawS > 0 ? rawS : 12
      if (differs(clamp(Number(subagentsMaxSteps) || 12, 1, 60), clamp(snapS, 1, 60))) {
        out.push('шаги подагента')
      }
      const rawP = num(s.subagentsMaxPerRun)
      const snapP = Number.isFinite(rawP) && rawP > 0 ? rawP : 3
      if (differs(clamp(Number(subagentsMaxPerRun) || 3, 1, 10), clamp(snapP, 1, 10))) {
        out.push('подагентов за прогон')
      }
      const rawPar = num(s.subagentsParallel)
      const snapPar = Number.isFinite(rawPar) && rawPar > 0 ? rawPar : 1
      if (differs(clamp(Number(subagentsParallel) || 1, 1, 8), clamp(snapPar, 1, 8))) {
        out.push('параллельных подагентов')
      }
    }
    return out
  }

  /** Область действия кнопки — чтобы тултип был честным даже без изменений. */
  const saveSettingsScope =
    'Кнопка перезаписывает: ключи провайдеров, активного провайдера, модели и эндпоинты, ' +
    'Auto-модели, подагентов, лимиты агента, стоп при простое, повторы, HTTP/2 ping, ' +
    'зеркало обновлений, терминал, тему и шрифты. То, что сохраняется сразу (провайдер, ' +
    'модель, тема, терминал), в списке изменений не появляется.'

  const pendingSettings = pendingSettingsChanges()
  const saveSettingsTooltip =
    pendingSettings.length > 0
      ? `Будет сохранено: ${pendingSettings.join(', ')}.\n\n${saveSettingsScope}`
      : `Изменений нет.\n\n${saveSettingsScope}`

  async function saveSettings() {
    if (deepseekKey.trim()) {
      await SaveDeepSeekKey(deepseekKey.trim())
      setDeepseekKey('')
      setDeepseekKeySet(true)
    }
    if (zaiKey.trim()) {
      await SaveZaiKey(zaiKey.trim())
      setZaiKey('')
      setZaiKeySet(true)
    }
    if (openrouterKey.trim()) {
      await SaveOpenRouterKey(openrouterKey.trim())
      setOpenrouterKey('')
      setOpenrouterKeySet(true)
    }
    if (qwenKey.trim()) {
      await SaveQwenKey(qwenKey.trim())
      setQwenKey('')
      setQwenKeySet(true)
    }
    if (kimiKey.trim()) {
      await SaveKimiKey(kimiKey.trim())
      setKimiKey('')
      setKimiKeySet(true)
    }
    if (yandexKey.trim()) {
      await SaveYandexKey(yandexKey.trim())
      setYandexKey('')
      setYandexKeySet(true)
    }
    if (localKey.trim()) {
      await SaveLocalKey(localKey.trim())
      setLocalKey('')
      setLocalKeySet(true)
    }
    await SaveActiveProvider(activeProvider)
    await SaveDeepSeekModel(deepseekModel.trim() || 'deepseek-flash')
    await SaveZaiModel(zaiModel.trim() || 'glm-4.7-flash')
    await SaveZaiEndpoint(zaiEndpoint)
    await SaveOpenRouterModel(openrouterModel.trim() || 'qwen/qwen3-coder-flash:floor')
    await SaveQwenModel(qwenModel.trim() || 'qwen-plus')
    await SaveQwenEndpoint(qwenEndpoint)
    await SaveKimiModel(kimiModel.trim() || 'kimi-k3.1-pro')
    await SaveYandexModel(yandexModel.trim() || 'yandexgpt')
    await SaveYandexFolderID(yandexFolderId.trim())
    await SaveLocalBaseURL(localBaseUrl.trim() || LOCAL_BASE_DEFAULT)
    await SaveLocalModel(localModel.trim())
    if (activeProvider === 'zai' || zaiKeySet) {
      await refreshZaiModels()
      await refreshZaiBalance()
    }
    if (activeProvider === 'openrouter' || openrouterKeySet) {
      await refreshOpenRouterModels()
      await refreshOpenRouterBalance()
    }
    if (activeProvider === 'qwen' || qwenKeySet) {
      await refreshQwenModels()
    }
    if (activeProvider === 'kimi' || kimiKeySet) {
      await refreshKimiModels()
      await refreshKimiBalance()
    }
    if (activeProvider === 'yandex' || yandexKeySet) {
      await refreshYandexModels()
    }
    if (isLocalProvider(activeProvider)) {
      await refreshLocalModels()
    }
    if (activeProvider === 'deepseek' || deepseekKeySet) {
      await refreshDeepSeekModels()
      await refreshDeepSeekBalance()
    }
    await SaveAutoModels(autoModels)
    await SaveSubagentsEnabled(subagentsEnabled)
    await SaveSubagentsMaxSteps(Math.max(1, Math.min(60, Number(subagentsMaxSteps) || 12)))
    await SaveSubagentsAllowWrite(subagentsAllowWrite)
    await SaveSubagentsMaxPerRun(Math.max(1, Math.min(10, Number(subagentsMaxPerRun) || 3)))
    await SaveSubagentsParallel(Math.max(1, Math.min(8, Number(subagentsParallel) || 1)))
    await SaveAgentMaxSteps(unlimitedSteps ? -1 : (Number(maxSteps) || 120))
    await SaveMaxCostUSD(Number(maxCostUSD) || 0)
    await SaveAgentWarnSteps(warnSteps > 0 ? Number(warnSteps) : -1)
    await SaveAgentStallMin(stallOff ? -1 : Math.min(240, Math.max(1, Number(stallMinutes) || 10)))
    await SaveAgentNarration(narration)
    await SaveWebToolsProvider(webTools)
    await SaveHTTPProtocol(httpProtocol)
    await SaveHTTP2PingSec(Math.max(-1, Math.min(120, Number(http2PingSec) || 0)))
    await SaveEgress(egressOn, egressEndpoint.trim(), egressToken, egressExtraHosts.trim(), false)
    setEgressToken('')
    await SaveUpdateMirror(updateMirrorOn, updateMirrorUrl, updateMirrorToken)
    setUpdateMirrorToken('')
    await SaveAgentRetryCount(Math.max(0, Math.min(10, Number(retryCount) || 0)))
    await SaveAgentRetryBudgetSec(Math.max(0, Math.min(900, Number(retryBudgetSec) || 0)))
    await SaveShowTerminal(showTerm)
    await SaveTheme(theme)
    await SaveUiFont(uiFont)
    await SaveMonoFont(monoFont)
    // Свежий конфиг = новый базис для списка «что не сохранено».
    try {
      const fresh = await GetSettings()
      if (fresh) {
        savedConfigRef.current = fresh as unknown as Record<string, any>
        const raw = fresh as Record<string, any>
        setEgressActive(!!raw.egressActive)
        setEgressHasToken(!!raw.egressHasToken)
      }
    } catch {
      /* ignore */
    }
    if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: 'Settings saved'}])
  }

  async function clearProviderKey(which: ProviderId) {
    try {
      if (which === 'zai') {
        await ClearZaiKey()
        setZaiKey('')
        setZaiKeySet(false)
      } else if (which === 'openrouter') {
        await ClearOpenRouterKey()
        setOpenrouterKey('')
        setOpenrouterKeySet(false)
      } else if (which === 'qwen') {
        await ClearQwenKey()
        setQwenKey('')
        setQwenKeySet(false)
      } else if (which === 'kimi') {
        await ClearKimiKey()
        setKimiKey('')
        setKimiKeySet(false)
      } else if (which === 'yandex') {
        await ClearYandexKey()
        setYandexKey('')
        setYandexKeySet(false)
      } else if (isLocalProvider(which)) {
        await ClearLocalKey()
        setLocalKey('')
        setLocalKeySet(false)
      } else {
        await ClearDeepSeekKey()
        setDeepseekKey('')
        setDeepseekKeySet(false)
      }
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: 'API key cleared'}])
    } catch (e) {
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
    }
  }

  async function clearAllKeys() {
    if (!window.confirm('Удалить все сохранённые API-ключи с этого компьютера? Смените ключи на сайте провайдера, если они могли утечь.')) {
      return
    }
    try {
      await ClearAllProviderKeys()
      setDeepseekKey('')
      setZaiKey('')
      setOpenrouterKey('')
      setQwenKey('')
      setKimiKey('')
      setYandexKey('')
      setLocalKey('')
      setDeepseekKeySet(false)
      setZaiKeySet(false)
      setOpenrouterKeySet(false)
      setQwenKeySet(false)
      setKimiKeySet(false)
      setYandexKeySet(false)
      setLocalKeySet(false)
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: 'Все API-ключи удалены. При необходимости смените ключ у провайдера.'}])
    } catch (e) {
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
    }
  }

  async function toggleTerminal(next: boolean) {
    setShowTerm(next)
    try {
      await SaveShowTerminal(next)
    } catch {
      /* ignore */
    }
  }

  async function testConnect() {
    try {
      const r = await ChatOnce('ping')
      if (activeProvider === 'deepseek') {
        await refreshDeepSeekModels({applyPreferred: true})
        await refreshDeepSeekBalance()
      }
      if (activeProvider === 'zai') {
        await refreshZaiModels({applyPreferred: true})
        await refreshZaiBalance()
      }
      if (activeProvider === 'openrouter') {
        await refreshOpenRouterModels({applyPreferred: true})
        await refreshOpenRouterBalance()
      }
      if (isLocalProvider(activeProvider)) {
        await refreshLocalModels({applyPreferred: true})
        await refreshLocalHealth()
      }
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: `${providerLabel} connect OK: ${r || '(empty content)'}`}])
    } catch (e) {
      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: formatConnectError(e)}])
    }
  }

  // Starts an agent run for one chat session. Returns 'started' only when the
  // run actually started; 'busy' when the session is still running; 'invalid'
  // when there is nothing to send; 'error' when the backend rejected the run
  // (the question and error are already visible in the transcript).
  async function runAgent(
    sid: string,
    text: string,
    atts: PendingAtt[],
    skipUserMessage = false,
    force = false,
  ): Promise<RunStartResult> {
    if (!sid || sid !== activeSessionRef.current) return 'invalid'
    if (!text && atts.length === 0) return 'invalid'
    // По умолчанию сообщение, отправленное во время прогона, уходит в очередь —
    // оно не должно перебивать текущий прогон и не должно запускать параллельный
    // само по себе. Параллельный запуск — только явно: force=true приходит из
    // кнопки «Параллельно» на карточке очереди.
    if (busyBySessionRef.current[sid] && !force) return 'busy'
    // Parallel runs share one chat: each run gets its own lane id and streams
    // into that lane. The backend routes events back by this same id.
    const runId = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
    const key = `${sid}|${runId}`
    registeredRunsRef.current[key] = true
    lastRequestRef.current = {text, atts}
    setRetryVisible(false)
    assistantBuf.current[key] = ''
    // Stage cards/status are opt-in per request; silence is measured from now.
    lastOutputAtRef.current[key] = Date.now()
    silentNoticeRef.current[key] = false
    reasoningStartRef.current[key] = 0
    setProgressAskedBySession((prev) => ({...prev, [sid]: wantsInterimProgress(text)}))
    if (!skipUserMessage) {
      setRunLaneItems(sid, runId, (m) => [...m, makeUserItem(redactUserForDisplay(text), atts)])
    }
    setRunOrder((prev) => ({...prev, [sid]: [...asList(prev[sid]), runId]}))
    setRunCountBySession((prev) => ({...prev, [sid]: (prev[sid] || 0) + 1}))
    setRunStartedAt((prev) => ({...prev, [sid]: Date.now()}))
    setProgressBySession((prev) => {
      if (!prev[sid]) return prev
      const next = {...prev}
      delete next[sid]
      return next
    })
    const runPath = activeProjectRef.current?.path || ''
    if (runPath) {
      setRunProjectBySession((p) => (p[sid] === runPath ? p : {...p, [sid]: runPath}))
      // В проекте снова пошла работа — галочка «прогон завершён» больше не нужна.
      setRunDoneByProject((prev) => {
        if (!(runPath in prev)) return prev
        const next = {...prev}
        delete next[runPath]
        return next
      })
    }
    try {
      // Прогон привязываем к чату и к конкретной «дорожке» runId: бэкенд больше
      // не угадывает сессию по своему «активному» состоянию, поэтому ответ не
      // может уехать в другой проект или перепутаться с параллельным запросом.
      await RunAgentInSession(sid, runId, text, atts.map((a) => ({
        name: a.name,
        mime: a.mime || '',
        dataUrl: a.dataUrl || '',
        text: a.text || '',
        isImage: a.isImage,
      })))
    } catch (err) {
      finishRunUI(sid, runId)
      setSessionItems(sid, (m) => [...m, {kind: 'system', content: String(err)}])
      setRetryVisible(true)
      return 'error'
    }
    // Прогон пошёл: если чат ещё «Chat N», даём ему короткое имя по вопросу.
    void maybeAutoTitleChat(sid, text)
    return 'started'
  }
  runAgentRef.current = runAgent

  /** Скачать и поставить обновление: backend сам завершит приложение после подмены. */
  async function startUpdate() {
    if (!updateInfo) return
    if (updateInfo.assetFound !== true) {
      const url = String(updateInfo.url || '')
      if (url) BrowserOpenURL(url)
      return
    }
    setUpdateError('')
    setUpdatePhase('downloading')
    try {
      await InstallUpdate()
    } catch (e) {
      setUpdatePhase('idle')
      setUpdateError(friendlyUpdateError(e instanceof Error ? e.message : String(e)))
    }
  }

  /** Ручная проверка обновлений (кнопка в настройках). */
  async function checkUpdatesNow() {
    if (updateChecking) return
    setUpdateChecking(true)
    setUpdateError('')
    setUpdateStatus('Проверяю зеркало и GitHub…')
    setUpdateStatusOk(false)
    try {
      const res = (await CheckUpdate()) as unknown as Record<string, any>
      const source = typeof res?.source === 'string' ? res.source : ''
      setUpdateCheckSource(source)
      setUpdateMirrorError(typeof res?.mirrorError === 'string' ? res.mirrorError : '')
      const mine = localBuildHash ? `, сборка ${localBuildHash}` : ''
      const from =
        source === 'mirror' ? 'своё зеркало (LAN)' : source === 'github' ? 'GitHub' : 'источник не ответил'
      const at = new Date().toLocaleTimeString('ru-RU', {hour: '2-digit', minute: '2-digit', second: '2-digit'})
      if (res && res.available === true) {
        setUpdateInfo(res)
        setUpdateDismissed(false)
        setUpdatePhase('idle')
        setUpdateStatusOk(true)
        setUpdateStatus(
          res.sameVersion
            ? `Есть пересборка ${String(res.latest)}: у вас ${localBuildHash || '?'}, на зеркале ${String(res.buildHash || '').slice(0, 12)}. Источник: ${from}, проверено в ${at}.`
            : `Доступна версия ${String(res.latest)} (у вас ${String(res.current)}${mine}). Источник: ${from}, проверено в ${at}.`,
        )
        return
      }
      // Свежая проверка предложения не дала — старый баннер обязательно снимаем:
      // иначе «Проверить обновления» выглядит как кнопка, которая ничего не делает.
      setUpdateInfo(null)
      setUpdateDismissed(false)
      setUpdatePhase('idle')
      setUpdateStatusOk(true)
      setUpdateStatus(
        `Обновлений нет — установлена последняя версия ${String(res?.current || info.version || '')}${mine}. Источник: ${from}, проверено в ${at}.`,
      )
    } catch (e) {
      setUpdateStatusOk(false)
      setUpdateStatus(`Проверка не удалась: ${friendlyUpdateError(e instanceof Error ? e.message : String(e))}`)
      setUpdateError(friendlyUpdateError(e instanceof Error ? e.message : String(e)))
    } finally {
      setUpdateChecking(false)
    }
  }

  async function sendChat(e?: FormEvent, overrideText?: string) {
    e?.preventDefault()
    const sid = activeSessionId
    if (!sid) return
    if (active?.locked) {
      setSessionItems(sid, (m) => [...m, {kind: 'system', content: 'Проект на замке — снимите замок в списке проектов, чтобы писать.'}])
      return
    }
    stickToBottomRef.current = true // свой вопрос — снова следим за низом
    smoothScrollRef.current = false
    setShowScrollDown(false)
    setScrollDownHasNew(false)
    const text = stripUrlContext((overrideText ?? input).trim())
    const atts = pendingAtts
    if (!text && atts.length === 0) return
    setInput('', sid)
    setPendingAtts([], sid)
    // Предупреждаем о несоответствии модели задаче до отправки: агент — для кода,
    // а «нарисуй картинку» на кодинг-модели не сработает.
    if (activeProviderRef.current === 'openrouter') {
      const cat = openrouterCategories[openrouterModel] || 'coding'
      const warn = modelFitWarning(
        openrouterModel,
        cat,
        openrouterTools[openrouterModel] ?? true,
        text,
      )
      if (warn) setSessionItems(sid, (m) => [...m, {kind: 'system', content: warn}])
    }
    const res = await runAgent(sid, text, atts)
    if (res === 'busy' || res === 'invalid') {
      // Пока чат занят, новый вопрос ждёт в очереди. На 'error' вопрос уже в
      // ленте с кнопкой Retry, поэтому повторная постановка дала бы цикл.
      const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
      setQueue((q) => [...q, {id, text, atts}], sid)
    }
  }

  /**
   * «Вслед» идущему прогону: дописывает сообщение в его живую дорожку, не заводя
   * новую и не прерывая прогон. Модель подхватывает сообщение между шагами.
   */
  async function steerIntoRun(sid: string, text: string): Promise<'started' | 'invalid' | 'error' | 'no-run'> {
    if (!sid || sid !== activeSessionRef.current) return 'invalid'
    if (!text) return 'invalid'
    const laneIds = asList(runOrder[sid])
    const runId = laneIds[laneIds.length - 1]
    if (!runId) return 'no-run'
    setRunLaneItems(sid, runId, (m) => [...m, makeUserItem(redactUserForDisplay(text), [])])
    lastRequestRef.current = {text, atts: []}
    setRetryVisible(false)
    try {
      const res = await SteerRun(sid, text)
      if (res === 'ok') return 'started'
      if (res === 'no-run') return 'no-run'
      return 'error'
    } catch (err) {
      setSessionItems(sid, (m) => [...m, {kind: 'system', content: String(err)}])
      return 'error'
    }
  }

  /**
   * «Параллельно» на карточке очереди: отдельная дорожка, текущий прогон не
   * трогается. Агент работает и с предыдущим заданием, и с новым.
   */
  async function sendQueuedNow(id: string) {
    const sid = activeSessionId
    if (!sid) return
    const msg = queue.find((q) => q.id === id)
    if (!msg) return
    setQueue((q) => q.filter((x) => x.id !== id), sid)
    const res = await runAgent(sid, msg.text, msg.atts, false, true)
    if (res === 'invalid' || res === 'error') {
      setQueue((q) => [msg, ...asList(q).filter((x) => x.id !== id)], sid)
    }
  }

  /**
   * «Отправить» на карточке очереди: если чат занят — сообщение уходит «вслед»
   * текущему прогону (не прерывая его); если свободен — обычный прогон.
   */
  async function sendQueuedNext(id: string) {
    const sid = activeSessionId
    if (!sid) return
    const msg = queue.find((q) => q.id === id)
    if (!msg) return
    setQueue((q) => q.filter((x) => x.id !== id), sid)
    let res: RunStartResult | 'no-run'
    if (busyBySessionRef.current[sid]) {
      res = await steerIntoRun(sid, msg.text)
      if (res === 'no-run') {
        // Прогон завершился между кликом и отправкой — обычный запуск.
        res = await runAgent(sid, msg.text, msg.atts, false, false)
      }
    } else {
      res = await runAgent(sid, msg.text, msg.atts, false, false)
    }
    if (res !== 'started') {
      setQueue((q) => [msg, ...asList(q).filter((x) => x.id !== id)], sid)
    }
  }

  /**
   * «Изменить» на карточке очереди: запрос возвращается в поле ввода вместе с
   * вложениями и убирается из очереди — дальше человек правит текст и отправляет
   * обычным способом. Курсор ставится в конец.
   */
  function editQueued(id: string) {
    const sid = activeSessionId
    if (!sid) return
    const msg = queue.find((q) => q.id === id)
    if (!msg) return
    setQueue((q) => q.filter((x) => x.id !== id), sid)
    setInput(msg.text, sid)
    setPendingAtts(asList(msg.atts), sid)
    stickToBottomRef.current = true
    focusComposer()
  }

  function dismissQueued(id: string) {
    setQueue((q) => q.filter((x) => x.id !== id))
  }

  async function retryLast() {
    const req = lastRequestRef.current
    const sid = activeSessionId
    if (!req || !sid) return
    await runAgent(sid, req.text, req.atts, true)
  }

  /**
   * Stop из верхней панели: отменяем прогоны чата и сразу сверяемся с бэкендом.
   * Отмена контекста сама по себе ничего не сообщает UI, поэтому «Stop» на уже
   * закончившемся (но не закрытом из-за потерянного события) прогоне выглядел
   * как кнопка без реакции — теперь он чинит состояние и отпускает очередь.
   */
  async function stopRun() {
    const sid = activeSessionId
    if (!sid) return
    try {
      await StopAgentSession(sid)
    } catch { /* бэкенд мог уже всё закрыть */ }
    const fixed = await reconcileRuns(sid)
    if (!fixed && busyBySessionRef.current[sid]) {
      // Прогон ещё жив на бэкенде: событие завершения придёт само (агент
      // сообщает об отмене), просто не дублируем его подсказками.
      setSessionItems(sid, (m) => [...m, {kind: 'system', content: '⏹ Останавливаю прогон…'}])
    }
  }

  async function runOneShot() {
    if (!termCmd.trim()) return
    const res = await RunShell(termCmd.trim())
    xtermRef.current?.writeln(`\r\n> ${termCmd}`)
    if (res.stdout) xtermRef.current?.writeln(String(res.stdout))
    if (res.stderr) xtermRef.current?.writeln(String(res.stderr))
    xtermRef.current?.writeln(`[exit ${res.exitCode}]`)
    setTermCmd('')
  }

  /**
   * Работает ли агент в этом проекте прямо сейчас. Прогон живёт на бэке и не
   * прерывается при переключении проекта, поэтому спиннер у проекта должен
   * опираться на все его сессии, а не на активную (см. runProjectBySession).
   */
  function isProjectRunning(path: string): boolean {
    if (!path) return false
    return Object.keys(busyBySession).some((sid) => busyBySession[sid] && runProjectBySession[sid] === path)
  }

  /**
   * Откуда прилетел запрос подтверждения: прогон знает свой проект и чат, даже
   * если сейчас открыт совсем другой проект. Раньше диалог молча приписывался
   * активному чату — и ответ уходил не туда.
   */
  function askContextLabel(sid: string): string {
    const path = runProjectBySession[sid] || active?.path || ''
    const proj = asList(projects).find((p) => p.path === path)
    const projectName = proj?.name || info.name || 'NotCursor.ai'
    const chat = asList(sessions).find((s) => s.id === sid)
    if (chat) return `Проект: ${projectName} · чат: ${chat.title || 'без имени'}`
    return `Проект: ${projectName} · другой чат`
  }

  function renderTree(entries: FileEntry[], depth = 0) {
    return asList(entries).map((f) => (
      <div key={f.path} className="tree-row" style={{paddingLeft: 8 + depth * 12}}>
        {f.isDir ? (
          <button type="button" className="tree-btn" onClick={() => toggleDir(f.path)}>
            {expanded[f.path] ? '▾' : '▸'} {f.name}
          </button>
        ) : (
          <button type="button" className={`tree-btn file ${editor?.path === f.path ? 'active' : ''}`} onClick={() => openFile(f.path)}>
            {f.name}
          </button>
        )}
        {f.isDir && expanded[f.path] && renderTree(expanded[f.path], depth + 1)}
      </div>
    ))
  }

  return (
    <div className="nc-app" data-theme={theme} data-density={density}>
      <header className="nc-topbar">
        <div className="nc-top-brand">
          <BrandMark size={34} animated={anyRunActive} />
          <strong>{info.name}</strong>
          <span className="nc-sub">v{info.version}</span>
        </div>
        <div className="nc-top-controls">
          <label className="nc-top-field" title={`Модель активного провайдера: ${providerLabel}`}>
            <span className="nc-top-field-label">Model <span className="nc-model-provider">({providerLabel})</span></span>
            <select
              value={model}
              onChange={(e) => void applyModel(e.target.value)}
              title={
                autoModels
                  ? 'Auto-models выберет модель сама; ручной выбор отключает Auto'
                  : `Модель ${providerLabel}`
              }
            >
              {activeProvider === 'zai'
                ? modelOptions(zaiModels, zaiModel).map((m) => (
                    <option key={m} value={m}>{m}</option>
                  ))
                : activeProvider === 'openrouter'
                  ? modelOptions(openrouterModels, openrouterModel).map((m) => (
                      <option key={m} value={m}>{m}</option>
                    ))
                : activeProvider === 'qwen'
                  ? modelOptions(qwenModels, qwenModel).map((m) => (
                      <option key={m} value={m}>{m}</option>
                    ))
                : activeProvider === 'kimi'
                  ? modelOptions(kimiModels, kimiModel).map((m) => (
                      <option key={m} value={m}>{kimiModelLabels[m] || m}</option>
                    ))
                : activeProvider === 'yandex'
                  ? modelOptions(yandexModels, yandexModel).map((m) => (
                      <option key={m} value={m}>{m}</option>
                    ))
                : isLocalProvider(activeProvider)
                  ? modelOptions(localModels, localModel).map((m) => (
                      <option key={m} value={m}>{m}</option>
                    ))
                : modelOptions(deepseekModels, deepseekModel).map((m) => (
                    <option key={m} value={m}>{deepseekModelLabels[m] || m}</option>
                  ))}
            </select>
          </label>
          <button
            type="button"
            className="nc-ghost"
            disabled={modelsRefreshing}
            onClick={() => void refreshActiveProviderModels()}
            title={`Перечитать модели у ${providerLabel}`}
          >
            {modelsRefreshing ? '…' : '↻ Models'}
          </button>
          {modelsRefreshHint ? (
            <span className="nc-pill" title={modelsRefreshHint}>{modelsRefreshHint}</span>
          ) : null}
          <label
            className="nc-top-check"
            title={
              isLocalProvider(activeProvider)
                ? 'Custom: меньшая coder-модель с tools для простых задач; крупнее — для сложных (модели без tools пропускаются)'
                : activeProvider === 'zai'
                ? 'Автовыбор: glm-4.7-flash (free) → glm-5.3 на сложных задачах; картинки → glm-5.3-flash'
                : activeProvider === 'openrouter'
                  ? 'Автовыбор: qwen3-coder-flash:floor → qwen3-coder:floor; картинки → qwen3-vl'
                  : activeProvider === 'qwen'
                  ? 'Автовыбор: qwen-plus → qwen-max на сложных задачах; картинки → qwen-vl-max'
                  : activeProvider === 'kimi'
                  ? 'Автовыбор: highspeed → k3.1-pro на сложных задачах; картинки → k3.1-pro'
                  : activeProvider === 'yandex'
                  ? 'Автовыбор: yandexgpt → qwen3-235b на сложных задачах'
                : 'Автовыбор flash / pro / vision по задаче и длине прогона'
            }
          >
            <input
              type="checkbox"
              checked={autoModels}
              onChange={(e) => {
                const on = e.target.checked
                setAutoModels(on)
                void SaveAutoModels(on)
              }}
            />
            <span>Auto-models</span>
          </label>
          {isLocalProvider(activeProvider) ? (
            <label
              className="nc-top-check"
              title="Custom lite: короткий промпт и ~12 tools (быстрее, но слабее на tool-calling). Выкл = полный агент как у облака — лучше для qwen-coder 7B/14B."
            >
              <input
                type="checkbox"
                checked={localLite}
                onChange={(e) => {
                  const on = e.target.checked
                  setLocalLite(on)
                  void SaveLocalLite(on)
                }}
              />
              <span>Custom lite</span>
            </label>
          ) : null}
          {activeProvider === 'deepseek' && deepseekPeak.peak && (
            <span
              className="nc-peak-warn"
              title={deepseekPeak.tooltip || 'Вы работаете в высокозагруженные часы, цена запросов удвоена'}
              aria-label={deepseekPeak.tooltip || 'Пиковые часы DeepSeek'}
            >
              !
            </span>
          )}
          <span className={`nc-pill ${keySet ? 'ok' : ''}`}>{providerReadyLabel}</span>
          <span
            className="nc-cost"
            title={
              (() => {
                const chatPct = cacheHitPct(usage.chatCacheHitTokens, usage.chatCacheMissTokens)
                const totPct = cacheHitPct(usage.cacheHitTokens, usage.cacheMissTokens)
                const cacheLine =
                  ` · chat cache ${usage.chatCacheHitTokens} hit / ${usage.chatCacheMissTokens} miss` +
                  (chatPct == null ? '' : ` (${chatPct}%)`) +
                  ` · total cache ${usage.cacheHitTokens} hit / ${usage.cacheMissTokens} miss` +
                  (totPct == null ? '' : ` (${totPct}%)`)
                if (activeProvider === 'zai') {
                  return `Провайдер Z.ai · чат: ${usage.chatInputTokens} in / ${usage.chatOutputTokens} out (${fmtUsd(usage.chatCostUsd)}) · total Z.ai: ${usage.inputTokens} in / ${usage.outputTokens} out (${fmtUsd(usage.costUsd)})` +
                    cacheLine +
                    (usage.balanceDetail ? ` · ${usage.balanceDetail}` : '')
                }
                if (activeProvider === 'openrouter') {
                  return `Провайдер OpenRouter · чат: ${usage.chatInputTokens} in / ${usage.chatOutputTokens} out (${fmtUsd(usage.chatCostUsd)}) · total OR: ${usage.inputTokens} in / ${usage.outputTokens} out (${fmtUsd(usage.costUsd)})` +
                    cacheLine +
                    (usage.balanceDetail ? ` · ${usage.balanceDetail}` : '')
                }
                if (activeProvider === 'qwen') {
                  return `Провайдер Qwen · чат: ${usage.chatInputTokens} in / ${usage.chatOutputTokens} out (${fmtUsd(usage.chatCostUsd)}) · total Qwen: ${usage.inputTokens} in / ${usage.outputTokens} out (${fmtUsd(usage.costUsd)})` +
                    cacheLine
                }
                if (activeProvider === 'kimi') {
                  return `Провайдер Kimi · чат: ${usage.chatInputTokens} in / ${usage.chatOutputTokens} out (${fmtUsd(usage.chatCostUsd)}) · total Kimi: ${usage.inputTokens} in / ${usage.outputTokens} out (${fmtUsd(usage.costUsd)})` +
                    cacheLine +
                    (usage.balanceOk
                      ? ` · баланс ${fmtBal(usage.balanceUsd)} (ваучер ${fmtBal(usage.balanceGranted)} + cash ${fmtBal(usage.balanceToppedUp)})`
                      : '')
                }
                if (activeProvider === 'yandex') {
                  return `Провайдер Yandex · чат: ${usage.chatInputTokens} in / ${usage.chatOutputTokens} out (${fmtUsd(usage.chatCostUsd)}) · total Yandex: ${usage.inputTokens} in / ${usage.outputTokens} out (${fmtUsd(usage.costUsd)})` +
                    cacheLine
                }
                if (isLocalProvider(activeProvider)) {
                  return `Провайдер Custom · чат: ${usage.chatInputTokens} in / ${usage.chatOutputTokens} out · total Custom: ${usage.inputTokens} in / ${usage.outputTokens} out` +
                    cacheLine +
                    ' · стоимость $0 (свой сервер)'
                }
                return `Провайдер DeepSeek · чат: ${usage.chatInputTokens} in / ${usage.chatOutputTokens} out (${fmtUsd(usage.chatCostUsd)}) · total DeepSeek: ${usage.inputTokens} in / ${usage.outputTokens} out (${fmtUsd(usage.costUsd)})` +
                  cacheLine +
                  (usage.balanceOk
                    ? (usage.balances.length > 0
                      ? ` · баланс ${usage.balances.map((w) => `${fmtBal(w.available, w.currency)} (бонус ${fmtBal(w.granted, w.currency)} + пополнение ${fmtBal(w.toppedUp, w.currency)})`).join(' + ')}`
                      : ` · баланс ${fmtBal(usage.balanceUsd)} (бонус ${fmtBal(usage.balanceGranted)} + пополнение ${fmtBal(usage.balanceToppedUp)})`)
                    : '')
              })()
            }
          >
            <span className="nc-cost-chat">{providerLabel} chat {fmtUsd(usage.chatCostUsd)}</span>
            <span className="nc-cost-sep">·</span>
            <span className="nc-cost-total">total {fmtUsd(usage.costUsd)}</span>
            <span className="nc-cost-sep">·</span>
            <span className="nc-cost-cache">{fmtCachePct(usage.chatCacheHitTokens, usage.chatCacheMissTokens)}</span>
            {ctxUsage && ctxUsage.used > 0 && (
              <>
                <span className="nc-cost-sep">·</span>
                <span
                  className="nc-cost-ctx"
                  title="Заполнение окна контекста: токены последнего запроса (prompt) и настроенный размер окна в Settings → Local → Context. Если сервер режет историю, значение подходит к границе."
                >
                  ctx {fmtTok(ctxUsage.used)}
                  {ctxUsage.limit > 0 ? ` / ${fmtTok(ctxUsage.limit)}` : ''}
                </span>
              </>
            )}
            {showBalance && (
              <>
                <span className="nc-cost-sep">·</span>
                <span
                  className="nc-cost-bal"
                  title={
                    activeProvider === 'deepseek'
                      ? 'Баланс DeepSeek = бонус (подарочные средства) + пополнение (оплачено вами). Кошельки USD и CNY считаются отдельно; меньше 1 на пополнении во всех валютах — работа скоро остановится.'
                      : activeProvider === 'openrouter'
                        ? 'Баланс OpenRouter — доступные кредиты на ключе. Тратятся только при запросах через OpenRouter; деньги DeepSeek не расходуются.'
                        : activeProvider === 'zai'
                          ? 'Баланс Z.ai (GLM) — доступные средства и гранты. Тратятся только при запросах через Z.ai.'
                          : 'Доступный баланс активного провайдера'
                  }
                >
                  {usage.balanceOk
                    ? (activeProvider === 'deepseek' && (usage.balances.length > 0 || usage.balanceDetail)
                      ? (
                        <>
                          <span className="nc-cost-bal-main" title="Доступно сейчас — сумма бонуса и пополнения; у DeepSeek кошельки USD и CNY отдельные">баланс {usage.balances.length > 0 ? fmtWallets(usage.balances) : fmtBal(usage.balanceUsd)}</span>
                          {/* На узком экране расшифровка прячется (CSS .nc-cost-bal-detail):
                              иначе полоса не влезает в строку и шапка становится трёхстрочной. */}
                          <span className="nc-cost-bal-detail">
                            {usage.balances.length > 0
                              ? usage.balances.map((w) => (
                                <span key={w.currency}>
                                  <span className="nc-cost-sep">·</span>
                                  <span
                                    className={w.toppedUp < 1 ? 'nc-bal-low' : ''}
                                    title={w.toppedUp < 1
                                      ? `${w.currency}: пополнение меньше 1 — бонус ${fmtBal(w.granted, w.currency)} + пополнение ${fmtBal(w.toppedUp, w.currency)}, работа скоро остановится`
                                      : `${w.currency}: бонус ${fmtBal(w.granted, w.currency)} + пополнение ${fmtBal(w.toppedUp, w.currency)}`}
                                  >
                                    пополнение {fmtBal(w.toppedUp, w.currency)}
                                  </span>
                                </span>
                              ))
                              : (
                                <>
                                  <span className="nc-cost-sep">·</span>
                                  <span title="Бонус — бесплатные средства от DeepSeek, тратятся первыми">бонус {fmtBal(usage.balanceGranted)}</span>
                                  <span className="nc-cost-sep">·</span>
                                  <span
                                    className={usage.balanceToppedUp < 1 ? 'nc-bal-low' : ''}
                                    title={usage.balanceToppedUp < 1 ? 'Пополнение меньше $1 — работа скоро остановится' : 'Пополнение — оплаченные вами средства'}
                                  >
                                    пополнение {fmtBal(usage.balanceToppedUp)}
                                  </span>
                                </>
                              )}
                          </span>
                        </>
                      )
                      : `баланс ${fmtBal(usage.balanceUsd, usage.balances[0]?.currency)}`)
                    : 'баланс —'}
                </span>
              </>
            )}
          </span>
          <span className="nc-top-sep-actions">
            <button
              type="button"
              className="nc-top-icon-btn"
              onClick={() => void applyTheme(theme === 'dark' ? 'light' : 'dark')}
              title={theme === 'dark' ? 'Светлая тема' : 'Тёмная тема'}
              aria-label={theme === 'dark' ? 'Переключить на светлую тему' : 'Переключить на тёмную тему'}
            >
              {theme === 'dark' ? (
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                  <circle cx="12" cy="12" r="4" />
                  <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />
                </svg>
              ) : (
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                  <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
                </svg>
              )}
            </button>
            <button
              type="button"
              className="nc-top-icon-btn"
              onClick={() => setSettingsVisible((v) => !v)}
              title="Настройки"
              aria-label="Показать или скрыть настройки"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                <circle cx="12" cy="12" r="3" />
                <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
              </svg>
            </button>
          </span>
        </div>
      </header>
      <div
        className={`nc-root ${showTree ? '' : 'no-tree'} ${showSettings ? '' : 'no-settings'}`}
        style={{
          ['--layout-projects' as string]: `${layout.projectsW}px`,
          ['--layout-tree' as string]: `${layout.treeW}px`,
          ['--layout-settings' as string]: `${layout.settingsW}px`,
        }}
      >
        <aside className="nc-projects">
          <div className="nc-project-new" ref={projectMenuRef}>
            <button
              type="button"
              className="nc-project-new-btn"
              aria-haspopup="menu"
              aria-expanded={projectMenu}
              onClick={() => {
                setProjectMenu((v) => {
                  const next = !v
                  if (next) {
                    const r = projectMenuRef.current?.getBoundingClientRect()
                    setMenuPos(r ? {left: Math.round(r.left), top: Math.round(r.bottom) + 4} : null)
                  } else {
                    setMenuPos(null)
                  }
                  return next
                })
              }}
            >
              Menu <span className="nc-project-new-caret">▾</span>
            </button>
            {projectMenu && (
              <div
                className="nc-ctx-menu nc-project-new-menu nc-app-menu"
                role="menu"
                style={menuPos ? {left: menuPos.left, top: menuPos.top} : undefined}
              >
                <div className="nc-menu-section">
                  <div className="nc-menu-heading">Project</div>
                  <button type="button" role="menuitem" onClick={() => void openPicked()}>
                    Open project…
                  </button>
                  <button type="button" role="menuitem" onClick={() => void openNewProject()}>
                    Create project…
                  </button>
                  <button type="button" role="menuitem" onClick={() => void openCloneDlg()}>
                    Clone repository…
                  </button>
                  <button type="button" role="menuitem" onClick={() => openWorkspaceDlg()}>
                    New workspace…
                  </button>
                  <button type="button" role="menuitem" disabled={!active} onClick={() => openWorkspaceFromActive()}>
                    {active?.workspace ? 'Edit workspace folders…' : 'Workspace from this project…'}
                  </button>
                  <p className="nc-menu-hint">
                    Workspace — несколько папок с проектами в одном чате: агент видит их все сразу. Папки на диске
                    не копируются. Можно бросить папки прямо в окно.
                  </p>
                </div>
                <div className="nc-menu-section">
                  <div className="nc-menu-heading">File</div>
                  <button type="button" role="menuitem" onClick={() => void openArchivesView()}>
                    Archived chats
                  </button>
                  <button type="button" role="menuitem" onClick={() => void toggleShowFiles()}>
                    {showTree ? 'Hide files' : 'Show files'}
                  </button>
                  <button type="button" role="menuitem" onClick={() => void exitApp()}>
                    Exit
                  </button>
                </div>
                <div className="nc-menu-section">
                  <div className="nc-menu-heading">Settings</div>
                  <button type="button" role="menuitem" onClick={() => void toggleSettingsView()}>
                    {showSettings ? 'Hide Settings' : 'Settings'}
                  </button>
                  <button type="button" role="menuitem" onClick={() => void openModelPricesView()}>
                    Model prices
                  </button>
                </div>
                <div className="nc-menu-section">
                  <div className="nc-menu-heading">Help</div>
                  <button type="button" role="menuitem" onClick={() => void openAbout()}>
                    About
                  </button>
                </div>
              </div>
            )}
          </div>
          <div className="nc-section-label">Projects</div>
          <ul className="nc-list" onClick={() => setProjectCtx(null)}>
            {asList(projects).length === 0 && (
              <li className="nc-empty">Нет проектов — «Menu» → Project → Open project / Create project / Clone repository</li>
            )}
            {asList(projects).map((p) => {
              const running = isProjectRunning(p.path)
              const done = !running && Boolean(runDoneByProject[p.path])
              return (
              <li key={p.path} className={active?.path === p.path ? 'active' : ''}>
                <button
                  type="button"
                  className={`nc-project-lock ${p.locked ? 'on' : ''}`}
                  title={p.locked
                    ? 'Проект на замке: писать нельзя. Снять замок'
                    : 'Поставить замок: запретить отправку и запуск агента в этом проекте'}
                  onClick={(e) => {
                    e.stopPropagation()
                    void toggleProjectLock(p.path, !p.locked)
                  }}
                >
                  <LockIcon locked={Boolean(p.locked)} />
                </button>
                <button
                  type="button"
                  className={`nc-project-btn ${running ? 'busy' : ''}`}
                  onClick={() => openProject(p.path)}
                  onContextMenu={(e) => {
                    e.preventDefault()
                    e.stopPropagation()
                    setProjectCtx({x: e.clientX, y: e.clientY, path: p.path, name: p.name, workspace: p.workspace})
                  }}
                  title={`${p.workspace ? (p.roots ?? []).join('\n') : p.path}${running ? ' — идёт работа' : done ? ' — прогон завершён' : ''}`}
                >
                  <ProjectIcon src={p.iconUrl} name={p.name} workspace={p.workspace} />
                  <span className="nc-project-name">
                    {running ? (
                      <span className="nc-spin" title="Идёт работа" aria-label="Идёт работа" />
                    ) : done ? (
                      <span className="nc-done" title="Прогон завершён — проект ещё не открывали" aria-label="Прогон завершён">✓</span>
                    ) : null}
                    {p.name}
                    {p.workspace ? (
                      <span className="nc-project-sub">{(p.roots ?? []).map(folderBaseName).join(' · ')}</span>
                    ) : null}
                  </span>
                </button>
              </li>
              )
            })}
          </ul>
          <div className="nc-vsplit" onMouseDown={(e) => beginResize('projects', e)} />
        </aside>

        {showTree && (
          <aside className="nc-tree">
            <div className="nc-section-label">{active?.name || 'Files'}</div>
            <div className="tree-scroll">
              {!active && <div className="nc-empty">Сначала откройте проект</div>}
              {active && asList(files).length === 0 && <div className="nc-empty">Пустая папка</div>}
              {renderTree(files)}
            </div>
            <div className="nc-vsplit" onMouseDown={(e) => beginResize('tree', e)} />
          </aside>
        )}

        <main
          className={`nc-main ${showTerm ? '' : 'no-term'} ${editor ? 'has-editor' : ''}`}
          style={{['--layout-terminal' as string]: `${layout.terminalH}px`}}
        >
          <section
            className="nc-chat"
            style={{
              ['--layout-composer' as string]: `${layout.composerH}px`,
              ['--layout-chat-max' as string]: layout.chatMaxW > 0 ? `${layout.chatMaxW}px` : '100%',
            }}
          >
            <header className="nc-chat-head">
              <div className="nc-tabs">
                {sessions.map((s) => (
                  editingTabId === s.id ? (
                    <input
                      key={s.id}
                      className="nc-tab-rename"
                      autoFocus
                      value={editingTitle}
                      onChange={(e) => setEditingTitle(e.target.value)}
                      onBlur={() => void commitRename(s.id)}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') void commitRename(s.id)
                        else if (e.key === 'Escape') setEditingTabId('')
                      }}
                    />
                  ) : (
                    <button
                      key={s.id}
                      type="button"
                      className={`nc-tab ${s.id === activeSessionId ? 'active' : ''} ${busyBySession[s.id] ? 'busy' : ''}`}
                      onClick={() => void switchSession(s.id)}
                      onDoubleClick={() => startRename(s.id, s.title)}
                      title={`${s.title || 'Chat'} (двойной клик — переименовать)`}
                    >
                      {busyBySession[s.id] ? (
                        <span className="nc-spin" title="Идёт работа" aria-label="Идёт работа" />
                      ) : itemsBySession[s.id]?.length ? (
                        <span className="nc-done" title="Работа завершена" aria-label="Работа завершена">✓</span>
                      ) : null}
                      <span className="nc-tab-title">{s.title || 'Chat'}</span>
                      {(queues[s.id]?.length ?? 0) > 0 && (
                        <span className="nc-tab-queue" title={`Отложенных вопросов: ${queues[s.id].length}`}>
                          {queues[s.id].length}
                        </span>
                      )}
                      {sessions.length > 1 && (
                        <span
                          className="nc-tab-x"
                          onClick={(e) => {
                            e.stopPropagation()
                            setPendingCloseChatId(s.id)
                          }}
                        >×</span>
                      )}
                    </button>
                  )
                ))}
                <button type="button" className="nc-tab add" onClick={() => void createSession()} title="Новый чат">+</button>
              </div>
              <div className="nc-actions">
                {isLocalProvider(activeProvider) && localHealth ? (
                  <span
                    className={`nc-pill ${localHealth.level === 'ok' ? 'ok' : localHealth.level}`}
                    title={localHealth.detail || 'Состояние своего сервера (клик — обновить)'}
                    onClick={() => void refreshLocalHealth()}
                    style={{cursor: 'pointer'}}
                  >
                    {localHealth.label}
                  </span>
                ) : null}
                <span
                  className="nc-pill"
                  style={{cursor: 'pointer'}}
                  onClick={() => void openRulesBreakdown()}
                  title="Сколько правил реально отдаём модели (тело в промпте) из всех найденных. Клик — разбивка: применены всегда, подключены к запросу, только каталог, не отдаём вовсе"
                >
                  <span className="nc-rules-label">Rules Applied/Total: </span>
                  {rulesStatusRows.length > 0
                    ? `${rulesStatusRows.filter((r) => r.state === 'always' || r.state === 'turn').length}/${rulesStatusRows.length}`
                    : `${rulesApplied}/${rulesTotal}`}
                </span>
                {statusText ? <span className="nc-pill">{statusText}</span> : null}
                <button
                  type="button"
                  className={`nc-ghost ${planMode ? 'on' : ''}`}
                  onClick={() => {
                    const on = !planMode
                    setPlanMode(on)
                    void SavePlanMode(on)
                  }}
                  title="Plan: только чтение и план. Act — правки и shell."
                >
                  {planMode ? 'Plan' : 'Act'}
                </button>
                <button type="button" className="nc-ghost" onClick={async () => {
                  await ClearChat()
                  const empty: ChatItem[] = [{kind: 'system', content: 'Чат очищен'}]
                  if (activeSessionId) setSessionItems(activeSessionId, () => empty)
                  await SaveChat(JSON.stringify(empty)).catch(() => undefined)
                  await applyUsageStats()
                }} title="Очистить текущий чат">Clear</button>
                <button type="button" className="nc-ghost" onClick={() => void archiveChat()} disabled={!activeSessionId || busy} title="Перенести текущий чат в архив (папка chat_archive)">Archive</button>
                {retryVisible && !busy && (
                  <button type="button" className="nc-ghost" onClick={() => void retryLast()} title="Повторить последний запрос">Reconnect</button>
                )}
                <button type="button" className="nc-ghost" disabled={!busy} onClick={() => void stopRun()} title="Остановить запуск агента в этом чате">Stop</button>
                <button
                  type="button"
                  className={`nc-ghost ${chatFindOpen ? 'on' : ''}`}
                  onClick={() => {
                    setChatFindOpen((open) => {
                      if (open) {
                        setChatFindQuery('')
                        setChatFindIndex(0)
                        return false
                      }
                      return true
                    })
                  }}
                  title="Поиск по чату (Ctrl+F)"
                >
                  Find
                </button>
              </div>
            </header>
            {startupNotice.reason && !noticeDismissed && (
              <div className="nc-restart-note" role="status">
                <span className="nc-restart-icon" aria-hidden>⟳</span>
                <span className="nc-restart-text">
                  {startupNoticeText(startupNotice)}
                  {interruptedSeen ? ' Незавершённые шаги агента помечены как «прервано» — их нужно повторить.' : ''}
                </span>
                <button
                  type="button"
                  className="nc-restart-x"
                  title="Скрыть"
                  onClick={() => setNoticeDismissed(true)}
                >
                  ✕
                </button>
              </div>
            )}
            {updateInfo?.available && !updateDismissed && (
              <div className="nc-restart-note nc-update-note" role="status">
                <span className="nc-restart-icon" aria-hidden>⭳</span>
                <span className="nc-restart-text">
                  {updatePhase === 'installing'
                    ? `Версия ${String(updateInfo.latest)} скачана — перезапускаю приложение…`
                    : updatePhase === 'downloading'
                      ? `Скачиваю ${String(updateInfo.latest)}… ${updatePercent}%`
                      : updateInfo.sameVersion
                        ? `Версия ${String(updateInfo.latest)} та же, но ${
                            updateInfo.source === 'mirror' ? 'на зеркале' : 'на GitHub'
                          } другая сборка: ваш файл ${
                            updateInfo.localHash ? String(updateInfo.localHash).slice(0, 12) : '?'
                          }, там ${
                            updateInfo.buildHash ? String(updateInfo.buildHash).slice(0, 12) : '?'
                          }${updateInfo.assetSize ? ` (скачать ${fmtBytes(Number(updateInfo.assetSize))})` : ''}.`
                        : `Доступна новая версия ${String(updateInfo.latest)} (у вас ${String(updateInfo.current)}${
                            updateInfo.assetSize ? `; скачать ${fmtBytes(Number(updateInfo.assetSize))}` : ''
                          }).`}
                  {updateSourceNote(updateInfo)}
                  {updateError ? ` ${updateError}` : ''}
                  {updatePhase === 'idle' && anyRunActive
                    ? ' Идёт прогон: обновление остановит приложение и потеряет ответ — дождитесь конца или нажмите «Стоп».'
                    : ''}
                </span>
                {updatePhase === 'idle' && (
                  <button
                    type="button"
                    className="nc-ghost nc-update-btn"
                    disabled={anyRunActive}
                    title={anyRunActive ? 'Идёт прогон — обновление оборвёт его и потеряет ответ' : undefined}
                    onClick={() => void startUpdate()}
                  >
                    {updateInfo.assetFound ? 'Скачать и перезапустить' : 'Открыть релиз'}
                  </button>
                )}
                {updatePhase === 'idle' && (
                  <button
                    type="button"
                    className="nc-ghost nc-update-btn"
                    onClick={() => {
                      const url = String(updateInfo.url || '')
                      if (url) BrowserOpenURL(url)
                    }}
                  >
                    Что нового
                  </button>
                )}
                {updatePhase === 'idle' && (
                  <button type="button" className="nc-restart-x" title="Позже" onClick={() => setUpdateDismissed(true)}>
                    ✕
                  </button>
                )}
              </div>
            )}
            {chatFindOpen && (
              <div className="nc-find-bar" role="search">
                <label className="nc-find-label">
                  <span className="nc-find-label-text">Найти</span>
                  <input
                    ref={chatFindInputRef}
                    className="nc-find-input"
                    type="search"
                    value={chatFindQuery}
                    placeholder="слово или фраза…"
                    autoComplete="off"
                    spellCheck={false}
                    onChange={(e) => {
                      setChatFindQuery(e.target.value)
                      setChatFindIndex(0)
                    }}
                    onKeyDown={(e) => {
                      if (e.key === 'Escape') {
                        e.preventDefault()
                        e.stopPropagation()
                        setChatFindOpen(false)
                        setChatFindQuery('')
                        setChatFindIndex(0)
                        return
                      }
                      if (e.key === 'Enter') {
                        e.preventDefault()
                        if (!chatFindQuery.trim() || chatFindCount === 0) return
                        setChatFindIndex((i) => (e.shiftKey ? i - 1 : i + 1))
                      }
                    }}
                  />
                </label>
                <span className="nc-find-count" title="Совпадения в чате">
                  {chatFindQuery.trim()
                    ? chatFindCount > 0
                      ? `${((chatFindIndex % chatFindCount) + chatFindCount) % chatFindCount + 1}/${chatFindCount}`
                      : '0/0'
                    : '—'}
                </span>
                <button
                  type="button"
                  className="nc-ghost"
                  disabled={!chatFindQuery.trim() || chatFindCount === 0}
                  onClick={() => setChatFindIndex((i) => i - 1)}
                  title="Предыдущее (Shift+Enter / Shift+F3)"
                >
                  ↑
                </button>
                <button
                  type="button"
                  className="nc-ghost"
                  disabled={!chatFindQuery.trim() || chatFindCount === 0}
                  onClick={() => setChatFindIndex((i) => i + 1)}
                  title="Следующее (Enter / F3)"
                >
                  ↓
                </button>
                <button
                  type="button"
                  className="nc-ghost"
                  onClick={() => {
                    setChatFindOpen(false)
                    setChatFindQuery('')
                    setChatFindIndex(0)
                  }}
                  title="Закрыть (Esc / Ctrl+F)"
                >
                  ×
                </button>
              </div>
            )}
            <div
              className="nc-thread"
              ref={chatRef}
              onWheel={(e) => {
                // Отмена подавления: если пользователь сам крутит во время
                // плавного скролла, пусть onScroll решает по расстоянию до низа.
                if (e.deltaY < 0) smoothScrollRef.current = false
              }}
              onScroll={(e) => {
                const el = e.currentTarget
                const dist = el.scrollHeight - el.scrollTop - el.clientHeight
                if (dist <= 80) {
                  stickToBottomRef.current = true
                  smoothScrollRef.current = false
                  setShowScrollDown(false)
                  setScrollDownHasNew(false)
                } else if (!smoothScrollRef.current && dist > 120) {
                  stickToBottomRef.current = false
                  setShowScrollDown(true)
                }
              }}
            >
              <div className="nc-thread-inner" ref={setThreadInnerRef}>
                <div
                  className="nc-chat-wsplit left"
                  title="Изменить ширину чата"
                  onMouseDown={(e) => beginResize('chat', e, 'left')}
                />
                <div
                  className="nc-chat-wsplit right"
                  title="Изменить ширину чата"
                  onMouseDown={(e) => beginResize('chat', e, 'right')}
                />
                {hiddenItems > 0 && (
                  <button
                    type="button"
                    className="nc-show-earlier"
                    onClick={() => setChatRenderWindow((n) => n + 400)}
                  >
                    Показать раньше · ещё {hiddenItems.toLocaleString('ru-RU')} сообщ.
                  </button>
                )}
                {displayRows.map((row, idx, all) => {
                  const isLastRow = idx === all.length - 1
                  if (row.kind === 'turn_steps') {
                    return <IntermediateGroup key={row.key} rows={row.rows} steps={row.steps} expand={expandSignal} />
                  }
                  if (row.kind === 'process') {
                    return <ProcessGroup key={row.key} rows={row.rows} expand={expandSignal} />
                  }
                  if (row.kind === 'tool_group') {
                    return <ToolGroup key={row.key} summary={row.summary} tools={row.tools} expand={expandSignal} />
                  }
                  if (row.kind === 'todos') {
                    return <TodoPanel key={row.key} todos={todos} expand={expandSignal} busy={false} onContext={openTodoCtx} />
                  }
                  const m = row.item
                  if (m.kind === 'tool') {
                    return <ToolCard key={row.key} item={m} onReviewReturn={(t) => void sendChat(undefined, t)} />
                  }
                  if (m.kind === 'subagent') {
                    return <SubagentCard key={row.key} item={m} />
                  }
                  if (m.kind === 'file') {
                    return (
                      <div key={row.key} className="nc-msg file">
                        <div className="nc-role">файл · {m.path}</div>
                        <pre className="nc-file-body">{m.content}</pre>
                      </div>
                    )
                  }
                  if (m.kind === 'reasoning') {
                    // Only the block that is still streaming gets a ticking timer.
                    const startedAt = busy && isLastRow && activeSessionId
                      ? reasoningStartRef.current[activeSessionId] || undefined
                      : undefined
                    return (
                      <ThinkingBlock
                        key={row.key}
                        content={m.content}
                        seconds={m.seconds}
                        startedAt={startedAt}
                        collapsed
                        expand={expandSignal}
                      />
                    )
                  }
                  if (m.kind === 'progress') {
                    const first = (m.content || '').split('\n')[0] || 'этап'
                    return (
                      <details key={row.key} className="nc-msg progress">
                        <summary className="nc-progress-sum">{first}</summary>
                        <pre className="nc-progress-body">{m.content}</pre>
                      </details>
                    )
                  }
                  return (
                    <div key={row.key} className={`nc-msg ${m.kind}`} onContextMenu={openQuoteCtx}>
                      <div className="nc-role">
                        {m.kind === 'user' ? 'Вы' : m.kind === 'assistant' ? 'Агент' : 'Система'}
                      </div>
                      {m.kind === 'user' && m.attachments && m.attachments.length > 0 && (
                        <div className="nc-att-row">
                          {m.attachments.map((a, i) => (
                            a.isImage && a.dataUrl
                              ? <img key={i} className="nc-att-thumb" src={a.dataUrl} alt={a.name} />
                              : <span key={i} className="nc-att-chip">{a.name}</span>
                          ))}
                        </div>
                      )}
                      {m.kind === 'assistant'
                        ? <Markdown content={m.content} />
                        : <pre>{m.content}</pre>}
                      {m.kind === 'assistant' && m.content.trim() !== '' && <MessageActions text={m.content} />}
                      {m.kind === 'assistant' && m.at ? (
                        <div className="nc-msg-time" title="Время вывода ответа агента">
                          {fmtAnswerTime(m.at)}
                        </div>
                      ) : null}
                    </div>
                  )
                })}
                {busy && (
                  <div className="nc-msg status">
                    <div className="nc-role">статус</div>
                    <pre>думаю… {runStatusElapsed}</pre>
                  </div>
                )}
                {busy && todosVisible && todoFlowAt === undefined && <TodoPanel todos={todos} expand={expandSignal} busy={busy} onContext={openTodoCtx} />}
                <div aria-hidden className="nc-thread-end" />
              </div>
            </div>
            <div className="nc-chat-hsplit" onMouseDown={(e) => beginResize('composer', e)} />
            {queue.length > 0 && (
              <div className="nc-queue-pending" aria-label="Отложенные запросы">
                <div className="nc-queue-head">
                  <span className="nc-queue-title">
                    В очереди: {queue.length}
                    {active ? ` · ${active.name}` : ''}
                  </span>
                  <span className="nc-queue-hint">
                    {busy ? '«Отправить» — вслед текущему прогону, «Параллельно» — отдельной дорожкой' : 'отправляю…'}
                  </span>
                </div>
                <div className="nc-queue-list">
                  {queue.map((q) => (
                    <div key={q.id} className="nc-queue-card">
                      <div className="nc-queue-card-text">
                        {q.text || (q.atts.length ? `(вложения: ${q.atts.length})` : '(пусто)')}
                      </div>
                      <div className="nc-queue-card-actions">
                        <button
                          type="button"
                          className="nc-ghost"
                          title="Отправить вслед текущему прогону: агент подхватит между шагами, не прерываясь"
                          onClick={() => void sendQueuedNext(q.id)}
                        >
                          Отправить
                        </button>
                        <button
                          type="button"
                          className="nc-ghost"
                          title="Вернуть запрос в поле ввода и поправить текст (вложения сохранятся)"
                          onClick={() => editQueued(q.id)}
                        >
                          Изменить
                        </button>
                        <button
                          type="button"
                          className="nc-ghost"
                          title="Запустить этот запрос параллельно текущему (multitask)"
                          onClick={() => void sendQueuedNow(q.id)}
                        >
                          Параллельно
                        </button>
                        <button
                          type="button"
                          className="nc-ghost"
                          title="Убрать из очереди"
                          onClick={() => dismissQueued(q.id)}
                        >
                          ×
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}
            {toolAsk && (
              <div className="nc-ask-dock" role="dialog" aria-labelledby="nc-tool-ask-title">
                {toolAsk.name === 'ask_user' ? (
                  <AskUserDialog
                    sessionId={toolAsk.sessionId}
                    callId={toolAsk.callId}
                    args={toolAsk.args}
                    answer={askAnswer}
                    setAnswer={setAskAnswer}
                    onDone={() => { setToolAsk(null); setAskAnswer(''); returnAfterAsk() }}
                  />
                ) : (
                  <>
                    <p className="nc-confirm-app">{askContextLabel(toolAsk.sessionId)}</p>
                    <h2 id="nc-tool-ask-title">Разрешить «{toolAsk.name}»?</h2>
                    {toolAsk.reason ? (
                      <p className="nc-rule-edit-err" style={{fontWeight: 600}}>{toolAsk.reason}</p>
                    ) : null}
                    <p className="nc-help">
                      {toolAsk.reason
                        ? `Команда меняет данные вне текущего проекта. Такие изменения подтверждаются всегда — даже когда галочка «Confirm dangerous tools» выключена. Чтение вне проекта (Get-Content, git log, dir) разрешено молча.`
                        : 'Агент хочет выполнить потенциально опасное действие.'}
                    </p>
                    <pre className="nc-tool-ask-args">{toolAsk.args || '(no args)'}</pre>
                    <p className="nc-help">
                      «Разрешить и не спрашивать» — для этого инструмента целиком, во всех чатах и
                      проектах; запоминается и после перезапуска приложения (для run_terminal это
                      отключает и проверку выхода за проект). Сбросить — выключить и снова включить
                      «Confirm dangerous tools» в Settings → Agent.
                    </p>
                    <div className="nc-close-project-actions">
                      <button
                        type="button"
                        onClick={() => {
                          const ask = toolAsk
                          setToolAsk(null)
                          returnAfterAsk()
                          ResolveToolApproval(ask.sessionId, ask.callId, true)
                        }}
                      >
                        Разрешить
                      </button>
                      <button
                        type="button"
                        className="nc-ghost"
                        title={`Больше не спрашивать про ${toolAsk.name} во всех чатах`}
                        onClick={() => {
                          const ask = toolAsk
                          setToolAsk(null)
                          returnAfterAsk()
                          AllowToolForSession(ask.sessionId, ask.name)
                          ResolveToolApproval(ask.sessionId, ask.callId, true)
                        }}
                      >
                        Разрешить и не спрашивать
                      </button>
                      <button
                        type="button"
                        className="nc-danger"
                        onClick={() => {
                          const ask = toolAsk
                          setToolAsk(null)
                          returnAfterAsk()
                          ResolveToolApproval(ask.sessionId, ask.callId, false)
                        }}
                      >
                        Запретить
                      </button>
                    </div>
                  </>
                )}
              </div>
            )}
            <div className="nc-composer-wrap">
              {showScrollDown && (
                <button
                  type="button"
                  className={`nc-scroll-down${scrollDownHasNew ? ' has-new' : ''}`}
                  aria-label="К последнему сообщению"
                  title="К последнему сообщению"
                  onClick={() => scrollChatToBottom()}
                >
                  <span aria-hidden>↓</span>
                  {scrollDownHasNew && <span className="nc-scroll-down-dot" aria-hidden />}
                </button>
              )}
              {showRunStatus && (
                <div className="nc-run-status" title="Текущий этап работы агента">
                  <span className="nc-run-dot" aria-hidden />
                  <span className="nc-run-elapsed">⏱ {runStatusElapsed}</span>
                  {runStatusStep && <span className="nc-run-step">{runStatusStep}</span>}
                  {runInfo?.action || runInfo?.current
                    ? <span className="nc-run-current">{runInfo.action || `сейчас: ${runInfo.current}`}</span>
                    : null}
                  {activeTodo && <span className="nc-run-todo">осталось: {activeTodo.content}</span>}
                </div>
              )}
              {active?.locked && (
                <div className="nc-locked-banner" role="status">
                  <LockIcon locked />
                  <span>Проект «{active.name}» на замке — отправка сообщений и запуск агента запрещены.</span>
                  <button type="button" className="nc-ghost" onClick={() => void toggleProjectLock(active.path, false)}>Снять замок</button>
                </div>
              )}
              <form
                className={`nc-composer ${dragOver ? 'drag' : ''}`}
                onSubmit={sendChat}
                onDragOver={(e) => { e.preventDefault(); setDragOver(true) }}
                onDragLeave={() => setDragOver(false)}
                onDrop={(e) => {
                  e.preventDefault()
                  setDragOver(false)
                  void addFiles(e.dataTransfer.files)
                }}
              >
                <div
                  className="nc-chat-wsplit left"
                  title="Изменить ширину чата"
                  onMouseDown={(e) => beginResize('chat', e, 'left')}
                />
                <div
                  className="nc-chat-wsplit right"
                  title="Изменить ширину чата"
                  onMouseDown={(e) => beginResize('chat', e, 'right')}
                />
                {pendingAtts.length > 0 && (
                  <div className="nc-att-pending">
                    {pendingAtts.map((a) => (
                      <div key={a.id} className="nc-att-chip pending">
                        {a.isImage && a.dataUrl
                          ? <img src={a.dataUrl} alt={a.name} />
                          : <span>{a.name}</span>}
                        <button type="button" className="nc-att-rm" onClick={() => setPendingAtts((p) => p.filter((x) => x.id !== a.id))}>×</button>
                      </div>
                    ))}
                  </div>
                )}
                <textarea
                  ref={composerRef}
                  value={input}
                  onChange={(e) => setInput(stripUrlContext(e.target.value))}
                  disabled={Boolean(active?.locked)}
                  placeholder={active?.locked
                    ? 'Проект на замке — снимите замок в списке проектов, чтобы писать'
                    : 'Спросите агента… Ctrl+V / drag-drop — скриншот или файл'}
                  rows={3}
                  onPaste={(e) => {
                    const files = e.clipboardData?.files
                    if (files && files.length > 0) {
                      e.preventDefault()
                      void addFiles(files)
                      return
                    }
                    const items = e.clipboardData?.items
                    if (!items) return
                    const collected: File[] = []
                    for (let i = 0; i < items.length; i++) {
                      const it = items[i]
                      if (it.kind === 'file') {
                        const f = it.getAsFile()
                        if (f) collected.push(f)
                      }
                    }
                    if (collected.length) {
                      e.preventDefault()
                      void addFiles(collected)
                    }
                  }}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !e.shiftKey) {
                      e.preventDefault()
                      void sendChat()
                    }
                  }}
                />
                <div className="nc-composer-bar">
                  <div className="nc-composer-left">
                    <button type="button" className="nc-ghost" onClick={() => fileInputRef.current?.click()}>Attach</button>
                    <input
                      ref={fileInputRef}
                      type="file"
                      multiple
                      hidden
                      onChange={(e) => {
                        if (e.target.files) void addFiles(e.target.files)
                        e.target.value = ''
                      }}
                    />
                    <span className="nc-hint">Enter — отправить · картинки → vision</span>
                    {(items.some((i) => i.kind === 'reasoning' || i.kind === 'tool') || todos.length > 0) && (
                      <div className="nc-composer-tools">
                        <label className="nc-chat-model" title="Провайдер этого чата: пусто — провайдер проекта. Модель ниже берётся из выбранного провайдера.">
                          <select
                            value={activeChatProvider}
                            disabled={busy}
                            onChange={(e) => void saveChatProvider(e.target.value)}
                          >
                            <option value="">Провайдер: как в проекте</option>
                            <option value="deepseek">DeepSeek</option>
                            <option value="openrouter">OpenRouter</option>
                            <option value="zai">Z.ai</option>
                            <option value="qwen">Qwen</option>
                            <option value="kimi">Kimi</option>
                            <option value="yandex">Yandex</option>
                          </select>
                        </label>
                        <label className="nc-chat-model" title="Модель этого чата: пусто — Auto/по настройкам. Эскалация во время работы на другие чаты не распространяется.">
                          <select
                            value={activeChatModel}
                            disabled={busy}
                            onChange={(e) => void saveChatModel(e.target.value)}
                          >
                            <option value="">Auto (по настройкам)</option>
                            {chatProvider === 'zai'
                              ? modelOptions(zaiModels, zaiModel).map((m) => (<option key={m} value={m}>{m}</option>))
                              : chatProvider === 'openrouter'
                                ? modelOptions(openrouterModels, openrouterModel).map((m) => (<option key={m} value={m}>{m}</option>))
                                : chatProvider === 'qwen'
                                  ? modelOptions(qwenModels, qwenModel).map((m) => (<option key={m} value={m}>{m}</option>))
                                  : chatProvider === 'kimi'
                                    ? modelOptions(kimiModels, kimiModel).map((m) => (<option key={m} value={m}>{kimiModelLabels[m] || m}</option>))
                                  : chatProvider === 'yandex'
                                    ? modelOptions(yandexModels, yandexModel).map((m) => (<option key={m} value={m}>{m}</option>))
                                    : isLocalProvider(chatProvider)
                                      ? modelOptions(localModels, localModel).map((m) => (<option key={m} value={m}>{m}</option>))
                                      : modelOptions(deepseekModels, deepseekModel).map((m) => (<option key={m} value={m}>{deepseekModelLabels[m] || m}</option>))}
                          </select>
                        </label>
                        <button
                          type="button"
                          className="nc-expand-all"
                          title={allBlocksOpen ? 'Свернуть все блоки активности' : 'Развернуть все блоки активности'}
                          onClick={() => {
                            const next = !allBlocksOpen
                            setAllBlocksOpen(next)
                            setExpandSignal((s) => ({open: next, n: s.n + 1}))
                          }}
                        >
                          {allBlocksOpen ? 'Свернуть всё' : 'Развернуть всё'}
                        </button>
                      </div>
                    )}
                  </div>
                  <button type="submit" disabled={Boolean(active?.locked) || (!input.trim() && pendingAtts.length === 0)}>{busy ? 'Send' : 'Send'}</button>
                </div>
              </form>
            </div>
          </section>

          {editor && (
            <section className="nc-editor">
              <div className="nc-hsplit" onMouseDown={(e) => beginResize('terminal', e)} />
              <div className="nc-term-head">
                <span className="nc-editor-path" title={editor.path}>{editor.path}{editor.content !== editor.orig ? ' •' : ''}</span>
                <div className="nc-term-run">
                  <button type="button" onClick={() => void saveEditor()} disabled={editor.content === editor.orig}>Save</button>
                  <button type="button" className="nc-ghost" onClick={() => { setEditor(null); void SetIDEContext('', 0) }}>Close</button>
                </div>
              </div>
              <textarea
                className="nc-editor-body"
                spellCheck={false}
                value={editor.content}
                onChange={(e) => {
                  const content = e.target.value
                  setEditor((prev) => prev ? {...prev, content} : prev)
                }}
                onSelect={(e) => {
                  const el = e.currentTarget
                  const line = el.value.slice(0, el.selectionStart).split('\n').length
                  void SetIDEContext(editor.path, line)
                }}
              />
            </section>
          )}

          {showTerm && (
            <section className="nc-terminal">
              <div className="nc-hsplit" onMouseDown={(e) => beginResize('terminal', e)} />
              <div className="nc-term-head">
                <span>Terminal</span>
                <div className="nc-term-run">
                  <input value={termCmd} onChange={(e) => setTermCmd(e.target.value)} placeholder="oneshot: date" onKeyDown={(e) => e.key === 'Enter' && void runOneShot()} />
                  <button type="button" onClick={runOneShot}>Run</button>
                </div>
              </div>
              <div className="nc-xterm" ref={termRef} />
            </section>
          )}
        </main>

        {showSettings && (
          <aside className="nc-settings">
            <div className="nc-vsplit leading" onMouseDown={(e) => beginResize('settings', e)} />
            <div className="nc-settings-topbar">
            <div className="nc-settings-head">
              <div className="nc-section-label">Settings</div>
              <div className="nc-settings-head-actions">
                <button type="button" title={saveSettingsTooltip} onClick={saveSettings}>
                  {pendingSettings.length > 0 ? `Save settings (${pendingSettings.length})` : 'Save settings'}
                </button>
                <button type="button" onClick={() => setSettingsVisible(false)}>Close</button>
              </div>
              {pendingSettings.length > 0 ? (
                <p className="nc-help" title={saveSettingsTooltip}>
                  Не сохранено: {pendingSettings.join(', ')}
                </p>
              ) : null}
            </div>
            <nav className="nc-settings-nav" aria-label="Разделы настроек">
              {([
                ['provider', 'Провайдер'],
                ['models', 'Модели и ключи'],
                ['agent', 'Агент и MCP'],
                ['network', 'Сеть'],
                ['interface', 'Интерфейс'],
                ['updates', 'Обновления'],
                ['system', 'Система'],
                ['news', 'Новости'],
              ] as const).map(([cat, label]) => (
                <button
                  key={cat}
                  type="button"
                  data-active={settingsCat === cat ? 'true' : undefined}
                  onClick={() => scrollToSettingsCat(cat)}
                >
                  {label}
                </button>
              ))}
            </nav>
            </div>
            <div className="nc-settings-body">
            <div className="nc-section-label">Provider</div>
            <label>
              <span>Active</span>
              <select
                value={activeProvider}
                onChange={(e) => void applyProvider(parseProvider(e.target.value))}
              >
                <option value="deepseek">DeepSeek</option>
                <option value="zai">Z.ai (GLM)</option>
                <option value="openrouter">OpenRouter</option>
                <option value="qwen">Qwen (DashScope)</option>
                <option value="kimi">Kimi (Moonshot)</option>
                <option value="yandex">Yandex AI Studio</option>
                {localEndpoints.map((ep) => (
                  <option key={ep.id} value={`local:${ep.id}`}>
                    Custom: {ep.name}
                  </option>
                ))}
              </select>
            </label>
            <label title="Один переход, когда основной провайдер упёрся в длинный лимит (429) или перегружен">
              <span>Резерв</span>
              <select
                value={fallbackProvider}
                onChange={(e) => {
                  const next = e.target.value
                  setFallbackProvider(next)
                  void SaveFallbackProvider(next).catch(() => undefined)
                }}
              >
                <option value="">— нет —</option>
                {fallbackChoices.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.label}
                  </option>
                ))}
              </select>
            </label>
            {fallbackProvider ? (
              <>
                <label title="Пусто — модель резервного провайдера по умолчанию">
                  Резерв: модель
                  <input
                    value={fallbackModel}
                    placeholder="по умолчанию"
                    onChange={(e) => setFallbackModel(e.target.value)}
                    onBlur={() => void SaveFallbackModel(fallbackModel).catch(() => undefined)}
                  />
                </label>
                <SettingsHelp>
                  Резерв включается один раз за запрос: длинный лимит или перегрузка основного провайдера.
                </SettingsHelp>
              </>
            ) : null}
            <SettingsHelp>Ключи хранятся отдельно; ниже — настройки только активного провайдера.</SettingsHelp>
            <label
              className="nc-top-check"
              title={
                isLocalProvider(activeProvider)
                  ? 'Custom: быстрая маленькая coder (tools) ↔ крупнее на сложных задачах; без tools (часто deepseek-coder-v2) не берём'
                  : activeProvider === 'zai'
                  ? 'Z.ai: free flash → glm-5.3 на сложных задачах'
                  : activeProvider === 'openrouter'
                    ? 'OpenRouter: flash:floor → coder:floor'
                    : activeProvider === 'qwen'
                    ? 'Qwen: qwen-plus → qwen-max на сложных задачах'
                    : activeProvider === 'kimi'
                    ? 'Kimi: highspeed → k3.1-pro на сложных задачах'
                    : activeProvider === 'yandex'
                    ? 'Yandex: yandexgpt → qwen3-235b на сложных задачах'
                  : 'DeepSeek: flash / pro / vision'
              }
            >
              <input
                type="checkbox"
                checked={autoModels}
                onChange={(e) => {
                  const on = e.target.checked
                  setAutoModels(on)
                  void SaveAutoModels(on)
                }}
              />
              Auto-models (
              {isLocalProvider(activeProvider)
                ? '7b ↔ larger'
                : activeProvider === 'zai'
                ? 'free → 5.3'
                : activeProvider === 'openrouter'
                  ? 'flash → coder'
                  : activeProvider === 'qwen'
                  ? 'plus → max'
                  : activeProvider === 'kimi'
                  ? 'fast → pro'
                  : activeProvider === 'yandex'
                  ? 'gpt → qwen3'
                  : 'flash / pro / vision'}
              )
            </label>
            <label
              className="nc-top-check"
              title="Играть звук, когда агент закончил работу и ответ выведен в чат"
            >
              <input
                type="checkbox"
                checked={endSound}
                onChange={(e) => {
                  const on = e.target.checked
                  setEndSound(on)
                  void SaveEndSound(on)
                }}
              />
              Звук в конце работы
            </label>
            <label
              className="nc-top-check"
              title="Спрашивать перед write_file, run_terminal, git_push, ssh_exec. Выключено — спрашиваем только про изменения вне текущего проекта (другие папки, ~/.cursor, C:\Windows и т. п.): их всегда подтверждают, читать вне проекта можно молча"
            >
              <input
                type="checkbox"
                checked={toolConfirm}
                onChange={(e) => {
                  const on = e.target.checked
                  setToolConfirm(on)
                  void SaveToolConfirm(on)
                }}
              />
              Confirm dangerous tools
            </label>
            <label
              className="nc-top-check"
              title="Plan: агент только исследует и предлагает план, без правок и shell"
            >
              <input
                type="checkbox"
                checked={planMode}
                onChange={(e) => {
                  const on = e.target.checked
                  setPlanMode(on)
                  void SavePlanMode(on)
                }}
              />
              Plan mode (без правок)
            </label>
            <label
              className="nc-top-check"
              title="Родитель может звать tool task: шумный поиск уходит во вложенный прогон, в чат возвращается краткая сводка (экономия контекста)"
            >
              <input
                type="checkbox"
                checked={subagentsEnabled}
                onChange={(e) => {
                  const on = e.target.checked
                  setSubagentsEnabled(on)
                  void SaveSubagentsEnabled(on)
                }}
              />
              Subagents (tool task)
            </label>

            {activeProvider === 'deepseek' ? (
              <>
                <div className="nc-section-label">DeepSeek</div>
                <label>
                  <span>Model</span>
                  <select
                    value={deepseekModel}
                    onChange={(e) => {
                      const next = e.target.value
                      setDeepseekModel(next)
                      if (autoModels) {
                        setAutoModels(false)
                        void SaveAutoModels(false)
                      }
                      void SaveDeepSeekModel(next)
                    }}
                  >
                    {modelOptions(deepseekModels, deepseekModel).map((m) => (
                      <option key={m} value={m}>{deepseekModelLabels[m] || m}</option>
                    ))}
                  </select>
                </label>
                <button type="button" className="nc-ghost" disabled={!!modelsBusy.deepseek} onClick={() => void refreshDeepSeekModels({applyPreferred: true, notify: true})}>
                  {modelsBusy.deepseek ? 'Обновление…' : 'Refresh models'}
                </button>
                <button type="button" className="nc-ghost" onClick={() => void refreshDeepSeekBalance()}>Refresh balance</button>
                {modelsNotes.deepseek ? <p className="nc-help">{modelsNotes.deepseek}</p> : null}
                {dsBalance ? (
                  <p className="nc-help">
                    {dsBalance.ok
                      ? (dsBalance.balances.length > 0
                        ? `Баланс DeepSeek: ${dsBalance.balances.map((w) => `${fmtBal(w.available, w.currency)} (бонус ${fmtBal(w.granted, w.currency)} + пополнение ${fmtBal(w.toppedUp, w.currency)})`).join(' · ')}${dsBalance.detail.includes('insufficient') ? ' · недостаточно средств' : ''}`
                        : `Баланс DeepSeek: доступно ${fmtBal(dsBalance.availableUsd, dsBalance.currency)} (бонус ${fmtBal(dsBalance.grantedUsd, dsBalance.currency)} + пополнение ${fmtBal(dsBalance.toppedUpUsd, dsBalance.currency)})${dsBalance.detail.includes('insufficient') ? ' · недостаточно средств' : ''}`)
                      : dsBalance.detail || 'Баланс недоступен через API'}
                    {' '}
                    <span title="platform.deepseek.com/usage">GET /user/balance</span>
                  </p>
                ) : null}
                <label>
                  <span>API key</span>
                  <input
                    type="password"
                    value={deepseekKey}
                    onChange={(e) => setDeepseekKey(e.target.value)}
                    placeholder={deepseekKeySet ? '•••• set' : 'sk-...'}
                  />
                </label>
                {deepseekKeySet ? (
                  <button type="button" className="nc-ghost" onClick={() => void clearProviderKey('deepseek')}>Clear key</button>
                ) : null}
                <SettingsHelp title="Про ключ DeepSeek">
                  Ключ хранится в {secretsBackend || 'системном хранилище'}, не в settings.json.
                  Сменить: вставьте новый и Save settings.
                </SettingsHelp>
              </>
            ) : activeProvider === 'openrouter' ? (
              <>
                <div className="nc-section-label">OpenRouter</div>
                <label>
                  <span>Категория</span>
                  <select value={orCategoryFilter} onChange={(e) => setOrCategoryFilter(e.target.value)}>
                    <option value="all">Все категории</option>
                    {openrouterGroups.map((g) => (
                      <option key={g.category} value={g.category}>
                        {g.label} ({g.models.length})
                      </option>
                    ))}
                  </select>
                </label>
                <label>
                  <span>Model</span>
                  <select
                    value={openrouterModel}
                    onChange={(e) => {
                      const next = e.target.value
                      setOpenrouterModel(next)
                      if (autoModels) {
                        setAutoModels(false)
                        void SaveAutoModels(false)
                      }
                      void SaveOpenRouterModel(next)
                    }}
                  >
                    {openrouterGroups.length > 0
                      ? (() => {
                          const groups = openrouterGroups
                            .filter((g) => orCategoryFilter === 'all' || g.category === orCategoryFilter)
                            .map((g) => ({...g, models: g.models.filter((m) => openrouterModels.includes(m))}))
                            .filter((g) => g.models.length > 0)
                          const selectedListed = groups.some((g) => g.models.includes(openrouterModel))
                          return (
                            <>
                              {!selectedListed && openrouterModel ? (
                                <optgroup label="Выбрано сейчас">
                                  <option value={openrouterModel}>{openrouterModel}</option>
                                </optgroup>
                              ) : null}
                              {groups.map((g) => (
                                <optgroup key={g.category} label={g.label}>
                                  {g.models.map((m) => (
                                    <option key={m} value={m}>{m}</option>
                                  ))}
                                </optgroup>
                              ))}
                            </>
                          )
                        })()
                      : modelOptions(openrouterModels, openrouterModel).map((m) => (
                          <option key={m} value={m}>{m}</option>
                        ))}
                  </select>
                </label>
                {(() => {
                  const warn = modelFitWarning(
                    openrouterModel,
                    openrouterCategories[openrouterModel] || 'coding',
                    openrouterTools[openrouterModel] ?? true,
                    '',
                  )
                  return warn ? <p className="nc-help">{warn}</p> : null
                })()}
                <SettingsHelp title="Про модели OpenRouter">
                  Prepaid: ключ на <code>openrouter.ai/keys</code>, баланс на{' '}
                  <code>openrouter.ai/credits</code> (мин. ~$5). Суффикс <code>:floor</code> — самый
                  дешёвый провайдер. Список сгруппирован по категориям; для агента нужны модели с
                  tool calling (обычно «Кодинг»). Стоимость — из <code>usage.cost</code>, когда есть.
                </SettingsHelp>
                <label>
                  <span>Custom model id</span>
                  <input
                    type="text"
                    value={openrouterModel}
                    onChange={(e) => setOpenrouterModel(e.target.value)}
                    onBlur={(e) => {
                      const next = e.target.value.trim()
                      if (next) void SaveOpenRouterModel(next)
                    }}
                    placeholder="qwen/qwen3-coder-flash:floor"
                  />
                </label>
                <button type="button" className="nc-ghost" disabled={!!modelsBusy.openrouter} onClick={() => void refreshOpenRouterModels({notify: true})}>
                  {modelsBusy.openrouter ? 'Обновление…' : 'Refresh models'}
                </button>
                <button type="button" className="nc-ghost" onClick={() => void refreshOpenRouterBalance()}>Refresh balance</button>
                {modelsNotes.openrouter ? <p className="nc-help">{modelsNotes.openrouter}</p> : null}
                {orBalance ? (
                  <p className="nc-help">
                    {orBalance.ok
                      ? `Кредиты: ${fmtUsd(orBalance.availableUsd)} (${orBalance.detail})`
                      : orBalance.detail || 'Баланс недоступен через API'}
                  </p>
                ) : null}
                <label>
                  <span>API key</span>
                  <input
                    type="password"
                    value={openrouterKey}
                    onChange={(e) => setOpenrouterKey(e.target.value)}
                    placeholder={openrouterKeySet ? '•••• set' : 'sk-or-v1-...'}
                  />
                </label>
                {openrouterKeySet ? (
                  <button type="button" className="nc-ghost" onClick={() => void clearProviderKey('openrouter')}>Clear key</button>
                ) : null}
                <SettingsHelp title="Про ключ OpenRouter">
                  Ключ хранится в {secretsBackend || 'системном хранилище'}.
                </SettingsHelp>
              </>
            ) : activeProvider === 'qwen' ? (
              <>
                <div className="nc-section-label">Qwen (DashScope)</div>
                <label>
                  <span>Endpoint</span>
                  <select
                    value={qwenEndpoint}
                    onChange={(e) => {
                      const v = e.target.value
                      const next = v === 'cn' || v === 'token-plan' ? v : 'intl'
                      setQwenEndpoint(next)
                      void SaveQwenEndpoint(next)
                    }}
                    title="intl/cn: DashScope pay-as-you-go · Token Plan: token-plan.maas.qwencloudapi.com"
                  >
                    <option value="intl">International (dashscope-intl)</option>
                    <option value="cn">China (dashscope)</option>
                    <option value="token-plan">Token Plan (QwenCloud)</option>
                  </select>
                </label>
                <SettingsHelp title="Про endpoint Qwen">
                  Alibaba Cloud Model Studio / QwenCloud, OpenAI-совместимый <code>/compatible-mode/v1</code>.
                  Pay-as-you-go (<code>intl</code>/<code>cn</code>): ключ <code>sk-…</code> / <code>sk-ws-…</code>.
                  Token Plan: ключ <code>sk-sp-…</code> — только с этим endpoint.
                </SettingsHelp>
                <label>
                  <span>Model</span>
                  <select
                    value={qwenModels.includes(qwenModel) ? qwenModel : qwenModel}
                    onChange={(e) => void applyModel(e.target.value)}
                  >
                    {modelOptions(qwenModels, qwenModel).map((m) => (
                      <option key={m} value={m}>{m}</option>
                    ))}
                  </select>
                </label>
                <label>
                  <span>Custom model id</span>
                  <input
                    type="text"
                    value={qwenModel}
                    onChange={(e) => setQwenModel(e.target.value)}
                    onBlur={(e) => {
                      const next = e.target.value.trim()
                      if (next) void SaveQwenModel(next)
                    }}
                    placeholder="qwen-plus"
                  />
                </label>
                <button type="button" className="nc-ghost" disabled={!!modelsBusy.qwen} onClick={() => void refreshQwenModels({notify: true})}>
                  {modelsBusy.qwen ? 'Обновление…' : 'Refresh models'}
                </button>
                {modelsNotes.qwen ? <p className="nc-help">{modelsNotes.qwen}</p> : null}
                <SettingsHelp title="Про модели Qwen">
                  Для агента нужны модели с tool calling (<code>qwen-max</code>, <code>qwen-plus</code>,{' '}
                  <code>qwen-turbo</code>, <code>qwen3-coder-*</code>). Баланса через API нет — консоль
                  Model Studio. Стоимость по нашему тарифу (usage.cost DashScope не отдаёт).
                </SettingsHelp>
                <label>
                  <span>API key</span>
                  <input
                    type="password"
                    value={qwenKey}
                    onChange={(e) => setQwenKey(e.target.value)}
                    placeholder={qwenKeySet ? '•••• set' : (qwenEndpoint === 'token-plan' ? 'sk-sp-...' : 'sk-...')}
                  />
                </label>
                {qwenKeySet ? (
                  <button type="button" className="nc-ghost" onClick={() => void clearProviderKey('qwen')}>Clear key</button>
                ) : null}
                <SettingsHelp title="Про ключ Qwen">
                  Ключ хранится в {secretsBackend || 'системном хранилище'}.
                </SettingsHelp>
              </>
            ) : activeProvider === 'kimi' ? (
              <>
                <div className="nc-section-label">Kimi (Moonshot)</div>
                <label>
                  <span>Model</span>
                  <select
                    value={kimiModels.includes(kimiModel) ? kimiModel : kimiModel}
                    onChange={(e) => void applyModel(e.target.value)}
                  >
                    {modelOptions(kimiModels, kimiModel).map((m) => (
                      <option key={m} value={m}>{kimiModelLabels[m] || m}</option>
                    ))}
                  </select>
                </label>
                <label>
                  <span>Custom model id</span>
                  <input
                    type="text"
                    value={kimiModel}
                    onChange={(e) => setKimiModel(e.target.value)}
                    onBlur={(e) => {
                      const next = e.target.value.trim()
                      if (next) void SaveKimiModel(next)
                    }}
                    placeholder="kimi-k3.1-pro"
                  />
                </label>
                <button type="button" className="nc-ghost" disabled={!!modelsBusy.kimi} onClick={() => void refreshKimiModels({applyPreferred: true, notify: true})}>
                  {modelsBusy.kimi ? 'Обновление…' : 'Refresh models'}
                </button>
                <button type="button" className="nc-ghost" onClick={() => void refreshKimiBalance()}>Refresh balance</button>
                {modelsNotes.kimi ? <p className="nc-help">{modelsNotes.kimi}</p> : null}
                {kimiBalance ? (
                  <p className="nc-help">
                    {kimiBalance.ok
                      ? `Баланс Kimi: доступно ${fmtBal(kimiBalance.availableUsd)} (ваучер ${fmtBal(kimiBalance.voucherUsd)} + cash ${fmtBal(kimiBalance.cashUsd)})${kimiBalance.detail.includes('insufficient') ? ' · недостаточно средств' : ''}`
                      : kimiBalance.detail || 'Баланс недоступен через API'}
                    {' '}
                    <span title="platform.kimi.ai">GET /users/me/balance</span>
                  </p>
                ) : null}
                <SettingsHelp title="Про модели Kimi">
                  Global API <code>https://api.moonshot.ai/v1</code>, ключ в{' '}
                  <a href="https://platform.kimi.ai" target="_blank" rel="noreferrer">platform.kimi.ai</a>.
                  По умолчанию <code>kimi-k3.1-pro</code> (1M контекст, vision, thinking). Highspeed —
                  быстрее и дороже. Серия K2 для новых аккаунтов с 31.10.2026 недоступна.
                </SettingsHelp>
                <label>
                  <span>API key</span>
                  <input
                    type="password"
                    value={kimiKey}
                    onChange={(e) => setKimiKey(e.target.value)}
                    placeholder={kimiKeySet ? '•••• set' : 'sk-...'}
                  />
                </label>
                {kimiKeySet ? (
                  <button type="button" className="nc-ghost" onClick={() => void clearProviderKey('kimi')}>Clear key</button>
                ) : null}
                <SettingsHelp title="Про ключ Kimi">
                  Ключ хранится в {secretsBackend || 'системном хранилище'}.
                </SettingsHelp>
              </>
            ) : activeProvider === 'yandex' ? (
              <>
                <div className="nc-section-label">Yandex AI Studio</div>
                <label>
                  <span>Folder ID</span>
                  <input
                    type="text"
                    value={yandexFolderId}
                    onChange={(e) => setYandexFolderId(e.target.value)}
                    onBlur={(e) => {
                      const next = e.target.value.trim()
                      setYandexFolderId(next)
                      void SaveYandexFolderID(next)
                    }}
                    placeholder="b1g…"
                  />
                </label>
                <SettingsHelp title="Про Yandex AI Studio">
                  API <code>https://ai.api.cloud.yandex.net/v1</code>. Нужны API-ключ сервисного аккаунта
                  (scope <code>yc.ai.languageModels.execute</code>) и ID каталога. Модель уходит как{' '}
                  <code>gpt://&lt;folder&gt;/&lt;model&gt;/latest</code>.
                </SettingsHelp>
                <label>
                  <span>Model</span>
                  <select
                    value={yandexModels.includes(yandexModel) ? yandexModel : yandexModel}
                    onChange={(e) => void applyModel(e.target.value)}
                  >
                    {modelOptions(yandexModels, yandexModel).map((m) => (
                      <option key={m} value={m}>{m}</option>
                    ))}
                  </select>
                </label>
                <label>
                  <span>Custom model id</span>
                  <input
                    type="text"
                    value={yandexModel}
                    onChange={(e) => setYandexModel(e.target.value)}
                    onBlur={(e) => {
                      const next = e.target.value.trim()
                      if (next) void SaveYandexModel(next)
                    }}
                    placeholder="yandexgpt"
                  />
                </label>
                <button type="button" className="nc-ghost" disabled={!!modelsBusy.yandex} onClick={() => void refreshYandexModels({notify: true})}>
                  {modelsBusy.yandex ? 'Обновление…' : 'Refresh models'}
                </button>
                {modelsNotes.yandex ? <p className="nc-help">{modelsNotes.yandex}</p> : null}
                <SettingsHelp title="Про модели Yandex">
                  Для агента удобны <code>yandexgpt</code> и <code>qwen3-235b-a22b-fp8</code> (tools).
                  Баланса через API нет — биллинг Yandex Cloud. Стоимость приблизительно в USD.
                </SettingsHelp>
                <label>
                  <span>API key</span>
                  <input
                    type="password"
                    value={yandexKey}
                    onChange={(e) => setYandexKey(e.target.value)}
                    placeholder={yandexKeySet ? '•••• set' : 'AQVN…'}
                  />
                </label>
                {yandexKeySet ? (
                  <button type="button" className="nc-ghost" onClick={() => void clearProviderKey('yandex')}>Clear key</button>
                ) : null}
                <SettingsHelp title="Про ключ Yandex">
                  Ключ хранится в {secretsBackend || 'системном хранилище'}.
                </SettingsHelp>
              </>
            ) : isLocalProvider(activeProvider) ? (
              <>
                <div className="nc-section-label">Custom servers</div>
                <SettingsHelp>
                  Свои серверы (Custom): Ollama / LM Studio / vLLM. Список — в <code>settings.json</code>
                  (<code>localEndpoints</code>). По умолчанию полный агент (как облако). Галочка
                  <b> Custom lite</b> — короткий system + меньше tools (быстрее, но модель чаще гадает).
                  Auto-models: модели с capability <code>tools</code>. Если ответы одинаковые —
                  <b>новый чат</b> (старые «Вероятно…» в истории заражают следующие ответы).
                  Подробно, простыми словами — <code>docs/local-models-ru.md</code>.
                </SettingsHelp>
                <label
                  className="nc-top-check"
                  style={{marginBottom: 8}}
                  title="Custom lite: короткий промпт и ~12 tools (быстрее, но слабее на tool-calling). Выкл = полный агент как у облака — лучше для qwen-coder 7B/14B."
                >
                  <input
                    type="checkbox"
                    checked={localLite}
                    onChange={(e) => {
                      const on = e.target.checked
                      setLocalLite(on)
                      void SaveLocalLite(on)
                    }}
                  />
                  Custom lite <span className="nc-help" style={{display: 'inline'}}>(та же галочка, что в топбаре)</span>
                </label>
                <label
                  className="nc-top-check"
                  style={{marginBottom: 8}}
                  title="Проектные правила (.cursor/rules, AGENTS.md) занимают десятки КБ. На маленьком окне контекста (Ollama по умолчанию 4096) они вытесняют саму задачу — включите, если модель «не видит» файлы или отвечает пусто."
                >
                  <input
                    type="checkbox"
                    checked={localSkipRules}
                    onChange={(e) => {
                      const on = e.target.checked
                      setLocalSkipRules(on)
                      void SaveLocalSkipRules(on)
                    }}
                  />
                  Не подключать проектные правила <span className="nc-help" style={{display: 'inline'}}>(экономит контекст)</span>
                </label>
                <div style={{display: 'flex', gap: 6, flexWrap: 'wrap', marginBottom: 8}}>
                  <button
                    type="button"
                    className="nc-ghost"
                    onClick={() => {
                      void (async () => {
                        try {
                          const row = await UpsertLocalEndpoint('', 'New local', LOCAL_BASE_DEFAULT, '', '', '', 0)
                          const ep: LocalEndpointRow = {
                            id: String(row.id),
                            name: String(row.name || 'New local'),
                            baseUrl: String(row.baseUrl || LOCAL_BASE_DEFAULT),
                            model: String(row.model || ''),
                            numCtx: Math.max(0, Number(row.numCtx || 0) || 0),
                            keySet: Boolean(row.keySet),
                          }
                          setLocalEndpoints((prev) => [...prev.filter((x) => x.id !== ep.id), ep])
                          await applyProvider(`local:${ep.id}`)
                          setLocalEpName(ep.name)
                          setLocalBaseUrl(ep.baseUrl)
                          setLocalModel(ep.model)
                          setLocalKeySet(false)
                        } catch (e) {
                          console.error(e)
                        }
                      })()
                    }}
                  >
                    + Add server
                  </button>
                  <button
                    type="button"
                    className="nc-ghost"
                    onClick={() => {
                      const id = activeProvider.startsWith('local:') ? activeProvider.slice(6) : 'default'
                      void (async () => {
                        try {
                          const row = await DuplicateLocalEndpoint(id)
                          const ep: LocalEndpointRow = {
                            id: String(row.id),
                            name: String(row.name || 'copy'),
                            baseUrl: String(row.baseUrl || LOCAL_BASE_DEFAULT),
                            model: String(row.model || ''),
                            numCtx: Math.max(0, Number(row.numCtx || 0) || 0),
                            keySet: false,
                          }
                          setLocalEndpoints((prev) => [...prev, ep])
                          await applyProvider(`local:${ep.id}`)
                          setLocalEpName(ep.name)
                          setLocalBaseUrl(ep.baseUrl)
                          setLocalModel(ep.model)
                          setLocalKeySet(false)
                        } catch (e) {
                          console.error(e)
                        }
                      })()
                    }}
                  >
                    Duplicate
                  </button>
                  <button
                    type="button"
                    className="nc-ghost"
                    disabled={localEndpoints.length <= 1}
                    onClick={() => {
                      const id = activeProvider.startsWith('local:') ? activeProvider.slice(6) : 'default'
                      if (!window.confirm(`Удалить свой сервер «${localEpName}»?`)) return
                      void (async () => {
                        try {
                          await RemoveLocalEndpoint(id)
                          const next = localEndpoints.filter((x) => x.id !== id)
                          setLocalEndpoints(next)
                          const fallback = next[0]
                          if (fallback) {
                            await applyProvider(`local:${fallback.id}`)
                            setLocalEpName(fallback.name)
                            setLocalBaseUrl(fallback.baseUrl)
                            setLocalModel(fallback.model)
                            setLocalKeySet(fallback.keySet)
                          }
                        } catch (e) {
                          console.error(e)
                        }
                      })()
                    }}
                  >
                    Delete
                  </button>
                </div>
                <label>
                  Display name
                  <input
                    type="text"
                    value={localEpName}
                    onChange={(e) => setLocalEpName(e.target.value)}
                    onBlur={(e) => {
                      const name = e.target.value.trim() || 'Custom'
                      setLocalEpName(name)
                      const id = activeProvider.startsWith('local:') ? activeProvider.slice(6) : 'default'
                      const cur = localEndpoints.find((x) => x.id === id)
                      void UpsertLocalEndpoint(id, name, localBaseUrl, localModel, cur?.protocol ?? '', cur?.reasoningEffort ?? '', cur?.numCtx ?? 0).then((row) => {
                        setLocalEndpoints((prev) => prev.map((x) => x.id === id ? {
                          ...x,
                          name: String(row.name || name),
                          baseUrl: String(row.baseUrl || localBaseUrl),
                          model: String(row.model || localModel),
                          numCtx: Math.max(0, Number(row.numCtx || 0) || 0),
                        } : x))
                      })
                    }}
                  />
                </label>
                <label>
                  Preset
                  <select
                    value={localPresetId(localBaseUrl)}
                    onChange={(e) => {
                      const pid = e.target.value
                      const preset = LOCAL_PRESETS.find((p) => p.id === pid)
                      if (!preset || preset.id === 'custom') return
                      setLocalBaseUrl(preset.url)
                      void SaveLocalBaseURL(preset.url).then(() => refreshLocalModels({applyPreferred: true}))
                    }}
                  >
                    {LOCAL_PRESETS.map((p) => (
                      <option key={p.id} value={p.id}>{p.label}</option>
                    ))}
                  </select>
                </label>
                <label>
                  API format
                  <select
                    value={localEndpoints.find((x) => x.id === (activeProvider.startsWith('local:') ? activeProvider.slice('local:'.length) : 'default'))?.protocol || ''}
                    onChange={(e) => {
                      const id = activeProvider.startsWith('local:') ? activeProvider.slice('local:'.length) : 'default'
                      const cur = localEndpoints.find((x) => x.id === id)
                      const next = e.target.value
                      let nextBase = localBaseUrl
                      if (next === 'anthropic' && (!nextBase.trim() || nextBase === LOCAL_BASE_DEFAULT)) {
                        nextBase = ANTHROPIC_BASE_DEFAULT
                        setLocalBaseUrl(nextBase)
                        void SaveLocalBaseURL(nextBase)
                      }
                      setLocalEndpoints((prev) => prev.map((x) => x.id === id ? {...x, protocol: next, baseUrl: nextBase} : x))
                      void UpsertLocalEndpoint(id, localEpName, nextBase, localModel, next, cur?.reasoningEffort ?? '', cur?.numCtx ?? 0)
                    }}
                  >
                    {LOCAL_PROTOCOLS.map((p) => (
                      <option key={p.id || 'openai'} value={p.id}>{p.label}</option>
                    ))}
                  </select>
                  <span className="nc-help" style={{display: 'inline'}}>
                    OpenAI-совместимый — обычный <code>/v1/chat/completions</code> (Ollama, LM Studio, vLLM
                    и публичные роутеры бесплатных тарифов). Anthropic Messages — <code>/v1/messages</code>
                    (api.anthropic.com, Selora, Atria): запрос переводится адаптером, инструменты и картинки
                    работают так же.
                  </span>
                </label>
                <label>
                  Reasoning effort
                  <select
                    value={localEndpoints.find((x) => x.id === (activeProvider.startsWith('local:') ? activeProvider.slice('local:'.length) : 'default'))?.reasoningEffort || ''}
                    onChange={(e) => {
                      const id = activeProvider.startsWith('local:') ? activeProvider.slice('local:'.length) : 'default'
                      const cur = localEndpoints.find((x) => x.id === id)
                      const next = e.target.value
                      setLocalEndpoints((prev) => prev.map((x) => x.id === id ? {...x, reasoningEffort: next} : x))
                      void UpsertLocalEndpoint(id, localEpName, localBaseUrl, localModel, cur?.protocol ?? '', next, cur?.numCtx ?? 0)
                    }}
                  >
                    {REASONING_EFFORTS.map((p) => (
                      <option key={p.id || 'off'} value={p.id}>{p.label}</option>
                    ))}
                  </select>
                  <span className="nc-help" style={{display: 'inline'}}>
                    Отправлять <code>reasoning_effort</code> в запросе (только формат Chat Completions).
                    По умолчанию не отправляем: Ollama, vLLM и LM Studio отвечают на незнакомое поле 400,
                    а публичные роутеры, наоборот, включают «размышления» только по нему.
                  </span>
                </label>
                <label>
                  Base URL
                  <input
                    type="text"
                    value={localBaseUrl}
                    onChange={(e) => setLocalBaseUrl(e.target.value)}
                    onBlur={(e) => {
                      const next = e.target.value.trim() || LOCAL_BASE_DEFAULT
                      setLocalBaseUrl(next)
                      void SaveLocalBaseURL(next)
                      const id = activeProvider.startsWith('local:') ? activeProvider.slice(6) : 'default'
                      setLocalEndpoints((prev) => prev.map((x) => x.id === id ? {...x, baseUrl: next} : x))
                    }}
                    placeholder={LOCAL_BASE_DEFAULT}
                  />
                </label>
                <label>
                  Model
                  <select
                    value={localModel}
                    onChange={(e) => {
                      void applyModel(e.target.value)
                    }}
                  >
                    {localModels.length === 0 && !localModel ? (
                      <option value="">— Refresh models —</option>
                    ) : null}
                    {modelOptions(localModels, localModel).map((m) => (
                      <option key={m} value={m}>{m}</option>
                    ))}
                  </select>
                </label>
                <label>
                  Custom model id
                  <input
                    type="text"
                    value={localModel}
                    onChange={(e) => setLocalModel(e.target.value)}
                    onBlur={(e) => {
                      const next = e.target.value.trim()
                      void applyModel(next)
                      const id = activeProvider.startsWith('local:') ? activeProvider.slice(6) : 'default'
                      setLocalEndpoints((prev) => prev.map((x) => x.id === id ? {...x, model: next} : x))
                    }}
                    placeholder="qwen2.5-coder:14b"
                  />
                </label>
                <label>
                  Context (num_ctx)
                  <input
                    type="number"
                    min={0}
                    step={1024}
                    value={localEndpoints.find((x) => x.id === (activeProvider.startsWith('local:') ? activeProvider.slice('local:'.length) : 'default'))?.numCtx || ''}
                    placeholder="4096"
                    onChange={(e) => {
                      const id = activeProvider.startsWith('local:') ? activeProvider.slice('local:'.length) : 'default'
                      const next = Math.max(0, Number(e.target.value) || 0)
                      setLocalEndpoints((prev) => prev.map((x) => x.id === id ? {...x, numCtx: next} : x))
                    }}
                    onBlur={(e) => {
                      const id = activeProvider.startsWith('local:') ? activeProvider.slice('local:'.length) : 'default'
                      const next = Math.max(0, Number(e.target.value) || 0)
                      const cur = localEndpoints.find((x) => x.id === id)
                      void UpsertLocalEndpoint(id, localEpName, localBaseUrl, localModel, cur?.protocol ?? '', cur?.reasoningEffort ?? '', next).then((row) => {
                        setLocalEndpoints((prev) => prev.map((x) => x.id === id ? {
                          ...x,
                          numCtx: Math.max(0, Number(row.numCtx || 0) || 0),
                        } : x))
                      })
                    }}
                  />
                  <span className="nc-help" style={{display: 'inline'}}>
                    Окно контекста сервера: по нему считается заполнение (`ctx …/…` в статус-баре) и
                    приходят предупреждения. В запрос значение не уходит: у Ollama окно задаётся
                    переменной OLLAMA_CONTEXT_LENGTH, у Lemonade/LM Studio — на стороне сервера.
                  </span>
                  {localHealth?.kind ? (
                    <span className="nc-help" style={{display: 'block'}}>
                      {localHealth.kind === 'openai'
                        ? 'Сервер: OpenAI-совместимый (Lemonade / LM Studio / vLLM) — окно поднимается на его стороне.'
                        : 'Сервер: Ollama — окно поднимается переменной OLLAMA_CONTEXT_LENGTH.'}
                    </span>
                  ) : null}
                </label>
                <button type="button" className="nc-ghost" disabled={!!modelsBusy.local} onClick={() => void refreshLocalModels({applyPreferred: true, notify: true})}>
                  {modelsBusy.local ? 'Обновление…' : 'Refresh models'}
                </button>
                {modelsNotes.local ? <SettingsHelp>{modelsNotes.local}</SettingsHelp> : null}
                <label>
                  API token (optional)
                  <input
                    type="password"
                    value={localKey}
                    onChange={(e) => setLocalKey(e.target.value)}
                    placeholder={localKeySet ? '•••• set' : 'обычно пусто для localhost'}
                  />
                </label>
                <SettingsHelp>
                  Токен — отдельно на каждый сервер ({secretsBackend || 'системное хранилище'}).
                  {localKeySet ? (
                    <button type="button" className="nc-ghost" onClick={() => void clearProviderKey(activeProvider)}>Clear token</button>
                  ) : null}
                </SettingsHelp>
              </>
            ) : (
              <>
                <div className="nc-section-label">Z.ai</div>
                <label>
                  Endpoint
                  <select
                    value={zaiEndpoint}
                    onChange={(e) => {
                      const next = e.target.value === 'paas' ? 'paas' : 'coding'
                      setZaiEndpoint(next)
                      void SaveZaiEndpoint(next).then(() => refreshZaiModels({applyPreferred: true}))
                    }}
                    title="Coding Plan: api.z.ai/api/coding/paas/v4 · Pay-as-you-go: api.z.ai/api/paas/v4"
                  >
                    <option value="paas">Pay-as-you-go (рекомендуется)</option>
                    <option value="coding">Coding Plan</option>
                  </select>
                </label>
                <SettingsHelp>
                  Обычный баланс: <code>…/paas/v4</code>. DevPack / subscription: <code>…/coding/paas/v4</code>.
                </SettingsHelp>
                <label>
                  Model
                  <select
                    value={zaiModels.includes(zaiModel) ? zaiModel : zaiModel}
                    onChange={(e) => {
                      const next = e.target.value
                      setZaiModel(next)
                      if (autoModels) {
                        setAutoModels(false)
                        void SaveAutoModels(false)
                      }
                      void SaveZaiModel(next)
                    }}
                  >
                    {modelOptions(zaiModels, zaiModel).map((m) => (
                      <option key={m} value={m}>
                        {m.endsWith('-flash') && (m === 'glm-4.7-flash' || m === 'glm-4.5-flash') ? `${m} (free)` : m}
                      </option>
                    ))}
                  </select>
                </label>
                <label>
                  Custom model id
                  <input
                    type="text"
                    value={zaiModel}
                    onChange={(e) => setZaiModel(e.target.value)}
                    onBlur={(e) => {
                      const next = e.target.value.trim()
                      if (next) void SaveZaiModel(next)
                    }}
                    placeholder="glm-4.7-flash"
                  />
                </label>
                <button type="button" className="nc-ghost" disabled={!!modelsBusy.zai} onClick={() => void refreshZaiModels({notify: true})}>
                  {modelsBusy.zai ? 'Обновление…' : 'Refresh models'}
                </button>
                <button type="button" className="nc-ghost" onClick={() => void refreshZaiBalance()}>Refresh balance</button>
                {modelsNotes.zai ? <p className="nc-help">{modelsNotes.zai}</p> : null}
                {zaiBalance ? (
                  <p className="nc-help">
                    {zaiBalance.ok && zaiBalance.source === 'credit_grants'
                      ? `Баланс / grants: ${fmtUsd(zaiBalance.availableUsd)} (${zaiBalance.detail})`
                      : zaiBalance.detail || 'Баланс недоступен через API'}
                  </p>
                ) : null}
                <SettingsHelp title="Про модели Z.ai">
                  Список с <code>GET /models</code> (+ free flash, если каталог их скрыл). Ручной выбор
                  сохраняется; бесплатная подставляется только если сохранённой id нет в списке.
                  Бесплатно на Pay-as-you-go: <code>glm-4.7-flash</code>, <code>glm-4.5-flash</code>
                  (часто нет в каталоге — добавляем сами). <code>glm-5.3*</code> платные. Ошибка 1113 =
                  нет денег на payg; либо free-модель, либо пополни баланс, либо Endpoint → Coding Plan.
                </SettingsHelp>
                <label>
                  <span>API key</span>
                  <input
                    type="password"
                    value={zaiKey}
                    onChange={(e) => setZaiKey(e.target.value)}
                    placeholder={zaiKeySet ? '•••• set' : 'zai-...'}
                  />
                </label>
                {zaiKeySet ? (
                  <button type="button" className="nc-ghost" onClick={() => void clearProviderKey('zai')}>Clear key</button>
                ) : null}
                <SettingsHelp title="Про ключ Z.ai">
                  Ключ хранится в {secretsBackend || 'системном хранилище'}.
                </SettingsHelp>
              </>
            )}
            {appDataDir ? (
              <SettingsHelp title="Каталог данных">
                Данные приложения: <code>{appDataDir}</code>
                <br />
                Чаты: <code>chats</code>, архивы: <code>chat_archive</code>, настройки: <code>settings.json</code> (без API-ключей)
              </SettingsHelp>
            ) : null}
            <button type="button" className="nc-ghost" onClick={testConnect}>Test connect ({providerLabel})</button>
            <button type="button" className="nc-ghost" onClick={() => void clearAllKeys()}>Clear all keys</button>

            <div className="nc-section-label">Agent</div>
            {subagentsEnabled ? (
              <>
                <label>
                  Subagent max steps
                  <input
                    type="number"
                    min={1}
                    max={60}
                    value={subagentsMaxSteps}
                    onChange={(e) => setSubagentsMaxSteps(Number(e.target.value))}
                  />
                </label>
                <label>
                  Subagents per run
                  <input
                    type="number"
                    min={1}
                    max={10}
                    value={subagentsMaxPerRun}
                    onChange={(e) => setSubagentsMaxPerRun(Number(e.target.value))}
                  />
                </label>
                <label
                  className="nc-inline-check"
                  title="По умолчанию подагент только читает. Включайте запись осознанно."
                >
                  <input
                    type="checkbox"
                    checked={subagentsAllowWrite}
                    onChange={(e) => {
                      const on = e.target.checked
                      setSubagentsAllowWrite(on)
                      void SaveSubagentsAllowWrite(on)
                    }}
                  />
                  Subagent may write files
                </label>
                <label title="Сколько task-подагентов гоняем одновременно. 1 — по очереди (безопасно для Local и слабых квот)">
                  Subagents in parallel
                  <input
                    type="number"
                    min={1}
                    max={8}
                    value={subagentsParallel}
                    onChange={(e) => setSubagentsParallel(Number(e.target.value))}
                  />
                </label>
                <SettingsHelp>
                  Вложенный прогон экономит контекст родителя: поиск по репо → краткая сводка.
                  По умолчанию выключено; глубина ровно 1 (без рекурсии).
                </SettingsHelp>
              </>
            ) : null}

            <div className="nc-section-label">MCP</div>
            <SettingsHelp>
              Кнопка пресета сама скачивает пакет (pip/npm/uvx/npx) и пишет сервер в настройки.
              Tools из пресета сразу в allowlist — при желании снимите лишние. Порядок для агента:
              индекс/граф → запрос → read_file (не широкий grep вначале).
            </SettingsHelp>
            <div className="nc-mcp-presets">
              {mcpPresets.map((p) => (
                <button
                  key={String(p.id)}
                  type="button"
                  className="nc-ghost"
                  disabled={Boolean(mcpBusy)}
                  title={String(p.description || '')}
                  onClick={() => {
                    void (async () => {
                      setMcpBusy(String(p.id))
                      setMcpNote(`Скачиваю и настраиваю «${p.label}»…`)
                      try {
                        const raw = await ApplyMCPPreset(String(p.id)) as Record<string, any>
                        const list = asList((raw?.servers ?? raw) as Array<Record<string, any>>)
                        setMcpServers(list)
                        setMcpStatuses(asList(await MCPStatuses()))
                        const inst = raw?.install as Record<string, any> | undefined
                        const hint = String(raw?.usageHint || p.description || '')
                        setMcpNote(
                          `«${p.label}»: ${inst?.message || 'готово'}. ` +
                          (hint ? `Как работать: ${hint}` : 'Отметьте tools при необходимости и пишите в чат.'),
                        )
                      } catch (e) {
                        setMcpNote(String(e))
                        try {
                          setMcpServers(asList(await MCPStatuses().then(async () => {
                            // refresh servers from settings snapshot
                            const s = await GetSettings()
                            return asList((s as any)?.mcpServers)
                          })))
                        } catch { /* ignore */ }
                      } finally {
                        setMcpBusy('')
                      }
                    })()
                  }}
                >
                  {mcpPresetMark(String(p.id)).ok
                    ? <span className="nc-mcp-mark nc-mcp-mark-ok" title="установлен и работает">✓</span>
                    : <span className="nc-mcp-mark" title="не установлен">↓</span>}{' '}
                  {String(p.label || p.id)}
                </button>
              ))}
            </div>
            <div className="nc-mcp-add" style={{display: 'flex', gap: 6, margin: '0.4rem 0'}}>
              <input
                value={mcpNewUrl}                onChange={(e) => setMcpNewUrl(e.target.value)}
                placeholder="https://api.example.com/mcp"
                style={{flex: 1}}
              />
              <button
                type="button"
                disabled={!mcpNewUrl.trim()}
                onClick={() => {
                  const url = mcpNewUrl.trim()
                  let host = ''
                  try { host = new URL(url).host } catch { host = '' }
                  const id = (host || 'remote').toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '') || 'remote'
                  const next = [...mcpServers, {
                    id, label: host || 'URL-сервер', enabled: true, transport: 'http',
                    url, timeoutSec: 120, enabledTools: [],
                  }]
                  setMcpServers(next)
                  setMcpNewUrl('')
                  void SaveMCPServers(next as any)
                    .then(() => MCPStatuses().then((v) => setMcpStatuses(asList(v))).catch(() => undefined))
                    .catch(() => undefined)
                }}
              >
                Добавить URL-сервер
              </button>
            </div>
            <p className="nc-help" style={{marginTop: 0}}>
              URL-сервер — hosted MCP (Streamable HTTP). Только https, кроме localhost; токен
              авторизации пока задаётся вручную в настройках сервера. Интерактивный вход (OAuth) — следующий шаг.
            </p>
            <h4 style={{margin: '0.9rem 0 0.3rem'}}>Git-хостинги (куда выкладывать новый репозиторий)</h4>
            <p className="nc-help" style={{marginTop: 0}}>
              Коммиты и пуши идут обычным git на машине — SSH-ключи и credential helper уже настроены,
              дублировать входы не нужно. Токен нужен только чтобы <em>создать</em> репозиторий по API;
              если у хостинга включено «создавать push-ем» (Gitea), токен не нужен вовсе.
              Имя хостинга агент указывает в команде: «Выложи на Home / на гитхаб / на work».
            </p>
            {gitHosts.map((h, idx) => (
              <div key={String(h.name || idx)} style={{border: '1px solid var(--nc-border, #3333)', borderRadius: 6, padding: '0.4rem 0.5rem', margin: '0.35rem 0'}}>
                <div style={{display: 'flex', gap: 6, alignItems: 'center', flexWrap: 'wrap'}}>
                  <input
                    value={String(h.name || '')}
                    placeholder="Home"
                    style={{width: 110}}
                    onChange={(e) => updateGitHost(idx, { name: e.target.value })}
                  />
                  <select value={String(h.kind || 'gitea')} onChange={(e) => updateGitHost(idx, { kind: e.target.value })}>
                    <option value="gitea">Gitea</option>
                    <option value="github">GitHub</option>
                  </select>
                  <input
                    value={String(h.owner || '')}
                    placeholder="владелец (PapaTramp)"
                    style={{width: 160}}
                    onChange={(e) => updateGitHost(idx, { owner: e.target.value })}
                  />
                  <label className="nc-help" style={{margin: 0, display: 'flex', gap: 4, alignItems: 'center'}}>
                    <input
                      type="checkbox"
                      checked={Boolean(h.pushToCreate)}
                      onChange={(e) => updateGitHost(idx, { pushToCreate: e.target.checked })}
                    />
                    создавать push-ем
                  </label>
                  <label className="nc-help" style={{margin: 0, display: 'flex', gap: 4, alignItems: 'center'}}>
                    <input
                      type="checkbox"
                      checked={Boolean(h.default)}
                      onChange={(e) => setGitHosts((list) => list.map((x, i) => ({ ...x, default: i === idx ? e.target.checked : false })))}
                    />
                    по умолчанию
                  </label>
                  <button type="button" onClick={() => setGitHosts((list) => list.filter((_, i) => i !== idx))}>Удалить</button>
                </div>
                <div style={{display: 'flex', gap: 6, alignItems: 'center', marginTop: 4, flexWrap: 'wrap'}}>
                  <input
                    value={String(h.baseUrl || '')}
                    placeholder="https://git.example.com"
                    style={{flex: 1}}
                    onChange={(e) => updateGitHost(idx, { baseUrl: e.target.value })}
                  />
                  <input
                    value={String(h.sshBase || '')}
                    placeholder="git@git.example.com:2222"
                    style={{flex: 1}}
                    onChange={(e) => updateGitHost(idx, { sshBase: e.target.value })}
                  />
                  <input
                    type="password"
                    placeholder={h.hasToken ? 'токен задан (новый — Enter)' : 'токен (не обязателен)'}
                    style={{width: 200}}
                    onKeyDown={(e) => {
                      if (e.key !== 'Enter') return
                      const token = (e.target as HTMLInputElement).value.trim()
                      const name = String(h.name || '').trim()
                      if (!token || !name) {
                        setGitMsg('сначала задайте имя хостинга и сохраните список')
                        return
                      }
                      void SaveGitTokenFor(name, token)
                        .then(() => {
                          setGitMsg(`${name}: токен сохранён`)
                          return GitHosts().then((v) => setGitHosts(asList(v) as any[])).catch(() => undefined)
                        })
                        .catch((err) => setGitMsg(String(err?.message || err)))
                      ;(e.target as HTMLInputElement).value = ''
                    }}
                  />
                </div>
              </div>
            ))}
            <div style={{display: 'flex', gap: 6, alignItems: 'center', margin: '0.35rem 0'}}>
              <button
                type="button"
                onClick={() => setGitHosts((list) => [...list, { name: '', kind: 'gitea', owner: '', baseUrl: '', sshBase: '', pushToCreate: true, default: list.length === 0 }])}
              >
                Добавить хостинг
              </button>
              <button
                type="button"
                onClick={() => {
                  void SaveGitHosts(gitHosts as any)
                    .then(() => GitHosts().then((v) => { setGitHosts(asList(v) as any[]); setGitMsg('хостинги сохранены') }).catch(() => undefined))
                    .catch((err) => setGitMsg(String(err?.message || err)))
                }}
              >
                Сохранить
              </button>
              {gitMsg ? <span className="nc-help" style={{margin: 0}}>{gitMsg}</span> : null}
            </div>
            {mcpServers.length === 0 ? (
              <SettingsHelp>Серверов пока нет — добавьте пресет выше.</SettingsHelp>
            ) : (
              mcpServers.map((srv, idx) => {
                const st = mcpStatuses.find((x) => x.id === srv.id) || {}
                const tools = asList((st.tools as string[]) || [])
                const enabled = asList((srv.enabledTools as string[]) || [])
                return (
                  <div key={String(srv.id || idx)} className="nc-mcp-card">
                    <label className="nc-inline-check">
                      <input
                        type="checkbox"
                        checked={Boolean(srv.enabled)}
                        onChange={(e) => {
                          const next = mcpServers.map((s, i) => i === idx ? {...s, enabled: e.target.checked} : s)
                          setMcpServers(next)
                          void SaveMCPServers(next as any).then(() => MCPStatuses().then((v) => setMcpStatuses(asList(v))).catch(() => undefined))
                        }}
                      />
                      <b>{String(srv.label || srv.id)}</b>
                      <span className="nc-help" style={{display: 'inline', marginLeft: 6}}>
                        {String(st.state || 'stopped')}
                        {st.error ? ` · ${st.error}` : ''}
                      </span>
                    </label>
                    {String(srv.transport || '') === 'http' && (
                      <div style={{display: 'flex', gap: 6, alignItems: 'center', margin: '0.3rem 0'}}>
                        <button
                          type="button"
                          onClick={() => {
                            const id = String(srv.id)
                            setMcpAuthMsg((m) => ({ ...m, [id]: 'открываю браузер…' }))
                            void StartMCPLogin(id)
                              .then((res) => {
                                setMcpAuthMsg((m) => ({ ...m, [id]: res }))
                                return MCPStatuses().then((v) => setMcpStatuses(asList(v))).catch(() => undefined)
                              })
                              .catch((e) => setMcpAuthMsg((m) => ({ ...m, [id]: String(e?.message || e) })))
                          }}
                        >
                          Войти
                        </button>
                        <button
                          type="button"
                          onClick={() => {
                            const id = String(srv.id)
                            void MCPLogoutOAuth(id)
                              .then(() => setMcpAuthMsg((m) => ({ ...m, [id]: 'вышли из сервера' })))
                              .catch((e) => setMcpAuthMsg((m) => ({ ...m, [id]: String(e?.message || e) })))
                          }}
                        >
                          Выйти
                        </button>
                        {mcpAuthMsg[String(srv.id)] ? (
                          <span className="nc-help" style={{margin: 0}}>{mcpAuthMsg[String(srv.id)]}</span>
                        ) : null}
                      </div>
                    )}
                    {String(srv.transport || '') === 'http' && (
                      <label
                        className="nc-mcp-client"
                        title="Нужен провайдерам без динамической регистрации клиента (DCR): Suno, корпоративные шлюзы"
                      >
                        client_id
                        <input
                          value={String(srv.clientId || '')}
                          placeholder="пусто — регистрируемся сами"
                          onChange={(e) => {
                            const next = mcpServers.map((s, i) =>
                              i === idx ? { ...s, clientId: e.target.value } : s,
                            )
                            setMcpServers(next)
                          }}
                          onBlur={() => void SaveMCPServers(mcpServers as any).catch(() => undefined)}
                        />
                      </label>
                    )}
                    <SettingsHelp>
                      {String(srv.transport || '') === 'http' ? (
                        <code>{String(srv.url || '')}</code>
                      ) : (
                        <code>{String(srv.command || '')} {(srv.args as string[] | undefined)?.join(' ') || ''}</code>
                      )}
                    </SettingsHelp>
                    {tools.length > 0 ? (
                      <div className="nc-mcp-tools">
                        {tools.map((t) => (
                          <label key={t} className="nc-inline-check">
                            <input
                              type="checkbox"
                              checked={enabled.includes(t)}
                              onChange={(e) => {
                                const set = new Set(enabled)
                                if (e.target.checked) set.add(t)
                                else set.delete(t)
                                const nextTools = Array.from(set)
                                const next = mcpServers.map((s, i) => i === idx ? {...s, enabledTools: nextTools} : s)
                                setMcpServers(next)
                                void SaveMCPServers(next as any)
                              }}
                            />
                            {t}
                          </label>
                        ))}
                      </div>
                    ) : (
                      <SettingsHelp>Tools появятся после «Проверить».</SettingsHelp>
                    )}
                    <div className="nc-mcp-actions">
                      <button
                        type="button"
                        className="nc-ghost"
                        disabled={Boolean(mcpBusy)}
                        onClick={() => {
                          void (async () => {
                            setMcpBusy(String(srv.id))
                            setMcpNote('')
                            try {
                              await StartMCPServer(String(srv.id))
                              setMcpStatuses(asList(await MCPStatuses()))
                              setMcpNote(`«${srv.label || srv.id}»: подключён`)
                            } catch (e) {
                              setMcpNote(String(e))
                              setMcpStatuses(asList(await MCPStatuses().catch(() => undefined)))
                            } finally {
                              setMcpBusy('')
                            }
                          })()
                        }}
                      >
                        Проверить
                      </button>
                      <button
                        type="button"
                        className="nc-ghost"
                        disabled={Boolean(mcpBusy)}
                        onClick={() => {
                          void (async () => {
                            await StopMCPServer(String(srv.id))
                            setMcpStatuses(asList(await MCPStatuses()))
                          })()
                        }}
                      >
                        Стоп
                      </button>
                      <button
                        type="button"
                        className="nc-ghost"
                        onClick={() => {
                          const next = mcpServers.filter((_, i) => i !== idx)
                          setMcpServers(next)
                          void SaveMCPServers(next as any).then(() => MCPStatuses().then((v) => setMcpStatuses(asList(v))))
                        }}
                      >
                        Удалить
                      </button>
                    </div>
                  </div>
                )
              })
            )}
            {mcpNote ? <SettingsHelp>{mcpNote}</SettingsHelp> : null}

            <label>
              Max tool steps
              <input
                type="number"
                min={1}
                max={5000}
                disabled={unlimitedSteps}
                value={unlimitedSteps ? '' : maxSteps}
                placeholder="120"
                onChange={(e) => setMaxSteps(Number(e.target.value))}
              />
            </label>
            <label>
              Потолок расходов на прогон, $
              <input
                type="number"
                min={0}
                step={0.01}
                value={maxCostUSD}
                placeholder="0 — без потолка"
                onChange={(e) => setMaxCostUSD(Number(e.target.value))}
              />
            </label>
            <label className="nc-inline-check">
              <input
                type="checkbox"
                checked={unlimitedSteps}
                onChange={(e) => setMaxSteps(e.target.checked ? -1 : 120)}
              />
              Без ограничения шагов (только предупреждение)
            </label>
            <label>
              Предупреждать после
              <input
                type="number"
                min={0}
                max={5000}
                value={warnSteps}
                onChange={(e) => setWarnSteps(Number(e.target.value))}
              />
            </label>
            <label>
              Обрывать зависший шаг через, мин
              <input
                type="number"
                min={1}
                max={240}
                value={stallMinutes}
                disabled={stallOff}
                onChange={(e) => setStallMinutes(Number(e.target.value))}
              />
            </label>
            <label className="nc-check">
              <input type="checkbox" checked={stallOff} onChange={(e) => setStallOff(e.target.checked)} />
              Не обрывать зависший шаг (не рекомендую)
            </label>
            <SettingsHelp>
              Шагов за один запрос: по умолчанию 120. С галочкой «без ограничения» агент не
              останавливается, а после указанного порога пишет, что работа продолжается. 0 в пороге —
              предупреждений нет.
              {' '}
              Отдельно следим за «затыком»: если шаг не подаёт признаков жизни (ни ответа модели, ни
              инструментов) дольше указанного времени, прогон обрывается, а в чат уходит разбор — на каком
              шаге встали, в какой фазе (ждём модель или висит инструмент) и что делать. По умолчанию
              10 минут.
            </SettingsHelp>

            <label>
              Пояснять шаги
              <select
                value={narration}
                onChange={(e) => {
                  const next = e.target.value === 'always' ? 'always' : e.target.value === 'never' ? 'never' : 'auto'
                  setNarration(next)
                  void SaveAgentNarration(next)
                }}
              >
                <option value="auto">Авто — только значимые находки</option>
                <option value="always">Всегда — короткая строка на каждый шаг</option>
                <option value="never">Никогда — только результат</option>
              </select>
            </label>
            <SettingsHelp>
              По умолчанию агент молчит, но пишет коротко, когда шаг даёт значимую находку:
              подтверждён или снят диагноз, найдена причина, сменился подход, обнаружен риск.
              «Всегда» — комментарий к каждому значимому шагу (как при разборе сети/маршрутов).
              «Никогда» — только итог. Просьба «показывай промежуточные результаты» включает
              пояснения в любом режиме.
            </SettingsHelp>

            <label>
              Веб-поиск и страницы
              <select
                value={webTools}
                onChange={(e) => {
                  const next = e.target.value === 'deepseek' ? 'deepseek' : e.target.value === 'duckduckgo' ? 'duckduckgo' : 'auto'
                  setWebTools(next)
                  void SaveWebToolsProvider(next)
                }}
              >
                <option value="duckduckgo">DuckDuckGo + прямой GET (по умолчанию)</option>
                <option value="auto">Авто — DeepSeek при наличии ключа, иначе DuckDuckGo</option>
                <option value="deepseek">DeepSeek Search &amp; Fetch</option>
              </select>
            </label>
            <SettingsHelp>
              По умолчанию — DuckDuckGo и прямой GET: серверный поиск DeepSeek платный, поэтому он
              включается только вашим выбором, а не автоматически. DeepSeek Search &amp; Fetch работает
              тем же ключом, что и чат: ранжирование, операторы <code>site:</code>/<code>lang:</code>/
              <code>after:</code>, краткое резюме для модели и страница сразу в Markdown. Стоимость
              $0.75 за 1000 успешных запросов. Если API вернёт ошибку (кончился баланс, лимит QPS,
              сайт закрыт политикой) — запрос уходит в DuckDuckGo, а в ответе будет пометка.
            </SettingsHelp>

            <div className="nc-section-label">Network</div>
            <label className="nc-check">
              <input
                type="checkbox"
                checked={egressOn}
                onChange={(e) => setEgressOn(e.target.checked)}
              />
              Remote LLM Egress (через VPS)
            </label>
            <label>
              <span>Egress endpoint (VPN host:port)</span>
              <input
                type="text"
                value={egressEndpoint}
                placeholder="10.8.0.1:7788"
                disabled={!egressOn}
                onChange={(e) => setEgressEndpoint(e.target.value)}
              />
            </label>
            <label>
              <span>Egress token {egressHasToken ? '(сохранён)' : ''}</span>
              <input
                type="password"
                value={egressToken}
                placeholder={egressHasToken ? '•••••••• (оставьте пустым, чтобы не менять)' : 'тот же, что в /etc/nc-egress/token'}
                disabled={!egressOn}
                onChange={(e) => setEgressToken(e.target.value)}
                autoComplete="off"
              />
            </label>
            <label>
              <span>Extra allowlist hosts</span>
              <input
                type="text"
                value={egressExtraHosts}
                placeholder="пусто для DeepSeek/OpenRouter; иначе api.my-router.example"
                disabled={!egressOn}
                onChange={(e) => setEgressExtraHosts(e.target.value)}
              />
            </label>
            <SettingsHelp title="Как настроить Egress">
              Токен — общий секрет, который вы сами создаёте на VPS
              (<code>openssl rand -hex 24</code> → <code>/etc/nc-egress/token</code>) и копируете сюда;
              это не API-ключ провайдера. Extra allowlist — только доп. хосты вне встроенного списка
              (нужен такой же <code>-extra</code> на daemon). Подробно: <code>docs/egress.md</code>.
              HTTPS к API идёт с VPS через CONNECT; agent/PowerShell остаются здесь. Статус:{' '}
              {egressActive ? 'активен' : egressOn ? 'включён, но не готов' : 'выключен'}.
            </SettingsHelp>
            <div className="nc-row" style={{gap: 8, flexWrap: 'wrap'}}>
              <button
                type="button"
                className="nc-ghost"
                disabled={!egressOn}
                onClick={() => {
                  void ProbeEgress(egressEndpoint.trim(), egressToken).then((r) => {
                    const raw = r as Record<string, any>
                    if (raw?.ok) {
                      setEgressProbe(`OK · ${raw.latency || '?'} · ${raw.target || ''}`)
                    } else {
                      setEgressProbe(`Ошибка: ${raw?.error || 'неизвестно'}`)
                    }
                  }).catch((e) => setEgressProbe(String(e)))
                }}
              >
                Проверить туннель
              </button>
              {egressHasToken ? (
                <button
                  type="button"
                  className="nc-ghost"
                  disabled={!egressOn}
                  onClick={() => {
                    void SaveEgress(egressOn, egressEndpoint.trim(), '', egressExtraHosts.trim(), true).then(() => {
                      setEgressHasToken(false)
                      setEgressToken('')
                      setEgressProbe('Токен удалён')
                    })
                  }}
                >
                  Сбросить токен
                </button>
              ) : null}
            </div>
            {egressProbe ? <p className="nc-help">{egressProbe}</p> : null}
            <label>
              <span>HTTP protocol (LLM)</span>
              <select
                value={httpProtocol}
                onChange={(e) => {
                  const next = e.target.value === 'http11' ? 'http11' : 'auto'
                  setHttpProtocol(next)
                  void SaveHTTPProtocol(next)
                }}
              >
                <option value="auto">Auto (HTTP/2, если сервер умеет)</option>
                <option value="http11">HTTP/1.1 (HTTP/2 выключен)</option>
              </select>
            </label>
            <SettingsHelp title="Про HTTP protocol">
              «Auto» — HTTP/2, если сервер умеет (по умолчанию); «HTTP/1.1» выключает h2. Второе
              лечит обрывы длинных потоков («Соединение с LLM потеряно … connection reset by peer»),
              когда CDN, роутер с обходом блокировок или DPI рвут мультиплексированное h2: у
              api.deepseek.com (CloudFront) такое бывает в середине рассуждения модели.
            </SettingsHelp>
            <label>
              <span>Reconnect attempts</span>
              <input
                type="number"
                min={0}
                max={10}
                value={retryCount}
                placeholder="3"
                onChange={(e) => setRetryCount(Number(e.target.value))}
              />
            </label>
            <label>
              <span>Reconnect budget, sec</span>
              <input
                type="number"
                min={0}
                max={900}
                step={30}
                value={retryBudgetSec}
                placeholder="180"
                onChange={(e) => setRetryBudgetSec(Number(e.target.value))}
              />
            </label>
            <SettingsHelp title="Про reconnect">
              Attempts — сколько раз переподключаемся к провайдеру после обрыва внутри одного шага
              (0 = 3 по умолчанию, максимум 10). Budget — суммарный лимит ожидания серии повторов
              (0 = 180 сек): сеть, которая рвёт каждую попытку, не растянет прогон на десятки минут.
            </SettingsHelp>
            <label>
              <span>HTTP/2 keepalive (PING), sec</span>
              <input
                type="number"
                min={-1}
                max={120}
                value={http2PingSec}
                placeholder="20"
                onChange={(e) => setHttp2PingSec(Number(e.target.value))}
              />
            </label>
            <SettingsHelp title="Про HTTP/2 keepalive">
              PING через столько секунд полной тишины (ни одного кадра от сервера); если ответа нет
              10 сек — соединение обрывается. Так путь клиент↔edge не засыпает в NAT/DPI. 20 сек по
              умолчанию, -1 — выключить. Если поток рвёт сам origin — поможет короткий шаг (Flash)
              или смена маршрута, а не только ping.
            </SettingsHelp>
            <p className="nc-help">
              Диагностика: обрывов соединения с LLM за этот запуск — <strong>{netDrops}</strong>
              {netLastDropAt ? ` (последний в ${netLastDropAt})` : ''}
              {netLastDrop ? <><br /><span className="nc-net-last">{netLastDrop}</span></> : null}
            </p>
            <button
              type="button"
              className="nc-ghost"
              onClick={() => void ResetNetworkStats().then(() => {
                setNetDrops(0)
                setNetLastDrop('')
                setNetLastDropAt('')
              })}
            >
              Reset counter
            </button>

            <div className="nc-section-label">Interface</div>
            <label>
              <span>Theme</span>
              <select
                value={theme}
                onChange={(e) => void applyTheme(e.target.value === 'light' ? 'light' : 'dark')}
              >
                <option value="dark">Dark</option>
                <option value="light">Light</option>
              </select>
            </label>
            <label>
              <span>UI font</span>
              <select
                value={uiFont}
                onChange={(e) => void applyUiFont(e.target.value)}
              >
                <option value="default">Segoe UI (default)</option>
                <option value="verdana">Verdana</option>
                <option value="tahoma">Tahoma</option>
                <option value="arial">Arial</option>
                <option value="system">System UI</option>
              </select>
            </label>
            <label>
              <span>Mono font</span>
              <select
                value={monoFont}
                onChange={(e) => void applyMonoFont(e.target.value)}
              >
                <option value="default">Consolas / Menlo (default)</option>
                <option value="lucida">Lucida Console</option>
                <option value="consolas">Consolas</option>
                <option value="courier">Courier New</option>
                <option value="cascadia">Cascadia Mono</option>
              </select>
            </label>
            <SettingsHelp title="Про шрифты">
              UI — интерфейс и ответы в чате; Mono — код, терминал и tool-блоки.
            </SettingsHelp>
            <label>
              <span>Плотность интерфейса</span>
              <select value={density} onChange={(e) => applyDensity(e.target.value)}>
                <option value="auto">Авто — по ширине окна</option>
                <option value="compact">Компактно — 13–14 дюймов</option>
                <option value="normal">Обычно</option>
                <option value="comfortable">Просторно — большой монитор</option>
              </select>
            </label>
            <SettingsHelp title="Про плотность">
              Авто: чем уже окно, тем плотнее шапка, вкладки и отступы (13–14 дюймов ≈ 0.9×, 16 ≈ 0.96×,
              монитор шире 1800 px — 1×). Ручной режим фиксирует масштаб и перекрывает авто; выбор живёт на
              этой машине.
            </SettingsHelp>
            <label className="nc-check">
              <input
                type="checkbox"
                checked={showTerm}
                onChange={(e) => void toggleTerminal(e.target.checked)}
              />
              Показывать терминал (Ctrl-Shift-T)
            </label>
            <SettingsHelp title="Про терминал">
              По умолчанию скрыт — как в Cursor: задачи делает агент через tools.
            </SettingsHelp>
            <div className="nc-section-label">Обновления</div>
            <p className="nc-help">
              Установлена версия <code>v{info.version}</code>
              {localBuildHash ? <> · сборка <code>{localBuildHash}</code></> : null}. При старте приложение само
              проверяет релизы и предлагает обновление только если там версия <em>новее</em>, либо
              тот же номер, но другой sha256 бинарника. Если у вас сборка новее — баннер не показывается.
            </p>
            <label>
              <span>Источник обновлений</span>
              <select
                value={updateMirrorOn ? 'mirror' : 'github'}
                onChange={(e) => {
                  const mirror = e.target.value === 'mirror'
                  setUpdateMirrorOn(mirror)
                  void SaveUpdateMirror(mirror, updateMirrorUrl, updateMirrorToken)
                }}
              >
                <option value="github">GitHub (по умолчанию)</option>
                <option value="mirror">Своё зеркало</option>
              </select>
            </label>
            {updateMirrorOn ? (
              <>
                <label>
                  <span>Адрес зеркала</span>
                  <input
                    value={updateMirrorUrl}
                    spellCheck={false}
                    placeholder="http://192.168.x.x:3000/PapaTramp/nc.ai"
                    title="Корень репозитория на зеркале (Gitea/GitHub-совместимый релизный API)"
                    onChange={(e) => setUpdateMirrorUrl(e.target.value)}
                    onBlur={() => void SaveUpdateMirror(true, updateMirrorUrl, updateMirrorToken)}
                  />
                </label>
                <label>
                  <span>Токен зеркала (необязательно)</span>
                  <input
                    type="password"
                    value={updateMirrorToken}
                    spellCheck={false}
                    placeholder={updateMirrorHasToken ? 'токен сохранён — введите новый, чтобы заменить' : 'нужен только для приватного зеркала'}
                    onChange={(e) => setUpdateMirrorToken(e.target.value)}
                    onBlur={() => void SaveUpdateMirror(true, updateMirrorUrl, updateMirrorToken)}
                  />
                </label>
              </>
            ) : null}
            <SettingsHelp title="Про зеркало обновлений">
              «Своё зеркало» — личный источник релизов (например, домашний Gitea): проверка и скачивание
              сначала с него, если недоступен — с GitHub. Адрес и токен только на этой машине (токен — в
              системном хранилище). Если зеркало молчит, обновление уедет на GitHub (медленнее); источник
              последней проверки виден ниже и в баннере.
            </SettingsHelp>
            <button type="button" className="nc-ghost" disabled={updateChecking} onClick={() => void checkUpdatesNow()}>
              {updateChecking ? 'Проверяю…' : 'Проверить обновления'}
            </button>
            {updateStatus ? (
              <p className={updateStatusOk ? 'nc-update-status nc-update-status-ok' : 'nc-update-status'}>
                {updateStatus}
              </p>
            ) : null}
            {updateCheckSource ? (
              <SettingsHelp>
                Последняя проверка: {updateCheckSource === 'mirror' ? 'своё зеркало' : 'GitHub'}
                {updateMirrorError
                  ? ` · зеркало не ответило — ${updateMirrorError}`
                  : ''}
              </SettingsHelp>
            ) : null}
            {updateError ? <SettingsHelp>{updateError}</SettingsHelp> : null}
            <div className="nc-section-label">Shell</div>
            <SettingsHelp>
              Интерактивный терминал через системный PTY (Windows ConPTY / macOS pty). Пустое поле — авто:
              PowerShell&nbsp;7 или&nbsp;5 на Windows, <code>$SHELL</code> на macOS/Linux.
            </SettingsHelp>
            <label>
              Путь к shell
              <input
                value={shellPath}
                placeholder={shellDetected || 'auto'}
                onChange={(e) => setShellPath(e.target.value)}
                spellCheck={false}
              />
            </label>
            {shellDetected ? (
              <SettingsHelp>Обнаружен: <code>{shellDetected}</code></SettingsHelp>
            ) : null}
            <div className="nc-shell-actions">
              <button
                type="button"
                className="nc-ghost"
                disabled={shellSaving}
                onClick={() => {
                  void DetectDefaultShell()
                    .then((p) => {
                      const path = String(p || '')
                      setShellDetected(path)
                      setShellPath('')
                    })
                    .catch(() => undefined)
                }}
              >
                Авто (обнаружить)
              </button>
              <button
                type="button"
                disabled={shellSaving}
                onClick={() => {
                  setShellSaving(true)
                  void SaveShell(shellPath.trim())
                    .then(async () => {
                      const d = await DetectDefaultShell().catch(() => '')
                      setShellDetected(String(d || shellDetected))
                      if (showTerm) {
                        await StartTerminal().catch(() => undefined)
                        const t = xtermRef.current
                        if (t) {
                          try { fitRef.current?.fit() } catch { /* ignore */ }
                          TerminalResize(t.cols, t.rows).catch(() => undefined)
                        }
                      }
                    })
                    .catch((e) => {
                      if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
                    })
                    .finally(() => setShellSaving(false))
                }}
              >
                {shellSaving ? 'Сохранение…' : 'Сохранить shell'}
              </button>
            </div>

            <div className="nc-section-label">Git &amp; SSH</div>
            <SettingsHelp>
              Как в Cursor: логины не хранятся в приложении. Push/pull идут через системный{' '}
              <code>git</code> (credential helper / Git Credential Manager). SSH — ключи из{' '}
              <code>~/.ssh</code> или ssh-agent. Настройте доступ один раз в системе — агент подхватит его сам.
            </SettingsHelp>

            <div className="nc-section-label">Cursor Rules</div>
            <SettingsHelp>
              Правила читаются в нативном формате Cursor (<code>.mdc</code>/<code>.md</code> + frontmatter)
              из <code>~/.cursor/rules</code> и <code>&lt;project&gt;/.cursor/rules</code> (и legacy{' '}
              <code>.cursorrules</code> / <code>AGENTS.md</code>). Тело с{' '}
              <code>alwaysApply: true</code> (и без description/globs) попадает в системный промпт целиком;
              остальные — каталогом «name — description», пока пути в запросе не совпадут с globs.
              Двойной клик по имени — просмотр и правка файла.
            </SettingsHelp>
            <ul className="nc-rules-list">
              {asList(rulesInfo.global).map((r) => (
                <li
                  key={`g:${r.path}`}
                  className="nc-rules-item"
                  title={`${r.path}\n(двойной клик — открыть)`}
                  onDoubleClick={() => void openRuleEditor(r)}
                >
                  <span className="nc-rules-source global">global</span>
                  <span className="nc-rules-path">{r.name}</span>
                  {r.alwaysApply && <span className="nc-rules-always">always</span>}
                </li>
              ))}
              {asList(rulesInfo.project).map((r) => (
                <li
                  key={`p:${r.path}`}
                  className="nc-rules-item"
                  title={`${r.path}\n(двойной клик — открыть)`}
                  onDoubleClick={() => void openRuleEditor(r)}
                >
                  <span className="nc-rules-source project">project</span>
                  <span className="nc-rules-path">{r.name}</span>
                  {r.alwaysApply && <span className="nc-rules-always">always</span>}
                </li>
              ))}
              {asList(rulesInfo.global).length + asList(rulesInfo.project).length === 0 && (
                <li className="nc-empty">Правила не найдены.</li>
              )}
            </ul>
            <button type="button" className="nc-ghost" onClick={() => void refreshRules(true)}>Reload rules</button>

            <div className="nc-section-label">Новости провайдеров</div>
            <SettingsHelp>
              Что нового у DeepSeek, Z.AI, OpenRouter и Qwen: модели, цены, изменения API.
              Обновляется не чаще раза в сутки.
            </SettingsHelp>
            <div className="nc-news-head">
              <button
                type="button"
                className="nc-ghost"
                disabled={newsBusy}
                onClick={() => void loadProviderNews(true)}
              >
                {newsBusy ? 'Обновляю…' : 'Обновить'}
              </button>
              <label
                className="nc-top-check"
                title="После «Обновить» записи без анализа разбираются текущим ИИ: под каждой появится «что значит и как использовать». Каждый анализ — один запрос к провайдеру, до 6 за обновление; у записи без готового анализа кнопка «… ИИ» запрашивает его вручную."
              >
                <input
                  type="checkbox"
                  checked={newsAI}
                  onChange={(e) => {
                    const on = e.target.checked
                    setNewsAI(on)
                    void SaveNewsAI(on)
                  }}
                />
                <span>Анализ новостей ИИ</span>
              </label>
              {newsAI && !!news && news.items.length > 0 && (
                <span className="nc-news-updated">
                  {news.items.some((n) => n.analysis)
                    ? `ИИ-анализ: ${news.items.filter((n) => n.analysis).length} из ${news.items.length}`
                    : newsBusy
                      ? 'ИИ анализирует…'
                      : 'ИИ-анализ: 0 — проверьте, что провайдер настроен и есть ключ'}
                </span>
              )}
              {(news?.newCount ?? 0) > 0 && <span className="nc-news-badge">{news?.newCount} новых</span>}
              {news?.analysisNotice && (
                <span className="nc-news-analysis" title="Результат ИИ-анализа дайджеста">
                  {news.analysisNotice}
                </span>
              )}
              {news && news.updatedAt && (
                <span className="nc-news-updated">
                  от {fmtDateTime(news.updatedAt)}
                </span>
              )}
            </div>
            {newsError && <p className="nc-news-error">{newsError}</p>}
            {news && news.items.length > 0 ? (
              <ul className="nc-news-list">
                {news.items.slice(0, 12).map((n) => (
                  <li key={n.id} className="nc-news-item">
                    <div
                      className="nc-news-row"
                      role="link"
                      tabIndex={0}
                      title={n.title}
                      onClick={() => {
                        // Ссылка всегда должна открывать страницу; если её нет —
                        // ничего не делаем, чтобы не улететь на пустую вкладку.
                        if (n.url) BrowserOpenURL(n.url)
                      }}
                      onKeyDown={(e) => {
                        if ((e.key === 'Enter' || e.key === ' ') && n.url) {
                          e.preventDefault()
                          BrowserOpenURL(n.url)
                        }
                      }}
                    >
                      <span className={`nc-news-provider p-${n.provider.replace(/[^a-z]/gi, '').toLowerCase()}`}>
                        {n.provider}
                      </span>
                      <span className="nc-news-title">{n.title}</span>
                      {n.date && <span className="nc-news-date">{fmtDate(n.date)}</span>}
                      {(n.analysis || newsAI) ? (
                        <button
                          type="button"
                          className={`nc-news-analysis-toggle${n.new && !n.seen ? ' is-new' : ''}`}
                          title={
                            newsPending.has(n.id)
                              ? 'ИИ готовит анализ…'
                              : n.analysis
                                ? n.new && !n.seen
                                  ? 'Новая запись — анализ ИИ ещё не открывали'
                                  : 'Показать/скрыть анализ ИИ'
                                : 'Анализа ещё нет (не сложился при обновлении) — нажмите, чтобы получить'
                          }
                          aria-expanded={newsAnalysisOpen.has(n.id)}
                          disabled={newsPending.has(n.id)}
                          onClick={(e) => {
                            e.stopPropagation()
                            if (!n.analysis) {
                              void requestNewsAnalysis(n.id)
                              return
                            }
                            toggleNewsAnalysis(n.id)
                          }}
                        >
                          {newsPending.has(n.id)
                            ? '⋯ ИИ'
                            : n.analysis
                              ? newsAnalysisOpen.has(n.id)
                                ? '▴ ИИ'
                                : '… ИИ'
                              : '… ИИ'}
                        </button>
                      ) : null}
                    </div>
                    {n.analysis && newsAnalysisOpen.has(n.id) ? (
                      <div className="nc-news-analysis">
                        <Markdown content={n.analysis} />
                      </div>
                    ) : null}
                  </li>
                ))}
              </ul>
            ) : (
              <SettingsHelp>Пока пусто — нажмите «Обновить».</SettingsHelp>
            )}
            {news && (news.errors?.length ?? 0) > 0 && (
              <SettingsHelp>
                Не ответили: {(news.errors ?? []).map((e) => `${e.provider} (${e.message})`).join(', ')}
              </SettingsHelp>
            )}

            </div>
          </aside>
        )}
      </div>

      {welcome?.show && (
        <div className="nc-modal-backdrop" role="presentation">
          <div className="nc-modal nc-welcome" role="dialog" aria-labelledby="nc-welcome-title">
            <p className="nc-welcome-eyebrow">{welcome.eyebrow}</p>
            <h1 id="nc-welcome-title" className="nc-welcome-title">{welcome.name}</h1>
            <p className="nc-welcome-ver">{welcome.versionLabel} {welcome.version}</p>
            <p className="nc-section-label">{welcome.whatsNew}</p>
            <ol className="nc-welcome-list">
              {welcome.highlights.map((h, i) => (
                <li key={`${i}-${h.slice(0, 24)}`}>{h}</li>
              ))}
            </ol>
            <button
              type="button"
              className="nc-welcome-go"
              onClick={() => {
                setWelcome(null)
                void AckWelcome()
              }}
            >
              {welcome.continueLabel}
            </button>
          </div>
        </div>
      )}

      {showPrices && (
        <div className="nc-modal-backdrop" role="presentation" onClick={() => setShowPrices(false)}>
          <div
            className="nc-modal nc-prices"
            role="dialog"
            aria-labelledby="nc-prices-title"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="nc-prices-head">
              <h2 id="nc-prices-title">Model prices</h2>
            </div>
            <p className="nc-help">
              USD за 1M токенов · от слабых к сильным. DeepSeek Flash с 10.09.2026: peak miss $0.30 / out $1.20
              (off-peak ≈ ½); пик по пекинскому расписанию, в note — локальные часы. OpenRouter mid-market; факт
              может быть из <code>usage.cost</code>.
            </p>
            {pricesLoading && <p className="nc-muted">Загрузка…</p>}
            {!pricesLoading && (
              <div className="nc-prices-table-wrap">
                <table className="nc-prices-table">
                  <thead>
                    <tr>
                      <th>Provider</th>
                      <th>Model</th>
                      <th>Input</th>
                      <th>Output</th>
                      <th>Note</th>
                    </tr>
                  </thead>
                  <tbody>
                    {modelPrices.map((r) => (
                      <tr key={`${r.provider}-${r.model}`}>
                        <td>{r.provider}</td>
                        <td><code>{r.model}</code></td>
                        <td>{fmtPrice1M(r.inputUsd, r.free)}</td>
                        <td>{fmtPrice1M(r.outputUsd, r.free)}</td>
                        <td className="nc-muted">{r.note || (r.free ? 'free' : '')}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
            <div className="nc-prices-foot">
              <button type="button" className="nc-prices-close" onClick={() => setShowPrices(false)}>
                Закрыть
              </button>
            </div>
          </div>
        </div>
      )}

      {showAbout && (
        <div className="nc-modal-backdrop" role="presentation" onClick={() => setShowAbout(false)}>
          <div
            className="nc-modal nc-about"
            role="dialog"
            aria-labelledby="nc-about-title"
            onClick={(e) => e.stopPropagation()}
          >
            <h2 id="nc-about-title">{info.name}</h2>
            <p className="nc-help">Version {info.version} · stage {info.stage}</p>
            <p className="nc-muted">
              Desktop coding agent with multi-provider routing, local models, rules and a
              multi-root workspace for working across several repositories as one.
            </p>
            <div className="nc-prices-foot">
              <button type="button" className="nc-prices-close" onClick={() => setShowAbout(false)}>
                Закрыть
              </button>
            </div>
          </div>
        </div>
      )}

      {ruleEdit && (
        <div
          className="nc-modal-backdrop"
          role="presentation"
          onMouseDown={(e) => {
            if (e.target === e.currentTarget && !ruleEdit.saving) setRuleEdit(null)
          }}
        >
          <div
            className="nc-modal nc-rule-edit"
            role="dialog"
            aria-labelledby="nc-rule-edit-title"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="nc-rule-edit-head">
              <div>
                <h2 id="nc-rule-edit-title">{ruleEdit.name}</h2>
                <p className="nc-help nc-rule-edit-path" title={ruleEdit.path}>
                  {ruleEdit.source} · {ruleEdit.path}
                </p>
              </div>
              <button type="button" className="nc-ghost" disabled={ruleEdit.saving} onClick={() => setRuleEdit(null)}>
                Close
              </button>
            </div>
            <textarea
              className="nc-rule-edit-body"
              value={ruleEdit.text}
              spellCheck={false}
              onChange={(e) => setRuleEdit((prev) => prev ? {...prev, text: e.target.value} : prev)}
            />
            {ruleEdit.error ? <p className="nc-rule-edit-err">{ruleEdit.error}</p> : null}
            <div className="nc-rule-edit-actions">
              <button type="button" className="nc-ghost" disabled={ruleEdit.saving} onClick={() => setRuleEdit(null)}>
                Отмена
              </button>
              <button type="button" disabled={ruleEdit.saving} onClick={() => void saveRuleEditor()}>
                {ruleEdit.saving ? 'Сохранение…' : 'Сохранить'}
              </button>
            </div>
          </div>
        </div>
      )}

      {todoCtx && (
        <div
          className="nc-ctx-menu"
          style={{left: todoCtx.x, top: todoCtx.y}}
          role="menu"
          onMouseDown={(e) => e.stopPropagation()}
          onClick={(e) => e.stopPropagation()}
        >
          {todoCtx.id ? (
            <button
              type="button"
              role="menuitem"
              title={todoCtxItem?.content || ''}
              onMouseDown={(e) => e.stopPropagation()}
              onClick={() => {
                const id = todoCtx.id as string
                setTodoCtx(null)
                void removeTodoItem(id)
              }}
            >
              Убрать пункт{todoCtxItem ? ` «${todoCtxItem.content.slice(0, 40)}${todoCtxItem.content.length > 40 ? '…' : ''}»` : ''}
            </button>
          ) : null}
          <button
            type="button"
            role="menuitem"
            onMouseDown={(e) => e.stopPropagation()}
            onClick={() => {
              setTodoCtx(null)
              void clearTodos(true)
            }}
          >
            Убрать выполненные
          </button>
          <button
            type="button"
            role="menuitem"
            onMouseDown={(e) => e.stopPropagation()}
            onClick={() => {
              setTodoCtx(null)
              hideTodosFromChat()
            }}
          >
            Скрыть блок в чате
          </button>
          <button
            type="button"
            role="menuitem"
            onMouseDown={(e) => e.stopPropagation()}
            onClick={() => {
              setTodoCtx(null)
              hideTodosFromChat()
              void clearTodos(false)
            }}
          >
            Убрать ToDo целиком (план агента тоже)
          </button>
        </div>
      )}

      {projectCtx && (
        <div
          className="nc-ctx-menu"
          style={{left: projectCtx.x, top: projectCtx.y}}
          role="menu"
          onMouseDown={(e) => e.stopPropagation()}
          onClick={(e) => e.stopPropagation()}
        >
          {projectCtx.workspace ? (
            <button
              type="button"
              role="menuitem"
              onMouseDown={(e) => e.stopPropagation()}
              onClick={() => {
                const wp = asList(projects).find((x) => x.path === projectCtx.path)
                if (wp) editWorkspace(wp)
              }}
            >
              Папки workspace…
            </button>
          ) : null}
          <button
            type="button"
            role="menuitem"
            onMouseDown={(e) => e.stopPropagation()}
            onClick={() => void requestCloseProject(projectCtx.path, projectCtx.name)}
          >
            {projectCtx.workspace ? 'Закрыть workspace' : 'Закрыть папку проекта'}
          </button>
        </div>
      )}

      {quoteCtx && (
        <div
          className="nc-ctx-menu"
          style={{left: quoteCtx.x, top: quoteCtx.y}}
          role="menu"
          onMouseDown={(e) => e.stopPropagation()}
          onClick={(e) => e.stopPropagation()}
        >
          <button
            type="button"
            role="menuitem"
            onMouseDown={(e) => e.stopPropagation()}
            onClick={doQuote}
          >
            Цитировать
          </button>
        </div>
      )}

      {pendingCloseChatId && (
        <div className="nc-modal-backdrop" role="presentation" onClick={() => setPendingCloseChatId(null)}>
          <div
            className="nc-modal nc-confirm"
            role="dialog"
            aria-labelledby="nc-close-chat-title"
            onClick={(e) => e.stopPropagation()}
          >
            <p className="nc-confirm-app">{info.name || 'NotCursor.ai'}</p>
            <h2 id="nc-close-chat-title">Хотите закрыть текущий чат?</h2>
            <p className="nc-help">Чат будет удалён с диска без архива.</p>
            <div className="nc-close-project-actions">
              <button type="button" className="nc-danger" onClick={() => void confirmCloseChat()}>
                Закрыть
              </button>
              <button type="button" className="nc-ghost" onClick={() => setPendingCloseChatId(null)}>
                Отмена
              </button>
            </div>
          </div>
        </div>
      )}

      {newProject && (
        <div className="nc-modal-backdrop" role="presentation" onClick={closeNewProject}>
          <div
            className="nc-modal nc-new-project"
            role="dialog"
            aria-labelledby="nc-new-project-title"
            onClick={(e) => e.stopPropagation()}
          >
            <p className="nc-confirm-app">{info.name || 'NotCursor.ai'}</p>
            <h2 id="nc-new-project-title">Новый проект</h2>
            <p className="nc-help">
              Создадим папку проекта и сразу откроем её — дальше пишем в чат, как в обычном проекте.
            </p>
            <div className="nc-new-project-field">
              <span>Имя проекта (оно же имя папки)</span>
              <input
                autoFocus
                value={newProject.name}
                placeholder="my-new-project"
                spellCheck={false}
                onChange={(e) => {
                  const value = e.target.value
                  setNewProject((prev) => (prev ? {...prev, name: value} : prev))
                }}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') void createNewProject()
                  if (e.key === 'Escape') closeNewProject()
                }}
              />
            </div>
            <div className="nc-new-project-field">
              <span>Где создать</span>
              <div className="nc-new-project-row">
                <input
                  value={newProject.parent}
                  readOnly
                  placeholder="папка не выбрана — нажмите «Обзор…»"
                  title={newProject.parent}
                />
                <button type="button" className="nc-ghost" onClick={() => void pickNewProjectParent()}>
                  Обзор…
                </button>
              </div>
            </div>
            {newProject.parent && newProject.name.trim() ? (
              <p className="nc-new-project-path">
                Создадим: {joinProjectPath(newProject.parent, newProject.name.trim())}
              </p>
            ) : null}
            {newProjectErr ? <p className="nc-rule-edit-err">{newProjectErr}</p> : null}
            <div className="nc-close-project-actions">
              <button type="button" className="nc-ghost" disabled={newProjectBusy} onClick={closeNewProject}>
                Отмена
              </button>
              <button
                type="button"
                disabled={newProjectBusy || !newProject.name.trim() || !newProject.parent}
                onClick={() => void createNewProject()}
              >
                {newProjectBusy ? 'Создание…' : 'Создать'}
              </button>
            </div>
          </div>
        </div>
      )}

      {cloneDlg && (
        <div className="nc-modal-backdrop" role="presentation" onClick={closeCloneDlg}>
          <div
            className="nc-modal nc-new-project"
            role="dialog"
            aria-labelledby="nc-clone-title"
            onClick={(e) => e.stopPropagation()}
          >
            <p className="nc-confirm-app">{info.name || 'NotCursor.ai'}</p>
            <h2 id="nc-clone-title">Клонировать репозиторий</h2>
            <p className="nc-help">
              Для GitHub сначала качаем архив через API (обычно быстрее git-pack), затем SSH и HTTPS.
              «Отмена» сразу обрывает скачивание. Если доступа нет — покажем, чего не хватает.
            </p>
            <div className="nc-new-project-field">
              <span>Ссылка на репозиторий</span>
              <input
                autoFocus
                value={cloneDlg.url}
                placeholder="git@example.com:user/repo.git или https://example.com/user/repo.git"
                spellCheck={false}
                onChange={(e) => {
                  const value = e.target.value
                  setCloneErr('')
                  setCloneDlg((prev) => (prev ? {...prev, url: value} : prev))
                }}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' && !cloneBusy) void runClone()
                  if (e.key === 'Escape') closeCloneDlg()
                }}
              />
            </div>
            <div className="nc-new-project-field">
              <span>Куда клонировать</span>
              <div className="nc-new-project-row">
                <input
                  value={cloneDlg.parent}
                  readOnly
                  placeholder="папка не выбрана — нажмите «Обзор…»"
                  title={cloneDlg.parent}
                />
                <button type="button" className="nc-ghost" disabled={cloneBusy} onClick={() => void pickCloneParent()}>
                  Обзор…
                </button>
              </div>
            </div>
            {cloneTarget ? <p className="nc-new-project-path">Появится папка: {cloneTarget}</p> : null}
            {cloneBusy ? (
              <div className="nc-clone-progress" role="status" aria-live="polite">
                <div className={cloneProgress && cloneProgress.percent >= 0 ? 'nc-clone-bar' : 'nc-clone-bar nc-clone-bar-wait'}>
                  <span
                    style={
                      cloneProgress && cloneProgress.percent >= 0
                        ? {width: `${Math.min(100, Math.max(2, cloneProgress.percent))}%`}
                        : undefined
                    }
                  />
                </div>
                <p className="nc-clone-stage">
                  {cloneStageLabel(cloneProgress)}
                  {cloneProgress && cloneProgress.percent >= 0 ? ` · ${cloneProgress.percent}%` : ''}
                </p>
              </div>
            ) : null}
            {cloneErr ? <p className="nc-rule-edit-err" style={{whiteSpace: 'pre-line'}}>{cloneErr}</p> : null}
            <div className="nc-close-project-actions">
              <button type="button" className="nc-ghost" onClick={closeCloneDlg}>
                {cloneBusy ? 'Отменить' : 'Отмена'}
              </button>
              <button
                type="button"
                disabled={cloneBusy || !cloneDlg.url.trim() || !cloneDlg.parent}
                onClick={() => void runClone()}
              >
                {cloneBusy ? 'Клонирую…' : 'Клонировать'}
              </button>
            </div>
          </div>
        </div>
      )}

      {wsDlg && (
        <div className="nc-modal-backdrop" role="presentation" onClick={() => { if (!wsDlg.busy) setWsDlg(null) }}>
          <div
            className="nc-modal nc-new-project nc-ws-dlg"
            role="dialog"
            aria-labelledby="nc-ws-title"
            onClick={(e) => e.stopPropagation()}
          >
            <p className="nc-confirm-app">{info.name || 'NotCursor.ai'}</p>
            <h2 id="nc-ws-title">{wsDlg.key ? 'Папки workspace' : 'Новый workspace'}</h2>
            <p className="nc-help">
              Workspace — это несколько папок с проектами в <b>одном чате</b>, как в Cursor. Агент видит все папки
              сразу: файлы и поиск работают по всем, пути начинаются с имени папки (<code>api/main.go</code>), git и
              терминал выбирают папку по имени. Сами папки не копируются и не меняются.
            </p>
            <div className="nc-new-project-field">
              <span>Название</span>
              <input
                autoFocus
                value={wsDlg.name}
                placeholder={wsDlg.roots.length > 0 ? wsDlg.roots.slice(0, 3).map(folderBaseName).join(' + ') : 'например, Backend + Web'}
                spellCheck={false}
                onChange={(e) => {
                  const value = e.target.value
                  setWsDlg((prev) => (prev ? {...prev, name: value, err: ''} : prev))
                }}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' && !wsDlg.busy) void saveWorkspaceDlg()
                  if (e.key === 'Escape' && !wsDlg.busy) setWsDlg(null)
                }}
              />
            </div>
            <div className="nc-new-project-field">
              <span>Папки ({wsDlg.roots.length})</span>
              {wsDlg.roots.length === 0 ? (
                <p className="nc-help">Пока пусто — нажмите «Добавить папку…» или бросьте папки в окно.</p>
              ) : (
                <ul className="nc-addroot-list">
                  {wsDlg.roots.map((r, i) => (
                    <li key={r}>
                      <span className="nc-ws-folder-name">{folderBaseName(r)}</span>
                      <code title={r}>{r}</code>
                      {i === 0 ? <span className="nc-addroot-anchor" title="Первая папка: git, терминал и память по умолчанию">первая</span> : null}
                      <span className="nc-ws-folder-actions">
                        <button type="button" className="nc-ghost" title="Выше" disabled={i === 0 || wsDlg.busy} onClick={() => wsMoveRoot(r, -1)}>↑</button>
                        <button type="button" className="nc-ghost" title="Убрать из workspace" disabled={wsDlg.busy} onClick={() => wsRemoveRoot(r)}>✕</button>
                      </span>
                    </li>
                  ))}
                </ul>
              )}
              <div className="nc-new-project-row">
                <button type="button" className="nc-ghost" disabled={wsDlg.busy} onClick={() => void wsPickFolder()}>
                  Добавить папку…
                </button>
              </div>
            </div>
            {wsDlg.err ? <p className="nc-rule-edit-err" role="alert">{wsDlg.err}</p> : null}
            <div className="nc-close-project-actions">
              <button type="button" className="nc-ghost" disabled={wsDlg.busy} onClick={() => setWsDlg(null)}>
                Отмена
              </button>
              <button type="button" disabled={wsDlg.busy || wsDlg.roots.length === 0} onClick={() => void saveWorkspaceDlg()}>
                {wsDlg.busy ? 'Сохраняю…' : wsDlg.key ? 'Сохранить' : 'Создать workspace'}
              </button>
            </div>
          </div>
        </div>
      )}

      {rulesDlg && (
        <div className="nc-modal-backdrop" role="presentation" onClick={() => setRulesDlg(null)}>
          <div
            className="nc-modal nc-rules-dlg"
            role="dialog"
            aria-labelledby="nc-rules-title"
            onClick={(e) => e.stopPropagation()}
          >
            <h2 id="nc-rules-title">Правила: что применено, а что нет</h2>
            {(() => {
              const groups: {state: string; title: string; hint: string}[] = [
                {state: 'always', title: 'Применяются всегда', hint: 'тело правила целиком в системном промпте, каждый запрос'},
                {state: 'turn', title: 'Подключены к этому запросу', hint: 'тело добавлено: путь из сообщения или вложения совпал с globs правила'},
                {state: 'catalog', title: 'Только в каталоге', hint: 'в промпте лишь имя и описание; тело подключится, когда в запросе появится путь под globs (или агент запросит правило сам)'},
              ]
              return (
                <>
                  <p className="nc-help">
                    Модели уходят <b>{rulesDlg.filter((r) => r.state === 'always' || r.state === 'turn').length}</b> правил
                    из {rulesDlg.length}: <b>{rulesDlg.filter((r) => r.state === 'always').length}</b> всегда
                    {rulesDlg.some((r) => r.state === 'turn') ? <> и <b>{rulesDlg.filter((r) => r.state === 'turn').length}</b> к этому запросу</> : null}.
                    Остальные лежат в каталоге (имя и описание) — тело правило отдаёт, когда агент сам запрашивает его
                    или когда путь из сообщения подходит под его globs.
                  </p>
                  {groups.map((g) => {
                    const list = rulesDlg.filter((r) => r.state === g.state)
                    if (list.length === 0) return null
                    return (
                      <div key={g.state} className="nc-rules-group">
                        <div className="nc-rules-group-title">
                          {g.title} · {list.length}
                          <span className="nc-help" style={{display: 'inline', marginLeft: 8}}>{g.hint}</span>
                        </div>
                        <ul className="nc-rules-list">
                          {list.map((r) => (
                            <li key={r.path || r.name}>
                              <b>{r.name}</b>
                              <span className="nc-help" style={{display: 'inline'}}> — {r.reason}</span>
                            </li>
                          ))}
                        </ul>
                      </div>
                    )
                  })}
                </>
              )
            })()}
            <div className="nc-close-project-actions">
              <button type="button" className="nc-ghost" onClick={() => setRulesDlg(null)}>
                Закрыть
              </button>
            </div>
          </div>
        </div>
      )}

      {closeProjectDlg && (
        <div className="nc-modal-backdrop" role="presentation" onClick={() => setCloseProjectDlg(null)}>
          <div
            className="nc-modal nc-close-project"
            role="dialog"
            aria-labelledby="nc-close-project-title"
            onClick={(e) => e.stopPropagation()}
          >
            <h2 id="nc-close-project-title">Закрыть проект «{closeProjectDlg.name}»?</h2>
            <p className="nc-help">
              В проекте есть чаты. Удалить их с диска, архивировать или отменить закрытие?
            </p>
            <div className="nc-close-project-actions">
              <button
                type="button"
                className="nc-danger"
                onClick={() => void finishCloseProject(closeProjectDlg.path, 'delete').catch((e) => {
                  if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
                })}
              >
                Удалить чаты
              </button>
              <button
                type="button"
                onClick={() => void finishCloseProject(closeProjectDlg.path, 'archive').catch((e) => {
                  if (activeSessionId) setSessionItems(activeSessionId, (m) => [...m, {kind: 'system', content: String(e)}])
                })}
              >
                Архивировать чаты
              </button>
              <button type="button" className="nc-ghost" onClick={() => setCloseProjectDlg(null)}>
                Отмена
              </button>
            </div>
          </div>
        </div>
      )}
      {showArchives && !archiveView && (
        <div className="nc-modal-backdrop" role="presentation" onClick={() => setShowArchives(false)}>
          <div
            className="nc-modal nc-archives"
            role="dialog"
            aria-labelledby="nc-archives-title"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="nc-archives-head">
              <h2 id="nc-archives-title">Архивы чатов</h2>
              <button type="button" className="nc-prices-close" onClick={() => setShowArchives(false)}>
                ✕
              </button>
            </div>
            <p className="nc-help">
              Прочитайте архивный чат — он откроется в режиме просмотра и не попадёт в активные чаты. Нужный
              фрагмент можно скопировать и вставить в текущий чат.
              {appDataDir ? (
                <>
                  {' '}Файлы: <code>{appDataDir}\chat_archive</code>
                </>
              ) : null}
            </p>
            <div className="nc-archives-search">
              <input
                type="text"
                placeholder="Поиск по названию проекта или чата…"
                value={archiveProjectFilter}
                onChange={(e) => setArchiveProjectFilter(e.target.value)}
                autoFocus
              />
            </div>
            <div className="nc-archives-scroll">
              {(() => {
                const q = archiveProjectFilter.trim().toLowerCase()
                const projects = [...new Set(archives.map((c) => c.projectName))]
                const filtered = archives.filter((c) => {
                  if (!q) return true
                  return c.title.toLowerCase().includes(q) || c.projectName.toLowerCase().includes(q)
                })
                return projects.map((p) => {
                  const chats = filtered.filter((c) => c.projectName === p)
                  if (chats.length === 0) return null
                  return (
                    <div key={p} className="nc-archives-project">
                      <div className="nc-archives-project-name">{p}</div>
                      {chats.map((c) => (
                        <button
                          key={c.id}
                          type="button"
                          className="nc-archives-chat"
                          onClick={() => void openArchivedChat(c)}
                        >
                          <span className="nc-archives-chat-title">{c.title}</span>
                          <span className="nc-archives-chat-meta">
                            {c.archivedAt} · {c.messageCount} сообщ.
                          </span>
                        </button>
                      ))}
                    </div>
                  )
                })
              })()}
              {archives.length === 0 && <div className="nc-archives-empty">Архивов пока нет</div>}
            </div>
            <div className="nc-archives-foot">
              <button type="button" className="nc-ghost" onClick={() => setShowArchives(false)}>
                Закрыть
              </button>
            </div>
          </div>
        </div>
      )}
      {showArchives && archiveView && (
        <div className="nc-modal-backdrop" role="presentation" onClick={() => setShowArchives(false)}>
          <div
            className="nc-modal nc-archives nc-archives-readonly"
            role="dialog"
            aria-labelledby="nc-archive-view-title"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="nc-archives-head">
              <div>
                <h2 id="nc-archive-view-title">{archiveView.title}</h2>
                <p className="nc-help">
                  {archiveView.projectName} · архивирован {archiveView.archivedAt} · {archiveView.messageCount}{' '}
                  сообщ.
                </p>
              </div>
              <button type="button" className="nc-prices-close" onClick={() => setShowArchives(false)}>
                ✕
              </button>
            </div>
            <div className="nc-archives-scroll nc-archives-readonly-scroll">
              {archiveView.items.map((m, i) => {
                if (m.kind === 'user' || m.kind === 'system' || m.kind === 'reasoning') {
                  return (
                    <div key={i} className="nc-arc-msg nc-arc-msg-plain">
                      <div className="nc-arc-role">
                        {m.kind === 'user' ? 'Вы' : m.kind === 'system' ? 'Система' : 'Размышления'}
                      </div>
                      <div className="nc-arc-content">{m.content}</div>
                    </div>
                  )
                }
                if (m.kind === 'assistant') {
                  return (
                    <div key={i} className="nc-arc-msg nc-arc-msg-assistant">
                      <div className="nc-arc-role">Агент</div>
                      <div className="nc-arc-content">
                        <Markdown content={m.content} />
                      </div>
                    </div>
                  )
                }
                if (m.kind === 'tool') {
                  return (
                    <div key={i} className="nc-arc-msg nc-arc-msg-tool">
                      <div className="nc-arc-role">Инструмент: {m.name}</div>
                      <div className="nc-arc-content">{String(m.result ?? m.args ?? '')}</div>
                    </div>
                  )
                }
                if (m.kind === 'subagent') {
                  return (
                    <div key={i} className="nc-arc-msg nc-arc-msg-tool">
                      <div className="nc-arc-role">Подагент: {m.description}</div>
                      <div className="nc-arc-content">{m.summary || ''}</div>
                    </div>
                  )
                }
                if (m.kind === 'file') {
                  return (
                    <div key={i} className="nc-arc-msg nc-arc-msg-file">
                      <div className="nc-arc-role">Файл: {m.path}</div>
                      <div className="nc-arc-content">{m.content}</div>
                    </div>
                  )
                }
                return null
              })}
            </div>
            <div className="nc-archives-foot">
              <button type="button" className="nc-ghost" onClick={() => setArchiveView(null)}>
                ← К списку архивов
              </button>
              <button type="button" className="nc-ghost" onClick={() => setShowArchives(false)}>
                Закрыть
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

