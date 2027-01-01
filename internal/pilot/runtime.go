// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:56:58
package pilot

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"notcursor.ai/app/internal/pilot/capture"
	"notcursor.ai/app/internal/pilot/input"
	"notcursor.ai/app/internal/pilot/overlay"
	"notcursor.ai/app/internal/pilot/policy"
	"notcursor.ai/app/internal/pilot/safety"
	"notcursor.ai/app/internal/pilot/spec"
)

// Deps lets tests replace OS backends. Nil fields use the real platform.
type Deps struct {
	Enabled      func() bool
	Lister       capture.Lister
	Capturer     capture.Capturer
	Injector     input.Injector
	Guard        safety.Guard
	HUD          overlay.HUD
	Now          func() time.Time
	OnEvent      func(UIEvent)
	CaptureEvery time.Duration
	ModelWidth   int
	Policy       policy.Policy
	NeedVision   func() error
	// Focused reports whether the target window is still foreground.
	// Nil = "always focused" (юнит-тесты без реального окна). New() ставит
	// capture.IsFocused, чтобы focus_lost реально срабатывал.
	Focused func(Target) bool
	// ForceSupport lets unit tests run the state machine off Windows.
	ForceSupport bool
}

// Runtime is one Pilot session machine per process.
type Runtime struct {
	mu sync.Mutex

	enabled      func() bool
	lister       capture.Lister
	capturer     capture.Capturer
	inject       input.Injector
	guard        safety.Guard
	hud          overlay.HUD
	now          func() time.Time
	onEvent      func(UIEvent)
	focused      func(Target) bool
	forceSupport bool
	captureEvery time.Duration
	modelWidth   int
	ring         *capture.Ring
	frame        Frame
	lastPreview  time.Time
	ops          []Op
	waitUntil    time.Time
	script       *policy.Script
	vlm          policy.Policy
	ctrl         policy.Policy
	stream       policy.Policy
	needVision   func() error
	videoOK      bool
	planner      PlanMaker
	skills       *policy.SkillStore
	plan         spec.Plan
	planStep     int
	planGoal     string
	planSince    time.Time
	planBorn     time.Time
	planFail     int
	planRetry    time.Time
	replans      int
	pending      Intent
	lastMouse    OpKind
	timeouts     int

	state       string
	gen         uint64
	sessionID   string
	mode        Mode
	goal        string
	target      Target
	policy      string
	pauseReason string
	intent      string
	lastError   string
	step        int
	chatSID     string

	watchCancel  context.CancelFunc
	watchCtx     context.Context
	decideCancel context.CancelFunc
	decideCtx    context.Context
	lastTick     atomic.Int64
}

// New builds a Runtime with platform backends.
func New(enabled func() bool, onEvent func(UIEvent)) *Runtime {
	return NewWithDeps(Deps{Enabled: enabled, OnEvent: onEvent, Focused: capture.IsFocused})
}

// NewWithDeps builds a Runtime with explicit backends.
func NewWithDeps(d Deps) *Runtime {
	r := &Runtime{
		enabled:      d.Enabled,
		lister:       d.Lister,
		capturer:     d.Capturer,
		inject:       d.Injector,
		guard:        d.Guard,
		hud:          d.HUD,
		now:          d.Now,
		onEvent:      d.OnEvent,
		focused:      d.Focused,
		forceSupport: d.ForceSupport,
		captureEvery: d.CaptureEvery,
		modelWidth:   d.ModelWidth,
		vlm:          d.Policy,
		needVision:   d.NeedVision,
		state:        StateIdle,
	}
	if r.enabled == nil {
		r.enabled = func() bool { return false }
	}
	if r.capturer == nil {
		r.capturer = capture.OSCapturer{}
	}
	if r.lister == nil {
		r.lister = r.capturer
	}
	if r.modelWidth <= 0 {
		r.modelWidth = 1280
	}
	if r.inject == nil {
		r.inject = input.NewSysInjector()
	}
	if r.guard == nil {
		r.guard = safety.NewOSGuard()
	}
	if r.now == nil {
		r.now = time.Now
	}
	if r.focused == nil {
		r.focused = func(Target) bool { return true }
	}
	if r.hud == nil {
		r.hud = overlay.NewWinHUD(func() { r.Stop("hud") })
	}
	return r
}

func (r *Runtime) ListWindows() []WindowInfo   { return r.lister.ListWindows() }
func (r *Runtime) ListMonitors() []MonitorInfo { return r.lister.ListMonitors() }
func (r *Runtime) Permissions() Permissions    { return r.guard.Permissions() }

func (r *Runtime) RequestPermissions() error {
	p := r.Permissions()
	if p.CaptureOK && p.InputOK {
		return nil
	}
	if p.Detail != "" {
		return errf(ErrNoPermission, "%s", p.Detail)
	}
	return errf(ErrNoPermission, "нет разрешения ОС")
}

