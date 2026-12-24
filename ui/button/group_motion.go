package button

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toggleGroupStrokeChrome(tok *theme.Tokens) bool {
	return tok.Traits.StrokeElevation
}

func toggleGroupActiveFill(tok *theme.Tokens, native *ui.Theme) s.Color {
	if native == nil {
		native = tok.Native
	}
	if tok.Mode == theme.AppearanceLight {
		// Separate active items cleanly from the warm inset track and
		// keep hover on inactive items visually distinct from active.
		return theme.Composite(paintutil.Color(native, tok.Selection.SurfacePressed), paintutil.Color(native, tok.Surface.Base))
	}
	return theme.Composite(paintutil.Color(native, tok.Selection.Surface), paintutil.Color(native, tok.Surface.Base))
}

func toggleGroupActiveInteractionFill(tok *theme.Tokens, native *ui.Theme, activeFill s.Color, hovered, pressed bool) s.Color {
	if toggleGroupStrokeChrome(tok) {
		// Opaque selection colors already include the hover and press steps.
		return paintutil.Color(native, tok.InteractiveSurface(true, hovered, pressed))
	}
	switch {
	case pressed:
		return theme.Composite(paintutil.Color(native, tok.Selection.SurfaceHover), activeFill)
	case hovered:
		return theme.Composite(paintutil.Color(native, tok.Selection.Surface), activeFill)
	default:
		return activeFill
	}
}

func toggleGroupActiveInkFits(tok *theme.Tokens, activeFill s.Color, interactive bool) bool {
	candidate := paintutil.Color(tok.Native, tok.Action.InlineHover)
	if theme.ContrastRatio(candidate, activeFill) < theme.ContrastNormalText {
		return false
	}
	if !interactive {
		return true
	}
	hoverFill := toggleGroupActiveInteractionFill(tok, tok.Native, activeFill, true, false)
	pressFill := toggleGroupActiveInteractionFill(tok, tok.Native, activeFill, false, true)
	return theme.ContrastRatio(candidate, hoverFill) >= theme.ContrastNormalText &&
		theme.ContrastRatio(candidate, pressFill) >= theme.ContrastNormalText
}

type toggleFaceTarget struct {
	prevID, nextID     string
	on, prevOn, nextOn bool
	overlapNext        bool
	rtl                bool
	radius             float32
}

type toggleFaceMotion struct {
	inited     bool
	moving     bool
	needSettle bool
	target     toggleFaceTarget
	next       toggleFaceTarget
	startAt    time.Time

	fromOpacity, curOpacity, toOpacity float32
	fromScaleX, curScaleX, toScaleX    float32
	fromScaleY, curScaleY, toScaleY    float32
	fromStartR, curStartR, toStartR    float32
	fromEndR, curEndR, toEndR          float32
	fromBridge, curBridge, toBridge    float32
	anchorX                            float32

	fadeDur, scaleDur, joinDur time.Duration
}

func (m *toggleFaceMotion) desired(tgt toggleFaceTarget) (opacity, scaleX, scaleY, startR, endR, bridge float32) {
	if !tgt.on {
		return 0, .95, .95, tgt.radius, tgt.radius, 0
	}
	startR = tgt.radius
	if tgt.prevOn {
		startR = 0
	}
	endR = tgt.radius
	if tgt.nextOn {
		endR = 0
		bridge = toggleGroupGap
		if tgt.overlapNext {
			bridge += .5
		}
	}
	return 1, 1, 1, startR, endR, bridge
}

