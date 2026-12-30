package gallery

import (
	"testing"
	"time"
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
