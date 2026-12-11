// Edited by nc.ai 1.1.18 on new-admin-pc 2026-11-12 10:26:46
package agent

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"notcursor.ai/app/internal/llm"
	"notcursor.ai/app/internal/tools"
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
// Local. Считаем ~1 руна ≈ 1 токен (с запасом): занижение даёт HTTP 400
// exceed_context_size уже после «успешной» обрезки.
func estimateMsgTokens(m llm.Message) int {
	n := utf8.RuneCountInString(m.Content)
	n += utf8.RuneCountInString(m.ReasoningContent)
	for _, p := range m.Parts {
		n += utf8.RuneCountInString(p.Text)
		if p.Type == "image_url" {
			n += 256
		}
	}
	for _, tc := range m.ToolCalls {
		n += utf8.RuneCountInString(tc.Function.Name)
		n += utf8.RuneCountInString(tc.Function.Arguments)
		n += 32
	}
	if n < 16 {
		n = 16
	}
	return n
}

func estimateMessagesTokens(msgs []llm.Message) int {
	total := 0
	for _, m := range msgs {
		total += estimateMsgTokens(m)
	}
	return total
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
	if estimateMessagesTokens(messages) <= budget {
		return messages, 0
	}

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

	keepFrom := len(messages)
	total := 0
	for i := len(turns) - 1; i >= 0; i-- {
		t := turns[i]
		cost := 0
		for j := t.from; j < t.to; j++ {
			cost += estimateMsgTokens(messages[j])
		}
		if total+cost > budget {
			break
		}
		total += cost
		keepFrom = t.from
	}
	// Ни один полный ход не влез — берём только последний user-ход и жмём tools.
	if keepFrom >= len(messages) {
		keepFrom = turns[len(turns)-1].from
	}
	for keepFrom < len(messages) && messages[keepFrom].Role == "tool" {
		keepFrom++
	}
	if keepFrom >= len(messages) {
		return messages[len(messages)-1:], len(messages) - 1
	}
	out = messages[keepFrom:]
	if estimateMessagesTokens(out) > budget {
		out = CompactHistoryN(out, 0)
	}
	if estimateMessagesTokens(out) > budget {
		out = keepLastUserTurn(out)
		out = CompactHistoryN(out, 0)
	}
	if estimateMessagesTokens(out) > budget {
		out = truncateMessagesToBudget(out, budget)
	}
	return out, keepFrom
}

func keepLastUserTurn(messages []llm.Message) []llm.Message {
	if len(messages) == 0 {
		return messages
	}
	start := 0
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			start = i
			break
		}
	}
	return messages[start:]
}

// truncateMessagesToBudget режет длинный Content у сообщений с головы хвоста,
// пока сумма не влезет. Последнее user-сообщение стараемся оставить читаемым.
func truncateMessagesToBudget(messages []llm.Message, budget int) []llm.Message {
	if budget <= 0 || len(messages) == 0 {
		return messages
	}
	out := make([]llm.Message, len(messages))
	copy(out, messages)
	for estimateMessagesTokens(out) > budget {
		trimmed := false
		lastUser := -1
		for i := len(out) - 1; i >= 0; i-- {
			if out[i].Role == "user" {
				lastUser = i
				break
			}
		}
		for i := 0; i < len(out); i++ {
			if i == lastUser {
				continue
			}
			if utf8.RuneCountInString(out[i].Content) > 240 {
				// лимит уже с «…», иначе 240+ellipsis снова > 240 и цикл вечный
				out[i].Content = truncateRunes(out[i].Content, 239) + "…"
				out[i].ReasoningContent = ""
				trimmed = true
				break
			}
			if len(out[i].ToolCalls) > 0 {
				for j := range out[i].ToolCalls {
					if len(out[i].ToolCalls[j].Function.Arguments) > 80 {
						out[i].ToolCalls[j].Function.Arguments = `{"_":"omitted"}`
						trimmed = true
					}
				}
				if trimmed {
					break
				}
			}
		}
		if !trimmed && lastUser >= 0 && utf8.RuneCountInString(out[lastUser].Content) > 400 {
			out[lastUser].Content = truncateRunes(out[lastUser].Content, 399) + "…"
			trimmed = true
		}
		if !trimmed {
			break
		}
	}
	return out
}

func truncateRunes(s string, n int) string {
	if n <= 0 || s == "" {
		return ""
	}
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	i := 0
	for idx := range s {
		if i == n {
			return s[:idx]
		}
		i++
	}
	return s
}

// localHistoryBudget — сколько токенов оставляем на prior-историю.
// System + tools (MCP) + project_map + ответ часто съедают 12–20k из 32k;
// history/2 раньше оставлял слишком много → 400 exceed_context_size.
func localHistoryBudget(numCtx int) int {
	if numCtx <= 0 {
		return 0
	}
	// ~20% окна на историю, потолок 6k — остальное под system/tools/reply.
	b := numCtx / 5
	if b > 6144 {
		b = 6144
	}
	if b < 1024 {
		b = numCtx / 3
	}
	if b < 512 {
		b = 512
	}
	return b
}

