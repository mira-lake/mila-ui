package shortcut_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func TestKeycapUsesSemanticSurfaceAndEdge(t *testing.T) {
	pixel := func(c s.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%v", mode, hc), func(t *testing.T) {
				pressed := ui.NewSignal(false)
				h := testkit.New(t, func() {
					ui.Row().Style(s.Padding(12)).Children(func() {
						shortcut.Kbd("Space", shortcut.KbdOptions{
							Pressed: pressed.Get,
						}).Label("Space key")
					})
				}, testkit.WithSize(180, 80), testkit.WithMode(mode), testkit.WithHighContrast(hc))

				tok := h.Tokens().Peek()
				for _, down := range []bool{false, true} {
					pressed.Set(down)
					h.Frame()
					key := h.MustAccessByRole(ui.RoleGroup, "Space key")
					r := key.Bounds
					bg, edge := tok.Surface.Inset, tok.Border.Control
					if down {
						bg, edge = theme.Composite(tok.Selection.SurfacePressed, tok.Surface.Canvas), tok.Selection.Border
					}
					img := h.Image()
					if got := img.RGBAAt(int(r.X+r.W/2), int(r.Y)); got != pixel(edge) {
						t.Errorf("pressed=%v edge = %v, want %v", down, got, pixel(edge))
					}
					got := img.RGBAAt(int(r.X)+3, int(r.Y+r.H/2))
					if !pixelWithinRounding(got, pixel(bg)) {
						t.Errorf("pressed=%v surface = %v, want %v", down, got, pixel(bg))
					}
				}
			})
		}
	}
}

// The software renderer rounds source-over blending to 8-bit channels.
func pixelWithinRounding(got, want color.RGBA) bool {
	return got.A == want.A &&
		int(max(got.R, want.R))-int(min(got.R, want.R)) <= 1 &&
		int(max(got.G, want.G))-int(min(got.G, want.G)) <= 1 &&
		int(max(got.B, want.B))-int(min(got.B, want.B)) <= 1
}

func TestRecorderFocusRingSurvivesStatusBorders(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, compact := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/compact=%t", mode, compact), func(t *testing.T) {
				var state shortcut.RecorderState
				chord := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyA))
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
						shortcut.Recorder(chord, &state, shortcut.RecorderOptions{
							BindingID:          prop.Str("edit"),
							Label:              prop.Str("Edit"),
							RecordingPrompt:    prop.Str("Capture"),
							Compact:            compact,
							HideConflictBanner: true,
							Bindings: func() []shortcut.Binding {
								return []shortcut.Binding{{ID: "other", Label: "Other", Chord: shortcut.NewChord(ui.Ctrl, ui.KeyB)}}
							},
						})
						ui.Button("Next")
					})
				}, testkit.WithSize(400, 180), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyEnter)
				ink := h.Tokens().Peek().Focus.Ring
				hasRing := func() bool {
					for _, node := range h.AccessAll() {
						if node.Role != ui.RoleButton || !strings.HasPrefix(node.Name, "Edit:") {
							continue
						}
						b := node.Bounds
						x := int(b.X + b.W/2)
						img := h.Image()
						for y := int(b.Y) - 9; y < int(b.Y); y++ {
							got := img.RGBAAt(x, y)
							if got.R == ink.R && got.G == ink.G && got.B == ink.B {
								return true
							}
						}
					}
					return false
				}
				if !state.Recording() || !hasRing() {
					t.Error("focused recording has no outer focus ring")
				}
				h.Key(ui.Ctrl, ui.KeyB)
				if !state.HasConflict() || !hasRing() {
					t.Error("focused conflict has no outer focus ring")
				}
				h.Key(0, ui.KeyTab)
				if hasRing() {
					t.Error("unfocused trigger retained focus ring")
				}
			})
		}
	}
}
