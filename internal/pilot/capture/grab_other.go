// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:55:40
//go:build !windows

package capture

import (
	"fmt"

	"notcursor.ai/app/internal/pilot/spec"
)

func grab(spec.Target) (spec.Frame, error) {
	return spec.Frame{}, fmt.Errorf("захват экрана на этой ОС ещё не подключён")
}

func focus(spec.Target) error { return nil }

func IsFocused(spec.Target) bool { return true }
