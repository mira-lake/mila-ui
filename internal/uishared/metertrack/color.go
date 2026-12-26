package metertrack

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

// Ink resolves symbolic colors before deciding whether the override is visible.
func Ink(p *ui.Painter, tok *theme.Tokens, raw, fallback s.Color) s.Color {
	ink := paintutil.PainterColor(p, tok, raw)
	if !ink.IsSet() || ink.A == 0 {
		return fallback
	}
	return ink
}

// UsageInk keeps the override and its default together until the current
// subtree theme is available to the painter.
type UsageInk struct {
	Raw  s.Color
	Kind metercore.ItemKind
	Slot int
}

func (ink UsageInk) resolve(p *ui.Painter, tok *theme.Tokens) s.Color {
	switch ink.Kind {
	case metercore.ItemFree:
		return EmptyColor(*tok, false)
	case metercore.ItemUsed:
		return Ink(p, tok, ink.Raw, tok.Accent.Blue.Mark)
	default:
		return Ink(p, tok, ink.Raw, UsageColor(tok.Accent, ink.Slot))
	}
}