// isContextOverflowError — Local/llama отказал из‑за размера промпта.
func isContextOverflowError(err error) bool {
	if err == nil {
		return false
	}
	m := strings.ToLower(err.Error())
	for _, n := range []string{
		"exceed_context",
		"exceeds the available context",
		"context size",
		"n_ctx",
	} {
		if strings.Contains(m, n) {
			return true
		}
	}
	return false
}

func estimateToolSpecsTokens(specs []llm.ToolSpec) int {
	if len(specs) == 0 {
		return 0
	}
	b, err := json.Marshal(specs)
	if err != nil {
		return len(specs) * 200
	}
	n := utf8.RuneCount(b)
	if n < len(specs)*32 {
		n = len(specs) * 32
	}
	return n
}

// shrinkLocalPrefill ужимает то, что раздувает Local до первого токена ответа:
// длинные project rules, полный набор tools, MCP ExtraTools. История — вторично.
func (r *Runner) shrinkLocalPrefill(messages []llm.Message, toolSpecs []llm.ToolSpec, emit EmitFunc) ([]llm.Message, []llm.ToolSpec) {
	if r == nil {
		return messages, toolSpecs
	}
	if len(r.ExtraTools) > 0 {
		r.ExtraTools = nil
		if emit != nil {
			emit(Event{Type: "notice", Content: "Local: MCP-инструменты временно отключены — не влезают в окно контекста."})
		}
	}
	r.LocalLite = true
	r.SubagentsEnabled = false
	maxRules := localMaxRulesBytes(r)
	if maxRules <= 0 {
		maxRules = 2500
	}
	if maxRules > 2000 {
		maxRules = 2000
	}
	if len(r.RulesText) > maxRules {
		r.RulesText = r.RulesText[:maxRules]
		if emit != nil {
			emit(Event{Type: "notice", Content: "Local: проектные правила урезаны — полный набор не влезает в окно контекста сервера."})
		}
	}
	if tree := strings.TrimSpace(r.ProjectMap); len(tree) > 1200 {
		r.ProjectMap = tree[:1200] + "\n…"
	}
	toolSpecs = tools.SpecsForLite(r.PlanMode)
	// Пересобираем system/map с новыми лимитами; prior + последний user сохраняем.
	prior, user := splitPriorAndUser(messages)
	prior, _ = FitHistoryToTokenBudget(prior, localHistoryBudget(r.LocalNumCtx))
	if user.Role == "" {
		user = llm.UserText(r.UserText)
	}
	messages = r.buildMessages(prior, user)
	return messages, toolSpecs
}

func splitPriorAndUser(messages []llm.Message) (prior []llm.Message, user llm.Message) {
	if len(messages) == 0 {
		return nil, llm.Message{}
	}
	// пропускаем system и служебные user-блоки
	start := 0
	for start < len(messages) {
		m := messages[start]
		if m.Role == "system" {
			start++
			continue
		}
		if m.Role == "user" && (strings.Contains(m.Content, "<project_map>") ||
			strings.Contains(m.Content, "<project_memory>") ||
			strings.Contains(m.Content, "<ide_context>") ||
			strings.Contains(m.Content, "<turn_rules>")) {
			start++
			continue
		}
		break
	}
	rest := messages[start:]
	if len(rest) == 0 {
		return nil, llm.Message{}
	}
	user = rest[len(rest)-1]
	if user.Role != "user" {
		// ищем последний user
		for i := len(rest) - 1; i >= 0; i-- {
			if rest[i].Role == "user" {
				user = rest[i]
				prior = rest[:i]
				return prior, user
			}
		}
		return rest, llm.Message{}
	}
	prior = rest[:len(rest)-1]
	return prior, user
}

// shrinkMessagesForLocalContext выкидывает mid-историю из уже собранного
// messages (system + map + prior + user), оставляя system/map/memory и хвост.
func shrinkMessagesForLocalContext(messages []llm.Message, budget int) []llm.Message {
	if budget <= 0 || len(messages) < 3 {
		return messages
	}
	// Префикс: system и служебные user-блоки (<project_map>, <project_memory>).
	prefixEnd := 0
	for prefixEnd < len(messages) {
		m := messages[prefixEnd]
		if m.Role == "system" {
			prefixEnd++
			continue
		}
		if m.Role == "user" && (strings.Contains(m.Content, "<project_map>") ||
			strings.Contains(m.Content, "<project_memory>") ||
			strings.Contains(m.Content, "<ide_context>")) {
			prefixEnd++
			continue
		}
		break
	}
	prefix := messages[:prefixEnd]
	rest := messages[prefixEnd:]
	prefixCost := estimateMessagesTokens(prefix)
	histBudget := budget - prefixCost
	if histBudget < 512 {
		histBudget = 512
	}
	rest, _ = FitHistoryToTokenBudget(rest, histBudget)
	out := make([]llm.Message, 0, len(prefix)+len(rest))
	out = append(out, prefix...)
	out = append(out, rest...)
	return out
}
