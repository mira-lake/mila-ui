package quotapool

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type railPopoverInput struct {
	row, hoveredRow           *resolvedRailPool
	width, maxHeight          float32
	now                       time.Time
	still, focus, clickedPool bool
}

func renderRailPopover(c *ui.Context, root, anchor ui.Element, state *RailState, local *railLocal, o RailOptions, in railPopoverInput, dismissPopover func(), requestRefresh func(*resolvedRailPool)) (pointerOnCard, cardFocused, dismissed bool) {
	// Render anchored detail popover overlay inside a scoped overlay.Owner layer
	// so native exit copies cleanly finish and never leak or lock pointer input.
	if in.row != nil {
		local.exitUntil = time.Time{}
		layer := overlay.Owner(c, "quotapool-overlay-"+strconv.FormatUint(local.token, 10))
		layer.Children(func() {
			w, h := c.Size()
			const edgeMargin float32 = 12
			availW := max(float32(1), w-2*edgeMargin)
			availH := max(float32(1), h-2*edgeMargin)

			rb := root.Bounds()
			ab := anchor.Bounds()
			// Clamp horizontally to the viewport; when space beside the rail is
			// narrower than the card on tiny viewports, keep the card strictly
			// inside [edgeMargin, w-edgeMargin] without overflowing off-screen.
			effWidth := min(in.width, availW)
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
			if in.maxHeight > 0 {
				effMaxH = min(in.maxHeight, availH)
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
			panel := ui.Box(c).Role(ui.RoleDialog).Label(in.row.pool.Label).TabStop(false)
			if useAnchored {
				panel.
					AttachTo(anchor, anchorFrom, anchorTo).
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
			if !in.still {
				panel.Transition(ui.ElementTransition{
					Duration:     150 * time.Millisecond,
					Ease:         overlay.EnterEase,
					ExitDuration: popoverExitDuration,
					ExitEase:     ui.EaseIn,
					Enter:        &ui.Motion{Opacity: 0, Scale: 0.96, X: -4, Flip: true},
					Exit:         &ui.Motion{Opacity: 0, Scale: 0.98, X: -2, Flip: true},
				})
			} else {
				// Keep the panel registered so stopping motion cannot start an exit copy.
				panel.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
			}

			// Give keyboard users a starting point for Tab inside the card.
			// Only keyboard focus on the bare panel counts as a focus hold.
			if in.focus {
				panel.Focus()
			}
			pointerOnCard = panel.Hovered()
			cardFocused = panel.FocusWithin() && (!panel.Focused() || panel.FocusVisible())

			var onRefresh func()
			if o.OnRefresh != nil {
				onRefresh = func() {
					requestRefresh(in.row)
					c.Invalidate()
				}
			}

			var onDisplayModeChange func(DisplayMode)
			if o.OnDisplayModeChange != nil {
				onDisplayModeChange = func(mode DisplayMode) {
					if !state.owns(in.row.key) {
						return
					}
					o.OnDisplayModeChange(mode)
					c.Invalidate()
				}
			}

			panel.Children(func() {
				c.Key(in.row.key.native.String())
				DetailCard(c, in.row.pool, DetailCardOptions{
					Width:               effWidth,
					MaxHeight:           effMaxH,
					ShowClose:           state.Pinned,
					ReduceMotion:        o.ReduceMotion,
					DisplayMode:         o.DisplayMode,
					OnDisplayModeChange: onDisplayModeChange,
					OnClose: func() {
						if !state.owns(in.row.key) {
							return
						}
						state.suppressHover = in.row.key
						dismissPopover()
					},
					OnRefresh:    onRefresh,
					RenderFooter: o.RenderCardFooter,
				})
			})

			if !state.owns(in.row.key) {
				return
			}

			// Register the overlay fallback after the card's tooltips, so a
			// pointer-opened preview closes on the first Escape as well.
			c.Key("quotapool-rail-escape")
			escape := ui.Box(c).Absolute().Size(0, 0).IgnoreInput(true).AccessHidden(true)
			if panel.Shortcut(0, ui.KeyEscape) || root.Shortcut(0, ui.KeyEscape) || escape.OverlayShortcut(0, ui.KeyEscape) {
				state.restoreFocus = in.row.key
				if in.hoveredRow != nil {
					state.suppressHover = in.hoveredRow.key
				}
				dismissPopover()
				dismissed = true
			} else if !in.clickedPool && panel.PressedOutside() && root.PressedOutside() {
				dismissPopover()
				dismissed = true
			}
		})
	} else if !in.still && in.now.Before(local.exitUntil) {
		// Keep the owner layer mounted briefly while the outgoing exit ghost finishes.
		overlay.Owner(c, "quotapool-overlay-"+strconv.FormatUint(local.token, 10))
		c.After(local.exitUntil.Sub(in.now))
	}

	return pointerOnCard, cardFocused, dismissed
}
