package tabscore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// Plucked underline geometry keeps the visible tab row at 36 DIP (31 DIP in
	// Compact) and places the resting string directly on the horizontal seam at
	// exact integer y = RowHeight(o) (covering the 1 DIP seam flush at rest
	// with zero 1x subpixel blur). The extra 6 DIP (5 DIP in Compact) of strip
	// height sits transparently below the seam so downward plucks swing freely
	// inside the horizontal scroll viewport without clipping or colliding with
	// focus rings.
	pluckedVisibleHeight        float32 = 36
	pluckedSwingRoom            float32 = 6
	pluckedCompactVisibleHeight float32 = 31
	pluckedCompactSwingRoom     float32 = 5
	pluckedMinSpanDIP           float32 = 8
	pluckedOriginMin            float32 = 0.15
	pluckedOriginMax            float32 = 0.85
	pluckedDepthDivisor         float32 = 20.0
	pluckedMinDepthDIP          float32 = 2.0
	pluckedMaxDepthDIP          float32 = 4.0
	pluckedFlatEpsilonDIP       float32 = 0.02
	pluckedMoveEpsilonDIP       float32 = 0.25
	pluckedUpwardRatio          float32 = 0.6
	pluckedBottomEntryFrac      float32 = 0.72
	pluckedUpwardDeltaDIP       float32 = 1.5
	pluckedVelDecay             float32 = 0.65

	// Width-tuned damped oscillation parameters. Longer strings ring slower and
	// bend slightly deeper while keeping the same cycle count, terminating at
	// cos(4.5*pi) == 0 for a seamless stop with zero idle redraws.
	pluckedMinRingSec    = 0.40
	pluckedMaxRingSec    = 1.10
	pluckedSecPerDIP     = 0.0088
	pluckedAttackFrac    = 0.05
	pluckedDecayRate     = 4.0
	pluckedOscHalfCycles = 4.5

	maxReusablePluckedEntries = 256
)

// PointerDevice classifies the pointer input source for touch/pen hover-guard
// tracking.
type PointerDevice uint8

const (
	// PointerMouse represents a mouse or trackpad pointer.
	PointerMouse PointerDevice = iota
	// PointerTouch represents a touch finger pointer.
	PointerTouch
	// PointerPen represents a stylus or pen pointer.
	PointerPen
)

// PluckedTimings configures the reveal, velocity-sampling, and touch-guard
// windows for Plucked tabs.
type PluckedTimings struct {
	OpenDuration  time.Duration
	CloseDuration time.Duration
	TouchGuard    time.Duration
	VelWindow     time.Duration
}

// PluckedSwingRoom returns the transparent downward swing clearance below the
// resting baseline seam for Plucked tabs.
func PluckedSwingRoom(compact bool) float32 {
	if compact {
		return pluckedCompactSwingRoom
	}
	return pluckedSwingRoom
}

func pluckedVisibleHeightFor(compact bool) float32 {
	if compact {
		return pluckedCompactVisibleHeight
	}
	return pluckedVisibleHeight
}

// PluckedString owns the per-tab damped oscillation, reveal interpolation, and
// interaction edge-detection snapshot for one Plucked tab.
type PluckedString struct {
	gen uint64

	ringStart    time.Time
	ringDuration time.Duration
	amplitude    float32
	origin       float32

	revealFrom   float32
	revealTarget float32
	revealStart  time.Time
	revealDur    time.Duration

	wasHovered      bool
	wasPressed      bool
	wasFocusVisible bool
	wasSelected     bool
	wasDragged      bool
	armedHover      bool
	pressPlucked    bool
}

// WasPressed reports whether the tab was pressed on the latest frame snapshot.
func (s *PluckedString) WasPressed() bool {
	return s != nil && s.wasPressed
}

// VisibleAt reports whether the tab's underline string should be painted at now.
func (s *PluckedString) VisibleAt(now time.Time, on, reduced bool) bool {
	if on {
		return true
	}
	if s == nil {
		return false
	}
	rev, active := s.evalReveal(now, false, reduced)
	return rev > 0.001 || active
}

