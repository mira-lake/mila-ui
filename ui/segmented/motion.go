package segmented

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var segmentedSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: .08}}

type thumbMotion struct {
	group          ui.Element
	canvas         ui.Element
	slots          map[string]ui.Element
	animX          *ui.Animated
	animY          *ui.Animated
	animW          *ui.Animated
	animH          *ui.Animated
	hasPos         bool
	animsSynced    bool
	animating      bool
	pendingPaint   bool
	pendingStop    bool
	pendingSnap    bool
	pendingTarget  ui.Rect
	paintedSettled bool
	lastID         string
	lastRect       ui.Rect
}

func newThumbMotion(group ui.Element, slots map[string]ui.Element) *thumbMotion {
	return &thumbMotion{
		group: group,
		slots: slots,
		animX: ui.NewAnimated(0, segmentedSpring),
		animY: ui.NewAnimated(0, segmentedSpring),
		animW: ui.NewAnimated(0, segmentedSpring),
		animH: ui.NewAnimated(0, segmentedSpring),
	}
}

func (m *thumbMotion) targetRect(id string) (ui.Rect, bool) {
	if id == "" || !m.group.Valid() {
		return ui.Rect{}, false
	}
	slot, ok := m.slots[id]
	if !ok || !slot.Valid() {
		return ui.Rect{}, false
	}
	gb := m.group.LayoutBounds()
	sb := slot.LayoutBounds()
	if sb.W <= 0 || sb.H <= 0 {
		return ui.Rect{}, false
	}
	return ui.Rect{
		X: sb.X - gb.X,
		Y: sb.Y - gb.Y,
		W: sb.W,
		H: sb.H,
	}, true
}

func (m *thumbMotion) snapValues(r ui.Rect) {
	m.pendingStop = false
	m.pendingSnap = false
	m.animating = false
	snapAnimated(m.animX, r.X)
	snapAnimated(m.animY, r.Y)
	snapAnimated(m.animW, r.W)
	snapAnimated(m.animH, r.H)
	m.animsSynced = true
	m.lastRect = r
}

func (m *thumbMotion) stopNow() {
	m.pendingStop = false
	m.pendingSnap = false
	m.animating = false
	m.animX.Stop()
	m.animY.Stop()
	m.animW.Stop()
	m.animH.Stop()
}

func (m *thumbMotion) markPendingStop(snap bool, target ui.Rect) {
	m.pendingStop = true
	m.pendingSnap = snap
	m.pendingTarget = target
}

func (m *thumbMotion) flushPendingStop() {
	if !m.pendingStop {
		return
	}
	snap, target := m.pendingSnap, m.pendingTarget
	m.pendingStop = false
	m.pendingSnap = false
	if snap {
		m.snapValues(target)
	} else {
		m.stopNow()
	}
}

func (m *thumbMotion) animateTo(from, to ui.Rect) {
	m.pendingStop = false
	m.pendingSnap = false
	m.paintedSettled = false
	if !m.animsSynced {
		m.snapValues(from)
	}
	m.animating = true
	m.lastRect = to
	m.animX.Animate(to.X, segmentedSpring)
	m.animY.Animate(to.Y, segmentedSpring)
	m.animW.Animate(to.W, segmentedSpring)
	m.animH.Animate(to.H, segmentedSpring)
	// If MyGo's desktop ReduceMotion or instant mode settled synchronously,
	// mirror the settled flag immediately.
	if m.animX.Settled() && m.animY.Settled() && m.animW.Settled() && m.animH.Settled() {
		m.animating = false
	}
}

