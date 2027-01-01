package spec

import (
	"fmt"
	"time"
)

// Mode is the session tempo. The HID set is the same in both modes.
type Mode string

const (
	ModeUI       Mode = "ui"
	ModeRealtime Mode = "realtime"
)

// TargetKind selects what the session is bound to.
type TargetKind string

const (
	TargetWindow  TargetKind = "window"
	TargetMonitor TargetKind = "monitor"
	TargetDesktop TargetKind = "desktop"
)

// Session states. Transitions go only through Runtime.
const (
	StateIdle     = "idle"
	StateArming   = "arming"
	StateRunning  = "running"
	StatePaused   = "paused"
	StateStopping = "stopping"
)

// Pause reasons.
const (
	PauseUser       = "user"
	PauseTakeover   = "takeover"
	PauseFocusLost  = "focus_lost"
	PauseConfirm    = "confirm"
	PauseBlackFrame = "black_frame"
	PauseTargetLost = "target_lost"
)

// Stable error codes from the Pilot contract.
const (
	ErrDisabled     = "pilot_disabled"
	ErrUnsupported  = "pilot_unsupported"
	ErrBusy         = "pilot_busy"
	ErrNeedVision   = "pilot_need_vision"
	ErrNoPermission = "pilot_no_permission"
	ErrBadTarget    = "pilot_bad_target"
	ErrBlackFrame   = "pilot_black_frame"
	ErrFocus        = "pilot_focus"
	ErrBadIntent    = "pilot_bad_intent"
	ErrPolicy       = "pilot_policy"
	ErrStopped      = "pilot_stopped"
	ErrBadMode      = "pilot_bad_mode"
)

// Error is a coded Pilot failure. UI shows Msg; logs keep Code.
type Error struct {
	Code string
	Msg  string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Msg == "" {
		return e.Code
	}
	return e.Code + ": " + e.Msg
}

func Errorf(code, format string, args ...any) *Error {
	return &Error{Code: code, Msg: fmt.Sprintf(format, args...)}
}

// Target is the capture/input goal of a session.
type Target struct {
	Kind      TargetKind `json:"kind"`
	WindowID  string     `json:"windowId,omitempty"`
	MonitorID string     `json:"monitorId,omitempty"`
	Title     string     `json:"title,omitempty"`
	PID       int        `json:"pid,omitempty"`
	Exe       string     `json:"exe,omitempty"`
}

// Rect is a virtual-screen rectangle in pixels.
type Rect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// WindowInfo is one visible top-level window.
type WindowInfo struct {
	Target
	Rect       Rect `json:"rect"`
	Minimized  bool `json:"minimized"`
	Foreground bool `json:"foreground"`
}

// MonitorInfo is one display.
type MonitorInfo struct {
	ID      string `json:"id"`
	Rect    Rect   `json:"rect"`
	DPI     int    `json:"dpi"`
	Primary bool   `json:"primary"`
}

const (
	// ModelFrameWidth is the default downscale width for Policy coordinates.
	ModelFrameWidth = 1280
	// PreviewMaxWidth is the UI thumbnail width.
	PreviewMaxWidth = 480
	// BlackFramePause is how many black grabs in a row pause the session.
	BlackFramePause = 3
)

// Frame is one captured surface. Pix is BGRA at model size, never JPEG.
type Frame struct {
	Seq        uint64
	CapturedAt time.Time
	Target     Target

	NativeW, NativeH int
	DPI              int
	ModelW, ModelH   int
	OriginX, OriginY int

	Pix   []byte
	Black bool

	CursorX, CursorY int
	HeldKeys         []string
	HeldBtns         []string
}

// Meta strips pixels so the frame can go to UI and logs.
func (f Frame) Meta() FrameMeta {
	return FrameMeta{
		Seq:              int(f.Seq),
		NativeW:          f.NativeW,
		NativeH:          f.NativeH,
		ModelW:           f.ModelW,
		ModelH:           f.ModelH,
		DPI:              f.DPI,
		Black:            f.Black,
		CapturedAtUnixMs: f.CapturedAt.UnixMilli(),
	}
}

// Still is an encoded image for the model or the UI preview.
type Still struct {
	MIME  string
	Bytes []byte
}

// FrameMeta is safe to send to the UI. Pixel buffers stay in-process.
type FrameMeta struct {
	Seq              int   `json:"seq"`
	NativeW          int   `json:"nativeW"`
	NativeH          int   `json:"nativeH"`
	ModelW           int   `json:"modelW"`
	ModelH           int   `json:"modelH"`
	DPI              int   `json:"dpi"`
	Black            bool  `json:"black"`
	CapturedAtUnixMs int64 `json:"capturedAtUnixMs"`
}

// Permissions reports OS grants needed before a session.
type Permissions struct {
	CaptureOK bool   `json:"captureOk"`
	InputOK   bool   `json:"inputOk"`
	Detail    string `json:"detail,omitempty"`
}

