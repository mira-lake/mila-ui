package quotapool

import (
	"math"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	hoverOpenDelay      = overlay.HoverOpenDelay
	hoverRefreshDelay   = 140 * time.Millisecond
	hoverCloseDelay     = overlay.HoverPanelCloseDelay
	popoverExitDuration = overlay.ExitDuration
)

var nextRailToken atomic.Uint64

type railMountKey struct{}
type railAnchorLayoutKey struct{}

type railMountOwner struct {
	state    *RailState
	fallback *fallbackRailState
}

func retireRailOwner(owner railMountOwner) {
	if owner.fallback != nil {
		_ = owner.fallback.Close()
		return
	}
	if owner.state != nil {
		owner.state.Close()
	}
}

type fallbackRailState struct {
	state RailState
	pool  *handlepool.Pool
}

// Close resets fallback popover state and returns its borrowed scroll handle.
func (f *fallbackRailState) Close() error {
	f.state.Close()
	if f.pool != nil {
		f.pool.Put(f.state.Scroll.Handle)
		f.state.Scroll.Handle = ui.Handle{}
	}
	return nil
}

type railRefresh struct {
	key              railSource
	at               time.Time
	waitingForLayout bool
}

type railLocal struct {
	owner                  motionOwner
	lastHovered            railSource
	token                  uint64
	lastViewportH          float32
	measuredOnce           bool
	didInitialBottomScroll bool
	wasAtBottom            bool
	lastMaxY               float32
	lastPoolCount          int
	exitUntil              time.Time
}

// RailState retains scroll position and detail-card presentation state for one
// mounted [Rail] instance. Keep one RailState per window/rail and call [Close]
// when the owning surface is disposed.
type RailState struct {
	Scroll ui.ScrollState
	// OpenID is the current public pool ID. An open card follows its
	// anonymous position or explicit ID occurrence when its alias changes.
	OpenID string
	// Pinned identifies a click-selected or programmatically opened card
	// with a close button. A click-selected card can still close on pointer exit.
	Pinned bool

	openKey        railSource
	boundID        string
	browsing       bool
	hoverCandidate railSource
	hoverDwell     overlay.HoverDwell
	leaveGrace     overlay.LeaveGrace
	pendingRefresh railRefresh
	suppressHover  railSource
	restoreFocus   railSource
}

// Close resets open popover state and transient hover timers. Call it when the
// owning view or window is disposed.
func (s *RailState) Close() {
	if s == nil {
		return
	}
	s.Dismiss()
	s.suppressHover = railSource{}
	s.restoreFocus = railSource{}
}

// Open opens and pins the card addressed by id in the next build, even if
// the same public ID previously addressed a different pool.
func (s *RailState) Open(id string) {
	if s == nil {
		return
	}
	s.Close()
	s.OpenID = id
	s.Pinned = id != ""
}

// Dismiss closes any open detail card, pinned or hovered.
func (s *RailState) Dismiss() {
	if s == nil {
		return
	}
	s.OpenID = ""
	s.boundID = ""
	s.openKey = railSource{}
	s.Pinned = false
	s.browsing = false
	s.hoverCandidate = railSource{}
	s.hoverDwell.Reset()
	s.leaveGrace.Reset()
	s.pendingRefresh = railRefresh{}
}

