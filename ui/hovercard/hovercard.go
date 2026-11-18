package hovercard

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Placement selects the preferred side and alignment of a HoverCard relative to
// its trigger element. MyGo automatically flips across or slides along the
// trigger when the preferred side would overflow the window.
type Placement uint8

const (
	// BottomStart places the card below the trigger, aligned to its inline start edge.
	BottomStart Placement = iota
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
	// Width sets the preferred card width in DIPs (default 320, clamped to viewport - 24).
	Width float32
	// MaxHeight bounds vertical card height before internal scrolling engages (default 340).
	MaxHeight float32
	// Offset sets the gap in DIPs between trigger and card (default 6).
	Offset float32
	// OpenDelay overrides DefaultOpenDelay (450ms); negative opens immediately on hover.
	OpenDelay time.Duration
	// CloseDelay overrides DefaultCloseDelay (150ms); negative closes immediately on pointer leave.
	CloseDelay time.Duration
	// WarmWindow overrides DefaultWarmWindow (320ms); negative disables warm handoff.
	WarmWindow time.Duration
	// WarmDelay overrides DefaultWarmDelay (60ms); negative switches with zero delay when warm.
	WarmDelay time.Duration
	// Label overrides the card's accessible text. Leave empty to expose all read-only card copy via DescribedBy.
	Label string
	// Disabled prevents opening and closes the card if currently shown.
	Disabled bool
	// ReduceMotion disables open/close transitions in addition to system ReduceMotion preferences.
	ReduceMotion bool
	// Appearance supplies the window appearance whose overlay RGB tone is rendered opaque for preview legibility.
	Appearance *theme.Appearance
	// OnOpenChange runs when the card transitions between closed and open states,
	// including when an open trigger unmounts.
	OnOpenChange func(open bool)
}

type cardLocal struct {
	token           uint64
	panelKey        string
	scope           *Scope
	warmWindow      time.Duration
	lastNow         time.Time
	onOpenChange    func(bool)
	open            bool
	openedByFocus   bool
	focusSuppressed bool
	hoverSuppressed bool
	warmEntered     bool
	instantSwap     bool
	handoffDY       float32
	dismissed       bool
	dismissedFocus  bool
	panelWasHovered bool
	hoverSince      time.Time
	closingSince    time.Time
	openAnchor      ui.Rect
	openWinW        float32
	openWinH        float32
}