// PluckedFrame carries per-frame strip context shared across Plucked tab updates.
type PluckedFrame struct {
	Now           time.Time
	ScrollChanged bool
	PointerMoved  bool
	TouchGuarded  bool
	ReEnabled     bool
	RTL           bool
	Reduced       bool
	Timings       PluckedTimings
}

// PluckedStroke describes the evaluated quadratic Bezier or flat underline
// geometry and frame-continuation demand for one Plucked tab at paint time.
type PluckedStroke struct {
	Draw      bool
	NeedFrame bool
	Flat      bool
	X0, X1    float32
	RestY     float32
	CtrlX     float32
	CtrlY     float32
	Trim      bool
	TrimFrom  float32
	TrimTo    float32
}

// PluckedState owns all per-tab PluckedString states plus strip-level passive
// pointer velocity, scroll-guard, and touch-guard tracking.
type PluckedState struct {
	strings     map[string]*PluckedString
	peakStrings int
	gen         uint64

	// Strip-level pointer and device tracking driven via passive HandleInput
	// (returning false so native scrolling/touch panning and clicks are never
	// intercepted, and zero pointer-tracking rebuilds are requested while idle)
	// paired with ObserveInput for pointer releases.
	hasPointer     bool
	leftStrip      bool
	curStripX      float32
	curStripY      float32
	moveBaseX      float32
	moveBaseY      float32
	velX           float32
	velY           float32
	lastMoveAt     time.Time
	moveSeq        uint64
	seenMoveSeq    uint64
	hasArmedHover  bool
	hasScroll      bool
	lastScrollX    float32
	lastDownDevice PointerDevice
	lastTouchUp    time.Time
	wasDisabled    bool
}

// HasState reports whether p retains any active Plucked strings or strip input
// tracking that should be cleared when leaving VariantPlucked or emptying items.
func (p *PluckedState) HasState() bool {
	if p == nil {
		return false
	}
	return len(p.strings) > 0 || p.hasPointer || p.hasScroll || p.wasDisabled
}

// Reset clears all per-tab string state and strip input tracking, releasing
// retained map keys.
func (p *PluckedState) Reset() {
	if p == nil {
		return
	}
	clear(p.strings)
	p.strings = nil
	p.peakStrings = 0
	p.resetInputState()
	p.wasDisabled = false
}

func (p *PluckedState) resetInputState() {
	p.hasPointer = false
	p.leftStrip = false
	p.curStripX = 0
	p.curStripY = 0
	p.moveBaseX, p.moveBaseY = 0, 0
	p.seenMoveSeq = p.moveSeq
	p.velX = 0
	p.velY = 0
	p.lastMoveAt = time.Time{}
	p.hasArmedHover = false
	p.hasScroll = false
	p.lastScrollX = 0
	p.lastDownDevice = PointerMouse
	p.lastTouchUp = time.Time{}
}

// OnPointerMove passively records strip-local pointer coordinates and smoothed
// velocity without intercepting clicks, drags, or touch scrolling. It returns
// true only once when a genuine pointer move needs to wake an armed post-scroll
// or post-enable hover tab.
func (p *PluckedState) OnPointerMove(x, y float32, at time.Time, velWindow time.Duration) bool {
	if p == nil || !kernelbase.IsFinite32(x) || !kernelbase.IsFinite32(y) {
		return false
	}
	prevHas := p.hasPointer && !p.leftStrip
	p.curStripX, p.curStripY = x, y
	p.hasPointer = true
	p.leftStrip = false
	if !prevHas {
		p.moveBaseX, p.moveBaseY = x, y
		p.velX, p.velY = 0, 0
		p.lastMoveAt = time.Time{}
		p.moveSeq++
		if p.hasArmedHover {
			p.hasArmedHover = false
			return true
		}
		return false
	}
	// Track hit coordinates on every event, but accumulate sub-threshold travel.
	dx, dy := x-p.moveBaseX, y-p.moveBaseY
	if !kernelbase.IsFinite32(dx) || !kernelbase.IsFinite32(dy) || (kernelbase.Abs32(dx) <= pluckedMoveEpsilonDIP && kernelbase.Abs32(dy) <= pluckedMoveEpsilonDIP) {
		return false
	}
	p.moveBaseX, p.moveBaseY = x, y
	if p.lastMoveAt.IsZero() || at.Sub(p.lastMoveAt) > velWindow ||
		(dx*p.velX < 0) || (dy*p.velY < 0) {
		p.velX, p.velY = dx, dy
	} else {
		p.velX = p.velX*pluckedVelDecay + dx
		p.velY = p.velY*pluckedVelDecay + dy
	}
	p.lastMoveAt = at
	p.moveSeq++
	if p.hasArmedHover {
		p.hasArmedHover = false
		return true
	}
	return false
}

