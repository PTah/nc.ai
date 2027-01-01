package policy

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"notcursor.ai/app/internal/llm"
	"notcursor.ai/app/internal/pilot/observe"
	"notcursor.ai/app/internal/pilot/spec"
)

const maxPlanSteps = 12

// Planner asks the vision model for a step plan of the current goal.
type Planner struct {
	Chat  Chatter
	Model string
}

// Make builds a plan from the goal and the current screenshot.
// prev and why are set when the previous plan stalled.
func (p *Planner) Make(ctx context.Context, obs spec.Observation, prev spec.Plan, why string) (spec.Plan, error) {
	if p == nil || p.Chat == nil {
		return spec.Plan{}, fmt.Errorf("нет модели для плана Pilot")
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	imgs, err := observe.BurstURLs(obs)
	if err != nil {
		return spec.Plan{}, err
	}
	if len(imgs) == 0 {
		return spec.Plan{}, fmt.Errorf("нет кадра для плана")
	}
	temp := 0.1
	maxTok := 900
	req := &llm.ChatRequest{
		Model:       p.Model,
		Temperature: &temp,
		MaxTokens:   &maxTok,
		Messages: []llm.Message{
			{Role: "system", Content: planSystem},
			llm.UserMultimodal(planPrompt(obs, prev, why), imgs),
		},
	}
	resp, err := p.Chat.ChatCompletion(ctx, req)
	if err != nil {
		return spec.Plan{}, err
	}
	plan, err := ParsePlan(choiceText(resp))
	if err != nil {
		req.Messages = append(req.Messages, llm.UserText("Ответ не JSON плана: "+err.Error()+". Верни один JSON без markdown."))
		resp, err = p.Chat.ChatCompletion(ctx, req)
		if err != nil {
			return spec.Plan{}, err
		}
		plan, err = ParsePlan(choiceText(resp))
		if err != nil {
			return spec.Plan{}, err
		}
	}
	plan.Exe = obs.Target.Exe
	plan.Goal = obs.Goal
	return plan, nil
}

const planSystem = `You plan how a player operates the program or game on the screenshot.
Reply with one JSON object, no markdown.
The plan is the sequence a person would do to finish the goal. Use what is visible: menus, boat, rods, HUD, buttons.
Each step is one player action. expect is what the next screenshot must show when the step is done.
Do not invent hidden game memory. Keys and clicks stay for the operator; the plan names the action in the user's language.
Schema: {"steps":[{"do":"сесть в лодку","expect":"камера из лодки, виден мотор"}]}
Use 2 to 12 steps. If the goal is already done, one step with expect describing the finished screen.`

func planPrompt(obs spec.Observation, prev spec.Plan, why string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "goal: %s\nprogram: %s\nwindow: %s\nmode: %s\n", obs.Goal, obs.Target.Exe, obs.Target.Title, obs.Mode)
	if why != "" {
		fmt.Fprintf(&b, "previous plan stalled: %s\n", why)
	}
	if len(prev.Steps) > 0 {
		b.WriteString("previous steps:\n")
		for i, s := range prev.Steps {
			fmt.Fprintf(&b, "%d. %s | expect: %s\n", i+1, s.Do, s.Expect)
		}
	}
	b.WriteString("Look at the screenshot. Return the plan JSON.")
	return b.String()
}

// ParsePlan reads a planner reply.
func ParsePlan(raw string) (spec.Plan, error) {
	obj := extractJSON(raw)
	if obj == "" {
		return spec.Plan{}, fmt.Errorf("нет JSON плана")
	}
	var plan spec.Plan
	if err := json.Unmarshal([]byte(obj), &plan); err != nil {
		return spec.Plan{}, err
	}
	steps := make([]spec.PlanStep, 0, len(plan.Steps))
	for _, s := range plan.Steps {
		s.Do = strings.TrimSpace(s.Do)
		s.Expect = strings.TrimSpace(s.Expect)
		if s.Do == "" {
			continue
		}
		steps = append(steps, s)
		if len(steps) == maxPlanSteps {
			break
		}
	}
	if len(steps) == 0 {
		return spec.Plan{}, fmt.Errorf("в плане нет шагов")
	}
	plan.Steps = steps
	return plan, nil
}

// SkillStore keeps successful and draft plans on disk.
type SkillStore struct {
	Dir string
}

func (s *SkillStore) path(exe, goal string) string {
	sum := sha1.Sum([]byte(normSkill(exe) + "\n" + normSkill(goal)))
	return filepath.Join(s.Dir, hex.EncodeToString(sum[:8])+".json")
}

// Load returns a saved plan for this program and goal.
func (s *SkillStore) Load(exe, goal string) (spec.Plan, bool) {
	if s == nil || s.Dir == "" {
		return spec.Plan{}, false
	}
	raw, err := os.ReadFile(s.path(exe, goal))
	if err != nil {
		return spec.Plan{}, false
	}
	plan, err := ParsePlan(string(raw))
	if err != nil {
		return spec.Plan{}, false
	}
	plan.Exe = exe
	plan.Goal = goal
	return plan, true
}

// Save writes the plan for later sessions.
func (s *SkillStore) Save(plan spec.Plan) error {
	if s == nil || s.Dir == "" || len(plan.Steps) == 0 {
		return nil
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(plan.Exe, plan.Goal), raw, 0o600)
}

func normSkill(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	space := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(r)
	}
	return b.String()
}
