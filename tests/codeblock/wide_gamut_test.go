package codeblock_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Native baseline reference helpers matching pre-extraction ui.Color.Mix semantics.
func refNativeReadable(c, background, ink ui.Color) ui.Color {
	for range 25 {
		if theme.ContrastRatio(c, background) >= theme.ContrastNormalText {
			return c
		}
		c = c.Mix(ink, .08)
	}
	if theme.ContrastRatio(ink, background) >= theme.ContrastNormalText {
		return ink
	}
	return theme.ContrastPole(background)
}

func refNativeFitInk(preferred, backdrop ui.Color, minContrast float64, fallback ui.Color) ui.Color {
	passes := func(c ui.Color) bool { return theme.ContrastRatio(c, backdrop) >= minContrast }
	if passes(preferred) {
		return preferred
	}
	pole := theme.ContrastPole(backdrop)
	if !passes(pole) {
		return pole
	}
	preferred = theme.WithAlpha8(preferred, 255)
	if passes(preferred) {
		return preferred
	}
	end := pole
	lum := theme.RelativeLuminance(backdrop)
	if fallback.A == 255 && passes(fallback) &&
		(theme.RelativeLuminance(pole) > lum) == (theme.RelativeLuminance(fallback) > lum) {
		end = fallback
	}
	lo, hi := float32(0), float32(1)
	best := end
	for range 12 {
		mid := (lo + hi) * .5
		if cand := preferred.Mix(end, mid); passes(cand) {
			best, hi = cand, mid
		} else {
			lo = mid
		}
	}
	return best
}

func TestCodeBlockWideGamutPassThrough(t *testing.T) {
	wideGreen := ui.Oklch(0.85, 0.3, 145)
	if wideGreen == wideGreen.SRGB() {
		t.Fatalf("expected wide-gamut color from ui.Oklch(0.85, 0.3, 145), got sRGB %v", wideGreen)
	}

	// (a) CodeTheme wide-gamut pass-through on dark background where wideGreen
	// already exceeds the 4.95:1 syntax headroom: Text, Cursor, LineNumber must
	// retain exact full ui.Color identity (including wide gamut).
	parent := theme.Theme(true)
	parent.Text = wideGreen
	parent.Accent = wideGreen
	parent.TextMuted = wideGreen

	code := codeblock.CodeTheme(parent)
	if code.Text != wideGreen {
		t.Errorf("CodeTheme.Text = %+v, want exact wide %+v", code.Text, wideGreen)
	}
	if code.Cursor != wideGreen {
		t.Errorf("CodeTheme.Cursor = %+v, want exact wide %+v", code.Cursor, wideGreen)
	}
	if code.LineNumber != wideGreen {
		t.Errorf("CodeTheme.LineNumber = %+v, want exact wide %+v", code.LineNumber, wideGreen)
	}
	if code.Text == code.Text.SRGB() || code.Cursor == code.Cursor.SRGB() || code.LineNumber == code.LineNumber.SRGB() {
		t.Fatal("CodeTheme stripped wide-gamut identity on passing colors")
	}

	// Custom theme wide token pass-through inside CodeBlock remains untouched.
	custom := codeblock.CodeTheme(theme.Theme(true))
	custom.Tokens[editor.TokenKeyword].Color = wideGreen
	custom.Tokens[editor.TokenString].Color = wideGreen
	var s codeblock.State
	ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		codeblock.CodeBlock(c, &s, "func demo() { _ = \"ok\" }\n", codeblock.Options{
			Language: "go",
			Height:   120,
			Theme:    custom,
		})
	}, 360, 160)
	if got := s.Editor().Theme.Tokens[editor.TokenKeyword].Color; got != wideGreen {
		t.Fatalf("custom TokenKeyword lost wide-gamut identity: got %+v, want %+v", got, wideGreen)
	}
	if got := s.Editor().Theme.Tokens[editor.TokenString].Color; got != wideGreen {
		t.Fatalf("custom TokenString lost wide-gamut identity: got %+v, want %+v", got, wideGreen)
	}
}

