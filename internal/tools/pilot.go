package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"notcursor.ai/app/internal/llm"
)

// PilotBridge is the Agent-facing Pilot API. Clicks stay inside Pilot.
type PilotBridge struct {
	Enabled func() bool
	Start   func(ctx context.Context, goal, mode, windowTitle string, pid int) (string, error)
	Stop    func() (string, error)
	Status  func() (string, error)
}

func PilotToolSpecs() []llm.ToolSpec {
	return []llm.ToolSpec{
		fn("pilot_start", "Start Pilot screen control. Do not invent click coordinates or SendKeys. Pass goal and mode ui|realtime. If the window is unknown, omit window_title and the tool returns the window list — ask the user which one.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"goal":         map[string]any{"type": "string"},
				"mode":         map[string]any{"type": "string", "description": "ui or realtime"},
				"window_title": map[string]any{"type": "string"},
				"pid":          map[string]any{"type": "integer"},
			},
			"required": []string{"goal"},
		}),
		fn("pilot_stop", "Stop the Pilot session and release keys/mouse.", map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}),
		fn("pilot_status", "Return the current Pilot session status JSON. No screenshots.", map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}),
	}
}

func WithPilotTools(specs []llm.ToolSpec) []llm.ToolSpec {
	return append(specs, PilotToolSpecs()...)
}

func (r *Registry) pilotEnabled() bool {
	return r != nil && r.Pilot.Enabled != nil && r.Pilot.Enabled()
}

func (r *Registry) execPilot(ctx context.Context, name string, args map[string]any) (string, error) {
	if !r.pilotEnabled() {
		return "", fmt.Errorf("pilot is disabled in settings")
	}
	switch name {
	case "pilot_status":
		if r.Pilot.Status == nil {
			return "", fmt.Errorf("pilot is not available")
		}
		return r.Pilot.Status()
	case "pilot_stop":
		if r.Pilot.Stop == nil {
			return "", fmt.Errorf("pilot is not available")
		}
		return r.Pilot.Stop()
	case "pilot_start":
		if r.PlanMode {
			return "", fmt.Errorf("plan mode: pilot_start is disabled")
		}
		if r.Pilot.Start == nil {
			return "", fmt.Errorf("pilot is not available")
		}
		goal, _ := args["goal"].(string)
		mode, _ := args["mode"].(string)
		title, _ := args["window_title"].(string)
		pid := intArg(args, "pid")
		if strings.TrimSpace(goal) == "" {
			return "", fmt.Errorf("goal is empty")
		}
		return r.Pilot.Start(ctx, goal, mode, title, pid)
	default:
		b, _ := json.Marshal(args)
		return "", fmt.Errorf("unknown pilot tool %s %s", name, b)
	}
}