// StartRequest starts one Pilot session.
type StartRequest struct {
	Mode          Mode   `json:"mode"`
	Goal          string `json:"goal"`
	Target        Target `json:"target"`
	Policy        string `json:"policy,omitempty"`
	ChatSessionID string `json:"chatSessionId,omitempty"`
}

// Status is the public session snapshot.
type Status struct {
	State       string    `json:"state"`
	SessionID   string    `json:"sessionId,omitempty"`
	Mode        Mode      `json:"mode,omitempty"`
	Goal        string    `json:"goal,omitempty"`
	Target      Target    `json:"target,omitempty"`
	PauseReason string    `json:"pauseReason,omitempty"`
	Intent      string    `json:"intent,omitempty"`
	HeldKeys    []string  `json:"heldKeys,omitempty"`
	Frame       FrameMeta `json:"frame,omitempty"`
	Policy      string    `json:"policy,omitempty"`
	LastError   string    `json:"lastError,omitempty"`
	Step        int       `json:"step"`
	PlanStep    int       `json:"planStep,omitempty"`
	PlanTotal   int       `json:"planTotal,omitempty"`
	PlanText    string    `json:"planText,omitempty"`
}

// PlanStep is one player action the Pilot must finish before the next.
type PlanStep struct {
	Do     string `json:"do"`
	Expect string `json:"expect"`
}

// Plan is a reusable procedure for one program and one goal.
type Plan struct {
	Exe   string     `json:"exe"`
	Goal  string     `json:"goal"`
	Steps []PlanStep `json:"steps"`
}

// Observation is what Policy sees. Pixels stay in-process.
type Observation struct {
	SessionID  string
	Mode       Mode
	Goal       string
	Target     Target
	Frame      Frame
	Recent     []FrameMeta
	RecentPix  [][]byte
	HeldKeys   []string
	HeldBtns   []string
	FocusOK    bool
	LastIntent string
	LastError  string
	Step       int
	Plan       []PlanStep
	PlanIndex  int

	Windows  []WindowInfo
	Monitors []MonitorInfo
}

// Intent is one Policy action in model coordinates.
type Intent struct {
	ID          string   `json:"id,omitempty"`
	Kind        string   `json:"kind"`
	X           int      `json:"x,omitempty"`
	Y           int      `json:"y,omitempty"`
	X2          int      `json:"x2,omitempty"`
	Y2          int      `json:"y2,omitempty"`
	DX          int      `json:"dx,omitempty"`
	DY          int      `json:"dy,omitempty"`
	Button      string   `json:"button,omitempty"`
	Key         string   `json:"key,omitempty"`
	Keys        []string `json:"keys,omitempty"`
	Text        string   `json:"text,omitempty"`
	HoldMs      int      `json:"holdMs,omitempty"`
	Wheel       int      `json:"wheel,omitempty"`
	ConfirmKind string   `json:"confirmKind,omitempty"`
	Message     string   `json:"message,omitempty"`
	WindowID    string   `json:"windowId,omitempty"`
	MonitorID   string   `json:"monitorId,omitempty"`
	Title       string   `json:"title,omitempty"`
	Exe         string   `json:"exe,omitempty"`
	Surface     string   `json:"surface,omitempty"` // window | monitor | desktop
}

// Decision is one Policy step.
type Decision struct {
	Intent     string   `json:"intent"`
	Actions    []Intent `json:"actions"`
	Done       bool     `json:"done"`
	StepDone   bool     `json:"stepDone,omitempty"`
	Replan     bool     `json:"replan,omitempty"`
	AskUser    string   `json:"askUser,omitempty"`
	Confidence float64  `json:"confidence,omitempty"`
}

// OpKind is a single Input operation.
type OpKind string

const (
	OpKeyDown    OpKind = "key_down"
	OpKeyUp      OpKind = "key_up"
	OpMouseAbs   OpKind = "mouse_abs"
	OpMouseRel   OpKind = "mouse_rel"
	OpMouseBtn   OpKind = "mouse_btn"
	OpWheel      OpKind = "wheel"
	OpType       OpKind = "type"
	OpWait       OpKind = "wait"
	OpReleaseAll OpKind = "release_all"
	OpFocus      OpKind = "focus_target"
)

// Op is executed only by the Input tick. MouseAbs is already in screen pixels.
type Op struct {
	Kind   OpKind
	Key    string
	Button string
	Down   bool
	X, Y   int
	DX, DY int
	Text   string
	Wheel  int
	WaitMs int
	Source string
}

// UIEvent is emitted on the Wails channel pilot:event.
type UIEvent struct {
	Type      string  `json:"type"`
	SessionID string  `json:"sessionId,omitempty"`
	Status    *Status `json:"status,omitempty"`
	Preview   string  `json:"preview,omitempty"`
	Text      string  `json:"text,omitempty"`
	Confirm   string  `json:"confirm,omitempty"`
	Reason    string  `json:"reason,omitempty"`
}
