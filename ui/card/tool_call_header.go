package card

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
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
	box, _ := toolCallHeader(c, ui.Element{}, ui.Element{}, expanded, o, openness, toolHeadLayout{}, theme.TokensOf(c), toolCallMotion{})
	return box
}

type toolCallActionRevealState struct {
	initialized bool
}

type toolHeadLayout struct {
	mode         toolHeadMode
	suppressBusy bool
	failureText  string
	filters      func()
}

func toolCallHeader(c *ui.Context, stateOwner, viewOwner ui.Element, expanded *bool, o ToolCallOptions, openness float32, layout toolHeadLayout, tok theme.Tokens, activity toolCallMotion) (ui.Element, ui.Element) {
	isGroup := layout.mode != toolHeadCall
	visualBusy := o.Busy && !layout.suppressBusy
	activityOnParent := viewOwner != (ui.Element{})
	filters, failureText := layout.filters, layout.failureText
	black := tok.Mode == theme.AppearanceBlack
	showingDetail := (expanded == nil && o.Detail != nil) || (expanded != nil && *expanded)
	tone := tok.Status.Neutral
	switch {
	case o.Failed:
		tone = tok.Status.Danger
	case o.Attention:
		tone = tok.Status.Warning
	case o.StatusColor.A != 0:
		tone = tok.ToneFromSeed(o.StatusColor)
	}
	useExternalOpenness := openness >= 0
	expandedView := (useExternalOpenness && openness > .5) || (!useExternalOpenness && showingDetail)
	summary := o.Summary
	if o.ExpandedSummary != "" && expandedView {
		summary = o.ExpandedSummary
	}
	interactiveSummary := !isGroup && filters == nil && o.OnOpenSummary != nil && summary != ""
	hasTrailing := !isGroup && filters == nil && o.TrailingAction != nil && o.TrailingAction.OnClick != nil && o.TrailingAction.Icon != nil
	disclose := expanded != nil
	// Inside ToolCall (stateOwner != zero) or whenever a standalone header uses
	// ResultMark, keep disclosable headers split-layered so adding OnOpenSummary
	// or TrailingAction mid-handoff never reparents status-slot or remounts
	// ResultMark. Plain standalone headers stay unsplit so callers can bind focus
	// directly to the returned trigger.
	splitLayer := filters != nil || (disclose && (stateOwner != (ui.Element{}) || interactiveSummary || hasTrailing || o.ResultMark != nil))
	box, face, head := toolHeaderElements(c, expanded, splitLayer)
	if stateOwner == (ui.Element{}) {
		stateOwner = box
		activity = watchStandaloneHeader(c, box, o.ReduceMotion)
	}
	if viewOwner == (ui.Element{}) {
		viewOwner = box
	}
	instantMotion := activity.paused() || !viewOwner.InView()
	openness = configureHeaderDisclosure(head, expanded, openness, instantMotion, tok)
	statusLabel := o.Status
	if statusLabel == "" && !visualBusy && !o.Attention && !o.SoftAttention && !o.Succeeded && !o.Failed && o.StatusIcon == nil && o.StatusColor.A == 0 {
		statusLabel = status.SessionStatusText(c, status.SessionUnknown)
	}
	hovered := disclose && !head.IsDisabled() && (head.Hovered() || (filters == nil && box.Hovered()))
	accessibleSummary := o.Summary
	if !disclose && summary != "" {
		accessibleSummary = summary
	}
	fullSummary := accessibleSummary
	if failureText != "" {
		if fullSummary != "" {
			fullSummary += " · " + failureText
		} else {
			fullSummary = failureText
		}
	}
	head.Label(strings.TrimSpace(strings.Join([]string{o.Name, fullSummary, statusLabel, o.Elapsed}, " ")))
	applyToolHeadRadius(head, face, layout, openness, showingDetail, tok.Radius.Card)
	face.FillWidth().MinWidth(0).MinHeight(30).Padding(4, 8).PaddingStart(10).Gap(6).AlignItems(ui.Center)
	if black && disclose {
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
	case o.RecapBeam && visualBusy:
		toolCallRecapBeam(c, head, tok, activity)
	case retry && visualBusy:
		button.RetryFieldWithMotion(c, head, o.ReduceMotion)
	case o.CompactionField && !retry:
		button.SummaryFieldWithMotion(c, head, visualBusy, o.ReduceMotion)
	case visualBusy && showingDetail && !o.ActivityMarkerOnly && !activityOnParent:
		toolCallActivity(c, head, tok, true, activity)
	}
	iconInk, nameInk, chevronInk, summaryInk, busyInk := resolveToolHeaderColors(tok, &o, hovered, showingDetail, visualBusy, retry)
	success := o.Succeeded && !o.Busy && !o.Attention && !o.SoftAttention && !o.Failed
	showStatusPill := !success && !o.HideStatusText && o.Status != ""
	showFailure := failureText != "" && (!expandedView || o.ExpandedSummary == "")
	hasDiffStats := !isGroup && filters == nil && o.DiffStats != nil && (o.DiffStats.Added > 0 || o.DiffStats.Deleted > 0)
	availW, fromBoxBounds := resolveAvailableWidth(c, box)
	compactGroup := isGroup && availW > 0 && availW < toolGroupNarrowWidth
	var metadataWidth *float32
	if o.HeaderMetadata != nil {
		metadataWidth = ui.Local(stateOwner, "metadata-width", func() float32 { return 0 })
	}
	var rowPlan toolCallRowPlan
	if !isGroup && filters == nil {
		var reserved float32
		if metadataWidth != nil {
			reserved = *metadataWidth
		}
		rowPlan = cachedToolCallRowPlan(c, stateOwner, tok, availW, fromBoxBounds, o, summary, showStatusPill, hasDiffStats, showFailure, failureText, reserved)
		face.Padding(rowPlan.padTop, rowPlan.padEnd).PaddingStart(rowPlan.padStart).Gap(rowPlan.gap)
	} else if compactGroup {
		face.Padding(4, 6).PaddingStart(8).Gap(4)
	}
	displayStatus := o.Status
	if !isGroup && filters == nil && rowPlan.displayStatus != "" {
		displayStatus = rowPlan.displayStatus
	}
	outcome := classifyToolCallOutcome(o, failureText, o.Busy)
	reduceMotion := motion.Reduced(c, o.ReduceMotion)
	iconHovered := !head.IsDisabled() && (head.Hovered() || box.Hovered())
	statusHandoff := ui.Local(stateOwner, "tool-call-status-handoff", func() toolCallStatusHandoff { return toolCallStatusHandoff{} })
	handoffActive, handoffProgress, completedNow, reclassified := statusHandoff.step(c, stateOwner, o.Busy, visualBusy, outcome, o.ResultMark != nil, instantMotion, busyInk)

	expandTrack := ui.Local(stateOwner, "tool-call-summary-expand", func() toolCallSummaryExpandState { return toolCallSummaryExpandState{} })
	effectiveExpandedSummary := ""
	if expandedView {
		effectiveExpandedSummary = o.ExpandedSummary
	}
	expandSummaryChanged := expandTrack.initialized &&
		((expandTrack.expandedView != expandedView && (o.ExpandedSummary != "" || expandTrack.lastExpandedSummary != "")) ||
			(expandedView && expandTrack.lastExpandedSummary != effectiveExpandedSummary))
	expandTrack.initialized = true
	expandTrack.expandedView = expandedView
	expandTrack.lastExpandedSummary = effectiveExpandedSummary
	suppressSummaryRoll := !completedNow || expandSummaryChanged

	summaryRollInk := summaryInk
	if interactiveSummary {
		summaryRollInk = tok.Action.InlineText
	}
	summaryRollState := ui.Local(stateOwner, "tool-call-summary-roll", func() motion.TextSwapState { return motion.TextSwapState{} })
	var summaryRoll motion.TextSwapFrame
	if !isGroup && filters == nil {
		summaryRoll = summaryRollState.Step(c, stateOwner, "summary-roll", summary, motion.TextSwapStepOptions{
			Color:        summaryRollInk,
			Visible:      summary != "",
			Suppress:     suppressSummaryRoll,
			Cancel:       instantMotion || o.Busy || expandSummaryChanged || reclassified,
			ReduceMotion: reduceMotion,
		})
	}
	statusRollState := ui.Local(stateOwner, "tool-call-status-roll", func() motion.TextSwapState { return motion.TextSwapState{} })
	statusRoll := statusRollState.Step(c, stateOwner, "status-roll", displayStatus, motion.TextSwapStepOptions{
		Color:                tone.Text,
		Visible:              showStatusPill,
		Suppress:             !completedNow,
		AllowEnterFromHidden: completedNow,
		Cancel:               instantMotion || o.Busy || reclassified,
		ReduceMotion:         reduceMotion,
	})

	face.Children(func() {
		nameWidth := o.NameWidth
		if !expandableCardWidth(nameWidth) {
			nameWidth = 92
		}
		if !isGroup && filters == nil && rowPlan.hideName && o.Name != "" {
			iconWrap := ui.Box(c.Key("tool-icon-tip")).Size(14, 14).IgnoreInput(splitLayer).Shrink(0).Center().Tooltip(o.Name)
			iconWrap.Children(func() {
				renderToolCallIcon(c, stateOwner, o.Icon, iconInk, visualBusy, iconHovered, splitLayer, instantMotion, activity)
			})
		} else {
			renderToolCallIcon(c, stateOwner, o.Icon, iconInk, visualBusy, iconHovered, splitLayer, instantMotion, activity)
		}
		var name ui.Element
		if isGroup || filters != nil || !rowPlan.hideName {
			name = ui.Text(c, o.Name).IgnoreInput(splitLayer).FontSize(tok.Typography.Label).FontWeight(600).TextColor(nameInk).
				MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Name)
			if !isGroup && filters == nil {
				switch {
				case rowPlan.nameShrink:
					name.Shrink(1).MaxWidth(rowPlan.nameMaxWidth)
				case rowPlan.nameWidth > 0:
					name.Width(rowPlan.nameWidth).Shrink(0)
				default:
					name.Width(nameWidth).MaxWidthPercent(30)
				}
			} else {
				name.Width(nameWidth).MaxWidthPercent(30)
			}
		}
		renderToolHeaderSummary(c, face, name, o, tok, layout, rowPlan, summary, fullSummary, failureText, summaryInk, summaryRoll, isGroup, interactiveSummary, hasDiffStats, showFailure, compactGroup, splitLayer)
		if showStatusPill {
			pillPadX := float32(6)
			if !isGroup && filters == nil && rowPlan.pillPadX > 0 {
				pillPadX = rowPlan.pillPadX
			}
			pill := ui.Row(c.Key("status-pill")).IgnoreInput(splitLayer).Padding(1, pillPadX).Shrink(0)
			tok.ApplyToneSurface(pill, tone, false)
			if black {
				pill.Background(tok.Surface.Canvas)
			}
			if isGroup || filters != nil {
				pill.MaxWidthPercent(28).MinWidth(0)
			} else if rowPlan.statusMaxWidth > 0 {
				pill.MaxWidth(rowPlan.statusMaxWidth).MinWidth(0)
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
			elapsedMin := toolCallMinElapsedReserve
			if !isGroup && filters == nil {
				elapsedMin = rowPlan.elapsedMinWidth
			}
			elapsedText := ui.Text(c, o.Elapsed).IgnoreInput(splitLayer).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Muted).
				TextAlign(ui.End).SingleLine().Ellipsis("…").Tooltip(o.Elapsed).Shrink(0)
			if elapsedMin > 0 {
				elapsedText.MinWidth(elapsedMin).MaxWidthPercent(35)
			} else {
				elapsedText.MinWidth(0)
			}
		}
		if o.HeaderMetadata != nil {
			metadata := ui.Row(c.Key("metadata")).IgnoreInput(true).Shrink(0).Gap(4).AlignItems(ui.Center).Children(o.HeaderMetadata)
			services := c.Services()
			metadata.Draw(func(_ *ui.Painter, r ui.Rect) {
				w := float32(math.Ceil(float64(r.W)))
				if w != *metadataWidth {
					*metadataWidth = w
					services.Invalidate()
				}
			})
		}
		renderToolHeaderStatusSlot(
			c, stateOwner, box, head, o, tok, tone, statusHandoff,
			statusLabel, failureText, busyInk, handoffProgress,
			hasTrailing, splitLayer, visualBusy, success, handoffActive, instantMotion, reduceMotion,
		)
		if disclose {
			arrow := icons.ChevronRight()
			angle := 90 * openness
			if openness == 1 {
				arrow, angle = icons.ChevronDown(), 0
			}
			ui.Icon(c, arrow).IgnoreInput(splitLayer).Size(13, 13).Shrink(0).TextColor(chevronInk).Rotate(angle).AccessHidden(true)
		} else {
			ui.Box(c).Size(13, 13).Shrink(0).AccessHidden(true)
		}
	})
	return box, head
}

