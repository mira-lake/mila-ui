package composer

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const orchPopoverWidth float32 = 320

func renderOrchMoreButton(state *State, o resolvedOptions, tokens ui.Reader[*theme.Tokens], tok theme.Tokens, open *ui.Signal[bool], hiddenCount prop.Text) {
	c := ui.Current()
	if o.disabled || o.readOnly {
		state.orch.closeOverview()
		state.orch.orchSelectedIDs = nil
	}

	tip := composerText("composerOrchMore", nil)
	btn := orchRailAction(tip, hiddenCount, icons.Ellipsis(), button.Style{
		Size:    button.Compact,
		Variant: button.Neutral,
	}).Disabled(o.disabled || o.readOnly).HasPopup(ui.PopupDialog).Expanded(open)
	var escape mount.EscapePress
	escape.Trigger(btn, open.Peek)
	if !o.disabled && !o.readOnly {
		composerface.BindOLEDFocus(tokens, btn)
		btn.Style(s.BorderWidth(1), s.Dynamic(func() s.Attr {
			cur := tokens.Get()
			isOpen := open.Get()
			if isOpen {
				return s.Of(s.Background(cur.Selection.Surface), s.BorderColor(cur.Selection.Border), cur.CompactControlStyle(true, true))
			}
			return s.Of(s.Background(cur.Action.Secondary), s.BorderColor(cur.Border.Control),
				s.Hover(s.Background(neutralFace(*cur, cur.Surface.Hover)), s.BorderColor(cur.Border.Strong)),
				cur.CompactControlStyle(true, false))
		}))
	}
	gate := overlay.TrackAvailability(btn, nil, nil)
	available := func() bool {
		return !o.disabled && !o.readOnly && btn.Valid() && !gate.Peek().Hidden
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
		NoScroll:  true,
		Padding:   10,
		Gap:       6,
		Configure: func(panel ui.Element) {
			escape.Panel(panel)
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
	initial := 0
	for _, blk := range state.orch.orchestration.Blocks {
		if state.orch.orchSelectedIDs[blk.ID] && !state.orch.orchestration.IsCheckedOut(blk.ID) {
			initial++
		}
	}

	selectedCount := ui.NewSignal(initial)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
		ui.Text(composerText("composerOrchOverviewTitle", nil)).
			Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Muted), s.SingleLine(true))
		ui.Text(func() string {
			return i18n.Text("composerOrchSelectedCount", map[string]any{"count": selectedCount.Get()})
		}).
			Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(tok.Action.InlineText), s.SingleLine(true))
	})

	userBlockCount := 0
	ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.MaxHeight(158), s.PaddingEnd(12), s.Gap(6)).TrackScroll(state.orch.overviewScroll).Children(func() {
		userBlockCount = renderOrchOverviewRows(state, o, tok, selectedCount, available, act)
	})
	renderOrchOverviewActions(state, o, tok, selectedCount, userBlockCount, available, act)
}

func renderOrchOverviewRows(state *State, o resolvedOptions, tok theme.Tokens, selectedCount *ui.Signal[int], available, act func() bool) int {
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

		if isBarrier {
			barrierLabel := orchBarrierLabel(blk.Label)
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
			bTitle := orchLabel(blk.ShortLabel(24), "composerOrchBatchDefaultLabel")
			frac := formatBatchFraction(bp)
			iconInk := bTone.Text
			if silent {
				iconInk = tok.Text.Muted
			}
			sysTag := composerText("composerOrchSystemBadge", nil)
			row := ui.Row().
				Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(5, 7), s.Radius(tok.Radius.Control), s.Gap(7), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.Transparent)).
				Label(composerDetail(composerDetail(bTitle, prop.Str(frac)), sysTag)).Disabled(true)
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
			cbBadge := composerText("composerOrchCallbackBadge", nil)
			row := ui.Row().
				Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(5, 7), s.Radius(tok.Radius.Control), s.Gap(7), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.Transparent)).
				Label(composerDetail(cbBadge, prop.Str(cbTitle))).Disabled(true)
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
		checked := ui.NewSignal(!isCheckedOut && state.orch.orchSelectedIDs[blkID])
		rowDisabled := o.disabled || o.readOnly || isCheckedOut
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4)).Children(func() {
			row := buildComposerScopeCheckRow(tok, checked, !isCheckedOut, rowDisabled, o.reduced, rowLabel, s.Grow(1), func() {
				ui.Textf("#%d", curTurnIdx).Style(s.FontSize(tok.Typography.Micro), s.FontWeight(700), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.NoShrink(true))
				ui.Text(shortText).
					Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Primary), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))

				atts := blockAttachmentCount(blk)
				ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
					ui.Text(composerText("composerOrchMsgCount", map[string]any{"count": len(blk.Messages)})).
						Style(s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
					if atts > 0 {
						ui.Text("·").Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted), s.SingleLine(true))
						ui.Row().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
							ui.Icon(icons.Paperclip()).Style(s.Width(10), s.Height(10), s.TextColor(tok.Text.Muted)).AccessHidden(true)
							ui.Textf("%d", atts).Style(s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
						})
					}
				})
			}).Disabled(rowDisabled).KeepFocus()
			rowBlocked := mount.GuardTargetRelease(row, func() func() bool {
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
				next := !checked.Peek()
				if next {
					state.orch.orchSelectedIDs[blkID] = true
					selectedCount.Set(selectedCount.Peek() + 1)
				} else {
					delete(state.orch.orchSelectedIDs, blkID)
					selectedCount.Set(selectedCount.Peek() - 1)
				}
				checked.Set(next)
			})

			renderOrchPopoverRemoveButton(state, o, tok, blkID, prop.Str(rowLabel), available() && !isCheckedOut, act)
		})
	}
	return userBlockCount
}

func renderOrchOverviewActions(state *State, o resolvedOptions, tok theme.Tokens, selectedCount ui.Reader[int], userBlockCount int, available, act func() bool) {
	divider.Divider(divider.Options{Decorative: true}).Style(s.Margin(2, 0))
	actionsDisabled := o.disabled || o.readOnly
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
		clr := button.Button(composerText("composerOrchClearAll", nil), button.Options{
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

		mergeBtn := button.Button(composerText("composerOrchMergeSelected", nil), button.Options{
			Style: button.Style{
				Size:    button.Compact,
				Variant: button.Primary,
			},
		}).Disabled(func() bool { return actionsDisabled || selectedCount.Get() < 2 }).KeepFocus()
		mount.BindGuardedClick(mergeBtn, func() bool {
			return state.canInteract != nil && state.canInteract() && available() && act()
		}, func() {
			var ids []string
			for _, blk := range state.orch.orchestration.Blocks {
				if state.orch.orchSelectedIDs[blk.ID] && !state.orch.orchestration.IsCheckedOut(blk.ID) {
					ids = append(ids, blk.ID)
				}
			}
			if len(ids) < 2 {
				return
			}
			if state.MergeBlockRange(ids) {
				state.orch.closeOverview()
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
	itemLabel func() string,
	enabled bool,
	act func() bool,
) {
	rmLabel := func() string { return i18n.Text("composerOrchRemoveItem", map[string]any{"label": itemLabel()}) }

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
		rmBlocked := mount.GuardTargetRelease(btn, func() func() bool {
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
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			}
		})
	}
}
