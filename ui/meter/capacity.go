package meter

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	contextCapacityPopoverWidth float32 = 296
	contextCapacityTrackHeight  float32 = 7
)

type contextCapacityLocal struct {
	owner      *ContextCapacityState
	inspection metercore.InspectionState
	compaction contextCompactionStatus
	catBuf     []metercore.ContextCategoryInput
	scratch    metercore.CapacityScratch
	colors     []ui.Color
	targets    []metercore.CompactionTarget
}

// ContextCapacityOptions configures ContextCapacityWith. Compact renders a
// 28-DIP ring-only icon trigger with an automatic occupancy tooltip.
// Compaction, OnCompact, CompactDisabled, ReserveLabel and ReduceMotion share
// ContextWindowOptions's host-owned compaction contract; Compacting remains a
// shorthand for ContextCompactionRunning when Compaction.Phase is Idle.
// Activating the PixelButton quick-compact action closes the popover and
// invokes OnCompact; reopening the popover while running displays the active
// compacting state and target pulse. Buffer optionally shows reserved capacity
// in the track and expanded budget rows without adding it to observed Used.
// Placement is passed to surface.PopoverWith. The popover inherits the current
// appearance scope.
type ContextCapacityOptions struct {
	Read            func(ContextRead)
	Compaction      ContextCompaction
	OnCompact       func()
	CompactDisabled bool
	Compacting      bool
	Buffer          *ContextAmount
	ReserveLabel    string
	Compact         bool
	ReduceMotion    bool
	Placement       surface.Placement
}

func contextCapacityCompaction(o ContextCapacityOptions) ContextCompaction {
	comp := o.Compaction
	comp.Phase = ContextCompactionPhase(metercore.NormalizeCompactionPhase(metercore.CompactionPhase(comp.Phase), o.Compacting))
	return comp
}

// ContextCapacity builds a native focusable capacity button and anchored short
// summary. Read runs only on activation with the exact displayed ref. A nil
// callback disables reading independently of statistics and disclosure.
func ContextCapacity(c *ui.Context, s *ContextCapacityState, read func(ContextRead)) ui.Element {
	if s == nil {
		panic("meter: ContextCapacity requires a non-nil *ContextCapacityState")
	}
	return ContextCapacityWith(c, s, ContextCapacityOptions{Read: read})
}

