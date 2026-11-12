package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// CodeTheme is the shared code palette for code displays and consumers of the
// native editor. It follows MyGo's GitHub token colors and Mila's code surface,
// text, selection and focus roles. The returned theme belongs to the caller.
func CodeTheme(t *ui.Theme) *editor.Theme {
	code := editor.DefaultTheme(t)
	code.Background = Colors(t.Dark).Inset
	code.LineNumber = t.TextMuted
	if !t.Dark {
		// Keep small code text legible on the warmer inset surface.
		code.Tokens[editor.TokenFunction].Color = ui.Hex("#7842cc")
		code.Tokens[editor.TokenMeta].Color = ui.Hex("#7842cc")
		code.Tokens[editor.TokenComment].Color = ui.Hex("#626b75")
		code.Tokens[editor.TokenInvalid].Color = ui.Hex("#c8202b")
	}
	return code
}

type codeThemeKey struct {
	dark                                               bool
	background, text, muted, border, accent, selection ui.Color
}

func codeThemeInputs(t *ui.Theme) codeThemeKey {
	return codeThemeKey{t.Dark, t.Background, t.Text, t.TextMuted, t.Border, t.Accent, t.Selection}
}

func (s *CodeBlockState) codeTheme(t *ui.Theme) *editor.Theme {
	key := codeThemeInputs(t)
	if s.theme == nil || s.themeKey != key {
		s.themeKey, s.theme = key, CodeTheme(t)
	}
	return s.theme
}
