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

	readers.WatchUint64(func() uint64 {
		var bits uint64
		if row.Expanded() {
			bits |= 1
		}
		active := visible.Get() && rt.availableMemo.Get() && rt.winActive.Get() && !rt.reduced.Get()
		if active {
			bits |= 2
		}
		if st := rt.st; st != nil {
			_ = st.ensureRev().Get()
			bits |= (st.locateSeq & 0xFFFFFFFF) << 2
		}
		bits |= (rt.modelIDSig.Get() & 0x3FFFFFFF) << 34
		return bits
	}, func(next, prev uint64) {
		val := float32(next & 1)
		prevVal := float32(prev & 1)
		active := next&2 != 0
		prevActive := prev&2 != 0
		seq := (next >> 2) & 0xFFFFFFFF
		prevSeq := (prev >> 2) & 0xFFFFFFFF
		modelID := next >> 34
		prevModelID := prev >> 34
		silent := seq != 0 && seq != prevSeq && (rt.st == nil || !rt.st.locateHighlight)
		sameModel := modelID == prevModelID

		if active && prevActive && sameModel && !silent && !rt.isDisabledSync() {
			if val != prevVal {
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
