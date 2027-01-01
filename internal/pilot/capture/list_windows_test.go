//go:build windows

package capture

import "testing"

func TestOSListerSeesWindowsAndMonitors(t *testing.T) {
	l := OSLister{}
	mons := l.ListMonitors()
	if len(mons) == 0 {
		t.Fatal("expected at least one monitor")
	}
	wins := l.ListWindows()
	if len(wins) == 0 {
		t.Fatal("expected at least one visible window")
	}
	seen := map[string]bool{}
	for _, m := range mons {
		seen[m.ID] = true
	}
	for _, w := range wins {
		if w.WindowID == "" || w.Title == "" {
			t.Fatalf("incomplete window: %+v", w)
		}
		if w.MonitorID == "" || !seen[w.MonitorID] {
			t.Fatalf("window without monitor: %+v", w)
		}
	}
}
