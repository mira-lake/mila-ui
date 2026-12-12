package hovercard

import (
	"fmt"
	"math"
	"reflect"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/motion"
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

// OptionsValue is a static or reactive [Options] source accepted by [HoverCard].
type OptionsValue interface {
	Options | func() Options | *ui.Signal[Options] | *ui.Memo[Options] | *ui.Async[Options]
}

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
	Label string
	// Interactive allows pointer-clickable and keyboard-focusable controls inside
	// the hover panel (such as a navigation button to a detail panel). When true,
	// the overlay uses RoleDialog without KeepFocus or DescribedBy, stays open
	// while focus remains inside the panel, and returns focus to anchor on Escape.
	Interactive bool
	// Disabled prevents opening and closes the card if currently shown.
	Disabled bool
	// ReduceMotion disables open/close transitions in addition to system ReduceMotion preferences.
	ReduceMotion bool
	// Hovered optionally supplies an external reactive hover state for composite
	// trigger rows that coordinate hover with interactive children.
	Hovered ui.Reader[bool]
	// OnOpenChange runs when the card transitions between closed and open states,
	// including when an open trigger unmounts.
	OnOpenChange func(open bool)
}

type parentCardEntry struct {
	c  *ui.Context
	st *cardController
}

var (
	parentCardMu    sync.Mutex
	parentCardStack []parentCardEntry
)

func captureParentCard(c *ui.Context) *cardController {
	parentCardMu.Lock()
	defer parentCardMu.Unlock()
	for i := len(parentCardStack) - 1; i >= 0; i-- {
		if parentCardStack[i].c == c {
			return parentCardStack[i].st
		}
	}
	return nil
}

func withParentCard(c *ui.Context, st *cardController, fn func()) {
	parentCardMu.Lock()
	parentCardStack = append(parentCardStack, parentCardEntry{c: c, st: st})
	idx := len(parentCardStack) - 1
	parentCardMu.Unlock()
	defer func() {
		parentCardMu.Lock()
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
		parentCardMu.Unlock()
	}()
	fn()
}

func optionsSource[V OptionsValue](v V) (read func() Options, dynamic bool, initialScope *Scope) {
	switch x := any(v).(type) {
	case Options:
		return func() Options { return x }, false, x.Scope
	case func() Options:
		if x != nil {
			return x, true, ui.Untrack(x).Scope
		}
	case *ui.Signal[Options]:
		if x != nil {
			return x.Get, true, x.Peek().Scope
		}
	case *ui.Memo[Options]:
		if x != nil {
			return x.Get, true, x.Peek().Scope
		}
	case *ui.Async[Options]:
		if x != nil {
			return x.Get, true, x.Peek().Scope
		}
	}
	return func() Options { return Options{} }, false, nil
}

func isNilBoolReader(r ui.Reader[bool]) bool {
	if r == nil {
		return true
	}
	rv := reflect.ValueOf(r)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Func, reflect.Map, reflect.Slice, reflect.Chan:
		return rv.IsNil()
	default:
		return false
	}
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
	side        ui.Side
	align       s.Alignment
	gap         float32
	edge        float32
	overlap     bool
	interactive bool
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

type cardController struct {
	c         *ui.Context
	anchor    ui.Element
	enclosing *cardController

	token     uint64
	defaultID string
	scope     *Scope
	scopeCB   scopeCallbacks

	readOpts func() Options
	optsDyn  bool
	content  func()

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
	optionsReady    bool
	openedByFocus   bool
	focusSuppressed bool
	hoverSuppressed bool
	dismissed       bool
	dismissedFocus  bool
	anchorPressed   bool
	childHoldingRef bool
	pendingGen      uint64

	openAnchor ui.Rect
	openWinW   float32
	openWinH   float32

	anchorHoveredSig  *ui.Signal[bool]
	siblingDisSig     *ui.Signal[bool]
	siblingPaintedDis bool
	anchorLayout      *overlay.AnchorLayout
	disReader         ui.Reader[bool]
	reducedReader     ui.Reader[bool]
	inViewReader      ui.Reader[bool]
	winHiddenReader   ui.Reader[bool]
	winSizeReader     ui.Reader[ui.Size]
}

