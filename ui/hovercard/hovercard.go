package hovercard

import (
	"fmt"
	"math"
	"time"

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

// Options configures a HoverCard trigger and its anchored read-only preview panel.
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
	// OnOpenChange runs when the card transitions between closed and open states,
	// including when an open trigger unmounts.
	OnOpenChange func(open bool)
}

type previewParentKey struct{}
type previewLayerKey uint64

type cardLocal struct {
	scroll           ui.ScrollState
	token            uint64
	defaultID        string
	scope            *Scope
	scopeCloseEpoch  uint64
	warmWindow       time.Duration
	onOpenChange     func(bool)
	services         ui.Services
	open             bool
	openedByFocus    bool
	focusSuppressed  bool
	hoverSuppressed  bool
	warmEntered      bool
	instantSwap      bool
	handoffDY        float32
	dismissed        bool
	dismissedFocus   bool
	panelWasHovered  bool
	panelFocusWithin bool
	hoverDwell       overlay.HoverDwell
	leaveGrace       overlay.LeaveGrace
	exitUntil        time.Time
	openAnchor       ui.Rect
	openWinW         float32
	openWinH         float32
}

// Close releases active or pending Scope state when the trigger element unmounts,
// and notifies OnOpenChange(false) if the card was open.
func (l *cardLocal) Close() error {
	if l == nil {
		return nil
	}
	wasOpen, scoped := l.open, l.scope != nil
	fn := l.onOpenChange
	if l.scope != nil {
		l.scope.release(l.token, l.scope.lastNow, l.warmWindow, false)
	}
	l.resetPreview()
	l.exitUntil = time.Time{}
	l.scope = nil
	l.onOpenChange = nil
	if wasOpen && fn != nil {
		fn(false)
	}
	if wasOpen && (scoped || fn != nil) {
		l.services.Invalidate()
	}
	return nil
}

