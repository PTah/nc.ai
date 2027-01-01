package pilot

import "notcursor.ai/app/internal/pilot/spec"

type Mode = spec.Mode
type TargetKind = spec.TargetKind
type Target = spec.Target
type Rect = spec.Rect
type WindowInfo = spec.WindowInfo
type MonitorInfo = spec.MonitorInfo
type FrameMeta = spec.FrameMeta
type Frame = spec.Frame
type Still = spec.Still
type Permissions = spec.Permissions
type StartRequest = spec.StartRequest
type Status = spec.Status
type UIEvent = spec.UIEvent
type Error = spec.Error
type Observation = spec.Observation
type Intent = spec.Intent
type Decision = spec.Decision
type Op = spec.Op
type OpKind = spec.OpKind

const (
	OpKeyDown    = spec.OpKeyDown
	OpKeyUp      = spec.OpKeyUp
	OpMouseAbs   = spec.OpMouseAbs
	OpMouseRel   = spec.OpMouseRel
	OpMouseBtn   = spec.OpMouseBtn
	OpWheel      = spec.OpWheel
	OpType       = spec.OpType
	OpWait       = spec.OpWait
	OpReleaseAll = spec.OpReleaseAll
	OpFocus      = spec.OpFocus
)

const (
	ModeUI       = spec.ModeUI
	ModeRealtime = spec.ModeRealtime

	TargetWindow  = spec.TargetWindow
	TargetMonitor = spec.TargetMonitor
	TargetDesktop = spec.TargetDesktop

	StateIdle     = spec.StateIdle
	StateArming   = spec.StateArming
	StateRunning  = spec.StateRunning
	StatePaused   = spec.StatePaused
	StateStopping = spec.StateStopping

	PauseUser       = spec.PauseUser
	PauseTakeover   = spec.PauseTakeover
	PauseFocusLost  = spec.PauseFocusLost
	PauseConfirm    = spec.PauseConfirm
	PauseBlackFrame = spec.PauseBlackFrame
	PauseTargetLost = spec.PauseTargetLost

	ErrDisabled     = spec.ErrDisabled
	ErrUnsupported  = spec.ErrUnsupported
	ErrBusy         = spec.ErrBusy
	ErrNeedVision   = spec.ErrNeedVision
	ErrNoPermission = spec.ErrNoPermission
	ErrBadTarget    = spec.ErrBadTarget
	ErrBlackFrame   = spec.ErrBlackFrame
	ErrFocus        = spec.ErrFocus
	ErrBadIntent    = spec.ErrBadIntent
	ErrPolicy       = spec.ErrPolicy
	ErrStopped      = spec.ErrStopped
	ErrBadMode      = spec.ErrBadMode
)

func errf(code, format string, args ...any) *Error {
	return spec.Errorf(code, format, args...)
}
