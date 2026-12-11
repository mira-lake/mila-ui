package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ToolCallHeader builds the shared single-line tool heading for hosts that
// compose their own body or adjacent action. A non-nil expanded value enables
// disclosure. The returned element can be bound for keyboard focus when
// OnOpenSummary, TrailingAction, and ResultMark are nil.
func ToolCallHeader(c *ui.Context, expanded *bool, o ToolCallOptions) ui.Element {
	openness := float32(-1)
	if expanded == nil {
		openness = 0
	}
	box, _, _ := toolCallHeader(c, ui.Element{}, ui.Element{}, expanded, o, openness, toolHeadLayout{}, theme.TokensOf(c), toolCallMotion{})
	return box
}

type toolHeadLayout struct {
	mode         cardcore.HeadMode
	suppressBusy bool
	failureText  string
	filters      func()
}

type metadataWidthState struct {
	width float32
	draw  func(*ui.Painter, ui.Rect)
}

type toolCallHeaderActionHost struct {
	core               cardcore.HeaderActionSlots
	disclosure         cardcore.DisclosureActions
	disclosureMirror   bool
	disclosureHandle   *ui.Handle
	disclosureToggleFn func()
	disclosureEscapeFn func()
	summaryHandle      *ui.Handle
	trailingHandle     *ui.Handle
	summaryFn          func()
	trailingFn         func()
}

