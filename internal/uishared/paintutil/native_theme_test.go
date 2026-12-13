package paintutil_test

import (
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
		{"Traits.SuppressShadows", func(tok *theme.Tokens) { tok.Traits.SuppressShadows = !tok.Traits.SuppressShadows }},
	}
	for _, tc := range mutations {
		cp := *light
		tc.edit(&cp)
		if got := paintutil.TokenStamp(&cp); got == baseStamp {
			t.Fatalf("TokenStamp missed single-field mutation %s", tc.name)
		}
	}
}
