package theme_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAppearancePassScope(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{LightPreset: theme.PresetPaperInk})
	adopt := true
	tt := ui.NewTester(func(c *ui.Context) {
		if got := theme.AppearanceOf(c); got != nil {
			t.Fatal("appearance survived build pass")
		}
		if !adopt {
			return
		}
		theme.Adopt(c, app)
		if theme.AppearanceOf(c) != app || theme.TokensOf(c) != app.Tokens() {
			t.Fatal("root tokens differ from live appearance")
		}
		if n := testing.AllocsPerRun(100, func() { _ = theme.TokensOf(c); _ = theme.AppearanceOf(c) }); n != 0 {
			t.Fatalf("cached lookup allocated %v", n)
		}
	}, 200, 100)
	tt.Frame()
	app.Theme.Text = ui.RGB(10, 22, 31)
	app.Theme.Surface = ui.RGB(200, 210, 208)
	app.Overlay = ui.RGB(220, 240, 224)
	app.Editor.Added = ui.RGB(12, 34, 23)
	tt.Frame()
	adopt = false
	tt.Frame()
}

func TestReducedTransparencyOverlayFallback(t *testing.T) {
	for _, dark := range []bool{false, true} {
		native := theme.Theme(dark)
		for _, overlay := range []ui.Color{{}, ui.RGBA(92, 77, 61, 0)} {
			app := &theme.Appearance{Theme: native, Overlay: overlay}
			want := overlay
			if overlay == (ui.Color{}) {
				want = theme.TokensFor(native).Surface.Overlay
			}
			want.A = 255
			ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, app)
				if got := theme.TokensOf(c).Surface.Overlay; got != want || app.Overlay != overlay {
					t.Errorf("dark=%v source=%v: resolved %v, want %v, retained %v", dark, overlay, got, want, app.Overlay)
				}
			}, 80, 60, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: true}})
		}
	}
}

func TestSharedThemeBindings(t *testing.T) {
	root := theme.NewAppearance(theme.AppearanceOptions{})
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	child := *parent
	child.Overlay = ui.RGB(30, 40, 50)
	ui.NewTester(func(c *ui.Context) {
		check := func(want *theme.Appearance) {
			t.Helper()
			if got := theme.TokensOf(c); got.Surface.Overlay != want.Overlay || theme.AppearanceOf(c) != want {
				t.Fatalf("overlay %v, want %v", got.Surface.Overlay, want.Overlay)
			}
		}
		theme.Adopt(c, root)
		theme.WithAppearance(c, parent, func() {
			check(parent)
			theme.WithAppearance(c, &child, func() { check(&child) })
			check(parent)
		})
		ui.Themed(c, parent.Theme).Children(func() { check(&child) })
		check(root)
		theme.Adopt(c, parent)
		theme.WithAppearance(c, &child, func() { check(&child) })
		check(parent)
	}, 80, 60)
}

func TestAppearanceKeyAndOverflow(t *testing.T) {
	const count = 24
	var apps [count]*theme.Appearance
	var identities [count]*int
	for i := range apps {
		apps[i] = theme.NewAppearance(theme.AppearanceOptions{})
	}
	root := theme.NewAppearance(theme.AppearanceOptions{})
	reverse := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, root)
		for j := range apps {
			i := j
			if reverse {
				i = count - 1 - j
			}
			c.Key(i)
			el := theme.WithAppearance(c, apps[i], func() {
				theme.WithAppearance(c, root, func() {
					if theme.AppearanceOf(c) != root {
						t.Fatal("nested appearance")
					}
				})
				if theme.AppearanceOf(c) != apps[i] {
					t.Fatal("scope did not restore")
				}
			})
			identity := ui.Local(el, "identity", func() int { return i })
			if identities[i] != nil && identities[i] != identity {
				t.Fatalf("appearance %d lost element identity", i)
			}
			identities[i] = identity
		}
		var nested func(int)
		nested = func(i int) {
			if i == len(apps) {
				return
			}
			app := apps[i]
			theme.WithAppearance(c, app, func() {
				nested(i + 1)
				if theme.AppearanceOf(c) != app || theme.TokensOf(c).Surface.Overlay != app.Overlay {
					t.Fatalf("nested appearance %d", i)
				}
				if i == len(apps)-1 {
					if alloc := testing.AllocsPerRun(100, func() { _ = theme.TokensOf(c) }); alloc != 0 {
						t.Fatalf("overflow lookup allocated %v", alloc)
					}
				}
			})
		}
		nested(0)
		for i, app := range apps {
			other := *app
			other.Overlay = ui.RGB(uint8(i), 18, 27)
			ui.Themed(c, app.Theme).Children(func() {
				if theme.TokensOf(c).Surface.Overlay != app.Overlay {
					t.Fatal("original slot")
				}
			})
			theme.WithAppearance(c, &other, nil)
			ui.Themed(c, app.Theme).Children(func() {
				if theme.AppearanceOf(c) != &other || theme.TokensOf(c).Surface.Overlay != other.Overlay {
					t.Fatalf("stale cached slot %d", i)
				}
			})
		}
	}, 200, 150)
	tt.Frame()
	reverse = true
	tt.Frame()
}

