package tag

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderAnimatedSelectedZone(
	c *ui.Context,
	tok theme.Tokens,
	st *animatedTagsState,
	pool *handlepool.Pool,
	part animatedPartition,
	selected *[]string,
	labels animatedZoneLabels,
	o AnimatedTagsOptions,
	trans animatedTagTransitions,
	disabled, reduced bool,
) {
	c.Key("animated-tags-selected-zone")
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
		c.Key("selected-header")
		ui.Row(c).FillWidth().MinWidth(0).MinHeight(22).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
			ui.Text(c, labels.selTitle).FontSize(tok.Typography.Caption).FontWeight(600).
				TextColor(tok.Text.Secondary).SingleLine()
			c.Key("selected-count")
			animatedCountBadge(c, tok, len(part.selectedItems), len(part.selectedItems) > 0, disabled, reduced)
			ui.Box(c).Grow(1)
			if o.ShowClear && len(part.selectedItems) > 0 {
				renderAnimatedClearButton(c, tok, st, labels.clearLabel, trans.clear, disabled, part.hasRemovableSelected, reduced, part, selected, o)
			}
		})

		trayBg, trayEdge := tok.Surface.Inset, tok.Border.Subtle
		if tok.Mode == theme.AppearanceBlack {
			trayBg, trayEdge = tok.Surface.Canvas, tok.Border.Base
		}
		if disabled {
			trayEdge = tok.Disabled.Border
		}
		c.Key("selected-tray")
		ui.Column(c).FillWidth().MinWidth(0).MinHeight(animatedTagTrayMinH).
			Padding(animatedTagTrayPad, animatedTagTrayPad).
			Radius(tok.Radius.Panel).
			Background(trayBg).Border(theme.BorderWidthBase, trayEdge).
			Transition(trans.tray).
			Children(func() {
				renderAnimatedZoneGrid(c, tok, "selected-grid", "selected-empty", "selected-list", labels.selEmpty, trans.empty, len(part.selectedItems) == 0, func() {
					for i, item := range part.selectedItems {
						idx := i
						it := item
						c.Key(it.ID)
						handle := st.handleFor(pool, zoneSelected, it.ID)
						itemDisabled := disabled || it.Disabled
						btn := renderAnimatedSelectedPill(c, tok, it, o, itemDisabled, reduced, trans.selectedItem, handle)
						removeFn := func() {
							if itemDisabled || !slices.Contains(*selected, it.ID) {
								return
							}
							*selected = slices.DeleteFunc(*selected, func(id string) bool { return id == it.ID })
							st.pendingFocus = nextNeighborFocus(part.selectedItems, idx, zoneSelected, zoneAvailable, it.ID)
							if o.OnChange != nil {
								o.OnChange(slices.Clone(*selected))
							}
						}
						btn.OnClick(removeFn)
						btn.OnShortcut(0, ui.KeyDelete, removeFn)
						btn.OnShortcut(0, ui.KeyBackspace, removeFn)
					}
				})
			})
	})
}

func renderAnimatedAvailableZone(
	c *ui.Context,
	tok theme.Tokens,
	st *animatedTagsState,
	pool *handlepool.Pool,
	part animatedPartition,
	selected *[]string,
	labels animatedZoneLabels,
	o AnimatedTagsOptions,
	trans animatedTagTransitions,
	disabled, reduced bool,
) {
	// Available zone glides synchronously with Selected tray height changes.
	c.Key("animated-tags-available-zone")
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Transition(trans.availZone).Children(func() {
		c.Key("available-header")
		ui.Row(c).FillWidth().MinWidth(0).MinHeight(20).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
			ui.Text(c, labels.availTitle).FontSize(tok.Typography.Caption).FontWeight(600).
				TextColor(tok.Text.Secondary).SingleLine()
			c.Key("available-count")
			animatedCountBadge(c, tok, len(part.availableItems), false, disabled, reduced)
		})

		renderAnimatedZoneGrid(c, tok, "available-grid", "available-empty", "available-list", labels.availEmpty, trans.empty, len(part.availableItems) == 0, func() {
			for i, item := range part.availableItems {
				idx := i
				it := item
				c.Key(it.ID)
				handle := st.handleFor(pool, zoneAvailable, it.ID)
				itemDisabled := disabled || it.Disabled
				btn := renderAnimatedAvailablePill(c, tok, it, itemDisabled, reduced, trans.availableItem, handle)
				btn.OnClick(func() {
					if itemDisabled || slices.Contains(*selected, it.ID) {
						return
					}
					*selected = append(*selected, it.ID)
					st.pendingFocus = nextNeighborFocus(part.availableItems, idx, zoneAvailable, zoneSelected, it.ID)
					if o.OnChange != nil {
						o.OnChange(slices.Clone(*selected))
					}
				})
			}
		})
	})
}