// OnPointerDown records strip-local press coordinates and pointer device type.
func (p *PluckedState) OnPointerDown(x, y float32, device PointerDevice) {
	if p == nil {
		return
	}
	if kernelbase.IsFinite32(x) && kernelbase.IsFinite32(y) {
		p.curStripX, p.curStripY = x, y
		p.moveBaseX, p.moveBaseY = x, y
		p.hasPointer = true
	}
	p.velX, p.velY = 0, 0
	p.lastDownDevice = device
}

// OnPointerUp records touch/pen release timestamps for emulated mouse hover
// suppression regardless of tab iteration order or whether the pressed tab
// remained enabled.
func (p *PluckedState) OnPointerUp(x, y float32, at time.Time) {
	if p == nil {
		return
	}
	if p.lastDownDevice == PointerTouch || p.lastDownDevice == PointerPen {
		p.lastTouchUp = at
	}
	p.lastDownDevice = PointerMouse
	if kernelbase.IsFinite32(x) && kernelbase.IsFinite32(y) {
		p.curStripX, p.curStripY = x, y
		p.moveBaseX, p.moveBaseY = x, y
		p.hasPointer = true
	}
}

func (p *PluckedState) stringFor(id string, selected bool) *PluckedString {
	if p.strings == nil {
		p.strings = make(map[string]*PluckedString)
	}
	if st, ok := p.strings[id]; ok {
		return st
	}
	reveal := float32(0)
	if selected {
		reveal = 1
	}
	st := &PluckedString{
		origin:       0.5,
		revealFrom:   reveal,
		revealTarget: reveal,
		wasSelected:  selected,
	}
	p.strings[id] = st
	if len(p.strings) > p.peakStrings {
		p.peakStrings = len(p.strings)
	}
	return st
}

// BeginHiddenFrame advances the frame generation and clears transient pointer
// state while the window is hidden so re-showing never resurrects an old ring.
func (p *PluckedState) BeginHiddenFrame() {
	if p == nil {
		return
	}
	p.gen++
	p.resetInputState()
}

// SnapItemHidden freezes one tab's string state while the window is hidden.
func (p *PluckedState) SnapItemHidden(id string, on bool) {
	if p == nil {
		return
	}
	st := p.stringFor(id, on)
	st.gen = p.gen
	reveal := float32(0)
	if on {
		reveal = 1
	}
	st.snapIdle(reveal, false, false, false, on)
	st.wasDragged = false
}

// BeginDisabledFrame advances the frame generation, resets transient pointer
// tracking, and marks the strip as disabled so re-enabling seeds hover under a
// still cursor without plucking.
func (p *PluckedState) BeginDisabledFrame() {
	if p == nil {
		return
	}
	p.gen++
	p.resetInputState()
	p.wasDisabled = true
}

// SnapItemDisabled snaps one tab's string to static disabled state while
// recording its current hover snapshot.
func (p *PluckedState) SnapItemDisabled(id string, on, hovered bool) *PluckedString {
	if p == nil {
		return nil
	}
	st := p.stringFor(id, on)
	st.gen = p.gen
	reveal := float32(0)
	if on {
		reveal = 1
	}
	st.snapIdle(reveal, hovered, false, false, on)
	st.wasDragged = false
	return st
}

