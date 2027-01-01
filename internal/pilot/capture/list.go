package capture

import "notcursor.ai/app/internal/pilot/spec"

// Lister enumerates windows and monitors. Capture of frames is P1.
type Lister interface {
	ListWindows() []spec.WindowInfo
	ListMonitors() []spec.MonitorInfo
	FindWindow(id string) (spec.WindowInfo, bool)
}

// OSLister uses the platform backend.
type OSLister struct{}

func (OSLister) ListWindows() []spec.WindowInfo   { return listWindows() }
func (OSLister) ListMonitors() []spec.MonitorInfo { return listMonitors() }

func (OSLister) FindWindow(id string) (spec.WindowInfo, bool) {
	if id == "" {
		return spec.WindowInfo{}, false
	}
	for _, w := range listWindows() {
		if w.WindowID == id {
			return w, true
		}
	}
	return spec.WindowInfo{}, false
}