func toolCallHeader(c *ui.Context, stateOwner, viewOwner ui.Element, expanded *bool, o ToolCallOptions, openness float32, layout toolHeadLayout, tok theme.Tokens, activity toolCallMotion) (ui.Element, ui.Element, func()) {
	activityOnParent := viewOwner != (ui.Element{})
	filters, failureText := layout.filters, layout.failureText
	hasDiffInput := o.DiffStats != nil && cardcore.HasDiffStats(o.DiffStats.Added, o.DiffStats.Deleted)
	hs := cardcore.ResolveHeaderState(cardcore.HeaderStateInput{
		Mode:             layout.mode,
		SuppressBusy:     layout.suppressBusy,
		Busy:             o.Busy,
		Attention:        o.Attention,
		SoftAttention:    o.SoftAttention,
		Failed:           o.Failed,
		Succeeded:        o.Succeeded,
		HideStatusText:   o.HideStatusText,
		HasExpanded:      expanded != nil,
		Expanded:         expanded != nil && *expanded,
		HasDetail:        o.Detail != nil,
		HasFilters:       filters != nil,
		HasStateOwner:    stateOwner != (ui.Element{}),
		HasOnOpenSummary: o.OnOpenSummary != nil,
		HasTrailing:      o.TrailingAction != nil && o.TrailingAction.OnClick != nil && o.TrailingAction.Icon != nil,
		HasResultMark:    o.ResultMark != nil,
		HasStatusIcon:    o.StatusIcon != nil,
		HasStatusColor:   o.StatusColor.A != 0,
		HasDiffStats:     hasDiffInput,
		Openness:         openness,
		Summary:          o.Summary,
		ExpandedSummary:  o.ExpandedSummary,
		Status:           o.Status,
		FailureText:      failureText,
	})
	box, face, head, actionHost := toolHeaderElements(c, stateOwner, expanded, hs.SplitLayer)
	if stateOwner == (ui.Element{}) {
		stateOwner = box
		activity = watchStandaloneHeader(c, box, o.ReduceMotion)
	}
	if actionHost == nil {
		actionHost = ui.Local(stateOwner, "tool-call-header-actions", func() toolCallHeaderActionHost { return toolCallHeaderActionHost{} })
	}
	headerUnavailable := stateOwner.IsDisabled() || box.IsDisabled() || head.IsDisabled() || c.WindowHidden()
	actionHost.disclosure.Refresh(expanded, hs.Disclose, headerUnavailable)
	if hs.Disclose {
		if actionHost.disclosureHandle == nil {
			actionHost.disclosureHandle = handlepool.Local(c, stateOwner, "disclosure-handle")
		}
		if actionHost.disclosureToggleFn == nil {
			actionHost.disclosureToggleFn = func() {
				if h := actionHost.disclosureHandle; h != nil {
					if el := c.Resolve(*h); !el.Valid() || el.IsDisabled() {
						return
					}
				}
				actionHost.disclosure.Toggle()
			}
		}
		if actionHost.disclosureEscapeFn == nil {
			actionHost.disclosureEscapeFn = func() {
				if h := actionHost.disclosureHandle; h != nil {
					if el := c.Resolve(*h); !el.Valid() || el.IsDisabled() {
						return
					}
				}
				if actionHost.disclosure.CloseEscape() {
					actionHost.disclosureHandle.Focus(c)
				}
			}
		}
		head.Bind(actionHost.disclosureHandle).OnClick(actionHost.disclosureToggleFn)
	}
	if viewOwner == (ui.Element{}) {
		viewOwner = box
	}
	instantMotion := activity.paused() || !viewOwner.InView()
	openness = configureHeaderDisclosure(head, expanded, openness, instantMotion, tok)
	statusLabel := o.Status
	if hs.NeedsUnknownStatus {
		statusLabel = status.SessionStatusText(c, status.SessionUnknown)
	}
	hovered := hs.Disclose && !head.IsDisabled() && (head.Hovered() || (filters == nil && box.Hovered()))
	head.Label(cardcore.FormatHeaderLabel(o.Name, hs.FullSummary, statusLabel, o.Elapsed))
	applyToolHeadRadius(head, face, layout.mode, openness, hs.ShowingDetail, tok.Radius.Card)
	face.FillWidth().MinWidth(0).MinHeight(30).Padding(4, 8).PaddingStart(10).Gap(6).AlignItems(ui.Center)
	if tok.Traits.StrokeElevation && hs.Disclose {
		// Mark the active heading, including when its card encloses an open detail.
		// A short leading stroke stays distinct from the perimeter of the whole card.
		head.FocusRing(false)
		if hovered || head.FocusVisible() {
			ink, width := tok.Border.Strong, theme.BorderWidthBase
			if head.FocusVisible() {
				ink, width = tok.Focus.Ring, max(theme.BorderWidthStrong, tok.Focus.Width)
			}
			head.Children(func() {
				ui.Box(c.Key("heading-mark")).Absolute().Start(4).Top(5).Bottom(5).Width(width).
					Background(ink).Radius(tok.Radius.Micro).PassThrough().AccessHidden(true)
			})
		}
	} else if hovered {
		head.Background(tok.Surface.Hover)
	}
	retry := o.RetryField
	switch {
	case o.RecapBeam && hs.VisualBusy:
		toolCallRecapBeam(c, head, tok, activity)
	case retry && hs.VisualBusy:
		button.RetryFieldWithMotion(c, head, o.ReduceMotion)
	case o.CompactionField && !retry:
		button.SummaryFieldWithMotion(c, head, hs.VisualBusy, o.ReduceMotion)
	case hs.VisualBusy && hs.ShowingDetail && !o.ActivityMarkerOnly && !activityOnParent:
		toolCallActivity(c, head, tok, true, activity)
	}
	tone, iconInk, nameInk, chevronInk, summaryInk, busyInk := resolveToolHeaderColors(tok, &o, hovered, hs.ShowingDetail, hs.VisualBusy, retry)
	availW := resolveAvailableWidth(c, box)
	compactGroup := hs.IsGroup && cardcore.IsNarrowGroup(availW)
	var metadataState *metadataWidthState
	if o.HeaderMetadata != nil {
		metadataState = ui.Local(stateOwner, "metadata-width", func() metadataWidthState { return metadataWidthState{} })
	}
	var rowPlan cardcore.RowPlan
	if !hs.IsGroup && filters == nil {
		var reserved float32
		if metadataState != nil {
			reserved = metadataState.width
		}
		rowPlan = cachedToolCallRowPlan(c, stateOwner, tok, availW, o, hs.Summary, hs.ShowStatusPill, hs.HasDiffStats, hs.ShowFailure, failureText, reserved)
		face.Padding(rowPlan.PadTop, rowPlan.PadEnd).PaddingStart(rowPlan.PadStart).Gap(rowPlan.Gap)
	} else if compactGroup {
		face.Padding(4, 6).PaddingStart(8).Gap(4)
	}
	displayStatus := o.Status
	if !hs.IsGroup && filters == nil && rowPlan.DisplayStatus != "" {
		displayStatus = rowPlan.DisplayStatus
	}
	outcome := classifyToolCallOutcome(o, failureText, o.Busy)
	reduceMotion := motion.Reduced(c, o.ReduceMotion)
	iconHovered := !head.IsDisabled() && (head.Hovered() || box.Hovered())
	statusHandoff := ui.Local(stateOwner, "tool-call-status-handoff", func() toolCallStatusHandoff { return toolCallStatusHandoff{} })
	handoffActive, handoffProgress, completedNow, reclassified := statusHandoff.step(c, stateOwner, o.Busy, hs.VisualBusy, outcome, o.ResultMark != nil, instantMotion, busyInk)

	expandTrack := ui.Local(stateOwner, "tool-call-summary-expand", func() cardcore.SummaryExpandState { return cardcore.SummaryExpandState{} })
	expandSummaryChanged := expandTrack.Step(hs.ExpandedView, o.ExpandedSummary)
	suppressSummaryRoll := !completedNow || expandSummaryChanged

	var trailingOnClick func()
	if hs.HasTrailing {
		trailingOnClick = o.TrailingAction.OnClick
	}
	actionHost.core.Refresh(cardcore.HeaderActionAvailability{
		Unavailable:        headerUnavailable,
		InteractiveSummary: hs.InteractiveSummary,
		HasTrailing:        hs.HasTrailing,
	}, o.OnOpenSummary, trailingOnClick)
	if hs.InteractiveSummary && actionHost.summaryHandle == nil {
		actionHost.summaryHandle = handlepool.Local(c, stateOwner, "summary-handle")
	}
	if hs.HasTrailing && actionHost.trailingHandle == nil {
		actionHost.trailingHandle = handlepool.Local(c, stateOwner, "trailing-handle")
	}
	if hs.InteractiveSummary && actionHost.summaryFn == nil {
		actionHost.summaryFn = func() {
			if h := actionHost.summaryHandle; h != nil {
				if el := c.Resolve(*h); !el.Valid() || el.IsDisabled() {
					return
				}
			}
			actionHost.core.TriggerSummary()
		}
	}
	if hs.HasTrailing && actionHost.trailingFn == nil {
		actionHost.trailingFn = func() {
			if h := actionHost.trailingHandle; h != nil {
				if el := c.Resolve(*h); !el.Valid() || el.IsDisabled() {
					return
				}
			}
			actionHost.core.TriggerTrailing()
		}
	}

	summaryRollInk := summaryInk
	if hs.InteractiveSummary {
		summaryRollInk = tok.Action.InlineText
	}
	summaryRollState := ui.Local(stateOwner, "tool-call-summary-roll", func() motion.TextSwapState { return motion.TextSwapState{} })
	var summaryRoll motion.TextSwapFrame
	if !hs.IsGroup && filters == nil {
		summaryRoll = summaryRollState.Step(c, stateOwner, "summary-roll", hs.Summary, motion.TextSwapStepOptions{
			Color:        summaryRollInk,
			Visible:      hs.Summary != "",
			Suppress:     suppressSummaryRoll,
			Cancel:       instantMotion || o.Busy || expandSummaryChanged || reclassified,
			ReduceMotion: reduceMotion,
		})
	}
	statusRollState := ui.Local(stateOwner, "tool-call-status-roll", func() motion.TextSwapState { return motion.TextSwapState{} })
	statusRoll := statusRollState.Step(c, stateOwner, "status-roll", displayStatus, motion.TextSwapStepOptions{
		Color:                tone.Text,
		Visible:              hs.ShowStatusPill,
		Suppress:             !completedNow,
		AllowEnterFromHidden: completedNow,
		Cancel:               instantMotion || o.Busy || reclassified,
		ReduceMotion:         reduceMotion,
	})

	face.Children(func() {
		nameWidth := o.NameWidth
		if !cardcore.IsValidWidth(nameWidth) {
			nameWidth = cardcore.DefaultNameWidth
		}
		if !hs.IsGroup && filters == nil && rowPlan.HideName && o.Name != "" {
			iconWrap := ui.Box(c.Key("tool-icon-tip")).Size(14, 14).IgnoreInput(hs.SplitLayer).Shrink(0).Center().Tooltip(o.Name)
			iconWrap.Children(func() {
				renderToolCallIcon(c, stateOwner, o.Icon, iconInk, hs.VisualBusy, iconHovered, hs.SplitLayer, instantMotion, activity)
			})
		} else {
			renderToolCallIcon(c, stateOwner, o.Icon, iconInk, hs.VisualBusy, iconHovered, hs.SplitLayer, instantMotion, activity)
		}
		var name ui.Element
		if hs.IsGroup || filters != nil || !rowPlan.HideName {
			name = ui.Text(c, o.Name).IgnoreInput(hs.SplitLayer).FontSize(tok.Typography.Label).FontWeight(600).TextColor(nameInk).
				MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Name)
			if !hs.IsGroup && filters == nil {
				switch {
				case rowPlan.NameShrink:
					name.Shrink(1).MaxWidth(rowPlan.NameMaxWidth)
				case rowPlan.NameWidth > 0:
					name.Width(rowPlan.NameWidth).Shrink(0)
				default:
					name.Width(nameWidth).MaxWidthPercent(30)
				}
			} else {
				name.Width(nameWidth).MaxWidthPercent(30)
			}
		}
		renderToolHeaderSummary(c, face, name, o, tok, layout, rowPlan, hs, summaryInk, summaryRoll, compactGroup, actionHost)
		if hs.ShowStatusPill {
			pillPadX := float32(6)
			if !hs.IsGroup && filters == nil && rowPlan.PillPadX > 0 {
				pillPadX = rowPlan.PillPadX
			}
			pill := ui.Row(c.Key("status-pill")).IgnoreInput(hs.SplitLayer).Padding(1, pillPadX).Shrink(0)
			tok.ApplyToneSurface(pill, tone, false)
			if tok.Traits.FlatRestingSurfaces {
				pill.Background(tok.Surface.Canvas)
			}
			if hs.IsGroup || filters != nil {
				pill.MaxWidthPercent(28).MinWidth(0)
			} else if rowPlan.StatusMaxWidth > 0 {
				pill.MaxWidth(rowPlan.StatusMaxWidth).MinWidth(0)
			}
			pill.AlignItems(ui.Center).Tooltip(o.Status).Children(func() {
				renderToolCallRollText(c.Key("status-roll"), statusRoll, displayStatus, tone.Text, false, "", func(text string, col ui.Color, ghost bool) ui.Element {
					return ui.Text(c, text).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(col).MinWidth(0).SingleLine().Ellipsis("…")
				})
			})
		}
		if o.Elapsed != "" {
			// Reserve space for typical sub-minute clocks ("12.8 s") on wide
			// rows while releasing extra blank padding on narrow rows.
			elapsedMin := cardcore.MinElapsedReserve
			if !hs.IsGroup && filters == nil {
				elapsedMin = rowPlan.ElapsedMinWidth
			}
			elapsedText := ui.Text(c, o.Elapsed).IgnoreInput(hs.SplitLayer).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Muted).
				TextAlign(ui.End).SingleLine().Ellipsis("…").Tooltip(o.Elapsed).Shrink(0)
			if elapsedMin > 0 {
				elapsedText.MinWidth(elapsedMin).MaxWidthPercent(35)
			} else {
				elapsedText.MinWidth(0)
			}
		}
		if o.HeaderMetadata != nil {
			metadata := ui.Row(c.Key("metadata")).IgnoreInput(true).Shrink(0).Gap(4).AlignItems(ui.Center).Children(o.HeaderMetadata)
			if metadataState.draw == nil {
				services := c.Services()
				mw := metadataState
				mw.draw = func(_ *ui.Painter, r ui.Rect) {
					w := cardcore.CeilNonNegWidth(r.W)
					if w != mw.width {
						mw.width = w
						services.Invalidate()
					}
				}
			}
			metadata.Draw(metadataState.draw)
		}
		renderToolHeaderStatusSlot(
			c, stateOwner, box, head, o, tok, tone, statusHandoff,
			statusLabel, failureText, busyInk, handoffProgress,
			hs, handoffActive, instantMotion, reduceMotion, actionHost,
		)
		if hs.Disclose {
			useDown, angle := cardcore.DisclosureChevron(openness)
			arrow := icons.ChevronRight()
			if useDown {
				arrow = icons.ChevronDown()
			}
			ui.Icon(c, arrow).IgnoreInput(hs.SplitLayer).Size(13, 13).Shrink(0).TextColor(chevronInk).Rotate(angle).AccessHidden(true)
		} else {
			ui.Box(c).Size(13, 13).Shrink(0).AccessHidden(true)
		}
	})
	return box, head, actionHost.disclosureEscapeFn
}

