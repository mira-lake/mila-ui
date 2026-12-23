package codeblockcore

import "image/color"

// Style selects a shared code palette, independently of its language.
// Empty follows the active preset. Unknown values use the Mila palette.
type Style string

const (
	styleAuto       Style = ""
	styleMila       Style = "mila"
	styleClassic    Style = "classic"
	styleCatppuccin Style = "catppuccin"
	styleGitHub     Style = "github"
	styleTokyoNight Style = "tokyo-night"
	styleDracula    Style = "dracula"
)

// SyntaxScheme classifies the semantic syntax highlighting palette paired with
// a resolved appearance.
type SyntaxScheme uint8

const (
	// syntaxDefault pairs with the default neutral syntax palette.
	syntaxDefault SyntaxScheme = iota
	// SyntaxCoolLight pairs with a crisp cool-toned light syntax palette.
	SyntaxCoolLight
	// SyntaxCoolDark pairs with a deep cool-toned dark syntax palette.
	SyntaxCoolDark
)

// ColorMode chooses the appearance of one code surface, without changing its
// window. Empty and unknown values follow the enclosing UI theme.
type ColorMode string

const (
	colorLight ColorMode = "light"
	colorDark  ColorMode = "dark"
)

// TokenKind identifies a syntax token class in a code palette.
type TokenKind uint8

// Syntax token classes corresponding to editor syntax categories.
const (
	TokenText TokenKind = iota
	TokenKeyword
	TokenType
	TokenFunction
	TokenVariable
	TokenProperty
	TokenConstant
	TokenNumber
	TokenString
	TokenEscape
	TokenRegexp
	TokenComment
	TokenOperator
	TokenPunctuation
	TokenTag
	TokenAttribute
	TokenMeta
	TokenHeading
	TokenEmphasis
	TokenStrong
	TokenLink
	TokenCode
	TokenInserted
	TokenDeleted
	TokenInvalid
	// TokenCount is the fixed number of syntax token slots.
	TokenCount
)

// Face holds the chrome color roles resolved for a code block's local UI theme.
type Face struct {
	Background     color.RGBA
	Surface        color.RGBA
	SurfaceHover   color.RGBA
	SurfacePressed color.RGBA
	Text           color.RGBA
	TextMuted      color.RGBA
	Border         color.RGBA
	Accent         color.RGBA
	AccentHover    color.RGBA
	AccentPressed  color.RGBA
	AccentText     color.RGBA
	InactiveAccent color.RGBA
	Focus          color.RGBA
	Danger         color.RGBA
	Warning        color.RGBA
	Success        color.RGBA
	Scrollbar      color.RGBA
}

// SyntaxColors holds the syntax, gutter, cursor, and active-line colors used
// for contrast fitting, highlight wash capping, and locate-pulse evaluation.
type SyntaxColors struct {
	Background       color.RGBA
	Text             color.RGBA
	LineNumber       color.RGBA
	ActiveLineNumber color.RGBA
	ActiveLine       color.RGBA
	Cursor           color.RGBA
	Tokens           [TokenCount]color.RGBA
}

// BuiltInStyles returns the built-in code styles in display order without allocation.
func BuiltInStyles() [6]Style {
	return [6]Style{styleMila, styleClassic, styleCatppuccin, styleGitHub, styleTokyoNight, styleDracula}
}

// ResolveStyle normalizes unknown and empty styles to the default Mila style.
func ResolveStyle(style Style) Style {
	switch style {
	case styleMila, styleClassic, styleCatppuccin, styleGitHub, styleTokyoNight, styleDracula:
		return style
	default:
		return styleMila
	}
}

// ResolveStyleForScheme selects the semantic syntax palette paired with scheme
// for the automatic style.
func ResolveStyleForScheme(style Style, scheme SyntaxScheme) Style {
	if style == styleAuto {
		switch scheme {
		case SyntaxCoolLight:
			return styleGitHub
		case SyntaxCoolDark:
			return styleTokyoNight
		}
	}
	return ResolveStyle(style)
}

// ResolveDark resolves whether a local code surface uses dark polarity.
// Custom backgrounds override the polarity using the visible composited surface
// luminance over parentBg rather than raw RGB or an opacity cutoff.
func ResolveDark(parentDark bool, mode ColorMode, customBg, parentBg color.RGBA) bool {
	dark := parentDark
	switch mode {
	case colorLight:
		dark = false
	case colorDark:
		dark = true
	}
	// Use the visible surface, rather than raw RGB or an opacity cutoff.
	if customBg.A > 0 {
		dark = relativeLuminance(overRGBA(customBg, parentBg)) < .179
	}
	return dark
}

// ApplyNamedFace populates face with a named IDE syntax palette's surface and
// readable chrome inks when style selects a built-in named palette. It returns
// false for the default Mila style and unknown styles.
func ApplyNamedFace(face *Face, style Style, dark bool) bool {
	if face == nil {
		return false
	}
	p := syntaxPaletteFor(style, dark)
	if p == nil {
		return false
	}
	face.Background, face.Surface, face.SurfaceHover, face.SurfacePressed = p.background, p.surface, p.hover, p.pressed
	face.Text, face.TextMuted, face.Border, face.Accent = p.text, p.muted, p.border, p.accent
	ApplyChromeInk(face)
	face.Focus = face.Accent
	return true
}

