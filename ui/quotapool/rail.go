package quotapool

import (
	"fmt"
	"math"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	hoverOpenDelay      = 160 * time.Millisecond
	hoverRefreshDelay   = 140 * time.Millisecond
	hoverCloseDelay     = 100 * time.Millisecond
	popoverExitDuration = 110 * time.Millisecond
)

var (
	popoverEnterEase = ui.CubicBezier(0.22, 1, 0.36, 1)
	nextRailToken    atomic.Uint64
)

type railOverlayKey uint64
type railMountKey struct{}
type railAnchorSeenKey struct{}

type poolItemKey struct {
	explicit bool
	id       string
	occ      int
}

type resolvedRailPool struct {
	pool   Pool
	key    poolItemKey
	openID string
}

type railRefresh struct {
	id               string
	at               time.Time
	waitingForLayout bool
}

type railLocal struct {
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
	OpenID string
	// Pinned identifies a click-selected or programmatically opened card
	// with a close button. A click-selected card can still close on pointer exit.
	Pinned bool

	browsing         bool
	hoverCandidateID string
	hoverDeadline    time.Time
	closeDeadline    time.Time
	pendingRefresh   railRefresh
	suppressHoverID  string
	restoreFocusID   string
}

// Close resets open popover state and transient hover timers. Call it when the
// owning view or window is disposed.
func (s *RailState) Close() {
	if s == nil {
		return
	}
	s.Dismiss()
	s.suppressHoverID = ""
	s.restoreFocusID = ""
}

// Open opens and pins the detail card for the given pool ID.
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
	s.Pinned = false
	s.browsing = false
	s.hoverCandidateID = ""
	s.hoverDeadline = time.Time{}
	s.closeDeadline = time.Time{}
	s.pendingRefresh = railRefresh{}
}

