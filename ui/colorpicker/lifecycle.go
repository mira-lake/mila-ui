package colorpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type panelGeom struct {
	startX    float32
	top       float32
	bottom    float32
	above     bool
	width     float32
	maxHeight float32
}

type panelFreeze struct {
	exiting   *ui.Signal[bool]
	viewCol   *ui.Signal[s.Color]
	viewDraft *ui.Signal[string]
	hsv       colorcore.HSVA
	format    Format
	invalid   bool
	clamped   bool
	bg        s.Color
	swatches  []s.Color
	geom      panelGeom
}

func (f *panelFreeze) isExitingPeek() bool {
	return f != nil && f.exiting.Peek()
}

func (f *panelFreeze) readHSV(st *State) colorcore.HSVA {
	if f != nil && f.exiting.Get() {
		return f.hsv
	}
	st.trackHSV()
	return st.hsv
}

func (f *panelFreeze) peekHSV(st *State) colorcore.HSVA {
	if f != nil && f.exiting.Peek() {
		return f.hsv
	}
	return st.hsv
}

func (f *panelFreeze) readFormat(st *State) Format {
	if f != nil && f.exiting.Get() {
		return f.format
	}
	return st.Format()
}

func (f *panelFreeze) readInvalid(st *State) bool {
	if f != nil && f.exiting.Get() {
		return f.invalid
	}
	return st.Invalid()
}

func (f *panelFreeze) readClamped(st *State) bool {
	if f != nil && f.exiting.Get() {
		return f.clamped
	}
	return st.Clamped()
}

func (f *panelFreeze) capture(st *State, bgFn func() s.Color, readSwatches func() []s.Color, geom panelGeom) {
	f.hsv = st.hsv
	f.format = st.format
	f.invalid = st.invalid
	f.clamped = st.gamutClamped
	if bgFn != nil {
		f.bg = ui.Untrack(bgFn)
	} else {
		f.bg = s.Color{}
	}
	f.swatches = ui.Untrack(readSwatches)
	f.geom = geom
}

func (f *panelFreeze) syncLive(st *State, colSig *ui.Signal[s.Color]) {
	if col := colSig.Peek(); f.viewCol.Peek() != col {
		f.viewCol.Set(col)
	}
	if d := st.draftSig.Peek(); f.viewDraft.Peek() != d {
		f.viewDraft.Set(d)
	}
}

type pickerSyncSnap struct {
	tokenStamp     uint64
	rawColor       s.Color
	resolved       colorcore.RGBA8
	rev            uint64
	offscreenCheck uint64
	format         Format
	open           bool
	disabled       bool
	hidden         bool
	inView         bool
	laidOut        bool
}

type pickerLifecycle struct {
	c            *ui.Context
	st           *State
	colSig       *ui.Signal[s.Color]
	hasColor     bool
	opts         Options
	trigger      ui.Element
	disProbe     ui.Element
	tokens       ui.Reader[*theme.Tokens]
	effDisabled  ui.Reader[bool]
	readReadOnly func() bool
	readSwatches func() []s.Color
	reduced      ui.Reader[bool]
	winHidden    ui.Reader[bool]
	winActive    ui.Reader[bool]
	trigInView   ui.Reader[bool]
	laidOutSig   *ui.Signal[bool]
	geomMemo     *ui.Memo[panelGeom]

	popOpen      *ui.Signal[bool]
	exiting      *ui.Signal[bool]
	panelGen     *ui.Signal[uint64]
	bodyGen      uint64
	panelOpacity *ui.Animated
	panelScale   *ui.Animated
	freeze       *panelFreeze

	activePanel         ui.Element
	firstFocusEl        ui.Element
	activePreedit       *overlay.PreeditTracker
	cancelDrags         map[uint64]func()
	nextCancelID        uint64
	menuOpenCount       int
	alive               bool
	retired             bool
	reportedOpen        bool
	initialOpening      bool
	pressOnTrigger      bool
	mountedDuringEscape bool
	reconciling         bool
}

func (p *pickerLifecycle) isDisabledNow() bool {
	return !p.hasColor || paintutil.DisabledNow(p.trigger, p.disProbe)
}

func (p *pickerLifecycle) offscreenNow() bool {
	return p.laidOutSig.Peek() && !p.trigInView.Peek()
}

func (p *pickerLifecycle) canShowNow() bool {
	return p.alive && p.trigger.Valid() && !p.isDisabledNow() && !p.winHidden.Peek() && !p.offscreenNow()
}

func (p *pickerLifecycle) canAnimate() bool {
	return !p.reduced.Peek() && p.alive && !p.retired && p.winActive.Peek() && !p.winHidden.Peek()
}

func (p *pickerLifecycle) registerDragCancel(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	if p.cancelDrags == nil {
		p.cancelDrags = make(map[uint64]func())
	}
	p.nextCancelID++
	id := p.nextCancelID
	p.cancelDrags[id] = fn
	return func() {
		delete(p.cancelDrags, id)
	}
}

func (p *pickerLifecycle) cancelActiveDrags() {
	for _, fn := range p.cancelDrags {
		fn()
	}
}

func (p *pickerLifecycle) setMenuOpen(open bool) {
	if !p.alive {
		return
	}
	if open {
		p.menuOpenCount++
		return
	}
	// Defer decrement past the current pointer event's afterEvent callbacks so
	// activating or dismissing a swatch context menu never triggers the parent
	// picker's OnPressOutside handler in the same event.
	p.c.Post(func() {
		if p.alive && p.menuOpenCount > 0 {
			p.menuOpenCount--
		}
	})
}

