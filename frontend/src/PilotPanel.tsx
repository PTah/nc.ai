// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:37:34
import {useCallback, useEffect, useRef, useState, type MouseEvent as ReactMouseEvent} from 'react'
import {createPortal} from 'react-dom'
import {EventsOn} from '../wailsjs/runtime/runtime'
import {spec} from '../wailsjs/go/models'
import {
  PilotAct,
  PilotEnabled,
  PilotListMonitors,
  PilotListWindows,
  PilotRetarget,
  PilotPause,
  PilotResume,
  PilotAnswerConfirm,
  PilotSetGoal,
  PilotStart,
  PilotStatus,
  PilotStop,
  PilotStreamOK,
  SavePilotEnabled,
} from '../wailsjs/go/main/App'

type PilotWindow = {
  windowId?: string
  monitorId?: string
  title?: string
  exe?: string
  minimized?: boolean
}

type PilotMonitor = {
  id?: string
  primary?: boolean
  rect?: {x?: number; y?: number; w?: number; h?: number}
}

function monitorLabel(m: PilotMonitor): string {
  const x = m.rect?.x ?? 0
  const side = x < 0 ? 'слева' : m.primary ? 'основной' : 'справа'
  return `${side} · ${m.rect?.w || '?'}×${m.rect?.h || '?'}`
}

type PilotStatus = {
  state?: string
  goal?: string
  mode?: string
  intent?: string
  lastError?: string
  pauseReason?: string
  target?: {title?: string}
  frame?: {seq?: number; modelW?: number; modelH?: number; black?: boolean}
  planStep?: number
  planTotal?: number
  planText?: string
}

type PilotEvent = {
  type?: string
  text?: string
  preview?: string
  status?: PilotStatus
}

