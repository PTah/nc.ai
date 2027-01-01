package pilot

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"notcursor.ai/app/internal/pilot/capture"
	"notcursor.ai/app/internal/pilot/overlay"
)

type fakeLister struct {
	wins []WindowInfo
}

func (f fakeLister) ListWindows() []WindowInfo   { return f.wins }
func (f fakeLister) ListMonitors() []MonitorInfo { return nil }
func (f fakeLister) FindWindow(id string) (WindowInfo, bool) {
	for _, w := range f.wins {
		if w.WindowID == id {
			return w, true
		}
	}
	return WindowInfo{}, false
}

type fakeCap struct {
	fakeLister
	mu    sync.Mutex
	black bool
	gone  bool
}

func (f *fakeCap) Grab(t Target) (Frame, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.gone {
		return Frame{}, errf(ErrBadTarget, "окно закрыто")
	}
	pix := make([]byte, 16*12*4)
	if !f.black {
		for i := 0; i < len(pix); i += 4 {
			pix[i], pix[i+1], pix[i+2], pix[i+3] = 40, 80, 120, 255
		}
	}
	return Frame{Target: t, NativeW: 16, NativeH: 12, DPI: 96, OriginX: 100, OriginY: 200, Pix: pix, Black: f.black}, nil
}
func (f *fakeCap) Focus(Target) error { return nil }
func (f *fakeCap) setBlack(v bool) {
	f.mu.Lock()
	f.black = v
	f.mu.Unlock()
}

type fakeInject struct {
	mu       sync.Mutex
	releases int
}

func (f *fakeInject) ReleaseAll() error {
	f.mu.Lock()
	f.releases++
	f.mu.Unlock()
	return nil
}
func (f *fakeInject) HeldKeys() []string    { return nil }
func (f *fakeInject) HeldButtons() []string { return nil }
func (f *fakeInject) Apply(Op) error        { return nil }
func (f *fakeInject) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.releases
}

type fakeGuard struct{}

func (fakeGuard) Permissions() Permissions {
	return Permissions{CaptureOK: true, InputOK: true}
}
func (fakeGuard) AllowStart(Target, Mode) error         { return nil }
func (fakeGuard) StartWatch(func(string), func()) error { return nil }
func (fakeGuard) StopWatch()                            {}
func (fakeGuard) ReleaseAllSafe(release func() error) {
	if release != nil {
		_ = release()
	}
}

type recHUD struct {
	shown atomic.Bool
	text  atomic.Value
}

func (h *recHUD) Show(text string) error {
	h.shown.Store(true)
	h.text.Store(text)
	return nil
}
func (h *recHUD) Update(text string) { h.text.Store(text) }
func (h *recHUD) Hide()              { h.shown.Store(false) }

func testRuntime(t *testing.T, inj *fakeInject, hud overlay.HUD) *Runtime {
	t.Helper()
	if hud == nil {
		hud = overlay.Nop()
	}
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "Notepad"}}}}}
	return NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     inj,
		Guard:        fakeGuard{},
		HUD:          hud,
		ForceSupport: true,
		CaptureEvery: 30 * time.Millisecond,
		ModelWidth:   16,
	})
}

func TestStartRequiresEnabled(t *testing.T) {
	r := NewWithDeps(Deps{
		Enabled:      func() bool { return false },
		Lister:       fakeLister{},
		Capturer:     &fakeCap{},
		Injector:     &fakeInject{},
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
	})
	_, err := r.Start(context.Background(), StartRequest{Target: Target{WindowID: "aa"}})
	if err == nil {
		t.Fatal("expected disabled")
	}
	pe, ok := err.(*Error)
	if !ok || pe.Code != ErrDisabled {
		t.Fatalf("got %v", err)
	}
}

