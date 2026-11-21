package codeblock

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Named IDE presets pair their source token classes with the matching editor
// face. Empty entries retain the native token style.
type syntaxPalette struct {
	background, surface, hover, pressed ui.Color
	text, muted, border, accent         ui.Color
	tokens                              [editor.TokenInvalid + 1]string
}

var classicDark = syntaxPalette{
	background: ui.Hex("#1e1e1e"),
	surface:    ui.Hex("#252526"),
	hover:      ui.Hex("#333333"),
	pressed:    ui.Hex("#3c3c3c"),
	text:       ui.Hex("#d4d4d4"),
	muted:      ui.Hex("#a3a3a3"),
	border:     ui.Hex("#454545"),
	accent:     ui.Hex("#6cb6ff"),
	tokens: [editor.TokenInvalid + 1]string{
		editor.TokenText:        "#d4d4d4",
		editor.TokenKeyword:     "#c586c0",
		editor.TokenType:        "#4ec9b0",
		editor.TokenFunction:    "#dcdcaa",
		editor.TokenVariable:    "#9cdcfe",
		editor.TokenProperty:    "#9cdcfe",
		editor.TokenConstant:    "#4fc1ff",
		editor.TokenNumber:      "#b5cea8",
		editor.TokenString:      "#ce9178",
		editor.TokenEscape:      "#d7ba7d",
		editor.TokenRegexp:      "#d16969",
		editor.TokenComment:     "#6a9955",
		editor.TokenOperator:    "#d4d4d4",
		editor.TokenPunctuation: "#d4d4d4",
		editor.TokenTag:         "#569cd6",
		editor.TokenAttribute:   "#9cdcfe",
		editor.TokenMeta:        "#c586c0",
		editor.TokenHeading:     "#569cd6",
		editor.TokenLink:        "#6a9fc3",
		editor.TokenCode:        "#ce9178",
		editor.TokenInserted:    "#b5cea8",
		editor.TokenDeleted:     "#f48771",
		editor.TokenInvalid:     "#f48771",
	},
}

var classicLight = syntaxPalette{
	background: ui.Hex("#ffffff"),
	surface:    ui.Hex("#f3f3f3"),
	hover:      ui.Hex("#e8e8e8"),
	pressed:    ui.Hex("#dedede"),
	text:       ui.Hex("#000000"),
	muted:      ui.Hex("#616161"),
	border:     ui.Hex("#cecece"),
	accent:     ui.Hex("#005fb8"),
	tokens: [editor.TokenInvalid + 1]string{
		editor.TokenText:        "#000000",
		editor.TokenKeyword:     "#0000ff",
		editor.TokenType:        "#267f99",
		editor.TokenFunction:    "#795e26",
		editor.TokenVariable:    "#001080",
		editor.TokenProperty:    "#001080",
		editor.TokenConstant:    "#0070c1",
		editor.TokenNumber:      "#098658",
		editor.TokenString:      "#a31515",
		editor.TokenEscape:      "#ee0000",
		editor.TokenRegexp:      "#811f3f",
		editor.TokenComment:     "#008000",
		editor.TokenOperator:    "#000000",
		editor.TokenPunctuation: "#000000",
		editor.TokenTag:         "#800000",
		editor.TokenAttribute:   "#d70000",
		editor.TokenMeta:        "#0000ff",
		editor.TokenHeading:     "#0000ff",
		editor.TokenLink:        "#0451a5",
		editor.TokenCode:        "#a31515",
		editor.TokenInserted:    "#098658",
		editor.TokenDeleted:     "#cd3131",
		editor.TokenInvalid:     "#cd3131",
	},
}

var catppuccinDark = syntaxPalette{
	background: ui.Hex("#1e1e2e"),
	surface:    ui.Hex("#313244"),
	hover:      ui.Hex("#45475a"),
	pressed:    ui.Hex("#585b70"),
	text:       ui.Hex("#cdd6f4"),
	muted:      ui.Hex("#a6adc8"),
	border:     ui.Hex("#45475a"),
	accent:     ui.Hex("#89b4fa"),
	tokens: [editor.TokenInvalid + 1]string{
		editor.TokenText:        "#cdd6f4",
		editor.TokenKeyword:     "#cba6f7",
		editor.TokenType:        "#f9e2af",
		editor.TokenFunction:    "#89b4fa",
		editor.TokenVariable:    "#cdd6f4",
		editor.TokenProperty:    "#b4befe",
		editor.TokenConstant:    "#fab387",
		editor.TokenNumber:      "#fab387",
		editor.TokenString:      "#a6e3a1",
		editor.TokenEscape:      "#f5c2e7",
		editor.TokenRegexp:      "#f5c2e7",
		editor.TokenComment:     "#9399b2",
		editor.TokenOperator:    "#89dceb",
		editor.TokenPunctuation: "#9399b2",
		editor.TokenTag:         "#cba6f7",
		editor.TokenAttribute:   "#f9e2af",
		editor.TokenMeta:        "#fab387",
		editor.TokenHeading:     "#89b4fa",
		editor.TokenLink:        "#74c7ec",
		editor.TokenCode:        "#a6e3a1",
		editor.TokenInserted:    "#a6e3a1",
		editor.TokenDeleted:     "#f38ba8",
		editor.TokenInvalid:     "#f38ba8",
	},
}

