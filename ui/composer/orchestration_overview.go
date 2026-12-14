package composer

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const orchPopoverWidth float32 = 320

func renderOrchMoreButton(state *State, o resolvedOptions, tok theme.Tokens, open *ui.Signal[bool]) {
	c := ui.Current()
	if o.disabled || o.readOnly {
		state.orch.orchMoreOpen = false
		state.orch.orchSelectedIDs = nil
	}

	tip := i18n.Text("composerOrchMore", nil)
	btn := button.IconButton(tip, icons.Ellipsis(), button.Style{
		Size:    button.Compact,
		Variant: button.Neutral,
	}).Disabled(o.disabled || o.readOnly).HasPopup(ui.PopupDialog).Expanded(open).KeepFocus()
	if !o.disabled && !o.readOnly {
		bg, edge := tok.Action.Secondary, tok.Border.Control
		if state.orch.orchMoreOpen {
			bg, edge = tok.Selection.Surface, tok.Selection.Border
		} else {
			btn.Style(s.Hover(s.Background(neutralFace(tok, tok.Surface.Hover)), s.BorderColor(tok.Border.Strong)))
		}
		btn.Style(s.Background(bg)).Style(s.BorderWidth(1), s.BorderColor(edge))
		oledControl(tok, btn, true, state.orch.orchMoreOpen)
	}
	available := func() bool {
		return !o.disabled && !o.readOnly && btn.Valid() && !c.WindowHidden().Peek()
	}
	mount.BindGuardedClick(btn, func() bool {
		return state.canInteract != nil && state.canInteract() && available()
	}, func() {
		open.Set(!open.Peek())
	})

	act := overlay.WatchAnchor(btn, open, nil)
	if act == nil {
		btn.Expanded(false)
		return
	}

	surface.PopoverWith(btn, open, surface.PopoverOptions{
		Placement: surface.PlacementAboveEnd,
		Width:     orchPopoverWidth,
		MaxHeight: 260,
		Padding:   10,
		Gap:       6,
		Configure: func(panel ui.Element) {
			panel.Style(s.Dynamic(func() s.Attr {
				sz := c.Size().Get()
				w := orchPopoverWidth
				if sz.Width > 24 {
					w = min(orchPopoverWidth, max(220, sz.Width-24))
				}
				if sz.Width > 0 {
					edge := min(float32(12), max(0, min(sz.Width, sz.Height)/4))
					w = min(w, max(0, sz.Width-2*edge))
				}
				return s.Width(w)
			}))
		},
	}, func() {
		renderOrchOverview(state, o, tok, available, act)
	})
}