// Start arms HUD, kill switch and the idle input loop. P0 does not capture frames yet.
func (r *Runtime) Start(ctx context.Context, req StartRequest) (Status, error) {
	if !r.enabled() {
		return r.Status(), errf(ErrDisabled, "Pilot выключен в настройках")
	}
	if !r.forceSupport && !platformSupported() {
		return r.Status(), errf(ErrUnsupported, "Pilot на этой ОС ещё не подключён")
	}
	mode := req.Mode
	if mode == "" {
		mode = ModeUI
	}
	if mode != ModeUI && mode != ModeRealtime {
		return r.Status(), errf(ErrBadMode, "режим должен быть ui или realtime")
	}

	policyName := req.Policy
	if policyName == "" {
		policyName = "manual"
	}
	var (
		vlm        policy.Policy
		needVision func() error
		videoOK    bool
	)
	r.mu.Lock()
	if r.state != StateIdle {
		st := r.snapshotLocked()
		r.mu.Unlock()
		return st, errf(ErrBusy, "сессия Pilot уже идёт")
	}
	r.state = StateArming
	r.gen++
	gen := r.gen
	r.sessionID = uuid.NewString()
	r.mode = mode
	r.goal = req.Goal
	r.policy = policyName
	r.chatSID = req.ChatSessionID
	r.pauseReason = ""
	r.intent = "запуск захвата"
	r.lastError = ""
	r.step = 0
	r.ops = nil
	r.pending = Intent{}
	r.waitUntil = time.Time{}
	r.lastMouse = ""
	vlm, needVision, videoOK = r.vlm, r.needVision, r.videoOK
	r.mu.Unlock()

	fail := func(err error) (Status, error) {
		r.Stop("arm_failed")
		r.mu.Lock()
		r.lastError = err.Error()
		st := r.snapshotLocked()
		r.mu.Unlock()
		return st, err
	}

	target, err := r.resolveTarget(req.Target, mode)
	if err != nil {
		return fail(err)
	}
	if err := r.guard.AllowStart(target, mode); err != nil {
		return fail(err)
	}
	if mode == ModeRealtime && (policyName == "vlm" || policyName == "controller" || policyName == "stream") {
		if policyName == "vlm" || (policyName == "stream" && !videoOK) {
			policyName = "controller"
			r.mu.Lock()
			r.policy = policyName
			r.mu.Unlock()
		}
	}
	if policyName == "vlm" {
		if vlm == nil {
			return fail(errf(ErrNeedVision, "нет vision-модели для Pilot"))
		}
		if needVision != nil {
			if err := needVision(); err != nil {
				return fail(errf(ErrNeedVision, "%s", err.Error()))
			}
		}
	}
	if policyName == "controller" || policyName == "stream" {
		if vlm != nil && needVision != nil {
			_ = needVision()
		}
		var upper policy.Policy = vlm
		if policyName == "stream" {
			st := &policy.Stream{Fallback: vlm, Video: videoOK}
			if v, ok := vlm.(*policy.VLM); ok && v != nil {
				st.Chat, st.Model = v.Chat, v.Model
			}
			upper = st
			r.mu.Lock()
			r.stream = st
			r.mu.Unlock()
		}
		r.mu.Lock()
		r.ctrl = policy.NewController(upper)
		r.mu.Unlock()
	}

	r.mu.Lock()
	r.target = target
	r.mu.Unlock()

	hudText := r.hudLine()
	if err := r.hud.Show(hudText); err != nil {
		return fail(errf(ErrNoPermission, "HUD не открылся: %v", err))
	}
	if err := r.guard.StartWatch(
		func(reason string) { r.Stop(reason) },
		func() { r.Pause(PauseTakeover) },
	); err != nil {
		return fail(err)
	}
	_ = r.capturer.Focus(target)
	if err := r.probeFrame(target); err != nil {
		return fail(err)
	}

	watchCtx, cancel := context.WithCancel(context.Background())
	r.mu.Lock()
	if r.gen != gen || r.state != StateArming {
		r.mu.Unlock()
		cancel()
		return r.Status(), errf(ErrStopped, "сессия остановлена во время запуска")
	}
	r.watchCancel = cancel
	r.watchCtx = watchCtx
	r.decideCtx, r.decideCancel = context.WithCancel(watchCtx)
	r.timeouts = 0
	r.state = StateRunning
	r.mu.Unlock()

	r.lastTick.Store(r.now().UnixMilli())
	go r.inputLoop(watchCtx, gen)
	go r.watchdog(watchCtx, gen)
	go r.captureLoop(watchCtx, gen)
	if policyName == "script" || policyName == "vlm" || policyName == "controller" || policyName == "stream" {
		go r.policyLoop(watchCtx, gen)
	}

	st := r.Status()
	r.emit("status", st, "Pilot запущен. Стоп: Esc×2, Ctrl+Shift+F12 или кнопка на HUD.")
	r.emitPreview()
	return st, nil
}

func (r *Runtime) probeFrame(target Target) error {
	r.mu.Lock()
	mode := r.mode
	r.ring = capture.NewRing(capture.RingCap(mode))
	r.mu.Unlock()
	fr, err := r.grabModel(target)
	if err != nil {
		return errf(ErrBadTarget, "%s", err.Error())
	}
	if fr.Black {
		return errf(ErrBlackFrame, "старт не получил живой кадр")
	}
	r.mu.Lock()
	r.frame = r.ring.Push(fr)
	r.intent = "кадр захвачен"
	r.mu.Unlock()
	return nil
}

