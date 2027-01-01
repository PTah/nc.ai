// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:56:06
package policy

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"notcursor.ai/app/internal/pilot/spec"
)

const (
	upperEvery     = 400 * time.Millisecond
	maxUpperMisses = 3
)

// Controller is the P5 floor: keep last hold, track raw pixels, call Upper rarely.
type Controller struct {
	Upper Policy

	mu       sync.Mutex
	last     spec.Decision
	lastGen  uint64
	emitted  uint64
	upperAt  time.Time
	inFlight bool
	misses   int
	lastErr  string
}

func NewController(upper Policy) *Controller {
	return &Controller{Upper: upper}
}

func (c *Controller) Name() string { return "controller" }

func (c *Controller) Decide(ctx context.Context, obs spec.Observation) (spec.Decision, error) {
	c.kickUpper(ctx, obs)
	c.mu.Lock()
	misses := c.misses
	last := c.last
	// Действия верхней модели исполняются один раз на решение: следующий тик
	// (через 50 мс) не должен повторять тот же клик/печать, пока модель думает.
	fresh := c.lastGen > c.emitted
	if fresh {
		c.emitted = c.lastGen
	}
	errText := c.lastErr
	c.mu.Unlock()
	if misses >= maxUpperMisses {
		return spec.Decision{}, fmt.Errorf("модель не успела трижды")
	}
	local := track(obs, last, fresh)
	if errText != "" && local.Intent == "" {
		local.Intent = errText
	}
	if local.Intent == "" {
		local.Intent = "держу курс"
	}
	return local, nil
}

func (c *Controller) kickUpper(ctx context.Context, obs spec.Observation) {
	if c.Upper == nil {
		return
	}
	c.mu.Lock()
	if c.inFlight || (!c.upperAt.IsZero() && time.Since(c.upperAt) < upperEvery) {
		c.mu.Unlock()
		return
	}
	c.inFlight = true
	c.mu.Unlock()
	go func() {
		dec, err := c.Upper.Decide(ctx, obs)
		c.mu.Lock()
		defer c.mu.Unlock()
		c.inFlight = false
		c.upperAt = time.Now()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			c.misses++
			c.lastErr = "модель не успела"
			return
		}
		c.misses = 0
		c.lastErr = ""
		c.last = dec
		c.lastGen++
	}()
}

func track(obs spec.Observation, upper spec.Decision, fresh bool) spec.Decision {
	held := map[string]bool{}
	for _, k := range obs.HeldKeys {
		held[k] = true
	}
	if len(obs.Plan) > 0 {
		return planTrack(upper, fresh)
	}
	if fresh {
		for _, a := range upper.Actions {
			if a.Kind == "switch" || a.Kind == "retarget" {
				return spec.Decision{Intent: upper.Intent, Actions: []spec.Intent{a}}
			}
		}
	}
	var acts []spec.Intent
	ui := false
	if fresh {
		for _, a := range upper.Actions {
			switch a.Kind {
			case "hold":
				if a.Key != "" && !held[a.Key] {
					acts = append(acts, a)
				}
			case "release", "look", "click", "dblclick", "rclick", "hover", "move", "drag", "hotkey", "wait", "btn_hold", "type", "scroll":
				acts = append(acts, a)
			}
			switch a.Kind {
			case "click", "dblclick", "rclick", "hover", "move", "drag", "hotkey", "type", "scroll":
				ui = true
			}
		}
		if upper.Done {
			return spec.Decision{Intent: upper.Intent, Done: true}
		}
	}
	if ui {
		if len(acts) > 4 {
			acts = acts[:4]
		}
		intent := upper.Intent
		if intent == "" {
			intent = "действие в окне"
		}
		return spec.Decision{Intent: intent, Actions: acts}
	}
	cx, _, ok := marker(obs.Frame)
	if ok {
		mid := obs.Frame.ModelW / 2
		dx := cx - mid
		if dx > 10 || dx < -10 {
			if dx > 32 {
				dx = 32
			}
			if dx < -32 {
				dx = -32
			}
			acts = append(acts, spec.Intent{Kind: "look", DX: dx})
		} else if !held["key_w"] {
			acts = append(acts, spec.Intent{Kind: "hold", Key: "key_w"})
		}
	} else {
		acts = append(acts, goalHints(obs.Goal, held)...)
	}
	if len(acts) > 4 {
		acts = acts[:4]
	}
	intent := ""
	if fresh {
		intent = upper.Intent
	}
	if intent == "" {
		intent = "локальный трекинг"
	}
	return spec.Decision{Intent: intent, Actions: acts, Done: false}
}

