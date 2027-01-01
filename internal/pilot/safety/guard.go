package safety

import "notcursor.ai/app/internal/pilot/spec"

// Guard checks start conditions and owns the kill switch.
type Guard interface {
	Permissions() spec.Permissions
	AllowStart(t spec.Target, mode spec.Mode) error
	StartWatch(onStop func(reason string), onTakeover func()) error
	StopWatch()
	ReleaseAllSafe(release func() error)
}

// OSGuard is the platform safety backend.
type OSGuard struct {
	stopWatch func()
}

func NewOSGuard() *OSGuard { return &OSGuard{} }

func (g *OSGuard) Permissions() spec.Permissions { return permissions() }

func (g *OSGuard) AllowStart(t spec.Target, mode spec.Mode) error {
	p := g.Permissions()
	if !p.CaptureOK || !p.InputOK {
		msg := p.Detail
		if msg == "" {
			msg = "нет разрешения на захват экрана или ввод"
		}
		return &spec.Error{Code: spec.ErrNoPermission, Msg: msg}
	}
	if mode == spec.ModeRealtime && t.Kind == spec.TargetDesktop {
		return &spec.Error{Code: spec.ErrBadTarget, Msg: "в realtime нельзя цель «весь стол»"}
	}
	return nil
}

func (g *OSGuard) StartWatch(onStop func(reason string), onTakeover func()) error {
	g.StopWatch()
	stop, err := startWatch(onStop, onTakeover)
	if err != nil {
		return err
	}
	g.stopWatch = stop
	return nil
}

func (g *OSGuard) StopWatch() {
	if g.stopWatch != nil {
		g.stopWatch()
		g.stopWatch = nil
	}
}

func (g *OSGuard) ReleaseAllSafe(release func() error) {
	if release != nil {
		_ = release()
	}
}