// Rail renders a vertical subscription quota pool rail (52 DIP wide by default).
// Give it a bounded height. In a vertical ui.Column with siblings, use
// Rail(...).Grow(1).MinHeight(0) to take the remaining height, or place it in
// a fixed-height container. Overflowing pools scroll within that height.
// Click a pool to open its anchored detail card, then hover over another pool
// to switch immediately. [RailOptions.OpenOnHover] also allows opening the
// first card by hovering. A nil state uses element-local fallback state scoped
// to the mounted rail lifetime.
func Rail(c *ui.Context, state *RailState, pools []Pool, o RailOptions) ui.Element {
	tok := theme.TokensOf(c)
	width := o.Width
	if width <= 0 || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		width = DefaultRailWidth
	}
	poolSize := clampSize(o.PoolSize)
	gap := o.Gap
	if gap <= 0 || math.IsNaN(float64(gap)) || math.IsInf(float64(gap), 0) {
		gap = 10
	}
	cardWidth := o.CardWidth
	if cardWidth <= 0 || math.IsNaN(float64(cardWidth)) || math.IsInf(float64(cardWidth), 0) {
		cardWidth = defaultCardWidth
	}
	cardMaxH := o.CardMaxHeight
	if cardMaxH <= 0 || math.IsNaN(float64(cardMaxH)) || math.IsInf(float64(cardMaxH), 0) {
		cardMaxH = 0
	}

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "quotaPoolRailLabel", nil)
	}

	root := ui.Box(c).Width(width).FillHeight().MinHeight(0).Shrink(0).
		Role(ui.RoleGroup).Label(label)

	var owner railMountOwner
	if state == nil {
		pool := handlepool.For(c)
		fallback := ui.Local(root, "quotapool-rail-fallback", func() fallbackRailState {
			return fallbackRailState{pool: pool}
		})
		fallback.pool = pool
		if fallback.state.Scroll.Handle == (ui.Handle{}) {
			fallback.state.Scroll.Handle = pool.Take()
		}
		state = &fallback.state
		owner = railMountOwner{fallback: fallback}
	} else {
		owner = railMountOwner{state: state}
	}

	local := ui.Local(root, "quotapool-rail-local", func() railLocal {
		return railLocal{token: nextRailToken.Add(1), wasAtBottom: true}
	})

	resolved := resolveRailPools(pools)
	railDisabled := c.WindowHidden() || o.Disabled || root.IsDisabled() || local.owner.disabled
	requestedOpen := state.OpenID != "" && state.OpenID != state.boundID
	if state.reconcileOpen(resolved, o, railDisabled) {
		local.exitUntil = time.Time{}
	} else if requestedOpen {
		// A stationary pointer must leave its trigger before it can switch
		// away from the host's new selection.
		state.suppressHover = local.lastHovered
	}
	local.lastHovered = railSource{}

	commitOpen := func(entry *resolvedRailPool, pinned, browsing bool) bool {
		prevKey, prevID, prevPinned := state.openKey, state.OpenID, state.Pinned
		if entry == nil {
			state.Dismiss()
		} else {
			state.Close()
			state.bindOpen(entry)
			state.Pinned = pinned
			state.browsing = browsing
		}
		if o.OnOpenChange != nil && (state.OpenID != prevID || state.Pinned != prevPinned) {
			o.OnOpenChange(state.OpenID, state.Pinned)
		}
		return entry != nil && entry.key != prevKey && state.owns(entry.key)
	}
	requestRefresh := func(entry *resolvedRailPool) {
		if entry != nil && state.owns(entry.key) && o.OnRefresh != nil {
			state.pendingRefresh = railRefresh{}
			o.OnRefresh(entry.pool)
		}
	}

	now := c.Now()
	prefs := c.Preferences()
	reduced := motion.Reduced(c, o.ReduceMotion)
	live := !railDisabled && motionInView(c, root)
	still := reduced || !live
	if still {
		local.exitUntil = time.Time{}
	}
	canHover := prefs.AnyHover() && live
	dismissPopover := func() {
		if !still {
			local.exitUntil = c.Now().Add(popoverExitDuration)
		}
		commitOpen(nil, false, false)
		c.Invalidate()
	}
	viewportH := root.Bounds().H
	if o.AlignBottom {
		alignRailBottom(c, state, local, viewportH, len(pools))
	}

	hasAbove := state.Scroll.Y > 2
	hasBelow := state.Scroll.MaxY > 2 && state.Scroll.Y < state.Scroll.MaxY-2

	var (
		openAnchor         ui.Element
		openRow            *resolvedRailPool
		hoveredRow         *resolvedRailPool
		hoveredAnchor      ui.Element
		clickedAnyPool     bool
		dismissedThisFrame bool
		anyFocusVisible    bool
		pointerOnRail      bool
		poolPressed        bool
		focusCard          bool
	)

	nudgeStep := poolSize + gap

	root.Children(func() {
		c.Key("quotapool-rail-scroll")
		sc := ui.Scroll(c).Fill().Scrollbars(false)
		if !live && state.Scroll.Scrolling() {
			// TrackScroll advances a glide and requests frames. Keep its destination
			// in the caller's ScrollState until the rail has a visible layout.
			sc.Bind(&state.Scroll.Handle)
		} else {
			sc.TrackScroll(&state.Scroll)
		}
		local.owner.watch = paintutil.WatchDisabledHandle(c, &state.Scroll.Handle)
		sc.Draw(func(_ *ui.Painter, _ ui.Rect) { local.owner.disabledAtPaint(c) })
		mount.Bind(c, sc, railMountKey{}, owner, retireRailOwner)
		if grad, ok := railFadeMask(tok, hasAbove, hasBelow); ok {
			sc.MaskLinearGradient(grad)
		}

		sc.Children(func() {
			col := ui.Column(c).FillWidth().Padding(10, 0).Gap(gap).AlignItems(ui.Center)
			if o.AlignBottom && viewportH > 0 {
				col.MinHeight(viewportH).Justify(ui.End)
			}
			col.Children(func() {
				for i := range resolved {
					entry := &resolved[i]
					pool := entry.pool
					if railDisabled {
						pool.Disabled = true
					}
					c.Key(entry.key.native.String())
					isOpen := state.owns(entry.key)
					btn := Indicator(c, pool, IndicatorOptions{
						Variant:      o.Variant,
						Size:         poolSize,
						HidePercent:  o.HidePercent,
						Selected:     isOpen,
						Interactive:  true,
						ReduceMotion: o.ReduceMotion,
					})
					itemDisabled := railDisabled || pool.Disabled || btn.IsDisabled()
					btn.HasPopup(ui.PopupDialog).Expanded(isOpen && !itemDisabled)
					btnHovered := !itemDisabled && btn.Hovered()
					btnFocusVis := !itemDisabled && btn.FocusVisible()
					if btnFocusVis {
						anyFocusVisible = true
					}
					targetX := float32(0)
					if !itemDisabled && !reduced {
						if btnHovered || btnFocusVis {
							targetX = 2.5
						} else if isOpen {
							targetX = 1.5
						}
					}
					var tx float32
					if still || itemDisabled || !btn.InView() {
						tx = btn.Jump("qp-rail-x", targetX)
					} else {
						tx = btn.AnimateTo("qp-rail-x", targetX, hoverScaleSpring)
					}
					if math.Abs(float64(tx)) > 0.04 {
						btn.Translate(tx, 0)
					}
					if entry.key == state.restoreFocus && !itemDisabled && !railAnchorUnavailable(c, root, btn) {
						btn.Focus()
					}
					if !itemDisabled {
						if btnHovered {
							local.lastHovered = entry.key
							hoveredRow = entry
							hoveredAnchor = btn
							poolPressed = btn.Pressed()
						}
						if btn.Clicked() {
							clickedAnyPool = true
							if state.owns(entry.key) && state.Pinned {
								state.suppressHover = entry.key
								dismissPopover()
							} else {
								focusCard = btnFocusVis
								refreshPending := state.pendingRefresh.key == entry.key
								// Only pointer clicks enter hover-browsing auto-close;
								// semantic press and keyboard activation stay open cleanly.
								if commitOpen(entry, true, btnHovered) || refreshPending {
									requestRefresh(entry)
								}
								c.Invalidate()
							}
						}
					}
					if state.owns(entry.key) {
						openAnchor = btn
						openRow = entry
					}
				}
			})
		})

		pointerOnRail = !railDisabled && root.Hovered()
		railHovered := live && (pointerOnRail || anyFocusVisible)
		// Hover micro-nudge chevrons when pools overflow vertically.
		if railHovered && hasAbove {
			c.Key("quotapool-rail-nudge-up")
			renderRailNudge(c, tok, true, width, i18n.Text(c, "quotaPoolScrollUp", nil), func() {
				target := max(float32(0), state.Scroll.Y-nudgeStep)
				scrollRailTo(&state.Scroll, target, reduced)
				c.Invalidate()
			})
		}
		if railHovered && hasBelow {
			c.Key("quotapool-rail-nudge-down")
			renderRailNudge(c, tok, false, width, i18n.Text(c, "quotaPoolScrollDown", nil), func() {
				target := min(state.Scroll.MaxY, state.Scroll.Y+nudgeStep)
				scrollRailTo(&state.Scroll, target, reduced)
				c.Invalidate()
			})
		}
	})

	// Focus restoration applies to the first build after dismissal.
	state.restoreFocus = railSource{}

	// Validate open anchor visibility and availability after item layout/build.
	if openRow != nil && !state.owns(openRow.key) {
		openRow = nil
	}
	if openRow != nil && railAnchorUnavailable(c, root, openAnchor) {
		commitOpen(nil, false, false)
		local.exitUntil = time.Time{}
		openRow = nil
		dismissedThisFrame = true
	}

	pointerOnCard, cardFocused, dismissedByCard := renderRailPopover(c, root, openAnchor, state, local, o, railPopoverInput{
		row: openRow, hoveredRow: hoveredRow,
		width: cardWidth, maxHeight: cardMaxH, now: now, still: still,
		focus: focusCard, clickedPool: clickedAnyPool,
	}, dismissPopover, requestRefresh)
	dismissedThisFrame = dismissedThisFrame || dismissedByCard

	// Clear hover suppression once the pointer leaves the explicitly dismissed icon.
	if hoveredRow == nil || hoveredRow.key != state.suppressHover {
		state.suppressHover = railSource{}
	}

	if state.OpenID != state.boundID {
		// A host callback requested another public ID during this build.
		c.Invalidate()
		return root
	}
	if !canHover || railDisabled || clickedAnyPool || dismissedThisFrame {
		state.hoverCandidate = railSource{}
		state.hoverDwell.Reset()
		state.leaveGrace.Reset()
		state.pendingRefresh = railRefresh{}
		return root
	}

	// Switch the displayed card immediately. Delay only the host refresh, so
	// another switch or dismissal can discard requests for pass-through pools.
	canSwitch := (state.OpenID != "" || o.OpenOnHover) && !poolPressed && !pointerOnCard && !cardFocused
	switch {
	case !canSwitch || hoveredRow == nil || state.owns(hoveredRow.key) || hoveredRow.key == state.suppressHover:
		state.hoverCandidate = railSource{}
		state.hoverDwell.Reset()
	case state.OpenID != "":
		if commitOpen(hoveredRow, state.Pinned, true) && o.OnRefresh != nil {
			state.pendingRefresh = railRefresh{key: hoveredRow.key, at: now.Add(hoverRefreshDelay)}
		}
		c.Invalidate()
	default:
		if state.hoverCandidate != hoveredRow.key {
			state.hoverCandidate = hoveredRow.key
			state.hoverDwell.Reset()
		}
		if state.hoverDwell.ReadyOn(c, hoveredAnchor, overlay.HoverDelay(c, hoverOpenDelay, overlay.HoverOpenFloor)) {
			if commitOpen(hoveredRow, false, false) {
				requestRefresh(hoveredRow)
			}
			c.Invalidate()
		}
	}

	// Keep the same card live while crossing the gap. Programmatic opens
	// remain pinned until a user switches pools or dismisses them.
	autoClose := openRow != nil && state.owns(openRow.key) && (state.browsing || !state.Pinned)
	if autoClose && !pointerOnRail && !pointerOnCard && !cardFocused && !openAnchor.FocusVisible() {
		if !state.leaveGrace.Hold(c, now, hoverCloseDelay) {
			dismissPopover()
		}
	} else {
		state.leaveGrace.Reset()
	}

	if pending := state.pendingRefresh; pending.key.present {
		switch {
		case !state.owns(pending.key) || o.OnRefresh == nil:
			state.pendingRefresh = railRefresh{}
		case now.Before(pending.at):
			c.After(pending.at.Sub(now))
		case !pending.waitingForLayout:
			// InView reads committed geometry. Give a hide or a scroll at the
			// deadline a frame to commit before delivering a host callback.
			state.pendingRefresh.waitingForLayout = true
			state.pendingRefresh.at = now.Add(time.Nanosecond)
			c.After(time.Nanosecond)
		default:
			state.pendingRefresh = railRefresh{}
			requestRefresh(openRow)
			c.Invalidate()
		}
	}

	return root
}

