package theme_test

import (
	"runtime"
	"testing"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFrameOneZeroFlickerAcrossModes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			wantBg := rgbaOf(theme.Resolve(mode, false).Surface.Canvas)
			h := testkit.New(t, func() {
				ui.Box().Style(
					s.Size(s.Fill),
					s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
				)
			}, testkit.WithSize(80, 80), testkit.WithMode(mode))

			// Frame 1 (immediately after New, before any extra Frame()) must match target mode.
			if got := h.Image().RGBAAt(40, 40); got != wantBg {
				t.Fatalf("Frame 1 %s pixel = %v, want %v", mode, got, wantBg)
			}
			// Native theme must also match on Frame 1 with zero flash.
			if native := h.Tokens().Peek().Native; native == nil || rgbaOf(native.Background) != wantBg {
				t.Fatalf("Frame 1 native theme background mismatch for %s", mode)
			}
		})
	}
}

func TestRuntimeAppearanceHotSwitch(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Size(s.Fill),
			s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
		)
	}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceLight))

	for _, mode := range []theme.AppearanceMode{
		theme.AppearanceDark,
		theme.AppearanceBlack,
		theme.AppearanceLight,
		theme.AppearanceBlack,
	} {
		h.SetMode(mode)
		want := rgbaOf(theme.Resolve(mode, false).Surface.Canvas)
		if got := h.Image().RGBAAt(40, 40); got != want {
			t.Fatalf("hot-switch to %s: pixel = %v, want %v", mode, got, want)
		}
		if cur := h.Tokens().Peek(); cur.Mode != mode {
			t.Fatalf("hot-switch to %s: Tokens().Mode = %v", mode, cur.Mode)
		}
	}
}

func TestAdoptOptionsReactsToHighContrastAndReduceTransparency(t *testing.T) {
	opts := theme.AppearanceOptions{
		Mode:          theme.AppearanceLight,
		LightPreset:   theme.PresetPaperSlate,
		PanelMaterial: theme.PanelTranslucent,
	}
	var got *theme.Tokens
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Size(s.Fill),
			s.Background(theme.Color(func(cur *theme.Tokens) s.Color {
				got = cur
				return cur.Surface.Canvas
			})),
		)
		_ = tok
	}, testkit.WithSize(100, 80), testkit.WithAppearanceOptions(opts))

	if got == nil || got.Preset != theme.PresetPaperSlate || got.HighContrast || got.Surface.Overlay.A == 255 {
		t.Fatalf("initial tokens = %+v", got)
	}

	// Enable HighContrast + ReduceTransparency live via desktop preferences.
	h.SetPreferences(ui.Preferences{HighContrast: true, ReduceTransparency: true})
	h.Frame()
	if !got.HighContrast || got.Surface.Overlay.A != 255 {
		t.Fatalf("after HC+RT prefs: HighContrast=%t Overlay.A=%d", got.HighContrast, got.Surface.Overlay.A)
	}

	// Disable both preferences live and verify recovery.
	h.SetPreferences(ui.Preferences{})
	h.Frame()
	if got.HighContrast || got.Surface.Overlay.A == 255 {
		t.Fatalf("after clearing prefs: HighContrast=%t Overlay.A=%d", got.HighContrast, got.Surface.Overlay.A)
	}

	// Live option switch to Dark Midnight Slate.
	opts.Mode = theme.AppearanceDark
	opts.DarkPreset = theme.PresetMidnightSlate
	h.SetAppearanceOptions(opts)
	if got.Mode != theme.AppearanceDark || got.Preset != theme.PresetMidnightSlate {
		t.Fatalf("after option switch: mode=%v preset=%q", got.Mode, got.Preset)
	}
}

func TestAdoptAppearanceSignalAndReducedTransparencyFallback(t *testing.T) {
	for _, dark := range []bool{false, true} {
		native := theme.Theme(dark)
		for _, overlay := range []s.Color{{}, s.RGBA(92, 77, 61, 0)} {
			app := &theme.Appearance{Theme: native, Overlay: overlay}
			want := overlay
			if !overlay.IsSet() {
				want = theme.TokensFor(native).Surface.Overlay
			}
			want = theme.WithAlpha8(want, 255)

			var gotOverlay s.Color
			h := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				tok := theme.TokensOf()
				ui.Box().Style(s.Size(16)).Draw(func(_ *ui.Painter, _ ui.Rect) {
					gotOverlay = tok.Peek().Surface.Overlay
				})
			}, testkit.WithSize(80, 60), testkit.WithoutTheme(), testkit.WithPreferences(ui.Preferences{ReduceTransparency: true}))
			h.Frame()
			if gotOverlay != want || app.Overlay != overlay {
				t.Errorf("dark=%v source=%v: resolved %v, want %v, retained %v", dark, overlay, gotOverlay, want, app.Overlay)
			}
		}
	}

	// Reactive *ui.Signal[*theme.Appearance] swaps cleanly at runtime.
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetQuietNoir})
	appSig := ui.NewSignal(lightApp)
	var liveMode theme.AppearanceMode
	var livePreset theme.PresetID
	h := testkit.New(t, func() {
		theme.AdoptAppearance(appSig)
		ui.Box().Style(s.Size(s.Fill), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
			liveMode = tok.Mode
			livePreset = tok.Preset
			return tok.Surface.Canvas
		})))
	}, testkit.WithSize(80, 60), testkit.WithoutTheme())
	if liveMode != theme.AppearanceLight {
		t.Fatalf("initial signal appearance mode = %v, want Light", liveMode)
	}
	appSig.Set(darkApp)
	h.Frame()
	if liveMode != theme.AppearanceDark || livePreset != theme.PresetQuietNoir {
		t.Fatalf("updated signal appearance = (%v, %q), want (Dark, %q)", liveMode, livePreset, theme.PresetQuietNoir)
	}
}

func TestUnadoptedTokensOfFollowsNativeThemeAndPreferences(t *testing.T) {
	dark := theme.Theme(true)
	var got *theme.Tokens
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Box().Style(s.Size(s.Fill), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
			got = tok
			return tok.Surface.Canvas
		})))
	}, testkit.WithSize(80, 60), testkit.WithoutTheme())

	if got == nil || got.Mode != theme.AppearanceLight {
		t.Fatalf("unadopted initial mode = %+v, want Light", got)
	}

	ctx.SetTheme(dark)
	h.Frame()
	if got.Mode != theme.AppearanceDark {
		t.Fatalf("unadopted after SetTheme(dark): mode = %v, want Dark", got.Mode)
	}

	h.SetPreferences(ui.Preferences{HighContrast: true})
	h.Frame()
	if !got.HighContrast {
		t.Fatal("unadopted TokensOf did not follow HighContrast preference")
	}
}