func (st *cardController) scopeID(o Options) string {
	if o.ID != "" || o.Scope == nil {
		return o.ID
	}
	if st.defaultID == "" {
		st.defaultID = fmt.Sprintf("hovercard-%d", st.token)
	}
	return st.defaultID
}

func (st *cardController) curOptions() Options {
	return ui.Untrack(st.readOpts)
}

func (st *cardController) openDelay(o Options) time.Duration {
	if o.OpenDelay < 0 {
		return 0
	}
	if o.OpenDelay > 0 {
		return o.OpenDelay
	}
	return overlay.HoverDelayIn(st.c, DefaultOpenDelay, overlay.HoverOpenFloor)
}

func (st *cardController) closeDelay(o Options) time.Duration {
	return resolveDuration(o.CloseDelay, DefaultCloseDelay)
}

func (st *cardController) warmWindow(o Options) time.Duration {
	return resolveDuration(o.WarmWindow, DefaultWarmWindow)
}

func (st *cardController) warmDelay(o Options) time.Duration {
	return resolveDuration(o.WarmDelay, DefaultWarmDelay)
}

func (st *cardController) rawAnchorHovered(o Options) bool {
	if !canHoverFor(ui.Untrack(st.c.Preferences)) {
		return false
	}
	if st.anchorHoveredSig.Peek() {
		return true
	}
	if !isNilBoolReader(o.Hovered) && o.Hovered.Peek() {
		return true
	}
	return false
}

func (st *cardController) effectiveDisabled(o Options) bool {
	if o.Disabled || st.siblingPaintedDis || st.siblingDisSig.Peek() || st.content == nil || !st.anchor.Valid() {
		return true
	}
	if st.anchorLayout != nil && !st.anchorLayout.Ready().Peek() {
		return true
	}
	return false
}

