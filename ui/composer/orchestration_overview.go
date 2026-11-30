package composer

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const orchPopoverWidth float32 = 320

func renderOrchMoreButton(c *ui.Context, state *State, o Options, tok theme.Tokens) {
	if o.Disabled || o.ReadOnly {
		state.orchMoreOpen = false
		state.orchSelectedIDs = nil
	}
	c.Key("orch-more-btn")
	tip := i18n.Text(c, "composerOrchMore", nil)
	btn := ui.ButtonBase(c).Height(orchPillHeight).Padding(0, 6).Radius(tok.Radius.Control).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(tip).Tooltip(tip).HasPopup(ui.PopupDialog).Expanded(state.orchMoreOpen).
		Disabled(o.Disabled || o.ReadOnly).
		Border(1, tok.Border.Control).Background(tok.Action.Secondary).KeepFocus()
	if btn.Hovered() || state.orchMoreOpen {
		btn.Background(neutralFace(tok, tok.Surface.Hover)).Border(1, tok.Border.Strong)
	}
	oledControl(tok, btn, true, state.orchMoreOpen)
	btn.Children(func() {
		ui.Icon(c, icons.Ellipsis()).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
	})
	available := func() bool {
		return !o.Disabled && !o.ReadOnly && !btn.IsDisabled() && btn.InView() && !c.WindowHidden()
	}
	btn.OnClick(func() {
		if available() {
			state.orchMoreOpen = !state.orchMoreOpen
		}
	})

	act := overlay.WatchAnchor(c, btn, &state.orchMoreOpen, nil)
	if act == nil {
		btn.Expanded(false)
		return
	}

	winW, _ := c.Size()
	popW := orchPopoverWidth
	if winW > 24 {
		popW = min(popW, max(220, winW-24))
	}

	c.Key("orch-more-popover")
	surface.PopoverWith(c, btn, &state.orchMoreOpen, surface.PopoverOptions{
		Placement:  surface.PopoverAboveEnd,
		Width:      popW,
		MaxHeight:  260,
		Padding:    10,
		Gap:        6,
		Appearance: o.Appearance,
	}, func() {
		renderOrchOverview(c, state, o, tok, available, act)
	})
}

