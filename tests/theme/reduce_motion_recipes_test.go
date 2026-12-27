package theme_test

import (
	"encoding/json"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAppearanceReduceMotionPrefsRoundTripAndAuthoritativeField(t *testing.T) {
	zero := theme.AppearancePrefs{}
	rawZero, err := json.Marshal(zero)
	if err != nil {
		t.Fatalf("marshal zero prefs: %v", err)
	}
	if string(rawZero) != "{}" {
		t.Fatalf("zero prefs marshaled to %s, want {}", rawZero)
	}

	opts := theme.AppearanceOptions{
		Mode:         theme.AppearanceDark,
		ReduceMotion: true,
	}
	prefs := theme.AppearancePrefsFrom(opts)
	if !prefs.ReduceMotion {
		t.Fatal("AppearancePrefsFrom dropped ReduceMotion")
	}
	raw, err := json.Marshal(prefs)
	if err != nil {
		t.Fatalf("marshal prefs: %v", err)
	}
	if !strings.Contains(string(raw), `"reduce_motion":true`) {
		t.Fatalf("expected reduce_motion in JSON, got %s", raw)
	}
	var decoded theme.AppearancePrefs
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal prefs: %v", err)
	}
	if !decoded.ReduceMotion || !decoded.ToOptions().ReduceMotion {
		t.Fatalf("round-trip lost ReduceMotion: prefs=%+v opts=%+v", decoded, decoded.ToOptions())
	}

	// NewAppearance seeds Appearance.ReduceMotion and keeps Appearance.ReduceMotion
	// authoritative without mutating Options or cached snapshots.
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	if app.ReduceMotion || app.TokensPtr().ReduceMotion {
		t.Fatal("default appearance unexpectedly enabled ReduceMotion")
	}
	before := app.TokensPtr()
	app.ReduceMotion = true
	after := app.TokensPtr()
	if app.Options.ReduceMotion {
		t.Fatal("resolving tokens mutated app.Options.ReduceMotion")
	}
	if before.ReduceMotion {
		t.Fatal("resolving updated appearance mutated previously cached *Tokens")
	}
	if !after.ReduceMotion {
		t.Fatal("Appearance.ReduceMotion did not propagate to TokensPtr()")
	}
	if before.EqualValues(*after) {
		t.Fatal("Tokens.EqualValues must distinguish ReduceMotion false vs true")
	}
	if before == after {
		t.Fatal("distinct ReduceMotion values must not alias the same cached *Tokens pointer")
	}
}

func TestTokensSyntaxSchemeClassification(t *testing.T) {
	cases := []struct {
		name   string
		opts   theme.AppearanceOptions
		scheme theme.SyntaxScheme
	}{
		{"light-default", theme.AppearanceOptions{Mode: theme.AppearanceLight, LightPreset: theme.PresetMoon}, theme.SyntaxDefault},
		{"light-paper-slate", theme.AppearanceOptions{Mode: theme.AppearanceLight, LightPreset: theme.PresetPaperSlate}, theme.SyntaxDefault},
		{"light-mist-slate", theme.AppearanceOptions{Mode: theme.AppearanceLight, LightPreset: theme.PresetMistSlate}, theme.SyntaxCoolLight},
		{"dark-default", theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetMoon}, theme.SyntaxDefault},
		{"dark-midnight-slate", theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetMidnightSlate}, theme.SyntaxCoolDark},
		{"black", theme.AppearanceOptions{Mode: theme.AppearanceBlack}, theme.SyntaxDefault},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(tc.opts)
			if got := app.TokensPtr().SyntaxScheme; got != tc.scheme {
				t.Fatalf("TokensPtr().SyntaxScheme = %v, want %v", got, tc.scheme)
			}
			if got := theme.TokensFor(app.Theme).SyntaxScheme; got != tc.scheme {
				t.Fatalf("TokensFor().SyntaxScheme = %v, want %v", got, tc.scheme)
			}
		})
	}
	a := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}, false)
	b := *a
	b.SyntaxScheme = theme.SyntaxCoolLight
	if a.EqualValues(b) {
		t.Fatal("Tokens.EqualValues must distinguish SyntaxScheme")
	}
}

