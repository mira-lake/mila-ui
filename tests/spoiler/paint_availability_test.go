package spoiler_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/spoiler"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCoverPaintAvailability(t *testing.T) {
	variants := []struct {
		name    string
		variant spoiler.Variant
	}{
		{"grain", spoiler.Grain},
		{"veil", spoiler.Veil},
		{"pixel", spoiler.Pixel},
	}

	for _, tc := range variants {
		t.Run(tc.name, func(t *testing.T) {
			state := spoiler.NewState()
			paused := ui.NewSignal("")
			left := ui.NewSignal(float32(0))
			top := ui.NewSignal(float32(0))

			const clipW, clipH = float32(160), float32(64)

			h := testkit.New(t, func() {
				scroll := ui.Box().Style(
					s.Width(clipW), s.Height(clipH),
					s.Overflow(s.ScrollBoth),
				).Scrollbars(false).Disabled(func() bool { return paused.Get() == "ancestor" })

				scroll.Children(func() {
					wrap := ui.Box().Style(
						s.Position(s.Absolute),
						s.Left(left), s.Top(top),
					).Disabled(func() bool { return paused.Get() == "late-wrap" })
					wrap.Children(func() {
						el := spoiler.Text(state, "Concealed value", spoiler.Options{
							Width:        140,
							Variant:      tc.variant,
							DisabledFunc: func() bool { return paused.Get() == "explicit" },
						})
						el.Disabled(func() bool { return paused.Get() == "chained" })
					})
				})
				scroll.Disabled(func() bool { return paused.Get() == "late ancestor" || paused.Get() == "ancestor" })
			}, testkit.WithSize(clipW+20, clipH+24), testkit.WithMode(theme.AppearanceLight))

			for _, reason := range []string{"inactive", "hidden", "past right", "past bottom", "explicit", "ancestor", "chained", "late ancestor"} {
				paused.Set(reason)
				switch reason {
				case "inactive":
					h.SetWindowActive(false)
				case "hidden":
					h.SetWindowHidden(true)
				case "past right":
					left.Set(clipW + 2)
				case "past bottom":
					top.Set(clipH + 2)
				}
				h.Frame()
				drainCoverPacer(h)
				beforePainted := h.Stats().Painted
				h.Advance(250 * time.Millisecond)
				if h.Stats().Painted != beforePainted || spoilerScheduled(h) {
					t.Fatalf("%s: %d further paints, scheduled=%t (anim=%t req=%t timers=%d)",
						reason, h.Stats().Painted-beforePainted, spoilerScheduled(h), h.Animating(), h.FrameRequested(), h.Timers())
				}

				paused.Set("")
				left.Set(0)
				top.Set(0)
				h.SetWindowActive(true)
				h.SetWindowHidden(false)
				h.Frame()
				beforePainted = h.Stats().Painted
				h.Advance(250 * time.Millisecond)
				if h.Stats().Painted == beforePainted {
					t.Fatalf("%s: visible indicator did not resume", reason)
				}
			}
		})
	}
}