func TestConcreteRGBATokensNeverThemedAndPreserveMixHue(t *testing.T) {
	if count := theme.ColorRoleCount(); count != 248 {
		t.Fatalf("ColorRoleCount() = %d, want 248", count)
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := theme.Resolve(mode, false)
		for _, spec := range tok.Catalog() {
			if spec.Color.Themed() {
				t.Fatalf("%s/%s returned symbolic themed color instead of concrete RGBA", mode, spec.Name)
			}
		}
		mixed := tok.Action.Primary.Mix(tok.Surface.Canvas, 0.5)
		if mixed.Themed() {
			t.Fatalf("%s Action.Primary.Mix returned themed color", mode)
		}
		if mixed == tok.Action.Primary || mixed == tok.Surface.Canvas {
			t.Fatalf("%s Action.Primary.Mix collapsed to an endpoint: %v", mode, mixed)
		}
	}
}

func TestCompiledRecipesHoverRunsZeroBindings(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("Primary").Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonPrimary }))
			ui.Button("Neutral").Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonNeutral }))
			ui.Button("Quiet").Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonQuiet }))
			ui.Button("Danger").Style(theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.ButtonDanger }))
		})
	}, testkit.WithSize(240, 220), testkit.WithMode(theme.AppearanceDark))
	h.SettleFrames(1)

	for _, name := range []string{"Primary", "Neutral", "Quiet", "Danger"} {
		h.AssertBudget("hover "+name, testkit.Budget{
			Bindings: testkit.Zero,
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			h.MustHover(name)
		})
	}
}

func TestAdoptAndWithTokensNilSafe(t *testing.T) {
	called := false
	h := testkit.New(t, func() {
		theme.AdoptTokens(nil)
		theme.WithTokens(nil, func() {
			called = true
			ui.Box().Style(s.Size(12))
		})
	}, testkit.WithSize(80, 60), testkit.WithoutTheme())
	h.Frame()
	if !called {
		t.Fatal("WithTokens(nil, build) did not invoke build")
	}
}

func TestScopeRegistryReleasesClosedWindows(t *testing.T) {
	baseline := theme.ActiveScopeCount()

	// Repeatedly open and close unadopted windows calling TokensOf, AdoptTokens(nil),
	// and WithTokens (both root-lived and dynamically unmounted).
	for range 12 {
		// 1. Read-only TokensOf / Style / Color / TextRoleStyle must NEVER register a window.
		ttRead := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Size(20),
				s.Background(theme.Color(func(cur *theme.Tokens) s.Color { return cur.Surface.Canvas })),
				theme.Style(func(cur *theme.Tokens) s.Attr { return cur.Recipes.Panel }),
			).Children(func() {
				ui.Text("hello").Style(theme.TextRoleStyle(theme.TextBody))
			})
			_ = tok
		}, testkit.WithSize(80, 60), testkit.WithoutTheme())
		ttRead.Frame()
		if got := theme.ActiveScopeCount(); got != baseline {
			ttRead.Close()
			t.Fatalf("unadopted TokensOf registered window scope: got %d, want baseline %d", got, baseline)
		}
		ttRead.Close()

		// 2. AdoptTokens(nil) on an unadopted window must NEVER register a window.
		ttNil := testkit.New(t, func() {
			theme.AdoptTokens(nil)
			ui.Box().Style(s.Size(20))
		}, testkit.WithSize(80, 60), testkit.WithoutTheme())
		ttNil.Frame()
		if got := theme.ActiveScopeCount(); got != baseline {
			ttNil.Close()
			t.Fatalf("AdoptTokens(nil) registered window scope: got %d, want baseline %d", got, baseline)
		}
		ttNil.Close()

		// 3. Unadopted window with WithTokens must clean up when the subtree unmounts or closes.
		showScoped := ui.NewSignal(true)
		subSig := ui.NewSignal(theme.Resolve(theme.AppearanceBlack, false))
		ttScoped := testkit.New(t, func() {
			ui.Show(showScoped, func() {
				theme.WithTokens(subSig, func() {
					ui.Box().Style(s.Size(20), theme.Style(func(cur *theme.Tokens) s.Attr { return cur.Recipes.Panel }))
				})
			})
		}, testkit.WithSize(80, 60), testkit.WithoutTheme())
		ttScoped.Frame()
		if got := theme.ActiveScopeCount(); got != baseline+1 {
			ttScoped.Close()
			t.Fatalf("active WithTokens scope count = %d, want %d", got, baseline+1)
		}
		showScoped.Set(false)
		ttScoped.Frame()
		if got := theme.ActiveScopeCount(); got != baseline {
			ttScoped.Close()
			t.Fatalf("after unmounting last WithTokens scope: count = %d, want baseline %d", got, baseline)
		}
		ttScoped.Close()

		// 4. Adopted window cleared via AdoptTokens(nil) must release its registry entry immediately.
		clearRoot := ui.NewSignal(false)
		modeSig := ui.NewSignal(theme.AppearanceDark)
		ttAdopted := testkit.New(t, func() {
			theme.Adopt(modeSig)
			ui.Show(clearRoot, func() {
				theme.AdoptTokens(nil)
			})
			ui.Box().Style(s.Size(20), s.Background(theme.Color(func(cur *theme.Tokens) s.Color { return cur.Surface.Canvas })))
		}, testkit.WithSize(80, 60), testkit.WithoutTheme())
		ttAdopted.Frame()
		if got := theme.ActiveScopeCount(); got != baseline+1 {
			ttAdopted.Close()
			t.Fatalf("active Adopt scope count = %d, want %d", got, baseline+1)
		}
		clearRoot.Set(true)
		ttAdopted.Frame()
		if got := theme.ActiveScopeCount(); got != baseline {
			ttAdopted.Close()
			t.Fatalf("after AdoptTokens(nil): count = %d, want baseline %d", got, baseline)
		}
		ttAdopted.Close()
	}

	if got := theme.ActiveScopeCount(); got != baseline {
		t.Fatalf("final ActiveScopeCount() = %d, want baseline %d", got, baseline)
	}
}

