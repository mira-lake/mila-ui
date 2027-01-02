package themerecipe_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestIndependentSurfaceTraits(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Focus.Width = 0
	tok.Focus.Ring = s.Palette.Accent
	tok.Border.Base = s.P3(0, .25, 0)
	if !tok.Border.Base.IsWide() {
		t.Fatal("border fixture must be outside sRGB")
	}
	tok.Shadow.Subtle.Color = tok.Text.Primary
	for bits := range 64 {
		hc, strong, flat, stroke := bits&1 != 0, bits&2 != 0, bits&4 != 0, bits&8 != 0
		tok.HighContrast = hc
		tok.Traits.StrongBorders = strong
		tok.Traits.FlatRestingSurfaces = flat
		tok.Traits.StrokeElevation = stroke
		tok.Traits.SuppressShadows = bits&16 != 0
		tok.ReduceTransparency = bits&32 != 0
		group := themerecipe.GroupEdge(&tok)
		if (group.Width > 0) != strong || strong && (group.Width != theme.BorderWidthBase || group.Color != tok.Border.Base) {
			t.Fatalf("group edge with flags %06b: %+v", bits, group)
		}
		for _, hairline := range []bool{false, true} {
			edge := tok.Border.Subtle
			if hc {
				edge = tok.Border.Base
			} else if hairline {
				edge = tok.Border.Hairline
			}
			if themerecipe.DividerEdge(&tok, hairline) != edge {
				t.Fatalf("divider edge with flags %06b", bits)
			}
			frame := themerecipe.DividerFrame(&tok, edge)
			if stroke && (frame.Width != theme.BorderWidthBase || frame.Color != edge) || !stroke && (frame.Width != 0 || frame.Color != s.Transparent) {
				t.Fatalf("divider frame with flags %06b", bits)
			}
		}
		radius, ink, fill := theme.RadiusPill, tok.Text.Muted, tok.Surface.Hover
		if stroke {
			radius = tok.Radius.Small
		}
		if flat {
			ink = tok.Text.Secondary
			fill = tok.Recipes.SelectableRow(true, false, false, false, false).Fill
		}
		hint := themerecipe.HintTrigger(&tok)
		if hint.Radius != radius || hint.NativeRing == stroke || hint.Ink != ink {
			t.Fatalf("hint with flags %06b", bits)
		}
		if themerecipe.TreeSelectionFill(&tok, false) != fill || themerecipe.TreeSelectionFill(&tok, true) != tok.Selection.Surface.Over(tok.Surface.Canvas) {
			t.Fatalf("tree with flags %06b", bits)
		}
		var pal menucore.ItemStylePalette
		pal.SurfaceCanvas.A = 255
		if (themerecipe.MenuItem(&tok, pal, false, false, false, false).Fill.A > 0) != flat || themerecipe.MenuGlyphOpacity(&tok, true) != .10 {
			t.Fatalf("menu with flags %06b", bits)
		}
		mark := themerecipe.SelectionMark(&tok, true, 4, 7, 2, 1)
		if (mark.Width > 0) != stroke || themerecipe.SelectionMark(&tok, false, 4, 7, 2, 1).Width != 0 || stroke && (mark.Color != tok.Selection.Mark || mark.Width != 2 || mark.InsetX != 4 || mark.InsetY != 7 || mark.Radius != 1) {
			t.Fatalf("mark with flags %06b", bits)
		}
		timeline := themerecipe.TimelinePlan{Gap: 4.5, OuterRadius: 5.5, CoreRadius: 3.25}
		if stroke {
			timeline = themerecipe.TimelinePlan{Gap: 5, OuterRadius: 5, CoreRadius: 2.75, Stroke: 1}
		}
		if themerecipe.TimelineMarker(&tok, true) != timeline || themerecipe.TimelineMarker(&tok, false) != (themerecipe.TimelinePlan{Gap: 3.5, OuterRadius: 3.5, Stroke: 1.5}) {
			t.Fatalf("timeline with flags %06b", bits)
		}
		focus := themerecipe.ToggleFocus(&tok, tok.Native, themerecipe.ToggleFill(&tok, tok.Native), true, true, 30)
		if focus.Width != theme.BorderWidthStrong || stroke && focus.BarWidth != 0 || !stroke && focus.BarWidth != 18 {
			t.Fatalf("joined focus with flags %06b", bits)
		}
		if (themerecipe.ToggleHoverEdge(&tok, false).Width > 0) != stroke || themerecipe.ToggleHoverEdge(&tok, true).Width != 0 {
			t.Fatalf("toggle hover with flags %06b", bits)
		}
	}
}

