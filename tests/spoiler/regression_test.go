package spoiler_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spoiler"
)

func TestSpoilerPointerMoveSkipsRepaintWhenRevealedOrNonPointerVariant(t *testing.T) {
	t.Run("grain-hidden-ignores-pointer-move", func(t *testing.T) {
		var st spoiler.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				spoiler.Text(&st, "sk-live-secret-token", spoiler.Options{
					Label:   prop.Str("API key"),
					Variant: spoiler.Grain,
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		btn := h.MustAccessByRole(ui.RoleButton, "Show API key")
		p1 := ui.Point{X: btn.Bounds.X + 20, Y: btn.Bounds.Y + btn.Bounds.H/2}
		p2 := ui.Point{X: btn.Bounds.X + 25, Y: btn.Bounds.Y + btn.Bounds.H/2}
		h.MoveTo(p1)
		h.Frame()

		before := h.Stats()
		h.MoveTo(p2)
		h.Frame()
		if painted := h.Stats().Painted - before.Painted; painted != 0 {
			t.Fatalf("Grain spoiler repainted on pointer move within bounds: painted=%d", painted)
		}
	})

	t.Run("pixel-revealed-ignores-pointer-move", func(t *testing.T) {
		var st spoiler.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				spoiler.Text(&st, "sk-live-secret-token", spoiler.Options{
					Label:   prop.Str("API key"),
					Variant: spoiler.Pixel,
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)
		h.MustClick("Show API key")
		h.SettleMotion(time.Second)

		btn := h.MustAccessByRole(ui.RoleButton, "Hide API key")
		p1 := ui.Point{X: btn.Bounds.X + 20, Y: btn.Bounds.Y + btn.Bounds.H/2}
		p2 := ui.Point{X: btn.Bounds.X + 25, Y: btn.Bounds.Y + btn.Bounds.H/2}
		h.MoveTo(p1)
		h.Frame()

		before := h.Stats()
		h.MoveTo(p2)
		h.Frame()
		if painted := h.Stats().Painted - before.Painted; painted != 0 {
			t.Fatalf("revealed Pixel spoiler repainted on pointer move: painted=%d", painted)
		}
	})
}
