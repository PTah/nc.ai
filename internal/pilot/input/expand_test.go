package input

import (
	"testing"

	"notcursor.ai/app/internal/pilot/spec"
)

func TestDoubleClickIsTwoPresses(t *testing.T) {
	ops, err := Expand(spec.ModeUI, spec.Intent{Kind: "dblclick", X: 2, Y: 3}, spec.Frame{ModelW: 10, ModelH: 10, NativeW: 10, NativeH: 10})
	if err != nil {
		t.Fatal(err)
	}
	downs := 0
	for _, op := range ops {
		if op.Kind == spec.OpMouseBtn && op.Down {
			downs++
		}
	}
	if downs != 2 {
		t.Fatalf("dblclick downs=%d ops=%+v", downs, ops)
	}
}

func TestSwitchDoesNotExpandToInput(t *testing.T) {
	ops, err := Expand(spec.ModeUI, spec.Intent{Kind: "switch", Title: "EDHub"}, spec.Frame{ModelW: 10, ModelH: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) != 0 {
		t.Fatalf("switch must not inject, got %+v", ops)
	}
}

func TestMouseRelRejectedInUI(t *testing.T) {
	_, err := Expand(spec.ModeUI, spec.Intent{Kind: "look", DX: 4, DY: 1}, spec.Frame{ModelW: 10, ModelH: 10})
	if err == nil {
		t.Fatal("expected mouse_rel reject")
	}
}

func TestRealtimeClickUsesAbs(t *testing.T) {
	ops, err := Expand(spec.ModeRealtime, spec.Intent{Kind: "click", X: 1, Y: 1}, spec.Frame{ModelW: 10, ModelH: 10, NativeW: 10, NativeH: 10})
	if err != nil {
		t.Fatal(err)
	}
	if ops[0].Kind != spec.OpMouseAbs {
		t.Fatalf("hud click %+v", ops[0])
	}
}

func TestLookSplitsAndHoldStaysDown(t *testing.T) {
	ops, err := Expand(spec.ModeRealtime, spec.Intent{Kind: "look", DX: 80, DY: -10}, spec.Frame{})
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) < 3 {
		t.Fatalf("look must split, got %d", len(ops))
	}
	sum := 0
	for _, op := range ops {
		if op.Kind != spec.OpMouseRel {
			t.Fatalf("%+v", op)
		}
		sum += op.DX
	}
	if sum != 80 {
		t.Fatalf("dx sum %d", sum)
	}
	hold, err := Expand(spec.ModeRealtime, spec.Intent{Kind: "hold", Key: "key_w"}, spec.Frame{})
	if err != nil {
		t.Fatal(err)
	}
	if len(hold) != 1 || hold[0].Kind != spec.OpKeyDown {
		t.Fatalf("hold0 %+v", hold)
	}
}

func TestBtnHoldTimedAndOpen(t *testing.T) {
	open, err := Expand(spec.ModeRealtime, spec.Intent{Kind: "btn_hold"}, spec.Frame{})
	if err != nil {
		t.Fatal(err)
	}
	if len(open) != 1 || !open[0].Down {
		t.Fatalf("open btn_hold %+v", open)
	}
	timed, err := Expand(spec.ModeUI, spec.Intent{Kind: "btn_hold", HoldMs: 40}, spec.Frame{})
	if err != nil {
		t.Fatal(err)
	}
	if len(timed) != 3 || timed[1].Kind != spec.OpWait || timed[2].Down {
		t.Fatalf("timed btn_hold %+v", timed)
	}
}

func TestMixMouseAbsRel(t *testing.T) {
	if !MixMouse(spec.Op{Kind: spec.OpMouseAbs}, spec.Op{Kind: spec.OpMouseRel}) {
		t.Fatal("expected mix")
	}
}

func TestClickMapsThroughModelToScreen(t *testing.T) {
	fr := spec.Frame{NativeW: 1920, NativeH: 1080, ModelW: 1280, ModelH: 720, OriginX: 1920, OriginY: 0}
	ops, err := Expand(spec.ModeUI, spec.Intent{Kind: "click", X: 640, Y: 360}, fr)
	if err != nil {
		t.Fatal(err)
	}
	if ops[0].Kind != spec.OpMouseAbs || ops[0].X != 2880 || ops[0].Y != 540 {
		t.Fatalf("abs %+v", ops[0])
	}
}

func TestUnknownKeyRejected(t *testing.T) {
	_, err := Expand(spec.ModeUI, spec.Intent{Kind: "hotkey", Keys: []string{"ctrl", "banana"}}, spec.Frame{})
	if err == nil {
		t.Fatal("expected unknown key")
	}
}
