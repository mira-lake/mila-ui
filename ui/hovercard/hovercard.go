package hovercard

import (
	"fmt"
	"math"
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

func captureParentCard(c *ui.Context) *cardController {
	for i := len(parentCardStack) - 1; i >= 0; i-- {
		if parentCardStack[i].c == c {
			return parentCardStack[i].st
		}
	}
	return nil
}

func withParentCard(c *ui.Context, st *cardController, fn func()) {
	parentCardStack = append(parentCardStack, parentCardEntry{c: c, st: st})
	idx := len(parentCardStack) - 1
	defer func() {
		popIdx := -1
		if idx < len(parentCardStack) && parentCardStack[idx].c == c && parentCardStack[idx].st == st {
			popIdx = idx
		} else {
			for i := len(parentCardStack) - 1; i >= 0; i-- {
				if parentCardStack[i].c == c && parentCardStack[i].st == st {
					popIdx = i
					break
				}
			}
		}
		if popIdx >= 0 {
			copy(parentCardStack[popIdx:], parentCardStack[popIdx+1:])
			parentCardStack[len(parentCardStack)-1] = parentCardEntry{}
			parentCardStack = parentCardStack[:len(parentCardStack)-1]
			if len(parentCardStack) == 0 {
				parentCardStack = nil
			}
		}
	}()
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

func handoffOffset(swapped bool, previousY, currentY float32) float32 {
	if !swapped || previousY <= 0 || currentY <= 0 {
		return 0
	}
	switch delta := currentY - previousY; {
	case delta > 6:
		return -5
	case delta < -6:
		return 5
	default:
		return 0
	}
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

func placementSpec(p Placement, rtl bool) (side ui.Side, align s.Alignment, dx, dy float32, sidePlaced bool) {
	endSide, startSide := ui.SideRight, ui.SideLeft
	endDX, startDX := float32(-3), float32(3)
	if rtl {
		endSide, startSide = ui.SideLeft, ui.SideRight
		endDX, startDX = 3, -3
	}
	switch p {
	case Bottom:
		return ui.SideBottom, s.Center, 0, -3, false
	case BottomEnd:
		return ui.SideBottom, s.End, 0, -3, false
	case TopStart:
		return ui.SideTop, s.Start, 0, 3, false
	case Top:
		return ui.SideTop, s.Center, 0, 3, false
	case TopEnd:
		return ui.SideTop, s.End, 0, 3, false
	case EndStart:
		return endSide, s.Start, endDX, 0, true
	case End:
		return endSide, s.Center, endDX, 0, true
	case StartStart:
		return startSide, s.Start, startDX, 0, true
	case Start:
		return startSide, s.Center, startDX, 0, true
	default:
		return ui.SideBottom, s.Start, 0, -3, false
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
	_, _, _, _, sidePlaced := placementSpec(placement, rtl)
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
	side, align, dx, dy, _ := placementSpec(placement, rtl)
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

	openSig       *ui.Signal[bool]
	exitingSig    *ui.Signal[bool]
	mountedPanel  ui.Element
	panelSig      *ui.Signal[ui.Element]
	panelHoverSig *ui.Signal[bool]
	childHoverSig *ui.Signal[int]
	panelFocusSig *ui.Signal[bool]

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
	dismissByEscape          func()

	openAnchor ui.Rect
	openWinW   float32
	openWinH   float32

	anchorHoveredSig *ui.Signal[bool]
	anchorBoundsSig  *ui.Signal[ui.Rect]
	scopeEl          ui.Element
	syncProbe        ui.Element
	effDis           ui.Reader[bool]
	tokens           ui.Reader[*theme.Tokens]
	dirSig           ui.Reader[ui.Direction]
	anchorLayout     *overlay.AnchorLayout
	disReader        ui.Reader[bool]
	reducedReader    ui.Reader[bool]
	inViewReader     ui.Reader[bool]
	winHiddenReader  ui.Reader[bool]
	winActiveReader  ui.Reader[bool]
	winSizeReader    ui.Reader[ui.Size]
}

func (st *cardController) ctx() *ui.Context { return st.cWeak.Value() }

func (st *cardController) scopeID() string {
	if st.opts.ID != "" || st.scope == nil {
		return st.opts.ID
	}
	if st.defaultID == "" {
		st.defaultID = fmt.Sprintf("hovercard-%d", st.token)
	}
	return st.defaultID
}

func (st *cardController) openDelay() time.Duration {
	if st.opts.OpenDelay < 0 {
		return 0
	}
	if st.opts.OpenDelay > 0 {
		return st.opts.OpenDelay
	}
	c := st.ctx()
	if c == nil {
		return DefaultOpenDelay
	}
	return overlay.HoverDelayIn(c, DefaultOpenDelay, overlay.HoverOpenFloor)
}

func (st *cardController) closeDelay() time.Duration {
	return resolveDuration(st.opts.CloseDelay, DefaultCloseDelay)
}

func (st *cardController) warmWindow() time.Duration {
	return resolveDuration(st.opts.WarmWindow, DefaultWarmWindow)
}

func (st *cardController) warmDelay() time.Duration {
	return resolveDuration(st.opts.WarmDelay, DefaultWarmDelay)
}

func (st *cardController) rawAnchorHovered() bool {
	c := st.ctx()
	if c == nil || !ui.Untrack(func() bool { return canHoverFor(c.Preferences()) }) {
		return false
	}
	if st.anchorHoveredSig.Peek() {
		return true
	}
	return readers.PeekBool(st.opts.Hovered)
}

func (st *cardController) effectiveDisabled() bool {
	if readers.PeekBool(st.opts.Disabled) || paintutil.DisabledNow(st.scopeEl, st.syncProbe) || st.content == nil || !st.anchor.Valid() {
		return true
	}
	if st.anchorLayout != nil && !st.anchorLayout.Ready().Peek() {
		return true
	}
	return false
}

func (st *cardController) noMotion() bool {
	return st.reducedReader.Peek() || !st.winActiveReader.Peek()
}

func (st *cardController) notifyEnclosingHover(holding bool) {
	if st.enclosing == nil || st.childHoldingRef == holding {
		return
	}
	st.childHoldingRef = holding
	delta := 1
	if !holding {
		delta = -1
	}
	next := max(0, st.enclosing.childHoverSig.Peek()+delta)
	st.enclosing.childHoverSig.Set(next)
	st.enclosing.syncLeaveGrace()
}

func (st *cardController) isHeld() bool {
	if st.rawAnchorHovered() && !st.hoverSuppressed {
		return true
	}
	if st.panelHoverSig.Peek() || st.childHoverSig.Peek() > 0 {
		return true
	}
	focusVis := st.anchor.Valid() && ui.Untrack(st.anchor.FocusVisible)
	focused := st.anchor.Valid() && ui.Untrack(st.anchor.Focused)
	effectiveFocusVis := focusVis && !st.focusSuppressed
	if effectiveFocusVis || (st.openedByFocus && focused && !st.focusSuppressed) {
		return true
	}
	if st.opts.Interactive && st.panelFocusSig.Peek() {
		return true
	}
	return false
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
	st.panelFocusSig.Set(false)
	st.notifyEnclosingHover(false)
}

func (st *cardController) close(clearWarm, instantExit bool) {
	st.hoverDwell.Reset()
	st.leaveGrace.Reset()
	var now time.Time
	if c := st.ctx(); c != nil {
		now = c.Now()
	}
	if st.scope != nil {
		st.scope.release(st.token, now, st.warmWindow(), clearWarm)
	}
	if !st.openSig.Peek() {
		if instantExit {
			st.killExit()
		}
		return
	}

	st.openSig.Set(false)
	st.panelSig.Set(ui.Element{})
	st.openedByFocus = false
	st.clearPanelInput()

	winHidden := st.winHiddenReader.Peek()
	noFade := instantExit || st.noMotion() || winHidden || !st.alive || st.effectiveDisabled()
	if !noFade && st.scope != nil && st.scope.hasPendingOther(st.token) {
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
	focusVis := st.anchor.Valid() && ui.Untrack(st.anchor.FocusVisible)
	focused := st.anchor.Valid() && ui.Untrack(st.anchor.Focused)
	st.dismissed = true
	st.dismissedFocus = focusVis || (st.openedByFocus && focused)
	st.close(true, instantExit)
	dismissHeldByFocus := focusVis || (st.dismissedFocus && focused)
	if !st.rawAnchorHovered() && !dismissHeldByFocus && !st.anchorPressed {
		st.dismissed = false
	}
}

func (st *cardController) tryOpen(byFocus bool) {
	c := st.ctx()
	if c == nil || !st.alive || st.openSig.Peek() {
		return
	}
	if st.winHiddenReader.Peek() || st.effectiveDisabled() || st.dismissed {
		return
	}
	bounds := st.anchor.Bounds()
	if bounds.W > 0 && bounds.H > 0 && !st.inViewReader.Peek() {
		return
	}
	st.hoverDwell.Reset()
	st.leaveGrace.Reset()
	st.killExit()

	now := c.Now()
	warmWin := st.warmWindow()
	swapped, warm, prevY := false, false, float32(0)
	owner := st.scope
	if owner != nil {
		swapped, warm, prevY = owner.claim(&st.scopeCB, st.scopeID(), bounds.Y, now, warmWin)
	}

	switch {
	case swapped:
		st.animMode = animModeSwap
	case warm:
		st.animMode = animModeWarm
	default:
		st.animMode = animModeCold
	}
	st.handoffDY = handoffOffset(swapped, prevY, bounds.Y)
	st.openedByFocus = byFocus
	st.openAnchor = bounds
	sz := st.winSizeReader.Peek()
	st.openWinW, st.openWinH = sz.Width, sz.Height
	if !warm {
		st.scroll.ScrollTo(0, 0)
	}

	// Notify OnOpenChange(true) before mounting content so calling Scope.Close
	// inside OnOpenChange aborts synchronously without building content.
	if st.opts.OnOpenChange != nil {
		st.opts.OnOpenChange(true)
	}
	lost := owner != nil && !owner.owns(st.token)
	if lost || !st.alive || st.winHiddenReader.Peek() || st.effectiveDisabled() {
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
	if st.noMotion() {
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
	c := st.ctx()
	if c == nil || !st.alive || st.openSig.Peek() || st.dismissed || st.hoverSuppressed {
		return
	}
	if st.winHiddenReader.Peek() || st.effectiveDisabled() || !st.rawAnchorHovered() {
		st.hoverDwell.Reset()
		st.scope.clearPending(st.token)
		return
	}
	bounds := st.anchor.Bounds()
	if bounds.W > 0 && bounds.H > 0 && !st.inViewReader.Peek() {
		st.hoverDwell.Reset()
		st.scope.clearPending(st.token)
		return
	}
	now := c.Now()
	warmWin := st.warmWindow()
	delay := st.openDelay()
	if warmWin > 0 && st.scope.isWarm(st.token, now) {
		delay = st.warmDelay()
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
	armedEpoch := st.scope.epoch()
	st.scope.armPending(&st.scopeCB)
	st.hoverDwell.StartOnWith(st.anchor, delay, overlay.HoverDwellOptions{Disabled: st.disReader}, func() {
		if !st.alive || st.openSig.Peek() || st.dismissed || st.hoverSuppressed || st.pendingGen != armedGen {
			st.scope.clearPending(st.token)
			return
		}
		if st.scope != nil && !st.scope.isPending(st.token, armedEpoch) {
			return
		}
		if st.winHiddenReader.Peek() || st.effectiveDisabled() || !st.rawAnchorHovered() {
			st.scope.clearPending(st.token)
			return
		}
		st.tryOpen(false)
	})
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
	delay := st.closeDelay()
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
	c, anchor := st.ctx(), st.anchor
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
		if b := anchor.Bounds(); b != st.anchorBoundsSig.Peek() {
			if ctx := st.ctx(); ctx != nil {
				ctx.Post(func() {
					if st.alive {
						st.anchorBoundsSig.Set(b)
					}
				})
			}
		}
	})
	st.dirSig = mount.WatchDirection(c, scope)

	st.enclosing = captureParentCard(c)
	st.token = nextCardToken.Add(1)
	st.scroll = ui.NewScrollState()
	st.openSig = ui.NewSignal(false).OwnedWrite()
	st.exitingSig = ui.NewSignal(false).OwnedWrite()
	st.panelHoverSig = ui.NewSignal(false).OwnedWrite()
	st.childHoverSig = ui.NewSignal(0).OwnedWrite()
	st.panelFocusSig = ui.NewSignal(false).OwnedWrite()
	st.anim = ui.NewAnimated(0, ui.Animation{Duration: theme.DurationNormal, Ease: overlay.EnterEase})
	st.hoverDwell = &overlay.HoverDwell{}
	st.leaveGrace = overlay.NewLeaveGrace()
	st.alive = true
	st.anchorHoveredSig = ui.NewSignal(false).OwnedWrite()
	st.reducedReader = motion.Reduced(false)
	st.inViewReader = anchor.InView(ui.InViewOptions{})
	st.winHiddenReader = c.WindowHidden()
	st.winActiveReader = c.WindowActive()
	st.winSizeReader = c.Size()

	st.disReader = ui.NewMemo(func() bool {
		return prop.ReadBool(st.opts.Disabled) || st.effDis.Get() || !st.anchorLayout.Ready().Get()
	})

	st.scopeCB = scopeCallbacks{
		token: st.token,
		onEvict: func() {
			if !st.alive {
				return
			}
			if st.rawAnchorHovered() {
				st.hoverSuppressed = true
			}
			if st.anchor.Valid() && (ui.Untrack(st.anchor.Focused) || ui.Untrack(st.anchor.FocusVisible)) {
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
			st.dismiss(true)
		},
		onPending: func() {
			// Clear exit fade for an already-open card once a sibling starts warming.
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

func (st *cardController) wireInput(c *ui.Context, anchor ui.Element) {
	onAnchorHover := func(in bool) {
		if !st.alive {
			return
		}
		st.anchorHoveredSig.Set(in)
		if !in {
			st.anchorPressed = false
			st.hoverSuppressed = false
			st.pendingGen++
			st.hoverDwell.Reset()
			st.scope.clearPending(st.token)
			focusVis := st.anchor.Valid() && ui.Untrack(st.anchor.FocusVisible)
			focused := st.anchor.Valid() && ui.Untrack(st.anchor.Focused)
			if !focusVis && !(st.dismissedFocus && focused) {
				st.dismissed = false
			}
			if st.openSig.Peek() {
				st.syncLeaveGrace()
			}
			return
		}
		if st.openSig.Peek() {
			st.leaveGrace.Reset()
		} else {
			st.startHoverOpen()
		}
	}

	// Native PreviewCardBase observes pointer hover on any anchor kind
	// (Text, Image, Icon, Box, Button) without overwriting anchor.OnHover
	// in either registration order and without setting flagClickable.
	previewHoverSig := ui.NewSignal(false).OwnedWrite()
	ui.PreviewCardBase(anchor, func(p ui.Element) {
		p.IgnoreInput(true).AccessHidden(true).Style(s.Width(0), s.Height(0), s.Opacity(0))
		p.OverlayShortcut(0, ui.KeyEscape, func() {
			if st.alive && st.openSig.Peek() && st.dismissByEscape != nil {
				st.dismissByEscape()
				return
			}
			previewHoverSig.Set(false)
		})
	}, ui.PreviewCardOptions{
		Delay:      -1,
		CloseDelay: -1,
		Open:       previewHoverSig,
	})
	ui.Watch(previewHoverSig.Get, func(on, _ bool) {
		if !st.alive {
			return
		}
		if on {
			if st.suppressNextFocusPreview {
				st.suppressNextFocusPreview = false
				previewHoverSig.Set(false)
				return
			}
			onAnchorHover(true)
			return
		}
		if st.anchorHoveredSig.Peek() {
			onAnchorHover(false)
		}
	})

	// An anchor can outlive this mount. Its input handlers have no unbind
	// operation, so drop their reference to the controller on cleanup.
	inputOwner := st

	// Non-click-capturing ObserveInput dismisses preview on primary press
	// without setting flagClickable, so inert anchors inside clickable rows
	// let clicks reach the parent row cleanly.
	anchor.ObserveInput(func(ev ui.InputEvent) {
		owner := inputOwner
		if owner == nil || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			owner.anchorPressed = true
			owner.dismiss(true)
		case ui.InputPointerUp:
			owner.anchorPressed = false
			focusVis := owner.anchor.Valid() && ui.Untrack(owner.anchor.FocusVisible)
			focused := owner.anchor.Valid() && ui.Untrack(owner.anchor.Focused)
			if !owner.rawAnchorHovered() && !focusVis && !(owner.dismissedFocus && focused) {
				owner.dismissed = false
			}
		}
	})
	anchor.OnKey(func(k ui.KeyEvent) bool {
		owner := inputOwner
		if owner == nil || k.Mods != 0 {
			return false
		}
		if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
			owner.dismiss(true)
		}
		return false
	})

	// Cleanup releases scope ownership, pending dwell, element/context handles,
	// and fires OnOpenChange(false) when the trigger unmounts while open.
	ui.OnCleanup(func() {
		wasOpen := st.openSig.Peek()
		onOpenChange := st.opts.OnOpenChange
		warmWin := st.warmWindow()
		scope := st.scope
		inputOwner = nil
		st.alive = false
		st.hoverDwell.Reset()
		st.leaveGrace.Reset()
		st.notifyEnclosingHover(false)
		if scope != nil {
			now := scope.lastNow
			if now.IsZero() {
				if ctx := st.ctx(); ctx != nil {
					now = ctx.Now()
				}
			}
			scope.release(st.token, now, warmWin, false)
			scope.clearExiting(st.token)
		}
		st.openSig.Set(false)
		st.exitingSig.Set(false)
		st.panelSig.Set(ui.Element{})
		st.mountedPanel = ui.Element{}
		st.anchor = ui.Element{}
		st.scopeEl = ui.Element{}
		st.syncProbe = ui.Element{}
		st.enclosing = nil
		st.scope = nil
		st.content = nil
		st.anchorLayout = nil
		st.dismissByEscape = nil
		st.cWeak = weak.Pointer[ui.Context]{}
		if wasOpen && onOpenChange != nil {
			onOpenChange(false)
		}
	})

	// Unmount exit layer cleanly once exit fade reaches 0.
	ui.Watch(st.anim.Settled, func(settled, _ bool) {
		if !st.alive || !settled {
			return
		}
		if !st.openSig.Peek() && st.exitingSig.Peek() && st.anim.Peek() <= 0.001 {
			st.exitingSig.Set(false)
			st.scope.clearExiting(st.token)
		}
	})
}

func (st *cardController) watchLifecycle(c *ui.Context, anchor ui.Element) {
	type lifecycleSnap struct {
		disabled    bool
		siblingDis  bool
		anchorReady bool
		winHidden   bool
		winActive   bool
		inView      bool
		canHover    bool
		extHovered  bool
		focusVis    bool
		focused     bool
		panelFocus  bool
		bounds      ui.Rect
		winSize     ui.Size
		reduced     bool
	}
	initialHoverEvaluated := false
	var prev lifecycleSnap
	ui.Effect(func() {
		next := lifecycleSnap{
			disabled:    prop.ReadBool(st.opts.Disabled),
			siblingDis:  st.effDis.Get(),
			anchorReady: st.anchorLayout.Ready().Get(),
			winHidden:   st.winHiddenReader.Get(),
			winActive:   st.winActiveReader.Get(),
			inView:      st.inViewReader.Get(),
			canHover:    canHoverFor(c.Preferences()),
			extHovered:  prop.ReadBool(st.opts.Hovered),
			focusVis:    anchor.FocusVisible(),
			focused:     anchor.Focused(),
			panelFocus:  st.panelFocusSig.Get(),
			bounds:      st.anchorBoundsSig.Get(),
			winSize:     st.winSizeReader.Get(),
			reduced:     st.reducedReader.Get(),
		}
		readers.Untrack(func() {
			if !st.alive {
				return
			}
			oldPrev := prev
			prev = next

			if !oldPrev.focusVis && next.focusVis {
				st.suppressNextFocusPreview = true
				c.Post(func() { st.suppressNextFocusPreview = false })
			}

			// Mid-animation reduced motion or inactive window: settle immediately with 0 frames.
			if next.reduced || !next.winActive {
				if st.openSig.Peek() {
					paintutil.Snap(st.anim, 1)
				} else if st.exitingSig.Peek() {
					st.killExit()
				}
			}

			if next.winHidden {
				st.scope.clearWarmth()
			}
			if next.winHidden || next.disabled || next.siblingDis || !next.anchorReady || st.content == nil {
				st.close(true, true)
				return
			}

			// Refresh Scope warmth/position while open.
			if st.openSig.Peek() && st.scope != nil && st.scope.owns(st.token) {
				st.scope.touch(st.token, st.scopeID(), next.bounds.Y, c.Now(), st.warmWindow())
			}

			// Clear focus suppression/dismissal when focus leaves anchor.
			rawFocus := next.focusVis || next.focused
			if !rawFocus {
				st.focusSuppressed = false
				st.dismissedFocus = false
				if !st.rawAnchorHovered() && !st.anchorPressed {
					st.dismissed = false
				}
			}

			// Dismiss if trigger clipped offscreen.
			if next.bounds.W > 0 && next.bounds.H > 0 && !next.inView {
				if st.openSig.Peek() || st.hoverDwell.Active() {
					st.close(true, true)
				}
				return
			}

			// Dismiss if an outer scroll container moved a still-visible trigger > 12 DIP.
			if st.openSig.Peek() && next.bounds.W > 0 && next.bounds.H > 0 {
				resized := next.winSize.Width != st.openWinW || next.winSize.Height != st.openWinH
				if resized {
					st.openWinW, st.openWinH = next.winSize.Width, next.winSize.Height
					st.openAnchor = next.bounds
				} else if st.openAnchor.W > 0 && st.openAnchor.H > 0 {
					moved := math.Abs(float64(next.bounds.X-st.openAnchor.X)) > 12 ||
						math.Abs(float64(next.bounds.Y-st.openAnchor.Y)) > 12
					if moved {
						st.dismiss(false)
						return
					}
				} else {
					st.openWinW, st.openWinH = next.winSize.Width, next.winSize.Height
					st.openAnchor = next.bounds
				}
			}

			// Keyboard FocusVisible opens immediately when not suppressed/dismissed.
			effectiveFocusVis := next.focusVis && !st.focusSuppressed
			if !st.openSig.Peek() && effectiveFocusVis && !st.dismissed {
				st.tryOpen(true)
				return
			}

			// Evaluate initial external Hovered on first confirmed InView + ready layout.
			firstVisible := false
			if !initialHoverEvaluated && next.inView && next.anchorReady {
				initialHoverEvaluated = true
				firstVisible = true
			}

			// Restart hover dwell on restored availability, first visibility, or external Hovered/canHover transitions.
			rawHover := st.rawAnchorHovered()
			restored := (oldPrev.winHidden && !next.winHidden) ||
				(oldPrev.disabled && !next.disabled) ||
				(oldPrev.siblingDis && !next.siblingDis) ||
				(!oldPrev.anchorReady && next.anchorReady)
			if !rawHover {
				st.hoverSuppressed = false
				st.pendingGen++
				st.hoverDwell.Reset()
				st.scope.clearPending(st.token)
			} else if !st.openSig.Peek() && (firstVisible || restored || next.extHovered != oldPrev.extHovered || next.canHover != oldPrev.canHover) {
				if restored {
					st.pendingGen++
					st.hoverDwell.Reset()
				}
				// Defer through c.Post so HoverDwell.StartOnWith runs inside an active
				// window turn even when signals changed from outside a frame.
				scope, gen := st.scope, st.pendingGen
				epoch := scope.epoch()
				c.Post(func() {
					if st.alive && scope == st.scope && epoch == scope.epoch() && gen == st.pendingGen {
						st.startHoverOpen()
					}
				})
			}

			if st.openSig.Peek() {
				if st.isHeld() {
					st.leaveGrace.Reset()
				} else {
					// Defer LeaveGrace.Start onto a window turn when Watch flushed from external Set.
					c.Post(func() {
						if st.alive && st.openSig.Peek() {
							st.syncLeaveGrace()
						}
					})
				}
			}
		})
	})
}

func (st *cardController) mountOverlay(anchor ui.Element) {
	mounted := ui.NewMemo(func() bool {
		return st.openSig.Get() || st.exitingSig.Get()
	})

	layoutMemo := ui.NewMemoFunc(func() *hoverCardPlacementLayout {
		sz := st.winSizeReader.Get()
		rtl := st.dirSig.Get() == ui.RightToLeft
		value := resolveHoverCardPlacement(st.opts, st.anchorBoundsSig.Get(), sz.Width, sz.Height, rtl)
		return &value
	}, func(a, b *hoverCardPlacementLayout) bool { return *a == *b })

	buildPanel := func(panel ui.Element) {
		// DynamicOn builds a replacement before cleaning up its predecessor.
		if st.mountedPanel.Valid() {
			st.clearPanelInput()
		}
		st.enterDX, st.enterDY = layoutMemo.Peek().dx, layoutMemo.Peek().dy

		panel.Style(
			s.Direction(s.Vertical),
			s.Cursor(s.CursorDefault),
			s.Overflow(s.Scroll),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Gap(12),
			s.Dynamic(func() s.Attr {
				l := layoutMemo.Get()
				tok := *st.tokens.Get()
				// Keep the reading surface opaque over the page behind it.
				tok.Surface.Overlay = theme.WithAlpha8(tok.Surface.Overlay, 255)
				maxH := l.maxH
				if l.overlap {
					sz := st.winSizeReader.Get()
					maxH = min(maxH, max(float32(1), sz.Height-2*l.edge))
				}
				return s.Of(
					s.Width(l.cardW),
					s.MaxHeight(maxH),
					s.Padding(l.padY, l.padX),
					tok.FloatingStyle(),
				)
			}),
			ui.LiveOpacity(func() float32 {
				t := st.anim.Get()
				if !st.exitFade && st.animMode == animModeSwap {
					return 0.80 + 0.20*t
				}
				return t
			}),
			ui.LivePose(func() s.Transform {
				t := st.anim.Get()
				if t >= 0.999 {
					return s.Transform{}
				}
				inv := 1 - t
				if st.exitFade {
					if st.animMode == animModeCold {
						return s.Transform{
							Scale: 1 - 0.015*inv,
							X:     st.enterDX * 0.5 * inv,
							Y:     st.enterDY * 0.5 * inv,
						}
					}
					return s.Transform{}
				}
				switch st.animMode {
				case animModeSwap:
					return s.Transform{Y: st.handoffDY * inv}
				case animModeWarm:
					return s.Transform{Scale: 1 - 0.015*inv}
				default:
					return s.Transform{
						Scale: 1 - 0.03*inv,
						X:     st.enterDX * inv,
						Y:     st.enterDY * inv,
					}
				}
			}),
		)
		panel.Scrollbars(true).TrackScroll(st.scroll)

		// While exiting, remove the panel from input and assistive technology
		// immediately so it never intercepts clicks or exposes stale roles.
		panel.IgnoreInput(func() bool { return !st.openSig.Get() })
		panel.AccessHidden(func() bool { return !st.openSig.Get() })

		if st.opts.Interactive {
			panel.Role(ui.RoleDialog)
		} else {
			panel.Role(ui.RoleTooltip).KeepFocus()
		}
		mount.BindLabel(panel, st.opts.Label)

		panel.OnHover(func(in bool) {
			c := st.ctx()
			if c == nil || !st.alive || !st.openSig.Peek() {
				return
			}
			hovered := in && ui.Untrack(func() bool { return canHoverFor(c.Preferences()) })
			st.panelHoverSig.Set(hovered)
			st.notifyEnclosingHover(hovered)
			if hovered {
				st.leaveGrace.Reset()
			} else {
				st.syncLeaveGrace()
			}
		})

		panelEscape := func() {
			if !st.alive || !st.openSig.Peek() {
				return
			}
			hadFocus := st.opts.Interactive && ui.Untrack(panel.FocusWithin)
			st.dismiss(false)
			if hadFocus && anchor.Valid() && !st.effectiveDisabled() {
				st.focusSuppressed = true
				st.suppressNextFocusPreview = true
				if c := st.ctx(); c != nil {
					c.Post(func() { st.suppressNextFocusPreview = false })
				}
				anchor.Focus()
			}
		}
		st.dismissByEscape = panelEscape
		panel.OverlayShortcut(0, ui.KeyEscape, panelEscape)

		panel.OnPressOutside(func() {
			if !st.alive || !st.openSig.Peek() {
				return
			}
			st.dismiss(false)
		})

		if st.opts.Interactive {
			ui.Watch(panel.FocusWithin, func(in, _ bool) {
				if !st.alive {
					return
				}
				st.panelFocusSig.Set(in)
				if in {
					st.leaveGrace.Reset()
				} else if st.openSig.Peek() {
					st.syncLeaveGrace()
				}
			})
		}

		st.mountedPanel = panel
		st.publishPanel()
		ui.OnCleanup(func() {
			if st.mountedPanel != panel {
				return
			}
			st.mountedPanel = ui.Element{}
			st.panelSig.Set(ui.Element{})
			st.dismissByEscape = nil
			st.clearPanelInput()
		})

		panel.Children(func() {
			if st.content != nil {
				if c := st.ctx(); c != nil {
					withParentCard(c, st, st.content)
				}
			}
		})
	}

	var (
		lastAttach attachKey
		hasAttach  bool
		attachRev  uint64
	)
	readAttachRev := func() uint64 {
		l := layoutMemo.Get()
		next := attachKey{
			side:    l.side,
			align:   l.align,
			gap:     l.gap,
			edge:    l.edge,
			overlap: l.overlap,
		}
		if !hasAttach || next != lastAttach {
			hasAttach = true
			lastAttach = next
			attachRev++
		}
		return attachRev
	}

	ui.Show(mounted, func() {
		mount.KeyedUint64(readAttachRev, func(_ uint64) {
			k := lastAttach
			if k.overlap {
				overlay.Owner(st.token, func(_ ui.Element) {
					panel := ui.Box().Style(
						s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
						s.Margin(k.edge, 0, 0, k.edge),
					)
					buildPanel(panel)
				})
				return
			}
			ui.AttachTo(anchor, ui.Placement{
				Side:       k.side,
				Align:      k.align,
				Offset:     k.gap,
				EdgeMargin: k.edge,
			}, buildPanel)
		})
	})
}
