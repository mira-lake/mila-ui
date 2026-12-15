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

func imagesEqual(a, b *image.RGBA) bool {
	if a.Rect != b.Rect || len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	out := image.NewRGBA(src.Rect)
	copy(out.Pix, src.Pix)
	return out
}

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
		return cloneRGBA(tt.Image())
	}

	idleImg := render(false, false)
	busyImg := render(true, false)
	disabledImg := render(false, true)
	if imagesEqual(busyImg, idleImg) {
		t.Fatal("ReduceMotion LoadingButton busy state looks identical to idle")
	}
	if imagesEqual(busyImg, disabledImg) {
		t.Fatal("ReduceMotion LoadingButton busy state looks identical to disabled")
	}
}