func TestWithReducedMotionSiblingScopesAndDynamicToggle(t *testing.T) {
	localA := ui.NewSignal(false)
	localB := ui.NewSignal(true)
	var (
		rootTok   ui.Reader[*theme.Tokens]
		tokA      ui.Reader[*theme.Tokens]
		tokB      ui.Reader[*theme.Tokens]
		tokNil    ui.Reader[*theme.Tokens]
		tokNested ui.Reader[*theme.Tokens]
	)

	h := testkit.New(t, func() {
		rootTok = theme.TokensOf()
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			theme.WithReducedMotion(localA, func() {
				tokA = theme.TokensOf()
				ui.Text(func() string {
					if tokA.Get().ReduceMotion {
						return "A:reduced"
					}
					return "A:full"
				})
			})
			theme.WithReducedMotion(localB, func() {
				tokB = theme.TokensOf()
				ui.Text(func() string {
					if tokB.Get().ReduceMotion {
						return "B:reduced"
					}
					return "B:full"
				})
				// Nested scope with false must still inherit parent true without copying.
				theme.WithReducedMotion(localA, func() {
					tokNested = theme.TokensOf()
				})
			})
			theme.WithReducedMotion(nil, func() {
				tokNil = theme.TokensOf()
			})
		})
	}, testkit.WithSize(200, 120), testkit.WithMode(theme.AppearanceDark))

	if tokA.Peek().ReduceMotion || !tokB.Peek().ReduceMotion || !tokNested.Peek().ReduceMotion {
		t.Fatalf("initial sibling states wrong: A=%v B=%v nested=%v",
			tokA.Peek().ReduceMotion, tokB.Peek().ReduceMotion, tokNested.Peek().ReduceMotion)
	}
	if tokA.Peek() != rootTok.Peek() {
		t.Fatal("WithReducedMotion(false) should reuse parent *Tokens pointer without copying")
	}
	if tokNil.Peek() != rootTok.Peek() {
		t.Fatal("WithReducedMotion(nil) should inherit enclosing scope")
	}
	if tokNested.Peek() != tokB.Peek() {
		t.Fatal("nested WithReducedMotion under reduced parent should reuse parent *Tokens pointer")
	}
	if !h.HasText("A:full") || !h.HasText("B:reduced") {
		t.Fatal("initial sibling labels did not match")
	}

	// Dynamic toggle: false -> true -> false on sibling A while sibling B stays isolated.
	localA.Set(true)
	h.Frame()
	if !tokA.Peek().ReduceMotion || !h.HasText("A:reduced") || !h.HasText("B:reduced") {
		t.Fatal("toggle false -> true did not propagate on sibling A")
	}
	if tokA.Peek() == rootTok.Peek() {
		t.Fatal("toggled reduced scope must not mutate parent *Tokens")
	}

	localB.Set(false)
	h.Frame()
	if tokB.Peek().ReduceMotion || !h.HasText("B:full") {
		t.Fatal("toggle true -> false did not propagate on sibling B")
	}
	if !tokA.Peek().ReduceMotion || !h.HasText("A:reduced") {
		t.Fatal("sibling B toggle affected sibling A")
	}

	localA.Set(false)
	h.Frame()
	if tokA.Peek().ReduceMotion || !h.HasText("A:full") || tokA.Peek() != rootTok.Peek() {
		t.Fatal("toggle true -> false did not restore parent *Tokens on sibling A")
	}
	h.AssertClean()
}