func TestDeferredListAppearance(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetQuietNoir})
	root := theme.NewAppearance(theme.AppearanceOptions{})
	list := ui.ListState{Header: func(i int) bool { return i%50 == 0 }}
	inside := false
	jump := true
	lateRow, lateHeader := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, root)
		theme.WithAppearance(c, app, func() {
			inside = true
			ui.List(c, &list, 2000, func(i int) {
				if !inside {
					lateRow = lateRow || i == 520
					lateHeader = lateHeader || i == 500
				}
				if theme.AppearanceOf(c) != app || theme.TokensOf(c).Preset != theme.PresetQuietNoir {
					t.Fatalf("row %d lost appearance", i)
				}
				ui.Box(c).Height(4)
			}).Height(270)
			inside = false
		})
		if jump {
			list.ScrollTo(520, ui.Start)
			jump = false
		}
	}, 400, 300)
	tt.Frame()
	if !lateRow || !lateHeader {
		t.Fatalf("deferred row %v, sticky header %v", lateRow, lateHeader)
	}
}

func TestIndependentWindowScopes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				if theme.AppearanceOf(c) != app || theme.TokensOf(c).Mode != mode {
					t.Fatal("window appearance")
				}
			}, 80, 60)
			// The SDK registers new runtimes on the UI thread. Build passes are window-local.
			t.Parallel()
			for range 3 {
				tt.Frame()
			}
		})
	}
}

func TestPassResetOnInput(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	passes := 0
	clickedAt := 0
	tt := ui.NewTester(func(c *ui.Context) {
		passes++
		if theme.AppearanceOf(c) != nil {
			t.Fatalf("stale appearance on pass %d", passes)
		}
		if clickedAt == 0 {
			theme.Adopt(c, app)
		}
		if ui.Button(c, "Activate").Clicked() {
			clickedAt = passes
		}
	}, 200, 100)
	if err := tt.Click("Activate"); err != nil {
		t.Fatal(err)
	}
	if clickedAt == 0 || passes <= clickedAt {
		t.Fatalf("click pass %d, final pass %d", clickedAt, passes)
	}
}

func TestScopeInvalidInputs(t *testing.T) {
	for _, c := range []*ui.Context{nil, {}} {
		theme.Adopt(c, nil)
		if theme.AppearanceOf(c) != nil || theme.WithAppearance(c, nil, nil).Valid() || theme.TokensOf(c) != theme.TokensFor(nil) {
			t.Fatal("invalid context")
		}
	}
	ui.NewTester(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{})
		for _, empty := range []*theme.Appearance{nil, {}} {
			theme.Adopt(c, app)
			theme.Adopt(c, empty)
			if theme.AppearanceOf(c) != nil {
				t.Fatal("empty adoption retained root")
			}
			called := false
			theme.WithAppearance(c, empty, func() { called = true })
			if !called {
				t.Fatal("empty appearance dropped children")
			}
		}
	}, 80, 60)
}