// ContextCapacityWith builds a native focusable capacity trigger and anchored
// summary configured by o. Read runs only on activation with the exact
// displayed ref; a nil callback disables reading independently of statistics
// and disclosure.
func ContextCapacityWith(c *ui.Context, s *ContextCapacityState, o ContextCapacityOptions) ui.Element {
	if s == nil {
		panic("meter: ContextCapacityWith requires a non-nil *ContextCapacityState")
	}
	tok := theme.TokensOf(c)
	v := s.snapshot
	ratio, known := contextPercentRatio(v)
	percent := contextPercentText(c, v, ratio, known)
	label := i18n.Text(c, "capacityTrigger", map[string]any{"percent": percent})
	comp := contextCapacityCompaction(o)
	running := comp.Phase == ContextCompactionRunning
	root := ui.Row(c).Shrink(0).AlignItems(ui.Center)
	disabled, observe := watchDisabled(c, root)
	defer observe()
	paused := disabled || motionPaused(c, root)
	reduced := motion.Reduced(c, o.ReduceMotion) || paused
	local := ui.Local(root, "context-capacity", func() contextCapacityLocal { return contextCapacityLocal{} })
	if local.owner != s {
		*local = contextCapacityLocal{owner: s}
	}
	if !s.core.Open {
		local.inspection.Reset()
	}
	local.compaction.observe(c.Now(), comp)

	return root.Children(func() {
		c.Key("trigger")
		style := button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}
		b := button.Button(c, label, button.Options{
			Style: style,
			Content: func() {
				contextRingRender(c, ui.Box(c), v, running, reduced)
				if !o.Compact {
					contextPercent(c, v, !reduced)
				}
			},
		}).Bind(&s.anchor).HasPopup(ui.PopupDialog).Expanded(s.core.Open)
		if o.Compact {
			b.Width(button.Small.Height()).Padding(0)
			if b.IsDisabled() {
				b.TextColor(tok.Disabled.Icon)
			}
		}
		if s.core.Open && !b.IsDisabled() {
			b.Background(tok.Surface.Pressed)
		}
		if o.Compact && !s.core.Open {
			tip := label
			if running {
				tip = i18n.Text(c, "capacityCompactingTooltip", nil)
			} else if known && v.Used.Text != "" && v.Window.Text != "" {
				tip += " · " + v.Used.Text + " / " + v.Window.Text
			}
			b.Tooltip(tip)
		}
		b.OnClick(func() { s.core.Open = !s.core.Open })

		if comp.Phase != ContextCompactionIdle || comp.Detail != "" {
			contextWindowStatus(c, comp)
		}

		c.Key("capacity-popover-" + strconv.FormatUint(ownerGeneration(root, s), 10))
		surface.PopoverWith(c, b, &s.core.Open, surface.PopoverOptions{
			Placement: o.Placement,
			Width:     contextCapacityPopoverWidth,
			Padding:   14,
			Gap:       10,
		}, func() {
			renderContextCapacityPopover(c, s, v, o, comp, local, ratio, known, paused)
			if s.focusedRead.Focused(c) && !c.Resolve(s.focusedRead).Valid() {
				b.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	})
}

type capacityInspection struct {
	hovered, focused int
}

func renderContextCapacityPopover(c *ui.Context, s *ContextCapacityState, v ContextSnapshot, o ContextCapacityOptions, comp ContextCompaction, local *contextCapacityLocal, ratio float64, known, paused bool) {
	tok := theme.TokensOf(c)
	inspect := &local.inspection
	running := comp.Phase == ContextCompactionRunning
	reduced := motion.Reduced(c, o.ReduceMotion) || paused

	snap, catBuf := toCoreSnapshot(v, local.catBuf)
	local.catBuf = catBuf
	resLabel := o.ReserveLabel
	if resLabel == "" {
		resLabel = i18n.Text(c, "usageBuffer", nil)
	}
	plan := metercore.PlanContextCapacity(&local.scratch, snap, toCoreAmountPtr(o.Buffer), ratio, known, metercore.CapacityLabels{
		Used:      i18n.Text(c, "capacityUsed", nil),
		Available: i18n.Text(c, "capacityAvailable", nil),
		Reserve:   resLabel,
	})
	tone := contextPercentTone(tok, ratio, known).Mark
	local.colors = resolveContextItemColors(local.colors, tok, v.Categories, plan.Items, tone, true)
	inspect.Reconcile(plan.Items)

	inspection := capacityInspection{hovered: -1, focused: -1}
	ratioText := metercore.FormatContextCapacityAmount(snap.Used) + " / " + metercore.FormatContextCapacityAmount(snap.Window)
	inspectionSlot := renderCapacityHero(c, v, ratioText, ratio, known, running, reduced, tok)
	cells := renderCapacityPopoverTrack(c, v, plan, local, comp, &inspection, ratioText, ratio, known, reduced, tok)
	rowIndices, rowMarks, rowBackgrounds := renderCapacityDetails(c, s, v, plan, local, o.Read, &inspection, tok)
	// Resolve the highlight and update the header without moving the track or actions.
	active := inspect.Active(plan.Items, inspection.hovered, inspection.focused)
	if !s.core.Expanded && active >= 0 && active < len(plan.Items) {
		item := plan.Items[active]
		color := local.colors[active]
		inspectionSlot.Children(func() {
			dot := ui.Box(c).Size(6, 6).Radius(tok.Radius.Micro).Shrink(0).AccessHidden(true)
			if item.Key.Kind == metercore.ItemReserve {
				surf := tok.Surface.Subtle
				ink := tok.Text.Tertiary
				dot.Draw(func(p *ui.Painter, r ui.Rect) { usageReservePaint(p, r, ink, surf, 2) })
			} else {
				dot.Background(color)
			}
			caption := item.Label + " · " + item.AmountLabel
			reading := metercore.Amount{Known: true, Amount: item.Value}
			if item.Key.Kind == metercore.ItemUsed {
				reading = snap.Used
			}
			if share := metercore.FormatContextPercent(reading, snap.Window); share != "—" {
				caption += " · " + share
			}
			ui.Text(c, caption).MinWidth(0).SingleLine().
				FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Tertiary)
		})
	}

	for i, cell := range cells {
		contextUsageDim(cell, active >= 0 && i != active, reduced)
	}
	for i, trackIndex := range rowIndices {
		contextUsageDim(rowMarks[i], active >= 0 && active != trackIndex, reduced)
		fade := float32(1)
		if active == trackIndex {
			fade = 0
		}
		usageFade(rowBackgrounds[i], fade, reduced)
	}

	renderCapacityFooter(c, s, v, o, local, comp, plan.HasDetails, known, reduced, paused, tok)
}

func renderCapacityHero(c *ui.Context, v ContextSnapshot, ratioText string, ratio float64, known, running, reduced bool, tok theme.Tokens) (inspectionSlot ui.Element) {
	c.Key("hero")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		contextPercent(c, v, !reduced).FontSize(tok.Typography.Heading).FontWeight(600).Shrink(0).SingleLine()
		switch {
		case running:
			tag.Tag(c, i18n.Text(c, "windowCompacting", nil), tag.Options{
				Size:       tag.TagMicro,
				Tone:       tag.TagProcessing,
				Pill:       true,
				Borderless: true,
			})
		case known && ratio > 1:
			tag.Tag(c, i18n.Text(c, "capacityOverBadge", nil), tag.Options{
				Size:       tag.TagMicro,
				Tone:       tag.TagDanger,
				Pill:       true,
				Borderless: true,
			})
		}
		inspectionSlot = ui.Row(c).Width(0).Grow(1).MinWidth(0).Height(16).AlignItems(ui.Center).
			Gap(4).Clip().IgnoreInput(true)
		ui.Text(c, ratioText).MinWidth(0).FontSize(tok.Typography.Caption - 0.5).FontFeatures("tnum").
			TextColor(tok.Text.Tertiary).TextAlign(ui.End).SingleLine().Tooltip(ratioText).Selectable()
	})

	return inspectionSlot
}

