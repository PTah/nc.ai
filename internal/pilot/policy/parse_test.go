package policy

import (
	"testing"

	"notcursor.ai/app/internal/pilot/spec"
)

func TestParseDecisionClipsAndStripsFence(t *testing.T) {
	raw := "```json\n{\"intent\":\"жми\",\"actions\":[{\"kind\":\"click\",\"x\":2000,\"y\":-3}],\"done\":false}\n```"
	d, err := ParseDecision(raw, spec.Frame{ModelW: 1280, ModelH: 720})
	if err != nil {
		t.Fatal(err)
	}
	if d.Intent != "жми" || len(d.Actions) != 1 {
		t.Fatalf("%+v", d)
	}
	if d.Actions[0].X != 1279 || d.Actions[0].Y != 0 {
		t.Fatalf("clip %+v", d.Actions[0])
	}
}

func TestParseDecisionRejectsGarbage(t *testing.T) {
	if _, err := ParseDecision("просто текст", spec.Frame{}); err == nil {
		t.Fatal("expected error")
	}
}