func TestRepeatedAdoptReplacesSourceAndSurvivesOldCleanup(t *testing.T) {
	showA := ui.NewSignal(true)
	showB := ui.NewSignal(false)
	clearAll := ui.NewSignal(false)
	modeA := ui.NewSignal(theme.AppearanceDark)
	modeB := ui.NewSignal(theme.AppearanceBlack)

	var ctx *ui.Context
	var oldMode, newMode theme.AppearanceMode
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Show(showA, func() {
			theme.Adopt(modeA)
		})
		// Component mounted while A is active must track successor B once adopted.
		ui.Box().Style(
			s.Size(20),
			s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
				oldMode = tok.Mode
				return tok.Surface.Canvas
			})),
		)
		ui.Show(showB, func() {
			theme.Adopt(modeB)
			ui.Box().Style(
				s.Size(20),
				s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
					newMode = tok.Mode
					return tok.Surface.Canvas
				})),
			)
		})
		ui.Show(clearAll, func() {
			theme.AdoptTokens(nil)
		})
	}, testkit.WithSize(100, 80), testkit.WithoutTheme())

	if oldMode != theme.AppearanceDark {
		t.Fatalf("initial A mode = %v, want Dark", oldMode)
	}
	if got := theme.ModeOf(ui.Untrack(ctx.Theme)); got != theme.AppearanceDark {
		t.Fatalf("initial native mode = %v, want Dark", got)
	}

	// Adopt B while A is still mounted.
	showB.Set(true)
	h.Frame()
	if oldMode != theme.AppearanceBlack || newMode != theme.AppearanceBlack {
		t.Fatalf("after Adopt B: old=%v new=%v, want Black/Black", oldMode, newMode)
	}
	if got := theme.ModeOf(ui.Untrack(ctx.Theme)); got != theme.AppearanceBlack {
		t.Fatalf("after Adopt B: native mode = %v, want Black", got)
	}

	// Mutating A must NOT affect native theme or either component.
	modeA.Set(theme.AppearanceLight)
	h.Frame()
	if oldMode != theme.AppearanceBlack || newMode != theme.AppearanceBlack {
		t.Fatalf("after mutating superseded A: old=%v new=%v, want Black/Black", oldMode, newMode)
	}
	if got := theme.ModeOf(ui.Untrack(ctx.Theme)); got != theme.AppearanceBlack {
		t.Fatalf("after mutating superseded A: native mode = %v, want Black", got)
	}

	// Unmounting A must NOT clobber B's scope or watch.
	showA.Set(false)
	h.Frame()
	if oldMode != theme.AppearanceBlack || newMode != theme.AppearanceBlack {
		t.Fatalf("after unmounting A: old=%v new=%v, want Black/Black", oldMode, newMode)
	}
	if got := theme.ModeOf(ui.Untrack(ctx.Theme)); got != theme.AppearanceBlack {
		t.Fatalf("after unmounting A: native mode = %v, want Black", got)
	}

	// Mutating B after A unmounted must update native theme and BOTH components.
	modeB.Set(theme.AppearanceLight)
	h.Frame()
	if oldMode != theme.AppearanceLight || newMode != theme.AppearanceLight {
		t.Fatalf("after mutating B: old=%v new=%v, want Light/Light", oldMode, newMode)
	}
	if got := theme.ModeOf(ui.Untrack(ctx.Theme)); got != theme.AppearanceLight {
		t.Fatalf("after mutating B: native mode = %v, want Light", got)
	}

	// Clearing root adoption via AdoptTokens(nil) restores initial native theme cleanly.
	modeB.Set(theme.AppearanceDark)
	h.Frame()
	clearAll.Set(true)
	h.Frame()
	if got := theme.ModeOf(ui.Untrack(ctx.Theme)); got != theme.AppearanceLight {
		t.Fatalf("after AdoptTokens(nil): native mode = %v, want Light (initial)", got)
	}
	if oldMode != theme.AppearanceLight {
		t.Fatalf("after AdoptTokens(nil): old component mode = %v, want Light", oldMode)
	}
}

func TestNilAndTypedNilReadersAlignNativeAndSemantic(t *testing.T) {
	// 1. Typed-nil readers must never panic across Adopt/AdoptOptions/AdoptTokens/WithTokens/WithOptions.
	var (
		nilTokSig  *ui.Signal[*theme.Tokens]
		nilModeSig *ui.Signal[theme.AppearanceMode]
		nilOptsSig *ui.Signal[theme.AppearanceOptions]
	)
	hTypedNil := testkit.New(t, func() {
		theme.Adopt(nilModeSig)
		theme.AdoptOptions(nilOptsSig)
		theme.AdoptTokens(nilTokSig)
		theme.WithTokens(nilTokSig, func() {
			ui.Text("typed-nil-tokens").Style(theme.TextRoleStyle(theme.TextBody))
		})
		theme.WithOptions(nilOptsSig, func() {
			ui.Text("typed-nil-opts").Style(theme.TextRoleStyle(theme.TextLabel))
		})
	}, testkit.WithSize(160, 80), testkit.WithoutTheme())
	hTypedNil.Frame()
	if !hTypedNil.HasText("typed-nil-tokens") || !hTypedNil.HasText("typed-nil-opts") {
		t.Fatal("typed-nil WithTokens/WithOptions did not render children")
	}

	// 2. Live nil -> valid -> nil transitions in both AdoptTokens and WithTokens
	// must never panic in TextRoleStyle/Style and must keep native and semantic aligned.
	rootSig := ui.NewSignal[*theme.Tokens](nil)
	subSig := ui.NewSignal[*theme.Tokens](nil)
	var ctx *ui.Context
	var rootMode, subMode theme.AppearanceMode
	var subNativeMode theme.AppearanceMode

	h := testkit.New(t, func() {
		ctx = ui.Current()
		theme.AdoptTokens(rootSig)
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Text("root").Style(
				theme.TextRoleStyle(theme.TextBody),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					rootMode = tok.Mode
					return s.Background(tok.Surface.Canvas)
				}),
			)
			theme.WithTokens(subSig, func() {
				ui.Text("sub").Style(
					theme.TextRoleStyle(theme.TextLabel),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						subMode = tok.Mode
						return s.Background(tok.Surface.Canvas)
					}),
				).Draw(func(p *ui.Painter, _ ui.Rect) {
					subNativeMode = theme.ModeOf(p.Theme())
				})
			})
		})
	}, testkit.WithSize(160, 100), testkit.WithoutTheme())

	checkModes := func(step string, wantRoot, wantSub theme.AppearanceMode) {
		t.Helper()
		if rootMode != wantRoot || theme.ModeOf(ui.Untrack(ctx.Theme)) != wantRoot {
			t.Fatalf("%s: root semantic=%v native=%v, want %v", step, rootMode, theme.ModeOf(ui.Untrack(ctx.Theme)), wantRoot)
		}
		if subMode != wantSub || subNativeMode != wantSub {
			t.Fatalf("%s: sub semantic=%v native=%v, want %v", step, subMode, subNativeMode, wantSub)
		}
	}

	checkModes("initial nil", theme.AppearanceLight, theme.AppearanceLight)

	rootSig.Set(theme.Resolve(theme.AppearanceDark, false))
	subSig.Set(theme.Resolve(theme.AppearanceBlack, true))
	h.Frame()
	checkModes("valid", theme.AppearanceDark, theme.AppearanceBlack)

	rootSig.Set(nil)
	subSig.Set(nil)
	h.Frame()
	checkModes("back to nil", theme.AppearanceLight, theme.AppearanceLight)
}