func TestRecipesExpandedHelpersAndSelectableRow(t *testing.T) {
	wantRatios := [6]float32{2, 22.0 / 14.0, 18.0 / 14.0, 16.0 / 14.0, 1, 1}
	if theme.ReadingHeadingRatios != wantRatios {
		t.Fatalf("ReadingHeadingRatios = %v, want %v", theme.ReadingHeadingRatios, wantRatios)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc}, false)
			if mode == theme.AppearanceBlack || hc {
				if tok.SeparatorInk(false) != tok.Border.Base || tok.QuietBorder(false) != tok.Border.Base {
					t.Fatalf("%s/hc=%v: expected Border.Base under StrongBorders", mode, hc)
				}
			} else {
				if tok.SeparatorInk(false) != tok.Border.Hairline {
					t.Fatalf("%s: SeparatorInk(false) != Border.Hairline", mode)
				}
				if tok.QuietBorder(false) != tok.Border.Subtle {
					t.Fatalf("%s: QuietBorder(false) != Border.Subtle", mode)
				}
				if tok.SeparatorInk(true) != tok.Border.Base || tok.QuietBorder(true) != tok.Border.Base {
					t.Fatalf("%s: highContrast override did not promote to Border.Base", mode)
				}
			}

			sel := tok.Recipes.SelectableRow(true, false, false, false, false)
			if sel.Fill != tok.Selection.Surface || sel.Ink != tok.Selection.Text {
				t.Fatalf("%s/hc=%v: selected row mismatch: %+v", mode, hc, sel)
			}
			if hc && sel.Border != tok.Selection.Border {
				t.Fatalf("%s/hc=%v: HC selected row missing Selection.Border: %+v", mode, hc, sel)
			}
			if !hc && sel.Border != s.Transparent {
				t.Fatalf("%s/hc=%v: standard selected row painted unexpected border: %+v", mode, hc, sel)
			}
			hov := tok.Recipes.SelectableRow(false, true, false, false, false)
			if hov.Fill != tok.Surface.Hover {
				t.Fatalf("%s/hc=%v: hovered row fill = %v, want Surface.Hover %v", mode, hc, hov.Fill, tok.Surface.Hover)
			}
			if !hc && hov.Border != s.Transparent {
				t.Fatalf("%s/hc=%v: standard hovered row painted unexpected border: %+v", mode, hc, hov)
			}
			foc := tok.Recipes.SelectableRow(false, false, false, true, false)
			if foc.Border != tok.Focus.Ring {
				t.Fatalf("%s/hc=%v: focused row border mismatch: %+v", mode, hc, foc)
			}
			dis := tok.Recipes.SelectableRow(true, true, true, true, true)
			if dis.Ink != tok.Disabled.Text || dis.MutedInk != tok.Disabled.Text {
				t.Fatalf("%s/hc=%v: disabled row ink mismatch: %+v", mode, hc, dis)
			}
		}
	}

	// Render every new precompiled recipe across modes to confirm valid MyGo attrs.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Column().Style(s.Size(s.Fill), theme.Style(func(tk *theme.Tokens) s.Attr { return tk.Recipes.SurfaceCanvas })).Children(func() {
				for _, pick := range []func(*theme.Tokens) s.Attr{
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.PopupPanel },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.SurfaceBase },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.SurfaceSubtle },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.Caption },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.MicroCaption },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.PrimaryLabel },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.DangerCaption },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.MutedBody },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.MutedCaption },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.LabelTip },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.EditorInk },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.MutedAction },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.CompactBare },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.CompactFramed },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.CompactActive },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.ButtonNeutralIconOnly },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.ButtonPrimaryIconOnly },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.ButtonQuietIconOnly },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.ButtonDangerIconOnly },
					func(tk *theme.Tokens) s.Attr { return tk.Recipes.ButtonQuietSelected },
				} {
					p := pick
					ui.Text("x").Style(s.Dynamic(func() s.Attr { return p(tok.Get()) }))
				}
			})
		}, testkit.WithSize(160, 240), testkit.WithMode(mode))
		h.AssertClean()
	}

	// Recipes.ValidFor must reject copies whose recipe inputs were mutated.
	baseTok := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}, false)
	if !baseTok.Recipes.ValidFor(baseTok) {
		t.Fatal("freshly resolved Recipes should satisfy ValidFor")
	}
	for _, tc := range []struct {
		name   string
		mutate func(*theme.Tokens)
	}{
		{"Action.Primary", func(m *theme.Tokens) { m.Action.Primary = s.RGB(9, 8, 7) }},
		{"Focus.Ring", func(m *theme.Tokens) { m.Focus.Ring = s.RGB(9, 8, 7) }},
		{"Shadow.Card", func(m *theme.Tokens) { m.Shadow.Card.Blur += 3 }},
		{"Selection.Surface", func(m *theme.Tokens) { m.Selection.Surface = s.RGB(9, 8, 7) }},
		{"Disabled.Icon", func(m *theme.Tokens) { m.Disabled.Icon = s.RGB(9, 8, 7) }},
	} {
		copyTok := *baseTok
		tc.mutate(&copyTok)
		if copyTok.Recipes.ValidFor(&copyTok) {
			t.Fatalf("Recipes.ValidFor returned true after mutating %s", tc.name)
		}
	}

	if got := theme.SyntaxSchemeFor(theme.PresetMistSlate); got != theme.SyntaxCoolLight {
		t.Fatalf("SyntaxSchemeFor(MistSlate) = %v, want SyntaxCoolLight", got)
	}
	if got := theme.SyntaxSchemeFor(theme.PresetMidnightSlate); got != theme.SyntaxCoolDark {
		t.Fatalf("SyntaxSchemeFor(MidnightSlate) = %v, want SyntaxCoolDark", got)
	}
	if got := theme.SyntaxSchemeFor(theme.PresetMoon); got != theme.SyntaxDefault {
		t.Fatalf("SyntaxSchemeFor(Moon) = %v, want SyntaxDefault", got)
	}
}