func alignRailBottom(c *ui.Context, state *RailState, local *railLocal, viewportH float32, poolCount int) {
	if viewportH > 0 {
		if math.Abs(float64(viewportH-local.lastViewportH)) > 0.5 {
			local.lastViewportH = viewportH
			c.Invalidate()
		}
	}
	if poolCount != local.lastPoolCount {
		local.lastPoolCount = poolCount
		c.Invalidate()
	}
	if !local.measuredOnce {
		local.measuredOnce = true
		c.After(0)
	}
	maxY := state.Scroll.MaxY
	if maxY > 0.5 {
		if !local.didInitialBottomScroll {
			local.didInitialBottomScroll = true
			local.wasAtBottom = true
			local.lastMaxY = maxY
			scrollRailTo(&state.Scroll, maxY, true)
			c.Invalidate()
		} else if math.Abs(float64(maxY-local.lastMaxY)) > 0.5 {
			if local.wasAtBottom {
				scrollRailTo(&state.Scroll, maxY, true)
				c.Invalidate()
			}
			local.lastMaxY = maxY
		} else {
			local.wasAtBottom = state.Scroll.Y >= maxY-2
		}
	} else {
		local.lastMaxY = 0
		local.wasAtBottom = true
	}
}

func railAnchorUnavailable(c *ui.Context, root, anchor ui.Element) bool {
	if !anchor.Valid() || anchor.IsDisabled() {
		return true
	}
	rb, ab := root.Bounds(), anchor.Bounds()
	if rb.H > 0 && ab.H > 0 && (ab.Y+ab.H <= rb.Y+0.5 || ab.Y >= rb.Y+rb.H-0.5) {
		return true
	}
	// InView reads the last committed layout. Give a newly built anchor
	// one frame to acquire bounds, including when it starts hidden.
	recheckAt := ui.Local(anchor, railAnchorLayoutKey{}, func() time.Time {
		return c.Now().Add(time.Nanosecond)
	})
	if anchor.InView() {
		*recheckAt = time.Time{}
		return false
	}
	if wait := recheckAt.Sub(c.Now()); wait > 0 {
		c.After(wait)
		return false
	}
	return true
}

