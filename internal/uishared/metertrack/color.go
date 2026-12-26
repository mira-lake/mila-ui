package metertrack

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func UsageColor(accent theme.AccentTokens, index int) s.Color {
	colors := UsageColors(accent)
	return colors[metercore.ColorSlotIndex(index, len(colors))]
}

func UsageColors(accent theme.AccentTokens) [7]s.Color {
	return [...]s.Color{accent.Brand.Mark, accent.Amber.Mark, accent.Blue.Mark, accent.Green.Mark, accent.Purple.Mark, accent.Teal.Mark, accent.Indigo.Mark}
}

func ResolveTokens(tok *theme.Tokens) *theme.Tokens {
	if tok != nil {
		return tok
	}
	if mount.CurrentOrNil() != nil {
		return theme.TokensOf().Peek()
	}
	return theme.TokensPtrFor(nil)
}