// BeginFrame advances the frame generation and computes scroll-change,
// pointer-move, touch-guard, and re-enable flags for an active Plucked strip.
func (p *PluckedState) BeginFrame(now time.Time, scrollX float32, rtl, reduced bool, timings PluckedTimings) PluckedFrame {
	if p == nil {
		return PluckedFrame{Now: now, RTL: rtl, Reduced: reduced, Timings: timings}
	}
	p.gen++
	scrollChanged := false
	if kernelbase.IsFinite32(scrollX) {
		scrollChanged = p.hasScroll && kernelbase.Abs32(scrollX-p.lastScrollX) > 0.01
		p.hasScroll = true
		p.lastScrollX = scrollX
	}
	pointerMoved := p.moveSeq != p.seenMoveSeq
	p.seenMoveSeq = p.moveSeq

	reEnabled := p.wasDisabled
	p.wasDisabled = false

	return PluckedFrame{
		Now:           now,
		ScrollChanged: scrollChanged,
		PointerMoved:  pointerMoved,
		TouchGuarded:  !p.lastTouchUp.IsZero() && now.Sub(p.lastTouchUp) < timings.TouchGuard,
		ReEnabled:     reEnabled,
		RTL:           rtl,
		Reduced:       reduced,
		Timings:       timings,
	}
}

// PrepareItem fetches or initializes the PluckedString for id and stamps it
// with the current frame generation.
func (p *PluckedState) PrepareItem(id string, on bool) *PluckedString {
	if p == nil {
		return nil
	}
	st := p.stringFor(id, on)
	st.gen = p.gen
	return st
}

// SnapItemDisabledUnselected clears motion on an individually disabled tab.
func (p *PluckedState) SnapItemDisabledUnselected(st *PluckedString) {
	if st == nil {
		return
	}
	st.snapIdle(0, false, false, false, false)
	st.wasDragged = false
}

// StepDraggingItem updates one tab's string while any tab in the strip is
// actively dragged. Returns true when this item is the lifted tab whose string
// stays hidden underneath the dragged card.
func (p *PluckedState) StepDraggingItem(st *PluckedString, isDragged, on, focusVis bool) bool {
	if st == nil {
		return false
	}
	if isDragged {
		st.snapIdle(0, false, false, focusVis, on)
		st.wasDragged = true
		return true
	}
	reveal := float32(0)
	if on {
		reveal = 1
	}
	st.snapIdle(reveal, false, false, focusVis, on)
	return false
}

// NeedsInputSample reports whether UpdateItem needs tab and strip layout bounds
// for edge transitions on this frame.
func (p *PluckedState) NeedsInputSample(st *PluckedString, hovered, pressed, focusVis, on bool, fc *PluckedFrame) bool {
	if st == nil || fc == nil || st.wasDragged || fc.ReEnabled || fc.Reduced {
		return false
	}
	hover, press, focus, selectTab := st.inputEdges(hovered, pressed, focusVis, on)
	return hover || press || focus || selectTab
}

func (s *PluckedString) inputEdges(hovered, pressed, focusVis, on bool) (hover, press, focus, selectTab bool) {
	return hovered && (!s.wasHovered || s.armedHover), pressed && !s.wasPressed,
		focusVis && !s.wasFocusVisible, on && !s.wasSelected
}

type pluckedInputSample struct {
	spanW     float32
	origin    float32
	dir       float32
	ptrInside bool
	moved     bool
}

