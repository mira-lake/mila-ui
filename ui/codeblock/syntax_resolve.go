package codeblock

import (
	"image/color"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func isWideColor(c s.Color) bool {
	return c.IsWide()
}

func toCoreRGBA(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func fromCoreRGBA(c color.RGBA) s.Color {
	var out s.Color
	out.R, out.G, out.B = c.R, c.G, c.B
	return theme.WithAlpha8(out, c.A)
}

// MyGo treats an all-zero color as a request for the default editor ink.
func transparentEditorInk() s.Color {
	return fromCoreRGBA(codeblockcore.TransparentSentinel())
}

var editorTokenKinds = [codeblockcore.TokenCount]editor.TokenKind{
	codeblockcore.TokenText:        editor.TokenText,
	codeblockcore.TokenKeyword:     editor.TokenKeyword,
	codeblockcore.TokenType:        editor.TokenType,
	codeblockcore.TokenFunction:    editor.TokenFunction,
	codeblockcore.TokenVariable:    editor.TokenVariable,
	codeblockcore.TokenProperty:    editor.TokenProperty,
	codeblockcore.TokenConstant:    editor.TokenConstant,
	codeblockcore.TokenNumber:      editor.TokenNumber,
	codeblockcore.TokenString:      editor.TokenString,
	codeblockcore.TokenEscape:      editor.TokenEscape,
	codeblockcore.TokenRegexp:      editor.TokenRegexp,
	codeblockcore.TokenComment:     editor.TokenComment,
	codeblockcore.TokenOperator:    editor.TokenOperator,
	codeblockcore.TokenPunctuation: editor.TokenPunctuation,
	codeblockcore.TokenTag:         editor.TokenTag,
	codeblockcore.TokenAttribute:   editor.TokenAttribute,
	codeblockcore.TokenMeta:        editor.TokenMeta,
	codeblockcore.TokenHeading:     editor.TokenHeading,
	codeblockcore.TokenEmphasis:    editor.TokenEmphasis,
	codeblockcore.TokenStrong:      editor.TokenStrong,
	codeblockcore.TokenLink:        editor.TokenLink,
	codeblockcore.TokenCode:        editor.TokenCode,
	codeblockcore.TokenInserted:    editor.TokenInserted,
	codeblockcore.TokenDeleted:     editor.TokenDeleted,
	codeblockcore.TokenInvalid:     editor.TokenInvalid,
}

func faceToCore(face *ui.Theme) codeblockcore.Face {
	return codeblockcore.Face{
		Background:     toCoreRGBA(face.Background),
		Surface:        toCoreRGBA(face.Surface),
		SurfaceHover:   toCoreRGBA(face.SurfaceHover),
		SurfacePressed: toCoreRGBA(face.SurfacePressed),
		Text:           toCoreRGBA(face.Text),
		TextMuted:      toCoreRGBA(face.TextMuted),
		Border:         toCoreRGBA(face.Border),
		Accent:         toCoreRGBA(face.Accent),
		AccentHover:    toCoreRGBA(face.AccentHover),
		AccentPressed:  toCoreRGBA(face.AccentPressed),
		AccentText:     toCoreRGBA(face.AccentText),
		InactiveAccent: toCoreRGBA(face.InactiveAccent),
		Focus:          toCoreRGBA(face.Focus),
		Danger:         toCoreRGBA(face.Danger),
		Warning:        toCoreRGBA(face.Warning),
		Success:        toCoreRGBA(face.Success),
		Scrollbar:      toCoreRGBA(face.Scrollbar),
	}
}

func applyNamedSyntaxFace(face *ui.Theme, style CodeStyle, dark bool) bool {
	coreFace := faceToCore(face)
	if !codeblockcore.ApplyNamedFace(&coreFace, codeblockcore.Style(style), dark) {
		return false
	}
	// Only write the palette and chrome roles touched by ApplyNamedFace so
	// unrelated host colors (such as wide-gamut status roles) remain intact.
	face.Background = fromCoreRGBA(coreFace.Background)
	face.Surface = fromCoreRGBA(coreFace.Surface)
	face.SurfaceHover = fromCoreRGBA(coreFace.SurfaceHover)
	face.SurfacePressed = fromCoreRGBA(coreFace.SurfacePressed)
	face.Text = fromCoreRGBA(coreFace.Text)
	face.TextMuted = fromCoreRGBA(coreFace.TextMuted)
	face.Border = fromCoreRGBA(coreFace.Border)
	face.Accent = fromCoreRGBA(coreFace.Accent)
	face.AccentHover = fromCoreRGBA(coreFace.AccentHover)
	face.AccentPressed = fromCoreRGBA(coreFace.AccentPressed)
	face.AccentText = fromCoreRGBA(coreFace.AccentText)
	face.InactiveAccent = fromCoreRGBA(coreFace.InactiveAccent)
	face.Focus = fromCoreRGBA(coreFace.Focus)
	face.Selection, face.Scrollbar = themerecipe.CodeSyntaxChromeAlpha(face.Accent, face.Text)
	face.Inverse, face.InverseText = s.Color{}, s.Color{}
	return true
}

func applyCodeChromeInk(face *ui.Theme) {
	if !isWideColor(face.SurfacePressed) && !isWideColor(face.Text) && !isWideColor(face.TextMuted) && !isWideColor(face.Accent) {
		coreFace := faceToCore(face)
		codeblockcore.ApplyChromeInk(&coreFace)
		face.Text = fromCoreRGBA(coreFace.Text)
		face.TextMuted = fromCoreRGBA(coreFace.TextMuted)
		face.Accent = fromCoreRGBA(coreFace.Accent)
		face.AccentHover = fromCoreRGBA(coreFace.AccentHover)
		face.AccentPressed = fromCoreRGBA(coreFace.AccentPressed)
		face.AccentText = fromCoreRGBA(coreFace.AccentText)
		face.InactiveAccent = fromCoreRGBA(coreFace.InactiveAccent)
		return
	}
	// Pressed surfaces are closest to the foreground luminance in each preset.
	background := face.SurfacePressed
	face.Text = themerecipe.CodeReadableInk(face.Text, background, theme.ContrastPole(background))
	face.TextMuted = themerecipe.CodeReadableInk(face.TextMuted, background, face.Text)
	face.Accent = themerecipe.CodeReadableInk(face.Accent, background, face.Text)
	face.AccentHover, face.AccentPressed = themerecipe.CodeChromeAccentStates(face.Accent, face.Text)
	face.AccentText = theme.ContrastPole(face.Accent)
	face.InactiveAccent = face.Accent
}

func applyHighContrastFace(face *ui.Theme) {
	if !isWideColor(face.SurfacePressed) && !isWideColor(face.Text) && !isWideColor(face.TextMuted) &&
		!isWideColor(face.Danger) && !isWideColor(face.Warning) && !isWideColor(face.Success) &&
		!isWideColor(face.Focus) && !isWideColor(face.Border) {
		coreFace := faceToCore(face)
		codeblockcore.ApplyHighContrastFace(&coreFace)
		face.Danger = fromCoreRGBA(coreFace.Danger)
		face.Warning = fromCoreRGBA(coreFace.Warning)
		face.Success = fromCoreRGBA(coreFace.Success)
		face.Focus = fromCoreRGBA(coreFace.Focus)
		face.Border = fromCoreRGBA(coreFace.Border)
		face.Scrollbar = fromCoreRGBA(coreFace.Scrollbar)
		return
	}
	background := face.SurfacePressed
	face.Danger = themerecipe.CodeReadableInk(face.Danger, background, face.Text)
	face.Warning = themerecipe.CodeReadableInk(face.Warning, background, face.Text)
	face.Success = themerecipe.CodeReadableInk(face.Success, background, face.Text)
	face.Focus = themerecipe.CodeReadableInk(face.Focus, background, face.Text)
	if theme.ContrastRatio(face.Border, background) < theme.ContrastNonText {
		face.Border = face.TextMuted
	}
	face.Scrollbar = face.TextMuted
}

func syntaxToCore(t *editor.Theme) codeblockcore.SyntaxColors {
	out := codeblockcore.SyntaxColors{
		Background:       toCoreRGBA(t.Background),
		Text:             toCoreRGBA(t.Text),
		LineNumber:       toCoreRGBA(t.LineNumber),
		ActiveLineNumber: toCoreRGBA(t.ActiveLineNumber),
		ActiveLine:       toCoreRGBA(t.ActiveLine),
		Cursor:           toCoreRGBA(t.Cursor),
	}
	for kind, ek := range editorTokenKinds {
		out.Tokens[kind] = toCoreRGBA(t.Tokens[ek].Color)
	}
	return out
}

func editorPaletteHasWide(t *editor.Theme) bool {
	if isWideColor(t.Background) || isWideColor(t.Text) || isWideColor(t.LineNumber) ||
		isWideColor(t.ActiveLineNumber) || isWideColor(t.ActiveLine) || isWideColor(t.Cursor) {
		return true
	}
	for _, tok := range t.Tokens {
		if isWideColor(tok.Color) {
			return true
		}
	}
	return false
}

func codeThemeFromFace(face *ui.Theme, style CodeStyle) *editor.Theme {
	code := editor.DefaultTheme(face)
	code.Background = face.Background
	defer fitSearchPalette(code, face)
	flatResting := theme.TraitsFor(theme.ModeOf(face), false).FlatRestingSurfaces
	if !editorPaletteHasWide(code) && !isWideColor(face.Text) && !isWideColor(face.TextMuted) && !isWideColor(face.Focus) {
		coreSyntax := syntaxToCore(code)
		codeblockcore.ResolveSyntaxColors(
			&coreSyntax,
			codeblockcore.Style(style),
			face.Dark,
			flatResting,
			toCoreRGBA(face.Text),
			toCoreRGBA(face.TextMuted),
			toCoreRGBA(face.Focus),
		)
		code.ActiveLine = fromCoreRGBA(coreSyntax.ActiveLine)
		code.Cursor = fromCoreRGBA(coreSyntax.Cursor)
		code.LineNumber = fromCoreRGBA(coreSyntax.LineNumber)
		code.Text = fromCoreRGBA(coreSyntax.Text)
		for kind, ek := range editorTokenKinds {
			code.Tokens[ek].Color = fromCoreRGBA(coreSyntax.Tokens[kind])
		}
		return code
	}

	var seeds [codeblockcore.TokenCount]color.RGBA
	if codeblockcore.SeedStyleTokens(&seeds, codeblockcore.Style(style), face.Dark) {
		for kind, ek := range editorTokenKinds {
			if seeds[kind] != (color.RGBA{}) {
				code.Tokens[ek].Color = fromCoreRGBA(seeds[kind])
			}
		}
	} else if flatResting {
		tint := codeblockcore.FlatActiveLine(toCoreRGBA(face.Text))
		code.ActiveLine = theme.WithAlpha8(face.Text, tint.A)
		code.Cursor = face.Focus
	}
	activeBg := theme.Composite(code.ActiveLine, code.Background)
	// Keep a little headroom for highlighting and 8-bit compositing.
	const syntaxContrast = theme.ContrastNormalText + 0.45
	fit := func(ink s.Color) s.Color {
		return fitCodeInkDual(ink, code.Background, activeBg, syntaxContrast, face.Text)
	}
	code.Cursor = paintutil.FitInk(code.Cursor, activeBg, theme.ContrastNormalText, face.Text)
	code.LineNumber = fit(themerecipe.CodeReadableInk(face.TextMuted, code.Background, face.Text))
	code.Text = fit(code.Text)
	for kind, token := range code.Tokens {
		if token.Color.A != 0 {
			code.Tokens[kind].Color = fit(token.Color)
		}
	}
	return code
}

// The editor paints occurrence and inactive selection fills over the
// current match while the query has focus. Syntax ink stays unchanged.
func fitSearchPalette(code *editor.Theme, face *ui.Theme) {
	tok := theme.TokensPtrFor(face)
	code.Match = theme.Composite(tok.Surface.Hover, code.Background)
	code.CurrentMatch = theme.Composite(tok.Selection.Surface, code.Background)
	selected := theme.Composite(code.InactiveSelection, theme.Composite(code.Occurrence, code.CurrentMatch))
	fit := func(ink s.Color) s.Color {
		// Allow for rounding in the two translucent layers.
		const floor = theme.ContrastNormalText + 0.1
		if theme.ContrastRatio(ink, selected) >= floor {
			return ink
		}
		return fitCodeInkDual(ink, code.Background, selected, floor, face.Text)
	}
	code.Text = fit(code.Text)
	for kind, token := range code.Tokens {
		if token.Color.A != 0 {
			code.Tokens[kind].Color = fit(token.Color)
		}
	}
}

func dualCodeContrast(ink, bg1, bg2 s.Color) float64 {
	return min(theme.ContrastRatio(ink, bg1), theme.ContrastRatio(ink, bg2))
}

func bestCodeGrayDual(bg1, bg2, poleA, poleB s.Color) (s.Color, float64) {
	darkBg, lightBg := bg1, bg2
	if theme.RelativeLuminance(darkBg) > theme.RelativeLuminance(lightBg) {
		darkBg, lightBg = lightBg, darkBg
	}
	blackPole, whitePole := poleA, poleB
	if theme.RelativeLuminance(blackPole) > theme.RelativeLuminance(whitePole) {
		blackPole, whitePole = whitePole, blackPole
	}
	bestC := blackPole
	bestR := dualCodeContrast(blackPole, darkBg, lightBg)
	if r := dualCodeContrast(whitePole, darkBg, lightBg); r > bestR {
		bestC, bestR = whitePole, r
	}
	lo, hi := 0, 255
	for lo <= hi {
		mid := int(uint(lo+hi) >> 1)
		c := blackPole.Mix(whitePole, float32(mid)/255)
		rDark := theme.ContrastRatio(c, darkBg)
		rLight := theme.ContrastRatio(c, lightBg)
		if r := min(rDark, rLight); r > bestR {
			bestC, bestR = c, r
		}
		if rDark < rLight {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return bestC, bestR
}

func fitCodeInkDual(preferred, bg1, bg2 s.Color, minContrast float64, fallback s.Color) s.Color {
	if bg1 == bg2 {
		return paintutil.FitInk(preferred, bg1, minContrast, fallback)
	}
	keepFloor := min(minContrast, theme.ContrastNormalText)
	primaryBg, otherBg := bg1, bg2
	if theme.ContrastRatio(preferred, bg2) < theme.ContrastRatio(preferred, bg1) {
		primaryBg, otherBg = bg2, bg1
	}
	cand1 := paintutil.FitInk(preferred, primaryBg, minContrast, fallback)
	if dualCodeContrast(cand1, bg1, bg2) >= keepFloor {
		return cand1
	}
	cand2 := paintutil.FitInk(preferred, otherBg, minContrast, fallback)
	if dualCodeContrast(cand2, bg1, bg2) >= minContrast {
		return cand2
	}
	poleA := theme.ContrastPole(primaryBg)
	poleB := theme.ContrastPole(poleA)
	bestPole := poleA
	bestPoleR := dualCodeContrast(poleA, bg1, bg2)
	if r := dualCodeContrast(poleB, bg1, bg2); r > bestPoleR {
		bestPole, bestPoleR = poleB, r
	}
	opaque := theme.WithAlpha8(preferred, 255)
	fitToward := func(target float64) (s.Color, bool) {
		if bestPoleR < target {
			return s.Color{}, false
		}
		if dualCodeContrast(opaque, bg1, bg2) >= target {
			return opaque, true
		}
		end := bestPole
		if fallback.A == 255 && dualCodeContrast(fallback, bg1, bg2) >= target {
			poleBright := theme.RelativeLuminance(bestPole) > 0.5
			maxL := max(theme.RelativeLuminance(bg1), theme.RelativeLuminance(bg2))
			minL := min(theme.RelativeLuminance(bg1), theme.RelativeLuminance(bg2))
			fbL := theme.RelativeLuminance(fallback)
			if (poleBright && fbL >= maxL) || (!poleBright && fbL <= minL) {
				end = fallback
			}
		}
		lo, hi := float32(0), float32(1)
		best := end
		for range 12 {
			mid := (lo + hi) * .5
			if c := opaque.Mix(end, mid); dualCodeContrast(c, bg1, bg2) >= target {
				best, hi = c, mid
			} else {
				lo = mid
			}
		}
		return best, true
	}
	if c, ok := fitToward(minContrast); ok {
		return c
	}
	if dualCodeContrast(cand2, bg1, bg2) >= keepFloor {
		return cand2
	}
	if dualCodeContrast(opaque, bg1, bg2) >= keepFloor {
		return opaque
	}
	if minContrast > theme.ContrastNormalText {
		if c, ok := fitToward(theme.ContrastNormalText); ok {
			return c
		}
	}
	if fallback.A == 255 && dualCodeContrast(fallback, bg1, bg2) >= keepFloor {
		return fallback
	}
	best, bestR := bestCodeGrayDual(bg1, bg2, poleA, poleB)
	for _, c := range [...]s.Color{cand1, cand2, opaque} {
		if r := dualCodeContrast(c, bg1, bg2); r > bestR {
			best, bestR = c, r
		}
	}
	if fallback.A == 255 {
		if r := dualCodeContrast(fallback, bg1, bg2); r > bestR {
			best = fallback
		}
	}
	return best
}
