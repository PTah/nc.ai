package policy

import (
	"context"
	"testing"
	"time"

	"notcursor.ai/app/internal/pilot/spec"
)

func TestControllerLooksAtBrightMarker(t *testing.T) {
	w, h := 32, 16
	pix := make([]byte, w*h*4)
	x := 28
	i := (8*w + x) * 4
	pix[i], pix[i+1], pix[i+2], pix[i+3] = 255, 255, 255, 255
	c := NewController(nil)
	dec, err := c.Decide(context.Background(), spec.Observation{
		Mode:  spec.ModeRealtime,
		Goal:  "дойди до маркера",
		Frame: spec.Frame{ModelW: w, ModelH: h, Pix: pix},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(dec.Actions) == 0 || dec.Actions[0].Kind != "look" || dec.Actions[0].DX <= 0 {
		t.Fatalf("want look right, got %+v", dec)
	}
}

func TestControllerPassesDoubleClickWithoutFlight(t *testing.T) {
	w, h := 32, 16
	pix := make([]byte, w*h*4)
	i := (8*w + 28) * 4
	pix[i], pix[i+1], pix[i+2], pix[i+3] = 255, 255, 255, 255
	c := NewController(&fixedPolicy{dec: spec.Decision{
		Intent:  "копировать систему",
		Actions: []spec.Intent{{Kind: "dblclick", X: 4, Y: 5}},
	}})
	deadline := time.Now().Add(2 * time.Second)
	var dec spec.Decision
	for time.Now().Before(deadline) {
		var err error
		dec, err = c.Decide(context.Background(), spec.Observation{
			Mode:  spec.ModeRealtime,
			Goal:  "скопируй",
			Frame: spec.Frame{ModelW: w, ModelH: h, Pix: pix},
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(dec.Actions) == 1 && dec.Actions[0].Kind == "dblclick" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("want dblclick only, got %+v", dec)
}

func TestControllerPassesSwitch(t *testing.T) {
	c := NewController(&fixedPolicy{dec: spec.Decision{
		Intent:  "к EDHub",
		Actions: []spec.Intent{{Kind: "switch", Title: "EDHub"}},
	}})
	deadline := time.Now().Add(2 * time.Second)
	var dec spec.Decision
	for time.Now().Before(deadline) {
		var err error
		dec, err = c.Decide(context.Background(), spec.Observation{Mode: spec.ModeRealtime, Goal: "скопируй"})
		if err != nil {
			t.Fatal(err)
		}
		if len(dec.Actions) == 1 && dec.Actions[0].Kind == "switch" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("want switch, got %+v", dec)
}

type fixedPolicy struct{ dec spec.Decision }

func (f *fixedPolicy) Name() string { return "fixed" }
func (f *fixedPolicy) Decide(context.Context, spec.Observation) (spec.Decision, error) {
	return f.dec, nil
}

func TestPlanDoesNotChaseMarker(t *testing.T) {
	w, h := 32, 16
	pix := make([]byte, w*h*4)
	i := (8*w + 28) * 4
	pix[i], pix[i+1], pix[i+2], pix[i+3] = 255, 255, 255, 255
	c := NewController(nil)
	dec, err := c.Decide(context.Background(), spec.Observation{
		Mode:  spec.ModeRealtime,
		Goal:  "дойди до маркера",
		Plan:  []spec.PlanStep{{Do: "сесть в лодку", Expect: "виден мотор"}},
		Frame: spec.Frame{ModelW: w, ModelH: h, Pix: pix},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(dec.Actions) != 0 || dec.Intent != "держу шаг" {
		t.Fatalf("plan must wait for the model, got %+v", dec)
	}
}

func TestControllerHoldsForwardWhenCentered(t *testing.T) {
	w, h := 32, 16
	pix := make([]byte, w*h*4)
	i := (8*w + 16) * 4
	pix[i], pix[i+1], pix[i+2], pix[i+3] = 255, 255, 255, 255
	c := NewController(nil)
	dec, err := c.Decide(context.Background(), spec.Observation{
		Mode:  spec.ModeRealtime,
		Frame: spec.Frame{ModelW: w, ModelH: h, Pix: pix},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(dec.Actions) == 0 || dec.Actions[0].Kind != "hold" || dec.Actions[0].Key != "key_w" {
		t.Fatalf("want hold W, got %+v", dec)
	}
}
