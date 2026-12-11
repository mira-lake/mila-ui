package quotapool

import (
	"math"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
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

type railLocal struct {
	owner       motionOwner
	lastHovered metercore.RailSource
	token       uint64
	bottom      metercore.BottomAlignState
	exitUntil   time.Time
	poolBuf     []Pool
	inputBuf    []metercore.RailPoolInput
	resolvedBuf []metercore.ResolvedRailPool
	reservedMap map[string]int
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

	sel        metercore.RailSelection
	hoverDwell overlay.HoverDwell
	leaveGrace overlay.LeaveGrace
}

// Close resets open popover state and transient hover timers. Call it when the
// owning view or window is disposed.
func (s *RailState) Close() {
	if s == nil {
		return
	}
	s.sel.Close(&s.OpenID, &s.Pinned)
	s.hoverDwell.Reset()
	s.leaveGrace.Reset()
}

// Open opens and pins the card addressed by id in the next build, even if
// the same public ID previously addressed a different pool.
func (s *RailState) Open(id string) {
	if s == nil {
		return
	}
	s.sel.Open(&s.OpenID, &s.Pinned, id)
	s.hoverDwell.Reset()
	s.leaveGrace.Reset()
}

// Dismiss closes any open detail card, pinned or hovered.
func (s *RailState) Dismiss() {
	if s == nil {
		return
	}
	s.sel.Dismiss(&s.OpenID, &s.Pinned)
	s.hoverDwell.Reset()
	s.leaveGrace.Reset()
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
	width := metercore.PositiveOr(o.Width, DefaultRailWidth)
	poolSize := metercore.ClampPoolSize(o.PoolSize, DefaultSize)
	gap := metercore.PositiveOr(o.Gap, 10)
	cardWidth := metercore.PositiveOr(o.CardWidth, defaultCardWidth)
	cardMaxH := metercore.PositiveOrZero(o.CardMaxHeight)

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
		return railLocal{
			token:  nextRailToken.Add(1),
			bottom: metercore.BottomAlignState{WasAtBottom: true},
		}
	})

	resolved, snapPools := resolveRailPoolsInto(local, pools)
	railDisabled := c.WindowHidden() || o.Disabled || root.IsDisabled() || local.owner.disabled
	requestedOpen := state.OpenID != "" && state.OpenID != state.sel.BoundID
	if state.reconcileOpen(resolved, o, railDisabled) {
		local.exitUntil = time.Time{}
	} else if requestedOpen {
		// A stationary pointer must leave its trigger before it can switch
		// away from the host's new selection.
		state.sel.SuppressHover = local.lastHovered
	}
	local.lastHovered = metercore.RailSource{}

	commitOpen := func(entry *metercore.ResolvedRailPool, pinned, browsing bool) bool {
		res := state.sel.CommitOpen(&state.OpenID, &state.Pinned, entry, pinned, browsing)
		if res.ResetTimers {
			state.hoverDwell.Reset()
			state.leaveGrace.Reset()
		}
		if o.OnOpenChange != nil && res.OpenChanged {
			o.OnOpenChange(state.OpenID, state.Pinned)
		}
		return entry != nil && res.Switched && state.owns(entry.Key)
	}
	requestRefresh := func(entry *metercore.ResolvedRailPool) {
		if entry != nil && state.owns(entry.Key) && o.OnRefresh != nil {
			state.sel.PendingRefresh = metercore.RailRefresh{}
			o.OnRefresh(snapPools[entry.Index])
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
		alignRailBottom(c, state, local, viewportH, len(snapPools))
	}

	hasAbove, hasBelow := metercore.RailScrollIndicators(state.Scroll.Y, state.Scroll.MaxY)

	var (
		openAnchor         ui.Element
		openRow            *metercore.ResolvedRailPool
		hoveredRow         *metercore.ResolvedRailPool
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
					pool := snapPools[entry.Index]
					if railDisabled {
						pool.Disabled = true
					}
					c.Key(poolItemKeyString(entry.Key.Native))
					isOpen := state.owns(entry.Key)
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
					targetX := metercore.RailItemTargetX(itemDisabled, reduced, btnHovered, btnFocusVis, isOpen)
					var tx float32
					if still || itemDisabled || !btn.InView() {
						tx = btn.Jump("qp-rail-x", targetX)
					} else {
						tx = btn.AnimateTo("qp-rail-x", targetX, hoverScaleSpring)
					}
					if math.Abs(float64(tx)) > 0.04 {
						btn.Translate(tx, 0)
					}
					if entry.Key == state.sel.RestoreFocus && !itemDisabled && !railAnchorUnavailable(c, root, btn) {
						btn.Focus()
					}
					if !itemDisabled {
						if btnHovered {
							local.lastHovered = entry.Key
							hoveredRow = entry
							hoveredAnchor = btn
							poolPressed = btn.Pressed()
						}
						if btn.Clicked() {
							clickedAnyPool = true
							if state.owns(entry.Key) && state.Pinned {
								state.sel.SuppressHover = entry.Key
								dismissPopover()
							} else {
								focusCard = btnFocusVis
								refreshPending := state.sel.PendingRefresh.Key == entry.Key
								// Only pointer clicks enter hover-browsing auto-close;
								// semantic press and keyboard activation stay open cleanly.
								if commitOpen(entry, true, btnHovered) || refreshPending {
									requestRefresh(entry)
								}
								c.Invalidate()
							}
						}
					}
					if state.owns(entry.Key) {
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
	state.sel.RestoreFocus = metercore.RailSource{}

	// Validate open anchor visibility and availability after item layout/build.
	if openRow != nil && !state.owns(openRow.Key) {
		openRow = nil
	}
	if openRow != nil && railAnchorUnavailable(c, root, openAnchor) {
		commitOpen(nil, false, false)
		local.exitUntil = time.Time{}
		openRow = nil
		dismissedThisFrame = true
	}

	pointerOnCard, cardFocused, dismissedByCard := renderRailPopover(c, root, openAnchor, state, local, snapPools, o, railPopoverInput{
		row: openRow, hoveredRow: hoveredRow,
		width: cardWidth, maxHeight: cardMaxH, now: now, still: still,
		focus: focusCard, clickedPool: clickedAnyPool,
	}, dismissPopover, requestRefresh)
	dismissedThisFrame = dismissedThisFrame || dismissedByCard

	// Clear hover suppression once the pointer leaves the explicitly dismissed icon.
	state.sel.ClearStaleHoverSuppression(hoveredRow)

	if state.OpenID != state.sel.BoundID {
		// A host callback requested another public ID during this build.
		c.Invalidate()
		return root
	}
	if !canHover || railDisabled || clickedAnyPool || dismissedThisFrame {
		state.sel.HoverCandidate = metercore.RailSource{}
		state.hoverDwell.Reset()
		state.leaveGrace.Reset()
		state.sel.PendingRefresh = metercore.RailRefresh{}
		return root
	}

	// Switch the displayed card immediately. Delay only the host refresh, so
	// another switch or dismissal can discard requests for pass-through pools.
	canSwitch := (state.OpenID != "" || o.OpenOnHover) && !poolPressed && !pointerOnCard && !cardFocused
	switch {
	case !canSwitch || hoveredRow == nil || state.owns(hoveredRow.Key) || hoveredRow.Key == state.sel.SuppressHover:
		state.sel.HoverCandidate = metercore.RailSource{}
		state.hoverDwell.Reset()
	case state.OpenID != "":
		if commitOpen(hoveredRow, state.Pinned, true) && o.OnRefresh != nil {
			state.sel.PendingRefresh = metercore.RailRefresh{Key: hoveredRow.Key, At: now.Add(hoverRefreshDelay)}
		}
		c.Invalidate()
	default:
		if state.sel.HoverCandidate != hoveredRow.Key {
			state.sel.HoverCandidate = hoveredRow.Key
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
	if state.sel.ShouldAutoClose(state.OpenID, state.Pinned, openRow, pointerOnRail, pointerOnCard, cardFocused, openAnchor.FocusVisible()) {
		if !state.leaveGrace.Hold(c, now, hoverCloseDelay) {
			dismissPopover()
		}
	} else {
		state.leaveGrace.Reset()
	}

	switch action, wait := state.sel.StepPendingRefresh(state.OpenID, now, o.OnRefresh != nil); action {
	case metercore.RefreshActionWait:
		c.After(wait)
	case metercore.RefreshActionFire:
		requestRefresh(openRow)
		c.Invalidate()
	}

	return root
}

func alignRailBottom(c *ui.Context, state *RailState, local *railLocal, viewportH float32, poolCount int) {
	act := local.bottom.Step(viewportH, poolCount, state.Scroll.Y, state.Scroll.MaxY)
	if act.ScheduleImmediate {
		c.After(0)
	}
	if act.ShouldScroll {
		scrollRailTo(&state.Scroll, act.ScrollToY, true)
	}
	if act.Invalidate {
		c.Invalidate()
	}
}

func railAnchorUnavailable(c *ui.Context, root, anchor ui.Element) bool {
	if !anchor.Valid() || anchor.IsDisabled() {
		return true
	}
	if metercore.RailAnchorClipped(toCoreRect(root.Bounds()), toCoreRect(anchor.Bounds())) {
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