func renderOrchOverview(c *ui.Context, state *State, o Options, tok theme.Tokens, available, act func() bool) {
	if state.orchSelectedIDs == nil {
		state.orchSelectedIDs = make(map[string]bool)
	}
	selectedCount := 0
	for _, blk := range state.orchestration.Blocks {
		if state.orchSelectedIDs[blk.ID] {
			selectedCount++
		}
	}

	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
		ui.Text(c, i18n.Text(c, "composerOrchOverviewTitle", nil)).
			FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Muted).SingleLine()
		ui.Text(c, i18n.Text(c, "composerOrchSelectedCount", map[string]any{"count": selectedCount})).
			FontSize(tok.Typography.Caption).FontWeight(600).FontFeatures("tnum").TextColor(tok.Action.InlineText).SingleLine()
	})

	turnIdx := 0
	userBlockCount := 0
	for _, blk := range state.orchestration.Blocks {
		isBarrier := blk.Kind == composercore.TurnBlockBarrier
		isBatch := blk.Kind == composercore.TurnBlockBatch
		if isBatch && o.Orchestration.HideBatchCards {
			continue
		}
		isCallback := blk.Kind == composercore.TurnBlockMessage && blk.Source == composercore.TurnSourceAgentCallback
		if !blk.IsSystemManaged() {
			userBlockCount++
		}
		if blk.Kind == composercore.TurnBlockMessage && blk.Source == composercore.TurnSourceUser {
			turnIdx++
		}
		curTurnIdx := turnIdx
		blkID := blk.ID
		isCheckedOut := state.orchestration.IsCheckedOut(blkID)
		checked := state.orchSelectedIDs[blkID]

		c.Key("orch-pop-row-" + blkID)
		if isBarrier {
			barrierLabel := blk.Label + " · " + i18n.Text(c, "composerOrchBarrierBadge", nil)
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(4).Children(func() {
				row := ui.Row(c).Grow(1).MinWidth(0).Padding(5, 7).Radius(tok.Radius.Control).Gap(7).
					AlignItems(ui.Center).Border(1, ui.Transparent).Label(barrierLabel)
				row.Children(func() {
					ui.Icon(c, icons.Zap()).Size(12, 12).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Text(c, barrierLabel).
						FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				})
				renderOrchPopoverRemoveButton(c, state, o, tok, blkID, barrierLabel, available(), act)
			})
			continue
		}
		if isBatch {
			bp := composercore.BatchProgress{}
			if blk.Batch != nil {
				bp = *blk.Batch
			}
			bIcon, bTone, silent := batchPillTone(tok, bp)
			bTitle := blk.ShortLabel(24)
			if bTitle == "" {
				bTitle = i18n.Text(c, "composerOrchBatchDefaultLabel", nil)
			}
			frac := formatBatchFraction(bp)
			iconInk := bTone.Text
			if silent {
				iconInk = tok.Text.Muted
			}
			sysTag := i18n.Text(c, "composerOrchSystemBadge", nil)
			row := ui.Row(c).FillWidth().MinWidth(0).Padding(5, 7).Radius(tok.Radius.Control).Gap(7).
				AlignItems(ui.Center).Border(1, ui.Transparent).Label(bTitle + " · " + frac + " · " + sysTag).Disabled(true)
			row.Children(func() {
				ui.Icon(c, bIcon).Size(12, 12).TextColor(iconInk).Shrink(0).AccessHidden(true)
				ui.Text(c, bTitle).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				ui.Text(c, frac).
					FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").TextColor(iconInk).SingleLine().Shrink(0)
				ui.Icon(c, icons.Lock()).Size(10, 10).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			})
			continue
		}
		if isCallback {
			cbTitle := blk.ShortLabel(26)
			cbBadge := i18n.Text(c, "composerOrchCallbackBadge", nil)
			row := ui.Row(c).FillWidth().MinWidth(0).Padding(5, 7).Radius(tok.Radius.Control).Gap(7).
				AlignItems(ui.Center).Border(1, ui.Transparent).Label(cbBadge + " · " + cbTitle).Disabled(true)
			row.Children(func() {
				ui.Icon(c, icons.Bot()).Size(12, 12).TextColor(tok.Status.Info.Text).Shrink(0).AccessHidden(true)
				ui.Text(c, cbTitle).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				ui.Text(c, cbBadge).
					FontSize(tok.Typography.Micro).FontWeight(600).TextColor(tok.Status.Info.Text).SingleLine().Shrink(0)
				ui.Icon(c, icons.Lock()).Size(10, 10).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			})
			continue
		}

		shortText := blk.ShortLabel(28)
		rowLabel := fmt.Sprintf("#%d %s", curTurnIdx, shortText)
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(4).Children(func() {
			c.Key("check")
			row := ui.CheckboxBase(c, &checked).Grow(1).MinWidth(0).Padding(5, 7).Radius(tok.Radius.Control).Gap(7).
				AlignItems(ui.Center).Border(1, ui.Transparent).Label(rowLabel).Disabled(!available() || isCheckedOut).KeepFocus()
			if checked {
				row.Background(tok.Selection.SurfaceHover).Border(1, tok.Selection.Border)
			} else if row.Hovered() && !isCheckedOut {
				row.Background(neutralFace(tok, tok.Surface.Hover))
			}
			if row.Focused() {
				row.Border(1, tok.Focus.Ring)
			}

			oledControl(tok, row, false, false)
			row.Children(func() {
				// Checkbox indicator
				boxBg, boxBorder, checkInk := scopeCheckColors(tok, checked)
				ui.Row(c).Size(14, 14).Radius(tok.Radius.Small).Background(boxBg).Border(1, boxBorder).
					AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
					if checked {
						ui.Icon(c, icons.Check()).Size(10, 10).TextColor(checkInk).AccessHidden(true)
					}
				})

				ui.Text(c, fmt.Sprintf("#%d", curTurnIdx)).FontSize(tok.Typography.Micro).FontWeight(700).FontFeatures("tnum").TextColor(tok.Text.Muted).Shrink(0)
				ui.Text(c, shortText).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Primary).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")

				atts := blockAttachmentCount(blk)
				ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
					ui.Text(c, i18n.Text(c, "composerOrchMsgCount", map[string]any{"count": len(blk.Messages)})).
						FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
					if atts > 0 {
						ui.Text(c, "·").FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
						ui.Row(c).AlignItems(ui.Center).Gap(2).Children(func() {
							ui.Icon(c, icons.Paperclip()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
							ui.Text(c, fmt.Sprintf("%d", atts)).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
						})
					}
				})
			})
			row.OnClick(func() {
				if !available() || !act() || state.orchestration.IsCheckedOut(blkID) {
					return
				}
				if state.orchSelectedIDs[blkID] {
					delete(state.orchSelectedIDs, blkID)
				} else {
					state.orchSelectedIDs[blkID] = true
				}
			})

			renderOrchPopoverRemoveButton(c, state, o, tok, blkID, rowLabel, available() && !isCheckedOut, act)
		})
	}

	renderOrchOverviewActions(c, state, o, tok, selectedCount, userBlockCount, available, act)
}

