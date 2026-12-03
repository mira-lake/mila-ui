package stepper_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHorizontalInlineStepperLastStepDetailStaysWithinViewport(t *testing.T) {
	items := []stepper.StepItem{
		{ID: "plan", Title: "Plan", Detail: "Define target scope", State: status.StatusDone},
		{ID: "build", Title: "Build", Detail: "Compile release bundle", State: status.StatusDone},
		{ID: "verify", Title: "Verify", Detail: "Run automated checks", State: status.StatusRunning},
		{ID: "ship", Title: "Publish", Detail: "Roll out package to production channels", State: status.StatusPending},
	}

	var stepperBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			stepperBounds = stepper.Stepper(c, items, stepper.Options{
				Label:        "Release steps",
				Style:        stepper.StepperNumbers,
				ReduceMotion: true,
			}).Bounds()
		})
	}, 720, 220)
	tt.Frame()

	detail, ok := tt.Find("Roll out package to production channels")
	if !ok {
		t.Fatal("missing last step detail text")
	}
	if detail.W < 100 {
		t.Fatalf("last step detail collapsed too narrow: %+v (stepper=%+v)", detail, stepperBounds)
	}
	if detail.X+detail.W > stepperBounds.X+stepperBounds.W+1 {
		t.Fatalf("last step detail overflowed stepper right edge: detail=%+v stepper=%+v", detail, stepperBounds)
	}
}
