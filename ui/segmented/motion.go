package segmented

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var segmentedSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: .08}}

type thumbMotion struct {
	group        ui.Element
	canvas       ui.Element
	slots        map[string]ui.Element
	animX        *ui.Animated
	animY        *ui.Animated
	animW        *ui.Animated
	animH        *ui.Animated
	hasPos       bool
	animsSynced  bool
	animating    bool
	suppressTick bool
	pendingPaint bool
	lastID       string
	lastRect     ui.Rect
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
	m.suppressTick = true
	snapAnimated(m.animX, r.X)
	snapAnimated(m.animY, r.Y)
	snapAnimated(m.animW, r.W)
	snapAnimated(m.animH, r.H)
	m.suppressTick = false
	m.animsSynced = true
	m.animating = false
	m.lastRect = r
}

func (m *thumbMotion) stopNow() {
	m.suppressTick = true
	m.animX.Stop()
	m.animY.Stop()
	m.animW.Stop()
	m.animH.Stop()
	m.suppressTick = false
	m.animating = false
}

func (m *thumbMotion) animateTo(from, to ui.Rect) {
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
	tokens ui.Reader[*theme.Tokens],
	thumbDimmed ui.Reader[bool],
	optTable *ui.Memo[*optionLookup],
	inView ui.Reader[bool],
) {
	// Drive pure-paint thumb repaints ONLY while springs advance.
	var (
		lastX, lastY, lastW, lastH float32
		lastSettled                bool
		poseRev                    uint64
		poseSampled                bool
	)
	readers.WatchUint64(func() uint64 {
		x := m.animX.Get()
		y := m.animY.Get()
		w := m.animW.Get()
		h := m.animH.Get()
		settled := m.animX.Settled() && m.animY.Settled() && m.animW.Settled() && m.animH.Settled()
		if !poseSampled {
			poseSampled = true
			lastX, lastY, lastW, lastH, lastSettled = x, y, w, h, settled
			return poseRev
		}
		if x != lastX || y != lastY || w != lastW || h != lastH || settled != lastSettled {
			lastX, lastY, lastW, lastH, lastSettled = x, y, w, h, settled
			poseRev++
		}
		return poseRev
	}, func(next, _ uint64) {
		if next == 0 || m.suppressTick {
			return
		}
		if lastSettled {
			m.animating = false
		}
		if m.canvas.Valid() {
			m.canvas.Repaint()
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
	var (
		cur, prev thumbState
		stateRev  uint64
		sampled   bool
	)
	readers.WatchUint64(func() uint64 {
		next := thumbState{
			selID:    selection.read(),
			still:    stillReader.Get(),
			tokStamp: paintutil.TokenStamp(tokens.Get()),
			dim:      thumbDimmed.Get(),
			optGen:   optTable.Get().gen,
		}
		if !sampled {
			sampled = true
			cur, prev = next, next
			return stateRev
		}
		if next != cur {
			prev = cur
			cur = next
			stateRev++
		}
		return stateRev
	}, func(next, _ uint64) {
		if next == 0 {
			m.lastID = cur.selID
			return
		}
		visualChanged := cur.tokStamp != prev.tokStamp || cur.dim != prev.dim || cur.optGen != prev.optGen
		m.reconcile(c, inView, cur.selID, cur.still || groupDisabled.Peek(), visualChanged)
	})
}

func (m *thumbMotion) reconcile(c *ui.Context, inView ui.Reader[bool], selID string, stillNow, visualChanged bool) {
	target, hasTarget := m.targetRect(selID)

	if stillNow {
		if m.animating {
			if hasTarget {
				m.snapValues(target)
			} else {
				m.stopNow()
			}
			m.repaintOrDefer(c, inView)
		} else if selID != m.lastID || visualChanged {
			if hasTarget {
				m.lastRect = target
			}
			m.animsSynced = false
			m.repaintOrDefer(c, inView)
		}
		m.lastID = selID
		return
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

	target, hasTarget := m.targetRect(curID)
	if !hasTarget {
		if m.animating {
			m.stopNow()
		}
		m.hasPos = false
		m.animsSynced = false
		return
	}

	if stillNow {
		if m.animating {
			m.snapValues(target)
		} else {
			m.lastRect = target
			m.animsSynced = false
		}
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
			m.snapValues(target)
			m.lastID = curID
			paintThumbBox(p, ui.Rect{X: r.X + target.X, Y: r.Y + target.Y, W: target.W, H: target.H}, radius, tok, dimmed)
			return
		}
		ax, ay, aw, ah := m.animX.Peek(), m.animY.Peek(), m.animW.Peek(), m.animH.Peek()
		if aw <= 0 || ah <= 0 {
			m.snapValues(target)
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
	face := theme.Composite(p.Theme().Resolve(tok.Selection.Surface), p.Theme().Resolve(tok.Surface.Base))
	edge := p.Theme().Resolve(tok.Selection.Border)
	if dimmed {
		base := p.Theme().Resolve(tok.Surface.Base)
		face = face.Mix(base, 0.5)
		edge = edge.Mix(base, 0.5)
	} else if tok.Mode == theme.AppearanceLight {
		tok.Shadow.Subtle.Paint(p, box, radius)
	}
	p.Fill(box, face, radius)
	p.Border(box, edge, 1, radius)
}
