package pixelbutton_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pixelbutton"
)

func TestPixelButtonZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	busy := ui.NewSignal(false)
	showRetry := ui.NewSignal(false)
	clicks := 0

	testkit.AssertStandardIdleAndUnmount(t, testkit.IdleUnmountConfig{
		Width:  420,
		Height: 180,
		Locale: "en",
		Build: func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				pixelbutton.Button("Compact context", pixelbutton.Options{
					Motion:       pixelbutton.Ripple,
					SummaryGlyph: true,
					Style:        button.Style{Size: button.Small, Busy: busy.Get},
					Icon:         icons.Minimize2,
				}).Key("pixel-btn").OnClick(func() { clicks++ })

				ui.Show(showRetry, func() {
					retry := button.Button("Retry", button.Options{
						Style: button.Style{Size: button.Small},
					}).Key("retry-btn")
					pixelbutton.RetryField(retry)
				})
			})
		},
		Interact: func(h *testkit.Harness) {
			h.MustClick("Compact context")
			if clicks != 1 {
				t.Fatalf("click count = %d, want 1", clicks)
			}
			// Drive an active busy pulse, then return to idle and let it settle.
			busy.Set(true)
			h.Frame()
			h.Advance(120 * time.Millisecond)
			busy.Set(false)
			h.MoveTo(ui.Point{X: 0, Y: 0})
			h.Advance(1500 * time.Millisecond)
		},
		BeforeUnmount: func(h *testkit.Harness) {
			// Unmount while both the busy shimmer and continuous RetryField are active.
			busy.Set(true)
			showRetry.Set(true)
			h.Frame()
			h.Advance(60 * time.Millisecond)
		},
	})
}