// Rail renders a vertical, unbounded subscription quota pool rail sized for a
// narrow navigation bar (default 52 DIP wide). Overflowing pools scroll smoothly
// without intrusive scrollbars, using soft gradient edge fades and hover
// micro-nudge chevrons. Click a pool to open its anchored detail card, then
// hover over another pool to switch immediately. [RailOptions.OpenOnHover]
// also allows opening the first card by hovering.
func Rail(c *ui.Context, state *RailState, pools []Pool, o RailOptions) ui.Element {
	if state == nil {
		local := ui.Local(ui.Box(c).Size(0, 0).AccessHidden(true), "quotapool-rail-fallback", func() RailState {
			return RailState{}
		})
		state = local
	}

	t := c.Theme()
	tok := theme.TokensFor(t)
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

	local := ui.Local(root, "quotapool-rail-local", func() railLocal {
		return railLocal{token: nextRailToken.Add(1), wasAtBottom: true}
	})

	resolved, poolIdxByID := resolveRailPools(pools)

	commitOpen := func(id string, pinned bool) bool {
		prevID, prevPinned := state.OpenID, state.Pinned
		if id == "" {
			state.Dismiss()
		} else {
			state.Open(id)
			state.Pinned = pinned
			state.browsing = pinned
		}
		if o.OnOpenChange != nil && (state.OpenID != prevID || state.Pinned != prevPinned) {
			o.OnOpenChange(state.OpenID, state.Pinned)
		}
		return id != "" && id != prevID && state.OpenID == id
	}
	requestRefresh := func(id string) {
		if idx, ok := poolIdxByID[id]; ok && o.OnRefresh != nil {
			o.OnRefresh(resolved[idx].pool)
		}
	}

	railDisabled := c.WindowHidden() || o.Disabled || root.IsDisabled()

	// Validate open ID against current pools and window/disabled state.
	if railDisabled {
		if state.OpenID != "" {
			commitOpen("", false)
		}
		state.Close()
		local.exitUntil = time.Time{}
	} else if !o.OpenOnHover && !state.Pinned && state.OpenID != "" {
		commitOpen("", false)
	}

	if state.OpenID != "" {
		if idx, ok := poolIdxByID[state.OpenID]; !ok || resolved[idx].pool.Disabled {
			commitOpen("", false)
			state.restoreFocusID = ""
			local.exitUntil = time.Time{}
		}
	}

	now := c.Now()
	prefs := c.Preferences()
	reduced := o.ReduceMotion || prefs.ReduceMotion
	canHover := prefs.AnyHover()
	dismissPopover := func() {
		if !reduced {
			local.exitUntil = c.Now().Add(popoverExitDuration)
		}
		commitOpen("", false)
		c.Invalidate()
	}
	viewportH := root.Bounds().H
	if o.AlignBottom {
		if viewportH > 0 {
			if math.Abs(float64(viewportH-local.lastViewportH)) > 0.5 {
				local.lastViewportH = viewportH
				c.Invalidate()
			}
		}
		if len(pools) != local.lastPoolCount {
			local.lastPoolCount = len(pools)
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

	hasAbove := state.Scroll.Y > 2
	hasBelow := state.Scroll.MaxY > 2 && state.Scroll.Y < state.Scroll.MaxY-2

	var (
		openAnchor         ui.Element
		openPool           Pool
		openKey            poolItemKey
		openPoolDisabled   bool
		hasOpenPool        bool
		hoveredPoolID      string
		clickedAnyPool     bool
		dismissedThisFrame bool
		anyFocusVisible    bool
		pointerOnRail      bool
		poolPressed        bool
		focusCard          bool
	)

	nudgeStep := poolSize + gap

	root.Children(func() {
		c.Key(railMountKey{})
		sc := ui.Scroll(c).Fill().Scrollbars(false).TrackScroll(&state.Scroll)
		mount.Bind(c, sc, railMountKey{}, state, (*RailState).Close)
		if grad, ok := railFadeMask(tok, hasAbove, hasBelow); ok {
			sc.MaskLinearGradient(grad)
		}

		sc.Children(func() {
			col := ui.Column(c).FillWidth().Padding(10, 0).Gap(gap).AlignItems(ui.Center)
			if o.AlignBottom && viewportH > 0 {
				col.MinHeight(viewportH).Justify(ui.End)
			}
			col.Children(func() {
				for _, entry := range resolved {
					id := entry.openID
					pool := entry.pool
					if railDisabled {
						pool.Disabled = true
					}
					c.Key(entry.key)
					isOpen := state.OpenID == id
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
					if !itemDisabled && !reduced {
						targetX := float32(0)
						if btnHovered || btnFocusVis {
							targetX = 2.5
						} else if isOpen {
							targetX = 1.5
						}
						tx := btn.AnimateTo("qp-rail-x", targetX, hoverScaleSpring)
						if math.Abs(float64(tx)) > 0.04 {
							btn.Translate(tx, 0)
						}
					}
					if state.restoreFocusID == id {
						if !itemDisabled {
							btn.Focus()
						}
						state.restoreFocusID = ""
					}
					if !itemDisabled {
						if btnHovered {
							hoveredPoolID = id
							poolPressed = btn.Pressed()
						}
						if btn.Clicked() {
							clickedAnyPool = true
							if state.OpenID == id && state.Pinned {
								state.suppressHoverID = id
								dismissPopover()
							} else {
								focusCard = btnFocusVis
								refreshPending := state.pendingRefresh.id == id
								if commitOpen(id, true) || (refreshPending && state.OpenID == id) {
									requestRefresh(id)
								}
								c.Invalidate()
							}
						}
					}
					if state.OpenID == id {
						openAnchor = btn
						openPool = pool
						openKey = entry.key
						openPoolDisabled = itemDisabled
						hasOpenPool = true
					}
				}
			})
		})

		pointerOnRail = !railDisabled && root.Hovered()
		railHovered := pointerOnRail || anyFocusVisible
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

	// Validate open anchor visibility and availability after item layout/build.
	if state.OpenID != "" {
		if !hasOpenPool || !openAnchor.Valid() || railDisabled || openPoolDisabled || railAnchorUnavailable(root, openAnchor) {
			commitOpen("", false)
			state.restoreFocusID = ""
			local.exitUntil = time.Time{}
			hasOpenPool = false
			dismissedThisFrame = true
		}
	}

	// Render anchored detail popover overlay inside a scoped overlay.Owner layer
	// so native exit copies cleanly finish and never leak or lock pointer input.
	var pointerOnCard, cardFocused bool
	showOverlay := hasOpenPool && openAnchor.Valid() && !railDisabled && !openPoolDisabled
	if showOverlay {
		local.exitUntil = time.Time{}
		layer := overlay.Owner(c, railOverlayKey(local.token))
		layer.Children(func() {
			w, h := c.Size()
			const edgeMargin float32 = 12
			availW := max(float32(1), w-2*edgeMargin)
			availH := max(float32(1), h-2*edgeMargin)

			rb := root.Bounds()
			ab := openAnchor.Bounds()
			// Clamp horizontally to the viewport; when space beside the rail is
			// narrower than the card on tiny viewports, keep the card strictly
			// inside [edgeMargin, w-edgeMargin] without overflowing off-screen.
			effWidth := min(cardWidth, availW)
			marginStart := float32(8)
			useAnchored := true
			if ab.W > 0 {
				roomEnd := w - (ab.X + ab.W) - marginStart - edgeMargin
				roomStart := ab.X - marginStart - edgeMargin
				bestSide := max(roomEnd, roomStart)
				if bestSide >= 120 {
					if bestSide < effWidth {
						effWidth = bestSide
					}
				} else if bestSide < effWidth && w > 0 {
					// Tiny viewport where neither side beside the anchor has 120 DIP:
					// fall back to viewport-clamped positioning so the card never
					// overflows the window edge.
					useAnchored = false
				}
			}

			effMaxH := availH
			if cardMaxH > 0 {
				effMaxH = min(cardMaxH, availH)
			}

			// Always attach to the clicked/hovered pool icon itself when space
			// permits, choosing top/center/bottom vertical alignment from the icon
			// position so the card stays beside its trigger without drifting.
			anchorFrom, anchorTo := ui.AnchorTopEnd, ui.AnchorTopStart
			if rb.H > 0 && ab.H > 0 {
				relY := (ab.Y + ab.H/2 - rb.Y) / rb.H
				switch {
				case relY >= 0.65:
					anchorFrom, anchorTo = ui.AnchorBottomEnd, ui.AnchorBottomStart
				case relY >= 0.35:
					anchorFrom, anchorTo = ui.AnchorEnd, ui.AnchorStart
				default:
					anchorFrom, anchorTo = ui.AnchorTopEnd, ui.AnchorTopStart
				}
			} else if o.AlignBottom {
				anchorFrom, anchorTo = ui.AnchorEnd, ui.AnchorStart
			}

			c.Key("quotapool-rail-popover")
			panel := ui.Box(c).Role(ui.RoleDialog).Label(openPool.Label).TabStop(false)
			if useAnchored {
				panel.
					AttachTo(openAnchor, anchorFrom, anchorTo).
					AttachedOrigin().
					AttachEdgeMargin(edgeMargin).
					MarginStart(marginStart)
			} else {
				left := max(edgeMargin, min(w-edgeMargin-effWidth, ab.X))
				top := edgeMargin
				if ab.H > 0 {
					top = max(edgeMargin, min(h-edgeMargin-effMaxH, ab.Y))
				}
				panel.Absolute().Left(left).Top(top)
			}
			if !reduced {
				panel.Transition(ui.ElementTransition{
					Duration:     150 * time.Millisecond,
					Ease:         popoverEnterEase,
					ExitDuration: popoverExitDuration,
					ExitEase:     ui.EaseIn,
					Enter:        &ui.Motion{Opacity: 0, Scale: 0.96, X: -4, Flip: true},
					Exit:         &ui.Motion{Opacity: 0, Scale: 0.98, X: -2, Flip: true},
				})
			}

			// Give keyboard users a starting point for Tab inside the card.
			// Only keyboard focus on the bare panel counts as a focus hold.
			if focusCard {
				panel.Focus()
			}
			pointerOnCard = panel.Hovered()
			cardFocused = panel.FocusWithin() && (!panel.Focused() || panel.FocusVisible())

			var onRefresh func()
			if o.OnRefresh != nil {
				id := state.OpenID
				onRefresh = func() {
					if state.OpenID != id {
						return
					}
					state.pendingRefresh = railRefresh{}
					requestRefresh(id)
					c.Invalidate()
				}
			}

			panel.Children(func() {
				c.Key(openKey)
				DetailCard(c, openPool, DetailCardOptions{
					Width:        effWidth,
					MaxHeight:    effMaxH,
					ShowClose:    state.Pinned,
					ReduceMotion: o.ReduceMotion,
					OnClose: func() {
						if state.OpenID == "" {
							return
						}
						state.suppressHoverID = state.OpenID
						dismissPopover()
					},
					OnRefresh:    onRefresh,
					RenderFooter: o.RenderCardFooter,
				})
			})

			// Register the overlay fallback after the card's tooltips, so a
			// pointer-opened preview closes on the first Escape as well.
			c.Key("quotapool-rail-escape")
			escape := ui.Box(c).Absolute().Size(0, 0).IgnoreInput(true).AccessHidden(true)
			if panel.Shortcut(0, ui.KeyEscape) || root.Shortcut(0, ui.KeyEscape) || escape.OverlayShortcut(0, ui.KeyEscape) {
				state.restoreFocusID = state.OpenID
				state.suppressHoverID = hoveredPoolID
				dismissPopover()
				dismissedThisFrame = true
			} else if !clickedAnyPool && panel.PressedOutside() && root.PressedOutside() {
				dismissPopover()
				dismissedThisFrame = true
			}
		})
	} else if !reduced && !railDisabled && now.Before(local.exitUntil) {
		// Keep the owner layer mounted briefly while the outgoing exit ghost finishes.
		overlay.Owner(c, railOverlayKey(local.token))
		c.After(local.exitUntil.Sub(now))
	}

	// Clear hover suppression once the pointer leaves the explicitly dismissed icon.
	if state.suppressHoverID != "" && hoveredPoolID != state.suppressHoverID {
		state.suppressHoverID = ""
	}

	if !canHover || railDisabled || clickedAnyPool || dismissedThisFrame {
		state.hoverCandidateID = ""
		state.hoverDeadline = time.Time{}
		state.closeDeadline = time.Time{}
		state.pendingRefresh = railRefresh{}
		return root
	}

	// Switch the displayed card immediately. Delay only the host refresh, so
	// another switch or dismissal can discard requests for pass-through pools.
	canSwitch := (state.OpenID != "" || o.OpenOnHover) && !poolPressed && !pointerOnCard && !cardFocused
	switch {
	case !canSwitch || hoveredPoolID == "" || hoveredPoolID == state.OpenID || hoveredPoolID == state.suppressHoverID:
		state.hoverCandidateID = ""
		state.hoverDeadline = time.Time{}
	case state.OpenID != "":
		if commitOpen(hoveredPoolID, state.Pinned) && o.OnRefresh != nil {
			state.pendingRefresh = railRefresh{id: hoveredPoolID, at: now.Add(hoverRefreshDelay)}
		}
		c.Invalidate()
	default:
		if state.hoverCandidateID != hoveredPoolID {
			state.hoverCandidateID = hoveredPoolID
			state.hoverDeadline = now.Add(hoverOpenDelay)
		}
		if wait := state.hoverDeadline.Sub(now); wait > 0 {
			c.After(wait)
		} else {
			if commitOpen(hoveredPoolID, false) {
				requestRefresh(hoveredPoolID)
			}
			c.Invalidate()
		}
	}

	// Keep the same card live while crossing the gap. Programmatic opens
	// remain pinned until a user switches pools or dismisses them.
	autoClose := state.OpenID != "" && (state.browsing || !state.Pinned)
	if autoClose && !pointerOnRail && !pointerOnCard && !cardFocused && !openAnchor.FocusVisible() {
		if state.closeDeadline.IsZero() {
			state.closeDeadline = now.Add(hoverCloseDelay)
		}
		if wait := state.closeDeadline.Sub(now); wait > 0 {
			c.After(wait)
		} else {
			dismissPopover()
		}
	} else {
		state.closeDeadline = time.Time{}
	}

	if pending := state.pendingRefresh; pending.id != "" {
		switch {
		case pending.id != state.OpenID || o.OnRefresh == nil:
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
			requestRefresh(pending.id)
			c.Invalidate()
		}
	}

	return root
}

func resolveRailPools(pools []Pool) ([]resolvedRailPool, map[string]int) {
	explicitIDs := make(map[string]bool, len(pools))
	for _, p := range pools {
		if p.ID != "" {
			explicitIDs[p.ID] = true
		}
	}
	explicitOcc := make(map[string]int, len(pools))
	usedOpenIDs := make(map[string]bool, len(pools))
	resolved := make([]resolvedRailPool, len(pools))
	idxByID := make(map[string]int, len(pools))

	allocFallback := func(base string) string {
		if !explicitIDs[base] && !usedOpenIDs[base] {
			return base
		}
		for n := 1; ; n++ {
			cand := fmt.Sprintf("%s#%d", base, n)
			if !explicitIDs[cand] && !usedOpenIDs[cand] {
				return cand
			}
		}
	}

	for i, p := range pools {
		var (
			key    poolItemKey
			openID string
		)
		if p.ID != "" {
			occ := explicitOcc[p.ID]
			explicitOcc[p.ID] = occ + 1
			key = poolItemKey{explicit: true, id: p.ID, occ: occ}
			if occ == 0 {
				openID = p.ID
			} else {
				openID = allocFallback(fmt.Sprintf("%s#%d", p.ID, occ))
			}
		} else {
			key = poolItemKey{explicit: false, occ: i}
			openID = allocFallback(fmt.Sprintf("pool-%d", i))
		}
		usedOpenIDs[openID] = true
		idxByID[openID] = i
		resolved[i] = resolvedRailPool{
			pool:   p,
			key:    key,
			openID: openID,
		}
	}
	return resolved, idxByID
}

func railAnchorUnavailable(root, anchor ui.Element) bool {
	if !anchor.Valid() || anchor.IsDisabled() {
		return true
	}
	inView := anchor.InView()
	rb := root.Bounds()
	ab := anchor.Bounds()
	clippedOut := false
	if rb.H > 0 && ab.H > 0 {
		clippedOut = ab.Y+ab.H <= rb.Y+0.5 || ab.Y >= rb.Y+rb.H-0.5
	}
	visible := inView && !clippedOut
	seen := ui.Local(anchor, railAnchorSeenKey{}, func() bool { return false })
	*seen = *seen || visible
	if clippedOut {
		return true
	}
	return *seen && !visible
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
	btn := ui.ButtonBase(c).Absolute().Start(start).Size(btnW, 14).Radius(7).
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
