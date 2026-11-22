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

// GitHub Light and Dark Default.
var githubLight = syntaxPalette{
	background: ui.Hex("#ffffff"),
	surface:    ui.Hex("#f6f8fa"),
	hover:      ui.Hex("#eaeef2"),
	pressed:    ui.Hex("#d8dee4"),
	text:       ui.Hex("#1f2328"),
	muted:      ui.Hex("#656d76"),
	border:     ui.Hex("#d0d7de"),
	accent:     ui.Hex("#0969da"),
	tokens: [editor.TokenInvalid + 1]string{
		editor.TokenText:        "#1f2328",
		editor.TokenKeyword:     "#cf222e",
		editor.TokenType:        "#953800",
		editor.TokenFunction:    "#8250df",
		editor.TokenVariable:    "#953800",
		editor.TokenProperty:    "#0550ae",
		editor.TokenConstant:    "#0550ae",
		editor.TokenNumber:      "#0550ae",
		editor.TokenString:      "#0a3069",
		editor.TokenEscape:      "#0550ae",
		editor.TokenRegexp:      "#116329",
		editor.TokenComment:     "#6e7781",
		editor.TokenOperator:    "#cf222e",
		editor.TokenPunctuation: "#1f2328",
		editor.TokenTag:         "#116329",
		editor.TokenAttribute:   "#0550ae",
		editor.TokenMeta:        "#8250df",
		editor.TokenHeading:     "#0550ae",
		editor.TokenLink:        "#0a3069",
		editor.TokenCode:        "#0a3069",
		editor.TokenInserted:    "#116329",
		editor.TokenDeleted:     "#82071e",
		editor.TokenInvalid:     "#d1242f",
	},
}

var githubDark = syntaxPalette{
	background: ui.Hex("#0d1117"),
	surface:    ui.Hex("#161b22"),
	hover:      ui.Hex("#21262d"),
	pressed:    ui.Hex("#30363d"),
	text:       ui.Hex("#e6edf3"),
	muted:      ui.Hex("#7d8590"),
	border:     ui.Hex("#30363d"),
	accent:     ui.Hex("#2f81f7"),
	tokens: [editor.TokenInvalid + 1]string{
		editor.TokenText:        "#e6edf3",
		editor.TokenKeyword:     "#ff7b72",
		editor.TokenType:        "#ffa657",
		editor.TokenFunction:    "#d2a8ff",
		editor.TokenVariable:    "#ffa657",
		editor.TokenProperty:    "#79c0ff",
		editor.TokenConstant:    "#79c0ff",
		editor.TokenNumber:      "#79c0ff",
		editor.TokenString:      "#a5d6ff",
		editor.TokenEscape:      "#79c0ff",
		editor.TokenRegexp:      "#7ee787",
		editor.TokenComment:     "#8b949e",
		editor.TokenOperator:    "#ff7b72",
		editor.TokenPunctuation: "#e6edf3",
		editor.TokenTag:         "#7ee787",
		editor.TokenAttribute:   "#79c0ff",
		editor.TokenMeta:        "#d2a8ff",
		editor.TokenHeading:     "#79c0ff",
		editor.TokenLink:        "#a5d6ff",
		editor.TokenCode:        "#a5d6ff",
		editor.TokenInserted:    "#7ee787",
		editor.TokenDeleted:     "#ffa198",
		editor.TokenInvalid:     "#f85149",
	},
}

// Tokyo Night Day and Night.
var tokyoNightLight = syntaxPalette{
	background: ui.Hex("#e1e2e7"),
	surface:    ui.Hex("#d0d5e3"),
	hover:      ui.Hex("#c4c8da"),
	pressed:    ui.Hex("#b7c1e3"),
	text:       ui.Hex("#3760bf"),
	muted:      ui.Hex("#6172b0"),
	border:     ui.Hex("#a8aecb"),
	accent:     ui.Hex("#2e7de9"),
	tokens: [editor.TokenInvalid + 1]string{
		editor.TokenText:        "#3760bf",
		editor.TokenKeyword:     "#9854f1",
		editor.TokenType:        "#007197",
		editor.TokenFunction:    "#2e7de9",
		editor.TokenVariable:    "#3760bf",
		editor.TokenProperty:    "#387068",
		editor.TokenConstant:    "#b15c00",
		editor.TokenNumber:      "#b15c00",
		editor.TokenString:      "#587539",
		editor.TokenEscape:      "#118c74",
		editor.TokenRegexp:      "#006a83",
		editor.TokenComment:     "#848cb5",
		editor.TokenOperator:    "#188092",
		editor.TokenPunctuation: "#3760bf",
		editor.TokenTag:         "#f52a65",
		editor.TokenAttribute:   "#387068",
		editor.TokenMeta:        "#7847bd",
		editor.TokenHeading:     "#2e7de9",
		editor.TokenLink:        "#006a83",
		editor.TokenCode:        "#587539",
		editor.TokenInserted:    "#587539",
		editor.TokenDeleted:     "#c64343",
		editor.TokenInvalid:     "#c64343",
	},
}