func TestNavigationThemeChanges(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Focus.Width = -1
	tok.Focus.Ring = s.Palette.Accent
	tok.Shadow.Subtle.Color = tok.Text.Primary
	tok.Selection.SurfacePressed = s.Palette.Accent
	native := ui.DarkTheme()
	native.Accent = s.P3(0, .25, 0)
	if !native.Accent.IsWide() {
		t.Fatal("accent fixture must be outside sRGB")
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		tok.Mode = mode
		sep, opacity := tok.Surface.Canvas, float32(.10)
		if mode == theme.AppearanceLight {
			sep = tok.Action.OnPrimary
		}
		if mode == theme.AppearanceDark {
			opacity = .24
		}
		if plan := themerecipe.CalendarFocus(&tok); plan.Ring != tok.Focus.Ring || plan.Width != theme.BorderWidthStrong || plan.Separator != sep {
			t.Fatalf("calendar focus in %s", mode)
		}
		if themerecipe.MenuGlyphOpacity(&tok, true) != opacity || themerecipe.MenuGlyphOpacity(&tok, false) != 0 {
			t.Fatalf("glyph halo in %s", mode)
		}
		seed := theme.DefaultAccent(mode, tok.Preset, tok.HighContrast)
		tone := tok.Status.Info
		if mode == theme.AppearanceLight {
			tone = tok.ToneFromSeed(seed)
		}
		if themerecipe.BadgeAccent(&tok, seed) != tone || themerecipe.BadgeAccent(&tok, s.Color{}) != tok.Status.Info {
			t.Fatalf("badge accent in %s", mode)
		}
		surface := tok.Selection.Surface
		if mode == theme.AppearanceLight {
			surface = native.Accent
		}
		want := theme.Composite(native.Resolve(surface), native.Resolve(tok.Surface.Base))
		if got := themerecipe.ToggleCapsule(&tok, native, themerecipe.ToggleFill(&tok, native), false); got.Fill != want {
			t.Fatalf("toggle fill in %s", mode)
		}
		if n := testing.AllocsPerRun(100, func() {
			face := themerecipe.ToggleCapsule(&tok, native, themerecipe.ToggleFill(&tok, native), false)
			_ = themerecipe.ToggleFeedback(&tok, native, face.Fill, true, false)
			_ = themerecipe.ToggleFocus(&tok, native, face.Fill, true, true, 30)
			_ = themerecipe.ToggleHoverEdge(&tok, false)
			_ = themerecipe.MenuHold(&tok, menucore.HoldPalette{}, menucore.HoldColorSpec{})
			_ = themerecipe.TimelineMarker(&tok, true)
			_ = themerecipe.SelectionMark(&tok, true, 4, 7, 2, 1)
			_ = themerecipe.CalendarFocus(&tok)
			_ = themerecipe.GroupEdge(&tok)
		}); n != 0 {
			t.Fatalf("paint plans allocated %g times in %s", n, mode)
		}
	}
	tok.Shadow.Subtle.Color = s.Transparent
	if themerecipe.MenuGlyphOpacity(&tok, true) != 0 {
		t.Fatal("transparent shadow drew a halo")
	}
}

// The menu core works in RGBA8, but a retained custom highlight must keep
// the caller's native color when it reaches the painter.
func TestMenuEntryHighlight(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	rawBG, rawText := s.P3(0, .25, 0), s.P3(1, 1, 0)
	if !rawBG.IsWide() || !rawText.IsWide() || theme.ContrastRatio(rawBG, rawText) < theme.ContrastNormalText {
		t.Fatal("highlight fixture needs two out-of-sRGB colors with AA contrast")
	}
	var pal menucore.EntryVisualPalette
	pal.SurfaceOverlay.A = 255
	pal.StatusDangerOnFill.R = 255
	pal.StatusDangerOnFill.G = 255
	pal.StatusDangerOnFill.B = 255
	pal.StatusDangerOnFill.A = 255
	in := menucore.EntryVisualInput{HasHighlight: true, Highlighted: true}
	in.HighlightBg.R, in.HighlightBg.G, in.HighlightBg.B, in.HighlightBg.A = rawBG.R, rawBG.G, rawBG.B, rawBG.A
	in.HighlightText.R, in.HighlightText.G, in.HighlightText.B, in.HighlightText.A = rawText.R, rawText.G, rawText.B, rawText.A
	face, _ := themerecipe.MenuEntry(&tok, pal, in, rawBG, rawText)
	if face.Foreground != rawText || face.Background != s.Background(rawBG) ||
		face.Secondary != rawText || face.Description != rawText || face.IconColor != rawText || face.CheckInk != rawText {
		t.Fatalf("lost wide highlight: %+v", face)
	}
	tok.Traits.FlatRestingSurfaces = true
	face, _ = themerecipe.MenuEntry(&tok, pal, in, rawBG, rawText)
	if face.Foreground == rawText || face.Background != (s.Attr{}) {
		t.Fatalf("retained custom highlight on flat row: %+v", face)
	}
}