func TestStartStopReleaseAll(t *testing.T) {
	inj := &fakeInject{}
	hud := &recHUD{}
	r := testRuntime(t, inj, hud)
	st, err := r.Start(context.Background(), StartRequest{
		Mode:   ModeUI,
		Goal:   "тест",
		Target: Target{Kind: TargetWindow, WindowID: "aa"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if st.State != StateRunning {
		t.Fatalf("state %s", st.State)
	}
	if !hud.shown.Load() {
		t.Fatal("HUD must be visible")
	}
	_, err = r.Start(context.Background(), StartRequest{Target: Target{WindowID: "aa"}})
	if err == nil {
		t.Fatal("second start must be busy")
	}
	before := inj.count()
	st = r.Stop("test")
	if st.State != StateIdle {
		t.Fatalf("after stop %s", st.State)
	}
	if inj.count() <= before {
		t.Fatal("Stop must ReleaseAll")
	}
	if hud.shown.Load() {
		t.Fatal("HUD must hide")
	}
}

func TestPauseClearsAndStopFromIdleReleases(t *testing.T) {
	inj := &fakeInject{}
	r := testRuntime(t, inj, overlay.Nop())
	_, err := r.Start(context.Background(), StartRequest{Target: Target{WindowID: "aa"}})
	if err != nil {
		t.Fatal(err)
	}
	st := r.Pause(PauseUser)
	if st.State != StatePaused {
		t.Fatalf("state %s", st.State)
	}
	r.Stop("test")
	n := inj.count()
	r.Stop("again")
	if inj.count() <= n {
		t.Fatal("idle Stop still ReleaseAll")
	}
}

func TestDesktopRejectedInRealtime(t *testing.T) {
	inj := &fakeInject{}
	r := testRuntime(t, inj, overlay.Nop())
	_, err := r.Start(context.Background(), StartRequest{
		Mode:   ModeRealtime,
		Target: Target{Kind: TargetDesktop},
	})
	if err == nil {
		t.Fatal("expected bad target")
	}
}

func TestEventsHaveNoPreviewFrames(t *testing.T) {
	inj := &fakeInject{}
	var mu sync.Mutex
	var evs []UIEvent
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "N"}}}}}
	r := NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     inj,
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
		CaptureEvery: 30 * time.Millisecond,
		ModelWidth:   16,
		OnEvent: func(e UIEvent) {
			mu.Lock()
			evs = append(evs, e)
			mu.Unlock()
		},
	})
	_, err := r.Start(context.Background(), StartRequest{Target: Target{WindowID: "aa"}})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(80 * time.Millisecond)
	r.Stop("test")
	mu.Lock()
	defer mu.Unlock()
	if len(evs) == 0 {
		t.Fatal("expected events")
	}
	for _, e := range evs {
		if e.Preview != "" && !strings.HasPrefix(e.Preview, "data:image/jpeg;base64,") {
			t.Fatalf("preview must be jpeg data URL, got %q", e.Preview[:min(40, len(e.Preview))])
		}
		if e.Status != nil && e.Status.Frame.ModelW > 0 && len(e.Preview) > 200_000 {
			t.Fatal("preview too large; full frame must not go to UI")
		}
	}
}

func TestBlackFramesPause(t *testing.T) {
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "N"}}}}}
	r := NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     &fakeInject{},
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
		CaptureEvery: 20 * time.Millisecond,
		ModelWidth:   16,
	})
	_, err := r.Start(context.Background(), StartRequest{Target: Target{WindowID: "aa"}})
	if err != nil {
		t.Fatal(err)
	}
	cap.setBlack(true)
	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) {
		st := r.Status()
		if st.State == StatePaused && st.PauseReason == PauseBlackFrame {
			r.Stop("test")
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	st := r.Status()
	r.Stop("test")
	t.Fatalf("expected black_frame pause, got %s/%s", st.State, st.PauseReason)
}

type recInject struct {
	fakeInject
	mu    sync.Mutex
	ops   []Op
	times []time.Time
	held  []string
}

func (r *recInject) Apply(op Op) error {
	r.mu.Lock()
	r.ops = append(r.ops, op)
	r.times = append(r.times, time.Now())
	switch op.Kind {
	case OpKeyDown:
		r.held = append(r.held, op.Key)
	case OpKeyUp:
		out := r.held[:0]
		for _, k := range r.held {
			if k != op.Key {
				out = append(out, k)
			}
		}
		r.held = out
	case OpReleaseAll:
		r.held = nil
	}
	r.mu.Unlock()
	return nil
}
func (r *recInject) HeldKeys() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.held...)
}
func (r *recInject) ReleaseAll() error {
	r.mu.Lock()
	r.releases++
	r.held = nil
	r.mu.Unlock()
	return nil
}
func (r *recInject) snapshot() []Op {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Op(nil), r.ops...)
}
func (r *recInject) snapshotTimed() ([]Op, []time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Op(nil), r.ops...), append([]time.Time(nil), r.times...)
}

