package tabs

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// Plucked underline geometry keeps the visible tab row at 36 DIP (31 DIP in
	// Compact) and places the resting string directly on the horizontal seam at
	// exact integer y = tabRowHeight(o) (covering the 1 DIP seam flush at rest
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
)

func pluckedSwingRoomFor(o Options) float32 {
	if o.Compact {
		return pluckedCompactSwingRoom
	}
	return pluckedSwingRoom
}

func pluckedSeamColor(o Options, tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		return tok.Border.Hairline
	}
	if o.Compact && tok.Mode == theme.AppearanceDark {
		return tok.Border.Hairline
	}
	return tok.Border.Subtle
}

const (
	// Plucked string reveal and pointer velocity sampling windows.
	pluckedOpenDuration  = 138 * time.Millisecond
	pluckedCloseDuration = 108 * time.Millisecond
	pluckedTouchGuard    = theme.DurationPress
	pluckedVelWindow     = 90 * time.Millisecond
)

type tabStringState struct {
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

type tabsPluckedState struct {
	strings map[string]*tabStringState
	path    ui.Path
	gen     uint64

	// Strip-level pointer and device tracking driven via passive HandleInput
	// (returning false so native scrolling/touch panning and clicks are never
	// intercepted, and zero flagTrackPointer rebuilds are requested while idle)
	// paired with ObserveInput for pointer releases.
	hasPointer     bool
	leftStrip      bool
	curStripX      float32
	curStripY      float32
	velX           float32
	velY           float32
	lastMoveAt     time.Time
	moveSeq        uint64
	seenMoveSeq    uint64
	hasArmedHover  bool
	hasScroll      bool
	lastScrollX    float32
	lastDownDevice ui.PointerType
	lastTouchUp    time.Time
	wasDisabled    bool
	handleInput    func(ui.InputEvent) bool
	observeInput   func(ui.InputEvent)
}

func (p *tabsPluckedState) reset() {
	clear(p.strings)
	p.strings = nil
	p.resetInputState()
	p.wasDisabled = false
}

func (p *tabsPluckedState) resetInputState() {
	p.hasPointer = false
	p.leftStrip = false
	p.curStripX = 0
	p.curStripY = 0
	p.velX = 0
	p.velY = 0
	p.lastMoveAt = time.Time{}
	p.hasArmedHover = false
	p.hasScroll = false
	p.lastScrollX = 0
	p.lastDownDevice = 0
	p.lastTouchUp = time.Time{}
}

// onStripHandleInput passively records real pointer coordinates, continuous
// movement direction, and pointer device type without setting flagTrackPointer
// or intercepting native clicks, drags, or touch scrolling. It returns true
// only once when a genuine pointer move needs to wake an armed post-scroll tab.
func (p *tabsPluckedState) onStripHandleInput(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerMove:
		prevHas := p.hasPointer && !p.leftStrip
		prevX, prevY := p.curStripX, p.curStripY
		p.curStripX, p.curStripY = ev.X, ev.Y
		p.hasPointer = true
		p.leftStrip = false
		if !prevHas {
			p.velX, p.velY = 0, 0
			p.lastMoveAt = time.Time{}
			p.moveSeq++
			if p.hasArmedHover {
				p.hasArmedHover = false
				return true
			}
			return false
		}
		dx, dy := ev.X-prevX, ev.Y-prevY
		if uimath.Abs32(dx) <= pluckedMoveEpsilonDIP && uimath.Abs32(dy) <= pluckedMoveEpsilonDIP {
			return false
		}
		if p.lastMoveAt.IsZero() || ev.Time.Sub(p.lastMoveAt) > pluckedVelWindow ||
			(dx*p.velX < 0) || (dy*p.velY < 0) {
			p.velX, p.velY = dx, dy
		} else {
			p.velX = p.velX*pluckedVelDecay + dx
			p.velY = p.velY*pluckedVelDecay + dy
		}
		p.lastMoveAt = ev.Time
		p.moveSeq++
		if p.hasArmedHover {
			p.hasArmedHover = false
			return true
		}
		return false
	case ui.InputPointerDown:
		p.curStripX, p.curStripY = ev.X, ev.Y
		p.hasPointer = true
		p.velX, p.velY = 0, 0
		p.lastDownDevice = ev.Pointer
		return false
	}
	return false
}

