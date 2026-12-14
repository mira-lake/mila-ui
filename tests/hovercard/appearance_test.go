package hovercard_test

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type previewHost struct {
	appearance *theme.Appearance
	window     *ui.Theme
	scoped     bool
}

func (h *previewHost) harness(t *testing.T) (*testkit.Harness, *ui.Context) {
	t.Helper()
	var ctx *ui.Context
	th := testkit.New(t, func() {
		ctx = ui.Current()
		build := func() {
			ui.Column().Style(
				s.Width(s.Percent(100)),
				s.Height(s.Percent(100)),
				s.Padding(20),
				s.Background(s.RGB(90, 116, 142)),
			).Children(func() {
				trigger := ui.Button("Reference").Key("reference")
				hovercard.HoverCard(trigger, hovercard.Options{
					Label: prop.Str("Preview"), Width: 200, OpenDelay: -1,
				}, func() { ui.Text("Preview text") })
			})
		}
		if h.scoped {
			theme.WithAppearance(h.appearance, build).Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)))
			return
		}
		if h.appearance != nil {
			theme.AdoptAppearance(h.appearance)
		}
		if h.window != nil && (h.appearance == nil || h.window != h.appearance.Theme) {
			ctx.SetTheme(h.window)
		}
		build()
	}, testkit.WithSize(360, 200))
	return th, ctx
}

func previewPixels(t *testing.T, h *testkit.Harness) (face, border color.RGBA) {
	t.Helper()
	panel, ok := h.AccessByRole(ui.RoleTooltip, "Preview")
	if !ok {
		t.Fatal("preview is closed")
	}
	b := panel.Bounds
	y := int(b.Y + b.H/2)
	img := h.Image()
	return img.RGBAAt(int(b.X+b.W)-6, y), img.RGBAAt(int(b.X), y)
}

func TestPreviewIgnoresForeignAppearance(t *testing.T) {
	for _, tc := range []struct{ window, foreign theme.AppearanceMode }{
		{theme.AppearanceDark, theme.AppearanceLight},
		{theme.AppearanceLight, theme.AppearanceDark},
		{theme.AppearanceBlack, theme.AppearanceLight},
		{theme.AppearanceDark, theme.AppearanceDark},
	} {
		t.Run(string(tc.window)+"/"+string(tc.foreign), func(t *testing.T) {
			window := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.window}).Theme
			foreign := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.foreign, HighContrast: true})
			if tc.window == tc.foreign {
				// Equal native theme values with distinct pointers still belong to different windows.
				*foreign.Theme = *window
				foreign.Overlay = s.RGB(138, 77, 102)
			}
			reference, _ := (&previewHost{window: window}).harness(t)
			actual, _ := (&previewHost{window: window, appearance: foreign}).harness(t)
			moveToHoverTrigger(t, reference, "Reference")
			moveToHoverTrigger(t, actual, "Reference")
			compareFrames := func(phase string, duration time.Duration) {
				t.Helper()
				const frame = time.Second / 60
				for elapsed := time.Duration(0); elapsed <= duration; elapsed += frame {
					if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
						t.Fatalf("%s at %v: pixels differ from nil appearance", phase, elapsed)
					}
					actual.Advance(frame)
					reference.Advance(frame)
				}
			}
			compareFrames("opening", 300*time.Millisecond)
			face, _ := previewPixels(t, reference)
			want := theme.TokensFor(window).Surface.Overlay
			if face != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
				t.Fatalf("reference face = %v, want opaque %v", face, want)
			}
			reference.MoveTo(ui.Point{X: 350, Y: 190})
			actual.MoveTo(ui.Point{X: 350, Y: 190})
			compareFrames("closing", 350*time.Millisecond)
			if _, open := actual.AccessByRole(ui.RoleTooltip, "Preview"); open {
				t.Fatal("preview stayed open after pointer left")
			}
		})
	}
}

func TestPreviewOverlayTint(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, source := range []string{"adopted", "scoped overlay"} {
			t.Run(string(mode)+"/"+source, func(t *testing.T) {
				window := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent, HighContrast: true})
				tint := theme.WithAlpha8(s.RGB(63, 94, 128), window.Overlay.A)
				// Explicit high contrast remains active with a host-customized focus ring.
				window.Theme.FocusRingWidth = 2
				window.Overlay = tint
				host := previewHost{window: window.Theme, appearance: window, scoped: source == "scoped overlay"}
				h, _ := host.harness(t)
				moveToHoverTrigger(t, h, "Reference")
				h.Advance(time.Second)
				want := color.RGBA{R: tint.R, G: tint.G, B: tint.B, A: 255}
				if mode == theme.AppearanceBlack {
					want = color.RGBA{A: 255}
				}
				face, border := previewPixels(t, h)
				if face != want {
					t.Errorf("face = %v, want %v", face, want)
				}
				edge := window.Tokens().Border.Floating
				if mode == theme.AppearanceBlack {
					edge = window.Tokens().OLEDFrameBorder(theme.OLEDFrameRest)
				}
				if border != (color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: 255}) {
					t.Errorf("scoped border = %v, want %v", border, edge)
				}
			})
		}
	}
}

func TestOpenPreviewFollowsWindowTheme(t *testing.T) {
	old := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true})
	host := previewHost{window: old.Theme, appearance: old}
	control := previewHost{window: old.Theme}
	actual, actualCtx := host.harness(t)
	reference, refCtx := control.harness(t)
	for _, h := range []*testkit.Harness{actual, reference} {
		moveToHoverTrigger(t, h, "Reference")
		h.Advance(time.Second)
		previewPixels(t, h)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		nextTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
		actualCtx.SetTheme(nextTheme)
		refCtx.SetTheme(nextTheme)
		actual.Frame()
		reference.Frame()
		face, _ := previewPixels(t, actual)
		want := theme.TokensFor(nextTheme).Surface.Overlay
		if face != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
			t.Fatalf("first %s frame: face = %v, want %v", mode, face, want)
		}
		if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
			t.Fatalf("first %s frame differs from the new window theme alone", mode)
		}
	}
}