func (r *Runtime) grabModel(target Target) (Frame, error) {
	raw, err := r.capturer.Grab(target)
	if err != nil {
		return Frame{}, err
	}
	raw.CapturedAt = r.now()
	raw.HeldKeys = r.inject.HeldKeys()
	return capture.Downscale(raw, r.modelWidth), nil
}

func (r *Runtime) resolveTarget(t Target, mode Mode) (Target, error) {
	if t.Kind == "" {
		t.Kind = TargetWindow
	}
	switch t.Kind {
	case TargetDesktop:
		if mode == ModeRealtime {
			return Target{}, errf(ErrBadTarget, "в realtime нельзя цель «весь стол»")
		}
		t.Title = "Рабочий стол"
		return t, nil
	case TargetMonitor:
		if t.MonitorID == "" {
			mons := r.lister.ListMonitors()
			if len(mons) == 0 {
				return Target{}, errf(ErrBadTarget, "мониторы не найдены")
			}
			t.MonitorID = mons[0].ID
			t.Title = "Монитор"
		}
		return t, nil
	case TargetWindow:
		if t.WindowID == "" {
			return Target{}, errf(ErrBadTarget, "выберите окно")
		}
		w, ok := r.lister.FindWindow(t.WindowID)
		if !ok {
			return Target{}, errf(ErrBadTarget, "окно не найдено")
		}
		return w.Target, nil
	default:
		return Target{}, errf(ErrBadTarget, "неизвестный тип цели")
	}
}

// Stop ends the session and always releases HID.
func (r *Runtime) Stop(reason string) Status {
	r.mu.Lock()
	if r.state == StateIdle {
		r.mu.Unlock()
		_ = r.inject.ReleaseAll()
		return r.Status()
	}
	r.state = StateStopping
	cancel := r.watchCancel
	r.watchCancel = nil
	if r.decideCancel != nil {
		r.decideCancel()
		r.decideCancel = nil
	}
	sid := r.sessionID
	r.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	r.guard.StopWatch()
	_ = r.inject.ReleaseAll()
	r.guard.ReleaseAllSafe(r.inject.ReleaseAll)
	r.hud.Hide()

	r.mu.Lock()
	r.state = StateIdle
	r.sessionID = ""
	r.pauseReason = ""
	r.intent = ""
	r.goal = ""
	r.plan = spec.Plan{}
	r.planStep = 0
	r.planGoal = ""
	r.planSince = time.Time{}
	r.planBorn = time.Time{}
	r.planFail = 0
	r.planRetry = time.Time{}
	r.replans = 0
	r.target = Target{}
	r.mode = ""
	r.policy = ""
	r.chatSID = ""
	r.step = 0
	r.ops = nil
	r.waitUntil = time.Time{}
	r.lastMouse = ""
	r.pending = Intent{}
	r.frame = Frame{}
	if r.ring != nil {
		r.ring.Reset()
	}
	if reason != "" && reason != "arm_failed" {
		r.lastError = ""
	}
	st := r.snapshotLocked()
	r.mu.Unlock()

	r.emitStopped(sid, reason, st)
	return st
}

// Pause releases input and keeps the session.
func (r *Runtime) Pause(reason string) Status {
	r.mu.Lock()
	if r.state != StateRunning {
		st := r.snapshotLocked()
		r.mu.Unlock()
		return st
	}
	r.state = StatePaused
	if reason == "" {
		reason = PauseUser
	}
	r.pauseReason = reason
	r.intent = "пауза: " + reason
	r.ops = nil
	r.waitUntil = time.Time{}
	r.lastMouse = ""
	if r.decideCancel != nil {
		r.decideCancel()
	}
	st := r.snapshotLocked()
	r.mu.Unlock()

	_ = r.inject.ReleaseAll()
	r.hud.Update(r.hudLine())
	r.emit("status", st, st.Intent)
	return st
}

// Resume returns a paused session to running.
func (r *Runtime) Resume() (Status, error) {
	r.mu.Lock()
	if r.state != StatePaused {
		r.mu.Unlock()
		return r.Status(), errf(ErrStopped, "нечего продолжать")
	}
	if r.pauseReason == PauseConfirm {
		r.mu.Unlock()
		return r.Status(), errf(ErrStopped, "сначала ответьте на подтверждение")
	}
	// Возвращаем фокус цели до state=running: иначе captureLoop успеет
	// поставить focus_lost ещё до того, как окно снова станет передним.
	if r.target.Kind == TargetWindow {
		_ = r.capturer.Focus(r.target)
	}
	r.state = StateRunning
	r.pauseReason = ""
	r.intent = "сессия продолжена"
	r.planFail = 0
	r.planRetry = time.Time{}
	if r.watchCtx != nil {
		r.decideCtx, r.decideCancel = context.WithCancel(r.watchCtx)
	}
	st := r.snapshotLocked()
	text := r.hudLineLocked()
	r.mu.Unlock()
	r.hud.Update(text)
	go r.emit("status", st, st.Intent)
	return st, nil
}

