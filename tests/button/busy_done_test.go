package button_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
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

func TestLoadingButtonReduceMotionBusyDistinctFromIdleAndDisabled(t *testing.T) {
	render := func(busy, disabled bool) *image.RGBA {
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			ui.Box(c).Fill().Padding(12).Background(theme.TokensOf(c).Surface.Canvas).Children(func() {
				button.LoadingButton(c, "Save", button.Options{
					Style: button.Style{
						Variant:      button.Neutral,
						Busy:         busy,
						Disabled:     disabled,
						ReduceMotion: true,
					},
				})
			})
		}, 180, 64, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		return tt.Image()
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
		confirmed := done
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			ui.Box(c).Fill().Padding(12).Background(theme.TokensOf(c).Surface.Canvas).Children(func() {
				button.HoldButton(c, &confirmed, "Delete", button.HoldButtonOptions{
					Style: button.Style{Variant: button.Danger, Disabled: disabled, ReduceMotion: true},
				})
			})
		}, 200, 64, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		return tt.Image()
	}
	if imagesEqual(renderHold(true, false), renderHold(false, true)) {
		t.Fatal("HoldButton Done state reused Disabled appearance instead of semantic completion styling")
	}

	renderSlide := func(done, disabled bool) *image.RGBA {
		confirmed := done
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			ui.Box(c).Fill().Padding(12).Background(theme.TokensOf(c).Surface.Canvas).Children(func() {
				button.SlideConfirm(c, &confirmed, "Slide to confirm", button.SlideConfirmOptions{
					Variant: button.SlideDanger, Disabled: disabled, ReduceMotion: true,
				})
			})
		}, 280, 64, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		return tt.Image()
	}
	if imagesEqual(renderSlide(true, false), renderSlide(false, true)) {
		t.Fatal("SlideConfirm Done state reused Disabled appearance instead of semantic completion styling")
	}
}

func TestHoldButtonQuietDoneRemainsBorderless(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()

	renderQuiet := func(done, disabled bool) (*image.RGBA, ui.Rect) {
		confirmed := done
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, app)
			ui.Box(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
				button.HoldButton(c, &confirmed, "Archive", button.HoldButtonOptions{
					Style: button.Style{Variant: button.Quiet, Disabled: disabled, ReduceMotion: true},
				})
			})
		}, 200, 72, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		btn, ok := tt.AccessByRole(ui.RoleButton, "")
		if !ok {
			t.Fatal("missing hold button")
		}
		return tt.Image(), btn.Bounds
	}

	doneImg, doneBounds := renderQuiet(true, false)
	disabledImg, _ := renderQuiet(false, true)
	if imagesEqual(doneImg, disabledImg) {
		t.Fatal("Quiet HoldButton Done state looks identical to Disabled")
	}

	// Top edge midpoint of a borderless Quiet Done button must match the
	// interior success surface fill rather than a success border outline.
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
