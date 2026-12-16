package working

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type workingFaceTransition struct {
	ready                   bool
	polarity                uint8
	from, target, displayed workingFacePalette
	started                 time.Time
}

func surfacePolarity(tok *theme.Tokens) uint8 {
	if tok.Surface.Canvas.R == 0 && tok.Surface.Canvas.G == 0 && tok.Surface.Canvas.B == 0 {
		return 2
	}
	if isDarkSurface(tok) {
		return 1
	}
	return 0
}

// Retarget from the last presented colors, including when a palette changes
// in the middle of a fade. The dot shares the parent's paint sample.
func (f *workingFaceTransition) sample(now time.Time, polarity uint8, target workingFacePalette, animate bool) {
	switch {
	case !animate || !f.ready || f.polarity != polarity:
		f.ready, f.polarity = true, polarity
		f.from, f.target, f.displayed = target, target, target
	case f.target != target:
		f.from, f.target, f.started = f.displayed, target, now
	case f.from != f.target:
		const duration = 300 * time.Millisecond
		if elapsed := now.Sub(f.started); elapsed >= 0 && elapsed < duration {
			f.displayed = f.from.mix(f.target, ui.EaseOut(float32(elapsed)/float32(duration)))
		} else {
			f.from, f.displayed = f.target, f.target
		}
	}
}

func (f *workingFaceTransition) paint(p *ui.Painter, r ui.Rect, tok *theme.Tokens, b *barState, docked, minimal, allowed bool) paintRate {
	f.sample(p.Now(), surfacePolarity(tok), workingFacePaletteFor(tok, b.kind), allowed && !minimal)
	if minimal {
		return quiet
	}
	radius := tok.Radius.Card
	draw := func() {
		box := r
		if docked {
			box.H += radius + 1
		}
		p.Fill(box, f.displayed.surface, radius)
		p.Border(box, f.displayed.border, 1, radius)
	}
	if docked {
		p.Clip(r, 0, draw)
	} else {
		draw()
	}
	if tok.Border.TopHighlight.A > 0 && f.displayed.sheen > 0 && r.W > 20 {
		p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + 1, W: r.W - 16, H: 1}, tok.Border.Hairline.Alpha(f.displayed.sheen), 0)
	}
	if f.from != f.target {
		return interactive
	}
	return quiet
}