func (r *Runtime) SetGoal(goal string) (Status, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state != StateRunning && r.state != StatePaused {
		return r.snapshotLocked(), errf(ErrStopped, "сессия не запущена")
	}
	r.goal = goal
	r.planGoal = ""
	st := r.snapshotLocked()
	r.hud.Update(r.hudLineLocked())
	return st, nil
}

func (r *Runtime) Retarget(t Target) (Status, error) {
	return r.applyTarget(t)
}

// Switch changes the watched window, monitor or desktop from a Policy intent.
func (r *Runtime) Switch(in Intent) (Status, error) {
	t, err := r.targetFromIntent(in)
	if err != nil {
		return r.Status(), err
	}
	return r.applyTarget(t)
}

func (r *Runtime) targetFromIntent(in Intent) (Target, error) {
	surface := strings.ToLower(strings.TrimSpace(in.Surface))
	switch {
	case surface == "desktop" || strings.EqualFold(in.Title, "desktop") || in.Title == "Рабочий стол":
		return Target{Kind: TargetDesktop}, nil
	case in.MonitorID != "" && in.WindowID == "" && in.Title == "" && in.Exe == "":
		return Target{Kind: TargetMonitor, MonitorID: in.MonitorID}, nil
	case surface == "monitor" && in.MonitorID != "":
		return Target{Kind: TargetMonitor, MonitorID: in.MonitorID}, nil
	}
	if in.WindowID != "" {
		w, ok := r.lister.FindWindow(in.WindowID)
		if !ok {
			return Target{}, errf(ErrBadTarget, "окно не найдено")
		}
		return w.Target, nil
	}
	title := strings.ToLower(strings.TrimSpace(in.Title))
	exe := strings.ToLower(strings.TrimSpace(in.Exe))
	if title == "" && exe == "" {
		return Target{}, errf(ErrBadTarget, "укажите окно или монитор")
	}
	var hit *WindowInfo
	for _, w := range r.lister.ListWindows() {
		if w.Minimized {
			continue
		}
		if exe != "" && !strings.Contains(strings.ToLower(w.Exe), exe) {
			continue
		}
		if title != "" && !strings.Contains(strings.ToLower(w.Title), title) {
			continue
		}
		ww := w
		if hit == nil || (w.Foreground && !hit.Foreground) {
			hit = &ww
		}
		if title != "" && strings.EqualFold(w.Title, in.Title) {
			hit = &ww
			break
		}
	}
	if hit == nil {
		return Target{}, errf(ErrBadTarget, "окно не найдено")
	}
	return hit.Target, nil
}

func (r *Runtime) applyTarget(t Target) (Status, error) {
	r.mu.Lock()
	mode := r.mode
	state := r.state
	r.mu.Unlock()
	if state != StateRunning && state != StatePaused {
		return r.Status(), errf(ErrStopped, "сессия не запущена")
	}
	resolved, err := r.resolveTarget(t, mode)
	if err != nil {
		return r.Status(), err
	}
	_ = r.inject.ReleaseAll()
	r.mu.Lock()
	r.ops = nil
	r.waitUntil = time.Time{}
	r.target = resolved
	r.intent = "смотрю " + resolved.Title
	if resolved.Title == "" {
		r.intent = "смотрю " + string(resolved.Kind)
	}
	r.mu.Unlock()
	if resolved.Kind == TargetWindow {
		_ = r.capturer.Focus(resolved)
	}
	fr, err := r.grabModel(resolved)
	if err != nil {
		return r.Status(), err
	}
	r.mu.Lock()
	if r.ring != nil {
		r.frame = r.ring.Push(fr)
	} else {
		r.frame = fr
	}
	st := r.snapshotLocked()
	r.mu.Unlock()
	r.hud.Update(r.hudLine())
	r.emitPreview()
	return st, nil
}

func (r *Runtime) AnswerConfirm(allow bool) error {
	r.mu.Lock()
	if r.state != StatePaused || r.pauseReason != PauseConfirm {
		r.mu.Unlock()
		return errf(ErrStopped, "нет ожидающего подтверждения")
	}
	pending := r.pending
	r.pending = Intent{}
	r.mu.Unlock()
	if !allow {
		r.Stop("confirm_denied")
		return nil
	}
	if _, err := r.Resume(); err != nil {
		return err
	}
	if pending.Kind != "" && pending.Kind != "ask" {
		pending.ConfirmKind = ""
		return r.Act(pending)
	}
	return nil
}

func (r *Runtime) Status() Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.snapshotLocked()
}

func (r *Runtime) snapshotLocked() Status {
	return Status{
		State:       r.state,
		SessionID:   r.sessionID,
		Mode:        r.mode,
		Goal:        r.goal,
		Target:      r.target,
		PauseReason: r.pauseReason,
		Intent:      r.intent,
		HeldKeys:    r.inject.HeldKeys(),
		Frame:       r.frame.Meta(),
		Policy:      r.policy,
		LastError:   r.lastError,
		Step:        r.step,
		PlanStep:    r.planStep + 1,
		PlanTotal:   len(r.plan.Steps),
		PlanText:    r.planTextLocked(),
	}
}