func TestCodeBlockWideGamutAdjustmentMatchesNativeMix(t *testing.T) {
	// (b) Wide-gamut inputs needing readableInk/fitInk adjustment compared
	// value-for-value against native Mix, covering both:
	//   1) result staying wide after small mix toward pole/fallback
	//   2) result collapsing into sRGB after larger mix toward sRGB pole/fallback.
	wideGreen := ui.Oklch(0.85, 0.3, 145)
	if wideGreen == wideGreen.SRGB() {
		t.Fatal("expected wideGreen to be wide-gamut")
	}

	// Pick wide-gamut colors exercising both outcomes after native Mix:
	//   - wideFitStay:      needs gentle fitInk lift on dark surface -> stays wide.
	//   - wideReadableStay: needs gentle readableInk lift on dark HC pressed surface -> stays wide.
	//   - wideCollapse:     needs stronger lift toward light sRGB text -> collapses into sRGB.
	wideFitStay := ui.Oklch(0.55, 0.3, 145)
	wideReadableStay := ui.Oklch(0.64, 0.3, 145)
	wideCollapse := ui.Oklch(0.42, 0.25, 145)
	for name, c := range map[string]ui.Color{"wideFitStay": wideFitStay, "wideReadableStay": wideReadableStay, "wideCollapse": wideCollapse} {
		if c == c.SRGB() {
			t.Fatalf("expected %s to be wide-gamut, got %+v", name, c)
		}
	}

	t.Run("fitInk-stays-wide", func(t *testing.T) {
		parent := theme.Theme(true)
		parent.Accent = wideFitStay // Cursor on dark surface needs a slight lift and stays wide.
		code := codeblock.CodeTheme(parent)
		face := codeblock.ApplyFace(parent, codeblock.CodeStyleMila, true)
		def := editor.DefaultTheme(face)
		def.Background = face.Background
		activeBg := theme.Composite(def.ActiveLine, def.Background)
		wantCursor := refNativeFitInk(def.Cursor, activeBg, theme.ContrastNormalText, face.Text)
		if wantCursor == def.Cursor {
			t.Fatalf("expected fitInk to adjust wideFitStay, but it passed unchanged")
		}
		if wantCursor == wantCursor.SRGB() {
			t.Fatalf("test fixture did not stay wide after native FitInk: %+v", wantCursor)
		}
		if code.Cursor != wantCursor {
			t.Fatalf("CodeTheme.Cursor = %+v, want native wide FitInk %+v", code.Cursor, wantCursor)
		}
	})

	t.Run("fitInk-collapses-to-srgb", func(t *testing.T) {
		parent := theme.Theme(true)
		parent.Accent = wideCollapse // Dark wide green on dark surface lifts strongly toward sRGB text -> collapses to sRGB.
		code := codeblock.CodeTheme(parent)
		face := codeblock.ApplyFace(parent, codeblock.CodeStyleMila, true)
		def := editor.DefaultTheme(face)
		def.Background = face.Background
		activeBg := theme.Composite(def.ActiveLine, def.Background)
		wantCursor := refNativeFitInk(def.Cursor, activeBg, theme.ContrastNormalText, face.Text)
		if wantCursor == def.Cursor {
			t.Fatalf("expected fitInk to adjust wideCollapse, but it passed unchanged")
		}
		if wantCursor != wantCursor.SRGB() {
			t.Fatalf("test fixture did not collapse to sRGB after native FitInk: %+v", wantCursor)
		}
		if code.Cursor != wantCursor {
			t.Fatalf("CodeTheme.Cursor = %+v, want native FitInk %+v", code.Cursor, wantCursor)
		}
	})

	t.Run("readableInk-stays-wide-and-collapses", func(t *testing.T) {
		// Stays wide on dark high-contrast pressed surface (small lift toward face.Text).
		hcDark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true}).Theme
		hcDark.Danger = wideReadableStay
		hcDark.Warning = wideGreen   // already passes -> exact wide pass-through
		hcDark.Success = wideFitStay // larger lift toward sRGB text -> collapses to sRGB
		faceDark := codeblock.ApplyFace(hcDark, codeblock.CodeStyleMila, true)
		wantDanger := refNativeReadable(wideReadableStay, faceDark.SurfacePressed, faceDark.Text)
		if wantDanger == wideReadableStay {
			t.Fatalf("expected readableInk to adjust wideReadableStay on dark HC pressed surface")
		}
		if wantDanger == wantDanger.SRGB() {
			t.Fatalf("expected dark HC adjusted Danger to stay wide, got %+v", wantDanger)
		}
		if faceDark.Danger != wantDanger {
			t.Fatalf("ApplyFace dark HC Danger = %+v, want native %+v", faceDark.Danger, wantDanger)
		}
		if faceDark.Warning != wideGreen {
			t.Fatalf("ApplyFace dark HC Warning = %+v, want exact wide pass-through %+v", faceDark.Warning, wideGreen)
		}

		wantSuccess := refNativeReadable(wideFitStay, faceDark.SurfacePressed, faceDark.Text)
		if wantSuccess == wideFitStay {
			t.Fatalf("expected readableInk to adjust wideFitStay on dark HC pressed surface")
		}
		if wantSuccess != wantSuccess.SRGB() {
			t.Fatalf("expected dark HC adjusted Success to collapse to sRGB, got %+v", wantSuccess)
		}
		if faceDark.Success != wantSuccess {
			t.Fatalf("ApplyFace dark HC Success = %+v, want native %+v", faceDark.Success, wantSuccess)
		}
	})
}

