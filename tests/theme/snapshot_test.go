package theme_test

import (
	"sync"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSnapshotReads(t *testing.T) {
	fallback := theme.TokensPtrFor(nil)
	if fallback != (*theme.Appearance)(nil).TokensPtr() || fallback != (&theme.Appearance{}).TokensPtr() || !fallback.EqualValues(theme.TokensFor(nil)) {
		t.Fatal("empty inputs should resolve the same default snapshot")
	}
	if fallback.Native == theme.TokensFor(nil).Native {
		t.Fatal("TokensFor(nil) must return a deep-copied Native theme, not alias the cached snapshot")
	}
	if theme.ChartOf(nil) != fallback.Chart || theme.DiffOf(nil) != fallback.Diff || theme.AccentOf(nil) != fallback.Accent {
		t.Fatal("default domain palettes differ from the default snapshot")
	}
	for _, o := range allPresetCombos() {
		t.Run(comboName(o), func(t *testing.T) {
			app := theme.NewAppearance(o)
			p := app.TokensPtr()
			if !p.EqualValues(app.Tokens()) || theme.ChartOf(p) != p.Chart || theme.DiffOf(p) != p.Diff || theme.AccentOf(p) != p.Accent {
				t.Fatal("snapshot and value or domain palettes differ")
			}
			if p.Native == nil || !p.Native.DisableAutoDimming {
				t.Fatal("snapshot missing Native theme with DisableAutoDimming")
			}
			cp := app.Tokens()
			cp.Action.Primary = s.Transparent
			if p.Action.Primary == cp.Action.Primary {
				t.Fatal("an edited value changed the snapshot")
			}
			if n := testing.AllocsPerRun(100, func() {
				if app.TokensPtr() != p {
					t.Fatal("repeated lookup replaced snapshot")
				}
			}); n != 0 {
				t.Fatalf("cached snapshot lookup allocated %g times", n)
			}
		})
	}
}

func TestResolveCachesImmutablePointers(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			first := theme.Resolve(mode, hc)
			second := theme.Resolve(mode, hc)
			if first != second {
				t.Fatalf("Resolve(%s, %t) returned different pointers on cache hit", mode, hc)
			}
			if first.Native == nil || !first.Native.DisableAutoDimming {
				t.Fatalf("Resolve(%s, %t) missing Native bridge", mode, hc)
			}
			if n := testing.AllocsPerRun(100, func() {
				if theme.Resolve(mode, hc) != first {
					t.Fatal("Resolve pointer drifted on cache hit")
				}
			}); n != 0 {
				t.Fatalf("Resolve(%s, %t) allocated %g times on cache hit", mode, hc, n)
			}
		}
	}
}

func TestSnapshotsSurviveReplacement(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent})
	first := app.TokensPtr()
	original := *first

	var reduced *theme.Tokens
	h := testkit.New(t, func() {
		theme.AdoptAppearance(app)
		tok := theme.TokensOf()
		ui.Box().Style(s.Size(10)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			reduced = tok.Peek()
		})
	}, testkit.WithSize(80, 40), testkit.WithoutTheme(), testkit.WithPreferences(ui.Preferences{ReduceTransparency: true}))
	h.Frame()

	firstReduced := reduced
	originalReduced := *reduced
	if first == firstReduced || first.Surface.Overlay.A == 255 || firstReduced.Surface.Overlay.A != 255 {
		t.Fatal("window override changed direct appearance snapshot or lost ReduceTransparency")
	}

	// Churn cache well past capacity (16 entries) and verify retained pointers never mutate.
	for i := range 32 {
		next := theme.NewAppearance(theme.AppearanceOptions{
			Mode:   theme.AppearanceDark,
			Accent: s.RGB(uint8(i*7), 140, 210),
		})
		got := next.TokensPtr()
		if !got.EqualValues(next.Tokens()) || got == first {
			t.Fatalf("stale snapshot after cache churn %d", i)
		}
	}
	if *first != original || *firstReduced != originalReduced {
		t.Fatal("a retained snapshot changed after cache turnover")
	}
}

func TestConcurrentSnapshotReads(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{DarkPreset: theme.PresetQuietNoir, Mode: theme.AppearanceDark})
	before := app.TokensPtr()
	want := *before
	var wg sync.WaitGroup
	for i := range 12 {
		other := theme.NewAppearance(theme.AppearanceOptions{Accent: s.RGB(uint8(i), 160, 72)})
		wg.Go(func() {
			for range 40 {
				p := app.TokensPtr()
				if !p.EqualValues(want) || !app.Tokens().EqualValues(want) || !other.TokensPtr().EqualValues(other.Tokens()) || *before != want {
					t.Error("concurrent readers saw inconsistent snapshots")
					return
				}
				_ = theme.TokensFor(other.Theme)
				_ = theme.Resolve(theme.AppearanceBlack, i%2 == 0)
			}
		})
	}
	wg.Wait()
}