func (p *pickerLifecycle) setPopOpen(want bool) {
	if p.popOpen.Peek() != want {
		p.popOpen.Set(want)
	}
}

func (p *pickerLifecycle) abortMotion() {
	paintutil.Snap(p.panelOpacity, 1)
	paintutil.Snap(p.panelScale, 1)
	if p.exiting.Peek() {
		p.exiting.Set(false)
	}
	p.setPopOpen(false)
}

func (p *pickerLifecycle) checkAvailable() bool {
	ui.Flush()
	if !p.alive || p.retired || !p.trigger.Valid() || !p.hasColor || p.winHidden.Peek() || p.offscreenNow() {
		return false
	}
	if p.isDisabledNow() {
		p.closePicker(true, false, false)
		return false
	}
	return true
}

func (p *pickerLifecycle) openPicker() {
	if !p.canShowNow() {
		p.closePicker(true, false, false)
		return
	}
	p.retired = false
	if !p.st.open {
		p.st.open = true
		p.st.bump()
	}
	wasMounted := p.activePanel.Valid()
	wasExiting := p.exiting.Peek()
	p.freeze.syncLive(p.st, p.colSig)
	// Set popOpen before clearing exiting so layerMounted stays continuously true
	// on mid-exit reverse reopen without tearing down the outer panel.
	p.setPopOpen(true)
	if wasExiting {
		p.exiting.Set(false)
	}
	if wasMounted {
		// Reopened while the previous panel is still mounted (either mid-exit or
		// synchronously from Watch(st.Open) / OnOpenChange): rebuild body controls
		// cleanly under a fresh generation and reverse motion from current values.
		p.bodyGen++
		p.panelGen.Set(p.panelGen.Peek() + 1)
		if p.canAnimate() {
			p.panelOpacity.Animate(1, panelExpandSpring)
			p.panelScale.Animate(1, panelExpandSpring)
		} else {
			paintutil.Snap(p.panelOpacity, 1)
			paintutil.Snap(p.panelScale, 1)
		}
	}

	if p.reportedOpen != p.st.open {
		p.reportedOpen = p.st.open
		if p.opts.OnOpenChange != nil {
			p.opts.OnOpenChange(true)
			if p.alive && !p.st.open {
				p.closePicker(false, false, false)
			}
		}
	}
}

func (p *pickerLifecycle) closePicker(isRetire, fromOutside, returnFocus bool) {
	if p.reconciling {
		return
	}
	p.reconciling = true
	defer func() { p.reconciling = false }()

	p.cancelActiveDrags()
	p.bodyGen++

	if isRetire {
		p.retired = true
		p.abortMotion()
		p.st.closeState()
		if p.reportedOpen {
			p.reportedOpen = false
			if p.opts.OnOpenChange != nil {
				p.opts.OnOpenChange(false)
				// Reject synchronous reopen during forced unavailability close so
				// OnOpenChange(false) cannot re-enter in a loop.
				if p.alive && p.st.open {
					p.st.closeState()
				}
			}
		}
		return
	}

	hadFocusInside := p.activePanel.Valid() && ui.Untrack(p.activePanel.FocusWithin)
	if !p.isDisabledNow() && !ui.Untrack(p.readReadOnly) && !p.st.invalid && p.st.manualDraft {
		p.st.normalizeDraftResolved(p.colSig.Peek(), nativeTheme(p.tokens.Peek()))
		p.st.bump()
	}

	var curGeom panelGeom
	if p.geomMemo != nil {
		curGeom = p.geomMemo.Peek()
	}
	p.freeze.capture(p.st, p.opts.Background, p.readSwatches, curGeom)
	p.st.closeState()

	if p.reportedOpen != p.st.open {
		p.reportedOpen = p.st.open
		if p.opts.OnOpenChange != nil {
			p.opts.OnOpenChange(false)
			if !p.alive {
				return
			}
			if p.st.open {
				if !p.canShowNow() {
					p.retired = true
					p.abortMotion()
					p.st.closeState()
					return
				}
				// Host synchronously reopened while available: keep the panel
				// mounted with fresh controls so prior gestures cannot carry over.
				p.reportedOpen = true
				p.retired = false
				p.freeze.syncLive(p.st, p.colSig)
				p.setPopOpen(true)
				if p.exiting.Peek() {
					p.exiting.Set(false)
				}
				p.panelGen.Set(p.panelGen.Peek() + 1)
				if p.canAnimate() {
					p.panelOpacity.Animate(1, panelExpandSpring)
					p.panelScale.Animate(1, panelExpandSpring)
				} else {
					paintutil.Snap(p.panelOpacity, 1)
					paintutil.Snap(p.panelScale, 1)
				}
				return
			}
		}
	}

	if p.activePanel.Valid() && p.canAnimate() {
		// Continue downward from current enter/open opacity & scale without
		// snapping back to full opacity or rebuilding content.
		p.panelOpacity.Animate(0, panelExitAnim)
		p.panelScale.Animate(0.96, panelExitAnim)
		if ui.Untrack(p.panelOpacity.Settled) && ui.Untrack(p.panelScale.Settled) {
			p.abortMotion()
		} else {
			p.exiting.Set(true)
			p.setPopOpen(false)
		}
	} else {
		p.abortMotion()
	}

	if !fromOutside && (returnFocus || hadFocusInside) && p.trigger.Valid() && !p.isDisabledNow() {
		p.trigger.Focus(ui.FocusOptions{PreventScroll: true})
	}
}
