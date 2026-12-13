package filetree

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// Keep the spring local to the mounted glyph. TreeBase owns the hit area,
// keyboard actions and expanded state, which change independently of paint.
func (rt *treeRuntime) mountDisclosure(row ui.TreeRow) {
	glyph := ui.Box().Style(s.Width(14), s.Height(14)).AccessHidden(true)
	visible := glyph.InView(ui.InViewOptions{})
	target := func() float32 {
		if row.Expanded() {
			return 1
		}
		return 0
	}
	turn := ui.NewAnimated(ui.Untrack(target), motion.DisclosureTurnSpring())

	type state struct {
		owner  uint64
		reveal uint64
		value  float32
		active bool
	}
	readers.WatchSnapshot(func() state {
		return state{
			owner:  rt.ownerGen.Get(),
			reveal: rt.readRevealSeq(),
			value:  target(),
			active: visible.Get() && rt.availableMemo.Get() && rt.winActive.Get() && !rt.reduced.Get(),
		}
	}, func(next, prev state) {
		// An explicit reveal without a highlight must leave no animation pending.
		silent := next.reveal != 0 && next.reveal != prev.reveal && !rt.readRevealHighlight()
		if next.active && prev.active && next.owner == prev.owner && !silent && !rt.probe.IsDisabledSync() {
			if next.value != prev.value {
				turn.Set(next.value)
			}
			return
		}
		if turn.Target() != next.value || !turn.Settled() {
			turn.Jump(next.value)
			turn.Stop() // Discard velocity from successive jumps while hidden.
		}
	})

	// Repaint only the glyph. A painter transform keeps the row and its
	// visibility bounds fixed throughout the turn.
	ui.Effect(func() {
		_ = turn.Get()
		_ = rt.rtlReader.Get()
		_ = rt.tokens()
		glyph.Repaint()
	})
	glyph.Draw(func(p *ui.Painter, bounds ui.Rect) {
		ink := paintutil.PaintTokens(rt.probe.Tokens().Peek(), p.Theme()).Text.Muted
		amount := turn.Peek()
		if p.Disabled() {
			amount = turn.Target()
		}
		if amount == 1 {
			p.Icon(icons.ChevronDown(), bounds, ink)
			return
		}
		icon, angle := icons.ChevronRight(), 90*amount
		if rt.rtlReader.Peek() {
			icon, angle = icons.ChevronLeft(), -angle
		}
		if angle == 0 {
			p.Icon(icon, bounds, ink)
			return
		}
		p.Transform(ui.Rotation(angle).Around(bounds.X+bounds.W/2, bounds.Y+bounds.H/2), func() {
			p.Icon(icon, bounds, ink)
		})
	})
}