func TestUnadoptedTokensOfPassCacheAndInvalidation(t *testing.T) {
	light := theme.Theme(false)
	dark := theme.Theme(true)
	custom := theme.Theme(false)
	custom.Accent = ui.RGB(20, 110, 190)

	pass := 0
	tt := ui.NewTester(func(c *ui.Context) {
		pass++
		if pass == 1 {
			// Default unadopted theme caches after the first lookup in a pass.
			def := c.Theme()
			first := theme.TokensOf(c)
			if first != theme.TokensFor(def) {
				t.Fatal("default unadopted tokens differ from TokensFor")
			}
			if theme.AppearanceOf(c) != nil {
				t.Fatal("unadopted lookup unexpectedly bound an appearance")
			}
			if n := testing.AllocsPerRun(100, func() {
				if got := theme.TokensOf(c); got != first {
					t.Fatal("cached unadopted tokens drifted")
				}
			}); n != 0 {
				t.Fatalf("unadopted cached lookup allocated %v", n)
			}

			// Switching c.SetTheme mid-pass reflects the new theme immediately and caches it too.
			c.SetTheme(dark)
			gotDark := theme.TokensOf(c)
			if gotDark != theme.TokensFor(dark) || gotDark == first {
				t.Fatal("mid-pass SetTheme(dark) returned stale tokens")
			}
			if n := testing.AllocsPerRun(100, func() { _ = theme.TokensOf(c) }); n != 0 {
				t.Fatalf("mid-pass dark cached lookup allocated %v", n)
			}

			gotLight := theme.TokensFor(light)
			for range 8 {
				c.SetTheme(light)
				if got := theme.TokensOf(c); got != gotLight {
					t.Fatal("alternating unadopted light theme returned stale tokens")
				}
				c.SetTheme(dark)
				if got := theme.TokensOf(c); got != gotDark {
					t.Fatal("alternating unadopted dark theme returned stale tokens")
				}
			}

			// Mutating an owned *ui.Theme in place and calling SetTheme with the
			// same pointer within one pass must update TokensOf immediately.
			owned := theme.Theme(false)
			owned.Text = ui.RGB(16, 24, 32)
			c.SetTheme(owned)
			before := theme.TokensOf(c)
			if n := testing.AllocsPerRun(100, func() { _ = theme.TokensOf(c) }); n != 0 {
				t.Fatalf("owned unadopted cached lookup allocated %v", n)
			}
			owned.Text = ui.RGB(120, 20, 40)
			c.SetTheme(owned)
			after := theme.TokensOf(c)
			if after != theme.TokensFor(owned) || after.Text.Primary == before.Text.Primary {
				t.Fatalf("same-pointer mid-pass Theme mutation returned stale Text.Primary: got %v, want %v", after.Text.Primary, theme.TokensFor(owned).Text.Primary)
			}
			return
		}

		// Across passes, mutations to the same theme pointer are picked up cleanly.
		c.SetTheme(custom)
		got := theme.TokensOf(c)
		if got != theme.TokensFor(custom) {
			t.Fatal("across-pass mutated theme returned stale cached tokens")
		}
		if n := testing.AllocsPerRun(100, func() { _ = theme.TokensOf(c) }); n != 0 {
			t.Fatalf("across-pass cached lookup allocated %v", n)
		}
	}, 120, 80)

	tt.Frame()
	custom.Text = ui.RGB(18, 28, 38)
	custom.Surface = ui.RGB(230, 236, 240)
	tt.Frame()
}

func BenchmarkAlternatingUnadoptedThemes(b *testing.B) {
	light, dark := theme.Theme(false), theme.Theme(true)
	for _, tc := range []struct {
		name    string
		resolve func(*ui.Context) theme.Tokens
	}{
		{"pass-cache", theme.TokensOf},
		{"resolve-directly", func(c *ui.Context) theme.Tokens { return theme.TokensFor(c.Theme()) }},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			ran := false
			ui.NewTester(func(c *ui.Context) {
				if ran {
					return
				}
				ran = true
				for b.Loop() {
					c.SetTheme(light)
					_ = tc.resolve(c)
					c.SetTheme(dark)
					_ = tc.resolve(c)
				}
			}, 120, 80)
		})
	}
}

