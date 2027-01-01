package policy

import (
	"context"
	"fmt"
	"strings"
	"time"

	"notcursor.ai/app/internal/llm"
	"notcursor.ai/app/internal/pilot/observe"
	"notcursor.ai/app/internal/pilot/spec"
)

// Chatter is the subset of llm.Provider used by VLM.
type Chatter interface {
	ChatCompletion(ctx context.Context, req *llm.ChatRequest) (*llm.ChatResponse, error)
}

// VLM asks a vision model for one Decision. Separate from the Agent tool loop.
type VLM struct {
	Chat  Chatter
	Model string
}

func (v *VLM) Name() string { return "vlm" }

func (v *VLM) Decide(ctx context.Context, obs spec.Observation) (spec.Decision, error) {
	if v == nil || v.Chat == nil {
		return spec.Decision{}, fmt.Errorf("нет vision-провайдера")
	}
	timeout := 30 * time.Second
	if obs.Mode == spec.ModeRealtime {
		timeout = 4 * time.Second
		if len(obs.Plan) > 0 {
			// Шаг плана требует увидеть игру, а не только успеть моргнуть.
			timeout = 15 * time.Second
		}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	imgs, err := observe.BurstURLs(obs)
	if err != nil {
		return spec.Decision{}, err
	}
	if len(imgs) == 0 {
		return spec.Decision{}, fmt.Errorf("нет кадра для vision")
	}
	prompt := vlmPrompt(obs)
	temp := 0.1
	maxTok := 800
	req := &llm.ChatRequest{
		Model:       v.Model,
		Temperature: &temp,
		MaxTokens:   &maxTok,
		Messages: []llm.Message{
			{Role: "system", Content: vlmSystem},
			llm.UserMultimodal(prompt, imgs),
		},
	}
	resp, err := v.Chat.ChatCompletion(ctx, req)
	if err != nil {
		return spec.Decision{}, err
	}
	text := choiceText(resp)
	dec, err := ParseDecision(text, obs.Frame)
	if err == nil {
		return dec, nil
	}
	req.Messages = append(req.Messages, llm.UserText("Ответ не JSON Decision: "+err.Error()+". Верни один JSON-объект без markdown."))
	resp, err = v.Chat.ChatCompletion(ctx, req)
	if err != nil {
		return spec.Decision{}, err
	}
	return ParseDecision(choiceText(resp), obs.Frame)
}

const vlmSystem = `You operate a computer like a human: look at the screenshot and reply with one JSON Decision.
No markdown. Coordinates are in the model frame pixels of the attached image.
Kinds: click, dblclick, rclick, hover, drag, scroll, move, type, hotkey, hold, release, btn_hold, look, wait, switch, say, done, ask, noop.
switch changes the watched window or monitor: {"kind":"switch","windowId":"..."} or {"kind":"switch","title":"..."} or {"kind":"switch","monitorId":"..."} or {"kind":"switch","surface":"desktop"}.
To copy text from one app to another: switch to the source. Use the app's own copy gesture: click a copy button, dblclick the name, or rclick and click the copy menu item. If there is no such control, select the text and hotkey ["ctrl","key_c"]. Then switch to the destination, click the field, hotkey ["ctrl","key_v"]. A single click does not replace a double-click.
Keys use the canon: key_w, ctrl, enter, digit_1, arrow_up, f1.
If the user message names a plan step, do only that step. Set stepDone true when the screenshot already shows the step expect. Set replan true when this step cannot be done from the current screen. Set done true only when the whole goal is finished.
Schema: {"intent":"...", "actions":[{"kind":"click","x":10,"y":20}], "done":false, "stepDone":false, "replan":false}`

func vlmPrompt(obs spec.Observation) string {
	held := strings.Join(obs.HeldKeys, ", ")
	if held == "" {
		held = "—"
	}
	return fmt.Sprintf(`mode=%s
goal: %s
%s
target: %s / %s window=%s monitor=%s
frame: seq=%d model=%dx%d native=%dx%d dpi=%d
held: %s
cursor: %d,%d
step: %d
last: %s
%s
Previous frames are attached left to right, current last.
Look at the screenshot. Reply with one JSON Decision, no markdown.`,
		obs.Mode, obs.Goal, planPromptLines(obs), obs.Target.Title, obs.Target.Kind, obs.Target.WindowID, obs.Target.MonitorID,
		obs.Frame.Seq, obs.Frame.ModelW, obs.Frame.ModelH, obs.Frame.NativeW, obs.Frame.NativeH, obs.Frame.DPI,
		held, obs.Frame.CursorX, obs.Frame.CursorY, obs.Step, obs.LastIntent, deskMap(obs))
}

func planPromptLines(obs spec.Observation) string {
	if len(obs.Plan) == 0 {
		return "plan: none"
	}
	i := obs.PlanIndex
	if i < 0 {
		i = 0
	}
	if i >= len(obs.Plan) {
		i = len(obs.Plan) - 1
	}
	cur := obs.Plan[i]
	var b strings.Builder
	fmt.Fprintf(&b, "plan step %d/%d\ndo: %s\nexpect: %s\nall steps:", i+1, len(obs.Plan), cur.Do, cur.Expect)
	for n, s := range obs.Plan {
		fmt.Fprintf(&b, "\n%d. %s", n+1, s.Do)
	}
	return b.String()
}

func deskMap(obs spec.Observation) string {
	var b strings.Builder
	b.WriteString("monitors:\n")
	if len(obs.Monitors) == 0 {
		b.WriteString("- none\n")
	}
	for _, m := range obs.Monitors {
		fmt.Fprintf(&b, "- id=%s primary=%v rect=%d,%d %dx%d dpi=%d\n", m.ID, m.Primary, m.Rect.X, m.Rect.Y, m.Rect.W, m.Rect.H, m.DPI)
	}
	b.WriteString("windows:\n")
	n := 0
	for _, w := range obs.Windows {
		if w.Minimized {
			continue
		}
		fmt.Fprintf(&b, "- id=%s monitor=%s exe=%s title=%q fg=%v\n", w.WindowID, w.MonitorID, w.Exe, w.Title, w.Foreground)
		n++
		if n >= 24 {
			break
		}
	}
	if n == 0 {
		b.WriteString("- none\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func choiceText(resp *llm.ChatResponse) string {
	if resp == nil || len(resp.Choices) == 0 {
		return ""
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content)
}