func resolveToolHeaderColors(tok theme.Tokens, o *ToolCallOptions, hovered, showingDetail, visualBusy, retry bool) (tone theme.Tone, iconInk, nameInk, chevronInk, summaryInk, busyInk ui.Color) {
	if o.IconColor.A == 0 && o.IconTone != ToolIconNeutral {
		o.IconColor = toolIconTint(tok, o.IconTone, o.IconTint)
	}
	pres := cardcore.ResolveHeaderPresentation(cardcore.HeaderPresentationInput{
		Failed:         o.Failed,
		Attention:      o.Attention,
		HasStatusColor: o.StatusColor.A != 0,
		HasIconColor:   o.IconColor.A != 0,
		BusyIconAccent: o.BusyIconAccent,
		Hovered:        hovered,
		ShowingDetail:  showingDetail,
		VisualBusy:     visualBusy,
		Retry:          retry,
	})
	switch pres.Tone {
	case cardcore.HeaderToneDanger:
		tone = tok.Status.Danger
	case cardcore.HeaderToneWarning:
		tone = tok.Status.Warning
	case cardcore.HeaderToneCustom:
		tone = tok.ToneFromSeed(o.StatusColor)
	default:
		tone = tok.Status.Neutral
	}
	nameInk, chevronInk = tok.Text.Secondary, tok.Text.Muted
	if pres.ActiveCopy {
		nameInk, chevronInk = tok.Text.Primary, tok.Text.Secondary
	}
	switch pres.IconInk {
	case cardcore.IconInkActive:
		iconInk = tok.Text.Secondary
	case cardcore.IconInkCustom:
		iconInk = o.IconColor
	case cardcore.IconInkCustomMixed:
		iconInk = o.IconColor.Mix(tok.Text.Primary, .14)
	case cardcore.IconInkWarning:
		iconInk = tok.Status.Warning.Mark
	case cardcore.IconInkDanger:
		iconInk = tok.Status.Danger.Mark
	case cardcore.IconInkBusyInfo:
		iconInk = tok.Status.Info.Mark
	default:
		iconInk = tok.Text.Tertiary
	}
	summaryInk = tok.Text.Tertiary
	busyInk = tok.Status.Info.Mark
	if pres.RetryBusyInk {
		busyInk = tok.Text.Muted
	}
	return tone, iconInk, nameInk, chevronInk, summaryInk, busyInk
}

