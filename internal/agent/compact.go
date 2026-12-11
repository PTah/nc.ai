// Edited by nc.ai 1.1.18 on new-admin-pc 2026-11-12 10:26:46
package agent

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"notcursor.ai/app/internal/llm"
)

// History compaction: keep recent tool results verbatim, collapse older ones
// into short placeholders. This bounds context growth on long agent runs.
//
// Call CompactHistory only between user turns (on persisted history before a
// new Run*). Do not re-compact inside the agent step loop — rewriting earlier
// tool messages breaks provider prefix cache hits across steps.

const (
	// keepFullToolResults is how many trailing tool results stay verbatim (cloud).
	keepFullToolResults = 3
	// keepFullToolResultsLocal is tighter for Local — KV cache is scarce.
	keepFullToolResultsLocal = 2
	// compactedToolMark prefixes collapsed tool outputs.
	compactedToolMark = "[compacted] "
)

// CompactHistory returns a copy of messages where older tool results are
// replaced with short summaries. read_file / list_dir / grep / project dumps
// are compressed more aggressively than short status lines.
// Non-tool messages are never touched.
func CompactHistory(messages []llm.Message) []llm.Message {
	return CompactHistoryN(messages, keepFullToolResults)
}

// CompactHistoryN is like CompactHistory but keeps only the last keep tool
// results verbatim. keep < 1 is treated as 1.
func CompactHistoryN(messages []llm.Message, keep int) []llm.Message {
	out := make([]llm.Message, len(messages))
	copy(out, messages)
	if keep < 1 {
		keep = 1
	}

	toolNameByID := map[string]string{}
	for _, m := range out {
		if m.Role != "assistant" {
			continue
		}
		for _, tc := range m.ToolCalls {
			if tc.ID != "" {
				toolNameByID[tc.ID] = tc.Function.Name
			}
		}
	}

	var toolIdx []int
	for i, m := range out {
		if m.Role == "tool" {
			toolIdx = append(toolIdx, i)
		}
	}
	if len(toolIdx) <= keep {
		return out
	}
	cutoff := len(toolIdx) - keep
	for _, i := range toolIdx[:cutoff] {
		name := toolNameByID[out[i].ToolCallID]
		out[i].Content = compactedToolMark + summarizeToolContent(name, out[i].Content)
	}
	return out
}

// NeutralizeToollessAssistants replaces long assistant turns that never called
// tools with a short stub. Local models otherwise copy-paste prior "вероятно…"
// essays when the user asks again (even after switching model).
func NeutralizeToollessAssistants(messages []llm.Message) []llm.Message {
	out := make([]llm.Message, len(messages))
	copy(out, messages)
	const minLen = 200
	for i := range out {
		m := &out[i]
		if m.Role != "assistant" {
			continue
		}
		if len(m.ToolCalls) > 0 {
			continue
		}
		c := strings.TrimSpace(m.Content)
		if len(c) < minLen {
			continue
		}
		m.Content = "[previous answer omitted — it guessed without tools; do not repeat it]"
		m.ReasoningContent = ""
		// Подпись без текста бесполезна: Anthropic требует блок целиком.
		m.Thinking = nil
	}
	return out
}

