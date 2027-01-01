//go:build windows

package safety

import "testing"

func TestWatchStartStop(t *testing.T) {
	g := NewOSGuard()
	if err := g.StartWatch(func(string) {}, func() {}); err != nil {
		t.Fatal(err)
	}
	g.StopWatch()
}