func renderOrchOverviewActions(c *ui.Context, state *State, o Options, tok theme.Tokens, selectedCount, userBlockCount int, available, act func() bool) {
	ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).Margin(2, 0).AccessHidden(true)
	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
		c.Key("orch-clear-all")
		clr := ui.ButtonBase(c).Height(26).Padding(0, 9).Radius(tok.Radius.Control).
			Border(1, tok.Border.Base).AlignItems(ui.Center).Disabled(!available() || userBlockCount == 0).KeepFocus()
		if userBlockCount == 0 {
			clr.Opacity(.45)
		} else if clr.Hovered() {
			clr.Background(tok.Action.DangerSurfaceHover).Border(1, tok.Action.DangerBorder)
		}
		oledControl(tok, clr, true, false)
		clr.Children(func() {
			ui.Text(c, i18n.Text(c, "composerOrchClearAll", nil)).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Status.Danger.Text).SingleLine()
		})
		clr.OnClick(func() {
			if !available() || !act() || userBlockCount == 0 {
				return
			}
			state.ClearUserOrchestration()
			if o.Orchestration.OnChange != nil {
				o.Orchestration.OnChange()
			}
		})

		c.Key("orch-merge-sel")
		mergeBtn := ui.ButtonBase(c).Height(26).Padding(0, 10).Radius(tok.Radius.Control).
			Background(tok.Action.Primary).AlignItems(ui.Center).Disabled(!available() || selectedCount < 2).KeepFocus()
		if selectedCount < 2 {
			mergeBtn.Opacity(.45)
		}
		oledControl(tok, mergeBtn, true, false)
		mergeBtn.Children(func() {
			ui.Text(c, i18n.Text(c, "composerOrchMergeSelected", nil)).
				FontSize(tok.Typography.Caption).FontWeight(600).TextColor(actionText(tok)).SingleLine()
		})
		mergeBtn.OnClick(func() {
			if !available() || !act() {
				return
			}
			var ids []string
			for _, blk := range state.orchestration.Blocks {
				if state.orchSelectedIDs[blk.ID] {
					ids = append(ids, blk.ID)
				}
			}
			if len(ids) < 2 {
				return
			}
			if state.MergeBlockRange(ids) {
				state.orchMoreOpen = false
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			} else if o.Orchestration.OnReject != nil {
				o.Orchestration.OnReject("crosses_barrier")
			}
		})
	})
}

func renderOrchPopoverRemoveButton(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	blkID string,
	itemLabel string,
	enabled bool,
	act func() bool,
) {
	rmLabel := i18n.Text(c, "composerOrchRemoveItem", map[string]any{"label": itemLabel})
	c.Key("rm")
	btn := ui.ButtonBase(c).Size(22, 22).Radius(tok.Radius.Small).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(rmLabel).Tooltip(rmLabel).Disabled(!enabled).KeepFocus()
	ink := tok.Text.Muted
	if !enabled {
		btn.Opacity(.4)
	} else {
		btn.Cursor(ui.CursorPointer)
		if btn.Hovered() || btn.Focused() || btn.Pressed() {
			btn.Background(tok.Status.Danger.SurfaceHover)
			ink = tok.Status.Danger.Text
		}
	}
	oledControl(tok, btn, false, false)
	btn.Children(func() {
		ui.Icon(c, icons.X()).Size(11, 11).TextColor(ink).AccessHidden(true)
	})
	if enabled {
		btn.OnClick(func() {
			if !act() || state.orchestration.IsCheckedOut(blkID) {
				return
			}
			if _, ok := state.RemoveBlock(blkID); ok {
				delete(state.orchSelectedIDs, blkID)
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			}
		})
	}
}
