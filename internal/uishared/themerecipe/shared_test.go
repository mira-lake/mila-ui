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
	tok.Border.Strong = s.RGB(19, 55, 81)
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
			wantEdge := s.Transparent
			if focus || hc {
				wantEdge = tok.Border.Strong
			}
			if ink := themerecipe.FilledEdge(&tok, focus); ink != wantEdge {
				t.Fatalf("filled edge mask %d focus %t: got %v, want %v", mask, focus, ink, wantEdge)
			}
			for _, sel := range []bool{false, true} {
				for _, explicit := range []bool{false, true} {
					c, w, draw := themerecipe.NavOutline(&tok, focus, sel, explicit)
					switch {
					case focus:
						if !draw || c != tok.Focus.Ring || w != tok.Focus.Width {
							t.Fatalf("focus mask %d selected %t", mask, sel)
						}
					case !sel:
						if draw {
							t.Fatalf("unselected row drew an outline for mask %d", mask)
						}
					case draw != (hc && (stroke || explicit)) || draw && (c != tok.Selection.Border || w != 1):
						t.Fatalf("selection mask %d explicit %t", mask, explicit)
					}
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
		if flat || hc {
			rail, subtle = tok.Surface.Well, tok.Surface.Well
		}
		if flat {
			rest = tok.Surface.Canvas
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
			_ = themerecipe.FilledEdge(tok, false)
			_ = themerecipe.EditableTriggerSurface(tok, tok.Surface.Base)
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
			_ = themerecipe.FocusedPerimeterTrack(tok, tok.Focus.Ring, tok.Surface.Raised)
		}); n != 0 {
			t.Errorf("paint allocs in %q = %g", mode, n)
		}
	}
}

func TestUsagePerimeterPlanLimits(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceDark, true)
	_, full := themerecipe.UsagePerimeter(tok, theme.Tone{}, false, false, false, true, 1)
	if _, over := themerecipe.UsagePerimeter(tok, theme.Tone{}, false, false, false, true, 1.1); over != full {
		t.Errorf("over-limit tint = %v, full tint = %v", over, full)
	}
	if track, arc := themerecipe.UsagePerimeter(nil, theme.Tone{}, false, false, false, true, 1); track.IsSet() || arc.IsSet() {
		t.Fatalf("nil tokens produced track %v and arc %v", track, arc)
	}
}

func TestFocusedPerimeterTrackContrastAndSeparation(t *testing.T) {
	if got := themerecipe.FocusedPerimeterTrack(nil, s.RGB(1, 2, 3), s.Color{}); got.IsSet() {
		t.Fatalf("nil tokens returned %v, want unset color", got)
	}
	if got := themerecipe.FocusedPerimeterTrack(theme.Resolve(theme.AppearanceLight, false), s.Transparent, s.Color{}); got.IsSet() {
		t.Fatalf("transparent active returned %v, want unset color", got)
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.Resolve(mode, hc)
			minSegCR := 2.0
			if hc {
				minSegCR = 1.5
			}
			checkPair := func(label string, active, cardSurface s.Color) s.Color {
				t.Helper()
				dim := themerecipe.FocusedPerimeterTrack(tok, active, cardSurface)
				actCR := theme.ContrastRatio(active, tok.Surface.Canvas)
				dimCR := theme.ContrastRatio(dim, tok.Surface.Canvas)
				if dimCR >= actCR {
					t.Errorf("%s hc=%t %s: used track %v (CR %.2f) not dimmer than active %v (CR %.2f)",
						mode, hc, label, dim, dimCR, active, actCR)
				}
				if segCR := theme.ContrastRatio(active, dim); segCR < minSegCR {
					t.Errorf("%s hc=%t %s: active %v vs used %v contrast = %.2f, want >= %.1f",
						mode, hc, label, active, dim, segCR, minSegCR)
				}
				if hc {
					if cr := theme.ContrastRatio(dim, tok.Surface.Canvas); cr < theme.ContrastNonText {
						t.Errorf("%s hc %s: dim %v vs canvas %v contrast = %.2f, want >= %.1f", mode, label, dim, tok.Surface.Canvas, cr, theme.ContrastNonText)
					}
					if cr := theme.ContrastRatio(dim, cardSurface); cr < theme.ContrastNonText {
						t.Errorf("%s hc %s: dim %v vs surface %v contrast = %.2f, want >= %.1f", mode, label, dim, cardSurface, cr, theme.ContrastNonText)
					}
				}
				return dim
			}

			dim := checkPair("focus", tok.Focus.Ring, tok.Surface.Raised)
			if mode == theme.AppearanceLight {
				planSurf := theme.Composite(tok.Accent.Green.Surface, tok.Surface.Canvas)
				checkPair("plan-0pct", tok.Focus.Ring, planSurf)
			}
			if mode == theme.AppearanceBlack {
				if !hc && dim != s.Hex("#9F9F9F") {
					t.Errorf("standard OLED focused track = %v, want #9F9F9F", dim)
				}
				if dimCR, restCR := theme.ContrastRatio(dim, tok.Surface.Canvas), theme.ContrastRatio(tok.Border.Control, tok.Surface.Canvas); dimCR <= restCR {
					t.Errorf("black hc=%t: dim %v (%.2f) did not brighten above control border %v (%.2f)",
						hc, dim, dimCR, tok.Border.Control, restCR)
				}
			}

			for _, tc := range []struct {
				name string
				tone theme.Tone
			}{
				{"success", tok.Status.Success},
				{"warning", tok.Status.Warning},
				{"danger", tok.Status.Danger},
				{"plan", tok.Accent.Green},
			} {
				act := tc.tone.Mark
				if hc || mode == theme.AppearanceBlack {
					act = tc.tone.Text
				}
				surf := tok.Surface.Raised
				if tc.name == "plan" && mode == theme.AppearanceLight {
					surf = theme.Composite(tc.tone.Surface, tok.Surface.Canvas)
				}
				checkPair(tc.name, act, surf)
			}
		}
	}

	// Custom high-contrast accents must still clear WCAG non-text 3:1 against
	// both Canvas and card surfaces (including Light Plan's tinted card wash).
	for _, accentHex := range []string{"#686868", "#D00000"} {
		t.Run("LightHC/Accent_"+accentHex, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{
				Mode:         theme.AppearanceLight,
				HighContrast: true,
				Accent:       s.Hex(accentHex),
			})
			tok := app.Tokens()
			planSurf := theme.Composite(tok.Accent.Green.Surface, tok.Surface.Canvas)
			for _, surf := range []struct {
				name string
				col  s.Color
			}{
				{"raised", tok.Surface.Raised},
				{"plan", planSurf},
			} {
				dim := themerecipe.FocusedPerimeterTrack(&tok, tok.Focus.Ring, surf.col)
				if cr := theme.ContrastRatio(dim, tok.Surface.Canvas); cr < theme.ContrastNonText {
					t.Errorf("%s %s: dim %v vs canvas %v contrast = %.3f, want >= %.1f", accentHex, surf.name, dim, tok.Surface.Canvas, cr, theme.ContrastNonText)
				}
				if cr := theme.ContrastRatio(dim, surf.col); cr < theme.ContrastNonText {
					t.Errorf("%s %s: dim %v vs %s %v contrast = %.3f, want >= %.1f", accentHex, surf.name, dim, surf.name, surf.col, cr, theme.ContrastNonText)
				}
				if cr := theme.ContrastRatio(tok.Focus.Ring, dim); cr <= 1.2 {
					t.Errorf("%s %s: Focus.Ring %v vs dim %v collapsed (contrast = %.3f)", accentHex, surf.name, tok.Focus.Ring, dim, cr)
				}
			}
		})
	}
}