func TestWithReducedMotionInsideRawThemedUpdatesFontAndSpacing(t *testing.T) {
	base := *theme.Theme(false)
	base.FontSize = 12
	base.Spacing = 4
	base.Radius = 4
	rawTheme := ui.NewSignal(&base)
	reduced := ui.NewSignal(true)

	var (
		tokReader ui.Reader[*theme.Tokens]
		textEl    ui.Element
		btnEl     ui.Element
	)
	h := testkit.New(t, func() {
		ui.Themed(rawTheme).Style(s.Size(s.Fill), s.Padding(8)).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				tokReader = theme.TokensOf()
				ui.Column().Style(s.Align(s.Start), s.Gap(4)).Children(func() {
					textEl = ui.Text("Metrics probe")
					btnEl = ui.Button("Spaced")
				})
			})
		})
	}, testkit.WithSize(320, 200), testkit.WithoutTheme())
	h.SettleFrames(2)

	initTextBounds := textEl.Bounds()
	initBtnBounds := btnEl.Bounds()
	if initTextBounds.H <= 0 || initBtnBounds.H <= 0 {
		t.Fatalf("invalid initial bounds: text=%+v btn=%+v", initTextBounds, initBtnBounds)
	}
	if !tokReader.Peek().ReduceMotion {
		t.Fatal("WithReducedMotion inside raw ui.Themed did not enable ReduceMotion")
	}

	// First mutate Spacing only (same FontSize) to verify spacing diffs trigger restyle+layout.
	spaced := base
	spaced.Spacing = 12
	rawTheme.Set(&spaced)
	h.SettleFrames(3)

	spacedBtnBounds := btnEl.Bounds()
	if spacedBtnBounds.W <= initBtnBounds.W+4 || spacedBtnBounds.H <= initBtnBounds.H+4 {
		t.Fatalf("spacing-only change in raw ui.Themed was swallowed: btn bounds before=%+v after=%+v", initBtnBounds, spacedBtnBounds)
	}

	// Now mutate FontSize and Radius as well.
	grown := spaced
	grown.FontSize = 24
	grown.Radius = 10
	rawTheme.Set(&grown)
	h.SettleFrames(3)

	nextTextBounds := textEl.Bounds()
	nextBtnBounds := btnEl.Bounds()
	if nextTextBounds.H <= initTextBounds.H+4 {
		t.Fatalf("font size change in raw ui.Themed was swallowed: text height before=%g after=%g", initTextBounds.H, nextTextBounds.H)
	}
	if nextBtnBounds.H <= spacedBtnBounds.H+4 || nextBtnBounds.W <= spacedBtnBounds.W+4 {
		t.Fatalf("font change in raw ui.Themed was swallowed: btn bounds before=%+v after=%+v", spacedBtnBounds, nextBtnBounds)
	}
	cur := tokReader.Peek()
	if !cur.ReduceMotion || cur.Native == nil || cur.Native.FontSize != 24 || cur.Native.Spacing != 12 {
		t.Fatalf("derived tokens did not reflect updated raw native metrics: %+v (native=%+v)", cur, cur.Native)
	}
	h.AssertClean()
}

func TestReducedMotionPublishesRawPaletteTogether(t *testing.T) {
	raw := ui.NewSignal(theme.Theme(false))
	var reader ui.Reader[*theme.Tokens]
	h := testkit.New(t, func() {
		ui.Themed(raw).Style(s.Size(s.Fill)).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				reader = theme.TokensOf()
				ui.Row().Style(s.Size(100, 40)).Children(func() {
					ui.Box().Style(s.Size(40), s.Background(s.Palette.Background))
					ui.Box().Style(s.Size(40), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Primary })))
				})
			})
		})
	}, testkit.WithSize(100, 50), testkit.WithoutTheme())
	h.SettleFrames(2)
	for _, dark := range []bool{true, false} {
		old := reader.Peek()
		raw.Set(theme.Theme(dark))
		for i, want := range []*theme.Tokens{old, theme.TokensPtrFor(raw.Peek())} {
			h.Frame()
			img := h.Image()
			bg, ink := img.RGBAAt(20, 20), img.RGBAAt(60, 20)
			if bg != rgbaOf(want.Surface.Canvas) || ink != rgbaOf(want.Text.Primary) || reader.Peek().Mode != want.Mode {
				t.Errorf("switch to dark=%t frame %d: background %v, text %v, mode %v, want %v palette", dark, i+1, bg, ink, reader.Peek().Mode, want.Mode)
			}
		}
	}
	h.AssertClean()
}
