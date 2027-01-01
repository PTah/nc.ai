// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:57:15
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"notcursor.ai/app/internal/agent"
	"notcursor.ai/app/internal/config"
	"notcursor.ai/app/internal/llm"
	"notcursor.ai/app/internal/pilot"
	"notcursor.ai/app/internal/pilot/policy"
	"notcursor.ai/app/internal/tools"
)

func (a *App) ensurePilot() *pilot.Runtime {
	a.pilotMu.Lock()
	defer a.pilotMu.Unlock()
	if a.pilot != nil {
		return a.pilot
	}
	a.pilot = pilot.New(func() bool {
		return a.cfg != nil && a.cfg.PilotEnabled()
	}, func(evt pilot.UIEvent) {
		if a.ctx == nil {
			return
		}
		runtime.EventsEmit(a.ctx, "pilot:event", evt)
	})
	a.bindPilotPolicy()
	return a.pilot
}

func (a *App) bindPilotPolicy() {
	if a.pilot == nil {
		return
	}
	a.pilot.SetPolicy(&policy.VLM{
		Chat:  pilotChat{app: a},
		Model: a.pilotVisionModel(),
	}, a.pilotNeedVision)
	a.pilot.SetVideoOK(a.pilotVideoOK())
	dir := ""
	if a.cfg != nil {
		if base, err := a.cfg.AppDataDir(); err == nil {
			dir = filepath.Join(base, "pilot-skills")
		}
	}
	a.pilot.SetPlanner(&policy.Planner{
		Chat:  pilotChat{app: a},
		Model: a.pilotVisionModel(),
	}, dir)
}

func (a *App) pilotVideoOK() bool {
	if a.cfg == nil {
		return false
	}
	p := a.cfg.Provider()
	return p == config.ProviderKimi || p == config.ProviderOpenRouter
}

func (a *App) PilotStreamOK() bool {
	return a.pilotVideoOK()
}

type pilotChat struct{ app *App }

func (c pilotChat) ChatCompletion(ctx context.Context, req *llm.ChatRequest) (*llm.ChatResponse, error) {
	if c.app == nil || c.app.llm == nil {
		return nil, fmt.Errorf("нет провайдера")
	}
	return c.app.llm.ChatCompletion(ctx, req)
}

func (a *App) pilotVisionModel() string {
	if a.cfg == nil {
		return agent.ModelVision
	}
	switch {
	case config.IsLocalProvider(a.cfg.Provider()):
		return a.cfg.ActiveModel()
	case a.cfg.Provider() == config.ProviderZAI:
		return agent.ModelZaiVision
	case a.cfg.Provider() == config.ProviderOpenRouter:
		return agent.ModelORVision
	case a.cfg.Provider() == config.ProviderQwen:
		return agent.ModelQwenVision
	case a.cfg.Provider() == config.ProviderKimi:
		return agent.ModelKimiVision
	case a.cfg.Provider() == config.ProviderYandex:
		return agent.ModelYandexStrong
	default:
		return agent.ModelVision
	}
}

func (a *App) pilotNeedVision() error {
	if a.llm == nil {
		return fmt.Errorf("нет провайдера для Pilot")
	}
	if a.cfg != nil && config.IsLocalProvider(a.cfg.Provider()) {
		m := strings.ToLower(a.cfg.ActiveModel())
		if !strings.Contains(m, "vl") && !strings.Contains(m, "vision") && !strings.Contains(m, "llava") {
			return fmt.Errorf("локальная модель без vision")
		}
	}
	return nil
}

func (a *App) stopPilot() {
	a.pilotMu.Lock()
	rt := a.pilot
	a.pilotMu.Unlock()
	if rt != nil {
		rt.Stop("shutdown")
	}
}

func (a *App) PilotListWindows() []pilot.WindowInfo {
	return a.ensurePilot().ListWindows()
}

func (a *App) PilotListMonitors() []pilot.MonitorInfo {
	return a.ensurePilot().ListMonitors()
}