func (m *toggleFaceMotion) sync(now time.Time, tgt toggleFaceTarget, settle bool) {
	// A bridge is only valid for the neighbors and direction it was
	// painted against. Reorder and direction changes settle the new edges.
	settle = settle || m.target.prevID != tgt.prevID || m.target.nextID != tgt.nextID || m.target.rtl != tgt.rtl
	if m.inited && !settle && m.target == tgt {
		return
	}
	wantOpacity, wantScaleX, wantScaleY, wantStartR, wantEndR, wantBridge := m.desired(tgt)
	if !m.inited || settle {
		m.inited = true
		m.moving = false
		m.target = tgt
		m.startAt = time.Time{}
		m.curOpacity, m.toOpacity = wantOpacity, wantOpacity
		m.curScaleX, m.toScaleX = wantScaleX, wantScaleX
		m.curScaleY, m.toScaleY = wantScaleY, wantScaleY
		m.curStartR, m.toStartR = wantStartR, wantStartR
		m.curEndR, m.toEndR = wantEndR, wantEndR
		m.curBridge, m.toBridge = wantBridge, wantBridge
		m.anchorX = .5
		return
	}
	if m.moving && !m.startAt.IsZero() && !now.IsZero() {
		m.advance(now)
	}

	// Entering from completely hidden seeds clean starting geometry anchored to any active neighbor.
	if tgt.on && !m.target.on && m.curOpacity <= .002 {
		m.curOpacity = 0
		m.curStartR = wantStartR
		m.curEndR = wantEndR
		m.curBridge = wantBridge
		switch {
		case tgt.prevOn && !tgt.nextOn:
			m.curScaleX, m.curScaleY = .92, 1
			m.anchorX = 0
			if tgt.rtl {
				m.anchorX = 1
			}
		case tgt.nextOn && !tgt.prevOn:
			m.curScaleX, m.curScaleY = .92, 1
			m.anchorX = 1
			if tgt.rtl {
				m.anchorX = 0
			}
		case tgt.prevOn && tgt.nextOn:
			m.curScaleX, m.curScaleY = .94, 1
			m.anchorX = .5
		default:
			m.curScaleX, m.curScaleY = .92, .92
			m.anchorX = .5
		}
	} else {
		m.anchorX = .5
	}

	m.fromOpacity, m.toOpacity = m.curOpacity, wantOpacity
	m.fromScaleX, m.toScaleX = m.curScaleX, wantScaleX
	m.fromScaleY, m.toScaleY = m.curScaleY, wantScaleY
	m.fromStartR, m.toStartR = m.curStartR, wantStartR
	m.fromEndR, m.toEndR = m.curEndR, wantEndR
	m.fromBridge, m.toBridge = m.curBridge, wantBridge

	if tgt.on {
		m.fadeDur = toggleEnterFadeDur
		m.scaleDur = toggleEnterScaleDur
		m.joinDur = toggleJoinDur
	} else {
		m.fadeDur = toggleExitFadeDur
		m.scaleDur = toggleExitScaleDur
		m.joinDur = toggleSplitDur
	}
	m.target = tgt
	m.startAt = now
	m.moving = m.hasDelta()
}

func (m *toggleFaceMotion) advance(now time.Time) bool {
	if !m.moving {
		return false
	}
	if m.startAt.IsZero() {
		m.startAt = now
	}
	elapsed := now.Sub(m.startAt)
	if elapsed < 0 {
		elapsed = 0
	}
	tf := toggleEaseProgress(elapsed, m.fadeDur)
	ts := toggleEaseProgress(elapsed, m.scaleDur)
	tj := toggleEaseProgress(elapsed, m.joinDur)

	m.curOpacity = toggleLerp(m.fromOpacity, m.toOpacity, tf)
	m.curScaleX = toggleLerp(m.fromScaleX, m.toScaleX, ts)
	m.curScaleY = toggleLerp(m.fromScaleY, m.toScaleY, ts)
	m.curStartR = toggleLerp(m.fromStartR, m.toStartR, tj)
	m.curEndR = toggleLerp(m.fromEndR, m.toEndR, tj)
	m.curBridge = toggleLerp(m.fromBridge, m.toBridge, tj)

	if tf >= 1 && ts >= 1 && tj >= 1 {
		m.curOpacity = m.toOpacity
		m.curScaleX = m.toScaleX
		m.curScaleY = m.toScaleY
		m.curStartR = m.toStartR
		m.curEndR = m.toEndR
		m.curBridge = m.toBridge
		m.moving = false
		return false
	}
	return true
}

func (m *toggleFaceMotion) hasDelta() bool {
	return toggleAbs(m.fromOpacity-m.toOpacity) > .001 ||
		toggleAbs(m.fromScaleX-m.toScaleX) > .001 ||
		toggleAbs(m.fromScaleY-m.toScaleY) > .001 ||
		toggleAbs(m.fromStartR-m.toStartR) > .01 ||
		toggleAbs(m.fromEndR-m.toEndR) > .01 ||
		toggleAbs(m.fromBridge-m.toBridge) > .01
}