func (st *cardController) isReduced(o Options) bool {
	return o.ReduceMotion || st.reducedReader.Peek()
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

func (st *cardController) isHeld(o Options) bool {
	if st.rawAnchorHovered(o) && !st.hoverSuppressed {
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
	if o.Interactive && st.panelFocusSig.Peek() {
		return true
	}
	return false
}

func (st *cardController) killExit() {
	if !st.exitingSig.Peek() {
		return
	}
	st.snapAnim(0)
	st.exitingSig.Set(false)
	st.scope.clearExiting(st.token)
	st.notifyEnclosingHover(false)
}

func (st *cardController) snapAnim(v float32) {
	if st.anim.Peek() != v || !ui.Untrack(st.anim.Settled) || st.anim.Velocity() != 0 {
		st.anim.Jump(v)
		st.anim.Stop()
	}
}

// A fading panel stays mounted but is no longer public. Reopening it can
// leave both Show and DynamicOn unchanged, so either opening or mounting
// can be the last step before the panel is available.
func (st *cardController) publishPanel(interactive bool) {
	panel := st.mountedPanel
	if !st.openSig.Peek() || !panel.Valid() || st.panelSig.Peek() == panel {
		return
	}
	st.panelSig.Set(panel)
	if !interactive {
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
	o := st.curOptions()
	now := st.c.Now()
	warmWin := st.warmWindow(o)
	if st.scope != nil {
		st.scope.release(st.token, now, warmWin, clearWarm)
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

	reduced := st.isReduced(o)
	winHidden := st.winHiddenReader.Peek()
	noFade := instantExit || reduced || winHidden || !st.alive || st.effectiveDisabled(o)
	if !noFade && st.scope != nil && st.scope.hasPendingOther(st.token) {
		noFade = true
	}
	if noFade {
		st.snapAnim(0)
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

	if o.OnOpenChange != nil {
		o.OnOpenChange(false)
	}
}

func (st *cardController) dismiss(instantExit bool) {
	o := st.curOptions()
	focusVis := st.anchor.Valid() && ui.Untrack(st.anchor.FocusVisible)
	focused := st.anchor.Valid() && ui.Untrack(st.anchor.Focused)
	st.dismissed = true
	st.dismissedFocus = focusVis || (st.openedByFocus && focused)
	st.close(true, instantExit)
	dismissHeldByFocus := focusVis || (st.dismissedFocus && focused)
	if !st.rawAnchorHovered(o) && !dismissHeldByFocus && !st.anchorPressed {
		st.dismissed = false
	}
}

func (st *cardController) tryOpen(byFocus bool) {
	if !st.alive || st.openSig.Peek() {
		return
	}
	o := st.curOptions()
	if st.winHiddenReader.Peek() || st.effectiveDisabled(o) || st.dismissed {
		return
	}
	bounds := st.anchor.Bounds()
	if bounds.W > 0 && bounds.H > 0 && !st.inViewReader.Peek() {
		return
	}
	st.hoverDwell.Reset()
	st.leaveGrace.Reset()
	st.killExit()

	now := st.c.Now()
	warmWin := st.warmWindow(o)
	swapped, warm, prevY := false, false, float32(0)
	owner := st.scope
	if owner != nil {
		swapped, warm, prevY = owner.claim(&st.scopeCB, st.scopeID(o), bounds.Y, now, warmWin)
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
	if o.OnOpenChange != nil {
		o.OnOpenChange(true)
	}
	lost := owner != st.scope || (owner != nil && !owner.owns(st.token))
	if lost || !st.alive || st.winHiddenReader.Peek() || st.effectiveDisabled(st.curOptions()) {
		st.openedByFocus = false
		if lost {
			st.dismissed = true
			st.dismissedFocus = byFocus
		} else {
			st.close(true, true)
		}
		st.snapAnim(0)
		st.exitingSig.Set(false)
		// The opening was announced, but never committed to openSig.
		// Pair it with the same callback even if the options have changed.
		if o.OnOpenChange != nil {
			o.OnOpenChange(false)
		}
		return
	}

	st.exitFade = false
	st.exitingSig.Set(false)
	if st.isReduced(o) {
		st.snapAnim(1)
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
	st.publishPanel(o.Interactive)
}

func (st *cardController) startHoverOpen() {
	if !st.alive || !st.optionsReady || st.openSig.Peek() || st.dismissed || st.hoverSuppressed {
		return
	}
	o := st.curOptions()
	if st.winHiddenReader.Peek() || st.effectiveDisabled(o) || !st.rawAnchorHovered(o) {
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
	now := st.c.Now()
	warmWin := st.warmWindow(o)
	delay := st.openDelay(o)
	if warmWin > 0 && st.scope.isWarm(st.token, now) {
		delay = st.warmDelay(o)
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
		cur := st.curOptions()
		if st.winHiddenReader.Peek() || st.effectiveDisabled(cur) || !st.rawAnchorHovered(cur) {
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
	o := st.curOptions()
	if st.isHeld(o) {
		st.leaveGrace.Reset()
		return
	}
	delay := st.closeDelay(o)
	if delay <= 0 {
		st.close(false, false)
		return
	}
	st.leaveGrace.Start(delay, func() {
		if !st.alive || !st.openSig.Peek() {
			return
		}
		cur := st.curOptions()
		if !st.isHeld(cur) {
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
func HoverCard[V OptionsValue](anchor ui.Element, o V, content func()) ui.Reader[ui.Element] {
	panelSig := ui.NewSignal(ui.Element{}).OwnedWrite()
	if !anchor.Valid() {
		return panelSig
	}
	st := &cardController{
		c:        ui.Current(),
		anchor:   anchor,
		content:  content,
		panelSig: panelSig,
	}
	baseTokens := theme.TokensOf()
	st.readOpts, st.optsDyn, st.scope = optionsSource(o)
	st.mount(baseTokens)
	return panelSig
}

func (st *cardController) mount(baseTokens ui.Reader[*theme.Tokens]) {
	c, anchor := st.c, st.anchor
	st.siblingDisSig = ui.NewSignal(false).OwnedWrite()
	st.anchorLayout = overlay.WatchAnchorLayoutWith(ui.NewSignal(anchor), st.siblingDisSig)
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
	st.reducedReader = motion.Reduced(func() bool { return st.readOpts().ReduceMotion })
	st.inViewReader = anchor.InView(ui.InViewOptions{})
	st.winHiddenReader = c.WindowHidden()
	st.winSizeReader = c.Size()

	st.disReader = ui.NewMemo(func() bool {
		return st.readOpts().Disabled || st.siblingDisSig.Get() || !st.anchorLayout.Ready().Get()
	})

	st.scopeCB = scopeCallbacks{
		token: st.token,
		onEvict: func() {
			if !st.alive {
				return
			}
			cur := st.curOptions()
			if st.rawAnchorHovered(cur) {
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

	// Track enclosing subtree direction (respecting fixed ancestor Direction overrides).
	dirSig := ui.NewSignal(ui.Untrack(c.Direction)).OwnedWrite()
	ui.Effect(func() {
		dir := c.Direction()
		if dirSig.Peek() != dir {
			dirSig.Set(dir)
		}
	})

	// Track dynamic native ui.Themed(signal) overrides and window c.SetTheme
	// switches on the anchor subtree without touching caller Draw/DrawOver/OnHover slots.
	overrideTheme := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	tokens := ui.NewMemo(func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		return baseTokens.Get()
	})
	anchorBoundsSig := ui.NewSignal(anchor.Bounds()).OwnedWrite()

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

	// Inert 1x1 probe in the enclosing container observes ancestor Disabled,
	// live anchor bounds (for outer scroll dismissal), and dynamic ui.Themed(signal)
	// updates across all anchor kinds (including leaf ui.Text) without adding
	// children to anchor or touching caller Draw/DrawOver slots.
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0), s.Left(0),
		s.Width(1), s.Height(1),
	).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).Draw(func(p *ui.Painter, _ ui.Rect) {
		if !st.alive || !anchor.Valid() {
			return
		}
		d := p.Disabled()
		st.siblingPaintedDis = d
		if d != st.siblingDisSig.Peek() {
			c.Post(func() {
				if st.alive {
					st.siblingDisSig.Set(d)
				}
			})
		}
		if b := anchor.Bounds(); b != anchorBoundsSig.Peek() {
			c.Post(func() {
				if st.alive {
					anchorBoundsSig.Set(b)
				}
			})
		}
		base := baseTokens.Peek()
		winTheme := ui.Untrack(func() *ui.Theme { return c.Theme() })
		nt := p.Theme()
		if nt != nil && (winTheme == nil || *nt != *winTheme) && (base == nil || base.Native == nil || *nt != *base.Native) {
			if prev := overrideTheme.Peek(); prev == nil || *prev != *nt {
				cp := *nt
				c.Post(func() {
					if st.alive {
						overrideTheme.Set(&cp)
					}
				})
			}
		} else if overrideTheme.Peek() != nil {
			c.Post(func() {
				if st.alive {
					overrideTheme.Set(nil)
				}
			})
		}
	})

	// Native PreviewCardBase observes pointer hover on any anchor kind
	// (Text, Image, Icon, Box, Button) without overwriting anchor.OnHover
	// in either registration order and without setting flagClickable.
	var dismissByEscape func()
	suppressNextFocusPreview := false
	previewHoverSig := ui.NewSignal(false).OwnedWrite()
	ui.PreviewCardBase(anchor, func(p ui.Element) {
		p.IgnoreInput(true).AccessHidden(true).Style(s.Width(0), s.Height(0), s.Opacity(0))
		p.OverlayShortcut(0, ui.KeyEscape, func() {
			if st.alive && st.openSig.Peek() && dismissByEscape != nil {
				dismissByEscape()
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
			if suppressNextFocusPreview {
				suppressNextFocusPreview = false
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
		st := inputOwner
		if st == nil || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			st.anchorPressed = true
			st.dismiss(true)
		case ui.InputPointerUp:
			st.anchorPressed = false
			cur := st.curOptions()
			focusVis := st.anchor.Valid() && ui.Untrack(st.anchor.FocusVisible)
			focused := st.anchor.Valid() && ui.Untrack(st.anchor.Focused)
			if !st.rawAnchorHovered(cur) && !focusVis && !(st.dismissedFocus && focused) {
				st.dismissed = false
			}
		}
	})
	anchor.OnKey(func(k ui.KeyEvent) bool {
		st := inputOwner
		if st == nil || k.Mods != 0 {
			return false
		}
		if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
			st.dismiss(true)
		}
		return false
	})

	// Cleanup releases scope ownership, pending dwell, and fires OnOpenChange(false)
	// when the trigger unmounts while open.
	ui.OnCleanup(func() {
		wasOpen := st.openSig.Peek()
		cur := st.curOptions()
		inputOwner = nil
		st.alive = false
		st.hoverDwell.Reset()
		st.leaveGrace.Reset()
		st.notifyEnclosingHover(false)
		if st.scope != nil {
			now := st.scope.lastNow
			if now.IsZero() {
				now = c.Now()
			}
			st.scope.release(st.token, now, st.warmWindow(cur), false)
			st.scope.clearExiting(st.token)
		}
		st.openSig.Set(false)
		st.exitingSig.Set(false)
		st.panelSig.Set(ui.Element{})
		if wasOpen && cur.OnOpenChange != nil {
			cur.OnOpenChange(false)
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

	// Reactive lifecycle watch: coordinates options/scope/disabled/hidden/focus/
	// hover/inView/scroll-movement/reduced-motion transitions.
	type lifecycleSnap struct {
		opts        Options
		siblingDis  bool
		anchorReady bool
		winHidden   bool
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
		opts := st.readOpts()
		extHover := false
		if !isNilBoolReader(opts.Hovered) {
			extHover = opts.Hovered.Get()
		}
		next := lifecycleSnap{
			opts:        opts,
			siblingDis:  st.siblingDisSig.Get(),
			anchorReady: st.anchorLayout.Ready().Get(),
			winHidden:   st.winHiddenReader.Get(),
			inView:      st.inViewReader.Get(),
			canHover:    canHoverFor(c.Preferences()),
			extHovered:  extHover,
			focusVis:    anchor.FocusVisible(),
			focused:     anchor.Focused(),
			panelFocus:  st.panelFocusSig.Get(),
			bounds:      anchorBoundsSig.Get(),
			winSize:     st.winSizeReader.Get(),
			reduced:     st.reducedReader.Get(),
		}
		ui.Untrack(func() struct{} {
			if !st.alive {
				return struct{}{}
			}
			oldPrev := prev
			prev = next
			if !st.optionsReady {
				// An async source can deliver its first value after layout,
				// while a pointer or keyboard focus is already on the anchor.
				st.optionsReady = true
				st.scope = next.opts.Scope
				if !next.anchorReady {
					return struct{}{}
				}
			}

			if !oldPrev.focusVis && next.focusVis {
				suppressNextFocusPreview = true
				c.Post(func() { suppressNextFocusPreview = false })
			}

			// Handle Scope pointer swap: release old scope and reset any pending dwell.
			scopeSwitched := st.scope != next.opts.Scope
			if scopeSwitched {
				oldScope := st.scope
				now := c.Now()
				st.pendingGen++
				st.hoverDwell.Reset()
				if oldScope != nil {
					oldScope.clearPending(st.token)
					oldScope.clearExiting(st.token)
					if st.openSig.Peek() {
						oldScope.release(st.token, now, st.warmWindow(oldPrev.opts), false)
					}
				}
				st.scope = next.opts.Scope
				if st.openSig.Peek() {
					st.close(false, true)
				}
			}

			// Mid-animation ReduceMotion snap: jump immediately to open/closed endpoint.
			if next.opts.ReduceMotion || next.reduced {
				if st.openSig.Peek() {
					st.snapAnim(1)
				} else if st.exitingSig.Peek() {
					st.killExit()
				}
			}

			if next.winHidden {
				st.scope.clearWarmth()
			}
			if next.winHidden || next.opts.Disabled || next.siblingDis || !next.anchorReady || st.content == nil {
				st.close(true, true)
				return struct{}{}
			}

			// Update Scope active ID/warmth while open.
			if st.openSig.Peek() && st.scope != nil && st.scope.owns(st.token) {
				st.scope.touch(st.token, st.scopeID(next.opts), next.bounds.Y, c.Now(), st.warmWindow(next.opts))
			}

			// Clear focus suppression/dismissal when focus leaves anchor.
			rawFocus := next.focusVis || next.focused
			if !rawFocus {
				st.focusSuppressed = false
				st.dismissedFocus = false
				if !st.rawAnchorHovered(next.opts) && !st.anchorPressed {
					st.dismissed = false
				}
			}

			// Dismiss if trigger clipped offscreen.
			if next.bounds.W > 0 && next.bounds.H > 0 && !next.inView {
				if st.openSig.Peek() || st.hoverDwell.Active() {
					st.close(true, true)
				}
				return struct{}{}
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
						return struct{}{}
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
				return struct{}{}
			}

			// Evaluate initial external Hovered on first confirmed InView + ready layout.
			firstVisible := false
			if !initialHoverEvaluated && next.inView && next.anchorReady {
				initialHoverEvaluated = true
				firstVisible = true
			}

			// Restart hover dwell on scope swap, restored availability, first visibility, or external Hovered/canHover transitions.
			rawHover := st.rawAnchorHovered(next.opts)
			restored := (oldPrev.winHidden && !next.winHidden) ||
				(oldPrev.opts.Disabled && !next.opts.Disabled) ||
				(oldPrev.siblingDis && !next.siblingDis) ||
				(!oldPrev.anchorReady && next.anchorReady)
			if !rawHover {
				st.hoverSuppressed = false
				st.pendingGen++
				st.hoverDwell.Reset()
				st.scope.clearPending(st.token)
			} else if !st.openSig.Peek() && (firstVisible || scopeSwitched || restored || next.extHovered != oldPrev.extHovered || next.canHover != oldPrev.canHover) {
				if restored {
					st.pendingGen++
					st.hoverDwell.Reset()
				}
				// Defer through c.Post so HoverDwell.StartOnWith runs inside an active
				// window turn even when Options/Scope changed from outside a frame.
				scope, gen := st.scope, st.pendingGen
				epoch := scope.epoch()
				c.Post(func() {
					if scope == st.scope && epoch == scope.epoch() && gen == st.pendingGen {
						st.startHoverOpen()
					}
				})
			}

			if st.openSig.Peek() {
				if st.isHeld(next.opts) {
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
			return struct{}{}
		})
	})

	mounted := ui.NewMemo(func() bool {
		return st.openSig.Get() || st.exitingSig.Get()
	})

	layoutMemo := ui.NewMemo(func() hoverCardPlacementLayout {
		opts := st.readOpts()
		sz := st.winSizeReader.Get()
		rtl := dirSig.Get() == ui.RightToLeft
		return resolveHoverCardPlacement(opts, anchorBoundsSig.Get(), sz.Width, sz.Height, rtl)
	})

	attachKeyMemo := ui.NewMemo(func() attachKey {
		l := layoutMemo.Get()
		return attachKey{
			side:        l.side,
			align:       l.align,
			gap:         l.gap,
			edge:        l.edge,
			overlap:     l.overlap,
			interactive: st.readOpts().Interactive,
		}
	})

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
				tok := *tokens.Get()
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

		initO := st.curOptions()
		if initO.Interactive {
			panel.Role(ui.RoleDialog)
		} else {
			panel.Role(ui.RoleTooltip).KeepFocus()
		}
		if st.optsDyn {
			panel.Label(func() string { return st.readOpts().Label })
		} else if initO.Label != "" {
			panel.Label(initO.Label)
		}

		panel.OnHover(func(in bool) {
			if !st.alive || !st.openSig.Peek() {
				return
			}
			hovered := in && canHoverFor(ui.Untrack(c.Preferences))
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
			cur := st.curOptions()
			hadFocus := cur.Interactive && ui.Untrack(panel.FocusWithin)
			st.dismiss(false)
			if hadFocus && anchor.Valid() && !st.effectiveDisabled(cur) {
				st.focusSuppressed = true
				suppressNextFocusPreview = true
				c.Post(func() { suppressNextFocusPreview = false })
				anchor.Focus()
			}
		}
		dismissByEscape = panelEscape
		panel.OverlayShortcut(0, ui.KeyEscape, panelEscape)

		panel.OnPressOutside(func() {
			if !st.alive || !st.openSig.Peek() {
				return
			}
			st.dismiss(false)
		})

		if initO.Interactive {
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
		st.publishPanel(initO.Interactive)
		ui.OnCleanup(func() {
			if st.mountedPanel != panel {
				return
			}
			st.mountedPanel = ui.Element{}
			st.panelSig.Set(ui.Element{})
			dismissByEscape = nil
			st.clearPanelInput()
		})

		panel.Children(func() {
			if st.content != nil {
				withParentCard(c, st, st.content)
			}
		})
	}

	ui.Show(mounted, func() {
		ui.DynamicOn(attachKeyMemo.Get, func(k attachKey) {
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
