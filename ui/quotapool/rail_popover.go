package quotapool

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type railPopoverInput struct {
	row, hoveredRow           *metercore.ResolvedRailPool
	width, maxHeight          float32
	now                       time.Time
	still, focus, clickedPool bool
}

func renderRailPopover(c *ui.Context, root, anchor ui.Element, state *RailState, local *railLocal, pools []Pool, o RailOptions, in railPopoverInput, dismissPopover func(), requestRefresh func(*metercore.ResolvedRailPool)) (pointerOnCard, cardFocused, dismissed bool) {
	// Render anchored detail popover overlay inside a scoped overlay.Owner layer
	// so native exit copies cleanly finish and never leak or lock pointer input.
	if in.row != nil {
		local.exitUntil = time.Time{}
		layer := overlay.Owner(c, "quotapool-overlay-"+strconv.FormatUint(local.token, 10))
		layer.Children(func() {
			w, h := c.Size()
			layout := metercore.ComputePopoverLayout(w, h, toCoreRect(root.Bounds()), toCoreRect(anchor.Bounds()), in.width, in.maxHeight, o.AlignBottom)

			anchorFrom, anchorTo := ui.AnchorTopEnd, ui.AnchorTopStart
			switch layout.Anchor {
			case metercore.PopoverAnchorBottom:
				anchorFrom, anchorTo = ui.AnchorBottomEnd, ui.AnchorBottomStart
			case metercore.PopoverAnchorCenter:
				anchorFrom, anchorTo = ui.AnchorEnd, ui.AnchorStart
			}

			openPool := pools[in.row.Index]
			c.Key("quotapool-rail-popover")
			panel := ui.Box(c).Role(ui.RoleDialog).Label(openPool.Label).TabStop(false)
			if layout.UseAnchored {
				panel.
					AttachTo(anchor, anchorFrom, anchorTo).
					AttachedOrigin().
					AttachEdgeMargin(layout.EdgeMargin).
					MarginStart(layout.MarginStart)
			} else {
				panel.Absolute().Left(layout.AbsLeft).Top(layout.AbsTop)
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
					if !state.owns(in.row.Key) {
						return
					}
					o.OnDisplayModeChange(mode)
					c.Invalidate()
				}
			}

			panel.Children(func() {
				c.Key(poolItemKeyString(in.row.Key.Native))
				DetailCard(c, openPool, DetailCardOptions{
					Width:               layout.EffWidth,
					MaxHeight:           layout.EffMaxHeight,
					ShowClose:           state.Pinned,
					ReduceMotion:        o.ReduceMotion,
					DisplayMode:         o.DisplayMode,
					OnDisplayModeChange: onDisplayModeChange,
					OnClose: func() {
						if !state.owns(in.row.Key) {
							return
						}
						state.sel.SuppressHover = in.row.Key
						dismissPopover()
					},
					OnRefresh:    onRefresh,
					RenderFooter: o.RenderCardFooter,
				})
			})

			if !state.owns(in.row.Key) {
				return
			}

			// Register the overlay fallback after the card's tooltips, so a
			// pointer-opened preview closes on the first Escape as well.
			c.Key("quotapool-rail-escape")
			escape := ui.Box(c).Absolute().Size(0, 0).IgnoreInput(true).AccessHidden(true)
			if panel.Shortcut(0, ui.KeyEscape) || root.Shortcut(0, ui.KeyEscape) || escape.OverlayShortcut(0, ui.KeyEscape) {
				state.sel.RestoreFocus = in.row.Key
				if in.hoveredRow != nil {
					state.sel.SuppressHover = in.hoveredRow.Key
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
