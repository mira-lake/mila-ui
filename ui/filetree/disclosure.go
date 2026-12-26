package filetree

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

	// Share the scalar watcher across rows. The low two bits are flags,
	// followed by the locate sequence and the model generation.
	const (
		openFlag    uint64 = 1
		activeFlag  uint64 = 2
		locateShift        = 2
		modelShift         = 34
		locateMask  uint64 = (1 << 32) - 1
	)
	readers.WatchUint64(func() uint64 {
		_ = rt.st.ensureRev().Get()
		bits := rt.modelIDSig.Get()<<modelShift | (rt.st.locateSeq&locateMask)<<locateShift
		if row.Expanded() {
			bits |= openFlag
		}
		if visible.Get() && rt.availableMemo.Get() && rt.winActive.Get() && !rt.reduced.Get() {
			bits |= activeFlag
		}
		return bits
	}, func(next, prev uint64) {
		seq := next >> locateShift & locateMask
		silent := seq != 0 && seq != prev>>locateShift&locateMask && !rt.st.locateHighlight
		sameModel := next>>modelShift == prev>>modelShift
		val := float32(next & openFlag)
		if next&prev&activeFlag != 0 && sameModel && !silent && !rt.isDisabledSync() {
			if next&openFlag != prev&openFlag {
				turn.Set(val)
			}
			return
		}
		paintutil.Snap(turn, val)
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
		ink := paintutil.PaintTokens(rt.tokensReader.Peek(), p.Theme()).Text.Muted
		amount := turn.Peek()
		if p.Disabled() {
			amount = turn.Target()
		}
		paintutil.PaintDisclosureChevron(p, bounds, amount, rt.rtlReader.Peek(), ink)
	})
}