func renderCapacityPopoverTrack(c *ui.Context, v ContextSnapshot, plan metercore.CapacityPlan, local *contextCapacityLocal, comp ContextCompaction, inspection *capacityInspection, ratioText string, ratio float64, known, reduced bool, tok theme.Tokens) (cells []ui.Element) {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	running := comp.Phase == ContextCompactionRunning
	inspect := &local.inspection
	meterLabel := i18n.Text(c, "capacityContextLabel", nil) + " · " + contextPercentText(c, v, ratio, known) + " · " + ratioText
	c.Key("track-wrap")
	ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
		if !known {
			capacityTrack(c, contextCapacityTrackHeight).Background(meterEmptyTrackColor(tok, false)).
				Role(ui.RoleGroup).Label(i18n.Text(c, "capacityUnknown", nil))
			ui.Text(c, i18n.Text(c, "capacityUnknown", nil)).FontSize(tok.Typography.Micro).TextColor(tok.Text.Tertiary).Role(ui.RoleStatus)
		} else if len(plan.Items) == 0 {
			capacityTrack(c, contextCapacityTrackHeight).Background(meterEmptyTrackColor(tok, false)).
				Role(ui.RoleMeter).Range(0, plan.Denominator, 0).Label(meterLabel)
		} else {
			trackOpts := usageTrackOptions{
				Height:             contextCapacityTrackHeight,
				Gap:                1.5,
				Used:               v.Used.Amount,
				Limit:              plan.Denominator,
				Label:              meterLabel,
				Keyboard:           false,
				Saturate:           true,
				ReduceMotion:       reduced,
				TransitionDuration: 1100 * time.Millisecond,
			}
			if running {
				epoch, surfaceCol, outline := local.compaction.core.PhaseAt, tok.Surface.Base, tok.Border.Strong
				local.targets = toCoreCompactionTargets(comp.Targets, local.targets)
				targets := local.targets
				trackOpts.decorate = func(p *ui.Painter, box ui.Rect, item metercore.TrackItem, color ui.Color, still bool) {
					if item.Key.Kind == metercore.ItemFree || item.Key.Kind == metercore.ItemReserve {
						return
					}
					if len(targets) > 0 {
						amount := metercore.CompactionTargetAmount(item.Key, item.Value, targets)
						if amount == 0 {
							return
						}
						box.W *= float32(amount / item.Value)
					}
					paintCompactionStrip(p, ambientPace, box, color, surfaceCol, outline, epoch, still)
				}
			}
			track, parts := usageTrack(c, plan.Items, local.colors, plan.Denominator, inspect, &inspection.hovered, &inspection.focused, trackOpts)
			track.Background(meterEmptyTrackColor(tok, true)).Radius(metercore.TrackRadius(contextCapacityTrackHeight, tok.Radius.Control))
			cells = parts
		}
	})

	return cells
}

