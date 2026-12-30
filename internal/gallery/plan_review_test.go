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
	click("Run plan")
	wait()
	if !tt.HasText("Execution started") {
		t.Fatal("missing decision")
	}
}
