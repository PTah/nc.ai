package policy

import (
	"context"
	"testing"

	"notcursor.ai/app/internal/llm"
	"notcursor.ai/app/internal/pilot/spec"
)

type fakeChat struct {
	replies []string
	n       int
	sawImg  bool
}

func (f *fakeChat) ChatCompletion(_ context.Context, req *llm.ChatRequest) (*llm.ChatResponse, error) {
	for _, m := range req.Messages {
		if m.HasImages() {
			f.sawImg = true
		}
	}
	text := "мусор"
	if f.n < len(f.replies) {
		text = f.replies[f.n]
	}
	f.n++
	return &llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Content: text}}}}, nil
}

func TestVLMRetriesBadJSONThenParses(t *testing.T) {
	chat := &fakeChat{replies: []string{"не json", `{"intent":"клик","actions":[{"kind":"click","x":2,"y":3}]}`}}
	v := &VLM{Chat: chat, Model: "vision"}
	pix := make([]byte, 8*6*4)
	for i := 3; i < len(pix); i += 4 {
		pix[i] = 255
	}
	dec, err := v.Decide(context.Background(), spec.Observation{
		Mode:  spec.ModeUI,
		Goal:  "нажми",
		Frame: spec.Frame{ModelW: 8, ModelH: 6, NativeW: 8, NativeH: 6, Pix: pix, Seq: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !chat.sawImg {
		t.Fatal("vlm must send a still")
	}
	if dec.Intent != "клик" || len(dec.Actions) != 1 || dec.Actions[0].X != 2 {
		t.Fatalf("%+v", dec)
	}
}