func renderCapacityDetails(c *ui.Context, s *ContextCapacityState, v ContextSnapshot, plan metercore.CapacityPlan, local *contextCapacityLocal, read func(ContextRead), inspection *capacityInspection, tok theme.Tokens) (rowIndices []int, rowMarks, rowBackgrounds []ui.Element) {
	if !s.core.Expanded || !plan.HasDetails {
		return nil, nil, nil
	}
	c.Key("details-sep")
	divider.Divider(c, divider.Options{Decorative: true})

	c.Key("details")
	ui.Column(c).FillWidth().MinWidth(0).Gap(2).Children(func() {
		for _, row := range plan.CatRows {
			r := row
			cat := v.Categories[r.SourceIndex]
			color := contextCapacityCategoryColor(tok.Accent, r.SourceIndex, cat)
			rowEl, clickable := contextCategoryReadRow(c, s, v.Ref, cat, r, read)
			if r.TrackIndex >= 0 {
				if rowEl.Hovered() {
					inspection.hovered = r.TrackIndex
				}
				if clickable && rowEl.Focused() {
					inspection.focused = r.TrackIndex
				}
			}
			rowEl.Children(func() {
				bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).
					Radius(tok.Radius.Control).Background(tok.Surface.Hover).AccessHidden(true)
				if r.TrackIndex < 0 {
					if clickable && (rowEl.Hovered() || rowEl.Focused()) {
						bg.Opacity(1)
					} else {
						bg.Opacity(0)
					}
				}
				ui.Row(c).FillWidth().MinWidth(0).Padding(2, 6).Gap(7).AlignItems(ui.Center).ZIndex(1).Children(func() {
					mark := ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Shrink(0).Background(color).AccessHidden(true)
					if r.TrackIndex >= 0 {
						rowIndices = append(rowIndices, r.TrackIndex)
						rowMarks = append(rowMarks, mark)
						rowBackgrounds = append(rowBackgrounds, bg)
					}
					ui.Text(c, cat.Name).Grow(1).MinWidth(0).SingleLine().FontSize(tok.Typography.Caption).TextColor(tok.Text.Primary).AccessHidden(clickable)
					amtEl := ui.Text(c, r.Amount).Width(52).MinWidth(0).Shrink(0).SingleLine().
						FontSize(tok.Typography.Caption - 0.5).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Tertiary).AccessHidden(clickable)
					if cat.Value.Quality != "" && !strings.Contains(r.Amount, cat.Value.Quality) {
						amtEl.Tooltip(r.Amount + " · " + cat.Value.Quality)
					}
					ui.Text(c, r.Share).Width(44).MinWidth(0).Shrink(0).SingleLine().
						FontSize(tok.Typography.Caption - 0.5).FontWeight(500).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Primary).AccessHidden(clickable)
				})
			})
		}

		if plan.BufRow.Present || plan.RemRow.Present {
			if len(plan.CatRows) > 0 {
				c.Key("budget-sep")
				divider.Divider(c, divider.Options{Hairline: true, Decorative: true}).Margin(3, 0)
			}
			for _, brow := range [...]metercore.CapacityBudgetRow{plan.BufRow, plan.RemRow} {
				if !brow.Present {
					continue
				}
				br := brow
				c.Key(itemKeyString(br.Key))
				rowEl := ui.Row(c).FillWidth().MinWidth(0).MinHeight(24).Radius(tok.Radius.Control)
				if !br.IsReserve {
					local.compaction.describeLastReceipt(c, rowEl)
				}
				if br.TrackIndex >= 0 && rowEl.Hovered() {
					inspection.hovered = br.TrackIndex
				}
				rowEl.Children(func() {
					bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).
						Radius(tok.Radius.Control).Background(tok.Surface.Hover).AccessHidden(true)
					if br.TrackIndex < 0 {
						bg.Opacity(0)
					}
					ui.Row(c).FillWidth().MinWidth(0).Padding(2, 6).Gap(7).AlignItems(ui.Center).ZIndex(1).Children(func() {
						mark := ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Shrink(0).AccessHidden(true)
						if br.IsReserve {
							surf := tok.Surface.Subtle
							ink := tok.Text.Tertiary
							mark.Draw(func(p *ui.Painter, r ui.Rect) { usageReservePaint(p, r, ink, surf, 2) })
						} else {
							mark.Background(meterEmptyTrackColor(tok, false))
						}
						if br.TrackIndex >= 0 {
							rowIndices = append(rowIndices, br.TrackIndex)
							rowMarks = append(rowMarks, mark)
							rowBackgrounds = append(rowBackgrounds, bg)
						}
						ui.Text(c, br.Label).Grow(1).MinWidth(0).SingleLine().FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
						ui.Text(c, br.Amount).Width(52).MinWidth(0).Shrink(0).SingleLine().
							FontSize(tok.Typography.Caption - 0.5).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Tertiary)
						ui.Text(c, br.Share).Width(44).MinWidth(0).Shrink(0).SingleLine().
							FontSize(tok.Typography.Caption - 0.5).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Tertiary)
					})
				})
			}
		}

		if v.Detail != "" {
			c.Key("detail-note")
			ui.Text(c, v.Detail).FontSize(tok.Typography.Micro).TextColor(tok.Text.Tertiary).Padding(4, 0, 0, 0).Selectable()
		}
	})
	return rowIndices, rowMarks, rowBackgrounds
}

