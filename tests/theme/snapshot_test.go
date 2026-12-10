package theme_test

import (
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSnapshotReads(t *testing.T) {
	fallback := theme.TokensPtrOf(nil)
	if fallback != (*theme.Appearance)(nil).TokensPtr() || fallback != (&theme.Appearance{}).TokensPtr() || *fallback != theme.TokensFor(nil) {
		t.Fatal("empty inputs should resolve the same default snapshot")
	}
	if theme.ChartOf(nil) != fallback.Chart || theme.DiffOf(nil) != fallback.Diff || theme.AccentOf(nil) != fallback.Accent {
		t.Fatal("default domain palettes differ from the default snapshot")
	}
	for _, o := range allPresetCombos() {
		t.Run(comboName(o), func(t *testing.T) {
			app := theme.NewAppearance(o)
			p := app.TokensPtr()
			if *p != app.Tokens() || theme.ChartOf(p) != p.Chart || theme.DiffOf(p) != p.Diff || theme.AccentOf(p) != p.Accent {
				t.Fatal("snapshot and value or domain palettes differ")
			}
			copy := app.Tokens()
			copy.Action.Primary = ui.Transparent
			if p.Action.Primary == copy.Action.Primary {
				t.Fatal("an edited value changed the snapshot")
			}
			ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				native := theme.TokensPtrOf(c)
				if *native != theme.TokensFor(app.Theme) || *native != theme.TokensOf(c) {
					t.Fatal("native snapshot disagrees with value API")
				}
				theme.Adopt(c, app)
				if got := theme.TokensPtrOf(c); got != p || *got != theme.TokensOf(c) {
					t.Fatal("adopted snapshot disagrees with appearance")
				}
				if n := testing.AllocsPerRun(100, func() {
					if theme.TokensPtrOf(c) != p || app.TokensPtr() != p {
						t.Fatal("repeated lookup replaced snapshot")
					}
				}); n != 0 {
					t.Fatalf("cached lookup allocated %g times", n)
				}
			}, 80, 40)
		})
	}
}

func TestSnapshotsSurviveReplacement(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent})
	first := app.TokensPtr()
	original := *first
	var native, reduced *theme.Tokens
	var originalNative, originalReduced theme.Tokens
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, nil)
		c.SetTheme(app.Theme)
		native = theme.TokensPtrOf(c)
		theme.Adopt(c, app)
		reduced = theme.TokensPtrOf(c)
		if *reduced != theme.TokensOf(c) || reduced.Surface.Overlay.A != 255 {
			t.Fatal("window transparency preference missing from snapshot")
		}
	}, 80, 40, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: true}})
	firstNative, firstReduced := native, reduced
	originalNative, originalReduced = *native, *reduced
	if first == firstReduced || first.Surface.Overlay.A == 255 {
		t.Fatal("window override changed the direct appearance snapshot")
	}
	for i := range 24 {
		app.Theme.FontSize = float32(12 + i)
		app.Editor.Added = ui.RGB(uint8(i), 180, 60)
		tt.Frame()
		if got := app.TokensPtr(); *got != app.Tokens() || got == first {
			t.Fatalf("stale direct snapshot after change %d", i)
		}
	}
	if *first != original || *firstNative != originalNative || *firstReduced != originalReduced {
		t.Fatal("a retained snapshot changed after cache turnover")
	}
}

func TestConcurrentSnapshotReads(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{DarkPreset: theme.PresetQuietNoir, Mode: theme.AppearanceDark})
	before := app.TokensPtr()
	want := *before
	var wg sync.WaitGroup
	for i := range 12 {
		other := theme.NewAppearance(theme.AppearanceOptions{Accent: ui.RGB(uint8(i), 160, 72)})
		wg.Go(func() {
			for range 40 {
				p := app.TokensPtr()
				if *p != want || app.Tokens() != want || *other.TokensPtr() != other.Tokens() || *before != want {
					t.Error("concurrent readers saw inconsistent snapshots")
					return
				}
				_ = theme.TokensFor(other.Theme)
			}
		})
	}
	wg.Wait()
}

func TestWindowKeepsWorkingSetAcrossFrames(t *testing.T) {
	type frame struct {
		native, adopted *theme.Tokens
	}
	const windows = 6
	var views [windows]*ui.Tester
	var first, current [windows]frame
	for i := range views {
		app := theme.NewAppearance(theme.AppearanceOptions{})
		app.Theme.FontSize += float32(i)
		views[i] = ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			current[i].native = theme.TokensPtrOf(c)
			theme.Adopt(c, app)
			current[i].adopted = theme.TokensPtrOf(c)
		}, 40, 40)
	}
	first = current
	for _, tt := range views {
		tt.Frame()
	}
	if current != first {
		t.Error("an unchanged window rebuilt its snapshots after another window resolved tokens")
	}
}

func TestValueOnlyMissesDoNotAllocate(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{})
	if n := testing.AllocsPerRun(100, func() {
		app.Theme.Spacing++
		_ = app.Tokens()
		_ = theme.TokensFor(app.Theme)
	}); n != 0 {
		t.Errorf("resolving a new value allocated %g times", n)
	}
}

var retainedSnapshot *theme.Tokens

func BenchmarkRetainedSnapshot(b *testing.B) {
	app := theme.NewAppearance(theme.AppearanceOptions{})
	for _, tc := range []struct {
		name string
		read func(*ui.Context) *theme.Tokens
	}{
		{"value", func(c *ui.Context) *theme.Tokens { tok := theme.TokensOf(c); return &tok }},
		{"pointer", theme.TokensPtrOf},
	} {
		b.Run(tc.name, func(b *testing.B) {
			ran := false
			ui.NewTester(func(c *ui.Context) {
				if ran {
					return
				}
				ran = true
				theme.Adopt(c, app)
				_ = theme.TokensPtrOf(c)
				for b.Loop() {
					retainedSnapshot = tc.read(c)
				}
			}, 80, 40)
		})
	}
}
