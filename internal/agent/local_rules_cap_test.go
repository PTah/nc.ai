package agent

import (
	"strings"
	"testing"
)

func TestLocalMaxRulesBytes(t *testing.T) {
	cloud := &Runner{ProviderID: "deepseek"}
	if localMaxRulesBytes(cloud) != 0 {
		t.Fatal("cloud must be unlimited")
	}
	local := &Runner{ProviderID: "local:default", LocalNumCtx: 32768}
	got := localMaxRulesBytes(local)
	if got < 1500 || got > 4000 {
		t.Fatalf("local cap=%d", got)
	}
	lite := &Runner{ProviderID: "local:default", LocalLite: true, LocalNumCtx: 32768}
	if localMaxRulesBytes(lite) != 2500 {
		t.Fatalf("lite cap=%d", localMaxRulesBytes(lite))
	}
}

func TestSystemPromptCapsHugeLocalRules(t *testing.T) {
	huge := strings.Repeat("RULE LINE about something important.\n", 4000) // ~140k+
	r := &Runner{
		ProviderID:  "local:default",
		LocalNumCtx: 32768,
		RulesText:   huge,
	}
	out := r.systemPrompt()
	if len(out) > 20000 {
		t.Fatalf("system prompt still huge: %d bytes", len(out))
	}
	if !strings.Contains(out, "…") {
		t.Fatal("expected truncation mark")
	}
}

func TestEstimateToolSpecsTokens(t *testing.T) {
	if estimateToolSpecsTokens(nil) != 0 {
		t.Fatal("nil")
	}
}
