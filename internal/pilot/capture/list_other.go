//go:build !windows

package capture

import "notcursor.ai/app/internal/pilot/spec"

func listWindows() []spec.WindowInfo   { return nil }
func listMonitors() []spec.MonitorInfo { return nil }