func TestToggleNativeFallback(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Native = ui.DarkTheme()
	tok.Native.Accent = s.P3(0, .25, 0)
	if !tok.Native.Accent.IsWide() {
		t.Fatal("fallback accent fixture must be outside sRGB")
	}
	tok.Selection.SurfacePressed = s.Palette.Accent
	tok.Selection.Surface = s.Palette.Accent
	tok.Selection.Border = s.Palette.Accent
	tok.Focus.Ring = s.Palette.Accent
	if got := themerecipe.ToggleFill(&tok, nil); got != tok.Native.Accent {
		t.Error("fill ignored scoped accent")
	}
	if got := themerecipe.ToggleFeedback(&tok, nil, tok.Surface.Canvas, true, false); got != tok.Native.Accent {
		t.Error("feedback ignored scoped accent")
	}
	if got := themerecipe.ToggleCapsule(&tok, nil, tok.Surface.Canvas, false); got.Edge != tok.Native.Accent {
		t.Error("capsule ignored scoped accent")
	}
	if got := themerecipe.ToggleFocus(&tok, nil, tok.Surface.Canvas, false, false, 32); got.Color != tok.Native.Accent {
		t.Error("focus ignored scoped accent")
	}
}

func TestToggleFocusNonFiniteWidth(t *testing.T) {
	light := theme.Resolve(theme.AppearanceLight, false)
	for _, badW := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		plan := themerecipe.ToggleFocus(light, nil, light.Surface.Canvas, true, true, badW)
		if math.IsNaN(float64(plan.BarWidth)) || math.IsInf(float64(plan.BarWidth), 0) || plan.BarWidth < 0 {
			t.Fatalf("ToggleFocus(width=%v) produced invalid BarWidth=%v", badW, plan.BarWidth)
		}
	}
}

