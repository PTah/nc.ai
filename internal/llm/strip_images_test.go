package llm

import (
	"strings"
	"testing"
)

func TestStripImages_RemovesImageParts(t *testing.T) {
	m := UserMultimodal("смотри скрин", []string{"data:image/png;base64,aaa"})
	if !m.HasImages() {
		t.Fatal("fixture must have images")
	}
	out, hit := StripImages(m)
	if !hit {
		t.Fatal("expected hit")
	}
	if out.HasImages() || len(out.Parts) != 0 {
		t.Fatalf("images must be gone: parts=%v", out.Parts)
	}
	if !strings.Contains(out.Content, "смотри скрин") || !strings.Contains(out.Content, "[image omitted") {
		t.Fatalf("content=%q", out.Content)
	}
}

func TestStripImages_NoOpWithoutImages(t *testing.T) {
	m := UserText("ping")
	out, hit := StripImages(m)
	if hit {
		t.Fatal("no images → no hit")
	}
	if out.Content != m.Content {
		t.Fatalf("got %q", out.Content)
	}
}

func TestStripImagesAll_Counts(t *testing.T) {
	msgs := []Message{
		UserText("a"),
		UserMultimodal("b", []string{"data:image/png;base64,x"}),
		UserMultimodal("c", []string{"data:image/png;base64,y"}),
	}
	out, n := StripImagesAll(msgs)
	if n != 2 {
		t.Fatalf("n=%d", n)
	}
	if out[0].Content != "a" || out[1].HasImages() || out[2].HasImages() {
		t.Fatalf("bad out: %+v", out)
	}
}
