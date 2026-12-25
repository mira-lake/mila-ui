package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func applyTopHairline(owner ui.Element, tokens ui.Reader[*theme.Tokens]) {
	if !owner.Valid() {
		return
	}
	owner.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		col := paintutil.PainterColor(p, tok, tok.Border.Subtle)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, col, 0)
	})
}

func bindTokenRepaint(el ui.Element, alive *bool, tokens ui.Reader[*theme.Tokens]) {
	initialized := false
	readers.WatchUint64(func() uint64 {
		return paintutil.TokenStamp(tokens.Get())
	}, func(_, _ uint64) {
		if initialized && *alive && el.Valid() {
			el.Repaint()
		}
		initialized = true
	})
	ui.OnCleanup(func() { el = ui.Element{} })
}