func (m *thumbMotion) watch(
	c *ui.Context,
	selection segmentSelection,
	stillReader ui.Reader[bool],
	groupDisabled ui.Reader[bool],
	groupSize ui.Reader[ui.Size],
	tokens ui.Reader[*theme.Tokens],
	thumbDimmed ui.Reader[bool],
	optTable ui.Reader[*optionLookup],
	inView ui.Reader[bool],
) {
	// Drive pure-paint thumb repaints ONLY while springs advance.
	type thumbPose struct {
		x, y, w, h float32
		settled    bool
	}
	var nextPose, prevPose thumbPose
	hasPrevPose := false
	readers.Watch(func() bool {
		nextPose = thumbPose{
			x:       m.animX.Get(),
			y:       m.animY.Get(),
			w:       m.animW.Get(),
			h:       m.animH.Get(),
			settled: m.animX.Settled() && m.animY.Settled() && m.animW.Settled() && m.animH.Settled(),
		}
		return hasPrevPose && nextPose == prevPose
	}, func() {
		first := !hasPrevPose
		pose := nextPose
		prevPose = nextPose
		hasPrevPose = true
		if first || !m.animating {
			return
		}
		if m.pendingStop {
			m.flushPendingStop()
			return
		}
		if pose.settled {
			m.animating = false
		}
		if m.canvas.Valid() {
			m.canvas.Repaint()
		}
	})

	// Flush paint-detected resize/collapse stops in afterPresent before needsFrame.
	var nextSz, prevSz ui.Size
	hasPrevSz := false
	readers.Watch(func() bool {
		nextSz = groupSize.Get()
		return hasPrevSz && nextSz == prevSz
	}, func() {
		prevSz = nextSz
		hasPrevSz = true
		if m.pendingStop {
			m.flushPendingStop()
		}
	})

	// Coordinate selection changes, mid-flight still interrupts, option table
	// changes, and appearance changes without causing extra layout/measure frames.
	type thumbState struct {
		selID    string
		still    bool
		tokStamp uint64
		dim      bool
		optGen   uint64
	}
	var nextState, prevState thumbState
	hasPrevState := false
	readers.Watch(func() bool {
		nextState = thumbState{
			selID:    selection.read(),
			still:    stillReader.Get(),
			tokStamp: paintutil.TokenStamp(tokens.Get()),
			dim:      thumbDimmed.Get(),
			optGen:   optTable.Get().gen,
		}
		return hasPrevState && nextState == prevState
	}, func() {
		next, prev, hadPrev := nextState, prevState, hasPrevState
		prevState = nextState
		hasPrevState = true
		if !hadPrev {
			m.lastID = next.selID
			return
		}
		optChanged := next.optGen != prev.optGen
		visualChanged := next.tokStamp != prev.tokStamp || next.dim != prev.dim || optChanged
		m.reconcile(c, inView, next.selID, next.still || groupDisabled.Peek(), visualChanged, optChanged)
	})
}

func (m *thumbMotion) reconcile(c *ui.Context, inView ui.Reader[bool], selID string, stillNow, visualChanged, optChanged bool) {
	target, hasTarget := m.targetRect(selID)

	if stillNow {
		if m.animating || m.pendingStop {
			alreadyPainted := m.paintedSettled && selID == m.lastID && !visualChanged
			m.paintedSettled = false
			if hasTarget {
				m.snapValues(target)
			} else {
				m.stopNow()
			}
			if !alreadyPainted {
				m.repaintOrDefer(c, inView)
			}
		} else if selID != m.lastID || visualChanged {
			m.paintedSettled = false
			if hasTarget {
				m.lastRect = target
			}
			m.animsSynced = false
			m.repaintOrDefer(c, inView)
		}
		m.lastID = selID
		return
	}

	if m.pendingStop {
		m.flushPendingStop()
	}

	// Flush deferred resting repaint when returning from hidden/offscreen state.
	if m.pendingPaint {
		m.pendingPaint = false
		if hasTarget {
			m.lastRect = target
		}
		m.animsSynced = false
		if m.canvas.Valid() {
			m.canvas.Repaint()
		}
	}

	// Selection changed while foreground & active: slide from current pose.
	if selID != m.lastID {
		m.lastID = selID
		if !hasTarget {
			m.stopNow()
			m.hasPos = false
			m.animsSynced = false
			if m.canvas.Valid() {
				m.canvas.Repaint()
			}
			return
		}
		if !m.hasPos {
			m.hasPos = true
			m.lastRect = target
			m.animsSynced = false
			if m.canvas.Valid() {
				m.canvas.Repaint()
			}
			return
		}
		m.animateTo(m.lastRect, target)
		if m.canvas.Valid() {
			m.canvas.Repaint()
		}
		return
	}

	if m.animating && (!hasTarget || optChanged) {
		m.stopNow()
		if !hasTarget {
			m.hasPos = false
		}
		m.animsSynced = false
		if m.canvas.Valid() {
			m.canvas.Repaint()
		}
		return
	}

	if visualChanged && m.canvas.Valid() {
		m.canvas.Repaint()
	}
}