func TestApplyInteractiveInNilContext(t *testing.T) {
	tok := theme.NewAppearance(theme.AppearanceOptions{}).Tokens()
	for _, selected := range []bool{false, true} {
		ui.NewTester(func(c *ui.Context) {
			row := ui.Row(c).FillWidth().Height(32)
			got := tok.ApplyInteractiveIn(nil, row, selected, !selected, false)
			if !got.Valid() {
				t.Fatalf("selected=%v: ApplyInteractiveIn(nil, ...) returned invalid element", selected)
			}
		}, 120, 60)
	}
	if tok.ApplyInteractiveIn(nil, ui.Element{}, true, false, false).Valid() {
		t.Fatal("expected zero element to remain invalid")
	}
}

func TestCrossFrameValueCacheSingleFieldInvalidation(t *testing.T) {
	t.Run("editor-mutation", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var got theme.Tokens
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			got = theme.TokensOf(c)
		}, 120, 80)
		tt.Frame()
		before := got
		app.Editor.Added = ui.RGB(21, 99, 44)
		tt.Frame()
		if want := app.Tokens(); got != want || got.Diff.AddedText == before.Diff.AddedText {
			t.Fatalf("mutating *app.Editor alone returned stale tokens: got %v, want %v", got.Diff.AddedText, want.Diff.AddedText)
		}
	})

	t.Run("overlay-mutation", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		var got theme.Tokens
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			got = theme.TokensOf(c)
		}, 120, 80)
		tt.Frame()
		before := got
		app.Overlay = ui.RGB(28, 36, 48)
		tt.Frame()
		if want := app.Tokens(); got != want || got.Surface.Overlay == before.Surface.Overlay {
			t.Fatalf("mutating app.Overlay alone returned stale tokens: got %v, want %v", got.Surface.Overlay, want.Surface.Overlay)
		}
	})

	t.Run("reduce-transparency-toggle", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{
			Mode:          theme.AppearanceLight,
			PanelMaterial: theme.PanelTranslucent,
		})
		var got theme.Tokens
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, app)
			got = theme.TokensOf(c)
		}, 120, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: false}})
		tt.Frame()
		if got.Surface.Overlay.A == 255 {
			t.Fatalf("expected translucent overlay before toggle, got alpha %d", got.Surface.Overlay.A)
		}
		tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
		tt.Frame()
		if got.Surface.Overlay.A != 255 {
			t.Fatalf("toggling ReduceTransparency=true returned stale overlay alpha %d", got.Surface.Overlay.A)
		}
		tt.SetPreferences(ui.Preferences{ReduceTransparency: false})
		tt.Frame()
		if got.Surface.Overlay.A == 255 {
			t.Fatalf("toggling ReduceTransparency=false returned stale opaque overlay alpha %d", got.Surface.Overlay.A)
		}
	})

	t.Run("editor-nil-toggle", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var got theme.Tokens
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			got = theme.TokensOf(c)
		}, 120, 80)
		tt.Frame()

		saved := app.Editor
		custom := *saved
		custom.Added = ui.RGB(18, 128, 62)
		app.Editor = &custom
		tt.Frame()
		if want := app.Tokens(); got != want {
			t.Fatalf("replacing app.Editor returned stale tokens: got %+v, want %+v", got.Diff, want.Diff)
		}

		app.Editor = nil
		tt.Frame()
		if want := app.Tokens(); got != want {
			t.Fatalf("clearing app.Editor to nil returned stale tokens: got %+v, want %+v", got.Diff, want.Diff)
		}

		app.Editor = &editor.Theme{
			Background: saved.Background,
			Added:      ui.RGB(9, 140, 80),
			Text:       ui.RGB(20, 30, 45),
		}
		tt.Frame()
		if want := app.Tokens(); got != want {
			t.Fatalf("restoring non-nil app.Editor returned stale tokens: got %+v, want %+v", got.Diff, want.Diff)
		}
	})

	t.Run("font-and-size-mutation", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var got theme.Tokens
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			got = theme.TokensOf(c)
		}, 120, 80)
		tt.Frame()
		before := got

		app.Theme.Font = "CustomTestUIFont"
		tt.Frame()
		if want := app.Tokens(); got != want || got.Typography.UIFont == before.Typography.UIFont {
			t.Fatalf("mutating app.Theme.Font returned stale tokens: got %q, want %q", got.Typography.UIFont, want.Typography.UIFont)
		}

		beforeSize := got.Typography.Body
		app.Theme.FontSize = beforeSize + 3
		tt.Frame()
		if want := app.Tokens(); got != want || got.Typography.Body == beforeSize {
			t.Fatalf("mutating app.Theme.FontSize returned stale tokens: got %v, want %v", got.Typography.Body, want.Typography.Body)
		}
	})

	t.Run("accent-mutation", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var got theme.Tokens
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			got = theme.TokensOf(c)
		}, 120, 80)
		tt.Frame()
		before := got

		app.Theme.Accent = ui.RGB(184, 62, 24)
		tt.Frame()
		if want := app.Tokens(); got != want || got.Action.Primary == before.Action.Primary {
			t.Fatalf("mutating app.Theme.Accent returned stale tokens: got %v, want %v", got.Action.Primary, want.Action.Primary)
		}
	})

	t.Run("high-contrast-toggle", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		var got theme.Tokens
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			got = theme.TokensOf(c)
		}, 120, 80)
		tt.Frame()
		if got.HighContrast {
			t.Fatal("expected HighContrast=false initially")
		}

		app.Options.HighContrast = true
		tt.Frame()
		if want := app.Tokens(); got != want || !got.HighContrast {
			t.Fatalf("toggling app.Options.HighContrast=true returned stale tokens: got %t, want %t", got.HighContrast, want.HighContrast)
		}

		app.Options.HighContrast = false
		tt.Frame()
		if want := app.Tokens(); got != want || got.HighContrast {
			t.Fatalf("toggling app.Options.HighContrast=false returned stale tokens: got %t, want %t", got.HighContrast, want.HighContrast)
		}
	})

	t.Run("two-windows-isolated", func(t *testing.T) {
		shared := theme.NewAppearance(theme.AppearanceOptions{
			Mode:          theme.AppearanceLight,
			PanelMaterial: theme.PanelTranslucent,
		})
		var gotA, gotB theme.Tokens
		ttA := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, shared)
			gotA = theme.TokensOf(c)
		}, 100, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: false}})
		ttB := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, shared)
			gotB = theme.TokensOf(c)
		}, 100, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: true}})
		ttA.Frame()
		ttB.Frame()
		if gotA.Surface.Overlay.A == 255 || gotB.Surface.Overlay.A != 255 {
			t.Fatalf("window caches leaked across windows: A.alpha=%d B.alpha=%d", gotA.Surface.Overlay.A, gotB.Surface.Overlay.A)
		}
		// Mutating shared appearance with a genuine translucent overlay must preserve
		// alpha=200 in window A and opaque alpha=255 in window B across alternating refreshes.
		shared.Overlay = ui.Color{R: 64, G: 80, B: 96, A: 200}
		wantA := ui.Color{R: 64, G: 80, B: 96, A: 200}
		wantB := ui.Color{R: 64, G: 80, B: 96, A: 255}
		for round := range 3 {
			ttA.Frame()
			ttB.Frame()
			if gotA.Surface.Overlay != wantA || gotA.Surface.Overlay.A != 200 {
				t.Fatalf("round %d: window A overlay = %+v, want %+v", round, gotA.Surface.Overlay, wantA)
			}
			if gotB.Surface.Overlay != wantB || gotB.Surface.Overlay.A != 255 {
				t.Fatalf("round %d: window B overlay = %+v, want %+v", round, gotB.Surface.Overlay, wantB)
			}
		}
	})
}

func BenchmarkTokensOfAcrossFrames(b *testing.B) {
	b.Run("adopted", func(b *testing.B) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			_ = theme.TokensOf(c)
		}, 120, 80)
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			tt.Frame()
		}
	})
	b.Run("unadopted", func(b *testing.B) {
		t := theme.Theme(true)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(t)
			_ = theme.TokensOf(c)
		}, 120, 80)
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			tt.Frame()
		}
	})
}