func TestScriptClickThenType(t *testing.T) {
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "N"}}}}}
	inj := &recInject{}
	rt := NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     inj,
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
		CaptureEvery: 30 * time.Millisecond,
		ModelWidth:   16,
	})
	rt.SetScript([]Decision{{
		Intent: "клик и текст",
		Actions: []Intent{
			{Kind: "click", X: 4, Y: 5},
			{Kind: "type", Text: "ok"},
		},
	}})
	_, err := rt.Start(context.Background(), StartRequest{
		Mode:   ModeUI,
		Policy: "script",
		Target: Target{Kind: TargetWindow, WindowID: "aa"},
	})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		ops := inj.snapshot()
		var sawAbs, sawType bool
		for _, op := range ops {
			if op.Kind == OpMouseAbs && op.X == 104 && op.Y == 205 {
				sawAbs = true
			}
			if op.Kind == OpType && op.Text == "ok" {
				sawType = true
			}
		}
		if sawAbs && sawType {
			rt.Stop("test")
			return
		}
		if rt.Status().State == StateIdle && len(ops) > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	ops := inj.snapshot()
	rt.Stop("test")
	t.Fatalf("script did not click+type: %+v", ops)
}

func TestPauseClearsQueue(t *testing.T) {
	inj := &recInject{}
	rt := testRuntime(t, &inj.fakeInject, overlay.Nop())
	rt.inject = inj
	_, err := rt.Start(context.Background(), StartRequest{Target: Target{WindowID: "aa"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Act(Intent{Kind: "wait", HoldMs: 400}); err != nil {
		t.Fatal(err)
	}
	rt.Pause(PauseUser)
	time.Sleep(80 * time.Millisecond)
	if n := len(inj.snapshot()); n != 0 {
		rt.Stop("test")
		t.Fatalf("pause must drop queue, applied %d", n)
	}
	rt.Stop("test")
}

type stubPolicy struct {
	n int
}

func (s *stubPolicy) Name() string { return "vlm" }
func (s *stubPolicy) Decide(context.Context, Observation) (Decision, error) {
	s.n++
	if s.n == 1 {
		return Decision{Intent: "клик", Actions: []Intent{{Kind: "click", X: 4, Y: 5}}}, nil
	}
	return Decision{Intent: "готово", Done: true}, nil
}

func TestVLMPolicyClicksThenDone(t *testing.T) {
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "N"}}}}}
	inj := &recInject{}
	rt := NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     inj,
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
		CaptureEvery: 30 * time.Millisecond,
		ModelWidth:   16,
		Policy:       &stubPolicy{},
	})
	_, err := rt.Start(context.Background(), StartRequest{
		Mode:   ModeUI,
		Goal:   "нажми",
		Policy: "vlm",
		Target: Target{Kind: TargetWindow, WindowID: "aa"},
	})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if rt.Status().State == StateIdle {
			ops := inj.snapshot()
			for _, op := range ops {
				if op.Kind == OpMouseAbs && op.X == 104 && op.Y == 205 {
					return
				}
			}
			t.Fatalf("vlm stopped without click: %+v", ops)
		}
		time.Sleep(20 * time.Millisecond)
	}
	rt.Stop("test")
	t.Fatal("vlm policy did not finish")
}