func TestCodeBlockWideGamutApplyFaceHighContrastAndCustomOverPolarity(t *testing.T) {
	wideGreen := ui.Oklch(0.85, 0.3, 145)
	wideCyan := ui.Oklch(0.82, 0.25, 195)
	if wideGreen == wideGreen.SRGB() || wideCyan == wideCyan.SRGB() {
		t.Fatal("expected wide-gamut colors")
	}

	// (c.1) ApplyFace high-contrast keeps passing wide Text, Danger, Warning, Success, Focus.
	hcDark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true}).Theme
	hcDark.Text = wideGreen
	hcDark.Danger = wideGreen
	hcDark.Warning = wideCyan
	hcDark.Success = wideGreen
	hcDark.Focus = wideCyan

	face := codeblock.ApplyFace(hcDark, codeblock.CodeStyleMila, true)
	if face.Text != wideGreen || face.Danger != wideGreen || face.Warning != wideCyan || face.Success != wideGreen || face.Focus != wideCyan {
		t.Fatalf("ApplyFace HC dropped wide identity: text=%+v danger=%+v warning=%+v success=%+v focus=%+v",
			face.Text, face.Danger, face.Warning, face.Success, face.Focus)
	}

	// Named style ApplyFace must not strip wide identity from untouched status fields
	// when HighContrast is false.
	namedParent := theme.Theme(true)
	namedParent.Danger = wideGreen
	namedFace := codeblock.ApplyFace(namedParent, codeblock.CodeStyleGitHub, true)
	if namedFace.Danger != wideGreen {
		t.Fatalf("named ApplyFace stripped untouched Danger wide identity: got %+v, want %+v", namedFace.Danger, wideGreen)
	}

	// (c.2) Custom Background dark polarity uses native Color.Over (including
	// extended-sRGB mixWide when customBg or parent.Background is wide).
	for _, tc := range []struct {
		name     string
		parentBg ui.Color
		customBg ui.Color
	}{
		{"wide-translucent-over-dark", ui.RGB(10, 10, 10), wideGreen.Alpha(0.5)},
		{"wide-translucent-over-light", ui.RGB(245, 245, 245), ui.Oklch(0.35, 0.3, 265).Alpha(0.8)},
		{"srgb-translucent-over-wide-dark", ui.Oklch(0.25, 0.25, 265), ui.RGBA(255, 255, 255, 0.3)},
		{"srgb-translucent-over-wide-bright", wideGreen, ui.RGBA(0, 0, 0, 0.45)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := theme.Theme(false)
			parent.Background = tc.parentBg
			custom := &editor.Theme{Background: tc.customBg}
			wantDark := theme.RelativeLuminance(tc.customBg.Over(tc.parentBg)) < .179
			var app codeblock.AppearanceState
			resolvedFace, resolvedSyntax := resolveFace(&app, parent, codeblock.CodeStyleMila, codeblock.CodeColorAuto, custom)
			if resolvedFace.Dark != wantDark {
				t.Errorf("resolved Dark = %t, want native Over polarity %t", resolvedFace.Dark, wantDark)
			}
			if resolvedFace.Background != tc.customBg || resolvedSyntax != custom {
				t.Errorf("custom Background lost identity: got %+v, want %+v", resolvedFace.Background, tc.customBg)
			}
		})
	}
}

