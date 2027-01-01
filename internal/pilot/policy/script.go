package policy

import (
	"context"
	"sync"

	"notcursor.ai/app/internal/pilot/spec"
)

// Policy decides the next Pilot step from an observation.
type Policy interface {
	Name() string
	Decide(ctx context.Context, obs spec.Observation) (spec.Decision, error)
}

// Script plays a fixed list of Decision. Empty remainder yields Done.
type Script struct {
	mu    sync.Mutex
	steps []spec.Decision
	i     int
}

func NewScript(steps []spec.Decision) *Script {
	cp := append([]spec.Decision(nil), steps...)
	return &Script{steps: cp}
}

func (s *Script) Name() string { return "script" }

func (s *Script) Set(steps []spec.Decision) {
	s.mu.Lock()
	s.steps = append([]spec.Decision(nil), steps...)
	s.i = 0
	s.mu.Unlock()
}

func (s *Script) Decide(context.Context, spec.Observation) (spec.Decision, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.i >= len(s.steps) {
		return spec.Decision{Intent: "готово", Done: true}, nil
	}
	d := s.steps[s.i]
	s.i++
	return d, nil
}