func TestVLMRequiresVision(t *testing.T) {
	rt := testRuntime(t, &fakeInject{}, overlay.Nop())
	_, err := rt.Start(context.Background(), StartRequest{
		Policy: "vlm",
		Target: Target{WindowID: "aa"},
	})
	if err == nil {
		t.Fatal("expected need vision")
	}
}

func TestRealtimeHoldSurvivesUntilRelease(t *testing.T) {
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "Game"}}}}}
	inj := &recInject{}
	rt := NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     inj,
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
		CaptureEvery: 30 * time.Millisecond,
		ModelWidth:   16,
	})
	_, err := rt.Start(context.Background(), StartRequest{
		Mode:   ModeRealtime,
		Target: Target{Kind: TargetWindow, WindowID: "aa"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Act(Intent{Kind: "hold", Key: "key_w"}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(500 * time.Millisecond)
	held := false
	for time.Now().Before(deadline) {
		for _, k := range inj.HeldKeys() {
			if k == "key_w" {
				held = true
			}
		}
		if held {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !held {
		rt.Stop("test")
		t.Fatal("hold must keep key_w down")
	}
	if err := rt.Act(Intent{Kind: "release", Key: "key_w"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond)
	rt.Stop("test")
	if len(inj.HeldKeys()) != 0 {
		t.Fatal("stop must release hold")
	}
}

type slowNoopPolicy struct{}

func (slowNoopPolicy) Name() string { return "vlm" }
func (slowNoopPolicy) Decide(context.Context, Observation) (Decision, error) {
	time.Sleep(250 * time.Millisecond)
	return Decision{Intent: "держу", Actions: []Intent{{Kind: "noop"}}}, nil
}

func TestHoldSurvivesSlowDecide(t *testing.T) {
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "Game"}}}}}
	inj := &recInject{}
	rt := NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     inj,
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
		CaptureEvery: 30 * time.Millisecond,
		ModelWidth:   16,
		Policy:       slowNoopPolicy{},
	})
	_, err := rt.Start(context.Background(), StartRequest{
		Mode:   ModeRealtime,
		Policy: "vlm",
		Target: Target{Kind: TargetWindow, WindowID: "aa"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Act(Intent{Kind: "hold", Key: "key_w"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(80 * time.Millisecond)
	held := false
	for _, k := range inj.HeldKeys() {
		if k == "key_w" {
			held = true
		}
	}
	if !held {
		rt.Stop("test")
		t.Fatal("hold must stay down while Policy decides")
	}
	time.Sleep(300 * time.Millisecond)
	held = false
	for _, k := range inj.HeldKeys() {
		if k == "key_w" {
			held = true
		}
	}
	rt.Stop("test")
	if !held {
		t.Fatal("hold released while Decide was running")
	}
}

func TestRealtimeAbsAfterLookPauses(t *testing.T) {
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "Game"}}}}}
	inj := &recInject{}
	rt := NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     inj,
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
		CaptureEvery: 30 * time.Millisecond,
		ModelWidth:   16,
	})
	_, err := rt.Start(context.Background(), StartRequest{
		Mode:   ModeRealtime,
		Target: Target{Kind: TargetWindow, WindowID: "aa"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Act(Intent{Kind: "look", DX: 8, DY: 0}); err != nil {
		t.Fatal(err)
	}
	if err := rt.Act(Intent{Kind: "click", X: 4, Y: 5}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(800 * time.Millisecond)
	var sawRel, sawAbs bool
	var relAt, absAt time.Time
	for time.Now().Before(deadline) {
		ops, times := inj.snapshotTimed()
		for i, op := range ops {
			if op.Kind == OpMouseRel && !sawRel {
				sawRel = true
				relAt = times[i]
			}
			if op.Kind == OpMouseAbs && sawRel && !sawAbs {
				sawAbs = true
				absAt = times[i]
			}
		}
		if sawRel && sawAbs {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	rt.Stop("test")
	if !sawRel || !sawAbs {
		t.Fatal("expected look then hud click")
	}
	if absAt.Sub(relAt) < 30*time.Millisecond {
		t.Fatalf("abs click must wait after look, gap %s", absAt.Sub(relAt))
	}
}

type timeoutPolicy struct{}

func (timeoutPolicy) Name() string { return "vlm" }
func (timeoutPolicy) Decide(context.Context, Observation) (Decision, error) {
	return Decision{}, context.DeadlineExceeded
}

func TestRealtimeTimeoutKeepsHold(t *testing.T) {
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "Game"}}}}}
	inj := &recInject{}
	rt := NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     inj,
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
		CaptureEvery: 30 * time.Millisecond,
		ModelWidth:   16,
		Policy:       timeoutPolicy{},
	})
	_, err := rt.Start(context.Background(), StartRequest{
		Mode:   ModeRealtime,
		Policy: "vlm",
		Goal:   "вперёд",
		Target: Target{Kind: TargetWindow, WindowID: "aa"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Act(Intent{Kind: "hold", Key: "key_w"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(120 * time.Millisecond)
	held := false
	for _, k := range inj.HeldKeys() {
		if k == "key_w" {
			held = true
		}
	}
	st := rt.Status()
	rt.Stop("test")
	if !held {
		t.Fatal("timeout must keep hold")
	}
	if st.State != StateRunning && st.State != StatePaused {
		t.Fatalf("state %s", st.State)
	}
}

func TestControllerPolicyStartsInRealtime(t *testing.T) {
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "Game"}}}}}
	inj := &recInject{}
	rt := NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     inj,
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
		CaptureEvery: 30 * time.Millisecond,
		ModelWidth:   16,
	})
	st, err := rt.Start(context.Background(), StartRequest{
		Mode:   ModeRealtime,
		Policy: "controller",
		Goal:   "дойди до маркера",
		Target: Target{Kind: TargetWindow, WindowID: "aa"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if st.Policy != "controller" {
		rt.Stop("test")
		t.Fatalf("policy %s", st.Policy)
	}
	time.Sleep(80 * time.Millisecond)
	ops := inj.snapshot()
	rt.Stop("test")
	if len(ops) == 0 {
		t.Fatal("controller must emit input")
	}
}

func TestSwitchMovesBetweenWindows(t *testing.T) {
	inj := &fakeInject{}
	cap := &fakeCap{fakeLister: fakeLister{wins: []WindowInfo{
		{Target: Target{Kind: TargetWindow, WindowID: "aa", Title: "Elite", MonitorID: "m1"}},
		{Target: Target{Kind: TargetWindow, WindowID: "bb", Title: "EDHub Summary", Exe: "EDHub.exe", MonitorID: "m2"}},
	}}}
	r := NewWithDeps(Deps{
		Enabled:      func() bool { return true },
		Lister:       cap,
		Capturer:     cap,
		Injector:     inj,
		Guard:        fakeGuard{},
		HUD:          overlay.Nop(),
		ForceSupport: true,
		CaptureEvery: 30 * time.Millisecond,
		ModelWidth:   16,
	})
	_, err := r.Start(context.Background(), StartRequest{
		Mode:   ModeUI,
		Goal:   "скопируй систему",
		Target: Target{Kind: TargetWindow, WindowID: "aa"},
	})
	if err != nil {
		t.Fatal(err)
	}
	before := inj.count()
	st, err := r.Switch(Intent{Kind: "switch", Title: "EDHub"})
	if err != nil {
		t.Fatal(err)
	}
	if st.Target.WindowID != "bb" {
		t.Fatalf("target %+v", st.Target)
	}
	if inj.count() <= before {
		t.Fatal("switch must release held input")
	}
	obs := r.observation()
	if len(obs.Windows) != 2 {
		t.Fatalf("windows %d", len(obs.Windows))
	}
	r.Stop("test")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var _ capture.Lister = fakeLister{}
