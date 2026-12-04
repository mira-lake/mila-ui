package meter

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	contextCapacityPopoverWidth float32 = 296
	contextCapacityTrackHeight  float32 = 7
)

type contextCapacityLocal struct {
	owner      *ContextCapacityState
	inspection usageInspection
	compaction contextCompactionStatus
}

type contextCapacityPopoverKey struct{ state *ContextCapacityState }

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
	Placement       surface.PopoverPlacement
}

func contextCapacityCompaction(o ContextCapacityOptions) ContextCompaction {
	comp := o.Compaction
	if comp.Phase == ContextCompactionIdle && o.Compacting {
		comp.Phase = ContextCompactionRunning
	}
	return comp
}

// ContextCapacity builds a native focusable capacity button and anchored short
// summary. Read runs only on activation with the exact displayed ref. A nil
// callback disables reading independently of statistics and disclosure.
func ContextCapacity(c *ui.Context, s *ContextCapacityState, read func(ContextRead)) ui.Element {
	return ContextCapacityWith(c, s, ContextCapacityOptions{Read: read})
}

type contextCapacityCatRow struct {
	key         usageItemKey
	trackIndex  int
	cat         ContextCategory
	addressable bool
	color       ui.Color
	amount      string
	share       string
}

type contextCapacityBudgetRow struct {
	key        usageItemKey
	trackIndex int
	label      string
	amount     string
	share      string
	isReserve  bool
}

type contextCapacityLayoutData struct {
	items       []usageTrackItem
	denominator float64
	catRows     []contextCapacityCatRow
	bufRow      *contextCapacityBudgetRow
	remRow      *contextCapacityBudgetRow
	hasDetails  bool
}