// Close releases active or pending Scope state when the trigger element unmounts,
// and notifies OnOpenChange(false) if the card was open.
func (l *cardLocal) Close() error {
	if l == nil {
		return nil
	}
	wasOpen := l.open
	fn := l.onOpenChange
	if l.scope != nil {
		l.scope.release(l.token, l.lastNow, l.warmWindow, false)
	}
	l.open = false
	l.openedByFocus = false
	l.scope = nil
	l.onOpenChange = nil
	if wasOpen && fn != nil {
		fn(false)
	}
	return nil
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

var enterBezier = ui.CubicBezier(0.22, 1, 0.36, 1)

// HoverCard attaches a read-only rich preview overlay to anchor.
//
// Call HoverCard immediately after building a keyed trigger element. Hovering
// the trigger on hover-capable pointers or focusing it via keyboard navigation
// opens the preview while preserving anchor's primary click or link behavior.
// Touch-only environments without any hover-capable pointer skip hover
// activation so tapping the trigger performs its primary action directly.
//
// HoverCard returns the overlay panel element while open, or a zero ui.Element
// while closed. Content must remain read-only; use surface.Popover for buttons,
// inputs, or interactive forms.
func HoverCard(c *ui.Context, anchor ui.Element, o Options, content func()) ui.Element {
	st := ui.Local(anchor, "mila.hovercard", func() cardLocal {
		token := nextCardToken.Add(1)
		return cardLocal{token: token, panelKey: fmt.Sprintf("hovercard-panel:%d", token)}
	})
	if st == nil {
		return ui.Element{}
	}
	scroll := ui.Local(anchor, "mila.hovercard.scroll", func() ui.ScrollState {
		return ui.ScrollState{}
	})

	now := c.Now()
	openDelay := resolveDuration(o.OpenDelay, DefaultOpenDelay)
	closeDelay := resolveDuration(o.CloseDelay, DefaultCloseDelay)
	warmWindow := resolveDuration(o.WarmWindow, DefaultWarmWindow)
	warmDelay := resolveDuration(o.WarmDelay, DefaultWarmDelay)
	id := o.ID
	if id == "" {
		id = fmt.Sprintf("hovercard-%d", st.token)
	}

	scopeSwitched := st.scope != nil && st.scope != o.Scope
	if scopeSwitched {
		st.scope.release(st.token, now, st.warmWindow, false)
	}
	st.scope = o.Scope
	st.warmWindow = warmWindow
	st.lastNow = now
	st.onOpenChange = o.OnOpenChange

	setOpen := func(next bool, clearWarm bool) {
		if !next {
			st.hoverSince = time.Time{}
			o.Scope.release(st.token, now, warmWindow, clearWarm)
		}
		if st.open == next {
			return
		}
		st.open = next
		st.closingSince = time.Time{}
		if !next {
			st.openedByFocus = false
			st.panelWasHovered = false
		}
		if o.OnOpenChange != nil {
			o.OnOpenChange(next)
		}
	}

	if o.Disabled || content == nil || c.WindowHidden() {
		setOpen(false, true)
		return ui.Element{}
	}

	prefs := c.Preferences()
	touchOnly := prefs.Pointer == ui.PointerCoarse && (prefs.NoAnyHover || (prefs.NoHover && prefs.AnyPointer != ui.PointerFine))
	canHover := !touchOnly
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

	// Synchronize with Scope if another sibling card claimed ownership or Scope.Close was called.
	if st.open && o.Scope != nil && !o.Scope.owns(st.token) {
		if !o.Scope.IsOpen() && !scopeSwitched {
			// Scope.Close was called explicitly; stay dismissed until pointer and focus leave.
			st.dismissed = true
			st.dismissedFocus = anchorFocusVis || (st.openedByFocus && anchorFocused)
		} else if !scopeSwitched {
			if rawFocus {
				st.focusSuppressed = true
			}
			if rawHovered {
				st.hoverSuppressed = true
			}
		}
		setOpen(false, false)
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
		setOpen(false, true)
		return ui.Element{}
	}

	winW, winH := c.Size()
	bounds := anchor.Bounds()
	if bounds.W > 0 && bounds.H > 0 && !anchor.InView() {
		// Focus can remain on a clipped trigger across unrelated rebuilds.
		setOpen(false, true)
		return ui.Element{}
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
				setOpen(false, true)
				return ui.Element{}
			}
		} else {
			st.openWinW, st.openWinH = winW, winH
			st.openAnchor = bounds
		}
	}

	if !st.open {
		if st.dismissed {
			st.hoverSince = time.Time{}
			return ui.Element{}
		}
		switch {
		case effectiveFocusVis:
		case anchorHovered:
			if st.hoverSince.IsZero() {
				st.hoverSince = now
			}
			delay := openDelay
			if warmWindow > 0 && o.Scope.isWarm(st.token, now) {
				delay = warmDelay
			}
			if o.Scope.armPending(st.token) {
				// Let the current panel prepare its exit while the successor waits.
				c.Invalidate()
			}
			if wait := st.hoverSince.Add(delay).Sub(now); wait > 0 {
				c.After(wait)
				return ui.Element{}
			}
		default:
			st.hoverSince = time.Time{}
			return ui.Element{}
		}

		// A candidate may disappear before its timer fires. Only a confirmed
		// opening can take ownership and displace the current preview.
		evicted, swapped, warm, prevY := o.Scope.claim(c, st.token, id, bounds.Y, now, warmWindow)
		st.warmEntered = warm
		st.instantSwap = swapped
		st.handoffDY = handoffOffset(swapped, prevY, bounds.Y)
		st.openedByFocus = effectiveFocusVis
		st.openAnchor = bounds
		st.openWinW, st.openWinH = winW, winH
		if scroll != nil && !warm {
			scroll.Y = 0
		}
		setOpen(true, false)
		if evicted {
			c.Invalidate()
		}
	}

	// Expire close grace before building the overlay when neither anchor, focus, nor last-frame panel held it.
	if !anchorHovered && !focusHeld && !st.panelWasHovered && !st.closingSince.IsZero() {
		if wait := closeDelay - now.Sub(st.closingSince); wait <= 0 {
			setOpen(false, false)
			return ui.Element{}
		}
	}

	if o.Scope != nil {
		o.Scope.touch(st.token, id, bounds.Y, now, warmWindow)
	}

	gap := o.Offset
	if gap <= 0 {
		gap = 6
	}
	placement := o.Placement
	_, _, _, _, sidePlaced := placementSpec(placement)

	cardW := o.Width
	if cardW <= 0 {
		cardW = 320
	}
	if winW > 0 {
		availW := max(float32(1), winW-24)
		if sidePlaced && bounds.W > 0 {
			sideRoom := max(bounds.X, winW-bounds.X-bounds.W) - gap - 12
			if sideRoom < 180 {
				// Fall back to vertical placement when narrow viewports leave insufficient room beside the trigger.
				placement = BottomStart
				sidePlaced = false
			} else {
				cardW = min(cardW, sideRoom)
			}
		}
		cardW = min(cardW, availW)
	}

	maxH := o.MaxHeight
	if maxH <= 0 {
		maxH = 340
	}
	panelMaxH := maxH
	if winH > 0 {
		availH := max(float32(1), winH-24)
		if !sidePlaced && bounds.H > 0 {
			vertRoom := max(bounds.Y, winH-bounds.Y-bounds.H) - gap - 12
			if vertRoom > 0 {
				availH = min(availH, vertRoom)
			} else if winW > 0 && bounds.W > 0 {
				sideRoom := max(bounds.X, winW-bounds.X-bounds.W) - gap - 12
				if sideRoom > 0 {
					placement = EndStart
					cardW = min(cardW, sideRoom)
				}
			}
		}
		panelMaxH = min(panelMaxH, availH)
	}
	at, self, dx, dy, _ := placementSpec(placement)
	scrollMaxH := max(float32(0), panelMaxH-2)
	padX := min(float32(16), max(float32(0), (cardW-2)/4))
	padY := min(float32(16), max(float32(0), scrollMaxH/4))

	reduced := o.ReduceMotion || prefs.ReduceMotion
	var panel ui.Element
	ui.Overlay(c, func() {
		panel = ui.Column(c).Key(st.panelKey).
			Role(ui.RoleTooltip).
			KeepFocus().
			Cursor(ui.CursorDefault).
			Width(cardW).
			MaxHeight(panelMaxH).
			MinWidth(0).
			MinHeight(0).
			AttachTo(anchor, at, self).
			AttachEdgeMargin(12).
			AttachedOrigin()
		if o.Scope != nil {
			handle := &o.Scope.panels[o.Scope.panelIndex]
			if !c.Resolve(*handle).Valid() {
				panel.Bind(handle)
			}
		}
		applyPlacementGap(panel, placement, gap)
		if o.Label != "" {
			panel.Label(o.Label)
		}

		var appearances []*theme.Appearance
		if o.Appearance != nil {
			appearances = []*theme.Appearance{o.Appearance}
		}
		t := c.Theme()
		rawBg := theme.OverlayColor(theme.OverlaySurfaceColor(t), appearances)
		cardBg := ui.RGB(rawBg.R, rawBg.G, rawBg.B)
		surface.StyleFloating(c, panel, nil).NoShadow()
		panel.Background(cardBg).
			Radius(theme.RadiusPanel).
			Clip()
		if t.Dark {
			edge := t.Border.Mix(ui.RGB(255, 255, 255), 0.08)
			panel.Border(1, edge).
				InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.05)).
				Shadow(0, 12, 28, -4, ui.RGBA(0, 0, 0, 0.34))
		} else {
			panel.Border(1, t.Border.Alpha(0.82)).
				Shadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, 0.04)).
				Shadow(0, 12, 28, -4, ui.RGBA(0, 0, 0, 0.09))
		}

		exitDur := 110 * time.Millisecond
		if o.Scope != nil && o.Scope.hasPendingOther(st.token) {
			exitDur = -1
		}
		if reduced {
			panel.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
		} else if st.instantSwap {
			warmExit := 90 * time.Millisecond
			if exitDur < 0 {
				warmExit = -1
			}
			panel.Transition(ui.ElementTransition{
				Duration:     85 * time.Millisecond,
				Ease:         enterBezier,
				ExitDuration: warmExit,
				ExitEase:     ui.EaseIn,
				Enter:        &ui.Motion{Opacity: 0.80, Y: st.handoffDY},
				Exit:         &ui.Motion{Opacity: 0},
			})
		} else if st.warmEntered {
			warmExit := 90 * time.Millisecond
			if exitDur < 0 {
				warmExit = -1
			}
			panel.Transition(ui.ElementTransition{
				Duration:     110 * time.Millisecond,
				Ease:         enterBezier,
				ExitDuration: warmExit,
				ExitEase:     ui.EaseIn,
				Enter:        &ui.Motion{Opacity: 0, Scale: 0.985},
				Exit:         &ui.Motion{Opacity: 0},
			})
		} else {
			panel.Transition(ui.ElementTransition{
				Duration:     170 * time.Millisecond,
				Ease:         enterBezier,
				ExitDuration: exitDur,
				ExitEase:     ui.EaseIn,
				Enter:        &ui.Motion{Opacity: 0, Scale: 0.97, X: dx, Y: dy, Flip: true},
				Exit:         &ui.Motion{Opacity: 0, Scale: 0.985, X: dx * 0.5, Y: dy * 0.5, Flip: true},
			})
		}

		panel.Children(func() {
			sc := ui.Scroll(c).MaxHeight(scrollMaxH).MinHeight(0).MinWidth(0).Padding(padY, padX).Gap(12).Scrollbars(true)
			if scroll != nil {
				sc.TrackScroll(scroll)
			}
			sc.Children(content)
		})

		if panel.OverlayShortcut(0, ui.KeyEscape) {
			st.dismissed = true
			st.dismissedFocus = anchorFocusVis || (st.openedByFocus && anchorFocused)
			setOpen(false, true)
			c.Invalidate()
			return
		}
		if panel.PressedOutside() {
			setOpen(false, true)
			c.Invalidate()
			return
		}

		panelHovered := canHover && panel.Hovered()
		st.panelWasHovered = panelHovered
		if anchorHovered || panelHovered || focusHeld {
			st.closingSince = time.Time{}
		} else {
			if closeDelay <= 0 {
				setOpen(false, false)
				c.Invalidate()
				return
			}
			if st.closingSince.IsZero() {
				st.closingSince = now
			}
			if wait := closeDelay - now.Sub(st.closingSince); wait > 0 {
				c.After(wait)
			} else {
				setOpen(false, false)
				c.Invalidate()
				return
			}
		}
	})

	if st.open && panel != (ui.Element{}) {
		anchor.DescribedBy(panel)
	}
	return panel
}