var tokyoNightDark = syntaxPalette{
	background: ui.Hex("#1a1b26"),
	surface:    ui.Hex("#24283b"),
	hover:      ui.Hex("#292e42"),
	pressed:    ui.Hex("#343b58"),
	text:       ui.Hex("#c0caf5"),
	muted:      ui.Hex("#a9b1d6"),
	border:     ui.Hex("#3b4261"),
	accent:     ui.Hex("#7aa2f7"),
	tokens: [editor.TokenInvalid + 1]string{
		editor.TokenText:        "#c0caf5",
		editor.TokenKeyword:     "#bb9af7",
		editor.TokenType:        "#7dcfff",
		editor.TokenFunction:    "#7aa2f7",
		editor.TokenVariable:    "#c0caf5",
		editor.TokenProperty:    "#73daca",
		editor.TokenConstant:    "#ff9e64",
		editor.TokenNumber:      "#ff9e64",
		editor.TokenString:      "#9ece6a",
		editor.TokenEscape:      "#bb9af7",
		editor.TokenRegexp:      "#b4f9f8",
		editor.TokenComment:     "#565f89",
		editor.TokenOperator:    "#89ddff",
		editor.TokenPunctuation: "#a9b1d6",
		editor.TokenTag:         "#f7768e",
		editor.TokenAttribute:   "#73daca",
		editor.TokenMeta:        "#9d7cd8",
		editor.TokenHeading:     "#7aa2f7",
		editor.TokenLink:        "#2ac3de",
		editor.TokenCode:        "#9ece6a",
		editor.TokenInserted:    "#9ece6a",
		editor.TokenDeleted:     "#f7768e",
		editor.TokenInvalid:     "#db4b4b",
	},
}

// Dracula Alucard and Dracula Classic.
var draculaLight = syntaxPalette{
	background: ui.Hex("#fffbeb"),
	surface:    ui.Hex("#efeddc"),
	hover:      ui.Hex("#ece9df"),
	pressed:    ui.Hex("#e2deca"),
	text:       ui.Hex("#1f1f1f"),
	muted:      ui.Hex("#6c664b"),
	border:     ui.Hex("#cfcfde"),
	accent:     ui.Hex("#644ac9"),
	tokens: [editor.TokenInvalid + 1]string{
		editor.TokenText:        "#1f1f1f",
		editor.TokenKeyword:     "#a3144d",
		editor.TokenType:        "#036a96",
		editor.TokenFunction:    "#14710a",
		editor.TokenVariable:    "#1f1f1f",
		editor.TokenProperty:    "#036a96",
		editor.TokenConstant:    "#644ac9",
		editor.TokenNumber:      "#a34d14",
		editor.TokenString:      "#846e15",
		editor.TokenEscape:      "#a3144d",
		editor.TokenRegexp:      "#036a96",
		editor.TokenComment:     "#6c664b",
		editor.TokenOperator:    "#a3144d",
		editor.TokenPunctuation: "#1f1f1f",
		editor.TokenTag:         "#a3144d",
		editor.TokenAttribute:   "#14710a",
		editor.TokenMeta:        "#644ac9",
		editor.TokenHeading:     "#644ac9",
		editor.TokenLink:        "#036a96",
		editor.TokenCode:        "#846e15",
		editor.TokenInserted:    "#14710a",
		editor.TokenDeleted:     "#cb3a2a",
		editor.TokenInvalid:     "#cb3a2a",
	},
}

