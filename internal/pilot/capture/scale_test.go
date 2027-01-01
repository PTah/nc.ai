package capture

import (
	"testing"

	"notcursor.ai/app/internal/pilot/spec"
)

func TestModelToScreenSecondMonitor(t *testing.T) {
	f := spec.Frame{
		NativeW: 1920, NativeH: 1080,
		ModelW: 1280, ModelH: 720,
		OriginX: 1920, OriginY: 0,
	}
	sx, sy := ModelToScreen(f, 640, 360)
	if sx != 2880 || sy != 540 {
		t.Fatalf("got %d,%d want 2880,540", sx, sy)
	}
}

func TestDownscaleKeepsBGRAAndAspect(t *testing.T) {
	src := spec.Frame{NativeW: 200, NativeH: 100, Pix: make([]byte, 200*100*4)}
	for i := 0; i < len(src.Pix); i += 4 {
		src.Pix[i+2] = 200
		src.Pix[i+3] = 255
	}
	out := Downscale(src, 100)
	if out.ModelW != 100 || out.ModelH != 50 {
		t.Fatalf("size %dx%d", out.ModelW, out.ModelH)
	}
	if len(out.Pix) != 100*50*4 {
		t.Fatalf("pix %d", len(out.Pix))
	}
	if out.Black {
		t.Fatal("colored frame marked black")
	}
}

func TestRingOverwritesAndTracksBlack(t *testing.T) {
	r := NewRing(2)
	live := spec.Frame{NativeW: 2, NativeH: 2, ModelW: 2, ModelH: 2, Pix: []byte{1, 2, 3, 4, 1, 2, 3, 4, 1, 2, 3, 4, 1, 2, 3, 4}}
	black := live
	black.Black = true
	r.Push(live)
	r.Push(black)
	r.Push(black)
	got, ok := r.Latest()
	if !ok || got.Seq != 3 || !got.Black {
		t.Fatalf("latest %+v ok=%v", got.Meta(), ok)
	}
	if r.BlackStreak() != 2 {
		t.Fatalf("streak %d", r.BlackStreak())
	}
	if n := r.LatestN(8); len(n) != 2 {
		t.Fatalf("cap %d", len(n))
	}
}