func (p *PluckedState) sampleInput(box, stripBox Rect, hasBounds, closable, enteringHover bool, spaceControl float32, fc *PluckedFrame) pluckedInputSample {
	x0, x1 := pluckedStringSpan(box, spaceControl, closable, fc.RTL)
	sample := pluckedInputSample{
		spanW:  max(pluckedMinSpanDIP, x1-x0),
		origin: 0.5,
		dir:    1,
	}
	if !hasBounds || !p.hasPointer || !kernelbase.IsFiniteRect(box) || !kernelbase.IsFiniteRect(stripBox) || box.W <= 0 || box.H <= 0 {
		return sample
	}
	lx := stripBox.X + p.curStripX - box.X
	ly := stripBox.Y + p.curStripY - box.Y
	if kernelbase.IsFinite32(lx) && kernelbase.IsFinite32(ly) && lx >= -1 && lx <= box.W+1 && ly >= -1 && ly <= box.H+1 {
		sample.ptrInside = true
		if x1 > x0 {
			ratio := (lx - (x0 - box.X)) / (x1 - x0)
			if kernelbase.IsFinite32(ratio) {
				sample.origin = kernelbase.Clamp32(ratio, pluckedOriginMin, pluckedOriginMax)
			} else {
				sample.origin = pluckedOriginMin
			}
		}
		if !fc.ScrollChanged && fc.PointerMoved {
			sample.moved = true
		}
		recentVel := !p.lastMoveAt.IsZero() && fc.Now.Sub(p.lastMoveAt) <= fc.Timings.VelWindow
		if recentVel && p.velY < -pluckedUpwardDeltaDIP && kernelbase.Abs32(p.velY) > kernelbase.Abs32(p.velX)*pluckedUpwardRatio {
			sample.dir = -1
		} else if enteringHover && ly > box.H*pluckedBottomEntryFrac && (!recentVel || p.velY <= 0) {
			sample.dir = -1
		}
	}
	return sample
}

// UpdateItem advances one enabled non-dragged tab's PluckedString state machine
// and returns true if this tab is armed for a post-scroll or post-enable hover
// wake-up.
func (p *PluckedState) UpdateItem(
	st *PluckedString,
	closable, hovered, pressed, focusVis, pressCanceled, on bool,
	tabBounds, stripBounds Rect,
	hasBounds bool,
	spaceControl float32,
	fc *PluckedFrame,
) (armed bool) {
	if p == nil || st == nil || fc == nil {
		return false
	}
	if st.wasDragged || fc.ReEnabled {
		wasDragged := st.wasDragged
		st.wasDragged = false
		reveal := float32(0)
		if on || focusVis || (fc.Reduced && (hovered || pressed)) {
			reveal = 1
		}
		st.snapIdle(reveal, hovered, pressed, focusVis, on)
		st.armedHover = hovered && !fc.Reduced && (fc.ReEnabled || (wasDragged && !on && !focusVis))
		return st.armedHover
	}

	if fc.Reduced {
		reveal := float32(0)
		if on || hovered || pressed || focusVis {
			reveal = 1
		}
		st.snapIdle(reveal, hovered, pressed, focusVis, on)
		return false
	}

	hoverEdge, enteringPress, enteringFocus, enteringSelect := st.inputEdges(hovered, pressed, focusVis, on)
	var sample pluckedInputSample
	if hoverEdge || enteringPress || enteringFocus || enteringSelect {
		sample = p.sampleInput(tabBounds, stripBounds, hasBounds, closable, hovered && !st.wasHovered, spaceControl, fc)
	}

	pluckedThisFrame := false
	pressHandledSelection := st.pressPlucked && !pressed && st.wasPressed

	// Handle selection changes first so newly activated tabs show a full
	// indicator immediately while deactivated tabs never linger unfocused.
	if enteringSelect {
		st.setRevealImmediate(1)
		// Avoid restarting a second pluck when the same press-and-release
		// gesture just plucked this tab on press and committed selection on release.
		if !pressHandledSelection {
			st.origin = sample.origin
			scale := float32(0.65)
			if sample.ptrInside {
				scale = 0.78
			}
			st.pluck(fc.Now, sample.spanW, sample.dir*scale)
			pluckedThisFrame = true
		}
	} else if !on && st.wasSelected {
		if hovered || focusVis {
			st.clearMotion(1)
		} else {
			st.clearMotion(0)
		}
	}

	// Pointer hover enter, armed first-move, and leave.
	if hoverEdge {
		if fc.TouchGuarded || !sample.moved {
			st.armedHover = true
		} else {
			pluckedThisFrame = st.triggerHover(fc.Now, on, pluckedThisFrame, sample.spanW, sample.origin, sample.dir, fc.Timings.OpenDuration)
		}
	} else if !hovered && st.wasHovered {
		st.armedHover = false
		if !on && !focusVis {
			st.setRevealTarget(0, fc.Now, fc.Timings.CloseDuration)
		}
	}

	// Press and touch/pen tap feedback; canceled presses retract cleanly.
	if enteringPress {
		if !pluckedThisFrame {
			st.origin = sample.origin
			if !on {
				st.setRevealTarget(1, fc.Now, fc.Timings.OpenDuration)
				st.pluck(fc.Now, sample.spanW, 0.85)
			} else {
				st.pluck(fc.Now, sample.spanW, 0.65)
			}
			pluckedThisFrame = true
		}
		st.pressPlucked = true
	} else if !pressed {
		st.pressPlucked = false
	}
	if (pressCanceled || (st.wasPressed && !pressed)) && !on && !hovered && !focusVis {
		st.clearMotion(0)
	}

	// Keyboard focus shows immediately without reveal lag and gives a light pluck.
	if enteringFocus {
		if !on {
			st.setRevealImmediate(1)
		}
		if !pluckedThisFrame {
			st.origin = 0.5
			st.pluck(fc.Now, sample.spanW, 0.62)
		}
	} else if !focusVis && st.wasFocusVisible {
		if !on && !hovered {
			st.clearMotion(0)
		}
	}

	st.recordSnapshot(hovered, pressed, focusVis, on)
	return st.armedHover
}