func (a *App) PilotPermissions() pilot.Permissions {
	return a.ensurePilot().Permissions()
}

func (a *App) PilotRequestPermissions() error {
	return a.ensurePilot().RequestPermissions()
}

func (a *App) PilotStart(req pilot.StartRequest) (pilot.Status, error) {
	rt := a.ensurePilot()
	a.bindPilotPolicy()
	return rt.Start(context.Background(), req)
}

func (a *App) PilotStop() pilot.Status {
	return a.ensurePilot().Stop("user")
}

func (a *App) PilotPause() pilot.Status {
	return a.ensurePilot().Pause(pilot.PauseUser)
}

func (a *App) PilotResume() (pilot.Status, error) {
	return a.ensurePilot().Resume()
}

func (a *App) PilotSetGoal(goal string) (pilot.Status, error) {
	return a.ensurePilot().SetGoal(goal)
}

func (a *App) PilotRetarget(t pilot.Target) (pilot.Status, error) {
	return a.ensurePilot().Retarget(t)
}

func (a *App) PilotStatus() pilot.Status {
	return a.ensurePilot().Status()
}

func (a *App) PilotAnswerConfirm(allow bool) error {
	return a.ensurePilot().AnswerConfirm(allow)
}

func (a *App) PilotAct(in pilot.Intent) error {
	return a.ensurePilot().Act(in)
}

func (a *App) PilotSetScript(steps []pilot.Decision) {
	a.ensurePilot().SetScript(steps)
}

func (a *App) bindPilotTools() {
	if a.tools == nil {
		return
	}
	a.tools.Pilot = tools.PilotBridge{
		Enabled: func() bool { return a.cfg != nil && a.cfg.PilotEnabled() },
		Start:   a.agentPilotStart,
		Stop:    a.agentPilotStop,
		Status:  a.agentPilotStatus,
	}
}

func (a *App) agentPilotStart(ctx context.Context, goal, mode, windowTitle string, pid int) (string, error) {
	rt := a.ensurePilot()
	a.bindPilotPolicy()
	title := strings.TrimSpace(windowTitle)
	if title == "" && pid == 0 {
		list := rt.ListWindows()
		b, _ := json.Marshal(map[string]any{
			"error":   "укажите window_title или pid",
			"windows": list,
		})
		return string(b), nil
	}
	var target pilot.Target
	for _, w := range rt.ListWindows() {
		if pid != 0 && w.PID == pid {
			target = w.Target
			break
		}
		if title != "" && strings.Contains(strings.ToLower(w.Title), strings.ToLower(title)) {
			target = w.Target
			break
		}
	}
	if target.WindowID == "" {
		return "", fmt.Errorf("окно не найдено")
	}
	if mode == "" {
		mode = "ui"
	}
	pol := "vlm"
	if mode == "realtime" {
		pol = "controller"
		if a.pilotVideoOK() {
			pol = "stream"
		}
	}
	st, err := rt.Start(ctx, pilot.StartRequest{
		Mode:   pilot.Mode(mode),
		Goal:   goal,
		Target: target,
		Policy: pol,
	})
	b, _ := json.Marshal(st)
	if err != nil {
		return string(b), err
	}
	return string(b), nil
}

func (a *App) agentPilotStop() (string, error) {
	st := a.ensurePilot().Stop("agent")
	b, _ := json.Marshal(st)
	return string(b), nil
}

func (a *App) agentPilotStatus() (string, error) {
	st := a.ensurePilot().Status()
	b, _ := json.Marshal(st)
	return string(b), nil
}

func (a *App) PilotEnabled() bool {
	return a.cfg != nil && a.cfg.PilotEnabled()
}

func (a *App) SavePilotEnabled(on bool) error {
	if a.cfg == nil {
		return nil
	}
	if !on {
		a.ensurePilot().Stop("disabled")
	}
	return a.cfg.SetPilotEnabled(on)
}