export function PilotPanel() {
  const [open, setOpen] = useState(false)
  const [enabled, setEnabled] = useState(false)
  const [windows, setWindows] = useState<PilotWindow[]>([])
  const [monitors, setMonitors] = useState<PilotMonitor[]>([])
  const [surface, setSurface] = useState<'desktop' | 'window' | 'monitor'>('desktop')
  const [windowId, setWindowId] = useState('')
  const [monitorId, setMonitorId] = useState('')
  const [mode, setMode] = useState<'ui' | 'realtime'>('ui')
  const [goal, setGoal] = useState('')
  const [status, setStatus] = useState<PilotStatus>({state: 'idle'})
  const [note, setNote] = useState('')
  const [preview, setPreview] = useState('')
  const [typed, setTyped] = useState('')
  const [busy, setBusy] = useState(false)
  const [streamOK, setStreamOK] = useState(false)
  const previewClickTimer = useRef<number | null>(null)
  const btnRef = useRef<HTMLButtonElement>(null)
  const [panelPos, setPanelPos] = useState({top: 0, right: 12})

  const placePanel = useCallback(() => {
    const btn = btnRef.current
    if (!btn) return
    const r = btn.getBoundingClientRect()
    setPanelPos({
      top: Math.round(r.bottom + 6),
      right: Math.max(8, Math.round(window.innerWidth - r.right)),
    })
  }, [])

  const refresh = useCallback(async () => {
    try {
      const on = await PilotEnabled()
      setEnabled(!!on)
      const st = await PilotStatus()
      setStatus((st || {state: 'idle'}) as PilotStatus)
      if (on) {
        const list = await PilotListWindows()
        setWindows(Array.isArray(list) ? (list as PilotWindow[]) : [])
        const mons = await PilotListMonitors()
        setMonitors(Array.isArray(mons) ? (mons as PilotMonitor[]) : [])
        try {
          setStreamOK(!!(await PilotStreamOK()))
        } catch {
          setStreamOK(false)
        }
      }
    } catch (e) {
      setNote(String(e))
    }
  }, [])

  useEffect(() => {
    if (!open) return
    placePanel()
    window.addEventListener('resize', placePanel)
    return () => window.removeEventListener('resize', placePanel)
  }, [open, placePanel])

  useEffect(() => {
    void refresh()
    const off = EventsOn('pilot:event', (raw: unknown) => {
      const ev = (raw || {}) as PilotEvent
      if (ev.status) setStatus(ev.status)
      if (ev.preview) setPreview(ev.preview)
      if (ev.text) setNote(ev.text)
      if (ev.type === 'stopped') setPreview('')
    })
    return () => {
      off()
    }
  }, [refresh])

  async function toggleEnabled(on: boolean) {
    setBusy(true)
    try {
      await SavePilotEnabled(on)
      setEnabled(on)
      if (!on) setStatus({state: 'idle'})
      await refresh()
    } catch (e) {
      setNote(String(e))
    } finally {
      setBusy(false)
    }
  }

  async function start() {
    setBusy(true)
    setNote('')
    try {
      const policy = !goal.trim()
        ? 'manual'
        : mode === 'realtime'
          ? streamOK
            ? 'stream'
            : 'controller'
          : 'vlm'
      const st = await PilotStart(
        spec.StartRequest.createFrom({
          mode,
          goal,
          policy,
          target:
            surface === 'window'
              ? {kind: 'window', windowId}
              : surface === 'monitor'
                ? {kind: 'monitor', monitorId}
                : {kind: 'desktop'},
        }),
      )
      setStatus((st || {}) as PilotStatus)
    } catch (e) {
      setNote(String(e))
    } finally {
      setBusy(false)
    }
  }

  function previewPoint(e: ReactMouseEvent<HTMLImageElement>) {
    const img = e.currentTarget
    const rect = img.getBoundingClientRect()
    const mw = status.frame?.modelW || img.naturalWidth || 1
    const mh = status.frame?.modelH || img.naturalHeight || 1
    return {
      x: Math.round(((e.clientX - rect.left) / rect.width) * mw),
      y: Math.round(((e.clientY - rect.top) / rect.height) * mh),
    }
  }

  async function previewAct(e: ReactMouseEvent<HTMLImageElement>, kind: 'click' | 'dblclick' | 'rclick') {
    if ((status.state || 'idle') !== 'running') return
    const {x, y} = previewPoint(e)
    try {
      await PilotAct({kind, x, y})
    } catch (err) {
      setNote(String(err))
    }
  }

  function previewClick(e: ReactMouseEvent<HTMLImageElement>) {
    if ((status.state || 'idle') !== 'running') return
    if (e.detail > 1) return
    if (previewClickTimer.current != null) window.clearTimeout(previewClickTimer.current)
    const point = previewPoint(e)
    previewClickTimer.current = window.setTimeout(() => {
      previewClickTimer.current = null
      void PilotAct({kind: 'click', ...point}).catch((err) => setNote(String(err)))
    }, 280)
  }

  function previewDoubleClick(e: ReactMouseEvent<HTMLImageElement>) {
    if (previewClickTimer.current != null) {
      window.clearTimeout(previewClickTimer.current)
      previewClickTimer.current = null
    }
    void previewAct(e, 'dblclick')
  }

  function listenVoice() {
    const w = window as unknown as {
      webkitSpeechRecognition?: new () => {
        lang: string
        onresult: ((ev: {results: ArrayLike<ArrayLike<{transcript: string}>>}) => void) | null
        onerror: (() => void) | null
        start: () => void
      }
      SpeechRecognition?: new () => {
        lang: string
        onresult: ((ev: {results: ArrayLike<ArrayLike<{transcript: string}>>}) => void) | null
        onerror: (() => void) | null
        start: () => void
      }
    }
    const Ctor = w.SpeechRecognition || w.webkitSpeechRecognition
    if (!Ctor) {
      setNote('Распознавание речи в этом окне недоступно — введите цель текстом.')
      return
    }
    const rec = new Ctor()
    rec.lang = 'ru-RU'
    rec.onresult = (ev) => {
      const text = ev.results[0]?.[0]?.transcript?.trim()
      if (!text) return
      setGoal(text)
      void PilotSetGoal(text)
        .then((st) => setStatus(st as PilotStatus))
        .catch((e) => setNote(String(e)))
    }
    rec.onerror = () => setNote('Не удалось распознать речь')
    rec.start()
  }

  async function sendType() {
    if (!typed) return
    try {
      await PilotAct({kind: 'type', text: typed})
      setTyped('')
    } catch (err) {
      setNote(String(err))
    }
  }

  const state = status.state || 'idle'
  const live = state === 'running' || state === 'paused' || state === 'arming'

  return (
    <>
      <button
        ref={btnRef}
        type="button"
        className={`nc-ghost${live ? ' nc-pilot-live' : ''}`}
        title="Pilot: управление экраном"
        aria-label="Pilot"
        aria-expanded={open}
        onClick={() => {
          setOpen((v) => {
            const next = !v
            if (next) placePanel()
            return next
          })
          void refresh()
        }}
      >
        Pilot
      </button>
      {open ? createPortal(
        <div
          className="nc-pilot-panel"
          role="dialog"
          aria-label="Pilot"
          style={{top: panelPos.top, right: panelPos.right}}
        >
          <div className="nc-pilot-head">
            <strong>Pilot</strong>
            <button type="button" className="nc-pilot-close" onClick={() => setOpen(false)}>
              ×
            </button>
          </div>
          <p className="nc-pilot-help">
            Цель запускает политику: ui — vision, realtime — controller, поток если провайдер умеет video. Голос и «Сменить цель» пишут новую цель без перезапуска. Без цели можно кликать по превью вручную.
            Esc×2 или Ctrl+Shift+F12 останавливают сессию. Онлайн-игры с античитом могут банить синтетический ввод.
          </p>
          <label className="nc-pilot-row">
            <input
              type="checkbox"
              checked={enabled}
              disabled={busy}
              onChange={(e) => void toggleEnabled(e.target.checked)}
            />
            Включить Pilot
          </label>
          <label className="nc-pilot-row">
            Режим
            <select
              value={mode}
              onChange={(e) => {
                const next = e.target.value as 'ui' | 'realtime'
                setMode(next)
                if (next === 'realtime' && surface === 'desktop') setSurface('window')
              }}
              disabled={!enabled || live}
            >
              <option value="ui">ui — программы и стол</option>
              <option value="realtime">realtime — игры</option>
            </select>
          </label>
          <label className="nc-pilot-row">
            Смотреть
            <select
              value={surface}
              onChange={(e) => setSurface(e.target.value as 'desktop' | 'window' | 'monitor')}
              disabled={!enabled}
            >
              {mode === 'ui' ? <option value="desktop">Рабочий стол, все мониторы</option> : null}
              <option value="window">Окно</option>
              <option value="monitor">Монитор</option>
            </select>
          </label>
          {surface === 'window' ? (
            <label className="nc-pilot-row">
              Окно
              <select value={windowId} onChange={(e) => setWindowId(e.target.value)} disabled={!enabled}>
                <option value="">Выберите окно</option>
                {windows.map((w) => {
                  const mon = monitors.find((m) => m.id === w.monitorId)
                  return (
                    <option key={w.windowId} value={w.windowId}>
                      {(w.title || 'окно') + (w.exe ? ` · ${w.exe}` : '') + (mon ? ` · ${monitorLabel(mon)}` : '')}
                    </option>
                  )
                })}
              </select>
            </label>
          ) : null}
          {surface === 'monitor' ? (
            <label className="nc-pilot-row">
              Монитор
              <select value={monitorId} onChange={(e) => setMonitorId(e.target.value)} disabled={!enabled}>
                <option value="">Выберите монитор</option>
                {monitors.map((m) => (
                  <option key={m.id} value={m.id}>
                    {monitorLabel(m)}
                  </option>
                ))}
              </select>
            </label>
          ) : null}
          {live ? (
            <div className="nc-pilot-actions">
              <button
                type="button"
                disabled={busy || (surface === 'window' && !windowId) || (surface === 'monitor' && !monitorId) || (surface === 'desktop' && mode === 'realtime')}
                onClick={() =>
                  void PilotRetarget(
                    surface === 'window'
                      ? {kind: 'window', windowId}
                      : surface === 'monitor'
                        ? {kind: 'monitor', monitorId}
                        : {kind: 'desktop'},
                  )
                    .then((st) => setStatus(st as PilotStatus))
                    .catch((e) => setNote(String(e)))
                }
              >
                Смотреть это
              </button>
            </div>
          ) : null}
          <label className="nc-pilot-row">
            Цель
            <input
              type="text"
              value={goal}
              onChange={(e) => setGoal(e.target.value)}
              placeholder="Что сделать"
              disabled={!enabled}
            />
          </label>
          {live ? (
            <div className="nc-pilot-actions">
              <button
                type="button"
                disabled={!goal.trim()}
                onClick={() =>
                  void PilotSetGoal(goal)
                    .then((st) => setStatus(st as PilotStatus))
                    .catch((e) => setNote(String(e)))
                }
              >
                Сменить цель
              </button>
              <button type="button" onClick={() => listenVoice()}>
                Голос
              </button>
            </div>
          ) : null}
          <div className="nc-pilot-actions">
            <button type="button" disabled={!enabled || busy || live} onClick={() => void start()}>
              Старт
            </button>
            <button
              type="button"
              disabled={!live || busy}
              onClick={() => void (state === 'paused' ? PilotResume().then((st) => setStatus(st as PilotStatus)) : PilotPause().then((st) => setStatus(st as PilotStatus)))}
            >
              {state === 'paused' ? 'Дальше' : 'Пауза'}
            </button>
            <button type="button" disabled={!live || busy} onClick={() => void PilotStop().then((st) => setStatus(st as PilotStatus))}>
              Стоп
            </button>
          </div>
          {preview ? (
            <img
              className="nc-pilot-preview"
              src={preview}
              alt="Превью Pilot"
              onClick={(e) => previewClick(e)}
              onDoubleClick={(e) => previewDoubleClick(e)}
              onContextMenu={(e) => {
                e.preventDefault()
                void previewAct(e, 'rclick')
              }}
            />
          ) : null}
          <label className="nc-pilot-row">
            Текст
            <input
              type="text"
              value={typed}
              onChange={(e) => setTyped(e.target.value)}
              disabled={state !== 'running'}
              onKeyDown={(e) => {
                if (e.key === 'Enter') void sendType()
              }}
            />
          </label>
          <div className="nc-pilot-actions">
            <button type="button" disabled={state !== 'running' || !typed} onClick={() => void sendType()}>
              Печать
            </button>
            <button
              type="button"
              disabled={state !== 'running'}
              onClick={() => void PilotAct({kind: 'hotkey', keys: ['ctrl', 'key_s']}).catch((e) => setNote(String(e)))}
            >
              Ctrl+S
            </button>
            <button
              type="button"
              disabled={state !== 'running'}
              onClick={() => void PilotAct({kind: 'hotkey', keys: ['ctrl', 'key_c']}).catch((e) => setNote(String(e)))}
            >
              Ctrl+C
            </button>
            <button
              type="button"
              disabled={state !== 'running'}
              onClick={() => void PilotAct({kind: 'hotkey', keys: ['ctrl', 'key_v']}).catch((e) => setNote(String(e)))}
            >
              Ctrl+V
            </button>
          </div>
          {mode === 'realtime' ? (
            <div className="nc-pilot-actions">
              <button type="button" disabled={state !== 'running'} onClick={() => void PilotAct({kind: 'hold', key: 'key_w'}).catch((e) => setNote(String(e)))}>
                Держать W
              </button>
              <button type="button" disabled={state !== 'running'} onClick={() => void PilotAct({kind: 'release', key: 'key_w'}).catch((e) => setNote(String(e)))}>
                Отпустить W
              </button>
              <button type="button" disabled={state !== 'running'} onClick={() => void PilotAct({kind: 'look', dx: 40, dy: 0}).catch((e) => setNote(String(e)))}>
                Обзор →
              </button>
            </div>
          ) : null}
          <div className="nc-pilot-status">
            {state}
            {status.target?.title ? ` · ${status.target.title}` : ''}
            {status.frame?.seq ? ` · кадр ${status.frame.seq}` : ''}
            {status.frame?.modelW ? ` · ${status.frame.modelW}×${status.frame.modelH}` : ''}
            {status.intent ? ` · ${status.intent}` : ''}
          </div>
          {status.planTotal ? (
            <div className="nc-pilot-status">
              Шаг {status.planStep || 1}/{status.planTotal}
              {status.planText ? ` · ${status.planText}` : ''}
            </div>
          ) : null}
          {status.pauseReason === 'confirm' ? (
            <div className="nc-pilot-actions">
              <button type="button" onClick={() => void PilotAnswerConfirm(true)}>Разрешить</button>
              <button type="button" onClick={() => void PilotAnswerConfirm(false)}>Отклонить</button>
            </div>
          ) : null}
          {note ? <div className="nc-pilot-note">{note}</div> : null}
          {status.lastError ? <div className="nc-pilot-note">{status.lastError}</div> : null}
        </div>,
        document.body,
      ) : null}
    </>
  )
}
