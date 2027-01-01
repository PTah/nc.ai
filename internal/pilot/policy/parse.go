package policy

import (
	"encoding/json"
	"fmt"
	"strings"

	"notcursor.ai/app/internal/pilot/spec"
)

// ParseDecision extracts one JSON object from a model reply and clips clicks.
func ParseDecision(raw string, frame spec.Frame) (spec.Decision, error) {
	obj := extractJSON(raw)
	if obj == "" {
		return spec.Decision{}, fmt.Errorf("нет JSON Decision")
	}
	var d spec.Decision
	if err := json.Unmarshal([]byte(obj), &d); err != nil {
		return spec.Decision{}, err
	}
	for i := range d.Actions {
		clipIntent(&d.Actions[i], frame)
	}
	return d, nil
}

func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		if i := strings.LastIndex(s, "```"); i >= 0 {
			s = s[:i]
		}
		s = strings.TrimSpace(s)
	}
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return ""
	}
	return s[start : end+1]
}

func clipIntent(in *spec.Intent, frame spec.Frame) {
	if frame.ModelW <= 0 || frame.ModelH <= 0 {
		return
	}
	in.X = clip(in.X, frame.ModelW)
	in.Y = clip(in.Y, frame.ModelH)
	in.X2 = clip(in.X2, frame.ModelW)
	in.Y2 = clip(in.Y2, frame.ModelH)
}

func clip(v, max int) int {
	if v < 0 {
		return 0
	}
	if max > 0 && v >= max {
		return max - 1
	}
	return v
}
