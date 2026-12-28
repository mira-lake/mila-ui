package tabs

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// One spring drives both ends of the underline. Only a moving underline
// belongs to the list, above all card faces and inside the scrolling clip.
// At rest the tab paints it, so it follows the tab through a reorder.
type tabIndicator struct {
	progress  *ui.Animated
	gate      *overlay.AvailabilityGate
	id        string
	from      ui.Rect
	current   ui.Rect
	viewportW float32
	snap      bool
}

func indicatorRect(tab ui.Rect, inset float32) ui.Rect {
	return ui.Rect{
		X: tab.X + inset,
		Y: tab.Y + tab.H - 2,
		W: max(float32(0), tab.W-2*inset),
		H: 2,
	}
}

func (st *tabsState) markColor(p *ui.Painter, disabled bool) s.Color {
	tok := paintutil.PaintTokens(st.tokens.Peek(), p.Theme())
	if disabled {
		return paintutil.Color(p.Theme(), tok.Disabled.Icon)
	}
	accent := paintutil.Color(p.Theme(), st.accent)
	return paintutil.Color(p.Theme(), tabMarkColor(tok, accent))
}

// The semibold label can resize the list and shift its left edge in RTL.
// Anchor the start in the viewport and measure the destination after layout.
func (st *tabsState) indicatorBounds(id string, vp ui.Rect) (ui.Rect, bool) {
	row := st.rowByID(id)
	if row == nil || !row.tab.Valid() || (row.animX != nil && row.animX.Peek() != 0) || (row.animY != nil && row.animY.Peek() != 0) {
		return ui.Rect{}, false
	}
	r := indicatorRect(row.tab.LayoutBounds(), row.layout.Peek().UnderlineInset)
	r.X -= vp.X
	r.Y -= vp.Y
	return r, r.W > 0 && r.X >= 0 && r.X+r.W <= vp.W
}

func (st *tabsState) startIndicator(id string) {
	m := &st.indicator
	if m.progress == nil || (st.variant != Line && st.variant != Card) || !m.gate.Peek().InView ||
		!st.drag.isMotionAllowed(st) || st.drag.hasActiveWork(st) {
		return
	}
	vp := st.scrollEl.LayoutBounds()
	from, shown := st.indicatorBounds(st.activeIDPeek(), vp)
	if m.id != "" {
		from = m.current
	}
	to, visible := st.indicatorBounds(id, vp)
	if !shown || !visible || from == to {
		st.stopIndicator()
		return
	}
	m.from, m.current = from, from
	m.viewportW, m.snap = vp.W, false
	m.progress.Jump(0)
	m.progress.Set(1)
	if !m.progress.Settled() {
		m.id = id
		st.listEl.Repaint()
	}
}

func (st *tabsState) stopIndicator() {
	m := &st.indicator
	if m.id == "" {
		return
	}
	id := m.id
	m.id = ""
	m.progress.Stop()
	if row := st.rowByID(id); row != nil && row.tab.Valid() {
		row.tab.Repaint()
	}
	if st.listEl.Valid() {
		st.listEl.Repaint()
	}
}

func (st *tabsState) attachIndicator(list ui.Element) {
	if st.variant != Line && st.variant != Card {
		return
	}
	m := &st.indicator
	m.progress = ui.NewAnimated(1, ui.Animation{Spring: ui.SpringOptions{
		Duration: theme.DurationNormal, Bounce: .12,
	}})
	ui.OnCleanup(func() { *m = tabIndicator{} })

	readers.WatchUint64(func() uint64 {
		bits := uint64(math.Float32bits(m.progress.Get())) << 1
		if m.progress.Settled() {
			bits |= 1
		}
		return bits
	}, func(next, _ uint64) {
		if m.id == "" {
			return
		}
		if next&1 != 0 || m.snap {
			st.stopIndicator()
		} else if list.Valid() {
			list.Repaint()
		}
	})

	m.gate = overlay.TrackAvailability(list, nil, nil)
	readers.WatchChange(func() any {
		var dragID string
		if st.drag.activeIDSig != nil {
			dragID = st.drag.activeIDSig.Get()
		}
		return struct {
			inView bool
			dragID string
		}{
			inView: m.gate.Get().InView,
			dragID: dragID,
		}
	}, func() { st.stopIndicator() })

	list.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !st.alive || m.id == "" || !st.scrollEl.Valid() || !list.Valid() {
			return
		}
		vp := st.scrollEl.LayoutBounds()
		target, visible := st.indicatorBounds(m.id, vp)
		lb := list.LayoutBounds()
		x, y := r.X+(vp.X-lb.X), r.Y+(vp.Y-lb.Y)
		dest := target
		dest.X += x
		dest.Y += y

		// Draw the endpoint immediately on a cutoff. The spring's next tick
		// stops it outside paint, using only the latest sample.
		m.snap = !visible || vp.W != m.viewportW || p.Disabled() || p.ReduceMotion() ||
			!paintutil.VisibleOverlap(dest, p.Visible())
		if !m.snap {
			t := m.progress.Peek()
			target.X = m.from.X + (target.X-m.from.X)*t
			target.W = m.from.W + (target.W-m.from.W)*t
		}
		m.current = target
		target.X += x
		target.Y += y
		p.Fill(target, st.markColor(p, p.Disabled()), 1)
	})
}
