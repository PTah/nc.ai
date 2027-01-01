package policy

import (
	"context"
	"fmt"

	"notcursor.ai/app/internal/llm"
	"notcursor.ai/app/internal/pilot/observe"
	"notcursor.ai/app/internal/pilot/spec"
)

// Stream is P6: send a short MJPEG clip when the provider accepts video.
// Without a video API it falls back to burst stills, then the same Decision JSON.
type Stream struct {
	Chat     Chatter
	Model    string
	Video    bool
	Fallback Policy
}

func (s *Stream) Name() string { return "stream" }

func (s *Stream) Decide(ctx context.Context, obs spec.Observation) (spec.Decision, error) {
	if s != nil && s.Video && s.Chat != nil {
		return s.decideVideo(ctx, obs)
	}
	if s != nil && s.Fallback != nil {
		return s.Fallback.Decide(ctx, obs)
	}
	if s != nil && s.Chat != nil {
		v := &VLM{Chat: s.Chat, Model: s.Model}
		return v.Decide(ctx, obs)
	}
	return spec.Decision{}, fmt.Errorf("нет stream-провайдера")
}

func (s *Stream) decideVideo(ctx context.Context, obs spec.Observation) (spec.Decision, error) {
	clip, err := observe.VideoDataURL(obs)
	if err != nil {
		return spec.Decision{}, err
	}
	if clip == "" {
		return spec.Decision{}, fmt.Errorf("нет кадров для потока")
	}
	temp := 0.1
	maxTok := 800
	req := &llm.ChatRequest{
		Model:       s.Model,
		Temperature: &temp,
		MaxTokens:   &maxTok,
		Messages: []llm.Message{
			{Role: "system", Content: vlmSystem + " Realtime: hold, look, release, click. The user message includes a short video clip of the last frames."},
			llm.UserVideo(vlmPrompt(obs), clip),
		},
	}
	resp, err := s.Chat.ChatCompletion(ctx, req)
	if err != nil {
		if s.Fallback != nil {
			return s.Fallback.Decide(ctx, obs)
		}
		return spec.Decision{}, err
	}
	dec, err := ParseDecision(choiceText(resp), obs.Frame)
	if err == nil {
		return dec, nil
	}
	if s.Fallback != nil {
		return s.Fallback.Decide(ctx, obs)
	}
	return spec.Decision{}, err
}