// EndFrame finalizes armed-hover tracking, resets velocity when the pointer
// leaves the strip, and prunes strings for removed tabs.
func (p *PluckedState) EndFrame(itemCount int, anyArmed, stripHovered bool) {
	if p == nil {
		return
	}
	p.hasArmedHover = anyArmed
	if !stripHovered {
		p.leftStrip = true
		p.velX, p.velY = 0, 0
		p.lastMoveAt = time.Time{}
	}
	p.Prune(itemCount)
}

// Prune removes string entries not visited during the current frame generation
// and shrinks map capacity after large transient tab spikes.
func (p *PluckedState) Prune(_ int) {
	if p == nil || len(p.strings) == 0 {
		return
	}
	// Duplicate IDs can keep the item count high even after a tab vanishes.
	for id, st := range p.strings {
		if st.gen != p.gen {
			delete(p.strings, id)
		}
	}
	if len(p.strings) == 0 {
		p.strings = nil
		p.peakStrings = 0
		return
	}
	if p.peakStrings > maxReusablePluckedEntries && len(p.strings) <= p.peakStrings/4 {
		compact := make(map[string]*PluckedString, len(p.strings))
		for id, st := range p.strings {
			compact[id] = st
		}
		p.strings = compact
		p.peakStrings = len(compact)
	}
}