func resolveToolHeaderColors(tok theme.Tokens, o *ToolCallOptions, hovered, showingDetail, visualBusy, retry bool) (iconInk, nameInk, chevronInk, summaryInk, busyInk ui.Color) {
	iconInk, nameInk, chevronInk = tok.Text.Tertiary, tok.Text.Secondary, tok.Text.Muted
	if hovered || showingDetail {
		iconInk, nameInk, chevronInk = tok.Text.Secondary, tok.Text.Primary, tok.Text.Secondary
	}
	if o.IconColor.A == 0 && o.IconTone != ToolIconNeutral {
		o.IconColor = toolIconTint(tok, o.IconTone, o.IconTint)
	}
	if o.IconColor.A != 0 && !(visualBusy && retry) {
		iconInk = o.IconColor
		if hovered || showingDetail || visualBusy {
			iconInk = iconInk.Mix(tok.Text.Primary, .14)
		}
	}
	switch {
	case o.Attention:
		iconInk = tok.Status.Warning.Mark
	case o.Failed:
		iconInk = tok.Status.Danger.Mark
	case visualBusy && !retry && (o.BusyIconAccent || o.IconColor.A == 0):
		iconInk = tok.Status.Info.Mark
	}
	summaryInk = tok.Text.Tertiary
	busyInk = tok.Status.Info.Mark
	if retry {
		busyInk = tok.Text.Muted
	}
	return iconInk, nameInk, chevronInk, summaryInk, busyInk
}

