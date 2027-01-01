// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 20:56:44
package input

import (
	"fmt"

	"notcursor.ai/app/internal/pilot/capture"
	"notcursor.ai/app/internal/pilot/spec"
)

const maxOps = 64

// Expand turns one Intent into Input ops. Model clicks become screen pixels.
func Expand(mode spec.Mode, in spec.Intent, frame spec.Frame) ([]spec.Op, error) {
	kind := in.Kind
	btn := in.Button
	if btn == "" {
		btn = "left"
	}
	switch kind {
	case "click", "dblclick", "rclick":
		if kind == "rclick" {
			btn = "right"
		}
		ops, err := clickOps(mode, frame, in.X, in.Y, btn)
		if err != nil {
			return nil, err
		}
		if kind == "dblclick" {
			second, err := clickOps(mode, frame, in.X, in.Y, btn)
			if err != nil {
				return nil, err
			}
			ops = append(ops, spec.Op{Kind: spec.OpWait, WaitMs: 50, Source: "controller"})
			ops = append(ops, second...)
		}
		return ops, nil
	case "hover", "move":
		x, y, err := screenOf(frame, in.X, in.Y)
		if err != nil {
			return nil, err
		}
		return []spec.Op{{Kind: spec.OpMouseAbs, X: x, Y: y, Source: "controller"}}, nil
	case "drag":
		x1, y1, err := screenOf(frame, in.X, in.Y)
		if err != nil {
			return nil, err
		}
		x2, y2, err := screenOf(frame, in.X2, in.Y2)
		if err != nil {
			return nil, err
		}
		ops := []spec.Op{
			{Kind: spec.OpMouseAbs, X: x1, Y: y1, Source: "controller"},
			{Kind: spec.OpMouseBtn, Button: btn, Down: true, Source: "controller"},
		}
		for i := 1; i <= 4; i++ {
			x := x1 + (x2-x1)*i/4
			y := y1 + (y2-y1)*i/4
			ops = append(ops, spec.Op{Kind: spec.OpMouseAbs, X: x, Y: y, Source: "controller"})
			ops = append(ops, spec.Op{Kind: spec.OpWait, WaitMs: 16, Source: "controller"})
		}
		ops = append(ops, spec.Op{Kind: spec.OpMouseBtn, Button: btn, Down: false, Source: "controller"})
		return ops, nil
	case "scroll":
		ops := []spec.Op{}
		if in.X != 0 || in.Y != 0 {
			x, y, err := screenOf(frame, in.X, in.Y)
			if err != nil {
				return nil, err
			}
			ops = append(ops, spec.Op{Kind: spec.OpMouseAbs, X: x, Y: y, Source: "controller"})
		}
		wheel := in.Wheel
		if wheel == 0 {
			wheel = 120
		}
		ops = append(ops, spec.Op{Kind: spec.OpWheel, Wheel: wheel, Source: "controller"})
		return ops, nil
	case "type":
		if in.Text == "" {
			return nil, fmt.Errorf("пустой type")
		}
		return []spec.Op{
			{Kind: spec.OpFocus, Source: "controller"},
			{Kind: spec.OpType, Text: in.Text, Source: "controller"},
		}, nil
	case "hotkey":
		if len(in.Keys) == 0 {
			return nil, fmt.Errorf("пустой hotkey")
		}
		// Как и у type: сначала вернуть фокус цели, иначе Ctrl+S уйдёт в
		// чужое окно, если фокус успел смениться.
		ops := []spec.Op{{Kind: spec.OpFocus, Source: "controller"}}
		for _, k := range in.Keys {
			if _, ok := VK(k); !ok {
				return nil, fmt.Errorf("неизвестная клавиша %s", k)
			}
			ops = append(ops, spec.Op{Kind: spec.OpKeyDown, Key: k, Source: "controller"})
		}
		for i := len(in.Keys) - 1; i >= 0; i-- {
			ops = append(ops, spec.Op{Kind: spec.OpKeyUp, Key: in.Keys[i], Source: "controller"})
		}
		return ops, nil
	case "hold":
		if _, ok := VK(in.Key); !ok {
			return nil, fmt.Errorf("неизвестная клавиша %s", in.Key)
		}
		ops := []spec.Op{{Kind: spec.OpKeyDown, Key: in.Key, Source: "controller"}}
		if in.HoldMs > 0 {
			ops = append(ops, spec.Op{Kind: spec.OpWait, WaitMs: in.HoldMs, Source: "controller"})
			ops = append(ops, spec.Op{Kind: spec.OpKeyUp, Key: in.Key, Source: "controller"})
		}
		return ops, nil
	case "release":
		if in.Key != "" {
			if _, ok := VK(in.Key); !ok {
				return nil, fmt.Errorf("неизвестная клавиша %s", in.Key)
			}
			return []spec.Op{{Kind: spec.OpKeyUp, Key: in.Key, Source: "controller"}}, nil
		}
		return []spec.Op{{Kind: spec.OpMouseBtn, Button: btn, Down: false, Source: "controller"}}, nil
	case "btn_hold":
		ops := []spec.Op{{Kind: spec.OpMouseBtn, Button: btn, Down: true, Source: "controller"}}
		if in.HoldMs > 0 {
			ops = append(ops, spec.Op{Kind: spec.OpWait, WaitMs: in.HoldMs, Source: "controller"})
			ops = append(ops, spec.Op{Kind: spec.OpMouseBtn, Button: btn, Down: false, Source: "controller"})
		}
		return ops, nil
	case "look":
		if mode == spec.ModeUI {
			return nil, fmt.Errorf("mouse_rel в ui отвергается")
		}
		return splitLook(in.DX, in.DY), nil
	case "wait":
		ms := in.HoldMs
		if ms <= 0 {
			ms = 200
		}
		return []spec.Op{{Kind: spec.OpWait, WaitMs: ms, Source: "controller"}}, nil
	case "say", "done", "ask", "noop", "switch", "retarget":
		return nil, nil
	default:
		return nil, fmt.Errorf("неизвестный intent %s", kind)
	}
}