var catppuccinLight = syntaxPalette{
	background: ui.Hex("#eff1f5"),
	surface:    ui.Hex("#e6e9ef"),
	hover:      ui.Hex("#dce0e8"),
	pressed:    ui.Hex("#ccd0da"),
	text:       ui.Hex("#4c4f69"),
	muted:      ui.Hex("#6c6f85"),
	border:     ui.Hex("#bcc0cc"),
	accent:     ui.Hex("#1e66f5"),
	tokens: [editor.TokenInvalid + 1]string{
		editor.TokenText:        "#4c4f69",
		editor.TokenKeyword:     "#8839ef",
		editor.TokenType:        "#df8e1d",
		editor.TokenFunction:    "#1e66f5",
		editor.TokenVariable:    "#4c4f69",
		editor.TokenProperty:    "#7287fd",
		editor.TokenConstant:    "#fe640b",
		editor.TokenNumber:      "#fe640b",
		editor.TokenString:      "#40a02b",
		editor.TokenEscape:      "#ea76cb",
		editor.TokenRegexp:      "#ea76cb",
		editor.TokenComment:     "#7c7f93",
		editor.TokenOperator:    "#04a5e5",
		editor.TokenPunctuation: "#7c7f93",
		editor.TokenTag:         "#8839ef",
		editor.TokenAttribute:   "#df8e1d",
		editor.TokenMeta:        "#fe640b",
		editor.TokenHeading:     "#1e66f5",
		editor.TokenLink:        "#209fb5",
		editor.TokenCode:        "#40a02b",
		editor.TokenInserted:    "#40a02b",
		editor.TokenDeleted:     "#d20f39",
		editor.TokenInvalid:     "#d20f39",
	},
}

func syntaxPaletteFor(style CodeStyle, dark bool) *syntaxPalette {
	switch style {
	case CodeStyleClassic:
		if dark {
			return &classicDark
		}
		return &classicLight
	case CodeStyleCatppuccin:
		if dark {
			return &catppuccinDark
		}
		return &catppuccinLight
	default:
		return nil
	}
}

func (p *syntaxPalette) applyFace(face *ui.Theme, highContrast bool) {
	face.Background, face.Surface, face.SurfaceHover, face.SurfacePressed = p.background, p.surface, p.hover, p.pressed
	face.Text, face.TextMuted, face.Border, face.Accent = p.text, p.muted, p.border, p.accent
	face.AccentHover, face.AccentPressed = face.Accent.Mix(face.Text, .1), face.Accent.Mix(face.Text, .2)
	face.AccentText, face.InactiveAccent, face.Focus = ui.Hex("#ffffff"), face.Accent, face.Accent
	face.Selection, face.Scrollbar = face.Accent.Alpha(.25), face.Text.Alpha(.2)
	if highContrast {
		face.Scrollbar = face.TextMuted
	}
	face.Inverse, face.InverseText = ui.Color{}, ui.Color{}
}

func codeThemeFromFace(face *ui.Theme, style CodeStyle) *editor.Theme {
	code := editor.DefaultTheme(face)
	code.Background, code.LineNumber = face.Background, face.TextMuted
	if p := syntaxPaletteFor(style, face.Dark); p != nil {
		for kind, hex := range p.tokens {
			if hex != "" {
				code.Tokens[kind].Color = codeReadable(ui.Hex(hex), code.Background, face.Text)
			}
		}
		return code
	}
	if theme.ModeOf(face) == theme.AppearanceBlack {
		code.ActiveLine = transparentEditorInk()
	}
	if !face.Dark {
		code.Tokens[editor.TokenFunction].Color = ui.Hex("#7842cc")
		code.Tokens[editor.TokenMeta].Color = ui.Hex("#7842cc")
		code.Tokens[editor.TokenComment].Color = ui.Hex("#626b75")
		code.Tokens[editor.TokenInvalid].Color = ui.Hex("#c8202b")
	}
	return code
}

// MyGo treats an all-zero color as a request for the default editor ink.
func transparentEditorInk() ui.Color { return ui.Color{R: 1} }

func codeReadable(color, background, ink ui.Color) ui.Color {
	for range 24 {
		if theme.ContrastRatio(color, background) >= theme.ContrastNormalText {
			break
		}
		color = color.Mix(ink, .08)
	}
	return color
}
