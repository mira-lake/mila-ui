package codeblockcore

import (
	"image/color"
	"math"
	"testing"
)

func TestBuiltInStylesAndResolution(t *testing.T) {
	want := [6]Style{"mila", "classic", "catppuccin", "github", "tokyo-night", "dracula"}
	if got := BuiltInStyles(); got != want {
		t.Fatalf("BuiltInStyles() = %v, want %v", got, want)
	}
	for _, s := range want {
		if got := ResolveStyle(s); got != s {
			t.Errorf("ResolveStyle(%q) = %q, want %q", s, got, s)
		}
	}
	for _, s := range []Style{"", "unknown", "CLASSIC"} {
		if got := ResolveStyle(s); got != "mila" {
			t.Errorf("ResolveStyle(%q) = %q, want mila", s, got)
		}
	}
	for _, tc := range []struct {
		style  Style
		scheme SyntaxScheme
		want   Style
	}{
		{"", SyntaxCoolLight, "github"},
		{"", SyntaxCoolDark, "tokyo-night"},
		{"", syntaxDefault, "mila"},
		{"", SyntaxScheme(99), "mila"},
		{"dracula", SyntaxCoolLight, "dracula"},
		{"unknown", SyntaxCoolLight, "mila"},
	} {
		if got := ResolveStyleForScheme(tc.style, tc.scheme); got != tc.want {
			t.Errorf("ResolveStyleForScheme(%q, %d) = %q, want %q", tc.style, tc.scheme, got, tc.want)
		}
	}
}