func renderToolHeaderSummary(
	c *ui.Context,
	face, name ui.Element,
	o ToolCallOptions,
	tok theme.Tokens,
	layout toolHeadLayout,
	rowPlan cardcore.RowPlan,
	hs cardcore.HeaderState,
	summaryInk ui.Color,
	summaryRoll motion.TextSwapFrame,
	compactGroup bool,
	actionHost *toolCallHeaderActionHost,
) {
	if hs.IsGroup || layout.filters != nil {
		renderToolGroupSummary(c, face, name, o, tok, layout, hs.Summary, hs.FullSummary, hs.ShowFailure, compactGroup, hs.SplitLayer)
		return
	}
	if rowPlan.HideSummary {
		// Summary has zero remaining budget; omit the slot to avoid a
		// phantom inter-item gap while head.Label retains full summary.
		return
	}
	if !hs.InteractiveSummary && !hs.HasDiffStats && !hs.ShowFailure {
		renderToolCallRollText(c.Key("summary-roll"), summaryRoll, hs.Summary, summaryInk, true, hs.Summary, func(text string, ink ui.Color, ghost bool) ui.Element {
			return ui.Text(c, text).IgnoreInput(hs.SplitLayer).FontSize(tok.Typography.Caption).TextColor(ink).MinWidth(0).SingleLine().Ellipsis("…")
		}).IgnoreInput(hs.SplitLayer)
		return
	}
	summaryRow := ui.Row(c.Key("summary-row")).Basis(0).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center)
	if hs.SplitLayer {
		summaryRow.HitTest(filterStripHitTest)
	}
	if !hs.InteractiveSummary {
		tip := hs.Summary
		if hs.ShowFailure {
			tip = hs.FullSummary
		}
		summaryRow.Tooltip(tip)
	}
	dangerInk := tok.Status.Danger.Text
	summaryRow.Children(func() {
		if hs.Summary != "" {
			if hs.InteractiveSummary {
				renderSummaryLink(c, o, tok, hs.Summary, summaryRoll, actionHost)
			} else {
				renderToolCallRollText(c.Key("summary-roll"), summaryRoll, hs.Summary, summaryInk, false, "", func(text string, col ui.Color, ghost bool) ui.Element {
					return ui.Text(c, text).IgnoreInput(hs.SplitLayer).FontSize(tok.Typography.Caption).TextColor(col).MinWidth(0).SingleLine().Ellipsis("…")
				}).IgnoreInput(hs.SplitLayer)
			}
		}
		if hs.HasDiffStats {
			renderDiffStats(c, rowPlan.DiffAddedText, rowPlan.DiffDeletedText, tok, hs.SplitLayer)
		}
		if hs.ShowFailure {
			if hs.Summary != "" || hs.HasDiffStats {
				ui.Text(c, "·").IgnoreInput(hs.SplitLayer).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Shrink(0)
			}
			ui.Text(c, layout.failureText).IgnoreInput(hs.SplitLayer).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(dangerInk).Shrink(0).SingleLine()
		}
	})
}

