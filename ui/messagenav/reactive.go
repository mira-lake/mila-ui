package messagenav

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func styleFloatingCard(panel ui.Element, tokens ui.Reader[*theme.Tokens], compact bool) {
	panel.MaterialFunc(func() ui.Material {
		return tokens.Get().FloatingMaterial()
	})
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		attrs := []s.Attr{tok.FloatingStyle()}
		if compact && !tok.Traits.SuppressShadows {
			attrs = append(attrs, tok.Shadow.Card.Attr())
		}
		if tok.HighContrast && !tok.Traits.StrokeElevation {
			attrs = append(attrs, s.BorderColor(tok.Border.Control))
		}
		return s.Of(attrs...)
	}))
}