func buildContextCapacityData(c *ui.Context, v ContextSnapshot, o ContextCapacityOptions, ratio float64, known bool) contextCapacityLayoutData {
	tok := theme.TokensOf(c)
	tone := contextPercentTone(tok, ratio, known).Mark
	counts := contextCategoryIDCounts(v.Categories)

	catRows := make([]contextCapacityCatRow, 0, len(v.Categories))
	catTrackItems := make([]usageTrackItem, 0, len(v.Categories))
	catsValid := len(v.Categories) > 0 && v.CategoriesComparable
	catSum := 0.0

	for i, cat := range v.Categories {
		key, addressable := contextCategoryKey(i, cat.ID, counts)
		color := contextCapacityCategoryColor(tok.Accent, i, cat)
		amt := contextCapacityAmount(cat.Value)
		share := "—"
		if cat.Percent != "" && v.Window.Known && contextFinite(v.Window.Amount) && v.Window.Amount > 0 && cat.Value.Known && contextFinite(cat.Value.Amount) && cat.Value.Amount >= 0 {
			share = cat.Percent
		} else if v.CategoriesComparable {
			share = contextUsagePercent(cat.Value, v.Window)
		}
		catRows = append(catRows, contextCapacityCatRow{
			key:         key,
			trackIndex:  -1,
			cat:         cat,
			addressable: addressable,
			color:       color,
			amount:      amt,
			share:       share,
		})
		if !contextWindowAmountValid(cat.Value) {
			catsValid = false
		} else {
			catSum += cat.Value.Amount
			catTrackItems = append(catTrackItems, usageTrackItem{
				key:         key,
				label:       cat.Name,
				value:       cat.Value.Amount,
				color:       color,
				amountLabel: amt,
			})
		}
	}

	var items []usageTrackItem
	denominator := 0.0
	if known {
		denominator = v.Window.Amount
		if ratio > 1 {
			items = []usageTrackItem{{
				key:         usageItemKey{kind: 2},
				label:       i18n.Text(c, "capacityUsed", nil),
				value:       v.Window.Amount,
				color:       tone,
				amountLabel: contextCapacityAmount(v.Used),
			}}
		} else {
			useCatTrack := false
			if catsValid && contextFinite(catSum) && catSum <= v.Window.Amount*(1+usageRelativeTolerance) {
				if v.CategoriesEstimated {
					useCatTrack = true
				} else if contextUsageMatches(catSum, v.Used.Amount) {
					useCatTrack = true
				}
			}
			if useCatTrack {
				for i := range catTrackItems {
					catRows[i].trackIndex = len(items)
					items = append(items, catTrackItems[i])
				}
			} else if v.Used.Amount > 0 {
				items = append(items, usageTrackItem{
					key:         usageItemKey{kind: 2},
					label:       i18n.Text(c, "capacityUsed", nil),
					value:       v.Used.Amount,
					color:       tone,
					amountLabel: contextCapacityAmount(v.Used),
				})
			}
		}
	}

	var bufRow *contextCapacityBudgetRow
	var reserveValid, budgetComplete bool
	if known && ratio <= 1 {
		reserveValid, budgetComplete = contextUsageBudget(v, o.Buffer)
	}
	bufKey := usageItemKey{kind: 3}
	bufLabel := ""
	bufAmt := ""
	bufTrackValid := false
	if o.Buffer != nil {
		bufLabel = o.ReserveLabel
		if bufLabel == "" {
			bufLabel = i18n.Text(c, "usageBuffer", nil)
		}
		bufAmt = contextCapacityAmount(*o.Buffer)
		bufTrackValid = reserveValid && o.Buffer.Amount > 0
		if bufTrackValid && v.CategoriesEstimated {
			// Estimates use an independent scope. Draw a reserve only when it
			// also fits beside the portions actually plotted.
			total := o.Buffer.Amount
			for _, item := range items {
				total += item.value
			}
			bufTrackValid = total-v.Window.Amount <= usageRelativeTolerance*v.Window.Amount
		}
		bufRow = &contextCapacityBudgetRow{
			key:        bufKey,
			trackIndex: -1,
			label:      bufLabel,
			amount:     bufAmt,
			share:      contextUsagePercent(*o.Buffer, v.Window),
			isReserve:  true,
		}
	}

	var remRow *contextCapacityBudgetRow
	remKey := usageItemKey{kind: 1}
	if contextWindowAmountValid(v.Remaining) {
		remLabel := i18n.Text(c, "capacityAvailable", nil)
		remAmt := contextCapacityAmount(v.Remaining)
		remRow = &contextCapacityBudgetRow{
			key:        remKey,
			trackIndex: -1,
			label:      remLabel,
			amount:     remAmt,
			share:      contextUsagePercent(v.Remaining, v.Window),
		}
		if budgetComplete && !v.CategoriesEstimated {
			remRow.trackIndex = len(items)
			items = append(items, usageTrackItem{
				key:         remKey,
				label:       remLabel,
				value:       v.Remaining.Amount,
				color:       meterEmptyTrackColor(tok, true),
				amountLabel: remAmt,
			})
		}
	}

	if bufRow != nil && bufTrackValid {
		bufRow.trackIndex = len(items)
		items = append(items, usageTrackItem{
			key:         bufKey,
			label:       bufLabel,
			value:       o.Buffer.Amount,
			color:       tok.Text.Tertiary,
			amountLabel: bufAmt,
		})
	}

	hasDetails := len(catRows) > 0 || bufRow != nil || remRow != nil || v.Detail != ""
	return contextCapacityLayoutData{
		items:       items,
		denominator: denominator,
		catRows:     catRows,
		bufRow:      bufRow,
		remRow:      remRow,
		hasDetails:  hasDetails,
	}
}