func TestEquivalentWindowThemeKeepsAdoptedSemanticColors(t *testing.T) {
	custom := *theme.Resolve(theme.AppearanceLight, false)
	custom.Surface.Canvas = custom.Action.Primary
	source := ui.NewSignal(&custom)
	var c *ui.Context
	var reader ui.Reader[*theme.Tokens]
	var observed s.Color
	h := testkit.New(t, func() {
		c = ui.Current()
		theme.AdoptTokens(source)
		reader = theme.TokensOf()
		ui.Watch(func() s.Color { return reader.Get().Surface.Canvas }, func(next, _ s.Color) { observed = next })
		ui.Box()
	}, testkit.WithoutTheme())
	check := func(want s.Color) {
		t.Helper()
		h.Frame()
		if got := reader.Peek().Surface.Canvas; got != want || observed != want {
			t.Fatalf("canvas peek=%v binding=%v, want %v", got, observed, want)
		}
	}
	check(custom.Surface.Canvas)
	clone := *c.Theme()
	c.SetTheme(&clone)
	check(custom.Surface.Canvas)
	c.SetTheme(theme.Theme(true))
	check(theme.Resolve(theme.AppearanceDark, false).Surface.Canvas)
	source.Set(theme.Resolve(theme.AppearanceBlack, false))
	check(theme.Resolve(theme.AppearanceBlack, false).Surface.Canvas)
}

func TestAppearanceOverridesAcrossEquivalentReplacement(t *testing.T) {
	base := theme.Theme(false)
	first := s.RGBA(41, 72, 89, 220)
	next := s.RGBA(35, 68, 151, 225)
	fallback := theme.TokensFor(base).Surface.Overlay
	source := ui.NewSignal(&theme.Appearance{Theme: base, Overlay: first})
	child := ui.NewSignal(false)
	var c *ui.Context
	var root, local ui.Reader[*theme.Tokens]
	var rootColor, localColor s.Color
	h := testkit.New(t, func() {
		c = ui.Current()
		adopted := theme.AdoptAppearance(source)
		root = theme.TokensOf()
		ui.Watch(func() s.Color { return root.Get().Surface.Overlay }, func(v, _ s.Color) { rootColor = v })
		ui.Show(child.Get, func() {
			theme.WithTokens(adopted, func() {
				local = theme.TokensOf()
				ui.Watch(func() s.Color { return local.Get().Surface.Overlay }, func(v, _ s.Color) { localColor = v })
				ui.Box()
			})
		})
	}, testkit.WithoutTheme())
	check := func(label string, r ui.Reader[*theme.Tokens], observed, want s.Color) {
		t.Helper()
		if r == nil {
			t.Fatal(label, "missing token reader")
		}
		if got := r.Peek().Surface.Overlay; got != want || observed != want {
			t.Errorf("%s: peek=%v binding=%v want=%v", label, got, observed, want)
		}
	}
	check("adopted", root, rootColor, first)
	clone := *c.Theme()
	c.SetTheme(&clone)
	h.Frame()
	check("detached", root, rootColor, fallback)
	child.Set(true)
	h.Frame()
	check("explicit child", local, localColor, first)
	check("window after child mount", root, rootColor, fallback)
	source.Set(&theme.Appearance{Theme: base, Overlay: next})
	h.Frame()
	check("republished window", root, rootColor, next)
	check("republished child", local, localColor, next)
}

func TestNativeReplacementAndReadoptionReachMountedReaders(t *testing.T) {
	mode := ui.NewSignal(theme.AppearanceLight)
	var c *ui.Context
	var tokens ui.Reader[*theme.Tokens]
	var observed theme.AppearanceMode
	h := testkit.New(t, func() {
		c = ui.Current()
		theme.Adopt(mode)
		tokens = theme.TokensOf()
		ui.Watch(func() theme.AppearanceMode { return tokens.Get().Mode }, func(next, _ theme.AppearanceMode) { observed = next })
		ui.Box()
	}, testkit.WithoutTheme())
	check := func(want theme.AppearanceMode) {
		t.Helper()
		if got := tokens.Peek().Mode; got != want || observed != want {
			t.Fatalf("peek %q and binding %q, want %q", got, observed, want)
		}
	}
	check(theme.AppearanceLight)
	c.SetTheme(theme.Theme(true))
	h.Frame()
	check(theme.AppearanceDark)
	mode.Set(theme.AppearanceBlack)
	h.Frame()
	check(theme.AppearanceBlack)
}

func TestReplacementBeforeMountKeepsWindowAndRawScopesSeparate(t *testing.T) {
	for _, adopted := range []bool{true, false} {
		var c *ui.Context
		var window, local ui.Reader[*theme.Tokens]
		h := testkit.New(t, func() {
			c = ui.Current()
			if adopted {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			}
			c.SetTheme(theme.Theme(false))
			window = theme.TokensOf()
			ui.Themed(theme.Theme(true)).Children(func() {
				local = theme.TokensOf()
				ui.Box()
			})
		}, testkit.WithoutTheme())
		check := func(want theme.AppearanceMode) {
			t.Helper()
			if window.Peek().Mode != want || local.Peek().Mode != theme.AppearanceDark {
				t.Fatalf("adopted %v, window %v, local %v, want %v and dark", adopted, window.Peek().Mode, local.Peek().Mode, want)
			}
		}
		check(theme.AppearanceLight)
		c.SetTheme(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme)
		h.Frame()
		check(theme.AppearanceBlack)
		h.SetPreferences(ui.Preferences{HighContrast: true})
		h.Frame()
		if adopted {
			// Adopt republishes the configured mode with the new preference.
			check(theme.AppearanceLight)
		} else {
			check(theme.AppearanceBlack)
		}
		if !local.Peek().HighContrast {
			t.Fatal("native subtree lost the window contrast preference")
		}
	}
}

