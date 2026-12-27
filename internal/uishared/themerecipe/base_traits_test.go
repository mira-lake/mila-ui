package themerecipe_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToggleAndRangeTraits(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	// Give the candidate ink enough contrast against every active surface.
	tok.Action.InlineHover = s.RGB(0, 0, 0)
	tok.Text.Primary = s.RGB(10, 10, 10)
	tok.Selection.Surface = s.RGB(250, 250, 250)
	tok.Selection.SurfaceHover = s.RGB(235, 235, 235)
	tok.Selection.SurfacePressed = s.RGB(220, 220, 220)
	tok.Selection.Border = s.RGB(20, 50, 80)
	tok.Border.Subtle = s.RGB(180, 190, 200)
	active := s.RGB(255, 255, 255)
	for bits := range 64 {
		tok.Traits.SuppressShadows = bits&16 != 0
		tok.ReduceTransparency = bits&32 != 0
		hc, stroke := bits&1 != 0, bits&2 != 0
		tok.HighContrast = hc
		tok.Traits.StrokeElevation = stroke
		tok.Traits.StrongBorders = bits&4 != 0
		tok.Traits.FlatRestingSurfaces = bits&8 != 0

		border := themerecipe.RangeMiddleBorder(&tok)
		var ink s.Color
		if hc {
			ink = tok.Selection.Border
		} else if stroke {
			ink = tok.Border.Subtle
		}
		if s.Resolve(border).BorderColor() != ink || (border == (s.Attr{})) != (!hc && !stroke) {
			t.Fatalf("range border with flags %06b", bits)
		}

		label := themerecipe.ToggleLabel(&tok, active, true, false)
		wantInk := tok.Action.InlineHover
		if hc {
			wantInk = tok.Text.Primary
		}
		if label.Ink != wantInk || label.Focus != (s.Attr{}) {
			t.Fatalf("selected label with flags %06b", bits)
		}
		off := themerecipe.ToggleLabel(&tok, active, false, false)
		if off.Ink != tok.Text.Muted || off.Focus == (s.Attr{}) || off.Hover == (s.Attr{}) {
			t.Fatalf("inactive label with flags %06b", bits)
		}

		for _, busy := range []bool{false, true} {
			face := themerecipe.CheckedToggle(&tok, busy)
			fill, ink, edge := tok.Selection.Surface, tok.Selection.Text, tok.Selection.Border
			hover, press := tok.Selection.SurfaceHover, tok.Selection.SurfacePressed
			var weight s.Attr
			if stroke {
				fill, ink, edge = tok.Surface.Canvas, tok.Text.Primary, tok.Text.Primary
				hover, press, weight = fill, fill, s.FontWeight(s.Semibold)
			} else if busy {
				hover, press = fill, fill
			}
			if face.Fill != fill || face.Ink != ink || face.Edge != edge || face.Hover != hover || face.Pressed != press || face.Weight != weight {
				t.Fatalf("checked face with flags %06b, busy=%t", bits, busy)
			}
		}
		hover, press, edge := tok.Selection.Surface, tok.Selection.SurfaceHover, tok.Selection.Border
		disabled := themerecipe.CapsulePlan{Fill: tok.Disabled.Border, Edge: tok.Disabled.Border}
		if stroke {
			hover, press, edge = tok.Selection.SurfaceHover, tok.Selection.SurfacePressed, tok.Text.Primary
			disabled = themerecipe.CapsulePlan{Fill: tok.Disabled.Surface, Edge: tok.Disabled.Icon}
		}
		if themerecipe.ToggleFeedback(&tok, tok.Native, active, true, false) != hover || themerecipe.ToggleFeedback(&tok, tok.Native, active, true, true) != press {
			t.Fatalf("hover or press feedback with flags %06b", bits)
		}
		if face := themerecipe.ToggleCapsule(&tok, tok.Native, active, false); face.Fill != active || face.Edge != edge {
			t.Fatalf("enabled capsule with flags %06b", bits)
		}
		if face := themerecipe.ToggleCapsule(&tok, tok.Native, active, true); face != disabled {
			t.Fatalf("disabled capsule with flags %06b", bits)
		}
	}
}

func TestMenuSurfaceTraits(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	white := colorcore.RGBA8{R: 255, G: 255, B: 255, A: 255}
	pal := menucore.ItemStylePalette{
		SurfaceOverlay: white, SurfaceCanvas: white,
		TextPrimary: colorcore.RGBA8{A: 255}, TextMuted: colorcore.RGBA8{R: 15, A: 255},
		DisabledText: colorcore.RGBA8{G: 20, A: 255}, DisabledIcon: colorcore.RGBA8{B: 22, A: 255},
	}
	hold := menucore.HoldPalette{EntryVisualPalette: menucore.EntryVisualPalette{ItemStylePalette: pal, StatusDangerOnFill: white}}
	hold.StatusDangerSurfaceHover = colorcore.RGBA8{R: 90, A: 255}
	hold.StatusDangerSurfacePressed = colorcore.RGBA8{R: 120, A: 255}
	for bits := range 64 {
		tok.Traits.SuppressShadows = bits&16 != 0
		tok.ReduceTransparency = bits&32 != 0
		flat := bits&1 != 0
		tok.Traits.FlatRestingSurfaces = flat
		tok.Traits.StrongBorders = bits&2 != 0
		tok.Traits.StrokeElevation = bits&4 != 0
		tok.HighContrast = bits&8 != 0
		normal := themerecipe.MenuItem(&tok, pal, false, false, false, false)
		border := s.Resolve(s.BorderWidth(2), s.BorderColor(tok.Text.Primary), normal.Border)
		if normal.Ink != theme.SRGBA8(0, 0, 0, 255) || border.BorderWidth() != 0 || border.BorderColor() != s.Transparent {
			t.Fatalf("resting row with flags %06b", bits)
		}
		selected := themerecipe.MenuItem(&tok, pal, true, false, false, false)
		if selected.Border != (s.Attr{}) || selected.Ink != normal.Ink {
			t.Fatalf("selected row with flags %06b", bits)
		}
		if got := themerecipe.MenuItem(&tok, pal, false, true, true, true); got.Ink != theme.SRGBA8(0, 20, 0, 255) {
			t.Fatalf("disabled row with flags %06b", bits)
		}
		if themerecipe.MenuFooterInk(&tok, pal, false, false, false) != pal.TextMuted ||
			themerecipe.MenuFooterInk(&tok, pal, true, true, false) != pal.TextPrimary ||
			themerecipe.MenuFooterInk(&tok, pal, true, true, true) != pal.DisabledIcon {
			t.Fatalf("footer ink with flags %06b", bits)
		}
		want := hold.StatusDangerSurfaceHover
		if flat {
			want = hold.StatusDangerSurfacePressed
		}
		if got := themerecipe.MenuHold(&tok, hold, menucore.HoldColorSpec{Danger: true}); got.Fill != want {
			t.Fatalf("hold fill with flags %06b", bits)
		}
	}
}