func TestResolveDark(t *testing.T) {
	lightBg := rgb(0xf8, 0xf7, 0xf4)
	darkBg := rgb(0x16, 0x17, 0x1a)
	for _, tc := range []struct {
		name       string
		parentDark bool
		mode       ColorMode
		customBg   color.RGBA
		parentBg   color.RGBA
		want       bool
	}{
		{"auto-light", false, "", color.RGBA{}, lightBg, false},
		{"auto-dark", true, "", color.RGBA{}, darkBg, true},
		{"explicit-dark-on-light", false, "dark", color.RGBA{}, lightBg, true},
		{"explicit-light-on-dark", true, "light", color.RGBA{}, darkBg, false},
		{"unknown-mode-follows-parent", true, "sepia", color.RGBA{}, darkBg, true},
		{"translucent-black-low-alpha-on-light", false, "", color.RGBA{0, 0, 0, 0x7f}, lightBg, false},
		{"translucent-black-high-alpha-on-light", false, "", color.RGBA{0, 0, 0, 0xcc}, lightBg, true},
		{"opaque-black-on-light", false, "light", color.RGBA{0, 0, 0, 0xff}, lightBg, true},
		{"translucent-white-low-alpha-on-dark", true, "", color.RGBA{0xff, 0xff, 0xff, 0x40}, darkBg, true},
		{"translucent-white-mid-alpha-on-dark", true, "", color.RGBA{0xff, 0xff, 0xff, 0x7f}, darkBg, false},
		{"opaque-white-overrides-dark-mode", true, "dark", color.RGBA{0xff, 0xff, 0xff, 0xff}, darkBg, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveDark(tc.parentDark, tc.mode, tc.customBg, tc.parentBg); got != tc.want {
				t.Errorf("ResolveDark() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestNamedPalettesExactRGBAAndContrast(t *testing.T) {
	// Verify golden background anchors for every named IDE style.
	goldenBg := []struct {
		style Style
		light color.RGBA
		dark  color.RGBA
	}{
		{"classic", rgb(0xff, 0xff, 0xff), rgb(0x1e, 0x1e, 0x1e)},
		{"catppuccin", rgb(0xef, 0xf1, 0xf5), rgb(0x1e, 0x1e, 0x2e)},
		{"github", rgb(0xff, 0xff, 0xff), rgb(0x0d, 0x11, 0x17)},
		{"tokyo-night", rgb(0xe1, 0xe2, 0xe7), rgb(0x1a, 0x1b, 0x26)},
		{"dracula", rgb(0xff, 0xfb, 0xeb), rgb(0x28, 0x2a, 0x36)},
	}
	for _, tc := range goldenBg {
		for _, dark := range []bool{false, true} {
			var face Face
			face.Danger = rgb(0xcc, 0x44, 0x44)
			face.Warning = rgb(0xbb, 0x88, 0x22)
			face.Success = rgb(0x33, 0x99, 0x44)
			if !ApplyNamedFace(&face, tc.style, dark) {
				t.Fatalf("ApplyNamedFace(%q, dark=%t) returned false", tc.style, dark)
			}
			wantBg := tc.light
			if dark {
				wantBg = tc.dark
			}
			if face.Background != wantBg {
				t.Errorf("%s dark=%t background = %v, want %v", tc.style, dark, face.Background, wantBg)
			}
			for _, surface := range []color.RGBA{face.Background, face.Surface, face.SurfaceHover, face.SurfacePressed} {
				if r := contrastRatio(face.Text, surface); r < contrastNormalText {
					t.Errorf("%s dark=%t text contrast %.4f < 4.5 on %v", tc.style, dark, r, surface)
				}
				if r := contrastRatio(face.TextMuted, surface); r < contrastNormalText {
					t.Errorf("%s dark=%t muted contrast %.4f < 4.5 on %v", tc.style, dark, r, surface)
				}
				if r := contrastRatio(face.Accent, surface); r < contrastNormalText {
					t.Errorf("%s dark=%t accent contrast %.4f < 4.5 on %v", tc.style, dark, r, surface)
				}
			}
			if r := contrastRatio(face.AccentText, face.Accent); r < contrastNormalText {
				t.Errorf("%s dark=%t accentText contrast %.4f < 4.5", tc.style, dark, r)
			}
			ApplyHighContrastFace(&face)
			for _, role := range []color.RGBA{face.Danger, face.Warning, face.Success, face.Focus} {
				if r := contrastRatio(role, face.SurfacePressed); r < contrastNormalText {
					t.Errorf("%s dark=%t high-contrast role contrast %.4f < 4.5", tc.style, dark, r)
				}
			}
			if r := contrastRatio(face.Border, face.SurfacePressed); r < contrastNonText {
				t.Errorf("%s dark=%t high-contrast border contrast %.4f < 3.0", tc.style, dark, r)
			}
			if face.Scrollbar != face.TextMuted {
				t.Errorf("%s dark=%t high-contrast scrollbar = %v, want %v", tc.style, dark, face.Scrollbar, face.TextMuted)
			}
		}
	}

	// Mila and unknown styles return false and leave face untouched.
	var untouched Face
	untouched.Background = rgb(0x11, 0x22, 0x33)
	if ApplyNamedFace(&untouched, "mila", false) || ApplyNamedFace(&untouched, "unknown", true) {
		t.Fatal("ApplyNamedFace returned true for Mila/unknown style")
	}
	if untouched.Background != rgb(0x11, 0x22, 0x33) {
		t.Fatal("ApplyNamedFace mutated face when returning false")
	}
	// Nil safety.
	if ApplyNamedFace(nil, "github", true) {
		t.Fatal("ApplyNamedFace(nil) returned true")
	}
	if SeedStyleTokens(nil, "github", true) {
		t.Fatal("SeedStyleTokens(nil) returned true")
	}
	var seedBuf [TokenCount]color.RGBA
	if SeedStyleTokens(&seedBuf, "mila", true) {
		t.Fatal("SeedStyleTokens(mila, dark=true) returned true, want false")
	}
	if !SeedStyleTokens(&seedBuf, "mila", false) || seedBuf[TokenFunction] != lightSymbolInk {
		t.Fatal("SeedStyleTokens(mila, dark=false) did not populate light Mila inks")
	}
	ApplyChromeInk(nil)
	ApplyHighContrastFace(nil)
	ResolveSyntaxColors(nil, "github", true, false, whiteInk, whiteInk, whiteInk)
}

func TestResolveSyntaxColorsAllStylesAndOLED(t *testing.T) {
	defaultDark := SyntaxColors{
		Background:       rgb(0x16, 0x17, 0x1a),
		Text:             rgb(0xe6, 0xed, 0xf3),
		LineNumber:       color.RGBA{0x7d, 0x85, 0x90, 0xbf},
		ActiveLineNumber: rgb(0xe6, 0xed, 0xf3),
		ActiveLine:       color.RGBA{0xff, 0xff, 0xff, 11},
		Cursor:           rgb(0x58, 0xa6, 0xff),
	}
	defaultDark.Tokens[TokenKeyword] = rgb(0xff, 0x7b, 0x72)
	defaultDark.Tokens[TokenComment] = rgb(0x8b, 0x94, 0x9e)

	defaultLight := SyntaxColors{
		Background:       rgb(0xf8, 0xf7, 0xf4),
		Text:             rgb(0x1f, 0x23, 0x28),
		LineNumber:       color.RGBA{0x65, 0x6d, 0x76, 0xbf},
		ActiveLineNumber: rgb(0x1f, 0x23, 0x28),
		ActiveLine:       color.RGBA{0x00, 0x00, 0x00, 9},
		Cursor:           rgb(0x09, 0x69, 0xda),
	}
	defaultLight.Tokens[TokenKeyword] = rgb(0xcf, 0x22, 0x2e)
	defaultLight.Tokens[TokenComment] = rgb(0x6e, 0x77, 0x81)

	for _, style := range BuiltInStyles() {
		for _, dark := range []bool{false, true} {
			for _, flat := range []bool{false, true} {
				if flat && (!dark || style != "mila") {
					continue
				}
				code := defaultLight
				faceText, faceMuted, faceFocus := rgb(0x1f, 0x23, 0x28), rgb(0x65, 0x6d, 0x76), rgb(0x09, 0x69, 0xda)
				if dark {
					code = defaultDark
					faceText, faceMuted, faceFocus = rgb(0xe6, 0xed, 0xf3), rgb(0x7d, 0x85, 0x90), rgb(0x58, 0xa6, 0xff)
				}
				if flat {
					code.Background = rgb(0, 0, 0)
					faceFocus = rgb(0x74, 0xb0, 0xff)
				}
				if p := syntaxPaletteFor(style, dark); p != nil {
					var f Face
					ApplyNamedFace(&f, style, dark)
					code.Background = f.Background
					faceText, faceMuted, faceFocus = f.Text, f.TextMuted, f.Focus
				}
				ResolveSyntaxColors(&code, style, dark, flat, faceText, faceMuted, faceFocus)
				activeBg := Composite(code.ActiveLine, code.Background)
				if flat {
					if code.ActiveLine.A == 0 || activeBg == code.Background {
						t.Fatalf("OLED ActiveLine invisible: %v over %v", code.ActiveLine, code.Background)
					}
				}
				if r := contrastRatio(code.Cursor, activeBg); r < contrastNormalText {
					t.Errorf("%s dark=%t flat=%t cursor contrast %.4f < 4.5", style, dark, flat, r)
				}
				for _, bg := range []color.RGBA{code.Background, activeBg} {
					if r := contrastRatio(code.LineNumber, bg); r < contrastNormalText {
						t.Errorf("%s dark=%t lineNumber contrast %.4f < 4.5", style, dark, r)
					}
					if r := contrastRatio(code.Text, bg); r < contrastNormalText {
						t.Errorf("%s dark=%t text contrast %.4f < 4.5", style, dark, r)
					}
					for k, tok := range code.Tokens {
						if tok.A != 0 {
							if r := contrastRatio(tok, bg); r < contrastNormalText {
								t.Errorf("%s dark=%t token[%d] contrast %.4f < 4.5", style, dark, k, r)
							}
						}
					}
				}
			}
		}
	}
}

func TestColorPrimitivesAndEdgeCases(t *testing.T) {
	if got := TransparentSentinel(); got != (color.RGBA{R: 1}) || got.A != 0 {
		t.Fatalf("TransparentSentinel() = %v", got)
	}
	// Composite endpoints and alpha blending.
	fgOpaque := rgb(10, 20, 30)
	bg := rgb(200, 150, 100)
	if got := Composite(fgOpaque, bg); got != fgOpaque {
		t.Fatalf("Composite opaque = %v, want %v", got, fgOpaque)
	}
	if got := Composite(color.RGBA{10, 20, 30, 0}, color.RGBA{200, 150, 100, 50}); got != rgb(200, 150, 100) {
		t.Fatalf("Composite transparent = %v, want opaque bg", got)
	}
	if got := Composite(color.RGBA{255, 0, 0, 128}, rgb(0, 0, 0)); got.A != 255 || got.R != 128 {
		t.Fatalf("Composite half-alpha = %v", got)
	}

	// mixRGBA NaN and out-of-range clamps.
	if got := mixRGBA(fgOpaque, bg, float32(math.NaN())); got != fgOpaque {
		t.Fatalf("mixRGBA(NaN) = %v, want %v", got, fgOpaque)
	}
	if got := mixRGBA(fgOpaque, bg, -0.5); got != fgOpaque {
		t.Fatalf("mixRGBA(-0.5) = %v, want %v", got, fgOpaque)
	}
	if got := mixRGBA(fgOpaque, bg, 1.5); got != bg {
		t.Fatalf("mixRGBA(1.5) = %v, want %v", got, bg)
	}

	// scaleAlphaRGBA NaN, negative, >1, and normal values.
	if got := scaleAlphaRGBA(fgOpaque, float32(math.NaN())); got.A != 0 {
		t.Fatalf("scaleAlphaRGBA(NaN) = %v", got)
	}
	if got := scaleAlphaRGBA(fgOpaque, -1); got.A != 0 {
		t.Fatalf("scaleAlphaRGBA(-1) = %v", got)
	}
	if got := scaleAlphaRGBA(fgOpaque, 2); got.A != 255 {
		t.Fatalf("scaleAlphaRGBA(2) = %v", got)
	}
	if got := scaleAlphaRGBA(color.RGBA{10, 20, 30, 100}, 0.5); got.A != 50 {
		t.Fatalf("scaleAlphaRGBA(0.5) = %v, want A=50", got)
	}

	// fitInk NaN, impossible contrast, translucent preferred that passes once opaque, fallback branch.
	midGray := rgb(0x76, 0x76, 0x76)
	if got := fitInk(fgOpaque, midGray, math.NaN(), whiteInk); got != fgOpaque {
		t.Fatalf("fitInk(NaN) = %v, want preferred", got)
	}
	if got := fitInk(fgOpaque, midGray, 25.0, whiteInk); got != contrastInk(midGray) {
		t.Fatalf("fitInk(impossible) = %v, want pole %v", got, contrastInk(midGray))
	}
	translucentWhite := color.RGBA{0xff, 0xff, 0xff, 40}
	if got := fitInk(translucentWhite, blackInk, contrastNormalText, whiteInk); got != whiteInk {
		t.Fatalf("fitInk(translucent white on black) = %v, want opaque white", got)
	}
	// Fallback on same luminance side as pole vs opposite side.
	nearBlack := rgb(0x10, 0x10, 0x10)
	warmLight := rgb(0xe8, 0xe4, 0xd8)
	gotWarm := fitInk(rgb(0x40, 0x40, 0x60), nearBlack, contrastNormalText, warmLight)
	if contrastRatio(gotWarm, nearBlack) < contrastNormalText {
		t.Fatalf("fitInk with valid fallback failed contrast: %v", gotWarm)
	}

	// readableInk fallback to contrastInk when ink itself fails contrast.
	gotFallback := readableInk(midGray, midGray, midGray)
	if contrastRatio(gotFallback, midGray) < contrastNormalText {
		t.Fatalf("readableInk(gray, gray, gray) contrast %.4f < 4.5", contrastRatio(gotFallback, midGray))
	}
	// readableInk returns ink directly when 25 steps aren't enough but ink passes.
	darkText := rgb(0x05, 0x05, 0x05)
	if got := readableInk(rgb(0xff, 0xff, 0xff), rgb(0xff, 0xff, 0xff), darkText); contrastRatio(got, rgb(0xff, 0xff, 0xff)) < contrastNormalText {
		t.Fatalf("readableInk failed to meet contrast: %v", got)
	}

	// DeriveDiffHunkInk and GutterNumberInk cascade.
	hunk := DeriveDiffHunkInk(rgb(0x88, 0xaa, 0xff), color.RGBA{0xff, 0xff, 0xff, 16}, rgb(0x1e, 0x1e, 0x1e), rgb(0xd4, 0xd4, 0xd4))
	if r := contrastRatio(hunk, Composite(color.RGBA{0xff, 0xff, 0xff, 16}, rgb(0x1e, 0x1e, 0x1e))); r < contrastNormalText {
		t.Fatalf("DeriveDiffHunkInk contrast %.4f < 4.5", r)
	}
	if got := GutterNumberInk(whiteInk, blackInk, blackInk); got != whiteInk {
		t.Fatalf("GutterNumberInk preferred passing = %v", got)
	}
	if got := GutterNumberInk(blackInk, whiteInk, blackInk); got != whiteInk {
		t.Fatalf("GutterNumberInk fallback passing = %v", got)
	}
	if got := GutterNumberInk(midGray, midGray, midGray); contrastRatio(got, midGray) < contrastNormalText {
		t.Fatalf("GutterNumberInk pole cascade = %v", got)
	}
}

func TestResolveSyntaxColorsDualBackdropReadability(t *testing.T) {
	t.Run("dark-active-line-crossing", func(t *testing.T) {
		code := SyntaxColors{
			Background:       rgb(0x32, 0x32, 0x32),
			Text:             rgb(0x32, 0x32, 0x32),
			LineNumber:       rgb(0x32, 0x32, 0x32),
			ActiveLineNumber: whiteInk,
			ActiveLine:       color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 11},
			Cursor:           rgb(0x32, 0x32, 0x32),
		}
		code.Tokens[TokenKeyword] = rgb(0x32, 0x32, 0x32)
		ResolveSyntaxColors(&code, styleMila, true, false, whiteInk, whiteInk, whiteInk)
		activeBg := Composite(code.ActiveLine, code.Background)
		for _, check := range []struct {
			name string
			ink  color.RGBA
		}{
			{"text", code.Text},
			{"keyword", code.Tokens[TokenKeyword]},
			{"lineNumber", code.LineNumber},
		} {
			rBg := contrastRatio(check.ink, code.Background)
			rAct := contrastRatio(check.ink, activeBg)
			if rBg < contrastNormalText || rAct < contrastNormalText {
				t.Fatalf("%s=%v contrast bg=%.5f activeBg=%.5f, want >= %.1f on both",
					check.name, check.ink, rBg, rAct, contrastNormalText)
			}
		}
	})

	t.Run("preserves-passing-first-candidate-above-aa", func(t *testing.T) {
		code := SyntaxColors{
			Background:       rgb(0x32, 0x32, 0x32),
			Text:             rgb(0x32, 0x32, 0x32),
			LineNumber:       rgb(0x32, 0x32, 0x32),
			ActiveLineNumber: whiteInk,
			ActiveLine:       color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 6},
			Cursor:           rgb(0x32, 0x32, 0x32),
		}
		code.Tokens[TokenKeyword] = rgb(0x32, 0x32, 0x32)
		ResolveSyntaxColors(&code, styleMila, true, false, whiteInk, whiteInk, whiteInk)
		want := rgb(0xa1, 0xa1, 0xa1)
		if code.Text != want {
			t.Fatalf("code.Text = %v, want preserved first candidate %v", code.Text, want)
		}
		if code.Tokens[TokenKeyword] != want {
			t.Fatalf("code.Tokens[TokenKeyword] = %v, want preserved first candidate %v", code.Tokens[TokenKeyword], want)
		}
	})

	t.Run("preserves-feasible-non-gray-ink-between-black-and-near-white", func(t *testing.T) {
		code := SyntaxColors{
			Background:       blackInk,
			Text:             rgb(0x75, 0x74, 0x74),
			LineNumber:       rgb(0x75, 0x74, 0x74),
			ActiveLineNumber: whiteInk,
			ActiveLine:       rgb(0xfb, 0xfb, 0xfb),
			Cursor:           whiteInk,
		}
		code.Tokens[TokenKeyword] = rgb(0x75, 0x74, 0x74)
		ResolveSyntaxColors(&code, styleMila, true, false, whiteInk, whiteInk, whiteInk)
		activeBg := Composite(code.ActiveLine, code.Background)
		for _, check := range []struct {
			name string
			ink  color.RGBA
		}{
			{"text", code.Text},
			{"keyword", code.Tokens[TokenKeyword]},
		} {
			rBg := contrastRatio(check.ink, code.Background)
			rAct := contrastRatio(check.ink, activeBg)
			if rBg < contrastNormalText || rAct < contrastNormalText {
				t.Fatalf("%s=%v contrast bg=%.5f activeBg=%.5f, want >= %.1f on both",
					check.name, check.ink, rBg, rAct, contrastNormalText)
			}
		}
	})

	t.Run("opposite-extreme-backdrops-use-common-feasible-ink", func(t *testing.T) {
		code := SyntaxColors{
			Background:       blackInk,
			Text:             rgb(0x20, 0x20, 0x20),
			LineNumber:       rgb(0x20, 0x20, 0x20),
			ActiveLineNumber: whiteInk,
			ActiveLine:       whiteInk,
			Cursor:           whiteInk,
		}
		code.Tokens[TokenKeyword] = rgb(0x20, 0x20, 0x20)
		ResolveSyntaxColors(&code, styleMila, true, false, whiteInk, whiteInk, whiteInk)
		activeBg := Composite(code.ActiveLine, code.Background)
		for _, check := range []struct {
			name string
			ink  color.RGBA
		}{
			{"text", code.Text},
			{"keyword", code.Tokens[TokenKeyword]},
		} {
			rBg := contrastRatio(check.ink, code.Background)
			rAct := contrastRatio(check.ink, activeBg)
			if rBg < contrastNormalText || rAct < contrastNormalText {
				t.Fatalf("%s=%v contrast bg=%.5f activeBg=%.5f, want >= %.1f on both",
					check.name, check.ink, rBg, rAct, contrastNormalText)
			}
		}
	})
}