func (r *Runtime) planTextLocked() string {
	if r.planStep < 0 || r.planStep >= len(r.plan.Steps) {
		return ""
	}
	return r.plan.Steps[r.planStep].Do
}

// LatestFrame returns a copy of the last model-size frame. Pixels stay in-process.
func (r *Runtime) LatestFrame() (Frame, bool) {
	r.mu.Lock()
	ring := r.ring
	r.mu.Unlock()
	if ring == nil {
		return Frame{}, false
	}
	return ring.Latest()
}

func (r *Runtime) hudLine() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.hudLineLocked()
}

func (r *Runtime) hudLineLocked() string {
	title := r.target.Title
	if title == "" {
		title = string(r.target.Kind)
	}
	goal := r.goal
	if goal == "" {
		goal = "без цели"
	}
	if text := r.planTextLocked(); text != "" {
		return fmt.Sprintf("Pilot %s · %s · %s\n%d/%d %s", r.state, r.mode, title, r.planStep+1, len(r.plan.Steps), text)
	}
	return fmt.Sprintf("Pilot %s · %s · %s\n%s", r.state, r.mode, title, goal)
}

func (r *Runtime) captureLoop(ctx context.Context, gen uint64) {
	every := r.captureEvery
	if every <= 0 {
		r.mu.Lock()
		mode := r.mode
		r.mu.Unlock()
		every = 200 * time.Millisecond
		if mode == ModeRealtime {
			every = 50 * time.Millisecond
		}
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			r.mu.Lock()
			alive := r.gen == gen && (r.state == StateRunning || r.state == StatePaused)
			target := r.target
			r.mu.Unlock()
			if !alive {
				return
			}
			fr, err := r.grabModel(target)
			if err != nil {
				r.Pause(PauseTargetLost)
				continue
			}
			r.mu.Lock()
			if r.gen != gen || r.ring == nil {
				r.mu.Unlock()
				return
			}
			r.frame = r.ring.Push(fr)
			streak := r.ring.BlackStreak()
			running := r.state == StateRunning
			r.mu.Unlock()
			if streak >= spec.BlackFramePause && running {
				r.Pause(PauseBlackFrame)
			} else if running && target.Kind == TargetWindow && !r.focused(target) {
				r.Pause(PauseFocusLost)
			}
			r.emitPreview()
		}
	}
}

func (r *Runtime) emitPreview() {
	if r.onEvent == nil {
		return
	}
	now := r.now()
	r.mu.Lock()
	if !r.lastPreview.IsZero() && now.Sub(r.lastPreview) < 500*time.Millisecond {
		r.mu.Unlock()
		return
	}
	fr := r.frame
	st := r.snapshotLocked()
	r.lastPreview = now
	r.mu.Unlock()
	if len(fr.Pix) == 0 {
		return
	}
	preview := capture.PreviewDataURL(fr)
	cp := st
	r.onEvent(UIEvent{Type: "preview", SessionID: st.SessionID, Status: &cp, Preview: preview})
}

// Act queues one UI/script Intent. Clicks are in model coordinates.
func (r *Runtime) Act(in Intent) error {
	if in.Kind == "switch" || in.Kind == "retarget" {
		_, err := r.Switch(in)
		return err
	}
	r.mu.Lock()
	if r.state != StateRunning {
		r.mu.Unlock()
		return errf(ErrStopped, "сессия не запущена")
	}
	mode := r.mode
	frame := r.frame
	r.mu.Unlock()
	ops, err := input.Expand(mode, in, frame)
	if err != nil {
		return errf(ErrBadIntent, "%s", err.Error())
	}
	return r.enqueue(ops)
}

// SetScript loads Decision steps for policy=script.
func (r *Runtime) SetScript(steps []Decision) {
	r.mu.Lock()
	r.script = policy.NewScript(steps)
	r.mu.Unlock()
}

func (r *Runtime) enqueue(ops []Op) error {
	if len(ops) == 0 {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.ops)+len(ops) > input.QueueCap() {
		return errf(ErrBadIntent, "очередь ввода переполнена")
	}
	r.ops = append(r.ops, ops...)
	return nil
}

