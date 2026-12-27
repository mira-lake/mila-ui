package themerecipe_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/diffspans"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSharedPaintIndependentTraits(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Selection.Outline = s.Palette.Accent
	tok.Action.GhostBorderHover = s.Palette.Focus
	tok.Action.GhostBorderPressed = s.P3(1, 0, 0)
	tok.Border.Strong = s.Transparent
	for mask := range 64 {
		hc, flat, stroke := mask&1 != 0, mask&4 != 0, mask&8 != 0
		tok.HighContrast = hc
		tok.Traits.StrongBorders = mask&2 != 0
		tok.Traits.FlatRestingSurfaces = flat
		tok.Traits.StrokeElevation = stroke
		tok.Traits.SuppressShadows = mask&16 != 0
		tok.ReduceTransparency = mask&32 != 0
		hover, press, selected, tile := s.Transparent, s.Transparent, s.Transparent, tok.Status.Danger.Border
		if hc {
			hover, press, selected, tile = tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed, tok.Selection.Outline, tok.Status.Danger.Text
		}
		for _, tc := range []struct {
			variant           buttonface.Variant
			selected, pressed bool
			want              s.Color
		}{
			{buttonface.Quiet, false, false, hover},
			{buttonface.Quiet, false, true, press},
			{buttonface.Quiet, true, true, selected},
			{buttonface.Neutral, true, true, tok.Selection.Border},
		} {
			if got := buttonface.ResolveActionFace(&tok, tc.variant, false, tc.selected, false, true, tc.pressed); got.Border != tc.want {
				t.Fatalf("action %v mask %d: %+v", tc, mask, got)
			}
		}
		if themerecipe.DangerTileEdge(&tok) != tile {
			t.Fatalf("tile mask %d", mask)
		}
		for _, focus := range []bool{false, true} {
			ink, width := themerecipe.FilledEdge(&tok, focus)
			if ink != s.Transparent || (width != 0) != (hc || focus) {
				t.Fatalf("transparent edge mask %d focus %t", mask, focus)
			}
			for _, explicit := range []bool{false, true} {
				c, w, draw := themerecipe.NavOutline(&tok, focus, true, explicit)
				if focus {
					if !draw || c != tok.Focus.Ring || w != tok.Focus.Width {
						t.Fatalf("focus mask %d", mask)
					}
				} else if draw != (hc && (stroke || explicit)) || draw && (c != tok.Selection.Border || w != 1) {
					t.Fatalf("selection mask %d", mask)
				}
			}
		}
		if themerecipe.ComposerFocus(&tok).NativeRing == stroke {
			t.Fatalf("focus mask %d", mask)
		}
		got, want := s.Resolve(themerecipe.ActiveTool(&tok, .23)), s.Resolve(referenceTool(stroke))
		if got.Background() != want.Background() || got.TextColor() != want.TextColor() || got.BorderWidth() != want.BorderWidth() || got.BorderColor() != want.BorderColor() {
			t.Fatalf("active tool mask %d", mask)
		}
		rest, rail, subtle := s.Transparent, tok.Border.Base, tok.Border.Subtle
		diff := tok.Diff
		if flat {
			rest, rail, subtle = tok.Surface.Canvas, tok.Surface.Well, tok.Surface.Well
			diff.AddedSurface = tok.InlineWash(tok.Status.Success)
			diff.DeletedSurface = tok.Surface.Canvas.Mix(tok.Status.Danger.Mark, .30)
			diff.AddedText = themerecipe.FitInk(diff.AddedText, diff.AddedSurface, theme.ContrastNormalText, tok.Text.Primary)
			diff.DeletedText = themerecipe.FitInk(diff.DeletedText, diff.DeletedSurface, theme.ContrastNormalText, tok.Text.Primary)
		}
		if navrow.Fill(tok, false, false, false) != rest || navrow.Fill(tok, true, true, true) != tok.Selection.SurfacePressed || metertrack.EmptyColor(tok, false) != rail || metertrack.EmptyColor(tok, true) != subtle {
			t.Fatalf("resting surfaces mask %d", mask)
		}
		if got := diffspans.Palette(&tok); got != (diffspans.Colors{AddedText: diff.AddedText, AddedSurface: diff.AddedSurface, DeletedText: diff.DeletedText, DeletedSurface: diff.DeletedSurface}) {
			t.Fatalf("inline palette mask %d", mask)
		}
	}
}

func referenceTool(stroke bool) s.Attr {
	if stroke {
		return s.Of(s.Background(s.Palette.Background), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(s.Palette.Focus), s.TextColor(s.Palette.Focus))
	}
	return s.Of(s.Background(s.Palette.Accent.Alpha(.23)), s.TextColor(s.Palette.Accent))
}

func TestSharedPaintAllocations(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := theme.Resolve(mode, true)
		want := testing.AllocsPerRun(100, func() { _ = referenceTool(tok.Traits.StrokeElevation) })
		if got := testing.AllocsPerRun(100, func() { _ = themerecipe.ActiveTool(tok, .23) }); got > want {
			t.Errorf("active tool allocs in %q: %g, want at most %g", mode, got, want)
		}
		ink, base := s.P3(1, 0, 0).Alpha(.52), tok.Surface.Base
		if got := themerecipe.ReserveFill(ink, base); got != ink.Mix(base, .88) {
			t.Errorf("reserve wash in %q", mode)
		}
		if n := testing.AllocsPerRun(100, func() {
			_ = buttonface.ResolveActionFace(tok, buttonface.Quiet, false, true, false, true, false)
			_, _ = themerecipe.FilledEdge(tok, false)
			_ = themerecipe.ComposerFocus(tok)
			_, _, _ = themerecipe.NavOutline(tok, false, true, false)
			_ = themerecipe.DangerTileEdge(tok)
			_ = themerecipe.SeamInk(tok)
			_ = themerecipe.ActiveSeamInk(tok)
			_ = themerecipe.NavRest(tok)
			_ = themerecipe.EmptyTrack(tok, true)
			_ = themerecipe.ReserveFill(ink, base)
			_ = themerecipe.InlineDiff(tok)
			_, _, _ = themerecipe.DiffGutterWashes(base, ink, false)
		}); n != 0 {
			t.Errorf("paint allocs in %q = %g", mode, n)
		}
	}
}

// Both washes use the same operands. Check the two weights separately,
// before projecting their difference onto the gutter ink.
func TestDiffGutterWashes(t *testing.T) {
	for _, tc := range []struct {
		dark         bool
		line, gutter float32
	}{{false, .12, .09}, {true, .20, .15}} {
		for _, bg := range []s.Color{s.RGBA(21, 88, 180, 111), s.P3(1, 0, 0).Alpha(.65)} {
			ink := s.RGBA(235, 144, 63, 198)
			base, mark := bg, ink
			if !bg.IsWide() {
				base = theme.WithAlpha8(bg, 255)
				mark = theme.WithAlpha8(ink, 255)
			}
			row, rail := base.MixOklab(mark, tc.line), base.MixOklab(mark, tc.gutter)
			alpha := rail.A
			if !bg.IsWide() {
				alpha = uint8(float32(bg.A)*(1-tc.gutter) + float32(ink.A)*tc.gutter + .5)
			}
			if a, b, c := themerecipe.DiffGutterWashes(bg, ink, tc.dark); a != row || b != rail || c != alpha {
				t.Errorf("gutter mismatch for dark=%t wide=%t: %v %v %d", tc.dark, bg.IsWide(), a, b, c)
			}
		}
	}
}
