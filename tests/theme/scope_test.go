package theme_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
