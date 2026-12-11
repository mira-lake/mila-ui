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

const (
	presetMistSlate     = "mist-slate"
	presetMidnightSlate = "midnight-slate"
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

// ResolveStyleForPreset selects the preset's paired syntax palette for the
// automatic style.
func ResolveStyleForPreset(style Style, preset string) Style {
	if style == styleAuto {
		switch preset {
		case presetMistSlate:
			return styleGitHub
		case presetMidnightSlate:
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

// ResolveSyntaxColors applies the selected style's token palette and adjusts
// cursor, line-number, plain-text, and token inks to meet WCAG readability
// floors over both resting and active-line backgrounds.
func ResolveSyntaxColors(code *SyntaxColors, style Style, dark, flatResting bool, faceText, faceTextMuted, faceFocus color.RGBA) {
	if code == nil {
		return
	}
	if !SeedStyleTokens(&code.Tokens, style, dark) && flatResting {
		code.ActiveLine = mixRGBA(code.Background, faceText, 0.08)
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

var (
	lightSymbolInk  = rgb(0x78, 0x42, 0xcc)
	lightCommentInk = rgb(0x62, 0x6b, 0x75)
	lightInvalidInk = rgb(0xc8, 0x20, 0x2b)
)

var classicDark = syntaxPalette{
	background: rgb(0x1e, 0x1e, 0x1e),
	surface:    rgb(0x25, 0x25, 0x26),
	hover:      rgb(0x33, 0x33, 0x33),
	pressed:    rgb(0x3c, 0x3c, 0x3c),
	text:       rgb(0xd4, 0xd4, 0xd4),
	muted:      rgb(0xa3, 0xa3, 0xa3),
	border:     rgb(0x45, 0x45, 0x45),
	accent:     rgb(0x6c, 0xb6, 0xff),
	tokens: [TokenCount]color.RGBA{
		TokenText:        rgb(0xd4, 0xd4, 0xd4),
		TokenKeyword:     rgb(0xc5, 0x86, 0xc0),
		TokenType:        rgb(0x4e, 0xc9, 0xb0),
		TokenFunction:    rgb(0xdc, 0xdc, 0xaa),
		TokenVariable:    rgb(0x9c, 0xdc, 0xfe),
		TokenProperty:    rgb(0x9c, 0xdc, 0xfe),
		TokenConstant:    rgb(0x4f, 0xc1, 0xff),
		TokenNumber:      rgb(0xb5, 0xce, 0xa8),
		TokenString:      rgb(0xce, 0x91, 0x78),
		TokenEscape:      rgb(0xd7, 0xba, 0x7d),
		TokenRegexp:      rgb(0xd1, 0x69, 0x69),
		TokenComment:     rgb(0x6a, 0x99, 0x55),
		TokenOperator:    rgb(0xd4, 0xd4, 0xd4),
		TokenPunctuation: rgb(0xd4, 0xd4, 0xd4),
		TokenTag:         rgb(0x56, 0x9c, 0xd6),
		TokenAttribute:   rgb(0x9c, 0xdc, 0xfe),
		TokenMeta:        rgb(0xc5, 0x86, 0xc0),
		TokenHeading:     rgb(0x56, 0x9c, 0xd6),
		TokenLink:        rgb(0x6a, 0x9f, 0xc3),
		TokenCode:        rgb(0xce, 0x91, 0x78),
		TokenInserted:    rgb(0xb5, 0xce, 0xa8),
		TokenDeleted:     rgb(0xf4, 0x87, 0x71),
		TokenInvalid:     rgb(0xf4, 0x87, 0x71),
	},
}

var classicLight = syntaxPalette{
	background: rgb(0xff, 0xff, 0xff),
	surface:    rgb(0xf3, 0xf3, 0xf3),
	hover:      rgb(0xe8, 0xe8, 0xe8),
	pressed:    rgb(0xde, 0xde, 0xde),
	text:       rgb(0x00, 0x00, 0x00),
	muted:      rgb(0x61, 0x61, 0x61),
	border:     rgb(0xce, 0xce, 0xce),
	accent:     rgb(0x00, 0x5f, 0xb8),
	tokens: [TokenCount]color.RGBA{
		TokenText:        rgb(0x00, 0x00, 0x00),
		TokenKeyword:     rgb(0x00, 0x00, 0xff),
		TokenType:        rgb(0x26, 0x7f, 0x99),
		TokenFunction:    rgb(0x79, 0x5e, 0x26),
		TokenVariable:    rgb(0x00, 0x10, 0x80),
		TokenProperty:    rgb(0x00, 0x10, 0x80),
		TokenConstant:    rgb(0x00, 0x70, 0xc1),
		TokenNumber:      rgb(0x09, 0x86, 0x58),
		TokenString:      rgb(0xa3, 0x15, 0x15),
		TokenEscape:      rgb(0xee, 0x00, 0x00),
		TokenRegexp:      rgb(0x81, 0x1f, 0x3f),
		TokenComment:     rgb(0x00, 0x80, 0x00),
		TokenOperator:    rgb(0x00, 0x00, 0x00),
		TokenPunctuation: rgb(0x00, 0x00, 0x00),
		TokenTag:         rgb(0x80, 0x00, 0x00),
		TokenAttribute:   rgb(0xd7, 0x00, 0x00),
		TokenMeta:        rgb(0x00, 0x00, 0xff),
		TokenHeading:     rgb(0x00, 0x00, 0xff),
		TokenLink:        rgb(0x04, 0x51, 0xa5),
		TokenCode:        rgb(0xa3, 0x15, 0x15),
		TokenInserted:    rgb(0x09, 0x86, 0x58),
		TokenDeleted:     rgb(0xcd, 0x31, 0x31),
		TokenInvalid:     rgb(0xcd, 0x31, 0x31),
	},
}

var catppuccinDark = syntaxPalette{
	background: rgb(0x1e, 0x1e, 0x2e),
	surface:    rgb(0x31, 0x32, 0x44),
	hover:      rgb(0x45, 0x47, 0x5a),
	pressed:    rgb(0x58, 0x5b, 0x70),
	text:       rgb(0xcd, 0xd6, 0xf4),
	muted:      rgb(0xa6, 0xad, 0xc8),
	border:     rgb(0x45, 0x47, 0x5a),
	accent:     rgb(0x89, 0xb4, 0xfa),
	tokens: [TokenCount]color.RGBA{
		TokenText:        rgb(0xcd, 0xd6, 0xf4),
		TokenKeyword:     rgb(0xcb, 0xa6, 0xf7),
		TokenType:        rgb(0xf9, 0xe2, 0xaf),
		TokenFunction:    rgb(0x89, 0xb4, 0xfa),
		TokenVariable:    rgb(0xcd, 0xd6, 0xf4),
		TokenProperty:    rgb(0xb4, 0xbe, 0xfe),
		TokenConstant:    rgb(0xfa, 0xb3, 0x87),
		TokenNumber:      rgb(0xfa, 0xb3, 0x87),
		TokenString:      rgb(0xa6, 0xe3, 0xa1),
		TokenEscape:      rgb(0xf5, 0xc2, 0xe7),
		TokenRegexp:      rgb(0xf5, 0xc2, 0xe7),
		TokenComment:     rgb(0x93, 0x99, 0xb2),
		TokenOperator:    rgb(0x89, 0xdc, 0xeb),
		TokenPunctuation: rgb(0x93, 0x99, 0xb2),
		TokenTag:         rgb(0xcb, 0xa6, 0xf7),
		TokenAttribute:   rgb(0xf9, 0xe2, 0xaf),
		TokenMeta:        rgb(0xfa, 0xb3, 0x87),
		TokenHeading:     rgb(0x89, 0xb4, 0xfa),
		TokenLink:        rgb(0x74, 0xc7, 0xec),
		TokenCode:        rgb(0xa6, 0xe3, 0xa1),
		TokenInserted:    rgb(0xa6, 0xe3, 0xa1),
		TokenDeleted:     rgb(0xf3, 0x8b, 0xa8),
		TokenInvalid:     rgb(0xf3, 0x8b, 0xa8),
	},
}

var catppuccinLight = syntaxPalette{
	background: rgb(0xef, 0xf1, 0xf5),
	surface:    rgb(0xe6, 0xe9, 0xef),
	hover:      rgb(0xdc, 0xe0, 0xe8),
	pressed:    rgb(0xcc, 0xd0, 0xda),
	text:       rgb(0x4c, 0x4f, 0x69),
	muted:      rgb(0x6c, 0x6f, 0x85),
	border:     rgb(0xbc, 0xc0, 0xcc),
	accent:     rgb(0x1e, 0x66, 0xf5),
	tokens: [TokenCount]color.RGBA{
		TokenText:        rgb(0x4c, 0x4f, 0x69),
		TokenKeyword:     rgb(0x88, 0x39, 0xef),
		TokenType:        rgb(0xdf, 0x8e, 0x1d),
		TokenFunction:    rgb(0x1e, 0x66, 0xf5),
		TokenVariable:    rgb(0x4c, 0x4f, 0x69),
		TokenProperty:    rgb(0x72, 0x87, 0xfd),
		TokenConstant:    rgb(0xfe, 0x64, 0x0b),
		TokenNumber:      rgb(0xfe, 0x64, 0x0b),
		TokenString:      rgb(0x40, 0xa0, 0x2b),
		TokenEscape:      rgb(0xea, 0x76, 0xcb),
		TokenRegexp:      rgb(0xea, 0x76, 0xcb),
		TokenComment:     rgb(0x7c, 0x7f, 0x93),
		TokenOperator:    rgb(0x04, 0xa5, 0xe5),
		TokenPunctuation: rgb(0x7c, 0x7f, 0x93),
		TokenTag:         rgb(0x88, 0x39, 0xef),
		TokenAttribute:   rgb(0xdf, 0x8e, 0x1d),
		TokenMeta:        rgb(0xfe, 0x64, 0x0b),
		TokenHeading:     rgb(0x1e, 0x66, 0xf5),
		TokenLink:        rgb(0x20, 0x9f, 0xb5),
		TokenCode:        rgb(0x40, 0xa0, 0x2b),
		TokenInserted:    rgb(0x40, 0xa0, 0x2b),
		TokenDeleted:     rgb(0xd2, 0x0f, 0x39),
		TokenInvalid:     rgb(0xd2, 0x0f, 0x39),
	},
}

// GitHub Light and Dark Default.
var githubLight = syntaxPalette{
	background: rgb(0xff, 0xff, 0xff),
	surface:    rgb(0xf6, 0xf8, 0xfa),
	hover:      rgb(0xea, 0xee, 0xf2),
	pressed:    rgb(0xd8, 0xde, 0xe4),
	text:       rgb(0x1f, 0x23, 0x28),
	muted:      rgb(0x65, 0x6d, 0x76),
	border:     rgb(0xd0, 0xd7, 0xde),
	accent:     rgb(0x09, 0x69, 0xda),
	tokens: [TokenCount]color.RGBA{
		TokenText:        rgb(0x1f, 0x23, 0x28),
		TokenKeyword:     rgb(0xcf, 0x22, 0x2e),
		TokenType:        rgb(0x95, 0x38, 0x00),
		TokenFunction:    rgb(0x82, 0x50, 0xdf),
		TokenVariable:    rgb(0x95, 0x38, 0x00),
		TokenProperty:    rgb(0x05, 0x50, 0xae),
		TokenConstant:    rgb(0x05, 0x50, 0xae),
		TokenNumber:      rgb(0x05, 0x50, 0xae),
		TokenString:      rgb(0x0a, 0x30, 0x69),
		TokenEscape:      rgb(0x05, 0x50, 0xae),
		TokenRegexp:      rgb(0x11, 0x63, 0x29),
		TokenComment:     rgb(0x6e, 0x77, 0x81),
		TokenOperator:    rgb(0xcf, 0x22, 0x2e),
		TokenPunctuation: rgb(0x1f, 0x23, 0x28),
		TokenTag:         rgb(0x11, 0x63, 0x29),
		TokenAttribute:   rgb(0x05, 0x50, 0xae),
		TokenMeta:        rgb(0x82, 0x50, 0xdf),
		TokenHeading:     rgb(0x05, 0x50, 0xae),
		TokenLink:        rgb(0x0a, 0x30, 0x69),
		TokenCode:        rgb(0x0a, 0x30, 0x69),
		TokenInserted:    rgb(0x11, 0x63, 0x29),
		TokenDeleted:     rgb(0x82, 0x07, 0x1e),
		TokenInvalid:     rgb(0xd1, 0x24, 0x2f),
	},
}

var githubDark = syntaxPalette{
	background: rgb(0x0d, 0x11, 0x17),
	surface:    rgb(0x16, 0x1b, 0x22),
	hover:      rgb(0x21, 0x26, 0x2d),
	pressed:    rgb(0x30, 0x36, 0x3d),
	text:       rgb(0xe6, 0xed, 0xf3),
	muted:      rgb(0x7d, 0x85, 0x90),
	border:     rgb(0x30, 0x36, 0x3d),
	accent:     rgb(0x2f, 0x81, 0xf7),
	tokens: [TokenCount]color.RGBA{
		TokenText:        rgb(0xe6, 0xed, 0xf3),
		TokenKeyword:     rgb(0xff, 0x7b, 0x72),
		TokenType:        rgb(0xff, 0xa6, 0x57),
		TokenFunction:    rgb(0xd2, 0xa8, 0xff),
		TokenVariable:    rgb(0xff, 0xa6, 0x57),
		TokenProperty:    rgb(0x79, 0xc0, 0xff),
		TokenConstant:    rgb(0x79, 0xc0, 0xff),
		TokenNumber:      rgb(0x79, 0xc0, 0xff),
		TokenString:      rgb(0xa5, 0xd6, 0xff),
		TokenEscape:      rgb(0x79, 0xc0, 0xff),
		TokenRegexp:      rgb(0x7e, 0xe7, 0x87),
		TokenComment:     rgb(0x8b, 0x94, 0x9e),
		TokenOperator:    rgb(0xff, 0x7b, 0x72),
		TokenPunctuation: rgb(0xe6, 0xed, 0xf3),
		TokenTag:         rgb(0x7e, 0xe7, 0x87),
		TokenAttribute:   rgb(0x79, 0xc0, 0xff),
		TokenMeta:        rgb(0xd2, 0xa8, 0xff),
		TokenHeading:     rgb(0x79, 0xc0, 0xff),
		TokenLink:        rgb(0xa5, 0xd6, 0xff),
		TokenCode:        rgb(0xa5, 0xd6, 0xff),
		TokenInserted:    rgb(0x7e, 0xe7, 0x87),
		TokenDeleted:     rgb(0xff, 0xa1, 0x98),
		TokenInvalid:     rgb(0xf8, 0x51, 0x49),
	},
}

// Tokyo Night Day and Night.
var tokyoNightLight = syntaxPalette{
	background: rgb(0xe1, 0xe2, 0xe7),
	surface:    rgb(0xd0, 0xd5, 0xe3),
	hover:      rgb(0xc4, 0xc8, 0xda),
	pressed:    rgb(0xb7, 0xc1, 0xe3),
	text:       rgb(0x37, 0x60, 0xbf),
	muted:      rgb(0x61, 0x72, 0xb0),
	border:     rgb(0xa8, 0xae, 0xcb),
	accent:     rgb(0x2e, 0x7d, 0xe9),
	tokens: [TokenCount]color.RGBA{
		TokenText:        rgb(0x37, 0x60, 0xbf),
		TokenKeyword:     rgb(0x98, 0x54, 0xf1),
		TokenType:        rgb(0x00, 0x71, 0x97),
		TokenFunction:    rgb(0x2e, 0x7d, 0xe9),
		TokenVariable:    rgb(0x37, 0x60, 0xbf),
		TokenProperty:    rgb(0x38, 0x70, 0x68),
		TokenConstant:    rgb(0xb1, 0x5c, 0x00),
		TokenNumber:      rgb(0xb1, 0x5c, 0x00),
		TokenString:      rgb(0x58, 0x75, 0x39),
		TokenEscape:      rgb(0x11, 0x8c, 0x74),
		TokenRegexp:      rgb(0x00, 0x6a, 0x83),
		TokenComment:     rgb(0x84, 0x8c, 0xb5),
		TokenOperator:    rgb(0x18, 0x80, 0x92),
		TokenPunctuation: rgb(0x37, 0x60, 0xbf),
		TokenTag:         rgb(0xf5, 0x2a, 0x65),
		TokenAttribute:   rgb(0x38, 0x70, 0x68),
		TokenMeta:        rgb(0x78, 0x47, 0xbd),
		TokenHeading:     rgb(0x2e, 0x7d, 0xe9),
		TokenLink:        rgb(0x00, 0x6a, 0x83),
		TokenCode:        rgb(0x58, 0x75, 0x39),
		TokenInserted:    rgb(0x58, 0x75, 0x39),
		TokenDeleted:     rgb(0xc6, 0x43, 0x43),
		TokenInvalid:     rgb(0xc6, 0x43, 0x43),
	},
}

var tokyoNightDark = syntaxPalette{
	background: rgb(0x1a, 0x1b, 0x26),
	surface:    rgb(0x24, 0x28, 0x3b),
	hover:      rgb(0x29, 0x2e, 0x42),
	pressed:    rgb(0x34, 0x3b, 0x58),
	text:       rgb(0xc0, 0xca, 0xf5),
	muted:      rgb(0xa9, 0xb1, 0xd6),
	border:     rgb(0x3b, 0x42, 0x61),
	accent:     rgb(0x7a, 0xa2, 0xf7),
	tokens: [TokenCount]color.RGBA{
		TokenText:        rgb(0xc0, 0xca, 0xf5),
		TokenKeyword:     rgb(0xbb, 0x9a, 0xf7),
		TokenType:        rgb(0x7d, 0xcf, 0xff),
		TokenFunction:    rgb(0x7a, 0xa2, 0xf7),
		TokenVariable:    rgb(0xc0, 0xca, 0xf5),
		TokenProperty:    rgb(0x73, 0xda, 0xca),
		TokenConstant:    rgb(0xff, 0x9e, 0x64),
		TokenNumber:      rgb(0xff, 0x9e, 0x64),
		TokenString:      rgb(0x9e, 0xce, 0x6a),
		TokenEscape:      rgb(0xbb, 0x9a, 0xf7),
		TokenRegexp:      rgb(0xb4, 0xf9, 0xf8),
		TokenComment:     rgb(0x56, 0x5f, 0x89),
		TokenOperator:    rgb(0x89, 0xdd, 0xff),
		TokenPunctuation: rgb(0xa9, 0xb1, 0xd6),
		TokenTag:         rgb(0xf7, 0x76, 0x8e),
		TokenAttribute:   rgb(0x73, 0xda, 0xca),
		TokenMeta:        rgb(0x9d, 0x7c, 0xd8),
		TokenHeading:     rgb(0x7a, 0xa2, 0xf7),
		TokenLink:        rgb(0x2a, 0xc3, 0xde),
		TokenCode:        rgb(0x9e, 0xce, 0x6a),
		TokenInserted:    rgb(0x9e, 0xce, 0x6a),
		TokenDeleted:     rgb(0xf7, 0x76, 0x8e),
		TokenInvalid:     rgb(0xdb, 0x4b, 0x4b),
	},
}

// Dracula Alucard and Dracula Classic.
var draculaLight = syntaxPalette{
	background: rgb(0xff, 0xfb, 0xeb),
	surface:    rgb(0xef, 0xed, 0xdc),
	hover:      rgb(0xec, 0xe9, 0xdf),
	pressed:    rgb(0xe2, 0xde, 0xca),
	text:       rgb(0x1f, 0x1f, 0x1f),
	muted:      rgb(0x6c, 0x66, 0x4b),
	border:     rgb(0xcf, 0xcf, 0xde),
	accent:     rgb(0x64, 0x4a, 0xc9),
	tokens: [TokenCount]color.RGBA{
		TokenText:        rgb(0x1f, 0x1f, 0x1f),
		TokenKeyword:     rgb(0xa3, 0x14, 0x4d),
		TokenType:        rgb(0x03, 0x6a, 0x96),
		TokenFunction:    rgb(0x14, 0x71, 0x0a),
		TokenVariable:    rgb(0x1f, 0x1f, 0x1f),
		TokenProperty:    rgb(0x03, 0x6a, 0x96),
		TokenConstant:    rgb(0x64, 0x4a, 0xc9),
		TokenNumber:      rgb(0xa3, 0x4d, 0x14),
		TokenString:      rgb(0x84, 0x6e, 0x15),
		TokenEscape:      rgb(0xa3, 0x14, 0x4d),
		TokenRegexp:      rgb(0x03, 0x6a, 0x96),
		TokenComment:     rgb(0x6c, 0x66, 0x4b),
		TokenOperator:    rgb(0xa3, 0x14, 0x4d),
		TokenPunctuation: rgb(0x1f, 0x1f, 0x1f),
		TokenTag:         rgb(0xa3, 0x14, 0x4d),
		TokenAttribute:   rgb(0x14, 0x71, 0x0a),
		TokenMeta:        rgb(0x64, 0x4a, 0xc9),
		TokenHeading:     rgb(0x64, 0x4a, 0xc9),
		TokenLink:        rgb(0x03, 0x6a, 0x96),
		TokenCode:        rgb(0x84, 0x6e, 0x15),
		TokenInserted:    rgb(0x14, 0x71, 0x0a),
		TokenDeleted:     rgb(0xcb, 0x3a, 0x2a),
		TokenInvalid:     rgb(0xcb, 0x3a, 0x2a),
	},
}

var draculaDark = syntaxPalette{
	background: rgb(0x28, 0x2a, 0x36),
	surface:    rgb(0x34, 0x37, 0x46),
	hover:      rgb(0x35, 0x37, 0x47),
	pressed:    rgb(0x44, 0x47, 0x5a),
	text:       rgb(0xf8, 0xf8, 0xf2),
	muted:      rgb(0x62, 0x72, 0xa4),
	border:     rgb(0x42, 0x44, 0x50),
	accent:     rgb(0xbd, 0x93, 0xf9),
	tokens: [TokenCount]color.RGBA{
		TokenText:        rgb(0xf8, 0xf8, 0xf2),
		TokenKeyword:     rgb(0xff, 0x79, 0xc6),
		TokenType:        rgb(0x8b, 0xe9, 0xfd),
		TokenFunction:    rgb(0x50, 0xfa, 0x7b),
		TokenVariable:    rgb(0xf8, 0xf8, 0xf2),
		TokenProperty:    rgb(0x8b, 0xe9, 0xfd),
		TokenConstant:    rgb(0xbd, 0x93, 0xf9),
		TokenNumber:      rgb(0xff, 0xb8, 0x6c),
		TokenString:      rgb(0xf1, 0xfa, 0x8c),
		TokenEscape:      rgb(0xff, 0x79, 0xc6),
		TokenRegexp:      rgb(0x8b, 0xe9, 0xfd),
		TokenComment:     rgb(0x62, 0x72, 0xa4),
		TokenOperator:    rgb(0xff, 0x79, 0xc6),
		TokenPunctuation: rgb(0xf8, 0xf8, 0xf2),
		TokenTag:         rgb(0xff, 0x79, 0xc6),
		TokenAttribute:   rgb(0x50, 0xfa, 0x7b),
		TokenMeta:        rgb(0xbd, 0x93, 0xf9),
		TokenHeading:     rgb(0xbd, 0x93, 0xf9),
		TokenLink:        rgb(0x8b, 0xe9, 0xfd),
		TokenCode:        rgb(0xf1, 0xfa, 0x8c),
		TokenInserted:    rgb(0x50, 0xfa, 0x7b),
		TokenDeleted:     rgb(0xff, 0x55, 0x55),
		TokenInvalid:     rgb(0xff, 0x55, 0x55),
	},
}