var draculaDark = syntaxPalette{
	background: ui.Hex("#282a36"),
	surface:    ui.Hex("#343746"),
	hover:      ui.Hex("#353747"),
	pressed:    ui.Hex("#44475a"),
	text:       ui.Hex("#f8f8f2"),
	muted:      ui.Hex("#6272a4"),
	border:     ui.Hex("#424450"),
	accent:     ui.Hex("#bd93f9"),
	tokens: [editor.TokenInvalid + 1]string{
		editor.TokenText:        "#f8f8f2",
		editor.TokenKeyword:     "#ff79c6",
		editor.TokenType:        "#8be9fd",
		editor.TokenFunction:    "#50fa7b",
		editor.TokenVariable:    "#f8f8f2",
		editor.TokenProperty:    "#8be9fd",
		editor.TokenConstant:    "#bd93f9",
		editor.TokenNumber:      "#ffb86c",
		editor.TokenString:      "#f1fa8c",
		editor.TokenEscape:      "#ff79c6",
		editor.TokenRegexp:      "#8be9fd",
		editor.TokenComment:     "#6272a4",
		editor.TokenOperator:    "#ff79c6",
		editor.TokenPunctuation: "#f8f8f2",
		editor.TokenTag:         "#ff79c6",
		editor.TokenAttribute:   "#50fa7b",
		editor.TokenMeta:        "#bd93f9",
		editor.TokenHeading:     "#bd93f9",
		editor.TokenLink:        "#8be9fd",
		editor.TokenCode:        "#f1fa8c",
		editor.TokenInserted:    "#50fa7b",
		editor.TokenDeleted:     "#ff5555",
		editor.TokenInvalid:     "#ff5555",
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
	case CodeStyleGitHub:
		if dark {
			return &githubDark
		}
		return &githubLight
	case CodeStyleTokyoNight:
		if dark {
			return &tokyoNightDark
		}
		return &tokyoNightLight
	case CodeStyleDracula:
		if dark {
			return &draculaDark
		}
		return &draculaLight
	default:
		return nil
	}
}

func (p *syntaxPalette) applyFace(face *ui.Theme) {
	face.Background, face.Surface, face.SurfaceHover, face.SurfacePressed = p.background, p.surface, p.hover, p.pressed
	face.Text, face.TextMuted, face.Border, face.Accent = p.text, p.muted, p.border, p.accent
	applyCodeChromeInk(face)
	face.Focus = face.Accent
	face.Selection = face.Accent.Alpha(.25)
	face.Scrollbar = face.Text.Alpha(.2)
	face.Inverse, face.InverseText = ui.Color{}, ui.Color{}
}

func applyCodeChromeInk(face *ui.Theme) {
	// Pressed surfaces are closest to the foreground luminance in each preset.
	background := face.SurfacePressed
	face.Text = codeReadable(face.Text, background, codeContrastInk(background))
	face.TextMuted = codeReadable(face.TextMuted, background, face.Text)
	face.Accent = codeReadable(face.Accent, background, face.Text)
	face.AccentHover, face.AccentPressed = face.Accent.Mix(face.Text, .1), face.Accent.Mix(face.Text, .2)
	face.AccentText = codeContrastInk(face.Accent)
	face.InactiveAccent = face.Accent
}

func applyHighContrastFace(face *ui.Theme) {
	background := face.SurfacePressed
	face.Danger = codeReadable(face.Danger, background, face.Text)
	face.Warning = codeReadable(face.Warning, background, face.Text)
	face.Success = codeReadable(face.Success, background, face.Text)
	face.Focus = codeReadable(face.Focus, background, face.Text)
	if theme.ContrastRatio(face.Border, background) < theme.ContrastNonText {
		face.Border = face.TextMuted
	}
	face.Scrollbar = face.TextMuted
}

func codeThemeFromFace(face *ui.Theme, style CodeStyle) *editor.Theme {
	code := editor.DefaultTheme(face)
	code.Background, code.LineNumber = face.Background, face.TextMuted
	if p := syntaxPaletteFor(style, face.Dark); p != nil {
		for kind, hex := range p.tokens {
			if hex != "" {
				code.Tokens[kind].Color = ui.Hex(hex)
			}
		}
	} else if !face.Dark {
		code.Tokens[editor.TokenFunction].Color = ui.Hex("#7842cc")
		code.Tokens[editor.TokenMeta].Color = ui.Hex("#7842cc")
		code.Tokens[editor.TokenComment].Color = ui.Hex("#626b75")
		code.Tokens[editor.TokenInvalid].Color = ui.Hex("#c8202b")
	} else if theme.ModeOf(face) == theme.AppearanceBlack {
		code.ActiveLine = transparentEditorInk()
	}
	for kind, token := range code.Tokens {
		if token.Color.A != 0 {
			code.Tokens[kind].Color = codeReadable(token.Color, code.Background, face.Text)
		}
	}
	return code
}

// MyGo treats an all-zero color as a request for the default editor ink.
func transparentEditorInk() ui.Color { return ui.Color{R: 1} }

func codeReadable(color, background, ink ui.Color) ui.Color {
	for range 25 {
		if theme.ContrastRatio(color, background) >= theme.ContrastNormalText {
			return color
		}
		color = color.Mix(ink, .08)
	}
	if theme.ContrastRatio(ink, background) >= theme.ContrastNormalText {
		return ink
	}
	return codeContrastInk(background)
}

func codeContrastInk(background ui.Color) ui.Color {
	return theme.ContrastInk(background, ui.Hex("#ffffff"), ui.Hex("#000000"))
}