func TestAdoptAndWithAppearanceReactToSystemHighContrast(t *testing.T) {
	cases := []struct {
		name string
		opts theme.AppearanceOptions
	}{
		{"light", theme.AppearanceOptions{Mode: theme.AppearanceLight, LightPreset: theme.PresetPaperSlate}},
		{"dark-translucent", theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent}},
		{"dark-accent", theme.AppearanceOptions{Mode: theme.AppearanceDark, Accent: s.RGB(200, 60, 120)}},
		{"oled", theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rootApp := theme.NewAppearance(tc.opts)
			subOpts := theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetQuietNoir}
			if tc.opts.Mode == theme.AppearanceDark {
				subOpts = theme.AppearanceOptions{Mode: theme.AppearanceBlack}
			}
			subApp := theme.NewAppearance(subOpts)
			origRootTheme := *rootApp.Theme
			origSubTheme := *subApp.Theme

			wantRootStd := theme.ResolveOptions(tc.opts, false)
			hcRootOpts := tc.opts
			hcRootOpts.HighContrast = true
			wantRootHC := theme.ResolveOptions(hcRootOpts, false)

			wantSubStd := theme.ResolveOptions(subOpts, false)
			hcSubOpts := subOpts
			hcSubOpts.HighContrast = true
			wantSubHC := theme.ResolveOptions(hcSubOpts, false)

			var rootTok, subTok *theme.Tokens
			var ctx *ui.Context
			h := testkit.New(t, func() {
				ctx = ui.Current()
				theme.AdoptAppearance(rootApp)
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					ui.Box().Style(s.Size(20), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
						rootTok = tok
						return tok.Surface.Canvas
					})))
					theme.WithAppearance(subApp, func() {
						ui.Box().Style(s.Size(20), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
							subTok = tok
							return tok.Surface.Canvas
						})))
					})
				})
			}, testkit.WithSize(100, 80), testkit.WithoutTheme())

			if rootTok == nil || subTok == nil {
				t.Fatal("initial tokens missing")
			}
			if rootTok.HighContrast || !rootTok.EqualValues(*wantRootStd) {
				t.Fatalf("initial root tokens mismatch: hc=%t", rootTok.HighContrast)
			}
			if subTok.HighContrast || !subTok.EqualValues(*wantSubStd) {
				t.Fatalf("initial scoped tokens mismatch: hc=%t", subTok.HighContrast)
			}

			// Turn on system HighContrast live.
			h.SetPreferences(ui.Preferences{HighContrast: true})
			h.Frame()
			if !rootTok.HighContrast || !rootTok.Traits.StrongBorders || !rootTok.EqualValues(*wantRootHC) {
				t.Fatalf("after HC=true: root tokens mismatch (hc=%t focusW=%g border=%v want=%v)",
					rootTok.HighContrast, rootTok.Focus.Width, rootTok.Border.Base, wantRootHC.Border.Base)
			}
			if !subTok.HighContrast || !subTok.Traits.StrongBorders || !subTok.EqualValues(*wantSubHC) {
				t.Fatalf("after HC=true: scoped tokens mismatch (hc=%t focusW=%g border=%v want=%v)",
					subTok.HighContrast, subTok.Focus.Width, subTok.Border.Base, wantSubHC.Border.Base)
			}
			if native := ui.Untrack(ctx.Theme); native == nil || native.FocusRingWidth < 3 || native.Border != wantRootHC.Native.Border {
				t.Fatalf("after HC=true: native window theme did not upgrade to HC: %+v", native)
			}
			// Source *Appearance values must never be mutated.
			if rootApp.Options.HighContrast || *rootApp.Theme != origRootTheme {
				t.Fatal("AdoptAppearance mutated source rootApp under system HC")
			}
			if subApp.Options.HighContrast || *subApp.Theme != origSubTheme {
				t.Fatal("WithAppearance mutated source subApp under system HC")
			}

			// Turn off system HighContrast live and verify clean recovery.
			h.SetPreferences(ui.Preferences{})
			h.Frame()
			if rootTok.HighContrast || !rootTok.EqualValues(*wantRootStd) {
				t.Fatalf("after HC=false: root tokens did not recover (hc=%t)", rootTok.HighContrast)
			}
			if subTok.HighContrast || !subTok.EqualValues(*wantSubStd) {
				t.Fatalf("after HC=false: scoped tokens did not recover (hc=%t)", subTok.HighContrast)
			}
		})
	}
}