func (l *cardLocal) resetPreview() {
	l.open = false
	l.openedByFocus = false
	l.panelWasHovered = false
	l.panelFocusWithin = false
	l.hoverDwell.Reset()
	l.leaveGrace.Reset()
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

func placementSpec(p Placement) (at, self ui.Anchor, dx, dy float32, side bool) {
	switch p {
	case Bottom:
		return ui.AnchorBottom, ui.AnchorTop, 0, -3, false
	case BottomEnd:
		return ui.AnchorBottomEnd, ui.AnchorTopEnd, 0, -3, false
	case TopStart:
		return ui.AnchorTopStart, ui.AnchorBottomStart, 0, 3, false
	case Top:
		return ui.AnchorTop, ui.AnchorBottom, 0, 3, false
	case TopEnd:
		return ui.AnchorTopEnd, ui.AnchorBottomEnd, 0, 3, false
	case EndStart:
		return ui.AnchorTopEnd, ui.AnchorTopStart, -3, 0, true
	case End:
		return ui.AnchorEnd, ui.AnchorStart, -3, 0, true
	case StartStart:
		return ui.AnchorTopStart, ui.AnchorTopEnd, 3, 0, true
	case Start:
		return ui.AnchorStart, ui.AnchorEnd, 3, 0, true
	default:
		return ui.AnchorBottomStart, ui.AnchorTopStart, 0, -3, false
	}
}

func applyPlacementGap(panel ui.Element, p Placement, gap float32) {
	switch p {
	case TopStart, Top, TopEnd:
		panel.Margin(0, 0, gap, 0)
	case EndStart, End:
		panel.MarginStart(gap)
	case StartStart, Start:
		panel.MarginEnd(gap)
	default:
		panel.Margin(gap, 0, 0, 0)
	}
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

const exitFadeDuration = overlay.ExitDuration

// The native exit copy lives under this layer only while its trigger is mounted.
func previewLayer(c *ui.Context, st *cardLocal, build func()) {
	layer := overlay.Owner(c, previewLayerKey(st.token))
	// An animating trigger can keep its locals until its exit copy disappears.
	// This separate layer releases the same owner as soon as it unmounts.
	ui.Local(layer, "owner", func() *cardLocal { return st })
	if build == nil && st.scope != nil && !st.open && !st.exitUntil.IsZero() {
		layer.Bind(&st.scope.exitLayer)
	}
	layer.Children(build)
}

// HoverCard attaches an anchored preview overlay to anchor.
//
// Call HoverCard immediately after building a keyed trigger element. Hovering
// the trigger on hover-capable pointers or focusing it via keyboard navigation
// opens the preview while preserving anchor's primary click or link behavior.
// Touch-only environments without any hover-capable pointer skip hover
// activation so tapping the trigger performs its primary action directly.
//
// HoverCard returns the overlay panel element while open, or a zero ui.Element
// while closed. By default content is read-only (RoleTooltip with KeepFocus).
// Set Options.Interactive to true for slow hover intelligence cards that host
// a small clickable action such as opening a detail panel; use surface.Popover
// for forms, inputs, or click-toggled dialogs.
func HoverCard(c *ui.Context, anchor ui.Element, o Options, content func()) ui.Element {
	st := ui.Local(anchor, "mila.hovercard", func() cardLocal {
		token := nextCardToken.Add(1)
		return cardLocal{token: token, services: c.Services()}
	})
	if st == nil {
		return ui.Element{}
	}
	now := c.Now()
	openDelay := resolveDuration(o.OpenDelay, overlay.HoverDelay(c, DefaultOpenDelay, overlay.HoverOpenFloor))
	closeDelay := resolveDuration(o.CloseDelay, DefaultCloseDelay)
	warmWindow := resolveDuration(o.WarmWindow, DefaultWarmWindow)
	warmDelay := resolveDuration(o.WarmDelay, DefaultWarmDelay)
	scopeSwitched := st.scope != o.Scope
	if scopeSwitched {
		if st.scope != nil {
			st.scope.release(st.token, now, st.warmWindow, false)
		}
		st.hoverDwell.Reset()
	}
	scopeDismissed := false
	if o.Scope != nil {
		// The latest mounted sibling supplies the frame time even when the
		// active card is dropped after a long idle period.
		o.Scope.lastNow = now
		scopeDismissed = st.scope == o.Scope && st.scopeCloseEpoch != o.Scope.closeEpoch &&
			(st.open || st.hoverDwell.Active())
		st.scopeCloseEpoch = o.Scope.closeEpoch
	}
	st.scope = o.Scope
	st.warmWindow = warmWindow
	st.onOpenChange = o.OnOpenChange

	prefs := c.Preferences()
	reduced := motion.Reduced(c, o.ReduceMotion)
	frame := cardTransition{scope: o.Scope, notify: o.OnOpenChange, now: now, warmWindow: warmWindow, reduced: reduced}

	hidden := c.WindowHidden()
	if hidden {
		o.Scope.clearWarmth()
	}
	if hidden || o.Disabled || content == nil || anchor.IsDisabled() {
		st.setOpen(c, frame, false, true)
		st.exitUntil = time.Time{}
		o.Scope.clearExiting(st.token)
		return ui.Element{}
	}

	var panel ui.Element
	defer func() {
		if !st.open && !st.exitUntil.IsZero() {
			if o.Scope != nil && o.Scope.IsOpen() && !o.Scope.owns(st.token) {
				st.exitUntil = time.Time{}
			} else if !now.Before(st.exitUntil) {
				st.exitUntil = time.Time{}
				o.Scope.clearExiting(st.token)
			}
		}
		pending := st.scope != nil && st.hoverDwell.Active()
		if !panel.Valid() && (pending || (!reduced && now.Before(st.exitUntil))) {
			previewLayer(c, st, nil)
		}
	}()
	life, shouldRender := stepHoverCardLifecycle(
		c, st, anchor, o, prefs, frame, now,
		openDelay, closeDelay, warmWindow, warmDelay,
		scopeSwitched, scopeDismissed,
	)
	if !shouldRender {
		return ui.Element{}
	}

	layout := resolveHoverCardPlacement(o, life.bounds, life.winW, life.winH)

	previewLayer(c, st, func() {
		// A directly attached Scroll lets MyGo measure, constrain and place
		// the preview against the same current-frame anchor geometry.
		panel = ui.Scroll(c).
			Cursor(ui.CursorDefault).
			Width(layout.cardW).
			MaxHeight(layout.maxH).
			MinWidth(0).
			MinHeight(0).
			AttachTo(anchor, layout.at, layout.self).
			AttachEdgeMargin(layout.edge).
			AttachedOrigin().
			Padding(layout.padY, layout.padX).Gap(12).Scrollbars(true)
		if o.Interactive {
			panel.Role(ui.RoleDialog)
		} else {
			panel.Role(ui.RoleTooltip).KeepFocus()
		}
		panel.TrackScroll(&st.scroll)
		if o.Scope != nil {
			handle := &o.Scope.panels[o.Scope.panelIndex]
			if !c.Resolve(*handle).Valid() {
				panel.Bind(handle)
			}
		}
		if !layout.overlap {
			applyPlacementGap(panel, layout.placement, layout.gap)
		}
		if o.Label != "" {
			panel.Label(o.Label)
		}

		tok := theme.TokensOf(c)
		// Keep the reading surface opaque over the page behind it.
		tok.Surface.Overlay = theme.WithAlpha8(tok.Surface.Overlay, 255)
		tok.ApplyFloating(panel).Clip()
		panel.Transition(buildHoverCardTransition(c, st, o, tok, layout.dx, layout.dy, reduced))

		// Attached previews occupy separate native overlay layers. During content
		// construction, let a hovered child report its pointer to its owner.
		parent := ui.Local(c.Root(), previewParentKey{}, func() *cardLocal { return nil })
		enclosing := *parent
		st.panelWasHovered = false
		panel.Children(func() {
			*parent = st
			defer func() { *parent = enclosing }()
			content()
		})

		if o.Scope != nil && st.scopeCloseEpoch != o.Scope.closeEpoch {
			st.scopeCloseEpoch = o.Scope.closeEpoch
			st.dismiss(c, frame, life.anchorFocusVis, life.anchorFocused)
			c.Invalidate()
			return
		}
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			hadFocus := o.Interactive && panel.FocusWithin()
			st.dismiss(c, frame, life.anchorFocusVis, life.anchorFocused)
			if hadFocus && anchor.Valid() && !anchor.IsDisabled() {
				anchor.Focus()
			}
			c.Invalidate()
			return
		}
		if panel.PressedOutside() {
			st.dismiss(c, frame, life.anchorFocusVis, life.anchorFocused)
			c.Invalidate()
			return
		}

		panelHovered := life.canHover && (panel.Hovered() || st.panelWasHovered)
		st.panelWasHovered = panelHovered
		panelFocusWithin := o.Interactive && panel.FocusWithin()
		st.panelFocusWithin = panelFocusWithin
		if enclosing != nil && panelHovered {
			enclosing.panelWasHovered = true
		}
		if life.anchorHovered || panelHovered || life.focusHeld || panelFocusWithin {
			st.leaveGrace.Reset()
		} else if !st.leaveGrace.Hold(c, now, closeDelay) {
			st.setOpen(c, frame, false, false)
			c.Invalidate()
			return
		}
	})

	if !st.open {
		return ui.Element{}
	}
	if panel.Valid() && !o.Interactive {
		anchor.DescribedBy(panel)
	}
	return panel
}

type hoverCardLifecycle struct {
	canHover       bool
	anchorHovered  bool
	anchorFocusVis bool
	anchorFocused  bool
	focusHeld      bool
	bounds         ui.Rect
	winW, winH     float32
}

func stepHoverCardLifecycle(
	c *ui.Context,
	st *cardLocal,
	anchor ui.Element,
	o Options,
	prefs ui.Preferences,
	frame cardTransition,
	now time.Time,
	openDelay, closeDelay, warmWindow, warmDelay time.Duration,
	scopeSwitched, scopeDismissed bool,
) (hoverCardLifecycle, bool) {
	canHover := prefs.AnyHover() && !(prefs.Pointer == ui.PointerCoarse && prefs.NoHover && prefs.AnyPointer != ui.PointerFine)
	rawHovered := canHover && anchor.Hovered()
	if !rawHovered {
		st.hoverSuppressed = false
	}
	anchorFocusVis := anchor.FocusVisible()
	anchorFocused := anchor.Focused()
	rawFocus := anchorFocusVis || anchorFocused
	if !rawFocus {
		st.focusSuppressed = false
		st.dismissedFocus = false
	}
	anchorActivated := anchor.Clicked() || anchor.Pressed()

	// An explicit close cancels both open and pending previews. An eviction
	// suppresses only the input sources already held by the outgoing card.
	if scopeDismissed {
		st.dismiss(c, frame, anchorFocusVis, anchorFocused)
	} else if st.open && o.Scope != nil && !o.Scope.owns(st.token) {
		if !scopeSwitched {
			if rawFocus {
				st.focusSuppressed = true
			}
			if rawHovered {
				st.hoverSuppressed = true
			}
		}
		st.setOpen(c, frame, false, false)
		if !scopeSwitched && o.Scope.IsOpen() {
			st.exitUntil = time.Time{}
			o.Scope.clearExiting(st.token)
		}
	} else if !st.open && !st.exitUntil.IsZero() && o.Scope != nil && o.Scope.IsOpen() && !o.Scope.owns(st.token) {
		st.exitUntil = time.Time{}
	}

	anchorHovered := rawHovered && !st.hoverSuppressed
	effectiveFocusVis := anchorFocusVis && !st.focusSuppressed
	focusHeld := effectiveFocusVis || (st.openedByFocus && anchorFocused && !st.focusSuppressed)
	dismissHeldByFocus := anchorFocusVis || (st.dismissedFocus && anchorFocused)

	if !rawHovered && !dismissHeldByFocus && !anchorActivated {
		st.dismissed = false
	}
	if !anchorHovered && o.Scope != nil {
		o.Scope.clearPending(st.token)
	}

	if anchorActivated {
		st.dismissed = true
		st.dismissedFocus = anchorFocusVis
		st.setOpen(c, frame, false, true)
		st.exitUntil = time.Time{}
		o.Scope.clearExiting(st.token)
		return hoverCardLifecycle{}, false
	}

	winW, winH := c.Size()
	bounds := anchor.Bounds()
	if bounds.W > 0 && bounds.H > 0 && !anchor.InView() {
		// Focus can remain on a clipped trigger across unrelated rebuilds.
		st.setOpen(c, frame, false, true)
		st.exitUntil = time.Time{}
		o.Scope.clearExiting(st.token)
		return hoverCardLifecycle{}, false
	}

	// Dismiss if an outer scroll container moved a still-visible trigger.
	if st.open && bounds.W > 0 && bounds.H > 0 {
		resized := winW != st.openWinW || winH != st.openWinH
		if resized {
			st.openWinW, st.openWinH = winW, winH
			st.openAnchor = bounds
		} else if st.openAnchor.W > 0 && st.openAnchor.H > 0 {
			moved := math.Abs(float64(bounds.X-st.openAnchor.X)) > 12 || math.Abs(float64(bounds.Y-st.openAnchor.Y)) > 12
			if moved {
				st.dismissed = true
				st.dismissedFocus = focusHeld
				st.setOpen(c, frame, false, true)
				return hoverCardLifecycle{}, false
			}
		} else {
			st.openWinW, st.openWinH = winW, winH
			st.openAnchor = bounds
		}
	}

	if !st.open {
		if st.dismissed {
			st.hoverDwell.Reset()
			return hoverCardLifecycle{}, false
		}
		switch {
		case effectiveFocusVis:
		case anchorHovered:
			delay := openDelay
			if warmWindow > 0 && o.Scope.isWarm(st.token, now) {
				delay = warmDelay
			}
			if !st.hoverDwell.ReadyOn(c, anchor, delay) {
				if o.Scope.armPending(st.token, st.services) {
					// Let the current panel prepare its exit while the successor waits.
					c.Invalidate()
				}
				return hoverCardLifecycle{}, false
			}
		default:
			st.hoverDwell.Reset()
			return hoverCardLifecycle{}, false
		}

		// A candidate may disappear before its timer fires. Only a confirmed
		// opening can take ownership and displace the current preview.
		evicted, swapped, warm, prevY := o.Scope.claim(c, st.token, st.scopeID(o), bounds.Y, now, warmWindow)
		st.warmEntered = warm
		st.instantSwap = swapped
		st.handoffDY = handoffOffset(swapped, prevY, bounds.Y)
		st.openedByFocus = effectiveFocusVis
		st.openAnchor = bounds
		st.openWinW, st.openWinH = winW, winH
		if !warm {
			st.scroll.Y = 0
		}
		st.setOpen(c, frame, true, false)
		if o.Scope != nil && !o.Scope.owns(st.token) {
			// OnOpenChange can close the scope before any content is built.
			st.dismiss(c, frame, anchorFocusVis, anchorFocused)
			st.exitUntil = time.Time{}
			return hoverCardLifecycle{}, false
		}
		if evicted {
			c.Invalidate()
		}
	}

	// Expire close grace before building the overlay when neither anchor, focus, nor last-frame panel held it.
	if !anchorHovered && !focusHeld && !st.panelWasHovered && !st.panelFocusWithin && st.leaveGrace.Expired(now, closeDelay) {
		st.setOpen(c, frame, false, false)
		return hoverCardLifecycle{}, false
	}

	if o.Scope != nil {
		o.Scope.touch(st.token, st.scopeID(o), bounds.Y, now, warmWindow)
	}
	return hoverCardLifecycle{
		canHover:       canHover,
		anchorHovered:  anchorHovered,
		anchorFocusVis: anchorFocusVis,
		anchorFocused:  anchorFocused,
		focusHeld:      focusHeld,
		bounds:         bounds,
		winW:           winW,
		winH:           winH,
	}, true
}

type hoverCardPlacementLayout struct {
	placement   Placement
	at, self    ui.Anchor
	dx, dy      float32
	gap, edge   float32
	cardW, maxH float32
	padX, padY  float32
	overlap     bool
}

func resolveHoverCardPlacement(o Options, bounds ui.Rect, winW, winH float32) hoverCardPlacementLayout {
	gap := o.Offset
	if !(gap > 0 && gap <= math.MaxFloat32) {
		gap = 6
	}
	placement := o.Placement
	if placement == PlacementAuto {
		placement = BottomStart
	}
	_, _, _, _, sidePlaced := placementSpec(placement)
	cardW := o.Width
	if !(cardW > 0 && cardW <= math.MaxFloat32) {
		cardW = 320
	}
	edge := min(12, max(0, (min(winW, winH)-4)/2))
	sideMinimum := min(180, cardW)
	cardW = min(cardW, max(1, winW-2*edge))
	maxH := o.MaxHeight
	if !(maxH > 0 && maxH <= math.MaxFloat32) {
		maxH = 340
	}
	// Choose the axis and width. Native attachment resolves the actual side
	// and alignment, including the trigger's reading direction.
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
	at, self, dx, dy, _ := placementSpec(placement)
	if overlap {
		// With no space beside the trigger on either axis, let native
		// attachment slide into the viewport along both axes.
		at, self, dx, dy = ui.AnchorTopStart, ui.AnchorTopStart, 0, 0
	}
	padX := min(float32(16), max(float32(0), (cardW-2)/4))
	padY := min(float32(16), max(float32(0), (min(maxH, winH-2*edge)-2)/4))
	return hoverCardPlacementLayout{
		placement: placement,
		at:        at,
		self:      self,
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

func buildHoverCardTransition(c *ui.Context, st *cardLocal, o Options, tok theme.Tokens, dx, dy float32, reduced bool) ui.ElementTransition {
	exitDur := exitFadeDuration
	if o.Scope != nil && o.Scope.hasPendingOther(st.token) {
		exitDur = -1
	}
	var transition ui.ElementTransition
	if reduced {
		transition = ui.ElementTransition{Duration: -1, ExitDuration: -1}
	} else if st.instantSwap {
		transition = ui.ElementTransition{
			Duration:     overlay.HoverSwapDuration,
			Ease:         overlay.EnterEase,
			ExitDuration: exitDur,
			ExitEase:     ui.EaseIn,
			Enter:        &ui.Motion{Opacity: 0.80, Y: st.handoffDY},
			Exit:         &ui.Motion{Opacity: 0},
		}
	} else if st.warmEntered {
		transition = ui.ElementTransition{
			Duration:     overlay.HoverWarmEnterDuration,
			Ease:         overlay.EnterEase,
			ExitDuration: exitDur,
			ExitEase:     ui.EaseIn,
			Enter:        &ui.Motion{Opacity: 0, Scale: 0.985},
			Exit:         &ui.Motion{Opacity: 0},
		}
	} else {
		transition = ui.ElementTransition{
			Duration:     theme.DurationNormal,
			Ease:         overlay.EnterEase,
			ExitDuration: exitDur,
			ExitEase:     ui.EaseIn,
			Enter:        &ui.Motion{Opacity: 0, Scale: 0.97, X: dx, Y: dy, Flip: true},
			Exit:         &ui.Motion{Opacity: 0, Scale: 0.985, X: dx * 0.5, Y: dy * 0.5, Flip: true},
		}
	}
	if theme.AppearanceOf(c) == nil || tok.Mode == theme.AppearanceBlack {
		// Fallback and pure-black surfaces must match the text on the first frame.
		transition.Position, transition.Size = true, true
	}
	return transition
}

func (st *cardLocal) scopeID(o Options) string {
	if o.ID != "" || o.Scope == nil {
		return o.ID
	}
	if st.defaultID == "" {
		st.defaultID = fmt.Sprintf("hovercard-%d", st.token)
	}
	return st.defaultID
}

type cardTransition struct {
	scope      *Scope
	notify     func(bool)
	now        time.Time
	warmWindow time.Duration
	reduced    bool
}

func (st *cardLocal) dismiss(c *ui.Context, frame cardTransition, focusVisible, focused bool) {
	st.dismissed = true
	st.dismissedFocus = focusVisible || st.openedByFocus && focused
	st.setOpen(c, frame, false, true)
}

func (st *cardLocal) setOpen(c *ui.Context, frame cardTransition, next, clearWarm bool) {
	st.hoverDwell.Reset()
	if !next {
		frame.scope.release(st.token, frame.now, frame.warmWindow, clearWarm)
	}
	if st.open == next {
		return
	}
	if next {
		st.open = true
		st.exitUntil = time.Time{}
		frame.scope.clearExiting(st.token)
	} else {
		st.resetPreview()
		if frame.reduced {
			st.exitUntil = time.Time{}
			frame.scope.clearExiting(st.token)
		} else {
			st.exitUntil = frame.now.Add(exitFadeDuration)
			frame.scope.markExiting(st.token)
		}
	}
	if frame.notify != nil {
		frame.notify(next)
	}
	if frame.scope != nil || frame.notify != nil {
		// The host may already have rendered ActiveID or other dependent state.
		c.After(0)
	}
}