// Both washes use the same operands. Check the two weights separately,
// before projecting their difference onto the gutter ink.
func TestDiffGutterWashes(t *testing.T) {
	for _, tc := range []struct {
		dark         bool
		line, gutter float32
	}{{false, .12, .09}, {true, .20, .15}} {
		bg := theme.WithAlpha8(s.RGB(21, 88, 180), 111)
		ink := theme.WithAlpha8(s.RGB(235, 144, 63), 198)
		wide := s.P3(1, 0, 0).Alpha(.65)
		if !wide.IsWide() {
			t.Fatal("expected a wide-gamut test color")
		}
		for _, pair := range []struct {
			bg, ink s.Color
			narrow  bool
		}{
			{bg, ink, true},
			{wide, ink, false},
			{bg, wide, false},
		} {
			base, mark := pair.bg, pair.ink
			if pair.narrow {
				base = theme.WithAlpha8(base, 255)
				mark = theme.WithAlpha8(mark, 255)
			}
			row, rail := base.MixOklab(mark, tc.line), base.MixOklab(mark, tc.gutter)
			alpha := rail.A
			if pair.narrow {
				alpha = uint8(111*(1-tc.gutter) + 198*tc.gutter + .5)
			}
			if a, b, c := themerecipe.DiffGutterWashes(pair.bg, pair.ink, tc.dark); a != row || b != rail || c != alpha {
				t.Errorf("dark=%t wide background=%t wide ink=%t: got (%v, %v, %d), want (%v, %v, %d)", tc.dark, pair.bg.IsWide(), pair.ink.IsWide(), a, b, c, row, rail, alpha)
			}
		}
	}
}

// A perimeter stroke must keep the toolbar's outer offset so focus scrolling
// still leaves room for the hand-drawn ring.
func TestFilterFocusOffset(t *testing.T) {
	for _, stroke := range []bool{false, true} {
		tok := *theme.Resolve(theme.AppearanceDark, false)
		tok.Traits.StrokeElevation = stroke
		ring := themerecipe.FilterFocus(&tok)
		if stroke {
			if ring.NativeRing || ring.Offset != 1 {
				t.Fatalf("stroke ring = %+v, want hand-drawn ring with outer offset 1", ring)
			}
			continue
		}
		if !ring.NativeRing || ring.Offset != -3 {
			t.Fatalf("native ring = %+v, want inset native ring", ring)
		}
	}
}

func TestEditableTriggerSurface(t *testing.T) {
	if got := themerecipe.EditableTriggerSurface(nil, s.RGB(1, 2, 3)); got != (s.Color{}) {
		t.Fatalf("nil EditableTriggerSurface = %v, want zero", got)
	}
	fallback := s.RGB(17, 29, 43)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := theme.Resolve(mode, false)
		want := fallback
		if mode == theme.AppearanceLight {
			want = tok.FieldSurface()
		}
		if got := themerecipe.EditableTriggerSurface(tok, fallback); got != want {
			t.Errorf("%s EditableTriggerSurface = %v, want %v", mode, got, want)
		}
	}
	// OLED Pure Black built-in fallbacks remain pure black (#000000) when passed through.
	for _, hc := range []bool{false, true} {
		tok := theme.Resolve(theme.AppearanceBlack, hc)
		if got := themerecipe.EditableTriggerSurface(tok, tok.Surface.Base); got != tok.Surface.Canvas {
			t.Errorf("black hc=%t Base fallback = %v, want Canvas %v", hc, got, tok.Surface.Canvas)
		}
		if got := themerecipe.EditableTriggerSurface(tok, tok.Action.Secondary); got != tok.Surface.Canvas {
			t.Errorf("black hc=%t Secondary fallback = %v, want Canvas %v", hc, got, tok.Surface.Canvas)
		}
	}
}
