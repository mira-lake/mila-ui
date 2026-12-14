package codeblock_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Native baseline reference helpers matching s.Color.Mix semantics.
func refNativeReadable(c, background, ink s.Color) s.Color {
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

func refNativeFitInk(preferred, backdrop s.Color, minContrast float64, fallback s.Color) s.Color {
	passes := func(c s.Color) bool { return theme.ContrastRatio(c, backdrop) >= minContrast }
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
	wideGreen := s.Oklch(0.85, 0.3, 145)
	if wideGreen == wideGreen.SRGB() {
		t.Fatalf("expected wide-gamut color from s.Oklch(0.85, 0.3, 145), got sRGB %v", wideGreen)
	}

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

	custom := codeblock.CodeTheme(theme.Theme(true))
	custom.Tokens[editor.TokenKeyword].Color = wideGreen
	custom.Tokens[editor.TokenString].Color = wideGreen
	var st codeblock.State
	testkit.New(t, func() {
		codeblock.CodeBlock(&st, "func demo() { _ = \"ok\" }\n", codeblock.Options{
			Language: prop.Str("go"),
			Height:   120,
			Theme:    custom,
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceDark))
	if got := st.Editor().Theme.Tokens[editor.TokenKeyword].Color; got != wideGreen {
		t.Fatalf("custom TokenKeyword lost wide-gamut identity: got %+v, want %+v", got, wideGreen)
	}
	if got := st.Editor().Theme.Tokens[editor.TokenString].Color; got != wideGreen {
		t.Fatalf("custom TokenString lost wide-gamut identity: got %+v, want %+v", got, wideGreen)
	}
}

func TestCodeBlockWideGamutAdjustmentMatchesNativeMix(t *testing.T) {
	wideGreen := s.Oklch(0.85, 0.3, 145)
	if wideGreen == wideGreen.SRGB() {
		t.Fatal("expected wideGreen to be wide-gamut")
	}

	wideFitStay := s.Oklch(0.55, 0.3, 145)
	wideReadableStay := s.Oklch(0.64, 0.3, 145)
	wideCollapse := s.Oklch(0.42, 0.25, 145)
	for name, c := range map[string]s.Color{"wideFitStay": wideFitStay, "wideReadableStay": wideReadableStay, "wideCollapse": wideCollapse} {
		if c == c.SRGB() {
			t.Fatalf("expected %s to be wide-gamut, got %+v", name, c)
		}
	}

	t.Run("fitInk-stays-wide", func(t *testing.T) {
		parent := theme.Theme(true)
		parent.Accent = wideFitStay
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
		parent.Accent = wideCollapse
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
		hcDark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true}).Theme
		hcDark.Danger = wideReadableStay
		hcDark.Warning = wideGreen
		hcDark.Success = wideFitStay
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
	wideGreen := s.Oklch(0.85, 0.3, 145)
	wideCyan := s.Oklch(0.82, 0.25, 195)
	if wideGreen == wideGreen.SRGB() || wideCyan == wideCyan.SRGB() {
		t.Fatal("expected wide-gamut colors")
	}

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

	namedParent := theme.Theme(true)
	namedParent.Danger = wideGreen
	namedFace := codeblock.ApplyFace(namedParent, codeblock.CodeStyleGitHub, true)
	if namedFace.Danger != wideGreen {
		t.Fatalf("named ApplyFace stripped untouched Danger wide identity: got %+v, want %+v", namedFace.Danger, wideGreen)
	}

	for _, tc := range []struct {
		name     string
		parentBg s.Color
		customBg s.Color
	}{
		{"wide-translucent-over-dark", s.RGB(10, 10, 10), wideGreen.Alpha(0.5)},
		{"wide-translucent-over-light", s.RGB(245, 245, 245), s.Oklch(0.35, 0.3, 265).Alpha(0.8)},
		{"srgb-translucent-over-wide-dark", s.Oklch(0.25, 0.25, 265), s.RGBA(255, 255, 255, 0.3)},
		{"srgb-translucent-over-wide-bright", wideGreen, s.RGBA(0, 0, 0, 0.45)},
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
	wideHighlight := s.Oklch(0.36, 0.22, 29)
	wideBg := s.Oklch(0.30, 0.19, 29)
	wideInk := s.Oklch(0.85, 0.3, 145)
	if wideHighlight == wideHighlight.SRGB() || wideBg == wideBg.SRGB() || wideInk == wideInk.SRGB() {
		t.Fatalf("expected wide test colors: hl=%+v bg=%+v ink=%+v", wideHighlight, wideBg, wideInk)
	}

	custom := &editor.Theme{
		Background:       s.RGB(0, 0, 0),
		Text:             s.RGB(255, 255, 255),
		LineNumber:       wideInk.SRGB(),
		ActiveLineNumber: s.RGB(255, 255, 255),
		ActiveLine:       s.RGBA(0, 0, 0, 0.05),
		Cursor:           wideInk.SRGB(),
		Selection:        wideHighlight.SRGB(),
	}
	for k := range custom.Tokens {
		custom.Tokens[k].Color = s.RGB(255, 255, 255)
	}
	customRev := ui.NewSignal(0)
	var st codeblock.State
	st.SetLineNumbers(true)
	tt := testkit.New(t, func() {
		ui.DynamicOn(customRev.Get, func(_ int) {
			codeblock.CodeBlock(&st, "line 1\nline 2\nline 3\n", codeblock.Options{
				HideHeader: true,
				Height:     140,
				Theme:      custom,
				Highlights: []codeblock.CodeLineRange{{First: 1, Last: 2}},
			})
		})
	}, testkit.WithSize(400, 160), testkit.WithMode(theme.AppearanceBlack))

	if len(st.Editor().LineBackgrounds) != 1 {
		t.Fatalf("expected 1 static highlight background, got %+v", st.Editor().LineBackgrounds)
	}
	initialBg := st.Editor().LineBackgrounds[0].Color
	if initialBg != wideHighlight.SRGB() {
		t.Fatalf("initial sRGB static wash = %+v, want %+v", initialBg, wideHighlight.SRGB())
	}

	custom.LineNumber = wideInk
	custom.Selection = wideHighlight
	customRev.Set(1)
	st.ScrollTo(2)
	tt.Frame()

	if st.ResolvedTheme().TextMuted != wideInk {
		t.Fatalf("wide-only LineNumber update did not invalidate appearance cache: got %+v, want %+v", st.ResolvedTheme().TextMuted, wideInk)
	}
	if len(st.Editor().LineBackgrounds) < 1 || st.Editor().LineBackgrounds[0].Color != wideHighlight {
		t.Fatalf("wide-only Selection wash did not invalidate highlight cache: got %+v, want exact wide %+v", st.Editor().LineBackgrounds, wideHighlight)
	}
	if st.Editor().LineBackgrounds[0].Color == wideHighlight.SRGB() {
		t.Fatal("static highlight wash lost wide-gamut identity")
	}

	custom.LineNumber = wideInk.SRGB()
	custom.Selection = wideHighlight.SRGB()
	customRev.Set(2)
	tt.Frame()

	if st.Editor().LineBackgrounds[0].Color != wideHighlight.SRGB() {
		t.Fatalf("wide-to-sRGB revert did not invalidate highlight cache: got %+v, want %+v", st.Editor().LineBackgrounds[0].Color, wideHighlight.SRGB())
	}

	custom.Background = wideBg.SRGB()
	customRev.Set(3)
	tt.Frame()
	if st.ResolvedTheme().Background != wideBg.SRGB() {
		t.Fatalf("initial sRGB custom Background = %+v, want %+v", st.ResolvedTheme().Background, wideBg.SRGB())
	}
	custom.Background = wideBg
	customRev.Set(4)
	tt.Frame()
	if st.ResolvedTheme().Background != wideBg {
		t.Fatalf("wide-only Background update did not invalidate appearance cache: got %+v, want %+v", st.ResolvedTheme().Background, wideBg)
	}
}