// onStripObserveInput catches PointerUp (including rapid touch taps that press
// and release within a single gesture and canceled presses) at the strip level
// so emulated mouse hover suppression does not depend on tab iteration order or
// whether the pressed tab stayed enabled.
func (p *tabsPluckedState) onStripObserveInput(ev ui.InputEvent) {
	if ev.Kind != ui.InputPointerUp {
		return
	}
	if p.lastDownDevice == ui.PointerTouch || p.lastDownDevice == ui.PointerPen {
		p.lastTouchUp = ev.Time
	}
	p.lastDownDevice = 0
	p.curStripX, p.curStripY = ev.X, ev.Y
	p.hasPointer = true
}

func (p *tabsPluckedState) stringFor(id string, selected bool) *tabStringState {
	if p.strings == nil {
		p.strings = make(map[string]*tabStringState)
	}
	if st, ok := p.strings[id]; ok {
		return st
	}
	reveal := float32(0)
	if selected {
		reveal = 1
	}
	st := &tabStringState{
		origin:       0.5,
		revealFrom:   reveal,
		revealTarget: reveal,
		wasSelected:  selected,
	}
	p.strings[id] = st
	return st
}

func (s *tabStringState) setRevealImmediate(target float32) {
	s.revealFrom = target
	s.revealTarget = target
	s.revealStart = time.Time{}
	s.revealDur = 0
}

func (s *tabStringState) clearMotion(reveal float32) {
	s.ringStart = time.Time{}
	s.ringDuration = 0
	s.amplitude = 0
	s.setRevealImmediate(reveal)
}

func (s *tabStringState) snapIdle(reveal float32, hovered, pressed, focusVis, selected bool) {
	s.clearMotion(reveal)
	s.armedHover = false
	s.pressPlucked = false
	s.recordSnapshot(hovered, pressed, focusVis, selected)
}

func (s *tabStringState) recordSnapshot(hovered, pressed, focusVis, selected bool) {
	s.wasHovered = hovered
	s.wasPressed = pressed
	s.wasFocusVisible = focusVis
	s.wasSelected = selected
}

func (s *tabStringState) currentReveal(now time.Time) float32 {
	v, _ := s.evalReveal(now, false, false)
	return v
}

func (s *tabStringState) setRevealTarget(target float32, now time.Time, baseDur time.Duration) {
	cur := s.currentReveal(now)
	if uimath.Abs32(target-cur) <= 0.001 || baseDur <= 0 {
		s.setRevealImmediate(target)
		return
	}
	if s.revealTarget == target && s.revealDur > 0 && !s.revealStart.IsZero() && now.Sub(s.revealStart) < s.revealDur {
		return
	}
	scaled := time.Duration(float64(baseDur) * float64(uimath.Abs32(target-cur)))
	if scaled <= 0 {
		s.setRevealImmediate(target)
		return
	}
	s.revealFrom = cur
	s.revealTarget = target
	s.revealStart = now
	s.revealDur = scaled
}

func (s *tabStringState) pluck(now time.Time, spanW, scale float32) {
	dur := pluckedRingDuration(spanW)
	amp := pluckedBendDepth(spanW) * scale
	if dur <= 0 || uimath.Abs32(amp) < pluckedFlatEpsilonDIP {
		return
	}
	s.ringStart = now
	s.ringDuration = dur
	s.amplitude = amp
}

func (s *tabStringState) triggerHover(now time.Time, on, pluckedThisFrame bool, spanW, origin, dir float32) bool {
	s.origin = origin
	s.armedHover = false
	if !on {
		s.setRevealTarget(1, now, pluckedOpenDuration)
		s.pluck(now, spanW, dir)
		return true
	}
	if !pluckedThisFrame {
		s.pluck(now, spanW, dir*0.68)
		return true
	}
	return pluckedThisFrame
}

func (s *tabStringState) evalReveal(now time.Time, selected, reduced bool) (float32, bool) {
	if selected {
		return 1, false
	}
	if reduced || s.revealDur <= 0 || s.revealStart.IsZero() {
		return uimath.Clamp01(s.revealTarget), false
	}
	elapsed := now.Sub(s.revealStart)
	if elapsed <= 0 {
		return uimath.Clamp01(s.revealFrom), true
	}
	if elapsed >= s.revealDur {
		return uimath.Clamp01(s.revealTarget), false
	}
	t := float32(float64(elapsed) / float64(s.revealDur))
	return uimath.Clamp01(s.revealFrom + (s.revealTarget-s.revealFrom)*easeOutCubic32(t)), true
}

