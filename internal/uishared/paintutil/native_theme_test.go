package paintutil_test

import (
	"bytes"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type countedTokens struct {
	source      *ui.Signal[*theme.Tokens]
	gets, peeks int
}

func (r *countedTokens) Get() *theme.Tokens {
	r.gets++
	return r.source.Get()
}

func (r *countedTokens) Peek() *theme.Tokens {
	r.peeks++
	return r.source.Peek()
}

func TestScopedTokensSwitchesSubscriptions(t *testing.T) {
	ui.TakeTurn(t)
	light := theme.Resolve(theme.AppearanceLight, false)
	dark := theme.Resolve(theme.AppearanceDark, false)
	black := theme.Resolve(theme.AppearanceBlack, false)
	base := &countedTokens{source: ui.NewSignal(light)}
	override := ui.NewSignal[*ui.Theme](nil)
	tokens := paintutil.ScopedTokens{Base: base, Override: override}
	var got, sampled *theme.Tokens
	reads, samples := 0, 0
	tick := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Watch(func() *theme.Tokens {
			reads++
			return tokens.Get()
		}, func(next, _ *theme.Tokens) { got = next })
		ui.Watch(func() int {
			samples++
			sampled = tokens.Peek()
			return tick.Get()
		}, func(int, int) {})
	}, 32, 32)
	t.Cleanup(tt.Close)
	tt.Frame()
	if got != light || sampled != light {
		t.Fatal("missing initial base tokens")
	}

	gets, peeks := base.gets, base.peeks
	override.Set(dark.Native)
	tt.Frame()
	want := theme.TokensPtrFor(dark.Native)
	if got != want || tokens.Peek() != want || samples != 1 {
		t.Fatalf("override: tracked=%t sampled=%t evaluations=%d", got == want, tokens.Peek() == want, samples)
	}
	before := reads
	base.source.Set(black)
	tt.Frame()
	if got != want || reads != before || samples != 1 {
		t.Fatalf("inactive base triggered a read: reads=%d want %d, samples=%d", reads, before, samples)
	}
	tick.Set(1)
	tt.Frame()
	if samples != 2 || sampled != want {
		t.Fatal("explicit sampling missed the override")
	}
	if base.gets != gets || base.peeks != peeks {
		t.Fatalf("read inactive base: %d Get, %d Peek", base.gets-gets, base.peeks-peeks)
	}
	override.Set(nil)
	tt.Frame()
	if got != black || tokens.Peek() != black || samples != 2 {
		t.Fatal("removing the override did not restore the latest base")
	}
	base.source.Set(light)
	tt.Frame()
	if got != light || samples != 2 {
		t.Fatal("base subscription was not restored")
	}
	if plain := (paintutil.ScopedTokens{Base: base}); plain.Peek() != light {
		t.Fatal("missing override signal should use the base")
	}
}

func TestSameNativeThemeHandlesBuildAdjustmentsAndInactiveDimming(t *testing.T) {
	light := ui.LightTheme()
	dark := ui.DarkTheme()
	tokLight := paintutil.NativeTokens(light, ui.Preferences{})
	if !paintutil.SameNativeTheme(tokLight.Native, light, true) {
		t.Fatal("TokensPtrFor(light).Native should match light theme when active")
	}
	if paintutil.SameNativeTheme(tokLight.Native, dark, true) {
		t.Fatal("light tokens should diverge from dark theme")
	}
	dimmedLight := *light
	dimmedLight.Accent = light.InactiveAccent
	dimmedLight.AccentHover = light.InactiveAccent
	dimmedLight.AccentPressed = light.InactiveAccent
	if !paintutil.SameNativeTheme(tokLight.Native, &dimmedLight, false) {
		t.Fatal("inactive dimmed light theme should still match light tokens")
	}
	if paintutil.SameNativeTheme(tokLight.Native, dark, false) {
		t.Fatal("light tokens should still diverge from dark theme when window is inactive")
	}
}