// EvalPluckedStroke evaluates the underline path endpoints, quadratic Bezier
// control point, reveal trim interval, and animation continuation flag for one
// Plucked tab at paint timestamp now.
func EvalPluckedStroke(r Rect, spaceControl float32, closable, rtl bool, st *PluckedString, now time.Time, on, reduced bool) PluckedStroke {
	if st == nil || !kernelbase.IsFiniteRect(r) || r.W <= 0 || r.H <= 0 {
		return PluckedStroke{}
	}
	rev, rActive := st.evalReveal(now, on, reduced)
	bend, bActive := st.evalBend(now, reduced)
	needFrame := !reduced && (rActive || (rev > 0.001 && bActive))
	if rev <= 0.001 {
		return PluckedStroke{NeedFrame: needFrame}
	}
	sx0, sx1 := pluckedStringSpan(r, spaceControl, closable, rtl)
	if !kernelbase.IsFinite32(sx0) || !kernelbase.IsFinite32(sx1) || sx1-sx0 <= 2 {
		return PluckedStroke{NeedFrame: needFrame}
	}
	restY := r.Y + r.H
	if !kernelbase.IsFinite32(restY) {
		return PluckedStroke{NeedFrame: needFrame}
	}
	origin := kernelbase.Clamp01(st.origin)
	stroke := PluckedStroke{
		Draw:      true,
		NeedFrame: needFrame,
		Flat:      !kernelbase.IsFinite32(bend) || kernelbase.Abs32(bend) < pluckedFlatEpsilonDIP,
		X0:        sx0,
		X1:        sx1,
		RestY:     restY,
	}
	if !stroke.Flat {
		stroke.CtrlX = sx0 + origin*(sx1-sx0)
		stroke.CtrlY = restY + 2*bend
		if !kernelbase.IsFinite32(stroke.CtrlX) || !kernelbase.IsFinite32(stroke.CtrlY) {
			stroke.Flat = true
			stroke.CtrlX = 0
			stroke.CtrlY = 0
		}
	}
	if rev < 0.999 {
		from := kernelbase.Clamp01(origin * (1 - rev))
		to := kernelbase.Clamp01(origin + (1-origin)*rev)
		if to < from {
			to = from
		}
		stroke.Trim = true
		stroke.TrimFrom = from
		stroke.TrimTo = to
	}
	return stroke
}

func (s *PluckedString) setRevealImmediate(target float32) {
	s.revealFrom = target
	s.revealTarget = target
	s.revealStart = time.Time{}
	s.revealDur = 0
}

func (s *PluckedString) clearMotion(reveal float32) {
	s.ringStart = time.Time{}
	s.ringDuration = 0
	s.amplitude = 0
	s.setRevealImmediate(reveal)
}

func (s *PluckedString) snapIdle(reveal float32, hovered, pressed, focusVis, selected bool) {
	s.clearMotion(reveal)
	s.armedHover = false
	s.pressPlucked = false
	s.recordSnapshot(hovered, pressed, focusVis, selected)
}

func (s *PluckedString) recordSnapshot(hovered, pressed, focusVis, selected bool) {
	s.wasHovered = hovered
	s.wasPressed = pressed
	s.wasFocusVisible = focusVis
	s.wasSelected = selected
}

func (s *PluckedString) currentReveal(now time.Time) float32 {
	v, _ := s.evalReveal(now, false, false)
	return v
}

func (s *PluckedString) setRevealTarget(target float32, now time.Time, baseDur time.Duration) {
	cur := s.currentReveal(now)
	if kernelbase.Abs32(target-cur) <= 0.001 || baseDur <= 0 {
		s.setRevealImmediate(target)
		return
	}
	if s.revealTarget == target && s.revealDur > 0 && !s.revealStart.IsZero() && now.Sub(s.revealStart) < s.revealDur {
		return
	}
	scaled := time.Duration(float64(baseDur) * float64(kernelbase.Abs32(target-cur)))
	if scaled <= 0 {
		s.setRevealImmediate(target)
		return
	}
	s.revealFrom = cur
	s.revealTarget = target
	s.revealStart = now
	s.revealDur = scaled
}

func (s *PluckedString) pluck(now time.Time, spanW, scale float32) {
	dur := pluckedRingDuration(spanW)
	amp := pluckedBendDepth(spanW) * kernelbase.FiniteOrZero32(scale)
	if dur <= 0 || !kernelbase.IsFinite32(amp) || kernelbase.Abs32(amp) < pluckedFlatEpsilonDIP {
		return
	}
	s.ringStart = now
	s.ringDuration = dur
	s.amplitude = amp
}

func (s *PluckedString) triggerHover(now time.Time, on, pluckedThisFrame bool, spanW, origin, dir float32, openDur time.Duration) bool {
	s.origin = origin
	s.armedHover = false
	if !on {
		s.setRevealTarget(1, now, openDur)
		s.pluck(now, spanW, dir)
		return true
	}
	if !pluckedThisFrame {
		s.pluck(now, spanW, dir*0.68)
		return true
	}
	return pluckedThisFrame
}