func clickOps(mode spec.Mode, frame spec.Frame, x, y int, btn string) ([]spec.Op, error) {
	_ = mode
	sx, sy, err := screenOf(frame, x, y)
	if err != nil {
		return nil, err
	}
	return []spec.Op{
		{Kind: spec.OpMouseAbs, X: sx, Y: sy, Source: "controller"},
		{Kind: spec.OpMouseBtn, Button: btn, Down: true, Source: "controller"},
		{Kind: spec.OpWait, WaitMs: 30, Source: "controller"},
		{Kind: spec.OpMouseBtn, Button: btn, Down: false, Source: "controller"},
	}, nil
}

func screenOf(frame spec.Frame, x, y int) (int, int, error) {
	if frame.ModelW <= 0 || frame.ModelH <= 0 {
		return 0, 0, fmt.Errorf("нет кадра для пересчёта координат")
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= frame.ModelW {
		x = frame.ModelW - 1
	}
	if y >= frame.ModelH {
		y = frame.ModelH - 1
	}
	sx, sy := capture.ModelToScreen(frame, x, y)
	return sx, sy, nil
}

// CheckMode rejects mixed absolute/relative mouse ops for the session mode.
func CheckMode(mode spec.Mode, op spec.Op) error {
	if op.Kind == spec.OpMouseRel && mode == spec.ModeUI {
		return fmt.Errorf("mouse_rel в ui отвергается")
	}
	return nil
}

// MixMouse reports absolute and relative mouse in the same tick.
func MixMouse(a, b spec.Op) bool {
	abs := a.Kind == spec.OpMouseAbs || b.Kind == spec.OpMouseAbs
	rel := a.Kind == spec.OpMouseRel || b.Kind == spec.OpMouseRel
	return abs && rel
}

func splitLook(dx, dy int) []spec.Op {
	const step = 32
	var ops []spec.Op
	for dx != 0 || dy != 0 {
		sx, sy := dx, dy
		if sx > step {
			sx = step
		}
		if sx < -step {
			sx = -step
		}
		if sy > step {
			sy = step
		}
		if sy < -step {
			sy = -step
		}
		ops = append(ops, spec.Op{Kind: spec.OpMouseRel, DX: sx, DY: sy, Source: "controller"})
		dx -= sx
		dy -= sy
	}
	if len(ops) == 0 {
		ops = append(ops, spec.Op{Kind: spec.OpMouseRel, Source: "controller"})
	}
	return ops
}

// QueueCap is the Input queue size.
func QueueCap() int { return maxOps }
