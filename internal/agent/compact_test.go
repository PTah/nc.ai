package agent

import (
	"fmt"
	"strings"
	"testing"

	"notcursor.ai/app/internal/llm"
)

func TestCompactHistory_KeepsTrailingToolResults(t *testing.T) {
	msgs := []llm.Message{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "hi"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{
			{ID: "1", Function: llm.FunctionCall{Name: "read_file"}},
			{ID: "2", Function: llm.FunctionCall{Name: "read_file"}},
			{ID: "3", Function: llm.FunctionCall{Name: "git_status"}},
			{ID: "4", Function: llm.FunctionCall{Name: "git_status"}},
			{ID: "5", Function: llm.FunctionCall{Name: "git_status"}},
		}},
		{Role: "tool", ToolCallID: "1", Content: strings.Repeat("old-tool-1\n", 80)},
		{Role: "tool", ToolCallID: "2", Content: strings.Repeat("old-tool-2\n", 80)},
		{Role: "tool", ToolCallID: "3", Content: "recent-a"},
		{Role: "tool", ToolCallID: "4", Content: "recent-b"},
		{Role: "tool", ToolCallID: "5", Content: "recent-c"},
	}
	out := CompactHistory(msgs)
	if !strings.HasPrefix(out[3].Content, compactedToolMark) {
		t.Fatalf("oldest tool should compact: %q", out[3].Content[:min(40, len(out[3].Content))])
	}
	if !strings.Contains(out[3].Content, "read_file result omitted") {
		t.Fatalf("heavy read_file should be aggressively compacted: %q", out[3].Content)
	}
	for _, i := range []int{5, 6, 7} {
		if strings.HasPrefix(out[i].Content, compactedToolMark) {
			t.Fatalf("trailing tool %d must stay full: %q", i, out[i].Content)
		}
	}
}

func TestCompactHistoryN_LocalKeep2(t *testing.T) {
	msgs := []llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{
			{ID: "1", Function: llm.FunctionCall{Name: "git_status"}},
			{ID: "2", Function: llm.FunctionCall{Name: "git_status"}},
			{ID: "3", Function: llm.FunctionCall{Name: "git_status"}},
		}},
		{Role: "tool", ToolCallID: "1", Content: "old"},
		{Role: "tool", ToolCallID: "2", Content: "keep-a"},
		{Role: "tool", ToolCallID: "3", Content: "keep-b"},
	}
	out := CompactHistoryN(msgs, keepFullToolResultsLocal)
	if !strings.HasPrefix(out[1].Content, compactedToolMark) {
		t.Fatalf("first tool should compact with keep=2: %q", out[1].Content)
	}
	if strings.HasPrefix(out[2].Content, compactedToolMark) || strings.HasPrefix(out[3].Content, compactedToolMark) {
		t.Fatalf("last two must stay: %q / %q", out[2].Content, out[3].Content)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestFitHistoryToTokenBudget_KeepsTailTurns(t *testing.T) {
	msgs := []llm.Message{
		{Role: "user", Content: strings.Repeat("old ", 2000)},
		{Role: "assistant", Content: strings.Repeat("ans ", 2000)},
		{Role: "user", Content: "recent question"},
		{Role: "assistant", Content: "recent answer"},
	}
	out, dropped := FitHistoryToTokenBudget(msgs, 200)
	if dropped == 0 {
		t.Fatal("expected to drop the fat head")
	}
	if len(out) == 0 || out[0].Content != "recent question" {
		t.Fatalf("must keep last user turn, got %+v", out)
	}
}

func TestFitHistoryToTokenBudget_DoesNotOrphanTools(t *testing.T) {
	msgs := []llm.Message{
		{Role: "user", Content: "u1"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{
			{ID: "1", Function: llm.FunctionCall{Name: "run_terminal", Arguments: `{"command":"x"}`}},
		}},
		{Role: "tool", ToolCallID: "1", Content: "ok"},
		{Role: "user", Content: "u2"},
		{Role: "assistant", Content: "done"},
	}
	out, _ := FitHistoryToTokenBudget(msgs, 50)
	for _, m := range out {
		if m.Role == "tool" {
			// tool without preceding assistant in out is illegal
			found := false
			for _, x := range out {
				if x.Role == "assistant" && len(x.ToolCalls) > 0 {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("orphaned tool in %+v", out)
			}
		}
	}
	if len(out) == 0 {
		t.Fatal("empty")
	}
}

func TestLocalHistoryBudget(t *testing.T) {
	if localHistoryBudget(0) != 0 {
		t.Fatal("zero ctx → zero budget")
	}
	b := localHistoryBudget(32768)
	// История должна быть заметно меньше окна: system/tools съедают остальное.
	if b < 2048 || b > 6144 {
		t.Fatalf("budget=%d, want 2048..6144", b)
	}
}

func TestFitHistoryToTokenBudget_AggressiveEnough(t *testing.T) {
	msgs := make([]llm.Message, 0, 40)
	for i := 0; i < 20; i++ {
		msgs = append(msgs,
			llm.Message{Role: "user", Content: strings.Repeat("вопрос ", 800)},
			llm.Message{Role: "assistant", Content: strings.Repeat("ответ ", 800), ToolCalls: []llm.ToolCall{
				{ID: fmt.Sprintf("%d", i), Function: llm.FunctionCall{Name: "run_terminal", Arguments: `{"command":"x"}`}},
			}},
			llm.Message{Role: "tool", ToolCallID: fmt.Sprintf("%d", i), Content: strings.Repeat("лог\n", 400)},
		)
	}
	out, dropped := FitHistoryToTokenBudget(msgs, 6000)
	if dropped == 0 {
		t.Fatal("expected drops")
	}
	if estimateMessagesTokens(out) > 6000*2 {
		// допускаем небольшой перехлёст оценки на последнем ходе, но не x2+
		t.Fatalf("still too fat: tokens=%d len=%d", estimateMessagesTokens(out), len(out))
	}
}

func TestIsContextOverflowError(t *testing.T) {
	if !isContextOverflowError(fmt.Errorf("local: HTTP 400: request (38992 tokens) exceeds the available context size (32768 tokens)")) {
		t.Fatal("should detect overflow")
	}
	if isContextOverflowError(fmt.Errorf("Local API временно недоступен (500)")) {
		t.Fatal("500 is not overflow")
	}
}