func renderToolHeaderSummary(
	c *ui.Context,
	face, name ui.Element,
	o ToolCallOptions,
	tok theme.Tokens,
	layout toolHeadLayout,
	rowPlan toolCallRowPlan,
	summary, fullSummary, failureText string,
	summaryInk ui.Color,
	summaryRoll motion.TextSwapFrame,
	isGroup, interactiveSummary, hasDiffStats, showFailure, compactGroup, splitLayer bool,
) {
	if isGroup || layout.filters != nil {
		renderToolGroupSummary(c, face, name, o, tok, layout, summary, fullSummary, showFailure, compactGroup, splitLayer)
		return
	}
	if rowPlan.hideSummary {
		// Summary has zero remaining budget; omit the slot to avoid a
		// phantom inter-item gap while head.Label retains full summary.
		return
	}
	if !interactiveSummary && !hasDiffStats && !showFailure {
		renderToolCallRollText(c.Key("summary-roll"), summaryRoll, summary, summaryInk, true, summary, func(text string, ink ui.Color, ghost bool) ui.Element {
			return ui.Text(c, text).IgnoreInput(splitLayer).FontSize(tok.Typography.Caption).TextColor(ink).MinWidth(0).SingleLine().Ellipsis("…")
		}).IgnoreInput(splitLayer)
		return
	}
	summaryRow := ui.Row(c.Key("summary-row")).Basis(0).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center)
	if splitLayer {
		summaryRow.HitTest(filterStripHitTest)
	}
	if !interactiveSummary {
		tip := summary
		if showFailure {
			tip = fullSummary
		}
		summaryRow.Tooltip(tip)
	}
	dangerInk := tok.Status.Danger.Text
	summaryRow.Children(func() {
		if summary != "" {
			if interactiveSummary {
				renderSummaryLink(c, o, tok, summary, summaryRoll)
			} else {
				renderToolCallRollText(c.Key("summary-roll"), summaryRoll, summary, summaryInk, false, "", func(text string, col ui.Color, ghost bool) ui.Element {
					return ui.Text(c, text).IgnoreInput(splitLayer).FontSize(tok.Typography.Caption).TextColor(col).MinWidth(0).SingleLine().Ellipsis("…")
				}).IgnoreInput(splitLayer)
			}
		}
		if hasDiffStats {
			renderDiffStats(c, o.DiffStats, tok, splitLayer)
		}
		if showFailure {
			if summary != "" || hasDiffStats {
				ui.Text(c, "·").IgnoreInput(splitLayer).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Shrink(0)
			}
			ui.Text(c, failureText).IgnoreInput(splitLayer).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(dangerInk).Shrink(0).SingleLine()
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
	hasTrailing, splitLayer, visualBusy, success, handoffActive, instantMotion, reduceMotion bool,
) {
	renderSettledMark := func() { renderToolSettledMark(c, o, tok, tone, success, failureText) }

	slot := ui.Box(c.Key("status-slot")).Size(16, 16).Shrink(0).Center()
	if hasTrailing {
		if splitLayer {
			slot.HitTest(filterStripHitTest)
		}
	} else {
		slot.IgnoreInput(splitLayer).AccessHidden(true).Tooltip(statusLabel)
	}
	slot.Children(func() {
		var reveal float32
		if hasTrailing {
			a := o.TrailingAction
			tip := a.Tooltip
			if tip == "" {
				tip = a.Label
			}
			// Keep the glyph legible inside the 22-DIP target over the status slot.
			act := button.IconButton(c.Key("trailing-action"), tip, a.Icon, button.Style{
				Variant: button.Quiet, Size: button.Small, ReduceMotion: reduceMotion,
			}).Absolute().Top(-3).Start(-3).Size(22, 22).ZIndex(1).
				Cursor(ui.CursorPointer).Label(a.Label).FocusRingOffset(-1).OnClick(a.OnClick)
			if a.Description != "" {
				act.Description(a.Description)
			}

			actActive := !act.IsDisabled() && (act.Hovered() || act.Focused() || act.Pressed())
			rowHovered := !box.IsDisabled() && (head.Hovered() || box.Hovered())
			wantReveal := rowHovered || head.FocusVisible() || actActive
			target := float32(0)
			if wantReveal {
				target = 1
			}
			revSt := ui.Local(stateOwner, "tool-call-trailing-reveal", func() toolCallActionRevealState { return toolCallActionRevealState{} })
			if !revSt.initialized || instantMotion || reduceMotion {
				revSt.initialized = true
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
		if hasTrailing && reveal > 0 {
			markScale := 1 - .15*reveal
			markLayer.Opacity(1-reveal).Scale(markScale, markScale)
		}
		markLayer.Children(func() {
			if visualBusy {
				spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: busyInk, ReduceMotion: reduceMotion}).AccessHidden(true)
				return
			}
			renderToolCallStatusSlot(c, statusHandoff, handoffActive, handoffProgress, tok, renderSettledMark)
		})
	})
}

func applyToolHeadRadius(head, face ui.Element, layout toolHeadLayout, openness float32, showingDetail bool, cardRadius float32) {
	r := theme.NestedRadius(cardRadius, theme.BorderWidthBase)
	tl, tr, br, bl := r, r, r, r
	switch {
	case layout.mode == toolHeadGroupContained:
		if openness > 0 {
			br, bl = 0, 0
		}
	case layout.mode == toolHeadCall && showingDetail:
		bl, br = 0, 0
	}
	head.Radius(tl, tr, br, bl)
	face.Radius(tl, tr, br, bl)
}

func renderToolSettledMark(c *ui.Context, o ToolCallOptions, tok theme.Tokens, tone theme.Tone, success bool, failureText string) {
	switch {
	case success && o.ResultMark != nil:
		o.ResultMark()
	case !success && o.StatusIcon != nil:
		ui.Icon(c, o.StatusIcon).Size(13, 13).TextColor(tone.Mark).AccessHidden(true)
	case !success && !o.Failed && !o.Attention && o.SoftAttention && failureText == "":
		// Subdued amber indicator dot for deferrable/optional questions
		// without escalating the card surface or status pill to warning.
		ui.Box(c).Size(7, 7).Radius(theme.RadiusPill).Background(tok.Status.Warning.Mark.Mix(tok.Text.Muted, .32))
	case !success && !o.Failed && !o.Attention && failureText == "" && o.StatusColor.A != 0:
		ui.Box(c).Size(7, 7).Radius(theme.RadiusPill).Background(tone.Mark)
	case !success && !o.Failed && !o.Attention && failureText == "" && o.Status == "":
		ui.Icon(c, icons.CircleDashed()).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
	default:
		dotTone := status.SessionIdle
		switch {
		case o.Attention:
			dotTone = status.SessionWaiting
		case o.Failed || failureText != "":
			dotTone = status.SessionError
		}
		status.SessionStatusDot(c, status.SessionStatusOptions{Tone: dotTone, Label: o.Status}).AccessHidden(true)
	}
}

func renderSummaryLink(c *ui.Context, o ToolCallOptions, tok theme.Tokens, summary string, summaryRoll motion.TextSwapFrame) {
	summaryLabel := o.OpenSummaryLabel
	if summaryLabel == "" {
		summaryLabel = summary
	}
	// The summary target is a disclosure surface with selectable text layered beside it.
	btn := ui.ButtonBase(c.Key("summary-target")).MinWidth(0).Shrink(1).MinHeight(20).Padding(0).
		AlignItems(ui.Center).Radius(tok.Radius.Small).Cursor(ui.CursorPointer).
		Label(summaryLabel).Tooltip(summaryLabel).OnClick(o.OnOpenSummary)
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

func renderDiffStats(c *ui.Context, stats *ToolCallDiffStats, tok theme.Tokens, splitLayer bool) {
	ui.Row(c.Key("diff-stats")).IgnoreInput(splitLayer).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
		if stats.Added > 0 {
			ui.Text(c, "+"+strconv.Itoa(stats.Added)).FontSize(tok.Typography.Caption).FontWeight(500).FontFeatures("tnum").
				TextColor(tok.Diff.AddedText).Shrink(0).SingleLine()
		}
		if stats.Deleted > 0 {
			ui.Text(c, "−"+strconv.Itoa(stats.Deleted)).FontSize(tok.Typography.Caption).FontWeight(500).FontFeatures("tnum").
				TextColor(tok.Diff.DeletedText).Shrink(0).SingleLine()
		}
	})
}

func renderToolGroupSummary(c *ui.Context, face, name ui.Element, o ToolCallOptions, tok theme.Tokens, layout toolHeadLayout, summary, fullSummary string, showFailure, compactGroup, splitLayer bool) {
	filters, failureText := layout.filters, layout.failureText
	maxNamePct := float32(34)
	if filters != nil {
		if compactGroup {
			face.Padding(0, 6).PaddingStart(8)
		} else {
			face.Padding(0, 8).PaddingStart(10)
		}
		maxNamePct = 23
	}
	measuredName := toolGroupNameWidth(c, name, tok, o.Name)
	if expandableCardWidth(o.NameWidth) {
		measuredName = min(o.NameWidth, measuredName)
	}
	name.Width(measuredName).MaxWidthPercent(maxNamePct)
	if summary != "" || showFailure {
		tip := summary
		maxPct := float32(36)
		if filters != nil {
			maxPct = 24
		}
		if showFailure {
			tip = fullSummary
			maxPct = 42
			if filters != nil {
				maxPct = 34
			}
		}
		count := ui.Row(c.Key("group-count")).IgnoreInput(splitLayer).Padding(1.5, 6).Radius(tok.Radius.Small).Background(tok.Surface.Inset)
		if tok.Mode == theme.AppearanceBlack {
			count.Border(theme.BorderWidthBase, tok.Border.Subtle)
		}
		count.MaxWidthPercent(maxPct).MinWidth(0).Gap(4).AlignItems(ui.Center).Tooltip(tip).Children(func() {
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

func toolHeaderElements(c *ui.Context, expanded *bool, splitLayer bool) (box, face, head ui.Element) {
	if splitLayer {
		// Interactive children (group filters or clickable summary target) and the
		// disclosure are keyboard siblings. Passive header text and spare space
		// pass through to the full-row disclosure underneath.
		box = ui.Grid(c).Columns(1).FillWidth().MinWidth(0).Children(func() {
			head = ui.CollapsibleBase(c.Key("disclose"), expanded).Trigger.ColumnStart(1).RowStart(1)
			face = ui.Row(c.Key("content")).ColumnStart(1).RowStart(1).HitTest(filterStripHitTest)
		})
	} else if expanded != nil {
		head = ui.CollapsibleBase(c, expanded).Trigger
		face = head
		box = head
	} else {
		head = ui.Row(c)
		face = head
		box = head
	}
	return box, face, head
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
		target := float32(0)
		if expanded != nil && *expanded {
			target = 1
		}
		st := ui.Local(head, "chevron-motion", func() toolCallChevronState { return toolCallChevronState{} })
		if !st.initialized || instantMotion {
			st.initialized = true
			openness = head.Jump("chevron", target)
		} else {
			openness = head.AnimateTo("chevron", target, toolCallChevronMotion)
		}
	}
	return openness
}
