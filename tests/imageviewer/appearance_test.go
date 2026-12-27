package imageviewer_test

import (
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderViewerAppearance(t *testing.T, window *ui.Theme, appearance *theme.Appearance, item imageviewer.Item, width float32) *testkit.Harness {
	t.Helper()
	var state imageviewer.State
	state.Open(item)
	h := testkit.New(t, func() {
		c := ui.Current()
		if appearance != nil {
			theme.AdoptAppearance(appearance)
			if window != nil && window != appearance.Theme {
				c.SetTheme(window)
			}
		} else if window != nil {
			c.SetTheme(window)
		}
		ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(188, 180, 172)))
		imageviewer.Viewer(&state, imageviewer.Options{
			Actions: func() { ui.Button("Save") },
		})
	}, testkit.WithSize(width, 400), testkit.WithoutTheme(), testkit.WithPreferences(ui.Preferences{ReduceMotion: true}))
	h.SetLocale("en")
	if _, ok := h.AccessByRole(ui.RoleButton, "Close image viewer"); !ok || !h.HasText(item.Metadata) {
		t.Fatal("missing viewer toolbar or metadata")
	}
	return h
}

func TestViewerIgnoresForeignAppearance(t *testing.T) {
	bitmap := solidBitmap(100, 80)
	for _, pair := range []struct{ window, foreign theme.AppearanceMode }{
		{theme.AppearanceLight, theme.AppearanceBlack},
		{theme.AppearanceDark, theme.AppearanceLight},
		{theme.AppearanceBlack, theme.AppearanceLight},
		{theme.AppearanceLight, theme.AppearanceLight}, // Independent themes in the same mode.
	} {
		window := theme.NewAppearance(theme.AppearanceOptions{Mode: pair.window}).Theme
		foreign := theme.NewAppearance(theme.AppearanceOptions{Mode: pair.foreign, HighContrast: true, PanelMaterial: theme.PanelTranslucent})
		foreign.Overlay = s.RGB(208, 67, 150).Alpha(float32(foreign.Overlay.A) / 255)
		for _, tc := range []struct {
			name  string
			item  imageviewer.Item
			width float32
			text  string
		}{
			{"image", imageviewer.Item{Image: bitmap, Caption: "Figure caption"}, 640, "Figure caption"},
			{"empty", imageviewer.Item{}, 640, "Image unavailable"},
			{"loading", imageviewer.Item{Loading: true}, 400, "Loading high-resolution image…"},
			{"error", imageviewer.Item{Error: "Image failed"}, 400, "Image failed"},
		} {
			t.Run(string(pair.window)+"/"+string(pair.foreign)+"/"+tc.name, func(t *testing.T) {
				item := tc.item
				item.Metadata = "Figure metadata"
				reference := renderViewerAppearance(t, window, nil, item, tc.width)
				if !reference.HasText(tc.text) {
					t.Fatalf("missing %q in window-theme reference", tc.text)
				}
				// Compare the whole frame, including matte, scrim, floating panels and corner strokes.
				want := reference.Image()
				got := renderViewerAppearance(t, window, foreign, item, tc.width).Image()
				for y := range want.Rect.Dy() {
					for x := range want.Rect.Dx() {
						if g, w := got.RGBAAt(x, y), want.RGBAAt(x, y); g != w {
							t.Fatalf("pixel (%d, %d) with foreign appearance = %v, with window theme = %v", x, y, g, w)
						}
					}
				}
			})
		}
	}
}

func TestViewerMatchingAppearanceMaterial(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true, PanelMaterial: theme.PanelTranslucent})
			app.Overlay = s.RGB(208, 67, 150).Alpha(float32(app.Overlay.A) / 255)
			// The appearance retains its explicit contrast setting with a custom native focus width.
			app.Theme.FocusRingWidth = 2
			h := renderViewerAppearance(t, app.Theme, app, imageviewer.Item{Caption: "Figure caption", Metadata: "Figure metadata"}, 640)
			bounds := func(label string) ui.Rect {
				t.Helper()
				r, ok := h.Find(label)
				if !ok {
					t.Fatalf("missing %q", label)
				}
				return r
			}
			zoom := bounds("Zoom in")
			status := bounds("Image unavailable")
			caption := bounds("Figure caption")
			// Sample clear padding and a straight edge of each surface.
			panels := []struct {
				name       string
				face, edge image.Point
			}{
				{"toolbar", image.Pt(int(zoom.X)-2, int(zoom.Y+zoom.H/2)), image.Pt(int(zoom.X+zoom.W/2), 12)},
				{"status", image.Pt(int(status.X-4), int(status.Y+status.H/2)), image.Pt(int(status.X)-21, int(status.Y+status.H/2))},
				{"caption", image.Pt(int(caption.X+caption.W/2), int(caption.Y+caption.H)+2), image.Pt(int(caption.X+caption.W/2), int(caption.Y+caption.H)+6)},
			}
			normal := h.Image()
			h.SetPreferences(ui.Preferences{ReduceTransparency: true})
			opaque := h.Image()
			// An opaque tint and a translucent tint can need different edge colors.
			solidApp := *app
			solidApp.Overlay = theme.WithAlpha8(app.Overlay, 255)
			tok := solidApp.Tokens()
			face, edge := solidApp.Overlay, tok.Border.Control
			glassEdge := app.TokensPtr().Border.Control
			if mode == theme.AppearanceBlack {
				edge = tok.OLEDFrameBorder(theme.OLEDFrameRest)
				face = s.RGB(0, 0, 0)
				if got := opaque.RGBAAt(640-16-14, 12); got != opaquePixel(edge) {
					t.Errorf("OLED toolbar near-corner border = %v, want %v", got, edge)
				}
				glassEdge = edge
			} else if ratio := theme.ContrastRatio(edge, face); ratio < theme.ContrastNonText {
				t.Errorf("opaque high-contrast edge ratio = %.3f", ratio)
			}
			for _, panel := range panels {
				p := panel.face
				fill, solid := normal.RGBAAt(p.X, p.Y), opaque.RGBAAt(p.X, p.Y)
				if solid != opaquePixel(face) {
					t.Errorf("%s opaque face = %v, want %v", panel.name, solid, face)
				}
				if mode == theme.AppearanceBlack && fill != solid {
					t.Errorf("%s OLED face = %v, want opaque black", panel.name, fill)
				}
				if mode != theme.AppearanceBlack && fill == solid {
					t.Errorf("%s translucent face = %v, identical to opaque tint", panel.name, fill)
				}
				if got := normal.RGBAAt(panel.edge.X, panel.edge.Y); got != opaquePixel(glassEdge) {
					t.Errorf("%s original high-contrast edge = %v, want %v", panel.name, got, glassEdge)
				}
				if got := opaque.RGBAAt(panel.edge.X, panel.edge.Y); got != opaquePixel(edge) {
					t.Errorf("%s high-contrast edge = %v, want %v", panel.name, got, edge)
				}
			}
		})
	}
}

func opaquePixel(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
}