func renderCapacityFooter(c *ui.Context, s *ContextCapacityState, v ContextSnapshot, o ContextCapacityOptions, local *contextCapacityLocal, comp ContextCompaction, hasDetails, known, reduced, paused bool, tok theme.Tokens) {
	read := o.Read
	running := comp.Phase == ContextCompactionRunning
	canReadFull := read != nil && v.Readable
	if hasDetails || canReadFull || o.OnCompact != nil {
		c.Key("footer-sep")
		divider.Divider(c, divider.Options{Decorative: true})

		c.Key("footer")
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Wrap().Gap(8).Children(func() {
			if hasDetails || canReadFull {
				ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
					if hasDetails {
						c.Key("toggle-details")
						toggleLabel := i18n.Text(c, "capacityExpandDetails", nil)
						if s.core.Expanded {
							toggleLabel = i18n.Text(c, "capacityCollapseDetails", nil)
						}
						button.IconButton(c, toggleLabel, icons.List(), button.Style{
							Variant: button.Quiet, Size: button.Small, Selected: s.core.Expanded, ReduceMotion: reduced,
						}).Expanded(s.core.Expanded).OnClick(func() { s.core.Expanded = !s.core.Expanded })
					}

					if canReadFull {
						contextFullReadButton(c, s, v.Ref, read, &tok)
					}
				})
			}

			ui.Spacer(c)

			if o.OnCompact != nil {
				c.Key("compact-context")
				compactDisabled := !known || o.CompactDisabled
				onCompact := o.OnCompact
				cb := local.compaction.button(c, compactDisabled, reduced, paused).MinWidth(0).Width(148).Shrink(1).OnClick(func() {
					if running || compactDisabled {
						return
					}
					s.core.Open = false
					onCompact()
				})
				if comp.Phase == ContextCompactionFailed && comp.Detail != "" {
					cb.Tooltip(contextWindowReceiptText(c, comp))
				}
			}
		})
	}
}

// ContextCapacityTrack draws comparable category amounts against the window,
// falling back to observed usage when categories are absent or incomparable.
// Known overage saturates the rail and retains a specific over-window notice;
// unknown/invalid observations keep an empty rail and an unavailable reading.
// Invalid comparable compositions retain CompositionTrack's fallback.
func ContextCapacityTrack(c *ui.Context, v ContextSnapshot) {
	plan := metercore.PlanContextCapacityTrack(toCoreAmount(v.Used), toCoreAmount(v.Window), len(v.Categories) > 0 && v.CategoriesComparable)
	tok := theme.TokensOf(c)
	tone := contextPercentTone(tok, plan.Ratio, plan.Known).Mark
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
		switch plan.Mode {
		case metercore.CapacityTrackUnknown:
			capacityTrack(c, 8).Background(meterEmptyTrackColor(tok, true)).Role(ui.RoleGroup).Label(i18n.Text(c, "capacityUnknown", nil))
		case metercore.CapacityTrackOver:
			// This is observed overage, not an invalid category decomposition.
			status.CompositionTrack(c, plan.Total, []status.CompositionPart{{Amount: plan.Total, Color: tone}}, "")
		case metercore.CapacityTrackCategories:
			parts := make([]status.CompositionPart, 0, len(v.Categories))
			for i, cat := range v.Categories {
				amount := math.NaN()
				if cat.Value.Known {
					amount = cat.Value.Amount
				}
				parts = append(parts, status.CompositionPart{Amount: amount, Color: contextCapacityCategoryColor(tok.Accent, i, cat)})
			}
			status.CompositionTrack(c, plan.Total, parts, i18n.Text(c, "capacityCompositionUnknown", nil))
		default:
			status.CompositionTrack(c, plan.Total, []status.CompositionPart{{Amount: v.Used.Amount, Color: tone}}, i18n.Text(c, "capacityCompositionUnknown", nil))
		}
		notice := ""
		switch plan.Notice {
		case metercore.NoticeContextUnknown:
			notice = i18n.Text(c, "capacityUnknown", nil)
		case metercore.NoticeOver:
			notice = i18n.Text(c, "capacityOver", nil)
		}
		if notice != "" {
			ui.Text(c, notice).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).SingleLine().Tooltip(notice).Role(ui.RoleStatus)
		}
	})
}

func contextCapacityCategoryColor(accent theme.AccentTokens, index int, cat ContextCategory) ui.Color {
	if cat.Color != ui.Transparent {
		return cat.Color
	}
	return usageColor(accent, index)
}