// ContextCapacityWith builds a native focusable capacity trigger and anchored
// summary configured by o. Read runs only on activation with the exact
// displayed ref; a nil callback disables reading independently of statistics
// and disclosure.
func ContextCapacityWith(c *ui.Context, s *ContextCapacityState, o ContextCapacityOptions) ui.Element {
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
	if !s.open {
		local.inspection = usageInspection{}
	}
	local.compaction.observe(c.Now(), comp)

	return root.Children(func() {
		c.Key("trigger")
		style := button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: o.Compact, ReduceMotion: reduced}
		b := button.StyleButton(c, ui.ButtonBase(c), style).Bind(&s.anchor).
			Label(label).HasPopup(ui.PopupDialog).Expanded(s.open)
		if s.open && !b.IsDisabled() {
			b.Background(tok.Surface.Pressed)
		}
		if o.Compact && !s.open {
			tip := label
			if running {
				tip = i18n.Text(c, "capacityCompactingTooltip", nil)
			} else if known && v.Used.Text != "" && v.Window.Text != "" {
				tip += " · " + v.Used.Text + " / " + v.Window.Text
			}
			b.Tooltip(tip)
		}
		b.Children(func() {
			contextRingRender(c, ui.Box(c), v, running, reduced)
			if !o.Compact {
				contextPercent(c, v, !reduced)
			}
		}).OnClick(func() { s.open = !s.open })

		if comp.Phase != ContextCompactionIdle || comp.Detail != "" {
			contextWindowStatus(c, comp)
		}

		c.Key(contextCapacityPopoverKey{s})
		surface.PopoverWith(c, b, &s.open, surface.PopoverOptions{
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
	data := buildContextCapacityData(c, v, o, ratio, known)
	inspect.reconcile(data.items)

	inspection := capacityInspection{hovered: -1, focused: -1}
	ratioText := contextCapacityAmount(v.Used) + " / " + contextCapacityAmount(v.Window)
	inspectionSlot := renderCapacityHero(c, v, ratioText, ratio, known, running, reduced, tok)
	cells := renderCapacityPopoverTrack(c, v, data, local, comp, &inspection, ratioText, ratio, known, reduced, tok)
	rowIndices, rowMarks, rowBackgrounds := renderCapacityDetails(c, s, v, data, local, o.Read, &inspection, tok)
	// Resolve the highlight and update the header without moving the track or actions.
	active := inspect.active(data.items, inspection.hovered, inspection.focused)
	if !s.expanded && active >= 0 && active < len(data.items) {
		item := data.items[active]
		inspectionSlot.Children(func() {
			dot := ui.Box(c).Size(6, 6).Radius(tok.Radius.Micro).Shrink(0).AccessHidden(true)
			if item.key.kind == 3 {
				surf := tok.Surface.Subtle
				ink := tok.Text.Tertiary
				dot.Draw(func(p *ui.Painter, r ui.Rect) { usageReservePaint(p, r, ink, surf, 2) })
			} else {
				dot.Background(item.color)
			}
			caption := item.label + " · " + item.amountLabel
			reading := ContextAmount{Known: true, Amount: item.value}
			if item.key.kind == 2 {
				reading = v.Used
			}
			if share := contextUsagePercent(reading, v.Window); share != "—" {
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

	renderCapacityFooter(c, s, v, o, local, comp, data.hasDetails, known, reduced, paused, tok)
}

func renderCapacityHero(c *ui.Context, v ContextSnapshot, ratioText string, ratio float64, known, running, reduced bool, tok theme.Tokens) (inspectionSlot ui.Element) {
	c.Key("hero")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		contextPercent(c, v, !reduced).FontSize(tok.Typography.Heading).FontWeight(600).Shrink(0).SingleLine()
		switch {
		case running:
			ui.Box(c).Padding(1, 6).Radius(theme.RadiusPill).Background(tok.Status.Info.Surface).Shrink(0).Children(func() {
				ui.Text(c, i18n.Text(c, "windowCompacting", nil)).FontSize(max(float32(10), tok.Typography.Micro-0.5)).FontWeight(600).TextColor(tok.Status.Info.Text).SingleLine()
			})
		case known && ratio > 1:
			ui.Box(c).Padding(1, 6).Radius(theme.RadiusPill).Background(tok.Status.Danger.Surface).Shrink(0).Children(func() {
				ui.Text(c, i18n.Text(c, "capacityOverBadge", nil)).FontSize(max(float32(10), tok.Typography.Micro-0.5)).FontWeight(600).TextColor(tok.Status.Danger.Text).SingleLine()
			})
		}
		inspectionSlot = ui.Row(c).Width(0).Grow(1).MinWidth(0).Height(16).AlignItems(ui.Center).
			Gap(4).Clip().IgnoreInput(true)
		ui.Text(c, ratioText).MinWidth(0).FontSize(tok.Typography.Caption - 0.5).FontFeatures("tnum").
			TextColor(tok.Text.Tertiary).TextAlign(ui.End).SingleLine().Tooltip(ratioText).Selectable()
	})

	return inspectionSlot
}

func renderCapacityPopoverTrack(c *ui.Context, v ContextSnapshot, data contextCapacityLayoutData, local *contextCapacityLocal, comp ContextCompaction, inspection *capacityInspection, ratioText string, ratio float64, known, reduced bool, tok theme.Tokens) (cells []ui.Element) {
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
		} else if len(data.items) == 0 {
			capacityTrack(c, contextCapacityTrackHeight).Background(meterEmptyTrackColor(tok, false)).
				Role(ui.RoleMeter).Range(0, data.denominator, 0).Label(meterLabel)
		} else {
			trackOpts := usageTrackOptions{
				Height:             contextCapacityTrackHeight,
				Gap:                1.5,
				Used:               v.Used.Amount,
				Limit:              data.denominator,
				Label:              meterLabel,
				Keyboard:           false,
				Saturate:           true,
				ReduceMotion:       reduced,
				TransitionDuration: 1100 * time.Millisecond,
			}
			if running {
				epoch, surfaceCol, outline := local.compaction.phaseAt, tok.Surface.Base, tok.Border.Strong
				targets := comp.Targets
				trackOpts.decorate = func(p *ui.Painter, box ui.Rect, item usageTrackItem, still bool) {
					if item.key.kind == 1 || item.key.kind == 3 {
						return
					}
					if len(targets) > 0 {
						amount := contextWindowTarget(item, targets)
						if amount == 0 {
							return
						}
						box.W *= float32(amount / item.value)
					}
					paintCompactionStrip(p, ambientPace, box, item.color, surfaceCol, outline, epoch, still)
				}
			}
			track, parts := usageTrack(c, data.items, data.denominator, inspect, &inspection.hovered, &inspection.focused, trackOpts)
			track.Background(meterEmptyTrackColor(tok, true)).Radius(capacityTrackRadius(contextCapacityTrackHeight, tok.Radius.Control))
			cells = parts
		}
	})

	return cells
}

func renderCapacityDetails(c *ui.Context, s *ContextCapacityState, v ContextSnapshot, data contextCapacityLayoutData, local *contextCapacityLocal, read func(ContextRead), inspection *capacityInspection, tok theme.Tokens) (rowIndices []int, rowMarks, rowBackgrounds []ui.Element) {
	if !s.expanded || !data.hasDetails {
		return nil, nil, nil
	}
	c.Key("details-sep")
	ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).AccessHidden(true)

	c.Key("details")
	ui.Column(c).FillWidth().MinWidth(0).Gap(2).Children(func() {
		for _, row := range data.catRows {
			r := row
			rowEl, clickable := contextCategoryReadRow(c, s, v.Ref, r, read)
			if r.trackIndex >= 0 {
				if rowEl.Hovered() {
					inspection.hovered = r.trackIndex
				}
				if clickable && rowEl.Focused() {
					inspection.focused = r.trackIndex
				}
			}
			rowEl.Children(func() {
				bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).
					Radius(tok.Radius.Control).Background(tok.Surface.Hover).AccessHidden(true)
				if r.trackIndex < 0 {
					if clickable && (rowEl.Hovered() || rowEl.Focused()) {
						bg.Opacity(1)
					} else {
						bg.Opacity(0)
					}
				}
				ui.Row(c).FillWidth().MinWidth(0).Padding(2, 6).Gap(7).AlignItems(ui.Center).ZIndex(1).Children(func() {
					mark := ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Shrink(0).Background(r.color).AccessHidden(true)
					if r.trackIndex >= 0 {
						rowIndices = append(rowIndices, r.trackIndex)
						rowMarks = append(rowMarks, mark)
						rowBackgrounds = append(rowBackgrounds, bg)
					}
					ui.Text(c, r.cat.Name).Grow(1).MinWidth(0).SingleLine().FontSize(tok.Typography.Caption).TextColor(tok.Text.Primary).AccessHidden(clickable)
					amtEl := ui.Text(c, r.amount).Width(52).MinWidth(0).Shrink(0).SingleLine().
						FontSize(tok.Typography.Caption - 0.5).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Tertiary).AccessHidden(clickable)
					if r.cat.Value.Quality != "" && !strings.Contains(r.amount, r.cat.Value.Quality) {
						amtEl.Tooltip(r.amount + " · " + r.cat.Value.Quality)
					}
					ui.Text(c, r.share).Width(44).MinWidth(0).Shrink(0).SingleLine().
						FontSize(tok.Typography.Caption - 0.5).FontWeight(500).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Primary).AccessHidden(clickable)
				})
			})
		}

		if data.bufRow != nil || data.remRow != nil {
			if len(data.catRows) > 0 {
				c.Key("budget-sep")
				ui.Box(c).FillWidth().Height(1).Margin(3, 0).Background(tok.Border.Hairline).AccessHidden(true)
			}
			for _, brow := range []*contextCapacityBudgetRow{data.bufRow, data.remRow} {
				if brow == nil {
					continue
				}
				br := brow
				c.Key(br.key)
				rowEl := ui.Row(c).FillWidth().MinWidth(0).MinHeight(24).Radius(tok.Radius.Control)
				if !br.isReserve {
					local.compaction.describeLastReceipt(c, rowEl)
				}
				if br.trackIndex >= 0 && rowEl.Hovered() {
					inspection.hovered = br.trackIndex
				}
				rowEl.Children(func() {
					bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).
						Radius(tok.Radius.Control).Background(tok.Surface.Hover).AccessHidden(true)
					if br.trackIndex < 0 {
						bg.Opacity(0)
					}
					ui.Row(c).FillWidth().MinWidth(0).Padding(2, 6).Gap(7).AlignItems(ui.Center).ZIndex(1).Children(func() {
						mark := ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Shrink(0).AccessHidden(true)
						if br.isReserve {
							surf := tok.Surface.Subtle
							ink := tok.Text.Tertiary
							mark.Draw(func(p *ui.Painter, r ui.Rect) { usageReservePaint(p, r, ink, surf, 2) })
						} else {
							mark.Background(meterEmptyTrackColor(tok, false))
						}
						if br.trackIndex >= 0 {
							rowIndices = append(rowIndices, br.trackIndex)
							rowMarks = append(rowMarks, mark)
							rowBackgrounds = append(rowBackgrounds, bg)
						}
						ui.Text(c, br.label).Grow(1).MinWidth(0).SingleLine().FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
						ui.Text(c, br.amount).Width(52).MinWidth(0).Shrink(0).SingleLine().
							FontSize(tok.Typography.Caption - 0.5).FontFeatures("tnum").TextAlign(ui.End).TextColor(tok.Text.Tertiary)
						ui.Text(c, br.share).Width(44).MinWidth(0).Shrink(0).SingleLine().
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
		ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).AccessHidden(true)

		c.Key("footer")
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Wrap().Gap(8).Children(func() {
			if hasDetails || canReadFull {
				ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
					if hasDetails {
						c.Key("toggle-details")
						toggleLabel := i18n.Text(c, "capacityExpandDetails", nil)
						if s.expanded {
							toggleLabel = i18n.Text(c, "capacityCollapseDetails", nil)
						}
						tb := ui.ButtonBase(c).Size(28, 28).Radius(tok.Radius.Control).
							AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
							Label(toggleLabel).Tooltip(toggleLabel).Expanded(s.expanded)
						fg := tok.Text.Tertiary
						switch {
						case tb.Pressed():
							tb.Background(tok.Surface.Pressed)
							fg = tok.Text.Primary
						case s.expanded:
							if tb.Hovered() || tb.Focused() {
								tb.Background(tok.Selection.SurfaceHover)
							} else {
								tb.Background(tok.Surface.Pressed)
							}
							fg = tok.Text.Primary
						case tb.Hovered() || tb.Focused():
							tb.Background(tok.Surface.Hover)
							fg = tok.Text.Primary
						}
						tb.Children(func() {
							ui.Icon(c, icons.List()).Size(14, 14).TextColor(fg).Shrink(0).AccessHidden(true)
						}).OnClick(func() { s.expanded = !s.expanded })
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
					s.open = false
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
	ratio, known := contextPercentRatio(v)
	total := v.Window.Amount
	tok := theme.TokensOf(c)
	tone := contextPercentTone(tok, ratio, known).Mark
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
		unknown := !v.Window.Known || !contextFinite(total) || total <= 0
		categories := len(v.Categories) > 0 && v.CategoriesComparable
		if !known && !categories {
			unknown = true
		}
		if unknown {
			capacityTrack(c, 8).Background(meterEmptyTrackColor(tok, true)).Role(ui.RoleGroup).Label(i18n.Text(c, "capacityUnknown", nil))
		} else if known && ratio > 1 {
			// This is observed overage, not an invalid category decomposition.
			status.CompositionTrack(c, total, []status.CompositionPart{{Amount: total, Color: tone}}, "")
		} else {
			parts := make([]status.CompositionPart, 0, len(v.Categories)+1)
			if categories {
				for i, cat := range v.Categories {
					amount := math.NaN()
					if cat.Value.Known {
						amount = cat.Value.Amount
					}
					parts = append(parts, status.CompositionPart{Amount: amount, Color: contextCapacityCategoryColor(tok.Accent, i, cat)})
				}
			} else {
				parts = append(parts, status.CompositionPart{Amount: v.Used.Amount, Color: tone})
			}
			status.CompositionTrack(c, total, parts, i18n.Text(c, "capacityCompositionUnknown", nil))
		}
		notice := ""
		if !known {
			notice = i18n.Text(c, "capacityUnknown", nil)
		} else if ratio > 1 {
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