func renderToolHeaderStatusSlot(
	c *ui.Context,
	stateOwner, box, head ui.Element,
	o ToolCallOptions,
	tok theme.Tokens,
	tone theme.Tone,
	statusHandoff *toolCallStatusHandoff,
	statusLabel, failureText string,
	busyInk ui.Color,
	handoffProgress float32,
	hs cardcore.HeaderState,
	handoffActive, instantMotion, reduceMotion bool,
	actionHost *toolCallHeaderActionHost,
) {
	renderSettledMark := func() { renderToolSettledMark(c, o, tok, tone, hs.Success, failureText) }

	slot := ui.Box(c.Key("status-slot")).Size(16, 16).Shrink(0).Center()
	if hs.HasTrailing {
		if hs.SplitLayer {
			slot.HitTest(filterStripHitTest)
		}
	} else {
		slot.IgnoreInput(hs.SplitLayer).AccessHidden(true).Tooltip(statusLabel)
	}
	slot.Children(func() {
		var reveal float32
		if hs.HasTrailing {
			a := o.TrailingAction
			tip := a.Tooltip
			if tip == "" {
				tip = a.Label
			}
			// Keep the glyph legible inside the 22-DIP target over the status slot.
			act := button.IconButton(c.Key("trailing-action"), tip, a.Icon, button.Style{
				Variant: button.Quiet, Size: button.Small, ReduceMotion: reduceMotion,
			}).Absolute().Top(-3).Start(-3).Size(22, 22).ZIndex(1).
				Cursor(ui.CursorPointer).Label(a.Label).FocusRingOffset(-1).
				Bind(actionHost.trailingHandle).OnClick(actionHost.trailingFn)
			if a.Description != "" {
				act.Description(a.Description)
			}

			actActive := !act.IsDisabled() && (act.Hovered() || act.Focused() || act.Pressed())
			rowHovered := !box.IsDisabled() && (head.Hovered() || box.Hovered())
			wantReveal := rowHovered || head.FocusVisible() || actActive
			revSt := ui.Local(stateOwner, "tool-call-trailing-reveal", func() cardcore.TrailingRevealState { return cardcore.TrailingRevealState{} })
			target, jump := revSt.Step(wantReveal, instantMotion, reduceMotion)
			if jump {
				reveal = stateOwner.Jump("trailing-reveal", target)
			} else {
				reveal = stateOwner.AnimateTo("trailing-reveal", target, toolCallHoverMotion)
			}

			if !act.IsDisabled() {
				switch {
				case act.FocusVisible():
					act.TextColor(tok.Text.Primary)
				case !act.Hovered() && !act.Pressed():
					act.TextColor(tok.Text.Secondary)
				}
			}
			act.Opacity(reveal)
		}

		markLayer := ui.Box(c.Key("status-mark-layer")).Absolute().Top(0).Start(0).Size(16, 16).Center().
			IgnoreInput(true).AccessHidden(true)
		if hs.HasTrailing && reveal > 0 {
			markOpacity, markScale := cardcore.MarkLayerTransform(reveal)
			markLayer.Opacity(markOpacity).Scale(markScale, markScale)
		}
		markLayer.Children(func() {
			if hs.VisualBusy {
				spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: busyInk, ReduceMotion: reduceMotion}).AccessHidden(true)
				return
			}
			renderToolCallStatusSlot(c, statusHandoff, handoffActive, handoffProgress, tok, renderSettledMark)
		})
	})
}

