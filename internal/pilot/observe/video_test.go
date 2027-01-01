package observe

import (
	"bytes"
	"testing"

	"notcursor.ai/app/internal/pilot/spec"
)

func TestVideoMJPEGWritesRIFF(t *testing.T) {
	pix := make([]byte, 8*6*4)
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+1], pix[i+2], pix[i+3] = 10, 20, 30, 255
	}
	obs := spec.Observation{
		Mode:  spec.ModeRealtime,
		Frame: spec.Frame{ModelW: 8, ModelH: 6, Pix: pix},
	}
	raw, err := VideoMJPEG(obs)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(raw, []byte("RIFF")) || !bytes.Contains(raw, []byte("AVI ")) {
		t.Fatalf("not avi: %q", raw[:min(12, len(raw))])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
