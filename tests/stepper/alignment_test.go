package stepper_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

func TestStepperBelowDetailsShareTitleAxis(t *testing.T) {
	items := []stepper.StepItem{
		{ID: "one", Title: "Login", Caption: "Account", Detail: "Check access", State: status.StatusDone},
		{ID: "two", Title: "Verify", Caption: "Identity", Detail: "Check owner", State: status.StatusPending},
	}
	for _, style := range []stepper.Style{stepper.StepperNumbers, stepper.StepperDots} {
		h := testkit.New(t, func() {
			stepper.Stepper(items, stepper.Options{Style: style, LabelsBelow: true})
		}, testkit.WithSize(500, 300), testkit.WithReduceMotion(true))
		h.SettleFrames(2)
		paint := h.Image()
		background := paint.RGBAAt(0, 0)
		inkCenter := func(rect ui.Rect) float64 {
			t.Helper()
			left, right := paint.Bounds().Max.X, -1
			for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
				for x := int(rect.X); x < int(rect.X+rect.W); x++ {
					if paint.RGBAAt(x, y) != background {
						left, right = min(left, x), max(right, x)
					}
				}
			}
			if right < left {
				t.Fatalf("no painted text in %v", rect)
			}
			return float64(left+right) / 2
		}
		for _, item := range items {
			title, ok := h.Find(item.Title)
			if !ok {
				t.Fatal("missing title", item.Title)
			}
			for _, label := range []string{item.Caption, item.Detail} {
				text, ok := h.Find(label)
				if !ok || math.Abs(inkCenter(text)-inkCenter(title)) > 2.5 {
					t.Fatalf("style=%v detail %q not centered under %q: detail=%v title=%v", style, label, item.Title, text, title)
				}
			}
		}
	}
}