func applyToolHeadRadius(head, face ui.Element, mode cardcore.HeadMode, openness float32, showingDetail bool, cardRadius float32) {
	r := theme.NestedRadius(cardRadius, theme.BorderWidthBase)
	tl, tr, br, bl := r, r, r, r
	if cardcore.SquareHeadBottomCorners(mode, openness, showingDetail) {
		bl, br = 0, 0
	}
	head.Radius(tl, tr, br, bl)
	face.Radius(tl, tr, br, bl)
}

func renderToolSettledMark(c *ui.Context, o ToolCallOptions, tok theme.Tokens, tone theme.Tone, success bool, failureText string) {
	kind := cardcore.ResolveSettledMark(
		success,
		o.ResultMark != nil,
		o.StatusIcon != nil,
		o.Failed,
		o.Attention,
		o.SoftAttention,
		failureText != "",
		o.StatusColor.A != 0,
		o.Status != "",
	)
	switch kind {
	case cardcore.SettledMarkResult:
		o.ResultMark()
	case cardcore.SettledMarkStatusIcon:
		ui.Icon(c, o.StatusIcon).Size(13, 13).TextColor(tone.Mark).AccessHidden(true)
	case cardcore.SettledMarkSoftAttentionDot:
		// Subdued amber indicator dot for deferrable/optional questions
		// without escalating the card surface or status pill to warning.
		ui.Box(c).Size(7, 7).Radius(theme.RadiusPill).Background(tok.Status.Warning.Mark.Mix(tok.Text.Muted, .32))
	case cardcore.SettledMarkStatusColorDot:
		ui.Box(c).Size(7, 7).Radius(theme.RadiusPill).Background(tone.Mark)
	case cardcore.SettledMarkUnknownIcon:
		ui.Icon(c, icons.CircleDashed()).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
	case cardcore.SettledMarkSessionWaiting:
		status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionWaiting, Label: o.Status}).AccessHidden(true)
	case cardcore.SettledMarkSessionError:
		status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionError, Label: o.Status}).AccessHidden(true)
	default:
		status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionIdle, Label: o.Status}).AccessHidden(true)
	}
}