func TestAdoptAndWithAppearancePreserveHostOverridesUnderSystemHighContrast(t *testing.T) {
	// 1. Both AdoptAppearance and WithAppearance with Options.Accent != 0 must
	// preserve host-overridden Accent, Focus, and Selection across live HC toggles.
	rootOpts := theme.AppearanceOptions{Mode: theme.AppearanceDark, Accent: s.RGB(200, 60, 120)}
	subOpts := theme.AppearanceOptions{Mode: theme.AppearanceLight, Accent: s.RGB(200, 60, 120)}

	rootApp := theme.NewAppearance(rootOpts)
	subApp := theme.NewAppearance(subOpts)

	customRootAccent := s.RGB(48, 178, 108)
	customRootFocus := s.RGB(255, 214, 70)
	customRootSelection := s.RGBA(255, 214, 70, .35)
	rootApp.Theme.Accent = customRootAccent
	rootApp.Theme.Focus = customRootFocus
	rootApp.Theme.Selection = customRootSelection

	customSubAccent := s.RGB(18, 118, 132)
	customSubFocus := s.RGB(142, 46, 178)
	customSubSelection := s.RGBA(142, 46, 178, .28)
	subApp.Theme.Accent = customSubAccent
	subApp.Theme.Focus = customSubFocus
	subApp.Theme.Selection = customSubSelection

	origRootTheme := *rootApp.Theme
	origSubTheme := *subApp.Theme

	var rootTok, subTok *theme.Tokens
	h := testkit.New(t, func() {
		theme.AdoptAppearance(rootApp)
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Box().Style(s.Size(20), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
				rootTok = tok
				return tok.Surface.Canvas
			})))
			theme.WithAppearance(subApp, func() {
				ui.Box().Style(s.Size(20), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
					subTok = tok
					return tok.Surface.Canvas
				})))
			})
		})
	}, testkit.WithSize(100, 80), testkit.WithoutTheme())

	initialRoot := *rootTok
	initialSub := *subTok

	h.SetPreferences(ui.Preferences{HighContrast: true})
	h.Frame()

	if !rootTok.HighContrast || rootTok.Focus.Width < 3 {
		t.Fatalf("root did not activate HighContrast: hc=%t focusW=%g", rootTok.HighContrast, rootTok.Focus.Width)
	}
	if rootTok.AccentSeed() != customRootAccent || rootTok.Native.Accent != customRootAccent {
		t.Errorf("root HC overwrote host Accent: seed=%v native=%v want=%v", rootTok.AccentSeed(), rootTok.Native.Accent, customRootAccent)
	}
	if rootTok.Focus.Ring != customRootFocus || rootTok.Native.Focus != customRootFocus {
		t.Errorf("root HC overwrote host Focus: ring=%v native=%v want=%v", rootTok.Focus.Ring, rootTok.Native.Focus, customRootFocus)
	}
	if rootTok.Selection.TextSurface != customRootSelection || rootTok.Native.Selection != customRootSelection {
		t.Errorf("root HC overwrote host Selection: text=%v native=%v want=%v", rootTok.Selection.TextSurface, rootTok.Native.Selection, customRootSelection)
	}

	if !subTok.HighContrast || subTok.Focus.Width < 3 {
		t.Fatalf("scoped did not activate HighContrast: hc=%t focusW=%g", subTok.HighContrast, subTok.Focus.Width)
	}
	if subTok.AccentSeed() != customSubAccent || subTok.Native.Accent != customSubAccent {
		t.Errorf("scoped HC overwrote host Accent: seed=%v native=%v want=%v", subTok.AccentSeed(), subTok.Native.Accent, customSubAccent)
	}
	if subTok.Focus.Ring != customSubFocus || subTok.Native.Focus != customSubFocus {
		t.Errorf("scoped HC overwrote host Focus: ring=%v native=%v want=%v", subTok.Focus.Ring, subTok.Native.Focus, customSubFocus)
	}
	if subTok.Selection.TextSurface != customSubSelection || subTok.Native.Selection != customSubSelection {
		t.Errorf("scoped HC overwrote host Selection: text=%v native=%v want=%v", subTok.Selection.TextSurface, subTok.Native.Selection, customSubSelection)
	}
	if *rootApp.Theme != origRootTheme || *subApp.Theme != origSubTheme {
		t.Fatal("system HC mutated source Appearance themes")
	}

	// Clearing system HC restores initial custom tokens exactly.
	h.SetPreferences(ui.Preferences{})
	h.Frame()
	if rootTok.HighContrast || !rootTok.EqualValues(initialRoot) {
		t.Fatalf("root tokens did not recover after HC=false (hc=%t)", rootTok.HighContrast)
	}
	if subTok.HighContrast || !subTok.EqualValues(initialSub) {
		t.Fatalf("scoped tokens did not recover after HC=false (hc=%t)", subTok.HighContrast)
	}

	// 2. Partial override: overriding only Theme.Focus preserves Focus while
	// still upgrading untouched Accent and Selection to High Contrast.
	hcOpts := rootOpts
	hcOpts.HighContrast = true
	wantFullHC := theme.ResolveOptions(hcOpts, false)

	partialApp := theme.NewAppearance(rootOpts)
	partialApp.Theme.Focus = customRootFocus
	var partialTok *theme.Tokens
	hPartial := testkit.New(t, func() {
		theme.AdoptAppearance(partialApp)
		ui.Box().Style(s.Size(20), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
			partialTok = tok
			return tok.Surface.Canvas
		})))
	}, testkit.WithSize(80, 60), testkit.WithoutTheme(), testkit.WithPreferences(ui.Preferences{HighContrast: true}))
	hPartial.Frame()
	if partialTok.Focus.Ring != customRootFocus || partialTok.Native.Focus != customRootFocus {
		t.Errorf("partial override lost custom Focus: ring=%v native=%v want=%v", partialTok.Focus.Ring, partialTok.Native.Focus, customRootFocus)
	}
	if partialTok.Native.Accent != wantFullHC.Native.Accent || partialTok.Native.Selection != wantFullHC.Native.Selection {
		t.Errorf("partial override skipped HC upgrade on untouched fields: accent=%v (want %v), selection=%v (want %v)",
			partialTok.Native.Accent, wantFullHC.Native.Accent, partialTok.Native.Selection, wantFullHC.Native.Selection)
	}
}

func TestReadoptWindowReader(t *testing.T) {
	source := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	var reader ui.Reader[*theme.Tokens]
	h := testkit.New(t, func() {
		theme.AdoptTokens(source)
		reader = theme.TokensOf()
		theme.AdoptTokens(reader)
	}, testkit.WithoutTheme())
	source.Set(theme.Resolve(theme.AppearanceLight, false))
	h.Frame()
	if reader.Peek() != source.Peek() {
		t.Fatal("readoption detached the original source")
	}
}

func TestWindowReaderAcrossOwnerLifetime(t *testing.T) {
	active := ui.NewSignal(true)
	source := ui.NewSignal(theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark, ReduceMotion: true}, false))
	var reader ui.Reader[*theme.Tokens]
	var observed *theme.Tokens
	h := testkit.New(t, func() {
		ui.Show(active, func() { theme.AdoptTokens(source) })
		reader = theme.TokensOf()
		ui.Text("mode").Style(s.TextColor(func() s.Color { observed = reader.Get(); return observed.Text.Primary }))
	}, testkit.WithoutTheme())
	active.Set(false)
	h.Frame()
	if observed != reader.Peek() || observed.ReduceMotion {
		t.Error("stale semantic binding after owner cleanup")
	}
	active.Set(true)
	h.Frame()
	if observed != source.Peek() || reader.Peek() != source.Peek() {
		t.Error("existing reader missed new adoption")
	}
}

func TestNativeHighContrastRoles(t *testing.T) {
	var reader ui.Reader[*theme.Tokens]
	h := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		reader = theme.TokensOf()
	}, testkit.WithoutTheme())
	h.SetPreferences(ui.Preferences{HighContrast: true})
	got, want := reader.Peek(), theme.Resolve(theme.AppearanceLight, true)
	if got.Focus.Width != want.Focus.Width || got.Border.Base != want.Border.Base || got.Text.Primary != want.Text.Primary || got.Native.Scrollbar != want.Native.Scrollbar {
		t.Fatalf("native high contrast mismatch: focus %v vs %v, border %v vs %v", got.Focus.Width, want.Focus.Width, got.Border.Base, want.Border.Base)
	}
}

func TestSemanticUpdateKeepsNativeScope(t *testing.T) {
	reduce, late := ui.NewSignal(false), ui.NewSignal(false)
	var first, next *ui.Theme
	var reader ui.Reader[*theme.Tokens]
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduce, func() {
			first = ui.Untrack(ui.Current().Theme)
			ui.Show(late, func() { next = ui.Untrack(ui.Current().Theme); reader = theme.TokensOf() })
		})
	})
	reduce.Set(true)
	h.Frame()
	late.Set(true)
	h.Frame()
	if first != next || reader == nil || !reader.Peek().ReduceMotion {
		t.Error("semantic change replaced the native boundary or lost the subscription")
	}
}

func TestCrossWindowAdoptionRejectsCycle(t *testing.T) {
	source := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	adoptBack := ui.NewSignal(false)
	var first, second ui.Reader[*theme.Tokens]
	a := testkit.New(t, func() {
		theme.AdoptTokens(source)
		first = theme.TokensOf()
		ui.Show(adoptBack, func() { theme.AdoptTokens(second) })
	}, testkit.WithoutTheme())
	b := testkit.New(t, func() {
		theme.AdoptTokens(first)
		second = theme.TokensOf()
		theme.WithTokens(first, func() {
			if theme.TokensOf() != second {
				t.Error("equivalent cross-window reader remounted")
			}
		})
	}, testkit.WithoutTheme())
	if second.Peek() != source.Peek() {
		t.Fatal("one-way adoption lost the source")
	}
	adoptBack.Set(true)
	a.Frame()
	source.Set(theme.Resolve(theme.AppearanceLight, false))
	a.Frame()
	b.Frame()
	for _, reader := range []ui.Reader[*theme.Tokens]{first, second} {
		if reader.Peek() != source.Peek() || reader.Get() != source.Peek() {
			t.Fatal("cyclic adoption replaced the original binding")
		}
	}
}

