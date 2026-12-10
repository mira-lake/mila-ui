package codeblock

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	face.Selection = theme.WithAlpha8(face.Accent, editorSelectionAlpha)
	face.Scrollbar = theme.WithAlpha8(face.Text, editorScrollbarAlpha)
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
	code.Background = face.Background

	if p := syntaxPaletteFor(style, face.Dark); p != nil {
		for kind, ink := range p.tokens {
			if ink != (ui.Color{}) {
				code.Tokens[kind].Color = ink
			}
		}
	} else if !face.Dark {
		code.Tokens[editor.TokenFunction].Color = lightSymbolInk
		code.Tokens[editor.TokenMeta].Color = lightSymbolInk
		code.Tokens[editor.TokenComment].Color = lightCommentInk
		code.Tokens[editor.TokenInvalid].Color = lightInvalidInk
	} else if theme.TraitsFor(theme.ModeOf(face), false).FlatRestingSurfaces {
		code.ActiveLine = code.Background.Mix(face.Text, 0.08)
		code.Cursor = face.Focus
	}
	activeBg := theme.Composite(code.ActiveLine, code.Background)
	// Keep a little headroom for highlighting and 8-bit compositing.
	const syntaxContrast = theme.ContrastNormalText + 0.45
	fit := func(ink ui.Color) ui.Color {
		bg := code.Background
		if theme.ContrastRatio(ink, activeBg) < theme.ContrastRatio(ink, bg) {
			bg = activeBg
		}
		return paintutil.FitInk(ink, bg, syntaxContrast, face.Text)
	}
	code.Cursor = paintutil.FitInk(code.Cursor, activeBg, theme.ContrastNormalText, face.Text)
	code.LineNumber = fit(codeReadable(face.TextMuted, code.Background, face.Text))
	code.Text = fit(code.Text)
	for kind, token := range code.Tokens {
		if token.Color.A != 0 {
			code.Tokens[kind].Color = fit(token.Color)
		}
	}
	return code
}

// MyGo treats an all-zero color as a request for the default editor ink.
func transparentEditorInk() ui.Color { return transparentEditorInkColor }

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
	return theme.ContrastInk(background, whiteInk, blackInk)
}
