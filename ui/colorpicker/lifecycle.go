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
	width     float32
	maxHeight float32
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
	dirReader    ui.Reader[ui.Direction]
	readReadOnly func() bool
	readSwatches func() []s.Color
	reduced      ui.Reader[bool]
	winHidden    ui.Reader[bool]
	winActive    ui.Reader[bool]
	trigInView   ui.Reader[bool]
	laidOutSig   *ui.Signal[bool]

	popOpen      *ui.Signal[bool]
	exiting      *ui.Signal[bool]
	panelGen     *ui.Signal[uint64]
	bodyGen      uint64
	panelOpacity *ui.Animated
	panelScale   *ui.Animated
	exitSnap     exitSnapshot

	activePanel         ui.Element
	panelScroll         *ui.ScrollState
	activePreedit       *overlay.PreeditTracker
	cancelDrags         map[uint64]func()
	nextCancelID        uint64
	activeMenus         map[*ui.Signal[bool]]struct{}
	menuOpenCount       int
	menuEpoch           uint64
	alive               bool
	retired             bool
	reportedOpen        bool
	initialOpening      bool
	reversingOpen       bool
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

func (p *pickerLifecycle) setMenuState(sig *ui.Signal[bool], open bool) {
	if !p.alive || sig == nil {
		return
	}
	if open {
		if p.activeMenus == nil {
			p.activeMenus = make(map[*ui.Signal[bool]]struct{})
		}
		p.activeMenus[sig] = struct{}{}
		p.menuOpenCount++
		return
	}
	delete(p.activeMenus, sig)
	epoch := p.menuEpoch
	// Defer decrement past the current pointer event's afterEvent callbacks so
	// activating or dismissing a swatch context menu never triggers the parent
	// picker's OnPressOutside handler in the same event.
	p.c.Post(func() {
		if p.alive && p.menuEpoch == epoch && p.menuOpenCount > 0 {
			p.menuOpenCount--
		}
	})
}

func (p *pickerLifecycle) closeOpenMenus() {
	if len(p.activeMenus) == 0 && p.menuOpenCount == 0 {
		return
	}
	p.menuEpoch++
	p.menuOpenCount = 0
	for sig := range p.activeMenus {
		delete(p.activeMenus, sig)
		if sig != nil && sig.Peek() {
			sig.Set(false)
		}
	}
}

func (p *pickerLifecycle) setPopOpen(want bool) {
	if p.popOpen.Peek() != want {
		p.popOpen.Set(want)
	}
}

func (p *pickerLifecycle) abortMotion() {
	paintutil.Snap(p.panelOpacity, 1)
	paintutil.Snap(p.panelScale, 1)
	p.reversingOpen = false
	p.exitSnap.clear()
	if p.exiting.Peek() {
		p.exiting.Set(false)
	}
	p.setPopOpen(false)
}