func TestBaseAndSharedRecipesNilTokensSafe(t *testing.T) {
	if got := themerecipe.BadgeAccent(nil, s.RGB(1, 2, 3)); got != (theme.Tone{}) {
		t.Fatalf("BadgeAccent(nil) = %+v", got)
	}
	if got := themerecipe.DividerEdge(nil, true); got != (s.Color{}) {
		t.Fatalf("DividerEdge(nil) = %v", got)
	}
	if got := themerecipe.DividerFrame(nil, s.RGB(1, 2, 3)); got != (themerecipe.EdgePlan{}) {
		t.Fatalf("DividerFrame(nil) = %+v", got)
	}
	if got := themerecipe.GroupEdge(nil); got != (themerecipe.EdgePlan{}) {
		t.Fatalf("GroupEdge(nil) = %+v", got)
	}
	if got := themerecipe.HintTrigger(nil); got != (themerecipe.HintPlan{}) {
		t.Fatalf("HintTrigger(nil) = %+v", got)
	}
	if got := themerecipe.MenuCheckboxBorder(nil, false); got != (s.Color{}) {
		t.Fatalf("MenuCheckboxBorder(nil) = %v", got)
	}
	if got := themerecipe.MenuGlyphOpacity(nil, true); got != 0 {
		t.Fatalf("MenuGlyphOpacity(nil) = %v", got)
	}
	if got := themerecipe.MenuItem(nil, menucore.ItemStylePalette{}, false, false, false, false); got != (themerecipe.MenuItemPlan{}) {
		t.Fatalf("MenuItem(nil) = %+v", got)
	}
	if got := themerecipe.MenuFooterInk(nil, menucore.ItemStylePalette{}, false, false, false); got != (colorcore.RGBA8{}) {
		t.Fatalf("MenuFooterInk(nil) = %+v", got)
	}
	if got := themerecipe.MenuHold(nil, menucore.HoldPalette{}, menucore.HoldColorSpec{}); got != (menucore.HoldColors{}) {
		t.Fatalf("MenuHold(nil) = %+v", got)
	}
	if got := themerecipe.MenuHoldPrefix(nil, s.RGB(1, 2, 3), s.RGB(4, 5, 6), false); got != (s.Color{}) {
		t.Fatalf("MenuHoldPrefix(nil) = %v", got)
	}
	if plan, bd := themerecipe.MenuEntry(nil, menucore.EntryVisualPalette{}, menucore.EntryVisualInput{}, s.Color{}, s.Color{}); plan != (themerecipe.MenuEntryPlan{}) || bd != (menucore.InkBackdrop{}) {
		t.Fatalf("MenuEntry(nil) = (%+v, %+v)", plan, bd)
	}
	if got := themerecipe.CalendarFocus(nil); got != (themerecipe.CalendarFocusPlan{}) {
		t.Fatalf("CalendarFocus(nil) = %+v", got)
	}
	if got := themerecipe.RangeMiddleBorder(nil); got != (s.Attr{}) {
		t.Fatalf("RangeMiddleBorder(nil) = %v", got)
	}
	if got := themerecipe.TreeSelectionFill(nil, true); got != (s.Color{}) {
		t.Fatalf("TreeSelectionFill(nil) = %v", got)
	}
	if got := themerecipe.SelectionMark(nil, true, 1, 2, 3, 1); got != (themerecipe.SelectionMarkPlan{}) {
		t.Fatalf("SelectionMark(nil) = %+v", got)
	}
	if got := themerecipe.TimelineMarker(nil, true); got != (themerecipe.TimelinePlan{}) {
		t.Fatalf("TimelineMarker(nil) = %+v", got)
	}
	if got := themerecipe.CheckedToggle(nil, false); got != (themerecipe.CheckedPlan{}) {
		t.Fatalf("CheckedToggle(nil) = %+v", got)
	}
	if got := themerecipe.ToggleFill(nil, nil); got != (s.Color{}) {
		t.Fatalf("ToggleFill(nil) = %v", got)
	}
	if got := themerecipe.ToggleFeedback(nil, nil, s.RGB(1, 2, 3), true, false); got != (s.Color{}) {
		t.Fatalf("ToggleFeedback(nil) = %v", got)
	}
	if got := themerecipe.ToggleLabel(nil, s.RGB(1, 2, 3), true, false); got != (themerecipe.ToggleLabelPlan{}) {
		t.Fatalf("ToggleLabel(nil) = %+v", got)
	}
	if got := themerecipe.ToggleCapsule(nil, nil, s.RGB(1, 2, 3), false); got != (themerecipe.CapsulePlan{}) {
		t.Fatalf("ToggleCapsule(nil) = %+v", got)
	}
	if got := themerecipe.ToggleHoverEdge(nil, false); got != (themerecipe.EdgePlan{}) {
		t.Fatalf("ToggleHoverEdge(nil) = %+v", got)
	}
	if got := themerecipe.ToggleFocus(nil, nil, s.RGB(1, 2, 3), true, true, 30); got != (themerecipe.ToggleFocusPlan{}) {
		t.Fatalf("ToggleFocus(nil) = %+v", got)
	}
	if got := themerecipe.SeamInk(nil); got != (s.Color{}) {
		t.Fatalf("SeamInk(nil) = %v", got)
	}
	if got := themerecipe.ActiveSeamInk(nil); got != (s.Color{}) {
		t.Fatalf("ActiveSeamInk(nil) = %v", got)
	}
	if h, p := themerecipe.QuietActionEdges(nil); h != (s.Color{}) || p != (s.Color{}) {
		t.Fatalf("QuietActionEdges(nil) = (%v, %v)", h, p)
	}
	if got := themerecipe.SelectedActionEdge(nil); got != (s.Color{}) {
		t.Fatalf("SelectedActionEdge(nil) = %v", got)
	}
	if got := themerecipe.FilledEdge(nil, true); got != (s.Color{}) {
		t.Fatalf("FilledEdge(nil) = %v", got)
	}
	if got := themerecipe.DangerTileEdge(nil); got != (s.Color{}) {
		t.Fatalf("DangerTileEdge(nil) = %v", got)
	}
	if got := themerecipe.ComposerFocus(nil); got != (themerecipe.FocusPlan{}) {
		t.Fatalf("ComposerFocus(nil) = %+v", got)
	}
	if got := themerecipe.FilterFocus(nil); got != (themerecipe.RingPlan{}) {
		t.Fatalf("FilterFocus(nil) = %+v", got)
	}
	if got := themerecipe.NavRest(nil); got != (s.Color{}) {
		t.Fatalf("NavRest(nil) = %v", got)
	}
	if c, w, draw := themerecipe.NavOutline(nil, true, true, true); c != (s.Color{}) || w != 0 || draw {
		t.Fatalf("NavOutline(nil) = (%v, %v, %t)", c, w, draw)
	}
	if got := themerecipe.EmptyTrack(nil, false); got != (s.Color{}) {
		t.Fatalf("EmptyTrack(nil) = %v", got)
	}
	if got := themerecipe.ActiveTool(nil, 0.2); got != (s.Attr{}) {
		t.Fatalf("ActiveTool(nil) = %v", got)
	}
	if got := themerecipe.InlineDiff(nil); got != (theme.DiffTokens{}) {
		t.Fatalf("InlineDiff(nil) = %+v", got)
	}
	if got := themerecipe.FocusedPlanArc(nil, s.RGB(1, 2, 3), 0.5); got != (s.Color{}) {
		t.Fatalf("FocusedPlanArc(nil) = %v", got)
	}
}