func renderSummaryLink(c *ui.Context, o ToolCallOptions, tok theme.Tokens, summary string, summaryRoll motion.TextSwapFrame, actionHost *toolCallHeaderActionHost) {
	summaryLabel := o.OpenSummaryLabel
	if summaryLabel == "" {
		summaryLabel = summary
	}
	// The summary target is a disclosure surface with selectable text layered beside it.
	btn := ui.ButtonBase(c.Key("summary-target")).MinWidth(0).Shrink(1).MinHeight(20).Padding(0).
		AlignItems(ui.Center).Radius(tok.Radius.Small).Cursor(ui.CursorPointer).
		Label(summaryLabel).Tooltip(summaryLabel).Bind(actionHost.summaryHandle).OnClick(actionHost.summaryFn)
	tok.ConfigureFocusRing(btn, false).FocusRingOffset(1)
	ink := tok.Action.InlineText
	if btn.Pressed() || btn.Hovered() || btn.FocusVisible() {
		ink = tok.Action.InlineHover
	}
	btn.Children(func() {
		renderToolCallRollText(c.Key("summary-roll"), summaryRoll, summary, ink, false, "", func(text string, col ui.Color, ghost bool) ui.Element {
			txt := ui.Text(c, text).FontSize(tok.Typography.Caption).TextColor(col).MinWidth(0).SingleLine().Ellipsis("…")
			if !ghost && (btn.Hovered() || btn.FocusVisible()) {
				txt.Underline()
			}
			return txt
		})
	})
}

func renderDiffStats(c *ui.Context, addedText, deletedText string, tok theme.Tokens, splitLayer bool) {
	ui.Row(c.Key("diff-stats")).IgnoreInput(splitLayer).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
		if addedText != "" {
			ui.Text(c, addedText).FontSize(tok.Typography.Caption).FontWeight(500).FontFeatures("tnum").
				TextColor(tok.Diff.AddedText).Shrink(0).SingleLine()
		}
		if deletedText != "" {
			ui.Text(c, deletedText).FontSize(tok.Typography.Caption).FontWeight(500).FontFeatures("tnum").
				TextColor(tok.Diff.DeletedText).Shrink(0).SingleLine()
		}
	})
}

