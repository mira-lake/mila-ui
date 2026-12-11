package button_test

import (
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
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
						Variant:      button.Neutral,
						Busy:         busy,
						Disabled:     disabled,
						ReduceMotion: true,
					},
				})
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

func TestHoldAndSlideDoneStatesDistinctFromDisabled(t *testing.T) {
	renderHold := func(done, disabled bool) *image.RGBA {
		confirmed := ui.NewSignal(done)
		tt := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(12),
				s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
			).Children(func() {
				button.HoldButton(confirmed, "Delete", button.HoldButtonOptions{
					Style: button.Style{Variant: button.Danger, Disabled: disabled, ReduceMotion: true},
				})
			})
		}, testkit.WithSize(200, 64), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.Frame()
		return cloneRGBA(tt.Image())
	}
	if imagesEqual(renderHold(true, false), renderHold(false, true)) {
		t.Fatal("HoldButton Done state reused Disabled appearance instead of semantic completion styling")
	}

	renderSlide := func(done, disabled bool) *image.RGBA {
		confirmed := ui.NewSignal(done)
		tt := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(12),
				s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
			).Children(func() {
				button.SlideConfirm(confirmed, "Slide to confirm", button.SlideConfirmOptions{
					Variant: button.SlideDanger, Disabled: disabled, ReduceMotion: true,
				})
			})
		}, testkit.WithSize(280, 64), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.Frame()
		return cloneRGBA(tt.Image())
	}
	if imagesEqual(renderSlide(true, false), renderSlide(false, true)) {
		t.Fatal("SlideConfirm Done state reused Disabled appearance instead of semantic completion styling")
	}
}

func TestHoldButtonQuietDoneRemainsBorderless(t *testing.T) {
	var tok *theme.Tokens
	renderQuiet := func(done, disabled bool) (*image.RGBA, ui.Rect) {
		confirmed := ui.NewSignal(done)
		tt := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(16),
				s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
			).Children(func() {
				button.HoldButton(confirmed, "Archive", button.HoldButtonOptions{
					Style: button.Style{Variant: button.Quiet, Disabled: disabled, ReduceMotion: true},
				})
			})
		}, testkit.WithSize(200, 72), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tok = tt.Tokens().Peek()
		tt.Frame()
		btn := tt.MustAccessByRole(ui.RoleButton, "")
		return cloneRGBA(tt.Image()), btn.Bounds
	}

	doneImg, doneBounds := renderQuiet(true, false)
	disabledImg, _ := renderQuiet(false, true)
	if imagesEqual(doneImg, disabledImg) {
		t.Fatal("Quiet HoldButton Done state looks identical to Disabled")
	}

	edgePix := doneImg.RGBAAt(int(doneBounds.X+doneBounds.W/2), int(doneBounds.Y))
	interiorPix := doneImg.RGBAAt(int(doneBounds.X+doneBounds.W/2), int(doneBounds.Y+4))
	borderRGBA := color.RGBA{R: tok.Status.Success.Border.R, G: tok.Status.Success.Border.G, B: tok.Status.Success.Border.B, A: 255}
	diff := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	if edgePix == borderRGBA || diff(edgePix.R, interiorPix.R)+diff(edgePix.G, interiorPix.G)+diff(edgePix.B, interiorPix.B) > 3 {
		t.Fatalf("completed Quiet HoldButton gained unexpected border: top-edge=%v interior=%v (border=%v)", edgePix, interiorPix, borderRGBA)
	}
}
