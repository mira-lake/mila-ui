package actioncluster_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestClusterAppearanceAndContrastAcrossModes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			name := string(mode)
			if highContrast {
				name += "/high-contrast"
			}
			t.Run(name, func(t *testing.T) {
				opts := theme.AppearanceOptions{Mode: mode, HighContrast: highContrast}
				open := ui.NewSignal(true)
				items := []actioncluster.Item{
					{ID: "note", Label: "Quick note", Icon: icons.FileText(), Shortcut: "1"},
					{ID: "pin", Label: "Pin item", Icon: icons.Pin(), Active: true, KeepOpen: true, Shortcut: "2"},
					{ID: "delete", Label: "Delete item", Icon: icons.Trash2(), Danger: true, Shortcut: "3"},
				}
				h := testkit.New(t, func() {
					ui.Box().Style(
						fillCenter(),
						s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
					).Children(func() {
						actioncluster.Cluster(open, items, actioncluster.Options{
							Label:      prop.Str("Quick actions"),
							CloseLabel: prop.Str("Close actions"),
							Layout:     actioncluster.LayoutFanUp,
						})
					})
				}, testkit.WithSize(420, 320), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
				h.SetScale(2)
				h.Frame()

				tok := h.Tokens().Peek()
				img := h.Image()
				faceBg := testkit.ColorFromStyle(tok.Surface.OverlayOpaque)
				accent := tok.ToneFromSeed(tok.Action.Primary)
				activeFace := testkit.ColorFromStyle(theme.Composite(tok.InlineWash(accent), tok.Surface.OverlayOpaque))
				badgeBg := testkit.ColorFromStyle(theme.WithAlpha8(tok.RestingSurface(tok.Surface.Raised), 255))

				sampleFace := func(b ui.Rect) color.RGBA {
					pt := h.PixelRect(ui.Rect{
						X: b.X + b.W*0.18,
						Y: b.Y + b.H*0.5,
						W: 1,
						H: 1,
					})
					return img.RGBAAt(int(pt.X), int(pt.Y))
				}

				// Verify trigger, normal, active, and danger glyph contrast >= 3:1 against
				// each button's actual sampled rendered face pixel.
				cases := []struct {
					label    string
					role     ui.AccessRole
					wantFace color.RGBA
				}{
					{"Close actions", ui.RoleMenuButton, faceBg},
					{"Quick note", ui.RoleMenuItem, faceBg},
					{"Pin item", ui.RoleMenuItemCheckBox, activeFace},
					{"Delete item", ui.RoleMenuItem, faceBg},
				}
				sampledFaces := make(map[string]color.RGBA, len(cases))
				for _, tc := range cases {
					node := h.MustAccessByRole(tc.role, tc.label)
					b := node.Bounds
					actualFace := sampleFace(b)
					sampledFaces[tc.label] = actualFace
					if !testkit.RGBANear(actualFace, tc.wantFace, 2) {
						t.Errorf("%s (%s) rendered face = %v, want %v", tc.label, name, actualFace, tc.wantFace)
					}
					// Sample inner 60% of the circle to avoid outer stroke/shadow while covering the glyph.
					inset := b.W * 0.2
					glyphArea := h.PixelRect(ui.Rect{
						X: b.X + inset,
						Y: b.Y + inset,
						W: b.W - 2*inset,
						H: b.H - 2*inset,
					})
					peak := testkit.PeakContrast(img, glyphArea, actualFace)
					if peak < theme.ContrastNonText {
						t.Errorf("%s (%s) icon contrast = %.2f, want >= %.1f (actual face=%v)", tc.label, name, peak, theme.ContrastNonText, actualFace)
					}
				}

				// Verify shortcut badge text contrast >= 4.5:1 against badge fill.
				for _, key := range []string{"1", "2", "3"} {
					h.AssertTextContrastWith(key, badgeBg, testkit.TextContrastOptions{InsetPx: 1})
				}

				// In Light/Dark, actual rendered active face pixels must differ visibly from normal item face pixels.
				normalFacePx := sampledFaces["Quick note"]
				activeFacePx := sampledFaces["Pin item"]
				if mode != theme.AppearanceBlack {
					if testkit.RGBANear(activeFacePx, normalFacePx, 2) {
						t.Errorf("%s actual rendered active face %v matched normal item face %v", name, activeFacePx, normalFacePx)
					}
				}

				// In OLED Black and High Contrast, verify the active item's actual painted
				// perimeter border achieves >= 3:1 contrast against both the actual rendered
				// canvas surrounding the circle and the actual active item face.
				if mode == theme.AppearanceBlack || highContrast {
					canvasPx := img.RGBAAt(4, 4)
					pinNode := h.MustAccessByRole(ui.RoleMenuItemCheckBox, "Pin item")
					edgeBand := h.PixelRect(ui.Rect{
						X: pinNode.Bounds.X + pinNode.Bounds.W*0.45,
						Y: pinNode.Bounds.Y - 1,
						W: pinNode.Bounds.W * 0.1,
						H: 4,
					})
					if c := testkit.PeakContrast(img, edgeBand, canvasPx); c < theme.ContrastNonText {
						t.Errorf("%s active item perimeter edge contrast vs canvas = %.2f, want >= %.1f (canvas=%v)", name, c, theme.ContrastNonText, canvasPx)
					}
					if c := testkit.PeakContrast(img, edgeBand, activeFacePx); c < theme.ContrastNonText {
						t.Errorf("%s active item perimeter edge contrast vs active face = %.2f, want >= %.1f (activeFace=%v)", name, c, theme.ContrastNonText, activeFacePx)
					}
				}
			})
		}
	}
}
