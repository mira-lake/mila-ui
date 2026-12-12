package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveTokensColor(tok *theme.Tokens, c s.Color) s.Color {
	if tok != nil && tok.Native != nil && c.Themed() {
		return tok.Native.Resolve(c)
	}
	return c
}

func nativeThemeSpace(tok *theme.Tokens, n float32) float32 {
	if tok != nil && tok.Native != nil {
		return tok.Native.Space(n)
	}
	return n * 4
}

func resolveFontFamily(tok *theme.Tokens, mono bool) string {
	if mono {
		if tok != nil {
			return tok.Typography.MonoFont
		}
		return ""
	}
	if tok != nil && tok.Native != nil {
		return tok.Native.Font
	}
	return ""
}