func TestTokenStampDistinguishesAppearancesAndAllocFree(t *testing.T) {
	if got := paintutil.TokenStamp(nil); got != 0 {
		t.Fatalf("TokenStamp(nil) = %d, want 0", got)
	}
	light := theme.Resolve(theme.AppearanceLight, false)
	dark := theme.Resolve(theme.AppearanceDark, false)
	black := theme.Resolve(theme.AppearanceBlack, false)
	hcLight := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}, false)
	rmLight := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true}, false)

	stamps := []uint64{
		paintutil.TokenStamp(light),
		paintutil.TokenStamp(dark),
		paintutil.TokenStamp(black),
		paintutil.TokenStamp(hcLight),
		paintutil.TokenStamp(rmLight),
	}
	seen := map[uint64]bool{}
	for i, st := range stamps {
		if st == 0 {
			t.Fatalf("stamp[%d] = 0, want nonzero", i)
		}
		if seen[st] {
			t.Fatalf("duplicate stamp[%d] = %d", i, st)
		}
		seen[st] = true
	}
	if paintutil.TokenStamp(light) != stamps[0] {
		t.Fatal("TokenStamp is not deterministic")
	}
	if allocs := testing.AllocsPerRun(50, func() {
		_ = paintutil.TokenStamp(light)
	}); allocs != 0 {
		t.Fatalf("TokenStamp allocs = %v, want 0", allocs)
	}

	// Single-field visual mutations (Accent, Status, Action, Shadow, Traits)
	// must each alter TokenStamp so keyed icon palettes and painted controls rebuild.
	baseStamp := paintutil.TokenStamp(light)
	alt := s.RGBA(12, 34, 56, 255)
	mutations := []struct {
		name string
		edit func(*theme.Tokens)
	}{
		{"Accent.Blue.Mark", func(tok *theme.Tokens) { tok.Accent.Blue.Mark = alt }},
		{"Status.Success.Fill", func(tok *theme.Tokens) { tok.Status.Success.Fill = alt }},
		{"Action.SecondaryHover", func(tok *theme.Tokens) { tok.Action.SecondaryHover = alt }},
		{"Shadow.Card.Color", func(tok *theme.Tokens) { tok.Shadow.Card.Color = alt }},
		{"Shadow.LightSubtle.Color", func(tok *theme.Tokens) { tok.Shadow.LightSubtle.Color = alt }},
		{"Shadow.Modal.Color", func(tok *theme.Tokens) { tok.Shadow.Modal.Color = alt }},
		{"Shadow.None.Color", func(tok *theme.Tokens) { tok.Shadow.None.Color = alt }},
		{"HighContrast", func(tok *theme.Tokens) { tok.HighContrast = !tok.HighContrast }},
		{"ReduceTransparency", func(tok *theme.Tokens) { tok.ReduceTransparency = !tok.ReduceTransparency }},
		{"ReduceMotion", func(tok *theme.Tokens) { tok.ReduceMotion = !tok.ReduceMotion }},
		{"Traits.FlatRestingSurfaces", func(tok *theme.Tokens) { tok.Traits.FlatRestingSurfaces = !tok.Traits.FlatRestingSurfaces }},
		{"Traits.StrongBorders", func(tok *theme.Tokens) { tok.Traits.StrongBorders = !tok.Traits.StrongBorders }},
		{"Traits.StrokeElevation", func(tok *theme.Tokens) { tok.Traits.StrokeElevation = !tok.Traits.StrokeElevation }},
		{"Traits.OpaqueFloating", func(tok *theme.Tokens) { tok.Traits.OpaqueFloating = !tok.Traits.OpaqueFloating }},
		{"Traits.SuppressShadows", func(tok *theme.Tokens) { tok.Traits.SuppressShadows = !tok.Traits.SuppressShadows }},
		{"Traits.FocusHalo", func(tok *theme.Tokens) { tok.Traits.FocusHalo = !tok.Traits.FocusHalo }},
		{"Spacing", func(tok *theme.Tokens) { tok.Native.Spacing++ }},
		{"DisabledOpacity", func(tok *theme.Tokens) { tok.Native.DisabledOpacity += .1 }},
		{"FocusRingOffset", func(tok *theme.Tokens) { tok.Native.FocusRingOffset++ }},
		{"ScrollbarWidth", func(tok *theme.Tokens) { tok.Native.ScrollbarWidth++ }},
		{"ScrollbarStyle", func(tok *theme.Tokens) { tok.Native.ScrollbarStyle.Flush = !tok.Native.ScrollbarStyle.Flush }},
		{"DisableAutoDimming", func(tok *theme.Tokens) { tok.Native.DisableAutoDimming = !tok.Native.DisableAutoDimming }},
		{"Radius.Style", func(tok *theme.Tokens) { tok.Radius.Style = theme.RadiusSoft }},
		{"Radius.Micro", func(tok *theme.Tokens) { tok.Radius.Micro += 1 }},
		{"Surface.Well", func(tok *theme.Tokens) { tok.Surface.Well = alt }},
		{"Surface.WellHighlight", func(tok *theme.Tokens) { tok.Surface.WellHighlight = alt }},
		{"Surface.Card", func(tok *theme.Tokens) { tok.Surface.Card = alt }},
		{"Surface.ActivePill", func(tok *theme.Tokens) { tok.Surface.ActivePill = alt }},
		{"Surface.OverlayOpaque", func(tok *theme.Tokens) { tok.Surface.OverlayOpaque = alt }},
		{"Border.Frame", func(tok *theme.Tokens) { tok.Border.Frame = alt }},
		{"Border.FrameHover", func(tok *theme.Tokens) { tok.Border.FrameHover = alt }},
		{"Border.FrameFocus", func(tok *theme.Tokens) { tok.Border.FrameFocus = alt }},
		{"Border.Separator", func(tok *theme.Tokens) { tok.Border.Separator = alt }},
		{"Border.Quiet", func(tok *theme.Tokens) { tok.Border.Quiet = alt }},
		{"Border.ControlInset", func(tok *theme.Tokens) { tok.Border.ControlInset = alt }},
		{"Border.TopHighlight", func(tok *theme.Tokens) { tok.Border.TopHighlight = alt }},
		{"Selection.Outline", func(tok *theme.Tokens) { tok.Selection.Outline = alt }},
		{"Selection.MatchSurface", func(tok *theme.Tokens) { tok.Selection.MatchSurface = alt }},
		{"Selection.ControlFill", func(tok *theme.Tokens) { tok.Selection.ControlFill = alt }},
		{"Selection.ControlInk", func(tok *theme.Tokens) { tok.Selection.ControlInk = alt }},
		{"Focus.CompactWidth", func(tok *theme.Tokens) { tok.Focus.CompactWidth += 1 }},
	}
	for _, tc := range mutations {
		cp := *light
		native := *light.Native
		cp.Native = &native
		tc.edit(&cp)
		if got := paintutil.TokenStamp(&cp); got == baseStamp {
			t.Errorf("TokenStamp missed single-field mutation %s", tc.name)
		}
	}
}

