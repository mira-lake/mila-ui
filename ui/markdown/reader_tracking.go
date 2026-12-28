package markdown

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// readerGeometryTracker owns committed outline/focus-rail geometry metrics and
// narrow deferred sync callbacks without referencing readerBodyMount.
type readerGeometryTracker struct {
	c              *ui.Context
	st             *State
	gate           *readerOwnerGate
	winHidden      ui.Reader[bool]
	routeHidden    func() bool
	readFocusRail  func() bool
	shouldStopRail func() bool
	boundedH       float32

	lastRootRect     ui.Rect
	lastRailY        float32
	lastRailMaxY     float32
	lastRailVpH      float32
	hasRailSnap      bool
	railClearPending bool
}

func newReaderGeometryTracker(
	d readerBodyDeps,
	gate *readerOwnerGate,
	winHidden, winActive ui.Reader[bool],
	readFocusRail, readPaused func() bool,
) *readerGeometryTracker {
	c, reducedMotion, dis, availability := d.c, d.reducedMotion, d.dis, d.availability
	routeHidden := func() bool {
		a := availability.Peek()
		return !a.BeforeLayout && !a.InView
	}
	return &readerGeometryTracker{
		c:             c,
		st:            d.st,
		gate:          gate,
		winHidden:     winHidden,
		routeHidden:   routeHidden,
		readFocusRail: readFocusRail,
		boundedH:      d.boundedH,
		shouldStopRail: func() bool {
			if !gate.alive || !ui.Untrack(readFocusRail) || ui.Untrack(readPaused) {
				return true
			}
			if reducedMotion.Peek() || c.Instant() || winHidden.Peek() || !winActive.Peek() || dis.peek() {
				return true
			}
			return routeHidden()
		},
	}
}

func (t *readerGeometryTracker) railNeedsSync(rootRect ui.Rect) bool {
	sy, my, vh := normalizeRailScroll(t.st.Scroll(), t.st.outline.viewportEl, t.boundedH)
	return !t.hasRailSnap ||
		rootRect != t.lastRootRect ||
		sy != t.lastRailY ||
		my != t.lastRailMaxY ||
		math.Abs(float64(vh-t.lastRailVpH)) > 0.5 ||
		t.st.focusRail.geometryDirty
}

func (t *readerGeometryTracker) syncRailNow() {
	if !t.gate.alive {
		return
	}
	st := t.st
	if !ui.Untrack(t.readFocusRail) || t.winHidden.Peek() || t.routeHidden() {
		st.focusRail.disable(st.focusBlockSignal(), st.focusRangeSignal())
		t.hasRailSnap = false
		return
	}
	t.railClearPending = true
	st.focusRail.tracking = true
	v := st.viewSignal().Peek()
	if v == nil || !v.Element.Valid() {
		return
	}
	rootRect := v.Element.Bounds()
	sy, my, vh := normalizeRailScroll(st.Scroll(), st.outline.viewportEl, t.boundedH)
	t.lastRootRect = rootRect
	t.lastRailY, t.lastRailMaxY, t.lastRailVpH = sy, my, vh
	t.hasRailSnap = true
	st.focusRail.syncGeometry(t.c, rootRect, sy, my, vh, t.shouldStopRail(), t.shouldStopRail, st.focusBlockSignal(), st.focusRangeSignal())
}

func (t *readerGeometryTracker) scheduleRailSync() {
	st := t.st
	if !t.gate.alive || st.focusRail.dirtyPost || t.routeHidden() || !ui.Untrack(t.readFocusRail) {
		return
	}
	st.focusRail.postGen++
	gen := st.focusRail.postGen
	st.focusRail.dirtyPost = true
	t.c.Post(func() {
		if !t.gate.alive || gen != st.focusRail.postGen {
			return
		}
		st.focusRail.dirtyPost = false
		t.syncRailNow()
	})
}

func (t *readerGeometryTracker) scheduleOutlineSync() {
	if t.gate.alive {
		t.st.scheduleOutlineSync(t.c)
	}
}

type readerTrackingSnap struct {
	focusRail bool
	hidden    bool
	active    bool
	inView    bool
	disabled  bool
	paused    bool
	reduced   bool
	scrollY   float32
	maxY      float32
	scrolling bool
}