func renderToolGroupSummary(c *ui.Context, face, name ui.Element, o ToolCallOptions, tok theme.Tokens, layout toolHeadLayout, summary, fullSummary string, showFailure, compactGroup, splitLayer bool) {
	filters, failureText := layout.filters, layout.failureText
	metrics := cardcore.ResolveGroupSummaryMetrics(filters != nil, showFailure, compactGroup)
	if metrics.OverrideFacePad {
		face.Padding(0, metrics.PadEnd).PaddingStart(metrics.PadStart)
	}
	measuredName := toolGroupNameWidth(c, name, tok, o.Name)
	if cardcore.IsValidWidth(o.NameWidth) {
		measuredName = min(o.NameWidth, measuredName)
	}
	name.Width(measuredName).MaxWidthPercent(metrics.MaxNamePct)
	if summary != "" || showFailure {
		tip := summary
		if showFailure {
			tip = fullSummary
		}
		count := ui.Row(c.Key("group-count")).IgnoreInput(splitLayer).Padding(1.5, 6).Radius(tok.Radius.Small).Background(tok.Surface.Inset)
		if tok.Traits.StrokeElevation {
			count.Border(theme.BorderWidthBase, tok.Border.Subtle)
		}
		count.MaxWidthPercent(metrics.CountMaxPct).MinWidth(0).Gap(4).AlignItems(ui.Center).Tooltip(tip).Children(func() {
			if summary != "" {
				ui.Text(c, summary).FontSize(tok.Typography.Micro).FontWeight(500).FontFeatures("tnum").TextColor(tok.Text.Tertiary).MinWidth(0).SingleLine().Ellipsis("…")
			}
			if showFailure {
				if summary != "" {
					ui.Text(c, "·").FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).Shrink(0)
				}
				ui.Text(c, failureText).FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").TextColor(tok.Status.Danger.Text).Shrink(0).SingleLine()
			}
		})
	}
	if filters != nil {
		filters()
	} else {
		ui.Spacer(c)
	}
}

func toolHeaderElements(c *ui.Context, stateOwner ui.Element, expanded *bool, splitLayer bool) (box, face, head ui.Element, actionHost *toolCallHeaderActionHost) {
	if stateOwner != (ui.Element{}) {
		actionHost = ui.Local(stateOwner, "tool-call-header-actions", func() toolCallHeaderActionHost { return toolCallHeaderActionHost{} })
	}
	if splitLayer {
		// Interactive children (group filters or clickable summary target) and the
		// disclosure are keyboard siblings. Passive header text and spare space
		// pass through to the full-row disclosure underneath.
		box = ui.Grid(c).Columns(1).FillWidth().MinWidth(0)
		if actionHost == nil {
			actionHost = ui.Local(box, "tool-call-header-actions", func() toolCallHeaderActionHost { return toolCallHeaderActionHost{} })
		}
		box.Children(func() {
			if expanded != nil {
				// Bind CollapsibleBase to a per-frame mirror synced from *expanded so
				// build-time toggleInput never mutates caller state before post-build
				// ancestor Disabled modifiers and live DisclosureActions validation run.
				actionHost.disclosureMirror = *expanded
				head = ui.CollapsibleBase(c.Key("disclose"), &actionHost.disclosureMirror).Trigger.ColumnStart(1).RowStart(1)
			} else {
				head = ui.Row(c.Key("disclose")).ColumnStart(1).RowStart(1)
			}
			face = ui.Row(c.Key("content")).ColumnStart(1).RowStart(1).HitTest(filterStripHitTest)
		})
	} else if expanded != nil {
		var mirror *bool
		if actionHost != nil {
			actionHost.disclosureMirror = *expanded
			mirror = &actionHost.disclosureMirror
		} else {
			m := *expanded
			mirror = &m
		}
		head = ui.CollapsibleBase(c, mirror).Trigger
		face = head
		box = head
	} else {
		head = ui.Row(c)
		face = head
		box = head
	}
	return box, face, head, actionHost
}

func configureHeaderDisclosure(head ui.Element, expanded *bool, openness float32, instantMotion bool, tok theme.Tokens) float32 {
	if expanded != nil {
		openTarget := float32(0)
		if *expanded {
			openTarget = 1
		}
		head.Jump("open", openTarget)
		head.Cursor(ui.CursorPointer)
		tok.ConfigureFocusRing(head, false).FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
		if !instantMotion {
			head.Transition(ui.ElementTransition{Colors: true, Animation: &toolCallHoverMotion})
		}
	}
	// When the caller did not supply an external disclosure progress (e.g.
	// single ToolCall), animate only chevron rotation after the initial build so
	// resting cards never request extra frames.
	if openness < 0 {
		st := ui.Local(head, "chevron-motion", func() cardcore.ChevronMotionState { return cardcore.ChevronMotionState{} })
		target, jump := st.Step(expanded != nil && *expanded, instantMotion)
		if jump {
			openness = head.Jump("chevron", target)
		} else {
			openness = head.AnimateTo("chevron", target, toolCallChevronMotion)
		}
	}
	return openness
}