func TestNativePreferencesRoundTrip(t *testing.T) {
	ui.TakeTurn(t)
	nt := ui.LightTheme()
	var scoped ui.Reader[*theme.Tokens]
	tt := ui.NewTester(func() { scoped = paintutil.ScopedTokens{Override: ui.NewSignal(nt)}.WithPreferences(ui.Current()) }, 100, 100)
	defer tt.Close()
	for _, prefs := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}, {HighContrast: true, ReduceTransparency: true}, {}} {
		tt.SetPreferences(prefs)
		tt.Frame()
		for i, tok := range []*theme.Tokens{scoped.Peek(), paintutil.NativeTokens(nt, prefs)} {
			if !tok.Recipes.ValidFor(tok) {
				t.Errorf("path %d stale recipes for contrast=%v transparency=%v", i, prefs.HighContrast, prefs.ReduceTransparency)
			}
			if tok.HighContrast != prefs.HighContrast || tok.ReduceTransparency != prefs.ReduceTransparency || tok.HighContrast && tok.Focus.Width < 3 || tok.ReduceTransparency && tok.Surface.Overlay.A != 255 {
				t.Errorf("path %d contrast=%v transparency=%v focus=%v overlay=%v", i, tok.HighContrast, tok.ReduceTransparency, tok.Focus.Width, tok.Surface.Overlay)
			}
		}
	}
}