func (m *readerBodyMount) buildFocusRailOverlay() {
	st, gate := m.d.st, m.gate
	scroll, boundedH := st.Scroll(), m.d.boundedH
	presMemo, winActive, dirReader := m.presMemo, m.winActive, m.d.dirReader
	railOverlay := ui.Box().
		Style(paintutil.CanvasStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true)
	st.focusRail.overlayEl = railOverlay
	railOverlay.Draw(func(p *ui.Painter, r ui.Rect) {
		if !gate.alive || !st.focusRail.tracking || !st.focusRail.hasActive || !st.focusRail.initialized {
			return
		}
		ptok := presMemo.Peek().tok
		tok := paintutil.WindowTokens(p, ptok, winActive.Peek())
		col := tok.Text.Primary
		if p.Disabled() {
			col = tok.Disabled.Icon
		}
		rtl := dirReader.Peek() == ui.RightToLeft
		sy, _, _ := normalizeRailScroll(scroll, st.outline.viewportEl, boundedH)
		paintFocusRail(p, r, rtl, sy, float32(st.focusRail.animTop), float32(st.focusRail.animBottom), col)
	})
}

func (m *readerBodyMount) watchTrackingAndScroll() {
	scroll := m.d.st.Scroll()
	trackHeadings := m.d.o.TrackHeadings
	readers.WatchAny(func() any {
		a := m.d.availability.Get()
		snap := readerTrackingSnap{focusRail: m.readFocusRail(), inView: a.InView || a.BeforeLayout, hidden: a.Hidden}
		// A hidden rail may still need clearing on return. Keep visibility
		// current, but stop observing scroll when neither feature needs it.
		if !snap.focusRail && !trackHeadings {
			return snap
		}
		snap.disabled = m.d.dis.get()
		snap.paused = m.readPaused()
		snap.reduced = m.d.reducedMotion.Get()
		snap.scrollY = normFloat32(scroll.Y())
		snap.maxY = normFloat32(scroll.MaxY())
		snap.scrolling = scroll.Scrolling()
		if snap.focusRail {
			snap.active = m.winActive.Get()
		}
		return snap
	}, func(nextRaw, prevRaw any) {
		if !m.gate.alive {
			return
		}
		next := nextRaw.(readerTrackingSnap)
		prev, hasPrev := prevRaw.(readerTrackingSnap)
		routeHidden := !next.inView
		if trackHeadings {
			m.syncOutlineTracking(next, prev, routeHidden)
		}
		m.syncFocusRailTracking(next, routeHidden, !hasPrev)
	})
}

func (m *readerBodyMount) syncOutlineTracking(next, prev readerTrackingSnap, routeHidden bool) {
	c, st := m.d.c, m.d.st
	st.outline.boundedH = m.d.boundedH
	if next.hidden || routeHidden {
		if routeHidden && !next.hidden {
			st.stopHeadingJumpDeferred(c)
		} else {
			st.stopHeadingJump()
		}
		st.outline.tracking = false
		st.outline.committed = nil
		st.publishHeadings(nil)
		return
	}
	st.outline.tracking = true
	// Stop a previous glide, but keep the target of an instant host jump.
	gliding := !st.outline.instantPending && (st.outline.jumpPending || next.scrolling)
	if m.d.boundedH <= 0 || gliding && (next.disabled || next.paused) {
		st.stopHeadingJump()
	} else if st.outline.pinned != "" && next.scrolling && (next.reduced || c.Instant()) {
		scroll := st.Scroll()
		scroll.ScrollTo(ui.Untrack(scroll.X), st.outline.target)
	}
	st.syncNavigationHeading()
	if prev.hidden || !prev.inView {
		m.tracker.scheduleOutlineSync()
	}
}

func (m *readerBodyMount) syncFocusRailTracking(next readerTrackingSnap, routeHidden, first bool) {
	st := m.d.st
	if !next.focusRail || next.hidden || routeHidden {
		// The previous owner retires without publishing. Clear its signals
		// on first observation, then only when leaving an active rail.
		if first || st.focusRail.tracking || st.focusRail.dirtyPost {
			st.focusRail.disable(st.focusBlockSignal(), st.focusRangeSignal())
			m.tracker.hasRailSnap = false
		}
		if m.tracker.railClearPending && !next.hidden && !routeHidden {
			m.tracker.railClearPending = false
			if st.focusRail.overlayEl.Valid() {
				st.focusRail.overlayEl.Repaint()
			}
		}
		return
	}
	if next.reduced || !next.active || next.disabled || next.paused {
		st.focusRail.snapIfStopped(st.focusBlockSignal(), st.focusRangeSignal())
	}
	m.tracker.syncRailNow()
	if st.focusRail.overlayEl.Valid() {
		st.focusRail.overlayEl.Repaint()
	}
}