// Keep the wrapping row continuously mounted in cell (1, 1) so even the first
// entering item plays its full soft-focus entrance without remount snapping.
func renderAnimatedZoneGrid(
	c *ui.Context,
	tok theme.Tokens,
	gridKey, emptyKey, listKey, emptyText string,
	emptyTrans ui.ElementTransition,
	empty bool,
	renderItems func(),
) {
	c.Key(gridKey)
	ui.Grid(c).Columns(1).FillWidth().MinWidth(0).Children(func() {
		if empty {
			c.Key(emptyKey)
			ui.Row(c).ColumnStart(1).RowStart(1).FillWidth().MinWidth(0).
				MinHeight(animatedTagHeight).AlignItems(ui.Center).
				Transition(emptyTrans).Children(func() {
				ui.Text(c, emptyText).FontSize(tok.Typography.Caption).
					TextColor(tok.Text.Muted).MinWidth(0)
			})
		}
		c.Key(listKey)
		ui.Row(c).ColumnStart(1).RowStart(1).FillWidth().MinWidth(0).
			Wrap().Gap(animatedTagGap).AlignItems(ui.Center).Children(renderItems)
	})
}

func renderAnimatedClearButton(
	c *ui.Context,
	tok theme.Tokens,
	st *animatedTagsState,
	clearLabel string,
	clearTrans ui.ElementTransition,
	disabled, hasRemovableSelected, reduced bool,
	part animatedPartition,
	selected *[]string,
	o AnimatedTagsOptions,
) {
	c.Key("animated-tags-clear")
	clearDisabled := disabled || (o.OnClear == nil && !hasRemovableSelected)
	// The clear zone spans the animated pill body and follows its current bounds.
	btn := ui.ButtonBase(c).Bind(&st.clearHandle).
		MinHeight(22).Padding(0, 8).Gap(4).AlignItems(ui.Center).
		Radius(tok.Radius.Small).Label(clearLabel).
		Disabled(clearDisabled).DimDisabled(false).
		Transition(clearTrans)
	tok.ConfigureFocusRing(btn, false)
	btnBg, btnFg := ui.Transparent, tok.Text.Secondary
	switch {
	case btn.IsDisabled():
		btnFg = tok.Disabled.Text
	case btn.Pressed():
		btnBg, btnFg = tok.Surface.Pressed, tok.Text.Primary
		btn.Cursor(ui.CursorPointer)
	case btn.Hovered():
		btnBg, btnFg = tok.Surface.Hover, tok.Text.Primary
		btn.Cursor(ui.CursorPointer)
	default:
		btn.Cursor(ui.CursorPointer)
	}
	btn.Background(btnBg)
	tagPressMotion(c, btn, reduced)
	btn.Children(func() {
		ui.Icon(c, icons.RotateCcw()).Size(animatedTagMicroIcon, animatedTagMicroIcon).
			TextColor(btnFg).Shrink(0).AccessHidden(true)
		ui.Text(c, clearLabel).FontSize(tok.Typography.Caption).FontWeight(500).
			TextColor(btnFg).SingleLine().AccessHidden(true)
	})
	btn.OnClick(func() {
		if disabled {
			return
		}
		if o.OnClear != nil {
			o.OnClear()
			return
		}
		next := make([]string, 0, len(*selected))
		changed := false
		for _, id := range *selected {
			if it, ok := part.byID[id]; ok && it.Disabled {
				next = append(next, id)
			} else {
				changed = true
			}
		}
		if !changed {
			return
		}
		*selected = next
		if firstID := firstEnabledCatalogID(part.catalog, next); firstID != "" {
			st.pendingFocus = pendingTagFocus{zone: zoneAvailable, id: firstID}
		}
		if o.OnChange != nil {
			o.OnChange(slices.Clone(*selected))
		}
	})
}

func animatedCountBadge(c *ui.Context, tok theme.Tokens, count int, emphasized, disabled, reduced bool) {
	bg, edge, fg := tok.Surface.Base, tok.Border.Subtle, tok.Text.Muted
	if tok.Mode == theme.AppearanceBlack {
		bg = tok.Surface.Canvas
	}
	if emphasized && !disabled {
		bg, edge, fg = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text
	} else if disabled {
		bg, edge, fg = tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Text
	}
	ui.Row(c).MinHeight(18).Padding(0, 6).AlignItems(ui.Center).Justify(ui.Center).
		Radius(theme.RadiusPill).Background(bg).Border(theme.BorderWidthBase, edge).
		Children(func() {
			motion.NumericText(c, strconv.Itoa(count), float64(count), motion.NumericOptions{
				Tempo:        motion.NumericCompact,
				ReduceMotion: reduced,
			}).FontSize(tok.Typography.Micro).FontWeight(600).TextColor(fg).SingleLine()
		})
}