func (p *pickerLifecycle) windowHasFocus() bool {
	if p.c == nil {
		return false
	}
	root := p.c.Root()
	return (root.Valid() && ui.Untrack(root.FocusWithin)) || p.c.FocusInOverlay()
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

func (p *pickerLifecycle) reopenMounted() {
	p.retired = false
	p.reversingOpen = false
	p.exitSnap.clear()
	p.bodyGen++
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
}

func (p *pickerLifecycle) captureExitSnapshot() exitSnapshot {
	if !p.activePanel.Valid() {
		return exitSnapshot{}
	}
	rect := p.activePanel.LayoutBounds()
	if !finiteRect32(rect) || rect.W <= 0 || rect.H <= 0 {
		return exitSnapshot{}
	}
	var scrollY float32
	if p.panelScroll != nil {
		scrollY = ui.Untrack(p.panelScroll.Y)
	}
	clamped := p.st.gamutClamped
	if !p.st.open {
		clamped = p.st.closedWithClamped
	}
	var bg s.Color
	if p.opts.Background != nil {
		bg = ui.Untrack(p.opts.Background)
	}
	maxSwatches := p.opts.MaxSwatches
	if maxSwatches <= 0 {
		maxSwatches = 7
	}
	dir := p.dirReader.Peek()
	startX := rect.X
	if dir == ui.RightToLeft {
		if winW := p.c.Size().Peek().Width; winW > 0 {
			startX = max(0, winW-rect.X-rect.W)
		}
	}
	return exitSnapshot{
		rect:         rect,
		startX:       startX,
		above:        p.activePanel.AttachedPlacement().Side == ui.SideTop,
		scrollY:      scrollY,
		dir:          dir,
		hsv:          p.st.hsv,
		col:          p.colSig.Peek(),
		draft:        p.st.draft,
		format:       p.st.format.normalized(),
		readOnly:     ui.Untrack(p.readReadOnly),
		invalid:      p.st.invalid,
		clamped:      clamped,
		showContrast: p.opts.ShowContrast,
		bg:           bg,
		swatches:     ui.Untrack(p.readSwatches),
		maxSwatches:  maxSwatches,
		canAddSwatch: p.opts.OnSwatchesChange != nil,
	}
}

func (p *pickerLifecycle) openPicker() {
	if !p.canShowNow() {
		p.closePicker(true, false, false)
		return
	}
	p.retired = false
	if !p.st.open {
		p.st.open = true
		p.st.closedWithClamped = false
		p.st.bump()
	}
	wasMounted := p.activePanel.Valid()
	wasExiting := p.exiting.Peek()
	p.exitSnap.clear()
	if wasMounted {
		// Active panel is still mounted (e.g., synchronous Watch(st.Open) reopen
		// before ui.Show(popOpen) disposed): rebuild body under a fresh generation
		// and animate smoothly back to 1.
		p.reopenMounted()
	} else if wasExiting {
		// Exit shell is active and open panel was disposed: mount a fresh open
		// panel continuing from the current mid-exit opacity and scale.
		p.reversingOpen = true
		p.exiting.Set(false)
		p.setPopOpen(true)
	} else {
		p.setPopOpen(true)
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

func (p *pickerLifecycle) closePicker(isRetire, fromOutside, fromEscape bool) {
	if p.reconciling {
		return
	}
	p.reconciling = true
	defer func() { p.reconciling = false }()

	p.closeOpenMenus()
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

	// Capture the displayed snapshot BEFORE draft normalization or closeState
	// clears gamutClamped so the exiting panel keeps its exact height and hint.
	hadFocusInside := p.activePanel.Valid() && ui.Untrack(p.activePanel.FocusWithin)
	hadWindowFocus := p.windowHasFocus()
	snap := p.captureExitSnapshot()

	if !p.isDisabledNow() && !ui.Untrack(p.readReadOnly) && !p.st.invalid && p.st.manualDraft {
		p.st.normalizeDraftResolved(p.colSig.Peek(), nativeTheme(p.tokens.Peek()))
		p.st.bump()
	}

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
				p.reopenMounted()
				return
			}
		}
	}

	if snap.rect.W > 0 && snap.rect.H > 0 && p.canAnimate() {
		// Continue downward from current enter/open opacity & scale into the
		// inert frozen exit shell without snapping back to full opacity.
		p.panelOpacity.Animate(0, panelExitAnim)
		p.panelScale.Animate(0.96, panelExitAnim)
		if ui.Untrack(p.panelOpacity.Settled) && ui.Untrack(p.panelScale.Settled) {
			p.abortMotion()
		} else {
			p.exitSnap = snap
			p.exiting.Set(true)
			p.setPopOpen(false)
		}
	} else {
		p.abortMotion()
	}

	if !fromOutside && (hadFocusInside || (fromEscape && !hadWindowFocus)) {
		gen := p.bodyGen
		p.c.Post(func() {
			if p.alive && p.bodyGen == gen && !p.st.open && !p.windowHasFocus() && p.trigger.Valid() && !p.isDisabledNow() {
				p.trigger.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	}
}