func TestStampSymbolicAndNativeColorChanges(t *testing.T) {
	tok := theme.TokensFor(ui.LightTheme())
	tok.Border.Separator = s.Palette.Text
	first := paintutil.TokenStamp(&tok)
	tok.Border.Separator = s.Palette.Accent
	second := paintutil.TokenStamp(&tok)
	if first == second {
		t.Error("palette identity ignored")
	}
	tok.Native.Success = s.RGB(1, 2, 3)
	if second == paintutil.TokenStamp(&tok) {
		t.Error("success ignored")
	}
}

func TestWindowTokensRetainInactiveOverride(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.TokensFor(ui.LightTheme())
	native := *tok.Native
	native.Radius = 31
	native.Focus = s.RGB(200, 0, 0)
	var radius float32
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(&native)
		active := c.WindowActive()
		ui.Box().Style(s.Size(32)).Draw(func(p *ui.Painter, _ ui.Rect) { radius = paintutil.WindowTokens(p, &tok, active.Peek()).Native.Radius })
	}, 80, 80)
	defer tt.Close()
	for _, active := range []bool{true, false, true} {
		tt.SetWindowActive(active)
		tt.Frame()
		if radius != 31 {
			t.Errorf("active=%v radius=%v", active, radius)
		}
	}
}

func TestStampColorEncoding(t *testing.T) {
	tok := theme.TokensFor(ui.LightTheme())
	wide := s.Oklch(.7, .4, 30)
	if !wide.IsWide() {
		t.Fatal("expected a wide-gamut sample")
	}
	for _, pair := range [][2]s.Color{
		{{}, s.Transparent},
		{wide, wide.SRGB()},
		{s.LightDark(s.Palette.Text, s.Palette.Accent), s.LightDark(s.Palette.Text, s.Palette.Focus)},
	} {
		tok.Border.Separator = pair[0]
		before := paintutil.TokenStamp(&tok)
		tok.Border.Separator = pair[1]
		if before == paintutil.TokenStamp(&tok) {
			t.Errorf("indistinguishable colors %v", pair)
		}
	}
}

func TestPainterTokensFollowWindowDimming(t *testing.T) {
	ui.TakeTurn(t)
	native := ui.LightTheme()
	tok := theme.TokensFor(native)
	tok.Selection.Mark = s.RGB(111, 22, 33)
	var got *theme.Tokens
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(native)
		ui.Box().Style(s.Size(32)).Draw(func(p *ui.Painter, _ ui.Rect) { got = paintutil.PainterTokens(p.Theme(), &tok) })
	}, 64, 64)
	defer tt.Close()
	for _, active := range []bool{true, false, true} {
		tt.SetWindowActive(active)
		tt.Frame()
		if got != &tok {
			t.Errorf("active=%t lost custom tokens", active)
		}
	}
}