// ApplyChromeInk adjusts chrome text, muted metadata, and accent inks against
// the pressed surface so every interactive state meets WCAG normal-text contrast.
func ApplyChromeInk(face *Face) {
	if face == nil {
		return
	}
	// Pressed surfaces are closest to the foreground luminance in each preset.
	background := face.SurfacePressed
	face.Text = readableInk(face.Text, background, contrastInk(background))
	face.TextMuted = readableInk(face.TextMuted, background, face.Text)
	face.Accent = readableInk(face.Accent, background, face.Text)
	face.AccentHover, face.AccentPressed = mixRGBA(face.Accent, face.Text, .1), mixRGBA(face.Accent, face.Text, .2)
	face.AccentText = contrastInk(face.Accent)
	face.InactiveAccent = face.Accent
}

// ApplyHighContrastFace ensures status, focus, border, and scrollbar roles meet
// high-contrast readability floors on the pressed surface.
func ApplyHighContrastFace(face *Face) {
	if face == nil {
		return
	}
	background := face.SurfacePressed
	face.Danger = readableInk(face.Danger, background, face.Text)
	face.Warning = readableInk(face.Warning, background, face.Text)
	face.Success = readableInk(face.Success, background, face.Text)
	face.Focus = readableInk(face.Focus, background, face.Text)
	if contrastRatio(face.Border, background) < contrastNonText {
		face.Border = face.TextMuted
	}
	face.Scrollbar = face.TextMuted
}

// SeedStyleTokens populates tokens with the raw palette seed colors for style
// and polarity before WCAG contrast fitting. It returns true when style
// supplied seed tokens (named IDE palettes or light Mila) and false for dark
// Mila, which retains the caller's base tokens.
func SeedStyleTokens(tokens *[TokenCount]color.RGBA, style Style, dark bool) bool {
	if tokens == nil {
		return false
	}
	if p := syntaxPaletteFor(style, dark); p != nil {
		for kind, ink := range p.tokens {
			if ink != (color.RGBA{}) {
				tokens[kind] = ink
			}
		}
		return true
	}
	if !dark {
		tokens[TokenFunction] = lightSymbolInk
		tokens[TokenMeta] = lightSymbolInk
		tokens[TokenComment] = lightCommentInk
		tokens[TokenInvalid] = lightInvalidInk
		return true
	}
	return false
}

// FlatActiveLine returns a translucent caret-line tint so source annotations
// remain visible underneath the cursor on flat surfaces.
func FlatActiveLine(text color.RGBA) color.RGBA {
	return scaleAlphaRGBA(text, 0.08)
}

// ResolveSyntaxColors applies the selected style's token palette and adjusts
// cursor, line-number, plain-text, and token inks to meet WCAG readability
// floors over both resting and active-line backgrounds.
func ResolveSyntaxColors(code *SyntaxColors, style Style, dark, flatResting bool, faceText, faceTextMuted, faceFocus color.RGBA) {
	if code == nil {
		return
	}
	if !SeedStyleTokens(&code.Tokens, style, dark) && flatResting {
		code.ActiveLine = FlatActiveLine(faceText)
		code.Cursor = faceFocus
	}
	activeBg := Composite(code.ActiveLine, code.Background)
	fit := func(ink color.RGBA) color.RGBA {
		bg := code.Background
		if contrastRatio(ink, activeBg) < contrastRatio(ink, bg) {
			bg = activeBg
		}
		return fitInk(ink, bg, syntaxContrast, faceText)
	}
	code.Cursor = fitInk(code.Cursor, activeBg, contrastNormalText, faceText)
	code.LineNumber = fit(readableInk(faceTextMuted, code.Background, faceText))
	code.Text = fit(code.Text)
	for kind, ink := range code.Tokens {
		if ink.A != 0 {
			code.Tokens[kind] = fit(ink)
		}
	}
}

// Named IDE presets pair their source token classes with the matching editor
// face. Empty entries retain the native token style.
type syntaxPalette struct {
	background, surface, hover, pressed color.RGBA
	text, muted, border, accent         color.RGBA
	tokens                              [TokenCount]color.RGBA
}

func syntaxPaletteFor(style Style, dark bool) *syntaxPalette {
	switch style {
	case styleClassic:
		if dark {
			return &classicDark
		}
		return &classicLight
	case styleCatppuccin:
		if dark {
			return &catppuccinDark
		}
		return &catppuccinLight
	case styleGitHub:
		if dark {
			return &githubDark
		}
		return &githubLight
	case styleTokyoNight:
		if dark {
			return &tokyoNightDark
		}
		return &tokyoNightLight
	case styleDracula:
		if dark {
			return &draculaDark
		}
		return &draculaLight
	default:
		return nil
	}
}
