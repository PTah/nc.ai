package policy

import (
	"context"
	"path/filepath"
	"testing"

	"notcursor.ai/app/internal/pilot/spec"
)

func TestParsePlanKeepsSteps(t *testing.T) {
	plan, err := ParsePlan("```json\n{\"steps\":[{\"do\":\"сесть в лодку\",\"expect\":\"виден мотор\"},{\"do\":\"\",\"expect\":\"x\"}]}\n```")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Steps) != 1 || plan.Steps[0].Do != "сесть в лодку" {
		t.Fatalf("%+v", plan)
	}
}

func TestPlannerReadsScreenshot(t *testing.T) {
	chat := &fakeChat{replies: []string{`{"steps":[{"do":"забросить удочку","expect":"леска в воде"}]}`}}
	p := &Planner{Chat: chat, Model: "vision"}
	pix := make([]byte, 8*6*4)
	for i := 3; i < len(pix); i += 4 {
		pix[i] = 255
	}
	plan, err := p.Make(context.Background(), spec.Observation{
		Goal:   "ловить",
		Target: spec.Target{Exe: "rf4_x64.exe", Title: "Russian Fishing 4"},
		Frame:  spec.Frame{ModelW: 8, ModelH: 6, NativeW: 8, NativeH: 6, Pix: pix, Seq: 1},
	}, spec.Plan{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !chat.sawImg || len(plan.Steps) != 1 || plan.Goal != "ловить" {
		t.Fatalf("img=%v plan=%+v", chat.sawImg, plan)
	}
}

func TestSkillStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	st := &SkillStore{Dir: filepath.Join(dir, "pilot-skills")}
	in := spec.Plan{Exe: "rf4_x64.exe", Goal: "Ловить  на Куори", Steps: []spec.PlanStep{{Do: "сесть в лодку", Expect: "мотор"}}}
	if err := st.Save(in); err != nil {
		t.Fatal(err)
	}
	got, ok := st.Load("RF4_X64.exe", "ловить на куори")
	if !ok || len(got.Steps) != 1 || got.Steps[0].Do != "сесть в лодку" {
		t.Fatalf("ok=%v got=%+v", ok, got)
	}
}