// marker ищет самый яркий кластер и возвращает его центроид.
// Раньше бралась одна самая яркая точка кадра — любой одиночный блик
// (белый курсор, пиксель HUD, вспышка) уводил прицел в сторону. Теперь
// усредняется область пикселей, близких к максимуму (≥ 3/4 максимума), с
// весом по яркости; порог максимума ниже markerMinLuma — маркера в кадре нет.
const (
	markerMinLuma  = 240
	markerRelNum   = 3
	markerRelDenom = 4
)

func marker(f spec.Frame) (x, y int, ok bool) {
	w, h := f.ModelW, f.ModelH
	if w <= 0 || h <= 0 || len(f.Pix) < w*h*4 {
		return 0, 0, false
	}
	maxLuma := 0
	for i := 0; i+3 < w*h*4; i += 4 {
		l := int(f.Pix[i]) + int(f.Pix[i+1]) + int(f.Pix[i+2])
		if l > maxLuma {
			maxLuma = l
		}
	}
	if maxLuma < markerMinLuma {
		return 0, 0, false
	}
	thr := maxLuma * markerRelNum / markerRelDenom
	var sx, sy, sw int64
	for py := 0; py < h; py++ {
		row := py * w * 4
		for px := 0; px < w; px++ {
			i := row + px*4
			l := int(f.Pix[i]) + int(f.Pix[i+1]) + int(f.Pix[i+2])
			if l < thr {
				continue
			}
			wgt := int64(l - thr + 1)
			sx += int64(px) * wgt
			sy += int64(py) * wgt
			sw += wgt
		}
	}
	if sw == 0 {
		return 0, 0, false
	}
	return int(sx / sw), int(sy / sw), true
}

// planTrack исполняет только решение модели по текущему шагу.
// Яркий маркер и слова «вперёд» здесь не ведут лодку и не жмут W сами.
func planTrack(upper spec.Decision, fresh bool) spec.Decision {
	if !fresh {
		return spec.Decision{Intent: "держу шаг"}
	}
	acts := upper.Actions
	if len(acts) > 4 {
		acts = acts[:4]
	}
	intent := upper.Intent
	if intent == "" {
		intent = "шаг плана"
	}
	return spec.Decision{
		Intent:   intent,
		Actions:  acts,
		Done:     upper.Done,
		StepDone: upper.StepDone,
		Replan:   upper.Replan,
	}
}

func goalHints(goal string, held map[string]bool) []spec.Intent {
	g := strings.ToLower(goal)
	var acts []spec.Intent
	switch {
	case strings.Contains(g, "налев") || strings.Contains(g, "влево") || strings.Contains(g, "left"):
		acts = append(acts, spec.Intent{Kind: "look", DX: -24})
	case strings.Contains(g, "направ") || strings.Contains(g, "вправо") || strings.Contains(g, "right"):
		acts = append(acts, spec.Intent{Kind: "look", DX: 24})
	case strings.Contains(g, "стоп") || strings.Contains(g, "стой") || strings.Contains(g, "stop"):
		if held["key_w"] {
			acts = append(acts, spec.Intent{Kind: "release", Key: "key_w"})
		}
	case strings.Contains(g, "впер") || strings.Contains(g, "идти") || strings.Contains(g, "дойд") || strings.Contains(g, "marker") || strings.Contains(g, "марк"):
		if !held["key_w"] {
			acts = append(acts, spec.Intent{Kind: "hold", Key: "key_w"})
		}
	}
	return acts
}