func (m *toggleFaceMotion) geometry(r ui.Rect) (ui.Rect, [4]float32) {
	baseX := r.X
	if m.target.rtl {
		baseX -= m.curBridge
	}
	baseW := r.W + m.curBridge
	w := baseW * m.curScaleX
	h := r.H * m.curScaleY
	box := ui.Rect{
		X: baseX + (baseW-w)*m.anchorX,
		Y: r.Y + (r.H-h)*.5,
		W: w,
		H: h,
	}
	tl, tr, br, bl := m.curStartR, m.curEndR, m.curEndR, m.curStartR
	if m.target.rtl {
		tl, tr, br, bl = m.curEndR, m.curStartR, m.curStartR, m.curEndR
	}
	return box, [4]float32{tl, tr, br, bl}
}

func toggleEaseProgress(elapsed, dur time.Duration) float32 {
	if dur <= 0 || elapsed >= dur {
		return 1
	}
	u := float32(elapsed) / float32(dur)
	inv := 1 - u
	return 1 - inv*inv*inv
}

func toggleLerp(a, b, t float32) float32 { return a + (b-a)*t }

func toggleAbs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func toggleGroupMetrics(tok *theme.Tokens, size Size) (padX, gap, fontSize float32) {
	switch size {
	case Mini:
		return 5, 3, tok.Typography.Caption
	case Compact:
		return 6, 4, tok.Typography.Caption
	case Small:
		return 8, 5, tok.Typography.Caption
	case Large:
		return 14, 8, tok.Typography.Body
	default:
		return 10, theme.SpaceInline, tok.Typography.Body
	}
}

func paintToggleCapsule(p *ui.Painter, box ui.Rect, radii [4]float32, trackBg, fill, edge s.Color, opacity float32, joinLeft, joinRight bool) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	edgeColor := edge.Alpha(opacity)
	p.FillRadii(box, radii, edgeColor)
	inner := ui.Rect{
		X: box.X,
		Y: box.Y + theme.BorderWidthBase,
		W: box.W,
		H: max(float32(0), box.H-2*theme.BorderWidthBase),
	}
	if !joinLeft {
		inner.X += theme.BorderWidthBase
		inner.W = max(float32(0), inner.W-theme.BorderWidthBase)
	}
	if !joinRight {
		inner.W = max(float32(0), inner.W-theme.BorderWidthBase)
	}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	innerRadii := [4]float32{
		max(float32(0), radii[0]-theme.BorderWidthBase),
		max(float32(0), radii[1]-theme.BorderWidthBase),
		max(float32(0), radii[2]-theme.BorderWidthBase),
		max(float32(0), radii[3]-theme.BorderWidthBase),
	}
	interior := trackBg.Mix(fill, opacity)
	p.FillRadii(inner, innerRadii, interior)
}

func paintToggleActiveFeedback(
	p *ui.Painter,
	itemRect, box ui.Rect,
	radii [4]float32,
	trackBg, feedbackFill s.Color,
	opacity float32,
	joinLeft, joinRight bool,
) {
	if opacity <= .001 {
		return
	}
	left := max(box.X, itemRect.X)
	right := min(box.X+box.W, itemRect.X+itemRect.W)
	inner := ui.Rect{
		X: left,
		Y: box.Y + theme.BorderWidthBase,
		W: max(float32(0), right-left),
		H: max(float32(0), box.H-2*theme.BorderWidthBase),
	}
	if !joinLeft {
		inner.X += theme.BorderWidthBase
		inner.W = max(float32(0), inner.W-theme.BorderWidthBase)
	}
	if !joinRight {
		inner.W = max(float32(0), inner.W-theme.BorderWidthBase)
	}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	innerRadii := [4]float32{
		max(float32(0), radii[0]-theme.BorderWidthBase),
		max(float32(0), radii[1]-theme.BorderWidthBase),
		max(float32(0), radii[2]-theme.BorderWidthBase),
		max(float32(0), radii[3]-theme.BorderWidthBase),
	}
	p.FillRadii(inner, innerRadii, trackBg.Mix(feedbackFill, opacity))
}
