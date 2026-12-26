package paintutil_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSupportingTypeTracksLocalTokens(t *testing.T) {
	base := theme.Resolve(theme.AppearanceLight, false)
	other := *theme.Resolve(theme.AppearanceBlack, false)
	other.Typography.Caption += 3
	other.Typography.Micro += 2
	other.Radius.Control += 4

	render := func(shared bool) [][]byte {
		local := ui.NewSignal(base)
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				text := func(label string, style s.Attr) { ui.Text(label).Style(style) }
				if shared {
					text("Caption", paintutil.Caption(local))
					text("Micro", paintutil.MicroCaption(local))
					text("Notice", paintutil.DangerCaption(local))
					text("Label", paintutil.PrimaryLabel(local))
					ui.Box().Style(s.Size(56, 32), s.Background(base.Text.Primary), paintutil.ControlRadius(local))
					return
				}
				ui.DynamicOn(local.Get, func(t *theme.Tokens) {
					text("Caption", s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Tertiary)))
					text("Micro", s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Tertiary)))
					text("Notice", s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Status.Danger.Text)))
					text("Label", s.Of(s.FontSize(t.Typography.Label), s.TextColor(t.Text.Primary)))
					ui.Box().Style(s.Size(56, 32), s.Background(base.Text.Primary), s.Radius(t.Radius.Control))
				})
			})
		}, 180, 200)
		defer tt.Close()
		var frames [][]byte
		for _, next := range []*theme.Tokens{base, &other, base} {
			local.Set(next)
			tt.Frame()
			frames = append(frames, tt.Image().Pix)
		}
		return frames
	}
	want, got := render(false), render(true)
	if bytes.Equal(want[0], want[1]) {
		t.Fatal("local token change did not affect reference pixels")
	}
	for i := range want {
		if !bytes.Equal(got[i], want[i]) {
			t.Errorf("shared styles differ from local tokens in frame %d", i)
		}
	}
}

func TestHeaderDividerAndFloatingSurfaceAcrossModes(t *testing.T) {
	rgbaOf := func(c s.Color) color.RGBA {
		return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			for _, mutated := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/hc=%t/mutated=%t", mode, hc, mutated), func(t *testing.T) {
					ui.TakeTurn(t)
					resolved := *theme.ResolveOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc, PanelMaterial: theme.PanelSolid}, true)
					if mutated {
						// Invalidate compiled Recipes to exercise the direct fallback branch.
						resolved.Radius.Control += 1
					}
					tokSig := ui.NewSignal(&resolved)
					var dividerHost, popup ui.Element

					tt := ui.NewTester(func() {
						ui.Column().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Padding(12),
							s.Gap(48),
							s.Background(resolved.Surface.Canvas),
						).Children(func() {
							dividerHost = ui.Box().Style(s.Width(120), s.Height(24), paintutil.HeaderDivider(tokSig))
							popup = paintutil.FloatingSurface(ui.Box().Style(s.Width(120), s.Height(40)), tokSig)
						})
					}, 180, 160)
					t.Cleanup(func() {
						internaltest.AssertClean(t, tt)
						tt.Close()
					})

					img := tt.Image()
					db := dividerHost.Bounds()
					wantSep := rgbaOf(theme.Composite(resolved.Border.Separator, resolved.Surface.Canvas))
					if got := img.RGBAAt(int(db.X+db.W/2), int(db.Y+db.H-1)); got != wantSep {
						t.Errorf("HeaderDivider bottom border = %v, want %v", got, wantSep)
					}

					pb := popup.Bounds()
					wantEdgeCol := resolved.Border.Floating
					if resolved.Traits.StrokeElevation {
						wantEdgeCol = resolved.Border.Frame
					}
					popupFill := theme.Composite(resolved.Surface.Overlay, resolved.Surface.Canvas)
					wantPopupEdge := rgbaOf(theme.Composite(wantEdgeCol, popupFill))
					if got := img.RGBAAt(int(pb.X+pb.W/2), int(pb.Y)); got != wantPopupEdge {
						t.Errorf("FloatingSurface top border = %v, want %v", got, wantPopupEdge)
					}
				})
			}
		}
	}
}

func TestTaskTitleStyleStates(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	for _, state := range []uint8{0, 1, 2, 3, 4, 255} {
		got := s.Resolve(paintutil.TaskTitleStyle(tok, state))
		ink, weight := tok.Text.Muted, s.Weight(400)
		if state == 2 {
			ink, weight = tok.Text.Primary, 500
		}
		if state == 4 {
			ink = tok.Status.Danger.Text
		}
		if got.TextColor() != ink || got.FontWeight() != weight || got.Strikethrough() != (state == 3) || got.FontSize() != tok.Typography.Body {
			t.Errorf("incorrect task title style for state %d", state)
		}
	}
}

func TestTransparentSymbolUsesPrimaryInk(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.TokensFor(ui.LightTheme())
	tok.Text.Primary = s.RGB(255, 0, 0)
	render := func(col s.Color) []byte {
		tt := ui.NewTester(func() {
			ui.Text("123").Style(paintutil.TextColorOrPrimary(ui.NewSignal(&tok), func() s.Color { return col }))
		}, 100, 40)
		defer tt.Close()
		return tt.Image().Pix
	}
	expected := render(tok.Text.Primary)
	for _, col := range []s.Color{s.Palette.Accent.Alpha(0), s.LightDark(s.Transparent, s.Palette.Text)} {
		if !bytes.Equal(expected, render(col)) {
			t.Errorf("transparent symbol %v did not use primary ink", col)
		}
	}
}

func TestSupportingInkResolvesSymbolicColors(t *testing.T) {
	tok := theme.TokensFor(ui.DarkTheme())
	white := s.RGB(255, 255, 255)
	tok.Native.Text = white
	tok.Text.Muted = s.Palette.Text
	tok.Selection.Text = s.Palette.Accent
	got := paintutil.SupportingInk(&tok, s.Transparent, white)
	if ratio := theme.ContrastRatio(paintutil.TokenColor(&tok, got), white); ratio < theme.ContrastNormalText {
		t.Fatalf("contrast = %v", ratio)
	}
}