func renderOrchOverview(state *State, o resolvedOptions, tok theme.Tokens, available, act func() bool) {
	if state.orch.orchSelectedIDs == nil {
		state.orch.orchSelectedIDs = make(map[string]bool)
	}
	selectedCount := 0
	for _, blk := range state.orch.orchestration.Blocks {
		if state.orch.orchSelectedIDs[blk.ID] {
			selectedCount++
		}
	}

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
		ui.Text(i18n.Text("composerOrchOverviewTitle", nil)).
			Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Muted), s.SingleLine(true))
		ui.Text(i18n.Text("composerOrchSelectedCount", map[string]any{"count": selectedCount})).
			Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(tok.Action.InlineText), s.SingleLine(true))
	})

	turnIdx := 0
	userBlockCount := 0
	for _, blk := range state.orch.orchestration.Blocks {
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
		isCheckedOut := state.orch.orchestration.IsCheckedOut(blkID)
		checked := state.orch.orchSelectedIDs[blkID]

		if isBarrier {
			barrierLabel := blk.Label + " · " + i18n.Text("composerOrchBarrierBadge", nil)
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4)).Children(func() {
				row := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Padding(5, 7), s.Radius(tok.Radius.Control), s.Gap(7), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.Transparent)).Label(barrierLabel)
				row.Children(func() {
					ui.Icon(icons.Zap()).Style(s.Width(12), s.Height(12), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
					ui.Text(barrierLabel).
						Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				})
				renderOrchPopoverRemoveButton(state, o, tok, blkID, barrierLabel, available(), act)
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
				bTitle = i18n.Text("composerOrchBatchDefaultLabel", nil)
			}
			frac := formatBatchFraction(bp)
			iconInk := bTone.Text
			if silent {
				iconInk = tok.Text.Muted
			}
			sysTag := i18n.Text("composerOrchSystemBadge", nil)
			row := ui.Row().
				Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(5, 7), s.Radius(tok.Radius.Control), s.Gap(7), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.Transparent)).
				Label(bTitle + " · " + frac + " · " + sysTag).Disabled(true)
			row.Children(func() {
				ui.Icon(bIcon).Style(s.Width(12), s.Height(12), s.TextColor(iconInk), s.NoShrink(true)).AccessHidden(true)
				ui.Text(bTitle).
					Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				ui.Text(frac).
					Style(s.FontSize(tok.Typography.Micro), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(iconInk), s.SingleLine(true), s.NoShrink(true))
				ui.Icon(icons.Lock()).Style(s.Width(10), s.Height(10), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
			})
			continue
		}
		if isCallback {
			cbTitle := blk.ShortLabel(26)
			cbBadge := i18n.Text("composerOrchCallbackBadge", nil)
			row := ui.Row().
				Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(5, 7), s.Radius(tok.Radius.Control), s.Gap(7), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.Transparent)).
				Label(cbBadge + " · " + cbTitle).Disabled(true)
			row.Children(func() {
				ui.Icon(icons.Bot()).Style(s.Width(12), s.Height(12), s.TextColor(tok.Status.Info.Text), s.NoShrink(true)).AccessHidden(true)
				ui.Text(cbTitle).
					Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				ui.Text(cbBadge).
					Style(s.FontSize(tok.Typography.Micro), s.FontWeight(600), s.TextColor(tok.Status.Info.Text), s.SingleLine(true), s.NoShrink(true))
				ui.Icon(icons.Lock()).Style(s.Width(10), s.Height(10), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
			})
			continue
		}

		shortText := blk.ShortLabel(28)
		rowLabel := fmt.Sprintf("#%d %s", curTurnIdx, shortText)
		rowDisabled := o.disabled || o.readOnly || isCheckedOut
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4)).Children(func() {
			row := ui.CheckboxBase(ui.NewSignal(checked)).
				Style(s.Grow(1), s.MinWidth(0), s.Padding(5, 7), s.Radius(tok.Radius.Control), s.Gap(7), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.Transparent)).
				Label(rowLabel).Disabled(rowDisabled).
				KeepFocus()
			if checked {
				row.Style(s.Background(tok.Selection.SurfaceHover)).Style(s.BorderWidth(1), s.BorderColor(tok.Selection.Border))
			} else if !isCheckedOut {
				row.Style(s.Hover(s.Background(neutralFace(tok, tok.Surface.Hover))))
			}
			if row.Focused() {
				row.Style(s.BorderWidth(1), s.BorderColor(tok.Focus.Ring))
			}

			oledControl(tok, row, false, false)
			row.Children(func() {
				renderComposerScopeCheckBox(row, tok, checked, rowDisabled, o.reduced)

				ui.Textf("#%d", curTurnIdx).Style(s.FontSize(tok.Typography.Micro), s.FontWeight(700), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.NoShrink(true))
				ui.Text(shortText).
					Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Primary), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))

				atts := blockAttachmentCount(blk)
				ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
					ui.Text(i18n.Text("composerOrchMsgCount", map[string]any{"count": len(blk.Messages)})).
						Style(s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
					if atts > 0 {
						ui.Text("·").Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted), s.SingleLine(true))
						ui.Row().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
							ui.Icon(icons.Paperclip()).Style(s.Width(10), s.Height(10), s.TextColor(tok.Text.Muted)).AccessHidden(true)
							ui.Textf("%d", atts).Style(s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
						})
					}
				})
			})
			rowBlocked := mount.GuardTargetRelease(row, nil, func() func() bool {
				return func() bool {
					return state.canInteract != nil && state.canInteract() && available() && act() &&
						state.orch.orchestration.IndexOf(blkID) >= 0 && !state.orch.orchestration.IsCheckedOut(blkID)
				}
			})
			row.OnClick(func() {
				if rowBlocked() || state.canInteract == nil || !state.canInteract() || !available() || !act() ||
					state.orch.orchestration.IndexOf(blkID) < 0 || state.orch.orchestration.IsCheckedOut(blkID) {
					return
				}
				if state.orch.orchSelectedIDs[blkID] {
					delete(state.orch.orchSelectedIDs, blkID)
				} else {
					state.orch.orchSelectedIDs[blkID] = true
				}
				state.queueChanged()
			})

			renderOrchPopoverRemoveButton(state, o, tok, blkID, rowLabel, available() && !isCheckedOut, act)
		})
	}

	renderOrchOverviewActions(state, o, tok, selectedCount, userBlockCount, available, act)
}