func (s *PluckedString) evalReveal(now time.Time, selected, reduced bool) (float32, bool) {
	if selected {
		return 1, false
	}
	if reduced || s.revealDur <= 0 || s.revealStart.IsZero() {
		return kernelbase.Clamp01(s.revealTarget), false
	}
	elapsed := now.Sub(s.revealStart)
	if elapsed <= 0 {
		return kernelbase.Clamp01(s.revealFrom), true
	}
	if elapsed >= s.revealDur {
		return kernelbase.Clamp01(s.revealTarget), false
	}
	t := float32(float64(elapsed) / float64(s.revealDur))
	return kernelbase.Clamp01(s.revealFrom + (s.revealTarget-s.revealFrom)*kernelbase.EaseOutCubic(t)), true
}

func (s *PluckedString) evalBend(now time.Time, reduced bool) (float32, bool) {
	if reduced || s.ringStart.IsZero() || s.ringDuration <= 0 || !kernelbase.IsFinite32(s.amplitude) || kernelbase.Abs32(s.amplitude) < pluckedFlatEpsilonDIP {
		return 0, false
	}
	elapsed := now.Sub(s.ringStart)
	if elapsed <= 0 {
		return 0, true
	}
	if elapsed >= s.ringDuration {
		return 0, false
	}
	progress := float64(elapsed) / float64(s.ringDuration)
	return s.amplitude * pluckedOscillation(progress), true
}

// pluckedOscillation rises smoothly from 0 to 1 over the initial pluck attack,
// then rings with exponential decay to an exact zero crossing at progress == 1.
func pluckedOscillation(progress float64) float32 {
	if math.IsNaN(progress) || progress <= 0 || progress >= 1 {
		return 0
	}
	if progress < pluckedAttackFrac {
		return float32(math.Sin((math.Pi * 0.5) * (progress / pluckedAttackFrac)))
	}
	u := (progress - pluckedAttackFrac) / (1 - pluckedAttackFrac)
	return float32(math.Exp(-pluckedDecayRate*u) * math.Cos(pluckedOscHalfCycles*math.Pi*u))
}

func pluckedRingDuration(spanW float32) time.Duration {
	span := max(pluckedMinSpanDIP, kernelbase.NonNegFinite32(spanW))
	sec := float64(span) * pluckedSecPerDIP
	if sec < pluckedMinRingSec {
		sec = pluckedMinRingSec
	} else if sec > pluckedMaxRingSec {
		sec = pluckedMaxRingSec
	}
	return time.Duration(sec * float64(time.Second))
}

func pluckedBendDepth(spanW float32) float32 {
	span := max(pluckedMinSpanDIP, kernelbase.NonNegFinite32(spanW))
	d := span / pluckedDepthDivisor
	if d < pluckedMinDepthDIP {
		return pluckedMinDepthDIP
	}
	if d > pluckedMaxDepthDIP {
		return pluckedMaxDepthDIP
	}
	return d
}

func pluckedStringSpan(r Rect, spaceControl float32, closable, rtl bool) (float32, float32) {
	if !kernelbase.IsFiniteRect(r) || r.W <= 4 {
		x := kernelbase.FiniteOrZero32(r.X)
		return x, x
	}
	spaceControl = kernelbase.PosFiniteOrDefault32(spaceControl, 12)
	startInset := spaceControl
	endInset := spaceControl
	if closable {
		if rtl {
			startInset = max(float32(0), spaceControl-2)
		} else {
			endInset = max(float32(0), spaceControl-2)
		}
	}
	if r.W <= startInset+endInset+pluckedMinSpanDIP {
		inset := max(float32(2), (r.W-pluckedMinSpanDIP)*0.5)
		startInset, endInset = inset, inset
	}
	x0 := r.X + startInset
	x1 := r.X + r.W - endInset
	if !kernelbase.IsFinite32(x0) || !kernelbase.IsFinite32(x1) || x1 <= x0 {
		return r.X, r.X
	}
	return x0, x1
}
