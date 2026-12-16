package button_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLoadingButtonReduceMotionBusyDistinctFromIdleAndDisabled(t *testing.T) {
	render := func(busy, disabled bool) *image.RGBA {
		tt := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(12),
				s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
			).Children(func() {
				button.LoadingButton("Save", button.Options{
					Style: button.Style{
						Variant: button.Neutral,
						Busy:    prop.Flag(busy),
					},
				}).Disabled(disabled)
			})
		}, testkit.WithSize(180, 64), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.Frame()
		return tt.SnapshotRGBA()
	}

	idleImg := render(false, false)
	busyImg := render(true, false)
	disabledImg := render(false, true)
	if testkit.ImagesEqual(busyImg, idleImg) {
		t.Fatal("ReduceMotion LoadingButton busy state looks identical to idle")
	}
	if testkit.ImagesEqual(busyImg, disabledImg) {
		t.Fatal("ReduceMotion LoadingButton busy state looks identical to disabled")
	}
}
