package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func combineReduce(readReduce func() bool) *ui.Memo[bool] {
	red := motion.Reduced(readReduce)
	return ui.NewMemo(red.Get)
}

func paintTokens(p *ui.Painter, fallback ui.Reader[*theme.Tokens]) *theme.Tokens {
	if pt := p.Theme(); pt != nil {
		return theme.TokensPtrFor(pt)
	}
	if fallback != nil {
		return fallback.Peek()
	}
	return theme.TokensPtrFor(theme.Theme(false))
}

func resolveColor(p *ui.Painter, col s.Color) s.Color {
	if pt := p.Theme(); pt != nil {
		return pt.Resolve(col)
	}
	return col
}