func TestThreeWindowAdoptionRejectsCycle(t *testing.T) {
	source := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	closeCycle := ui.NewSignal(false)
	var a, b, c ui.Reader[*theme.Tokens]
	attempted := false
	windowC := testkit.New(t, func() {
		theme.AdoptTokens(source)
		c = theme.TokensOf()
		ui.Show(closeCycle, func() {
			attempted = true
			before := ui.Untrack(ui.Current().Theme)
			theme.AdoptTokens(a)
			if ui.Untrack(ui.Current().Theme) != before {
				t.Fatal("closing A -> B -> C -> A replaced C's native binding")
			}
		})
	}, testkit.WithoutTheme())
	windowB := testkit.New(t, func() {
		theme.AdoptTokens(c)
		b = theme.TokensOf()
	}, testkit.WithoutTheme())
	windowA := testkit.New(t, func() {
		theme.AdoptTokens(b)
		a = theme.TokensOf()
	}, testkit.WithoutTheme())

	checkBindings := func() {
		t.Helper()
		for i, reader := range []ui.Reader[*theme.Tokens]{a, b, c} {
			if reader.Peek() != source.Peek() || reader.Get() != source.Peek() {
				t.Fatalf("window %c lost its binding to the original source", 'A'+i)
			}
		}
	}
	checkBindings()
	closeCycle.Set(true)
	windowC.Frame()
	if !attempted {
		t.Fatal("C did not attempt to adopt A")
	}
	checkBindings()
	source.Set(theme.Resolve(theme.AppearanceLight, false))
	windowC.Frame()
	windowB.Frame()
	windowA.Frame()
	checkBindings()
}

func TestCrossWindowCycleAfterRootCleanup(t *testing.T) {
	active, reinstall := ui.NewSignal(true), ui.NewSignal(false)
	var first, second ui.Reader[*theme.Tokens]
	a := testkit.New(t, func() {
		ui.Show(active, func() {
			theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)))
			first = theme.TokensOf()
		})
		ui.Show(reinstall, func() {
			theme.AdoptTokens(second)
			if theme.HasScope() {
				t.Error("rejected cycle left a window registration")
			}
		})
	}, testkit.WithoutTheme())
	testkit.New(t, func() {
		theme.AdoptTokens(first)
		second = theme.TokensOf()
	}, testkit.WithoutTheme())
	active.Set(false)
	a.Frame()
	reinstall.Set(true)
	a.Frame()
}

type forwardingReader struct {
	target          ui.Reader[*theme.Tokens]
	busy, reentered bool
}

func (r *forwardingReader) read(read func() *theme.Tokens) *theme.Tokens {
	if r.busy {
		r.reentered = true
		return theme.Resolve(theme.AppearanceLight, false)
	}
	r.busy = true
	defer func() { r.busy = false }()
	return read()
}

func (r *forwardingReader) Get() *theme.Tokens  { return r.read(r.target.Get) }
func (r *forwardingReader) Peek() *theme.Tokens { return r.read(r.target.Peek) }

func TestWrappedRootAdoption(t *testing.T) {
	source := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	var wrapped forwardingReader
	h := testkit.New(t, func() {
		theme.AdoptTokens(source)
		wrapped.target = theme.TokensOf()
		theme.AdoptTokens(&wrapped)
	}, testkit.WithoutTheme())
	source.Set(theme.Resolve(theme.AppearanceBlack, false))
	h.Frame()
	if wrapped.target.Peek() != source.Peek() || wrapped.reentered {
		t.Error("wrapped root replaced the existing binding or recursed")
	}
}

func TestLateRootCycle(t *testing.T) {
	wrapped := &forwardingReader{target: ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))}
	h := testkit.New(t, func() {
		theme.AdoptTokens(wrapped)
		wrapped.target = theme.TokensOf()
	}, testkit.WithoutTheme())
	h.Frame()
	if wrapped.target.Get() == nil || wrapped.target.Peek() == nil || wrapped.reentered {
		t.Error("late cycle reentered source")
	}
}

func TestNestedWindowReader(t *testing.T) {
	source := ui.NewSignal(theme.Resolve(theme.AppearanceLight, false))
	var observed *theme.Tokens
	h := testkit.New(t, func() {
		theme.AdoptTokens(source)
		root := theme.TokensOf()
		theme.WithTokens(ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)), func() {
			theme.WithTokens(root, func() {
				reader := theme.TokensOf()
				if ui.Untrack(ui.Current().Theme).Dark || reader.Peek() != source.Peek() {
					t.Error("local palette leaked into root")
				}
				ui.Text("root").Style(s.TextColor(func() s.Color { observed = reader.Get(); return observed.Text.Primary }))
			})
		})
	}, testkit.WithoutTheme())
	next := *source.Peek()
	next.ReduceMotion = true
	source.Set(&next)
	h.Frame()
	if observed != &next {
		t.Error("missed semantic update")
	}
}

func TestEqualWindowReplacementCleanup(t *testing.T) {
	active := ui.NewSignal(true)
	source := ui.NewSignal(theme.ResolveOptions(theme.AppearanceOptions{ReduceMotion: true}, false))
	var c *ui.Context
	var reader ui.Reader[*theme.Tokens]
	var observed *theme.Tokens
	h := testkit.New(t, func() {
		c = ui.Current()
		ui.Show(active, func() { theme.AdoptTokens(source) })
		reader = theme.TokensOf()
		ui.Text("root").Style(s.TextColor(func() s.Color { observed = reader.Get(); return observed.Text.Primary }))
	}, testkit.WithoutTheme())
	clone := *ui.Untrack(c.Theme)
	c.SetTheme(&clone)
	h.Frame()
	if observed != source.Peek() {
		t.Fatal("equal copy lost semantic override")
	}
	active.Set(false)
	h.Frame()
	if observed != reader.Peek() || observed.ReduceMotion || ui.Untrack(c.Theme) != &clone {
		t.Error("stale adoption or overwritten host")
	}
}

func TestSupersededReaderReleased(t *testing.T) {
	var old weak.Pointer[forwardingReader]
	h := testkit.New(t, func() {
		r := &forwardingReader{target: ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))}
		old = weak.Make(r)
		theme.AdoptTokens(r)
		theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceLight, false)))
	}, testkit.WithoutTheme())
	h.Frame()
	runtime.GC()
	runtime.GC()
	if old.Value() != nil {
		t.Error("superseded reader retained")
	}
}