func TestValueCopiesDeepCopyNativeTheme(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	origSize := app.TokensPtr().Native.FontSize
	origBg := app.TokensPtr().Native.Background

	appCopy := app.Tokens()
	if appCopy.Native == app.TokensPtr().Native {
		t.Fatal("app.Tokens().Native aliases cached snapshot pointer")
	}
	appCopy.Native.FontSize = 40
	appCopy.Native.Background = s.Hex("#ff00ff")
	if got := app.TokensPtr().Native.FontSize; got != origSize {
		t.Fatalf("mutating app.Tokens().Native corrupted cached TokensPtr FontSize: got %v, want %v", got, origSize)
	}
	if got := app.Tokens().Native.FontSize; got != origSize {
		t.Fatalf("mutating app.Tokens().Native corrupted subsequent app.Tokens() FontSize: got %v, want %v", got, origSize)
	}
	if got := app.TokensPtr().Native.Background; got != origBg {
		t.Fatalf("mutating app.Tokens().Native corrupted cached Background: got %v, want %v", got, origBg)
	}

	nativeCopy := theme.TokensFor(app.Theme)
	if nativeCopy.Native == theme.TokensPtrFor(app.Theme).Native {
		t.Fatal("TokensFor().Native aliases cached snapshot pointer")
	}
	nativeCopy.Native.FontSize = 48
	if got := theme.TokensPtrFor(app.Theme).Native.FontSize; got != origSize {
		t.Fatalf("mutating TokensFor().Native corrupted TokensPtrFor FontSize: got %v, want %v", got, origSize)
	}
	if got := theme.TokensFor(app.Theme).Native.FontSize; got != origSize {
		t.Fatalf("mutating TokensFor().Native corrupted subsequent TokensFor FontSize: got %v, want %v", got, origSize)
	}

	nilCopy := theme.TokensFor(nil)
	origNilSize := theme.TokensPtrFor(nil).Native.FontSize
	nilCopy.Native.FontSize = 64
	if got := theme.TokensPtrFor(nil).Native.FontSize; got != origNilSize {
		t.Fatalf("mutating TokensFor(nil).Native corrupted fallback snapshot FontSize: got %v, want %v", got, origNilSize)
	}
}

func TestResolveOptionsCacheEvictionPreservesEqualValues(t *testing.T) {
	firstOpts := theme.AppearanceOptions{Mode: theme.AppearanceLight, Accent: s.RGB(10, 80, 140)}
	first := theme.ResolveOptions(firstOpts, false)
	// Evict all 16 cache slots with distinct accent colors.
	for i := 1; i <= 20; i++ {
		_ = theme.ResolveOptions(theme.AppearanceOptions{
			Mode:   theme.AppearanceLight,
			Accent: s.RGB(uint8(20+i*7), 90, 150),
		}, false)
	}
	after := theme.ResolveOptions(firstOpts, false)
	if !first.EqualValues(*after) {
		t.Fatal("re-resolved snapshot after cache eviction did not match EqualValues")
	}
	// While resident in cache, ResolveOptions reuses the exact same pointer with zero allocs.
	if again := theme.ResolveOptions(firstOpts, false); again != after {
		t.Fatal("resident ResolveOptions call did not reuse cached pointer")
	}
}

var retainedSnapshot *theme.Tokens

func BenchmarkResolveSnapshot(b *testing.B) {
	_ = theme.Resolve(theme.AppearanceDark, false)
	b.ReportAllocs()
	for b.Loop() {
		retainedSnapshot = theme.Resolve(theme.AppearanceDark, false)
	}
}

func TestTokensPtrForPreferences(t *testing.T) {
	for _, native := range []*ui.Theme{nil, theme.Resolve(theme.AppearanceDark, false).Native} {
		for _, contrast := range []bool{false, true} {
			for _, opaque := range []bool{false, true} {
				prefs := ui.Preferences{HighContrast: contrast, ReduceTransparency: opaque}
				base := theme.TokensPtrForPreferences(native, prefs)
				prefs.ReduceMotion = true
				got := theme.TokensPtrForPreferences(native, prefs)
				if got != base || got.ReduceMotion || got.HighContrast != contrast || got.ReduceTransparency != opaque {
					t.Errorf("native=%t preferences not reflected: %+v", native != nil, prefs)
				}
				if again := theme.TokensPtrForPreferences(native, prefs); again != got {
					t.Error("snapshot not shared")
				}
				if n := testing.AllocsPerRun(100, func() { theme.TokensPtrForPreferences(native, prefs) }); n != 0 {
					t.Errorf("warm snapshot allocated %g times", n)
				}
			}
		}
	}
}

func BenchmarkTokensPtrForPreferences(b *testing.B) {
	native := theme.Resolve(theme.AppearanceDark, false).Native
	prefs := ui.Preferences{HighContrast: true, ReduceTransparency: true, ReduceMotion: true}
	theme.TokensPtrForPreferences(native, prefs)
	b.ReportAllocs()
	for b.Loop() {
		theme.TokensPtrForPreferences(native, prefs)
	}
}