func TestCodeBlockWideOnlyHighlightAndGutterCacheInvalidation(t *testing.T) {
	// (d) Mutating a custom palette color strictly in its wide gamut (identical
	// 8-bit sRGB channels, different wide field) must invalidate highlight/gutter
	// caches and propagate exact native ui.Color values.
	// Use an OLED pure-black background so flat-resting surface traits route
	// custom.Selection directly to the static highlight wash, paired with a dark
	// Display-P3 crimson highlight where white/wide-green inks pass 4.5:1 at A=255.
	wideHighlight := ui.Oklch(0.36, 0.22, 29)
	wideBg := ui.Oklch(0.30, 0.19, 29)
	wideInk := ui.Oklch(0.85, 0.3, 145)
	if wideHighlight == wideHighlight.SRGB() || wideBg == wideBg.SRGB() || wideInk == wideInk.SRGB() {
		t.Fatalf("expected wide test colors: hl=%+v bg=%+v ink=%+v", wideHighlight, wideBg, wideInk)
	}

	oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	custom := &editor.Theme{
		Background:       ui.RGB(0, 0, 0),
		Text:             ui.RGB(255, 255, 255),
		LineNumber:       wideInk.SRGB(),
		ActiveLineNumber: ui.RGB(255, 255, 255),
		ActiveLine:       ui.RGBA(0, 0, 0, 0.05),
		Cursor:           wideInk.SRGB(),
		Selection:        wideHighlight.SRGB(),
	}
	for k := range custom.Tokens {
		custom.Tokens[k].Color = ui.RGB(255, 255, 255)
	}
	s := codeblock.State{LineNumbers: true}
	opts := codeblock.Options{
		HideHeader: true,
		Height:     140,
		Theme:      custom,
		Highlights: []codeblock.CodeLineRange{{First: 1, Last: 2}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(oled)
		codeblock.CodeBlock(c, &s, "line 1\nline 2\nline 3\n", opts)
	}, 400, 160)

	if len(s.Editor().LineBackgrounds) != 1 {
		t.Fatalf("expected 1 static highlight background, got %+v", s.Editor().LineBackgrounds)
	}
	initialBg := s.Editor().LineBackgrounds[0].Color
	if initialBg != wideHighlight.SRGB() {
		t.Fatalf("initial sRGB static wash = %+v, want %+v", initialBg, wideHighlight.SRGB())
	}

	// Wide-only mutation on Selection and LineNumber: identical R/G/B/A, non-zero wide field.
	custom.LineNumber = wideInk
	custom.Selection = wideHighlight
	s.ScrollTo(2) // Overlapping highlighted line exercises wide locate-pulse base caching.
	tt.Frame()

	if s.ResolvedTheme().TextMuted != wideInk {
		t.Fatalf("wide-only LineNumber update did not invalidate appearance cache: got %+v, want %+v", s.ResolvedTheme().TextMuted, wideInk)
	}
	if len(s.Editor().LineBackgrounds) < 1 || s.Editor().LineBackgrounds[0].Color != wideHighlight {
		t.Fatalf("wide-only Selection wash did not invalidate highlight cache: got %+v, want exact wide %+v", s.Editor().LineBackgrounds, wideHighlight)
	}
	if s.Editor().LineBackgrounds[0].Color == wideHighlight.SRGB() {
		t.Fatal("static highlight wash lost wide-gamut identity")
	}

	// Wide-only revert back to sRGB must invalidate again and return exact sRGB.
	custom.LineNumber = wideInk.SRGB()
	custom.Selection = wideHighlight.SRGB()
	tt.Frame()

	if s.Editor().LineBackgrounds[0].Color != wideHighlight.SRGB() {
		t.Fatalf("wide-to-sRGB revert did not invalidate highlight cache: got %+v, want %+v", s.Editor().LineBackgrounds[0].Color, wideHighlight.SRGB())
	}

	// Wide-only Background update on custom theme propagates exact wide color into chrome & gutter.
	custom.Background = wideBg.SRGB()
	tt.Frame()
	if s.ResolvedTheme().Background != wideBg.SRGB() {
		t.Fatalf("initial sRGB custom Background = %+v, want %+v", s.ResolvedTheme().Background, wideBg.SRGB())
	}
	custom.Background = wideBg
	tt.Frame()
	if s.ResolvedTheme().Background != wideBg {
		t.Fatalf("wide-only Background update did not invalidate appearance cache: got %+v, want %+v", s.ResolvedTheme().Background, wideBg)
	}
}