func TestHiddenCrossWindowCycleReleasesScope(t *testing.T) {
	active, reinstall := ui.NewSignal(true), ui.NewSignal(false)
	var first, second ui.Reader[*theme.Tokens]
	var host *ui.Context
	a := testkit.New(t, func() {
		ui.Show(active, func() {
			theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)))
			first = theme.TokensOf()
		})
		ui.Show(reinstall, func() {
			theme.AdoptTokens(second)
			if theme.HasScope() {
				t.Error("rejected hidden cycle left a scope")
			}
		})
	}, testkit.WithoutTheme())
	testkit.New(t, func() {
		host = ui.Current()
		theme.AdoptTokens(first)
		second = theme.TokensOf()
	}, testkit.WithoutTheme())
	active.Set(false)
	a.Frame()
	before := theme.ActiveScopeCount()
	host.SetTheme(theme.Theme(!ui.Untrack(host.Theme).Dark))
	reinstall.Set(true)
	a.Frame()
	if n := theme.ActiveScopeCount(); n != before {
		t.Errorf("registered windows grew from %d to %d", before, n)
	}
}

func TestCachedMemoRootCycle(t *testing.T) {
	source := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	var root ui.Reader[*theme.Tokens]
	var derived *ui.Memo[*theme.Tokens]
	h := testkit.New(t, func() {
		theme.AdoptTokens(source)
		root = theme.TokensOf()
		derived = ui.NewMemo(func() *theme.Tokens {
			next := *root.Get()
			next.ReduceMotion = true
			return &next
		})
		_ = derived.Peek()
		ui.Text("preview").Style(s.TextColor(func() s.Color { return derived.Get().Text.Primary }))
		previous := ui.Untrack(ui.Current().Theme)
		theme.AdoptTokens(derived)
		if ui.Untrack(ui.Current().Theme) != previous {
			t.Error("rejected adoption changed the native pointer")
		}
	}, testkit.WithoutTheme())
	if root.Peek() != source.Peek() {
		t.Fatal("cached memo displaced its source")
	}
	source.Set(theme.Resolve(theme.AppearanceBlack, false))
	h.Frame()
	if root.Peek() != source.Peek() || derived.Peek().Mode != theme.AppearanceBlack || !derived.Peek().ReduceMotion {
		t.Error("lost root or memo subscription after rejected adoption")
	}
}

func TestClearEqualWindowReplacement(t *testing.T) {
	clear := ui.NewSignal(false)
	var reader ui.Reader[*theme.Tokens]
	var observed *theme.Tokens
	var c *ui.Context
	h := testkit.New(t, func() {
		c = ui.Current()
		light := theme.Theme(false)
		c.SetThemes(light, theme.Theme(true))
		tok := *theme.Resolve(theme.AppearanceLight, false)
		tok.Native = light
		tok.ReduceMotion = true
		theme.AdoptTokens(ui.NewSignal(&tok))
		reader = theme.TokensOf()
		ui.Text("root").Style(s.TextColor(func() s.Color { observed = reader.Get(); return observed.Text.Primary }))
		ui.Show(clear, func() { theme.AdoptTokens(nil) })
	}, testkit.WithoutTheme())
	c.SetTheme(nil)
	h.Frame()
	if !observed.ReduceMotion || !reader.Peek().ReduceMotion {
		t.Fatal("equal system theme lost semantic override")
	}
	clear.Set(true)
	h.Frame()
	if observed != reader.Peek() || observed.ReduceMotion {
		t.Error("clearing left a stale semantic subscription")
	}
}

func TestNilThemeStyle(t *testing.T) {
	testkit.New(t, func() { ui.Text("sample").Style(theme.Style(nil)) })
}

func TestNilThemeColor(t *testing.T) {
	if got := theme.Color(nil)(); got != (s.Color{}) {
		t.Fatalf("nil callback set color %v", got)
	}
	testkit.New(t, func() { ui.Text("sample").Style(s.TextColor(theme.Color(nil))) })
}

func TestAdoptedMemoRecipeUpdate(t *testing.T) {
	fill := ui.NewSignal(s.RGB(255, 0, 0))
	h := testkit.New(t, func() {
		theme.AdoptTokens(ui.NewMemo(func() *theme.Tokens {
			tok := *theme.Resolve(theme.AppearanceLight, false)
			tok.Recipes.SurfaceCanvas = s.Background(fill.Get())
			return &tok
		}))
		ui.Box().Style(s.Size(s.Fill), theme.Style(func(tok *theme.Tokens) s.Attr {
			return tok.Recipes.SurfaceCanvas
		}))
	}, testkit.WithoutTheme(), testkit.WithSize(80, 80))
	for _, color := range []s.Color{fill.Peek(), s.RGB(0, 0, 255)} {
		fill.Set(color)
		h.Frame()
		if got := h.Image().RGBAAt(40, 40); got != rgbaOf(color) {
			t.Fatalf("canvas = %v, want %v", got, color)
		}
	}
}

func TestAdoptOnClick(t *testing.T) {
	mode := ui.NewSignal(theme.AppearanceDark)
	var root ui.Reader[*theme.Tokens]
	h := testkit.New(t, func() {
		theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceLight, false)))
		root = theme.TokensOf()
		ui.Button("Switch").OnClick(func() { theme.Adopt(mode) })
	}, testkit.WithoutTheme())
	h.MustClick("Switch")
	h.Frame()
	if root.Peek().Surface.Canvas != theme.Resolve(theme.AppearanceDark, false).Surface.Canvas {
		t.Fatal("click did not switch the window theme")
	}
}

func TestAdoptedMemoPendingRefresh(t *testing.T) {
	var src *ui.AsyncSource[*theme.Tokens]
	var pending bool
	h := testkit.New(t, func() {
		input, source := ui.NewAsyncSource[*theme.Tokens]()
		src = source
		theme.AdoptTokens(ui.NewMemo(input.Get))
		ui.Column().Children(func() {
			root := theme.TokensOf()
			ui.Watch(func() bool { return ui.IsPending(func() { _ = root.Get() }) }, func(v, _ bool) { pending = v })
		})
	}, testkit.WithoutTheme())
	src.Resolve(theme.Resolve(theme.AppearanceLight, false))
	h.Frame()
	src.SetPending()
	h.Frame()
	if !pending {
		t.Fatal("child did not see the pending refresh")
	}
	src.Resolve(theme.Resolve(theme.AppearanceDark, false))
	h.Frame()
	if pending {
		t.Fatal("child still pending after refresh")
	}
}
