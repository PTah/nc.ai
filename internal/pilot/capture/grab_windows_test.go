//go:build windows

package capture

import (
	"testing"

	"notcursor.ai/app/internal/pilot/spec"
)

func TestOSGrabDesktopNotEmpty(t *testing.T) {
	f, err := OSCapturer{}.Grab(spec.Target{Kind: spec.TargetDesktop})
	if err != nil {
		t.Fatal(err)
	}
	if f.NativeW < 2 || f.NativeH < 2 || len(f.Pix) != f.NativeW*f.NativeH*4 {
		t.Fatalf("bad frame %dx%d pix=%d", f.NativeW, f.NativeH, len(f.Pix))
	}
	if f.Black {
		t.Fatal("desktop frame is black")
	}
	model := Downscale(f, 320)
	if model.ModelW == 0 || len(model.Pix) == 0 {
		t.Fatal("downscale failed")
	}
}
