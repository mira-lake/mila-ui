package working

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type workingFaceTransition struct {
	ready                   bool
	mode                    theme.AppearanceMode
	from, target, displayed workingFacePalette
	started                 time.Time
}

// Retarget from the last presented colors, including when a palette changes
// in the middle of a fade. The dot shares the parent's paint sample.
func (f *workingFaceTransition) sample(now time.Time, mode theme.AppearanceMode, target workingFacePalette, animate bool) {
	switch {
	case !animate || !f.ready || f.mode != mode:
		f.ready, f.mode = true, mode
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

func (f *workingFaceTransition) paint(p *ui.Painter, r ui.Rect, tok *theme.Tokens, b barState, allowed bool) paintRate {
	f.sample(p.Now(), tok.Mode, workingFacePaletteFor(tok, b.kind), allowed && !b.reduced && !b.minimal)
	if b.minimal {
		return quiet
	}
	draw := func() {
		radius := tok.Radius.Card
		box := r
		if b.docked {
			box.H += radius + 1
		}
		p.Fill(box, f.displayed.surface, radius)
		p.Border(box, f.displayed.border, 1, radius)
	}
	if b.docked {
		p.Clip(r, 0, draw)
	} else {
		draw()
	}
	if tok.Mode == theme.AppearanceDark && f.displayed.sheen > 0 && r.W > 20 {
		p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + 1, W: r.W - 16, H: 1}, tok.Border.Hairline.Alpha(f.displayed.sheen), 0)
	}
	if f.from != f.target {
		return interactive
	}
	return quiet
}