// summarizeToolContent squeezes a tool result to a few informative lines.
func summarizeToolContent(toolName, content string) string {
	if content == "" {
		return "(empty result)"
	}
	if strings.HasPrefix(content, compactedToolMark) {
		return strings.TrimSpace(strings.TrimPrefix(content, compactedToolMark))
	}

	heavy := toolName == "read_file" || toolName == "list_dir" || toolName == "grep" ||
		toolName == "glob" || toolName == "find_files"
	if heavy && len(content) > 200 {
		lines := strings.Split(content, "\n")
		head := lines[0]
		if len(head) > 120 {
			head = head[:120] + "…"
		}
		return fmt.Sprintf("%s result omitted (%d lines, %d bytes); re-read if needed. first: %s",
			orTool(toolName), len(lines), len(content), head)
	}

	if len(content) <= 400 {
		return strings.TrimSpace(content)
	}
	lines := strings.Split(content, "\n")
	head := 2
	tail := 3
	if len(lines) <= head+tail {
		return strings.TrimSpace(content)
	}
	var b strings.Builder
	for _, l := range lines[:head] {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "…(%d lines omitted, %d bytes total)…\n", len(lines)-head-tail, len(content))
	for _, l := range lines[len(lines)-tail:] {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	return b.String()
}

func orTool(name string) string {
	if name == "" {
		return "tool"
	}
	return name
}

// estimateMsgTokens — грубая оценка токенов сообщения для подгонки под окно
// Local. Намеренно завышена (runes/2 + tool_calls), чтобы не упираться в 400
// exceed_context_size после отправки.
func estimateMsgTokens(m llm.Message) int {
	n := utf8.RuneCountInString(m.Content)
	n += utf8.RuneCountInString(m.ReasoningContent)
	for _, p := range m.Parts {
		n += utf8.RuneCountInString(p.Text)
		if p.Type == "image_url" {
			// Даже после StripImages сюда не должны попадать; запас на битый вход.
			n += 256
		}
	}
	for _, tc := range m.ToolCalls {
		n += utf8.RuneCountInString(tc.Function.Name)
		n += utf8.RuneCountInString(tc.Function.Arguments)
		n += 24
	}
	if n < 8 {
		n = 8
	}
	return (n + 1) / 2
}

// FitHistoryToTokenBudget оставляёт хвост истории, который укладывается в
// budget токенов. Режет по границам user-ходов, чтобы не оторвать tool-результат
// от assistant.tool_calls. dropped — сколько сообщений отбросили с головы.
//
// budget <= 0 — ничего не трогаем (окно Local не задано).
func FitHistoryToTokenBudget(messages []llm.Message, budget int) (out []llm.Message, dropped int) {
	if budget <= 0 || len(messages) == 0 {
		return messages, 0
	}
	// Разбиваем на ходы: каждый ход начинается с user (или с первого сообщения).
	type turn struct{ from, to int } // [from, to)
	var turns []turn
	start := 0
	for i := 1; i < len(messages); i++ {
		if messages[i].Role == "user" {
			turns = append(turns, turn{start, i})
			start = i
		}
	}
	turns = append(turns, turn{start, len(messages)})

	keepFrom := 0
	total := 0
	for i := len(turns) - 1; i >= 0; i-- {
		t := turns[i]
		cost := 0
		for j := t.from; j < t.to; j++ {
			cost += estimateMsgTokens(messages[j])
		}
		if total+cost > budget && i < len(turns)-1 {
			// Уже есть хотя бы один хвост — дальше не берём.
			keepFrom = t.to
			break
		}
		if total+cost > budget && i == len(turns)-1 {
			// Даже последний ход не влезает — оставляем его целиком (лучше 400
			// с понятным текстом, чем пустой запрос), но режем tool-контент ещё.
			keepFrom = t.from
			break
		}
		total += cost
		keepFrom = t.from
	}
	if keepFrom <= 0 {
		return messages, 0
	}
	// Не начинать с «голого» tool — иначе OpenAI-валидация истории падает.
	for keepFrom < len(messages) && messages[keepFrom].Role == "tool" {
		keepFrom++
	}
	if keepFrom >= len(messages) {
		return messages[len(messages)-1:], len(messages) - 1
	}
	out = messages[keepFrom:]
	return out, keepFrom
}

// localHistoryBudget — сколько токенов истории оставляем под LocalNumCtx:
// система, tools и ответ модели забирают заметную долю окна.
func localHistoryBudget(numCtx int) int {
	if numCtx <= 0 {
		return 0
	}
	reserve := numCtx / 3
	if reserve < 4096 {
		reserve = numCtx / 2
	}
	if reserve > 12288 {
		reserve = 12288
	}
	b := numCtx - reserve
	if b < 1024 {
		b = numCtx / 2
	}
	if b < 512 {
		b = 512
	}
	return b
}
