package policy

import (
	"context"
	"testing"

	"notcursor.ai/app/internal/llm"
	"notcursor.ai/app/internal/pilot/spec"
)

type videoChat struct {
	sawVideo bool
	reply    string
}

func (v *videoChat) ChatCompletion(_ context.Context, req *llm.ChatRequest) (*llm.ChatResponse, error) {
	for _, m := range req.Messages {
		if m.HasVideo() {
			v.sawVideo = true
		}
	}
	return &llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Content: v.reply}}}}, nil
}

func TestStreamSendsVideoWhenEnabled(t *testing.T) {
	chat := &videoChat{reply: `{"intent":"иду","actions":[{"kind":"hold","key":"key_w"}]}`}
	s := &Stream{Chat: chat, Model: "vision", Video: true}
	pix := make([]byte, 8*6*4)
	for i := 3; i < len(pix); i += 4 {
		pix[i] = 255
	}
	dec, err := s.Decide(context.Background(), spec.Observation{
		Mode:  spec.ModeRealtime,
		Goal:  "вперёд",
		Frame: spec.Frame{ModelW: 8, ModelH: 6, Pix: pix},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !chat.sawVideo {
		t.Fatal("stream must send a video clip")
	}
	if len(dec.Actions) != 1 || dec.Actions[0].Kind != "hold" {
		t.Fatalf("%+v", dec)
	}
}

func TestStreamFallsBackWithoutVideoAPI(t *testing.T) {
	chat := &fakeChat{replies: []string{`{"intent":"клик","actions":[{"kind":"noop"}]}`}}
	s := &Stream{Chat: chat, Model: "vision", Video: false, Fallback: &VLM{Chat: chat, Model: "vision"}}
	pix := make([]byte, 8*6*4)
	for i := 3; i < len(pix); i += 4 {
		pix[i] = 255
	}
	_, err := s.Decide(context.Background(), spec.Observation{
		Mode:  spec.ModeRealtime,
		Frame: spec.Frame{ModelW: 8, ModelH: 6, Pix: pix},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !chat.sawImg {
		t.Fatal("fallback must send a still")
	}
}
