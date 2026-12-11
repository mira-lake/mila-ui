package segmented

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	segmentedSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: .08}}

	thumbCanvasStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(-1),
	)
)

type thumbMotion struct {
	group        ui.Element
	canvas       ui.Element
	slots        map[string]ui.Element
	probe        *hostProbe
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

func (m *thumbMotion) paintThumb(
	p *ui.Painter,
	r ui.Rect,
	tok *theme.Tokens,
	curID string,
	radius float32,
	stillNow bool,
	dimmed bool,
) {
	painterDisabled := p.Disabled()
	if m.probe != nil {
		m.probe.setDisabled(painterDisabled)
	}
	stillNow = stillNow || painterDisabled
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
		sh := tok.Shadow.Subtle
		if sh.Color.A > 0 {
			p.Shadow(box, radius, sh.X, sh.Y, sh.Blur, sh.Spread, sh.Color)
		}
	}
	p.Fill(box, face, radius)
	p.Border(box, edge, 1, radius)
}