func (m *thumbMotion) repaintOrDefer(c *ui.Context, inView ui.Reader[bool]) {
	if inView.Peek() && !c.WindowHidden().Peek() {
		if m.canvas.Valid() {
			m.canvas.Repaint()
		}
		return
	}
	m.pendingPaint = true
}

func (m *thumbMotion) paintThumb(
	p *ui.Painter,
	r ui.Rect,
	tok *theme.Tokens,
	curID string,
	radius float32,
	stillNow bool,
	dimmed bool,
) {
	stillNow = stillNow || p.Disabled()
	dimmed = dimmed || p.Disabled()
	m.pendingPaint = false
	m.paintedSettled = false

	target, hasTarget := m.targetRect(curID)
	if !hasTarget {
		if m.animating {
			m.markPendingStop(false, ui.Rect{})
		}
		m.hasPos = false
		m.animsSynced = false
		return
	}

	if stillNow {
		if m.animating {
			m.paintedSettled = true
			m.markPendingStop(true, target)
		} else {
			m.animsSynced = false
		}
		m.lastRect = target
		m.hasPos = true
		m.lastID = curID
		paintThumbBox(p, ui.Rect{X: r.X + target.X, Y: r.Y + target.Y, W: target.W, H: target.H}, radius, tok, dimmed)
		return
	}

	if !m.hasPos {
		m.hasPos = true
		m.lastID = curID
		m.lastRect = target
		m.animsSynced = false
		paintThumbBox(p, ui.Rect{X: r.X + target.X, Y: r.Y + target.Y, W: target.W, H: target.H}, radius, tok, dimmed)
		return
	}

	if m.animating {
		if target != m.lastRect {
			m.lastRect = target
			m.lastID = curID
			m.animsSynced = false
			m.paintedSettled = true
			m.markPendingStop(true, target)
			paintThumbBox(p, ui.Rect{X: r.X + target.X, Y: r.Y + target.Y, W: target.W, H: target.H}, radius, tok, dimmed)
			return
		}
		ax, ay, aw, ah := m.animX.Peek(), m.animY.Peek(), m.animW.Peek(), m.animH.Peek()
		if aw <= 0 || ah <= 0 {
			m.animsSynced = false
			m.paintedSettled = true
			m.markPendingStop(true, target)
			paintThumbBox(p, ui.Rect{X: r.X + target.X, Y: r.Y + target.Y, W: target.W, H: target.H}, radius, tok, dimmed)
			return
		}
		paintThumbBox(p, ui.Rect{X: r.X + ax, Y: r.Y + ay, W: aw, H: ah}, radius, tok, dimmed)
		return
	}

	if target != m.lastRect {
		m.lastRect = target
		m.animsSynced = false
	}
	m.lastID = curID
	paintThumbBox(p, ui.Rect{X: r.X + target.X, Y: r.Y + target.Y, W: target.W, H: target.H}, radius, tok, dimmed)
}

func paintThumbBox(p *ui.Painter, box ui.Rect, radius float32, tok *theme.Tokens, dimmed bool) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	// The moving thumb is opaque so its face stays legible over the track.
	trackBg := p.Theme().Resolve(tok.Surface.Base)
	face := theme.Composite(p.Theme().Resolve(tok.Selection.Surface), trackBg)
	edge := p.Theme().Resolve(tok.Selection.Border)
	if dimmed {
		face = theme.Composite(p.Theme().Resolve(tok.Disabled.Surface), trackBg)
		strong := p.Theme().Resolve(tok.Border.Strong)
		edge = p.Theme().Resolve(tok.Border.Control)
		edge = paintutil.FitInk(edge, trackBg, theme.ContrastNonText, strong)
		edge = paintutil.FitInk(edge, face, theme.ContrastNonText, strong)
	} else {
		tok.Shadow.LightSubtle.Paint(p, box, radius)
	}
	p.Fill(box, face, radius)
	p.Border(box, edge, 1, radius)
}