func (s *tabStringState) evalBend(now time.Time, reduced bool) (float32, bool) {
	if reduced || s.ringStart.IsZero() || s.ringDuration <= 0 || uimath.Abs32(s.amplitude) < pluckedFlatEpsilonDIP {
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
	if progress <= 0 || progress >= 1 {
		return 0
	}
	if progress < pluckedAttackFrac {
		return float32(math.Sin((math.Pi * 0.5) * (progress / pluckedAttackFrac)))
	}
	u := (progress - pluckedAttackFrac) / (1 - pluckedAttackFrac)
	return float32(math.Exp(-pluckedDecayRate*u) * math.Cos(pluckedOscHalfCycles*math.Pi*u))
}

func pluckedRingDuration(spanW float32) time.Duration {
	sec := float64(max(pluckedMinSpanDIP, spanW)) * pluckedSecPerDIP
	if sec < pluckedMinRingSec {
		sec = pluckedMinRingSec
	} else if sec > pluckedMaxRingSec {
		sec = pluckedMaxRingSec
	}
	return time.Duration(sec * float64(time.Second))
}

func pluckedBendDepth(spanW float32) float32 {
	d := max(pluckedMinSpanDIP, spanW) / pluckedDepthDivisor
	if d < pluckedMinDepthDIP {
		return pluckedMinDepthDIP
	}
	if d > pluckedMaxDepthDIP {
		return pluckedMaxDepthDIP
	}
	return d
}

func pluckedStringSpan(r ui.Rect, closable, rtl bool) (float32, float32) {
	if r.W <= 4 {
		return r.X, r.X
	}
	startInset := theme.SpaceControl
	endInset := theme.SpaceControl
	if closable {
		if rtl {
			startInset = theme.SpaceControl - 2
		} else {
			endInset = theme.SpaceControl - 2
		}
	}
	if r.W <= startInset+endInset+pluckedMinSpanDIP {
		inset := max(float32(2), (r.W-pluckedMinSpanDIP)*0.5)
		startInset, endInset = inset, inset
	}
	x0 := r.X + startInset
	x1 := r.X + r.W - endInset
	if x1 <= x0 {
		return r.X, r.X
	}
	return x0, x1
}

type pluckedColors struct {
	selectedStroke   ui.Color
	selectedWidth    float32
	hoverStroke      ui.Color
	pressedStroke    ui.Color
	inactiveWidth    float32
	disabledSelected ui.Color
}

func resolvePluckedColors(o Options, tok theme.Tokens, mark ui.Color) pluckedColors {
	c := pluckedColors{
		selectedStroke:   mark,
		selectedWidth:    2,
		hoverStroke:      tok.Text.Muted,
		pressedStroke:    tok.Text.Primary,
		inactiveWidth:    1.5,
		disabledSelected: tok.Disabled.Icon,
	}
	if tok.HighContrast {
		c.selectedWidth = 2.25
		c.inactiveWidth = 1.75
	}
	if o.Accent.A != 0 {
		tone := tok.ToneFromSeed(o.Accent)
		c.hoverStroke = paintutil.FitInk(tone.Border, tok.Surface.Canvas, theme.ContrastNonText, tone.Mark)
		c.pressedStroke = tone.Mark
	}
	return c
}

type pluckedFrameContext struct {
	now           time.Time
	stripBox      ui.Rect
	stripMeasured bool
	scrollChanged bool
	pointerMoved  bool
	touchGuarded  bool
	reEnabled     bool
	rtl           bool
	reduced       bool
}

type pluckedInputSample struct {
	spanW     float32
	origin    float32
	dir       float32
	ptrInside bool
	moved     bool
}

func samplePluckedInput(p *tabsPluckedState, el, stripRow ui.Element, closable bool, enteringHover bool, fc *pluckedFrameContext) pluckedInputSample {
	box := el.LayoutBounds()
	x0, x1 := pluckedStringSpan(box, closable, fc.rtl)
	sample := pluckedInputSample{
		spanW:  max(pluckedMinSpanDIP, x1-x0),
		origin: 0.5,
		dir:    1,
	}
	if !p.hasPointer || box.W <= 0 || box.H <= 0 {
		return sample
	}
	if !fc.stripMeasured {
		fc.stripBox = stripRow.LayoutBounds()
		fc.stripMeasured = true
	}
	lx := fc.stripBox.X + p.curStripX - box.X
	ly := fc.stripBox.Y + p.curStripY - box.Y
	if lx >= -1 && lx <= box.W+1 && ly >= -1 && ly <= box.H+1 {
		sample.ptrInside = true
		if x1 > x0 {
			sample.origin = clampRange32((lx-(x0-box.X))/(x1-x0), pluckedOriginMin, pluckedOriginMax)
		}
		if !fc.scrollChanged && fc.pointerMoved {
			sample.moved = true
		}
		recentVel := !p.lastMoveAt.IsZero() && fc.now.Sub(p.lastMoveAt) <= pluckedVelWindow
		if recentVel && p.velY < -pluckedUpwardDeltaDIP && uimath.Abs32(p.velY) > uimath.Abs32(p.velX)*pluckedUpwardRatio {
			sample.dir = -1
		} else if enteringHover && ly > box.H*pluckedBottomEntryFrac && (!recentVel || p.velY <= 0) {
			sample.dir = -1
		}
	}
	return sample
}

type pluckedDrawSpec struct {
	st        *tabStringState
	on        bool
	closable  bool
	strokeCol ui.Color
	strokeW   float32
}

func stepPluckedStrings(
	c *ui.Context,
	local *tabsLocal,
	stripRow, listEl ui.Element,
	elements []ui.Element,
	items []Item,
	selectedIdx int,
	dragFrom int,
	o Options,
	tok theme.Tokens,
	mark ui.Color,
	rtl, reduced, windowHidden bool,
) {
	p := &local.plucked
	if o.Variant != Plucked || len(items) == 0 {
		if len(p.strings) > 0 || p.hasPointer || p.hasScroll || p.wasDisabled {
			p.reset()
		}
		return
	}

	now := c.Now()
	p.gen++
	colors := resolvePluckedColors(o, tok, mark)
	swingRoom := pluckedSwingRoomFor(o)

	// Hidden windows clear all transient motion and stop scheduling frames
	// while retaining selected ownership so re-showing never resurrects an old ring.
	if windowHidden {
		p.resetInputState()
		for i, item := range items {
			on := selectedIdx >= 0 && selectedIdx == i
			st := p.stringFor(item.ID, on)
			st.gen = p.gen
			reveal := float32(0)
			if on {
				reveal = 1
			}
			st.snapIdle(reveal, false, false, false, on)
			st.wasDragged = false
		}
		p.pruneStrings(len(items))
		return
	}

	var specsBuf [4]pluckedDrawSpec
	var drawElsBuf [4]ui.Element
	specs := specsBuf[:0]
	drawEls := drawElsBuf[:0]

	// Disabled tabs keep a static muted mark on the selected page and seed
	// current hover snapshots so re-enabling does not pluck under a still cursor.
	if o.Disabled {
		p.resetInputState()
		p.wasDisabled = true
		for i, item := range items {
			el := elements[i]
			on := selectedIdx >= 0 && selectedIdx == i
			st := p.stringFor(item.ID, on)
			st.gen = p.gen
			reveal := float32(0)
			if on {
				reveal = 1
			}
			st.snapIdle(reveal, el.Hovered(), false, false, on)
			st.wasDragged = false
			if on {
				drawEls = append(drawEls, el)
				specs = append(specs, pluckedDrawSpec{
					st:        st,
					on:        true,
					closable:  item.Closable,
					strokeCol: colors.disabledSelected,
					strokeW:   colors.selectedWidth,
				})
			}
		}
		attachPluckedListDraw(c, listEl, drawEls, specs, &p.path, swingRoom, rtl, true, now, motion.FramePace{})
		p.pruneStrings(len(items))
		return
	}

	if !reduced {
		if p.handleInput == nil {
			p.handleInput = p.onStripHandleInput
		}
		if p.observeInput == nil {
			p.observeInput = p.onStripObserveInput
		}
		stripRow.HandleInput(p.handleInput).ObserveInput(p.observeInput)
	}

	dragging := dragFrom >= 0
	scrollX := local.strip.X
	scrollChanged := p.hasScroll && uimath.Abs32(scrollX-p.lastScrollX) > 0.01
	p.hasScroll = true
	p.lastScrollX = scrollX

	pointerMoved := p.moveSeq != p.seenMoveSeq
	p.seenMoveSeq = p.moveSeq

	reEnabled := p.wasDisabled
	p.wasDisabled = false

	fc := pluckedFrameContext{
		now:           now,
		scrollChanged: scrollChanged,
		pointerMoved:  pointerMoved,
		touchGuarded:  !p.lastTouchUp.IsZero() && now.Sub(p.lastTouchUp) < pluckedTouchGuard,
		reEnabled:     reEnabled,
		rtl:           rtl,
		reduced:       reduced,
	}

	var pace motion.FramePace
	if !reduced {
		pace = motion.PaceOf(c, motion.CadenceInteractive)
	}

	anyArmed := false
	for i, item := range items {
		el := elements[i]
		// selectedIdx is already resolved after drag suppression in Tabs; only
		// an actively lifted tab hides its string underneath the dragged card.
		on := selectedIdx >= 0 && selectedIdx == i
		st := p.stringFor(item.ID, on)
		st.gen = p.gen

		if item.Disabled || el.IsDisabled() {
			st.snapIdle(0, false, false, false, false)
			st.wasDragged = false
			continue
		}

		if dragging {
			if i == dragFrom {
				st.snapIdle(0, false, false, el.FocusVisible(), on)
				st.wasDragged = true
				continue
			}
			reveal := float32(0)
			if on {
				reveal = 1
			}
			st.snapIdle(reveal, false, false, el.FocusVisible(), on)
		} else {
			updatePluckedTab(p, st, el, stripRow, item, on, &fc)
			if st.armedHover {
				anyArmed = true
			}
		}

		revNow, revActive := st.evalReveal(now, on, reduced)
		if !on && revNow <= 0.001 && !revActive {
			continue
		}
		strokeCol, strokeW := colors.hoverStroke, colors.inactiveWidth
		if on {
			strokeCol, strokeW = colors.selectedStroke, colors.selectedWidth
		} else if st.wasPressed {
			strokeCol = colors.pressedStroke
		}
		drawEls = append(drawEls, el)
		specs = append(specs, pluckedDrawSpec{
			st:        st,
			on:        on,
			closable:  item.Closable,
			strokeCol: strokeCol,
			strokeW:   strokeW,
		})
	}

	attachPluckedListDraw(c, listEl, drawEls, specs, &p.path, swingRoom, rtl, reduced, now, pace)

	p.hasArmedHover = anyArmed
	if !stripRow.Hovered() {
		p.leftStrip = true
		p.velX, p.velY = 0, 0
		p.lastMoveAt = time.Time{}
	}
	p.pruneStrings(len(items))
}

func (p *tabsPluckedState) pruneStrings(itemCount int) {
	if len(p.strings) <= itemCount {
		return
	}
	for id, st := range p.strings {
		if st.gen != p.gen {
			delete(p.strings, id)
		}
	}
}

func updatePluckedTab(
	p *tabsPluckedState,
	st *tabStringState,
	el, stripRow ui.Element,
	item Item,
	on bool,
	fc *pluckedFrameContext,
) {
	hovered := el.Hovered()
	pressed := el.Pressed()
	focusVis := el.FocusVisible()

	if st.wasDragged {
		st.wasDragged = false
		reveal := float32(0)
		if on {
			reveal = 1
		}
		st.snapIdle(reveal, hovered, pressed, focusVis, on)
		return
	}

	if fc.reEnabled {
		reveal := float32(0)
		if on {
			reveal = 1
		}
		st.snapIdle(reveal, hovered, pressed, focusVis, on)
		if hovered && !fc.reduced {
			st.armedHover = true
		}
		return
	}

	if fc.reduced {
		reveal := float32(0)
		if on || hovered || pressed || focusVis {
			reveal = 1
		}
		st.snapIdle(reveal, hovered, pressed, focusVis, on)
		return
	}

	enteringHover := hovered && !st.wasHovered
	enteringPress := pressed && !st.wasPressed
	enteringSelect := on && !st.wasSelected
	enteringFocus := focusVis && !st.wasFocusVisible
	needSample := enteringHover || (hovered && st.armedHover) || enteringPress || enteringSelect || enteringFocus

	var sample pluckedInputSample
	if needSample {
		sample = samplePluckedInput(p, el, stripRow, item.Closable, enteringHover, fc)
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
			st.pluck(fc.now, sample.spanW, sample.dir*scale)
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
	if enteringHover || (hovered && st.armedHover) {
		if fc.touchGuarded || !sample.moved {
			st.armedHover = true
		} else {
			pluckedThisFrame = st.triggerHover(fc.now, on, pluckedThisFrame, sample.spanW, sample.origin, sample.dir)
		}
	} else if !hovered && st.wasHovered {
		st.armedHover = false
		if !on && !focusVis {
			st.setRevealTarget(0, fc.now, pluckedCloseDuration)
		}
	}

	// Press and touch/pen tap feedback; canceled presses retract cleanly.
	if enteringPress {
		if !pluckedThisFrame {
			st.origin = sample.origin
			if !on {
				st.setRevealTarget(1, fc.now, pluckedOpenDuration)
				st.pluck(fc.now, sample.spanW, 0.85)
			} else {
				st.pluck(fc.now, sample.spanW, 0.65)
			}
			pluckedThisFrame = true
		}
		st.pressPlucked = true
	} else if !pressed {
		st.pressPlucked = false
	}
	if el.PressCanceled() && !on && !hovered && !focusVis {
		st.clearMotion(0)
	}

	// Keyboard focus shows immediately without reveal lag and gives a light pluck.
	if enteringFocus {
		if !on {
			st.setRevealImmediate(1)
		}
		if !pluckedThisFrame {
			st.origin = 0.5
			st.pluck(fc.now, sample.spanW, 0.62)
		}
	} else if !focusVis && st.wasFocusVisible {
		if !on && !hovered {
			st.clearMotion(0)
		}
	}

	st.recordSnapshot(hovered, pressed, focusVis, on)
}

func attachPluckedListDraw(
	c *ui.Context,
	listEl ui.Element,
	drawEls []ui.Element,
	specs []pluckedDrawSpec,
	path *ui.Path,
	swingRoom float32,
	rtl, reduced bool,
	_ time.Time,
	pace motion.FramePace,
) {
	if !listEl.Valid() || len(specs) == 0 {
		return
	}
	listEl.DrawOver(func(painter *ui.Painter, listRect ui.Rect) {
		if !listEl.Valid() {
			return
		}
		lb := listEl.LayoutBounds()
		if lb.W <= 0 || lb.H <= 0 {
			return
		}
		t := painter.Now()
		vis := painter.Visible()
		needFrame := false
		for i, sp := range specs {
			el := drawEls[i]
			if !el.Valid() {
				continue
			}
			tb := el.LayoutBounds()
			if tb.W <= 0 || tb.H <= 0 {
				continue
			}
			r := ui.Rect{
				X: listRect.X + (tb.X - lb.X),
				Y: listRect.Y + (tb.Y - lb.Y),
				W: tb.W,
				H: tb.H,
			}
			paintBox := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H + swingRoom}
			if !paintutil.VisibleOverlap(paintBox, vis) {
				continue
			}
			rev, rActive := sp.st.evalReveal(t, sp.on, reduced)
			bend, bActive := sp.st.evalBend(t, reduced)
			if rev > 0.001 {
				sx0, sx1 := pluckedStringSpan(r, sp.closable, rtl)
				if sx1-sx0 > 2 {
					restY := r.Y + r.H
					path.Reset().Cap(ui.RoundCap).MoveTo(sx0, restY)
					if uimath.Abs32(bend) < pluckedFlatEpsilonDIP {
						path.LineTo(sx1, restY)
					} else {
						ctrlX := sx0 + sp.st.origin*(sx1-sx0)
						ctrlY := restY + 2*bend
						path.QuadTo(ctrlX, ctrlY, sx1, restY)
					}
					if rev < 0.999 {
						from := sp.st.origin * (1 - rev)
						to := sp.st.origin + (1-sp.st.origin)*rev
						path.Trim(from, to)
					}
					painter.StrokePath(path, sp.strokeW, sp.strokeCol)
				}
			}
			if !reduced && (rActive || (rev > 0.001 && bActive)) && paintutil.PaintActive(c, paintBox, vis) {
				needFrame = true
			}
		}
		if needFrame {
			motion.RequestFrame(painter, pace)
		}
	})
}

func clampRange32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func easeOutCubic32(t float32) float32 {
	u := 1 - uimath.Clamp01(t)
	return 1 - u*u*u
}
