//go:build !windows

package safety

import "notcursor.ai/app/internal/pilot/spec"

func permissions() spec.Permissions {
	return spec.Permissions{
		CaptureOK: false,
		InputOK:   false,
		Detail:    "Pilot P0 на этой ОС ещё не подключён",
	}
}

func startWatch(onStop func(string), onTakeover func()) (func(), error) {
	return func() {}, &spec.Error{Code: spec.ErrUnsupported, Msg: "Pilot на этой ОС ещё не подключён"}
}