func TestNativeTokensOpaqueSnapshot(t *testing.T) {
	ui.TakeTurn(t)
	n := ui.LightTheme()
	prefs := ui.Preferences{ReduceTransparency: true}
	a := paintutil.NativeTokens(n, prefs)
	if b := paintutil.NativeTokens(n, prefs); a != b {
		t.Error("repeated lookup replaced snapshot")
	}
	if !a.Recipes.ValidFor(a) {
		t.Error("opaque snapshot has stale recipes")
	}
	if allocs := testing.AllocsPerRun(100, func() { paintutil.NativeTokens(n, prefs).DialogStyle() }); allocs != 0 {
		t.Errorf("cached lookup allocated %v times", allocs)
	}
	live := *a
	live.Recipes = theme.Recipes{}
	render := func(floating, dialog s.Attr) []byte {
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				ui.Box().Style(s.Size(80, 36), floating)
				ui.Box().Style(s.Size(80, 36), dialog)
			})
		}, 96, 84)
		defer tt.Close()
		tt.Frame()
		return tt.Image().Pix
	}
	if !bytes.Equal(render(a.Recipes.Floating, a.Recipes.Dialog), render(live.FloatingStyle(), live.DialogStyle())) {
		t.Error("opaque floating and dialog recipes differ from live styles")
	}
	plain := theme.TokensPtrFor(n)
	if !a.ReduceTransparency || a.Surface.Overlay.A != 255 || plain.ReduceTransparency || !plain.Recipes.ValidFor(plain) {
		t.Error("opaque override changed the original native snapshot")
	}
	n.Spacing++
	if b := paintutil.NativeTokens(n, prefs); b == a || b.Native.Spacing != n.Spacing {
		t.Error("native mutation missed by opaque snapshot")
	}
}

func TestObservedOverrideTracksPreferences(t *testing.T) {
	ui.TakeTurn(t)
	n := ui.NewSignal(ui.LightTheme())
	var watched, painted *theme.Tokens
	var reader ui.Reader[*theme.Tokens]
	tt := ui.NewTester(func() {
		ui.Themed(n).Children(func() {
			reader = paintutil.ObserveThemeOn(ui.Box().Style(s.Size(24)), func(_ *ui.Painter, _ ui.Rect, tok *theme.Tokens) { painted = tok })
			ui.Watch(reader.Get, func(v, _ *theme.Tokens) { watched = v })
		})
	}, 64, 64)
	defer tt.Close()
	n.Set(ui.DarkTheme())
	tt.Frame()
	tt.Frame()
	for _, prefs := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}, {}} {
		tt.SetPreferences(prefs)
		tt.Frame()
		tt.Frame()
		for i, v := range []*theme.Tokens{watched, reader.Peek(), painted} {
			if !v.Native.Dark || v.HighContrast != prefs.HighContrast || v.ReduceTransparency != prefs.ReduceTransparency {
				t.Errorf("path %d: dark=%v high contrast=%v reduce transparency=%v", i, v.Native.Dark, v.HighContrast, v.ReduceTransparency)
			}
		}
	}
}

func TestStampMenuHighlights(t *testing.T) {
	a := ui.LightTheme()
	a.MenuHighlight = a.Accent
	a.MenuHighlightText = a.Text
	before := paintutil.TokenStamp(theme.TokensPtrFor(a))
	for _, text := range []bool{false, true} {
		b := *a
		if text {
			b.MenuHighlightText = a.Accent
		} else {
			b.MenuHighlight = a.Text
		}
		if paintutil.TokenStamp(theme.TokensPtrFor(&b)) == before {
			t.Errorf("menu highlight change ignored (text=%t)", text)
		}
	}
}

func nestedPair(depth int) s.Color {
	a, b := s.Palette.Accent, s.Palette.Text
	for range depth {
		a, b = s.LightDark(a, b), s.LightDark(b, a)
	}
	return a
}

func TestStampStopsAtNativeResolutionLimit(t *testing.T) {
	tok := theme.TokensFor(ui.LightTheme())
	tok.Native.ScrollbarStyle.Thumb = nestedPair(12)
	before := paintutil.TokenStamp(&tok)
	tok.Native.ScrollbarStyle.Thumb = nestedPair(13)
	if paintutil.TokenStamp(&tok) != before {
		t.Error("stamp traversed unreachable color branches")
	}
}

func BenchmarkNestedTokenStamp(b *testing.B) {
	for _, depth := range []int{0, 10, 15, 20} {
		b.Run(strconv.Itoa(depth), func(b *testing.B) {
			tok := theme.TokensFor(ui.LightTheme())
			tok.Native.ScrollbarStyle.Thumb = nestedPair(depth)
			for b.Loop() {
				paintutil.TokenStamp(&tok)
			}
		})
	}
}