func (r *Runtime) policyLoop(ctx context.Context, gen uint64) {
loop:
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		r.mu.Lock()
		dplan := r.decideCtx
		r.mu.Unlock()
		if dplan == nil {
			dplan = ctx
		}
		r.ensurePlan(dplan, gen, "")
		r.mu.Lock()
		alive := r.gen == gen && r.state == StateRunning
		script := r.script
		vlm := r.vlm
		kind := r.policy
		paused := r.state == StatePaused
		r.mu.Unlock()
		if paused {
			time.Sleep(40 * time.Millisecond)
			continue
		}
		var pol policy.Policy
		switch kind {
		case "script":
			pol = script
		case "controller", "stream":
			r.mu.Lock()
			pol = r.ctrl
			r.mu.Unlock()
		default:
			pol = vlm
		}
		if !alive || pol == nil {
			return
		}
		obs := r.observation()
		r.mu.Lock()
		dctx := r.decideCtx
		mode := r.mode
		r.mu.Unlock()
		if dctx == nil {
			dctx = ctx
		}
		dec, err := pol.Decide(dctx, obs)
		r.mu.Lock()
		stale := r.gen != gen
		r.mu.Unlock()
		if stale {
			return
		}
		if err != nil {
			if mode == ModeRealtime && isTimeout(err) {
				r.mu.Lock()
				r.timeouts++
				r.intent = "модель не успела"
				r.lastError = err.Error()
				n := r.timeouts
				r.mu.Unlock()
				r.hud.Update(r.hudLine())
				if n >= 3 {
					r.Pause(PauseUser)
				}
				time.Sleep(80 * time.Millisecond)
				continue
			}
			if dctx.Err() != nil {
				continue
			}
			r.mu.Lock()
			r.lastError = err.Error()
			r.mu.Unlock()
			r.Pause(PauseUser)
			continue
		}
		r.mu.Lock()
		r.timeouts = 0
		r.mu.Unlock()
		if dec.Intent != "" {
			r.mu.Lock()
			r.intent = dec.Intent
			r.step++
			r.mu.Unlock()
			r.hud.Update(r.hudLine())
		}
		if r.followPlan(ctx, gen, dec) {
			return
		}
		if dec.Done {
			r.finishPlan()
			r.Stop("done")
			return
		}
		limit := 8
		if r.Status().Mode == ModeRealtime {
			limit = 4
		}
		acts := dec.Actions
		if len(acts) > limit {
			acts = acts[:limit]
		}
		for _, a := range acts {
			if a.Kind == "done" {
				r.Stop("done")
				return
			}
			if a.Kind == "ask" {
				if r.Status().Mode == ModeRealtime {
					r.mu.Lock()
					r.intent = a.Message
					r.mu.Unlock()
					r.hud.Update(r.hudLine())
					continue
				}
				r.Pause(PauseConfirm)
				r.emitAsk(a.Message)
				// Не return: после «Разрешить» цикл политики должен ожить,
				// а он перезапускается только вместе с сессией.
				continue loop
			}
			if a.ConfirmKind != "" {
				if r.Status().Mode == ModeRealtime {
					a.ConfirmKind = ""
				} else {
					r.mu.Lock()
					r.pending = a
					r.mu.Unlock()
					r.Pause(PauseConfirm)
					r.emitConfirm(a)
					continue loop
				}
			}
			if a.Kind == "say" {
				if a.Message != "" {
					r.mu.Lock()
					r.intent = a.Message
					r.mu.Unlock()
					r.hud.Update(r.hudLine())
				}
				continue
			}
			if a.Kind == "hold" && a.Key != "" && heldHas(r.inject.HeldKeys(), a.Key) {
				continue
			}
			if err := r.Act(a); err != nil {
				r.mu.Lock()
				r.lastError = err.Error()
				r.mu.Unlock()
				r.Pause(PauseUser)
				continue loop
			}
		}
		if r.Status().Mode != ModeRealtime {
			r.waitQueue(ctx, gen)
			time.Sleep(60 * time.Millisecond)
		} else {
			time.Sleep(50 * time.Millisecond)
		}
	}
}

func isTimeout(err error) bool {
	if err == nil {
		return false
	}
	if err == context.DeadlineExceeded {
		return true
	}
	s := err.Error()
	return strings.Contains(s, "deadline exceeded") || strings.Contains(s, "Timeout") || strings.Contains(s, "timeout")
}

func heldHas(keys []string, key string) bool {
	for _, k := range keys {
		if k == key {
			return true
		}
	}
	return false
}

func (r *Runtime) observation() Observation {
	r.mu.Lock()
	obs := Observation{
		SessionID:  r.sessionID,
		Mode:       r.mode,
		Goal:       r.goal,
		Target:     r.target,
		Frame:      r.frame,
		HeldKeys:   r.inject.HeldKeys(),
		HeldBtns:   r.inject.HeldButtons(),
		LastIntent: r.intent,
		LastError:  r.lastError,
		Step:       r.step,
		Plan:       append([]spec.PlanStep(nil), r.plan.Steps...),
		PlanIndex:  r.planStep,
		FocusOK:    true,
	}
	target := r.target
	// Видео-клип нужен только stream-политике: controller сырые кадры не
	// использует, а копирование 4 кадров по ~3.5 МБ 20 раз в секунду — сотни
	// МБ/с мусора для GC. LatestN уже отдаёт клоны, второй копии не надо.
	if r.ring != nil && r.mode == ModeRealtime && r.policy == "stream" {
		prev := r.ring.LatestN(4)
		for i := len(prev) - 1; i >= 1; i-- {
			obs.Recent = append(obs.Recent, prev[i].Meta())
			if len(prev[i].Pix) > 0 {
				obs.RecentPix = append(obs.RecentPix, prev[i].Pix)
			}
		}
	}
	r.mu.Unlock()
	obs.FocusOK = r.focused(target)
	obs.Windows = r.lister.ListWindows()
	obs.Monitors = r.lister.ListMonitors()
	return obs
}

