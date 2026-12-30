package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPlanReviewWorkflow(t *testing.T) {
	st := New()
	t.Cleanup(st.Close)
	st.ComponentsOnly = true
	st.RestoreBrowserLocation("#components/PlanReview-01")
	tt := newGalleryTester(t, st.View, 1510, 1060, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	wait := func() {
		for range 20 {
			tt.Advance(350 * time.Millisecond)
			tt.Frame()
		}
	}
	if !tt.HasText("Which fields should we save?") || !tt.HasText("Edited · Compare") {
		t.Fatal("missing sample review")
	}
	click("Open plan")
	wait()
	if !tt.HasText("Record progress") {
		t.Fatal("missing plan")
	}
	click("Ask AI to revise")
	wait()
	if !tt.HasText("Revision requested") {
		t.Fatal("missing history")
	}
	if !tt.HasText("Recovery drill") || !tt.HasText("v2") {
		t.Fatal("new version did not replace the open panel")
	}
	click("Run plan")
	wait()
	if !tt.HasText("Execution started") {
		t.Fatal("missing decision")
	}
}

func TestPlanReviewWorkbench(t *testing.T) {
	st := New()
	t.Cleanup(st.Close)
	st.ComponentsOnly = true
	st.RestoreBrowserLocation("#components/PlanReview-01")
	tt := newGalleryTester(t, st.View, 1720, 1100, reducedMotionTesterOptions)
	tt.SetLocale("en")
	settle := func() {
		for range 5 {
			tt.Frame()
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		settle()
	}
	settle()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Navigation divider"); !ok {
		t.Fatal("missing conversation list")
	}
	click("Open plan")
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider"); !ok {
		t.Fatal("missing plan divider")
	}
	demo := st.planReview
	if demo == nil || demo.open.Peek() == nil {
		t.Fatal("missing current review")
	}
	click("Original-size preview")
	if st.planReview != demo || !tt.HasText("Back to details") || demo.open.Peek() == nil {
		t.Fatal("preview lost the open plan")
	}
	for range 20 {
		tt.Advance(350 * time.Millisecond)
		tt.Frame()
	}
	if !tt.HasText("Record progress") {
		t.Fatal("preview lost the streaming plan")
	}
	click("Back to details")
	if st.planReview != demo || demo.open.Peek() == nil || !tt.HasText("Record progress") {
		t.Fatal("return lost the review")
	}
	tt.Resize(1280, 1100)
	settle()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Navigation divider"); ok {
		t.Fatal("session list did not collapse")
	}
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider"); !ok {
		t.Fatal("expected two panes")
	}
	click("Toggle conversations")
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider"); ok || !tt.HasText("Record progress") {
		t.Fatal("a narrow review must cover the conversation")
	}
	click("Close panel")
	tt.Resize(1720, 1100)
	settle()
	if field, ok := tt.AccessByRole(ui.RoleTextField, "Message"); !ok || field.Bounds.W > 600 {
		t.Fatalf("missing or unbounded composer: %+v", field)
	}
}