func railFadeMask(tok theme.Tokens, hasAbove, hasBelow bool) (ui.LinearGradient, bool) {
	if !hasAbove && !hasBelow {
		return ui.LinearGradient{}, false
	}
	solid := tok.Text.Primary
	clear := ui.Transparent
	stops := make([]ui.GradientStop, 0, 4)
	if hasAbove {
		stops = append(stops,
			ui.GradientStop{At: 0, Color: clear},
			ui.GradientStop{At: 0.08, Color: solid},
		)
	} else {
		stops = append(stops, ui.GradientStop{At: 0, Color: solid})
	}
	if hasBelow {
		stops = append(stops,
			ui.GradientStop{At: 0.92, Color: solid},
			ui.GradientStop{At: 1, Color: clear},
		)
	} else {
		stops = append(stops, ui.GradientStop{At: 1, Color: solid})
	}
	return ui.LinearGradient{Angle: 180, Stops: stops}, true
}

func renderRailNudge(c *ui.Context, tok theme.Tokens, up bool, railWidth float32, label string, onClick func()) {
	const btnW float32 = 26
	start := max(float32(0), (railWidth-btnW)/2)
	// The rail capsule scrolls the pool strip and owns its absolute hit target.
	btn := ui.ButtonBase(c).Absolute().Start(start).Size(btnW, 14).Radius(theme.RadiusPill).
		Background(tok.Surface.Overlay).Border(theme.BorderWidthBase, tok.Border.Base).
		AlignItems(ui.Center).Justify(ui.Center).
		Cursor(ui.CursorPointer).TabStop(false).KeepFocus().
		Label(label)
	tok.Shadow.Subtle.Apply(btn)
	if up {
		btn.Top(3)
	} else {
		btn.Bottom(3)
	}
	if btn.Hovered() {
		btn.Background(tok.Surface.Hover)
	}
	btn.OnClick(onClick)
	icon := icons.ChevronDown()
	if up {
		icon = icons.ChevronUp()
	}
	btn.Children(func() {
		ui.Icon(c, icon).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
	})
}

func scrollRailTo(scroll *ui.ScrollState, y float32, reduced bool) {
	if reduced {
		if scroll.Scrolling() {
			*scroll = ui.ScrollState{Handle: scroll.Handle, MaxX: scroll.MaxX, MaxY: scroll.MaxY}
		}
		scroll.X, scroll.Y = 0, y
		return
	}
	scroll.ScrollTo(0, y, ui.Smooth)
}