func (r *Runtime) waitQueue(ctx context.Context, gen uint64) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		r.mu.Lock()
		empty := len(r.ops) == 0 && (r.waitUntil.IsZero() || !r.now().Before(r.waitUntil))
		alive := r.gen == gen && (r.state == StateRunning || r.state == StatePaused)
		r.mu.Unlock()
		if empty || !alive {
			return
		}
		time.Sleep(16 * time.Millisecond)
	}
}

func (r *Runtime) inputLoop(ctx context.Context, gen uint64) {
	r.mu.Lock()
	every := 16 * time.Millisecond
	if r.mode == ModeRealtime {
		every = 8 * time.Millisecond
	}
	r.mu.Unlock()
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			r.mu.Lock()
			alive := r.gen == gen && (r.state == StateRunning || r.state == StatePaused)
			running := r.state == StateRunning
			mode := r.mode
			waiting := !r.waitUntil.IsZero() && r.now().Before(r.waitUntil)
			var mouseTick OpKind
			applied := 0
			for running && !waiting && len(r.ops) > 0 && applied < 8 {
				op := r.ops[0]
				r.ops = r.ops[1:]
				if op.Kind == OpWait {
					r.waitUntil = r.now().Add(time.Duration(op.WaitMs) * time.Millisecond)
					break
				}
				if op.Kind == OpFocus {
					t := r.target
					r.mu.Unlock()
					_ = r.capturer.Focus(t)
					r.mu.Lock()
					applied++
					continue
				}
				if err := input.CheckMode(mode, op); err != nil {
					r.lastError = err.Error()
					applied++
					continue
				}
				if op.Kind == OpMouseAbs || op.Kind == OpMouseRel {
					if mouseTick != "" && input.MixMouse(Op{Kind: mouseTick}, op) {
						r.lastError = "abs и rel в одном тике"
						r.ops = append([]Op{op}, r.ops...)
						break
					}
					if mode == ModeRealtime && op.Kind == OpMouseAbs && r.lastMouse == OpMouseRel {
						r.lastMouse = ""
						r.waitUntil = r.now().Add(40 * time.Millisecond)
						r.ops = append([]Op{op}, r.ops...)
						break
					}
				}
				r.mu.Unlock()
				if err := r.inject.Apply(op); err != nil {
					r.mu.Lock()
					r.lastError = err.Error()
					r.mu.Unlock()
				}
				r.mu.Lock()
				if op.Kind == OpMouseAbs || op.Kind == OpMouseRel {
					r.lastMouse = op.Kind
					mouseTick = op.Kind
					applied++
					break
				}
				applied++
			}
			r.mu.Unlock()
			if !alive {
				return
			}
			r.lastTick.Store(r.now().UnixMilli())
		}
	}
}

func (r *Runtime) watchdog(ctx context.Context, gen uint64) {
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			r.mu.Lock()
			alive := r.gen == gen && (r.state == StateRunning || r.state == StatePaused)
			r.mu.Unlock()
			if !alive {
				return
			}
			last := r.lastTick.Load()
			if last > 0 && r.now().UnixMilli()-last > 500 {
				r.Stop("watchdog")
				return
			}
		}
	}
}

func (r *Runtime) emit(kind string, st Status, text string) {
	if r.onEvent == nil {
		return
	}
	cp := st
	r.onEvent(UIEvent{Type: kind, SessionID: st.SessionID, Status: &cp, Text: text})
}

func (r *Runtime) emitAsk(msg string) {
	if r.onEvent == nil {
		return
	}
	st := r.Status()
	r.onEvent(UIEvent{Type: "ask", SessionID: st.SessionID, Status: &st, Text: msg})
}

func (r *Runtime) emitConfirm(in Intent) {
	if r.onEvent == nil {
		return
	}
	st := r.Status()
	text := in.ConfirmKind
	if in.Message != "" {
		text = in.Message
	}
	r.onEvent(UIEvent{Type: "confirm", SessionID: st.SessionID, Status: &st, Confirm: in.ConfirmKind, Text: text})
}

// SetPolicy installs the vision Policy used when Start asks for vlm.
func (r *Runtime) SetPolicy(p policy.Policy, needVision func() error) {
	r.mu.Lock()
	r.vlm = p
	r.needVision = needVision
	r.mu.Unlock()
}

// PlanMaker builds a step plan when Pilot does not yet know the procedure.
type PlanMaker interface {
	Make(ctx context.Context, obs Observation, prev spec.Plan, why string) (spec.Plan, error)
}

// SetPlanner installs the model that writes a plan, and the folder of saved plans.
func (r *Runtime) SetPlanner(p PlanMaker, dir string) {
	r.mu.Lock()
	r.planner = p
	if dir != "" {
		r.skills = &policy.SkillStore{Dir: dir}
	}
	r.mu.Unlock()
}

