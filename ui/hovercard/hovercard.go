package hovercard

import (
	"math"
	"strconv"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Placement selects the preferred side and alignment of a HoverCard relative to
// its trigger element. MyGo automatically flips across or slides along the
// trigger when the preferred side would overflow the window.
type Placement uint8

const (
	// PlacementAuto selects the default placement ([BottomStart]).
	PlacementAuto Placement = iota
	// BottomStart places the card below the trigger, aligned to its inline start edge.
	BottomStart
	// Bottom places the card centered below the trigger.
	Bottom
	// BottomEnd places the card below the trigger, aligned to its inline end edge.
	BottomEnd
	// TopStart places the card above the trigger, aligned to its inline start edge.
	TopStart
	// Top places the card centered above the trigger.
	Top
	// TopEnd places the card above the trigger, aligned to its inline end edge.
	TopEnd
	// EndStart places the card on the inline-end side of the trigger, aligned to its top edge.
	EndStart
	// End places the card vertically centered on the inline-end side of the trigger.
	End
	// StartStart places the card on the inline-start side of the trigger, aligned to its top edge.
	StartStart
	// Start places the card vertically centered on the inline-start side of the trigger.
	Start
)

// Options configures a HoverCard trigger and its anchored preview panel.
type Options struct {
	// ID optionally names this card for Scope.ActiveID.
	ID string
	// Scope optionally coordinates single-open exclusivity and warm handoff with sibling cards.
	Scope *Scope
	// Placement selects the preferred side and alignment relative to the trigger.
	Placement Placement
	// Width sets the preferred card width in DIPs (default 320), clamped to available space.
	Width float32
	// MaxHeight bounds vertical card height before internal scrolling engages (default 340).
	MaxHeight float32
	// Offset sets the gap in DIPs between trigger and card (default 6).
	Offset float32
	// OpenDelay overrides DefaultOpenDelay (160ms); negative opens immediately on hover.
	OpenDelay time.Duration
	// CloseDelay overrides DefaultCloseDelay (150ms); negative closes immediately on pointer leave.
	CloseDelay time.Duration
	// WarmWindow overrides DefaultWarmWindow (320ms); negative disables warm handoff.
	WarmWindow time.Duration
	// WarmDelay overrides DefaultWarmDelay (0, immediate switch while warm).
	// Zero uses DefaultWarmDelay, negative forces zero delay, and positive
	// values add a warm dwell delay; set WarmWindow < 0 to disable warm handoff.
	WarmDelay time.Duration
	// Label overrides the card's accessible text. Leave empty to expose all read-only card copy via DescribedBy.
	Label prop.Text
	// Interactive allows pointer-clickable and keyboard-focusable controls inside
	// the hover panel (such as a navigation button to a detail panel). When true,
	// the overlay uses RoleDialog without KeepFocus or DescribedBy, stays open
	// while focus remains inside the panel, and returns focus to anchor on Escape.
	Interactive bool
	// Disabled prevents opening and closes the card if currently shown.
	Disabled prop.Bool
	// Hovered optionally supplies an external reactive hover state for composite
	// trigger rows that coordinate hover with interactive children.
	Hovered prop.Bool
	// OnOpenChange runs when the card transitions between closed and open states,
	// including when an open trigger unmounts.
	OnOpenChange func(open bool)
}

type parentCardEntry struct {
	c  *ui.Context
	st *cardController
}

var parentCardStack []parentCardEntry

func captureParentCard(c *ui.Context, self *cardController) *cardController {
	for i := len(parentCardStack) - 1; i >= 0; i-- {
		if parentCardStack[i].c == c && parentCardStack[i].st != self {
			return parentCardStack[i].st
		}
	}
	return nil
}

func pushParentCard(c *ui.Context, st *cardController) {
	if n := len(parentCardStack); n > 0 && parentCardStack[n-1].c == c && parentCardStack[n-1].st == st {
		return
	}
	parentCardStack = append(parentCardStack, parentCardEntry{c: c, st: st})
}

func popParentCard(c *ui.Context, st *cardController) {
	for i := len(parentCardStack) - 1; i >= 0; i-- {
		if parentCardStack[i].c == c && parentCardStack[i].st == st {
			copy(parentCardStack[i:], parentCardStack[i+1:])
			parentCardStack[len(parentCardStack)-1] = parentCardEntry{}
			parentCardStack = parentCardStack[:len(parentCardStack)-1]
			if len(parentCardStack) == 0 {
				parentCardStack = nil
			}
			return
		}
	}
}

func withParentCard(c *ui.Context, st *cardController, fn func()) {
	pushParentCard(c, st)
	defer popParentCard(c, st)
	fn()
}

func resolveDuration(val, def time.Duration) time.Duration {
	if val < 0 {
		return 0
	}
	if val == 0 {
		return def
	}
	return val
}

func canHoverFor(prefs ui.Preferences) bool {
	return prefs.AnyHover() && !(prefs.Pointer == ui.PointerCoarse && prefs.NoHover && prefs.AnyPointer != ui.PointerFine)
}

const (
	animModeCold uint8 = iota
	animModeWarm
	animModeSwap
)

type attachKey struct {
	side    ui.Side
	align   s.Alignment
	gap     float32
	edge    float32
	overlap bool
}

type hoverCardPlacementLayout struct {
	placement   Placement
	side        ui.Side
	align       s.Alignment
	dx, dy      float32
	gap, edge   float32
	cardW, maxH float32
	padX, padY  float32
	overlap     bool
}

func placementSpec(p Placement, rtl bool) (side ui.Side, align s.Alignment, dx, dy float32) {
	endSide, startSide := ui.SideRight, ui.SideLeft
	endDX, startDX := float32(-3), float32(3)
	if rtl {
		endSide, startSide = ui.SideLeft, ui.SideRight
		endDX, startDX = 3, -3
	}
	switch p {
	case Bottom:
		return ui.SideBottom, s.Center, 0, -3
	case BottomEnd:
		return ui.SideBottom, s.End, 0, -3
	case TopStart:
		return ui.SideTop, s.Start, 0, 3
	case Top:
		return ui.SideTop, s.Center, 0, 3
	case TopEnd:
		return ui.SideTop, s.End, 0, 3
	case EndStart:
		return endSide, s.Start, endDX, 0
	case End:
		return endSide, s.Center, endDX, 0
	case StartStart:
		return startSide, s.Start, startDX, 0
	case Start:
		return startSide, s.Center, startDX, 0
	default:
		return ui.SideBottom, s.Start, 0, -3
	}
}

func resolveHoverCardPlacement(o Options, bounds ui.Rect, winW, winH float32, rtl bool) hoverCardPlacementLayout {
	gap := o.Offset
	if !(gap > 0 && gap <= math.MaxFloat32) {
		gap = 6
	}
	placement := o.Placement
	if placement == PlacementAuto {
		placement = BottomStart
	}
	sidePlaced := placement >= EndStart && placement <= Start
	cardW := o.Width
	if !(cardW > 0 && cardW <= math.MaxFloat32) {
		cardW = 320
	}
	edge := min(float32(12), max(float32(0), (min(winW, winH)-4)/2))
	sideMinimum := min(float32(180), cardW)
	cardW = min(cardW, max(float32(1), winW-2*edge))
	maxH := o.MaxHeight
	if !(maxH > 0 && maxH <= math.MaxFloat32) {
		maxH = 340
	}
	overlap := false
	if bounds.W > 0 && bounds.H > 0 {
		vertRoom := max(bounds.Y, winH-bounds.Y-bounds.H) - gap - edge
		sideRoom := max(bounds.X, winW-bounds.X-bounds.W) - gap - edge
		switch {
		case sidePlaced && sideRoom >= sideMinimum:
			cardW = min(cardW, sideRoom)
		case vertRoom > 0:
			if sidePlaced {
				placement = BottomStart
			}
		case sideRoom > 0:
			if !sidePlaced {
				placement = EndStart
			}
			cardW = min(cardW, sideRoom)
		default:
			overlap = true
		}
	}
	side, align, dx, dy := placementSpec(placement, rtl)
	if overlap {
		dx, dy = 0, 0
	}
	padX := min(float32(16), max(float32(0), (cardW-2)/4))
	padY := min(float32(16), max(float32(0), (min(maxH, winH-2*edge)-2)/4))
	return hoverCardPlacementLayout{
		placement: placement,
		side:      side,
		align:     align,
		dx:        dx,
		dy:        dy,
		gap:       gap,
		edge:      edge,
		cardW:     cardW,
		maxH:      maxH,
		padX:      padX,
		padY:      padY,
		overlap:   overlap,
	}
}

type ownerDisabledReader struct {
	host   ui.Element
	probe  ui.Element
	reader ui.Reader[bool]
}

// Get reports whether the hovercard host is currently disabled.
func (r ownerDisabledReader) Get() bool { return r.reader.Get() }

// Peek reports whether the hovercard host is currently disabled without subscribing.
func (r ownerDisabledReader) Peek() bool { return paintutil.DisabledNow(r.host, r.probe) }

type cardController struct {
	cWeak     weak.Pointer[ui.Context]
	anchor    ui.Element
	enclosing *cardController

	token     uint64
	defaultID string
	scope     *Scope
	scopeCB   scopeCallbacks

	opts    Options
	content func()

	scroll *ui.ScrollState

	closing       bool
	opening       bool
	openSig       *ui.Signal[bool]
	exitingSig    *ui.Signal[bool]
	mountedPanel  ui.Element
	panelSig      *ui.Signal[ui.Element]
	panelHoverSig *ui.Signal[bool]
	childHoverSig *ui.Signal[int]
	panels        overlay.AttachedPanels

	anim      *ui.Animated
	animMode  uint8
	handoffDY float32
	enterDX   float32
	enterDY   float32
	exitFade  bool

	hoverDwell *overlay.HoverDwell
	leaveGrace *overlay.LeaveGrace

	alive           bool
	openedByFocus   bool
	focusSuppressed bool
	hoverSuppressed bool
	dismissed       bool
	dismissedFocus  bool
	anchorPressed   bool
	childHoldingRef bool
	pendingGen      uint64

	suppressNextFocusPreview bool
	returningPanelFocus      bool
	returnFocusGen           uint64
	dismissByEscape          func()

	openPoint  ui.Point
	openAnchor ui.Rect
	openWin    ui.Size

	anchorHoveredSig *ui.Signal[bool]
	anchorBoundsSig  *ui.Signal[ui.Rect]
	scopeEl          ui.Element
	syncProbe        ui.Element
	effDis           ui.Reader[bool]
	tokens           ui.Reader[*theme.Tokens]
	dirSig           ui.Reader[ui.Direction]
	anchorLayout     *overlay.AnchorLayout
	avail            *overlay.AvailabilityGate
	disReader        ui.Reader[bool]
	reducedReader    ui.Reader[bool]
	winSizeReader    ui.Reader[ui.Size]
}

func (st *cardController) openDelay() time.Duration {
	if st.opts.OpenDelay < 0 {
		return 0
	}
	if st.opts.OpenDelay > 0 {
		return st.opts.OpenDelay
	}
	if c := st.cWeak.Value(); c != nil {
		return overlay.HoverDelayIn(c, DefaultOpenDelay, overlay.HoverOpenFloor)
	}
	return DefaultOpenDelay
}

func (st *cardController) rawAnchorHovered() bool {
	c := st.cWeak.Value()
	if c == nil || !ui.Untrack(func() bool { return canHoverFor(c.Preferences()) }) {
		return false
	}
	return st.anchorHoveredSig.Peek() || readers.PeekBool(st.opts.Hovered)
}

func (st *cardController) effectiveDisabled() bool {
	if readers.PeekBool(st.opts.Disabled) || paintutil.DisabledNow(st.scopeEl, st.syncProbe) || st.content == nil || !st.anchor.Valid() {
		return true
	}
	return st.anchorLayout != nil && !st.anchorLayout.Ready().Peek()
}

func (st *cardController) syncEnclosingHold() {
	holding := st.alive && st.openSig.Peek() && (st.panelHoverSig.Peek() ||
		st.panelFocused() ||
		st.childHoverSig.Peek() > 0)
	st.notifyEnclosingHover(holding)
}

func (st *cardController) notifyEnclosingHover(holding bool) {
	parent := st.enclosing
	if parent == nil || st.childHoldingRef == holding {
		return
	}
	st.childHoldingRef = holding
	delta := 1
	if !holding {
		delta = -1
	}
	parent.childHoverSig.Set(max(0, parent.childHoverSig.Peek()+delta))
	parent.syncEnclosingHold()
	if parent.isHeld() {
		parent.leaveGrace.Reset()
	} else {
		parent.scheduleLeaveGrace()
	}
}

func (st *cardController) scopeID() string {
	if st.opts.ID != "" || st.scope == nil {
		return st.opts.ID
	}
	if st.defaultID == "" {
		st.defaultID = "hovercard-" + strconv.FormatUint(st.token, 10)
	}
	return st.defaultID
}

func (st *cardController) anchorFocus() (vis, focused bool) {
	if !st.anchor.Valid() {
		return false, false
	}
	return ui.Untrack(st.anchor.FocusVisible), ui.Untrack(st.anchor.Focused)
}

func (st *cardController) panelFocused() bool {
	if !st.opts.Interactive || !st.mountedPanel.Valid() {
		return false
	}
	return ui.Untrack(st.mountedPanel.FocusWithin) || st.panels.FocusWithin()
}

func (st *cardController) isHeld() bool {
	if st.rawAnchorHovered() && !st.hoverSuppressed {
		return true
	}
	if st.panelHoverSig.Peek() || st.childHoverSig.Peek() > 0 {
		return true
	}
	focusVis, focused := st.anchorFocus()
	if !st.focusSuppressed && (focusVis || (st.openedByFocus && focused)) {
		return true
	}
	return st.panelFocused()
}

func (st *cardController) killExit() {
	if !st.exitingSig.Peek() {
		return
	}
	paintutil.Snap(st.anim, 0)
	st.exitingSig.Set(false)
	st.scope.clearExiting(st.token)
	st.notifyEnclosingHover(false)
}

// A fading panel stays mounted but is no longer public. Reopening it can
// leave both Show and DynamicOn unchanged, so either opening or mounting
// can be the last step before the panel is available.
func (st *cardController) publishPanel() {
	panel := st.mountedPanel
	if !st.openSig.Peek() || !panel.Valid() || st.panelSig.Peek() == panel {
		return
	}
	st.panelSig.Set(panel)
	if !st.opts.Interactive {
		st.anchor.DescribedBy(panel)
	}
}

func (st *cardController) clearPanelInput() {
	st.panelHoverSig.Set(false)
	st.notifyEnclosingHover(false)
}

func (st *cardController) close(clearWarm, instantExit bool) {
	st.hoverDwell.Reset()
	st.leaveGrace.Reset()
	var now time.Time
	if c := st.cWeak.Value(); c != nil {
		now = c.Now()
	}
	if st.scope != nil {
		st.scope.release(st.token, now, resolveDuration(st.opts.WarmWindow, DefaultWarmWindow), clearWarm)
	}
	if !st.openSig.Peek() {
		if instantExit {
			st.killExit()
		}
		return
	}

	// Independent child layers do not inherit the fading panel's input mask.
	if len(st.panels) != 0 {
		instantExit = true
	}
	st.openSig.Set(false)
	st.panelSig.Set(ui.Element{})
	st.openedByFocus = false
	st.clearPanelInput()

	a := st.avail.Peek()
	noFade := instantExit || st.reducedReader.Peek() || a.Inactive || a.Hidden || !st.alive || st.effectiveDisabled()
	if !noFade && st.scope != nil && st.scope.pendingToken != 0 && st.scope.pendingToken != st.token {
		noFade = true
	}
	if noFade {
		paintutil.Snap(st.anim, 0)
		st.exitingSig.Set(false)
		st.scope.clearExiting(st.token)
	} else {
		st.exitFade = true
		st.exitingSig.Set(true)
		st.anim.Animate(0, ui.Animation{Duration: overlay.ExitDuration, Ease: ui.EaseIn})
		// An instant animation can settle without a change to Settled.
		if ui.Untrack(st.anim.Settled) {
			st.killExit()
		} else {
			st.scope.markExiting(&st.scopeCB)
		}
	}

	if st.opts.OnOpenChange != nil {
		st.opts.OnOpenChange(false)
	}
}

func (st *cardController) dismiss(instantExit bool) {
	st.dismissWithFocus(instantExit, false)
}

func (st *cardController) dismissWithFocus(instantExit, fallbackToAnchor bool) {
	focusVis, focused := st.anchorFocus()
	st.dismissed = true
	st.dismissedFocus = focusVis || (st.openedByFocus && focused)
	if st.panelFocused() {
		instantExit = true
	}
	st.close(true, instantExit)
	if !st.alive {
		return
	}

	if st.panelFocused() {
		st.killExit()
		st.focusSuppressed = true
		st.suppressNextFocusPreview = true
		st.returningPanelFocus = true
		st.returnFocusGen++
		gen := st.returnFocusGen

		c := st.cWeak.Value()

		// When focus lives in an attached child layer (such as a nested picker
		// or helptip), move it onto the mounted panel first so native layer
		// teardown sees focus within this layer and restores the prior focus.
		// Only retry when the child blur handler temporarily parked focus on
		// the window root; if a blur handler moved focus to another control,
		// leave that target intact.
		if st.mountedPanel.Valid() && !ui.Untrack(st.mountedPanel.FocusWithin) {
			st.mountedPanel.Focus(ui.FocusOptions{PreventScroll: true})
			if c != nil && st.mountedPanel.Valid() && ui.Untrack(c.Root().Focused) {
				st.mountedPanel.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}

		if c != nil {
			c.Post(func() {
				if !st.alive || st.returnFocusGen != gen {
					return
				}
				st.returningPanelFocus = false
				if st.openSig.Peek() {
					return
				}
				didFallback := false
				if fallbackToAnchor && st.anchor.Valid() && !st.effectiveDisabled() {
					root := c.Root()
					hasFocus := c.FocusInOverlay() || (root.Valid() && ui.Untrack(root.FocusWithin))
					if !hasFocus {
						didFallback = true
						st.focusSuppressed = true
						st.suppressNextFocusPreview = true
						c.Post(func() {
							if st.alive {
								st.suppressNextFocusPreview = false
							}
						})
						st.anchor.Focus()
					}
				}
				vis, foc := st.anchorFocus()
				if !vis && !foc {
					st.focusSuppressed = false
				}
				if !didFallback {
					st.suppressNextFocusPreview = false
				}
				heldByFocus := vis || (st.dismissedFocus && foc)
				if !st.rawAnchorHovered() && !heldByFocus && !st.anchorPressed {
					st.dismissed = false
				}
			})
			return
		}
		st.returningPanelFocus = false
	}

	focusVis, focused = st.anchorFocus()
	dismissHeldByFocus := focusVis || (st.dismissedFocus && focused)
	if !st.rawAnchorHovered() && !dismissHeldByFocus && !st.anchorPressed {
		st.dismissed = false
	}
}

func (st *cardController) tryOpen(byFocus bool) {
	c := st.cWeak.Value()
	if c == nil || !st.alive || st.opening || st.closing || st.openSig.Peek() || st.dismissed {
		return
	}
	if !st.avail.Peek().CanAct() || st.effectiveDisabled() {
		return
	}
	bounds := st.anchor.Bounds()
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	win := st.winSizeReader.Peek()
	if byFocus {
		st.openPoint = ui.Point{}
	}
	layout := resolveHoverCardPlacement(st.opts, bounds, win.Width, win.Height, st.dirSig.Peek() == ui.RightToLeft)
	if layout.overlap && st.overlapHeight(&layout, win) <= 0 {
		st.scope.clearPending(st.token)
		return
	}
	st.hoverDwell.Reset()
	st.leaveGrace.Reset()
	st.killExit()

	now := c.Now()
	warmWin := resolveDuration(st.opts.WarmWindow, DefaultWarmWindow)
	swapped, warm, prevY := false, false, float32(0)
	owner := st.scope
	if owner != nil {
		if active := owner.activeCB; !byFocus && active != nil && active.panelFocused() {
			owner.clearPending(st.token)
			return
		}
		swapped, warm, prevY = owner.claim(&st.scopeCB, st.scopeID(), bounds.Y, now, warmWin)
		if !owner.owns(st.token) || !st.alive || st.dismissed || !st.avail.Peek().CanAct() || st.effectiveDisabled() {
			if owner.owns(st.token) {
				owner.release(st.token, c.Now(), warmWin, true)
			}
			return
		}
	}

	switch {
	case swapped:
		st.animMode = animModeSwap
	case warm:
		st.animMode = animModeWarm
	default:
		st.animMode = animModeCold
	}
	st.handoffDY = 0
	if swapped && prevY > 0 && bounds.Y > 0 {
		if delta := bounds.Y - prevY; delta > 6 {
			st.handoffDY = -5
		} else if delta < -6 {
			st.handoffDY = 5
		}
	}
	st.openedByFocus = byFocus
	st.openAnchor = bounds
	st.anchorBoundsSig.Set(bounds)
	st.openWin = win
	if !warm {
		st.scroll.ScrollTo(0, 0)
	}

	// Notify OnOpenChange(true) before mounting content so calling Scope.Dismiss
	// inside OnOpenChange aborts synchronously without building content.
	if st.opts.OnOpenChange != nil {
		st.opening = true
		st.opts.OnOpenChange(true)
		st.opening = false
		if !st.alive {
			return
		}
	}
	lost := owner != nil && !owner.owns(st.token)
	if lost || !st.avail.Peek().CanAct() || st.effectiveDisabled() {
		st.openedByFocus = false
		if lost {
			st.dismissed = true
			st.dismissedFocus = byFocus
		} else {
			st.close(true, true)
		}
		paintutil.Snap(st.anim, 0)
		st.exitingSig.Set(false)
		// The opening was announced, but never committed to openSig.
		if st.opts.OnOpenChange != nil {
			st.opts.OnOpenChange(false)
		}
		return
	}

	st.exitFade = false
	st.exitingSig.Set(false)
	if st.reducedReader.Peek() || st.avail.Peek().Inactive {
		paintutil.Snap(st.anim, 1)
	} else {
		var enterSpec ui.Animation
		switch st.animMode {
		case animModeSwap:
			enterSpec = ui.Animation{Duration: overlay.HoverSwapDuration, Ease: overlay.EnterEase}
		case animModeWarm:
			enterSpec = ui.Animation{Duration: overlay.HoverWarmEnterDuration, Ease: overlay.EnterEase}
		default:
			enterSpec = ui.Animation{Duration: theme.DurationNormal, Ease: overlay.EnterEase}
		}
		st.anim.Jump(0)
		st.anim.Animate(1, enterSpec)
	}
	st.openSig.Set(true)
	st.publishPanel()
}

func (st *cardController) startHoverOpen() {
	c := st.cWeak.Value()
	if c == nil || !st.alive || st.openSig.Peek() || st.dismissed || st.hoverSuppressed {
		return
	}
	bounds := st.anchor.Bounds()
	if !st.rawAnchorHovered() || !st.avail.Peek().CanAct() || st.effectiveDisabled() || bounds.W <= 0 || bounds.H <= 0 {
		st.hoverDwell.Reset()
		st.scope.clearPending(st.token)
		return
	}
	now := c.Now()
	warmWin := resolveDuration(st.opts.WarmWindow, DefaultWarmWindow)
	delay := st.openDelay()
	if warmWin > 0 && st.scope.isWarm(st.token, now) {
		delay = resolveDuration(st.opts.WarmDelay, DefaultWarmDelay)
	}
	if delay <= 0 {
		st.tryOpen(false)
		return
	}
	if st.hoverDwell.Active() {
		return
	}
	st.pendingGen++
	armedGen := st.pendingGen
	var armedEpoch uint64
	if st.scope != nil {
		armedEpoch = st.scope.closeEpoch
	}
	st.scope.armPending(&st.scopeCB)
	st.hoverDwell.StartOnWith(st.anchor, delay, overlay.HoverDwellOptions{Disabled: st.disReader}, func() {
		if !st.alive || st.openSig.Peek() || st.dismissed || st.hoverSuppressed || st.pendingGen != armedGen {
			st.scope.clearPending(st.token)
			return
		}
		if st.scope != nil && (st.scope.closeEpoch != armedEpoch || st.scope.pendingToken != st.token) {
			return
		}
		if !st.rawAnchorHovered() || !st.avail.Peek().CanAct() || st.effectiveDisabled() {
			st.scope.clearPending(st.token)
			return
		}
		st.tryOpen(false)
	})
}

func (st *cardController) scheduleLeaveGrace() {
	c := st.cWeak.Value()
	if c == nil || !st.alive || !st.openSig.Peek() || st.isHeld() {
		st.leaveGrace.Reset()
		return
	}
	c.Post(func() { st.syncLeaveGrace() })
}

func (st *cardController) syncLeaveGrace() {
	if !st.alive || !st.openSig.Peek() {
		st.leaveGrace.Reset()
		return
	}
	if st.isHeld() {
		st.leaveGrace.Reset()
		return
	}
	delay := resolveDuration(st.opts.CloseDelay, DefaultCloseDelay)
	if delay <= 0 {
		st.close(false, false)
		return
	}
	st.leaveGrace.Start(delay, func() {
		if !st.alive || !st.openSig.Peek() {
			return
		}
		if !st.isHeld() {
			st.close(false, false)
		}
	})
}

// HoverCard attaches an anchored preview overlay to anchor and returns a
// reactive reader of the mounted panel element (valid while open, zero
// ui.Element while closed).
//
// Call HoverCard immediately after building a trigger element. Hovering the
// trigger on hover-capable pointers or focusing it via keyboard navigation
// opens the preview while preserving anchor's primary click, hover, and link
// behavior. Touch-only environments without any hover-capable pointer skip
// hover activation so tapping the trigger performs its primary action directly.
//
// HoverCard uses the anchor's single ui.Element.ObserveInput slot. Attach
// additional native input observers to an enclosing element.
//
// By default content is read-only (RoleTooltip with KeepFocus and DescribedBy).
// Set Options.Interactive to true for slow hover intelligence cards that host
// a small clickable action such as opening a detail panel.
//
// HoverCard preserves caller OnHover, Draw, DrawOver, and parent-row click
// handling on container anchors (Box, Row, Button, Image, Icon) as well as leaf
// ui.Text anchors without adding clickable hit targets. Ancestor Disabled and
// dynamic theme overrides are tracked via an inert probe in the enclosing
// container; container anchors also observe their own Disabled state directly,
// while leaf ui.Text anchors with direct Disabled(true) should pass
// Options.Disabled or wrap the text in a container.
func HoverCard(anchor ui.Element, o Options, content func()) ui.Reader[ui.Element] {
	panelSig := ui.NewSignal(ui.Element{}).OwnedWrite()
	if !anchor.Valid() {
		return panelSig
	}
	st := &cardController{
		cWeak:    weak.Make(ui.Current()),
		anchor:   anchor,
		opts:     o,
		scope:    o.Scope,
		content:  content,
		panelSig: panelSig,
	}
	st.mount()
	return panelSig
}

func (st *cardController) mount() {
	c, anchor := st.cWeak.Value(), st.anchor
	// Observe the enclosing scope without mounting children on a leaf anchor.
	scope := paintutil.InertOwner()
	st.scopeEl = scope
	st.effDis = paintutil.EffectiveDisabled(scope)
	st.syncProbe = paintutil.DisabledProbe(scope)
	ownerDis := ownerDisabledReader{host: scope, probe: st.syncProbe, reader: st.effDis}
	st.anchorLayout = overlay.WatchAnchorLayoutWith(ui.NewSignal(anchor), ownerDis)

	st.anchorBoundsSig = ui.NewSignal(anchor.Bounds()).OwnedWrite()
	st.tokens = paintutil.ObserveThemeOn(scope, func(_ *ui.Painter, _ ui.Rect, _ *theme.Tokens) {
		if !st.alive || !anchor.Valid() {
			return
		}
		if st.enclosing == nil {
			if ctx := st.cWeak.Value(); ctx != nil {
				if parent := captureParentCard(ctx, st); parent != nil {
					st.enclosing = parent
					if st.openSig.Peek() {
						ctx.Post(func() { st.syncEnclosingHold() })
					}
				}
			}
		}
	})
	st.dirSig = mount.WatchDirection(c, scope)

	st.enclosing = captureParentCard(c, nil)
	st.token = scope.ID()
	st.scroll = ui.NewScrollState()
	st.openSig = ui.NewSignal(false).OwnedWrite()
	st.exitingSig = ui.NewSignal(false).OwnedWrite()
	st.panelHoverSig = ui.NewSignal(false).OwnedWrite()
	st.childHoverSig = ui.NewSignal(0).OwnedWrite()

	st.anim = ui.NewAnimated(0, ui.Animation{Duration: theme.DurationNormal, Ease: overlay.EnterEase})
	st.hoverDwell = &overlay.HoverDwell{}
	st.leaveGrace = overlay.NewLeaveGrace()
	st.alive = true
	st.anchorHoveredSig = ui.NewSignal(false).OwnedWrite()
	st.reducedReader = motion.Reduced()
	st.winSizeReader = c.Size()

	st.disReader = ui.NewMemo(func() bool {
		return prop.ReadBool(st.opts.Disabled) || st.effDis.Get() || !st.anchorLayout.Ready().Get()
	})
	st.avail = overlay.TrackAvailability(anchor, st.disReader, nil)

	st.scopeCB = scopeCallbacks{
		token: st.token,
		// A host callback can move focus and dismiss before the panel watcher runs.
		panelFocused: func() bool { return st.panelFocused() },
		onEvict: func() {
			if !st.alive {
				return
			}
			if st.rawAnchorHovered() {
				st.hoverSuppressed = true
			}
			if focusVis, focused := st.anchorFocus(); focusVis || focused {
				st.focusSuppressed = true
			}
			st.close(false, true)
		},
		onKillExit: func() {
			st.killExit()
		},
		onClose: func() {
			if !st.alive {
				return
			}
			st.pendingGen++
			st.hoverDwell.Reset()
			// Let the host read child input before focus leave clears it.
			st.closing = true
			defer func() { st.closing = false }()
			st.dismissWithFocus(true, true)
		},
		onCancelPending: func() {
			if !st.alive {
				return
			}
			st.pendingGen++
			st.hoverDwell.Reset()
		},
	}

	st.wireInput(c, anchor)
	st.watchLifecycle(c, anchor)
	st.mountOverlay(anchor)
}