func renderOrchOverviewActions(state *State, o resolvedOptions, tok theme.Tokens, selectedCount, userBlockCount int, available, act func() bool) {
	divider.Divider(divider.Options{Decorative: true}).Style(s.Margin(2, 0))
	actionsDisabled := o.disabled || o.readOnly
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
		clr := button.Button(i18n.Text("composerOrchClearAll", nil), button.Options{
			Style: button.Style{
				Size:    button.Compact,
				Variant: button.Danger,
			},
		}).Disabled(actionsDisabled || userBlockCount == 0).KeepFocus()
		mount.BindGuardedClick(clr, func() bool {
			return state.canInteract != nil && state.canInteract() && available() && act() && userBlockCount > 0
		}, func() {
			state.ClearUserOrchestration()
			if o.Orchestration.OnChange != nil {
				o.Orchestration.OnChange()
			}
		})

		mergeBtn := button.Button(i18n.Text("composerOrchMergeSelected", nil), button.Options{
			Style: button.Style{
				Size:    button.Compact,
				Variant: button.Primary,
			},
		}).Disabled(actionsDisabled || selectedCount < 2).KeepFocus()
		mount.BindGuardedClick(mergeBtn, func() bool {
			return state.canInteract != nil && state.canInteract() && available() && act()
		}, func() {
			var ids []string
			for _, blk := range state.orch.orchestration.Blocks {
				if state.orch.orchSelectedIDs[blk.ID] {
					ids = append(ids, blk.ID)
				}
			}
			if len(ids) < 2 {
				return
			}
			if state.MergeBlockRange(ids) {
				state.orch.orchMoreOpen = false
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

	state *State,
	o resolvedOptions,
	tok theme.Tokens,
	blkID string,
	itemLabel string,
	enabled bool,
	act func() bool,
) {
	rmLabel := i18n.Text("composerOrchRemoveItem", map[string]any{"label": itemLabel})

	btn := button.IconButton(rmLabel, icons.X(), button.Style{
		Size:    button.Mini,
		Variant: button.Quiet,
	}).Disabled(!enabled).KeepFocus()
	ink := tok.Text.Muted
	if !enabled {
		btn.Style(ui.LiveOpacity(.4))
	} else {
		btn.Style(s.Cursor(s.CursorPointer))
		btn.Style(s.Hover(s.Background(neutralFace(tok, tok.Status.Danger.SurfaceHover)), s.TextColor(tok.Status.Danger.Text)))
	}
	oledControl(tok, btn, false, false)
	btn.Style(s.TextColor(ink))
	if enabled {
		rmBlocked := mount.GuardTargetRelease(btn, nil, func() func() bool {
			var qVer uint64
			if state.queueChanges != nil {
				qVer = state.queueChanges.Peek()
			}
			return func() bool {
				if state.canInteract == nil || !state.canInteract() || !act() {
					return false
				}
				if state.queueChanges != nil && state.queueChanges.Peek() != qVer {
					return false
				}
				return state.orch.orchestration.IndexOf(blkID) >= 0 && !state.orch.orchestration.IsCheckedOut(blkID)
			}
		})
		btn.OnClick(func() {
			if rmBlocked() || state.canInteract == nil || !state.canInteract() || !act() || state.orch.orchestration.IsCheckedOut(blkID) {
				return
			}
			if _, ok := state.RemoveBlock(blkID); ok {
				delete(state.orch.orchSelectedIDs, blkID)
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			}
		})
	}
}