func (r *Runtime) ensurePlan(ctx context.Context, gen uint64, why string) {
	r.mu.Lock()
	goal := strings.TrimSpace(r.goal)
	policyName := r.policy
	planner := r.planner
	skills := r.skills
	same := r.planGoal == r.goal && len(r.plan.Steps) > 0 && why == ""
	alive := r.gen == gen && (r.state == StateRunning || r.state == StateArming)
	prev := r.plan
	exe := r.target.Exe
	replans := r.replans
	retryWait := why == "" && !r.planRetry.IsZero() && r.now().Before(r.planRetry)
	r.mu.Unlock()
	if !alive || goal == "" || planner == nil {
		return
	}
	if policyName != "vlm" && policyName != "controller" && policyName != "stream" {
		return
	}
	if same {
		return
	}
	if retryWait {
		return
	}
	if why == "" && replans == 0 && skills != nil {
		if saved, ok := skills.Load(exe, goal); ok {
			r.mu.Lock()
			if r.gen == gen {
				r.plan = saved
				r.planStep = 0
				r.planGoal = goal
				r.planSince = r.now()
				r.planBorn = r.planSince
				r.planFail = 0
				r.planRetry = time.Time{}
				r.intent = "план из памяти: " + saved.Steps[0].Do
			}
			r.mu.Unlock()
			r.hud.Update(r.hudLine())
			return
		}
	}
	r.mu.Lock()
	r.intent = "составляю план"
	r.mu.Unlock()
	r.hud.Update(r.hudLine())
	obs := r.observation()
	plan, err := planner.Make(ctx, obs, prev, why)
	r.mu.Lock()
	if r.gen != gen {
		r.mu.Unlock()
		return
	}
	if err != nil {
		if ctx.Err() != nil {
			r.mu.Unlock()
			return
		}
		r.planFail++
		fails := r.planFail
		r.planRetry = r.now().Add(3 * time.Second)
		r.lastError = err.Error()
		r.intent = "план не получился"
		r.mu.Unlock()
		r.hud.Update(r.hudLine())
		if fails >= 3 {
			r.Pause(PauseUser)
		}
		return
	}
	if r.state != StateRunning && r.state != StateArming {
		r.mu.Unlock()
		return
	}
	r.plan = plan
	r.planStep = 0
	r.planGoal = goal
	r.planSince = r.now()
	r.planBorn = r.planSince
	r.planFail = 0
	r.planRetry = time.Time{}
	r.intent = "план: " + plan.Steps[0].Do
	r.lastError = ""
	st := r.snapshotLocked()
	r.mu.Unlock()
	r.hud.Update(r.hudLine())
	r.emit("status", st, st.Intent)
}

// followPlan advances the saved procedure. True means the session already stopped.
func (r *Runtime) followPlan(ctx context.Context, gen uint64, dec Decision) bool {
	r.mu.Lock()
	if len(r.plan.Steps) == 0 || r.gen != gen {
		r.mu.Unlock()
		return false
	}
	now := r.now()
	idle := !r.planSince.IsZero() && now.Sub(r.planSince) > 45*time.Second
	hard := !r.planBorn.IsZero() && now.Sub(r.planBorn) > 3*time.Minute
	need := dec.Replan || idle || hard
	if !need && !dec.StepDone && len(dec.Actions) > 0 {
		r.planSince = now
	}
	if dec.StepDone && !need {
		r.planStep++
		r.planSince = now
		r.planBorn = now
		if r.planStep >= len(r.plan.Steps) {
			plan := r.plan
			skills := r.skills
			r.mu.Unlock()
			if skills != nil {
				_ = skills.Save(plan)
			}
			r.Stop("done")
			return true
		}
		r.intent = r.plan.Steps[r.planStep].Do
		r.mu.Unlock()
		r.hud.Update(r.hudLine())
		return false
	}
	replans := r.replans
	r.mu.Unlock()
	if !need {
		return false
	}
	if replans >= 3 {
		r.mu.Lock()
		r.lastError = "план трижды не сошёлся с экраном"
		r.mu.Unlock()
		r.Pause(PauseUser)
		return false
	}
	r.mu.Lock()
	r.replans++
	why := "шаг не выполнен"
	if dec.Intent != "" {
		why = dec.Intent
	}
	r.planGoal = ""
	r.planSince = r.now()
	r.planBorn = r.planSince
	r.mu.Unlock()
	r.mu.Lock()
	dctx := r.decideCtx
	r.mu.Unlock()
	if dctx == nil {
		dctx = ctx
	}
	r.ensurePlan(dctx, gen, why)
	return false
}

func (r *Runtime) finishPlan() {
	r.mu.Lock()
	plan := r.plan
	skills := r.skills
	r.mu.Unlock()
	if skills != nil && len(plan.Steps) > 0 {
		_ = skills.Save(plan)
	}
}

// SetVideoOK marks that the current provider accepts a short video clip.
func (r *Runtime) SetVideoOK(ok bool) {
	r.mu.Lock()
	r.videoOK = ok
	r.mu.Unlock()
}

func (r *Runtime) emitStopped(sid, reason string, st Status) {
	if r.onEvent == nil {
		return
	}
	cp := st
	r.onEvent(UIEvent{Type: "stopped", SessionID: sid, Status: &cp, Reason: reason, Text: "Pilot остановлен"})
}
