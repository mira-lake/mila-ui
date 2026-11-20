package meter

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	contextCapacityPopoverWidth float32 = 296
	contextCapacityTrackHeight  float32 = 7
)

type contextCapacityLocal struct {
	inspection  usageInspection
	operationID string
	phase       ContextCompactionPhase
	phaseAt     time.Time
	lastReceipt ContextCompaction
}

// ContextRef identifies the original program, session, window incarnation and
// confirmed snapshot (or request). Source changes require a new snapshot ID.
type ContextRef struct{ Program, Session, Window, Snapshot, Request, Source string }

// ContextAmount preserves caller formatting and precision. Amount is used for
// capacity geometry and occupancy tone, in the same unit as Window.
// Unknown is not zero.
type ContextAmount struct {
	Known         bool
	Amount        float64
	Text, Quality string
}

// ContextCategory is a non-overlapping estimate from the snapshot's scope.
// ID must be nonempty, unique within the snapshot, and stable across updates.
// Unaddressable categories are displayed without category actions.
// Percent is caller formatted against the maximum window, never category sum.
// Color may be transparent to use the shared theme sequence.
// Readable alone is insufficient: the host must also provide a Read callback.
type ContextCategory struct {
	ID, Name, Percent string
	Value             ContextAmount
	Color             ui.Color
	Readable          bool
}

// ContextSnapshot contains host-owned observations, not collected live data.
// Scope names the program/session; Basis names “最近确认快照” or “最近一次请求”.
// At includes time/zone; Detail explains partial/stale coverage. Body describes
// availability independently of totals/categories. CategoriesComparable asserts
// common source, snapshot, unit and non-overlap for charting categories together.
// Readable controls full reading independently of each category.
// Percent optionally supplies host formatting for the same Used/Window reading.
// Remaining is supplied by the host, never inferred from category estimates.
// CategoriesEstimated makes ContextUsage and ContextWindow chart the independent
// readable-content estimate against Window, without reconciling it to Used or
// labelling unfilled space as available. CategoriesComparable is still required.
type ContextSnapshot struct {
	Readable                                             bool
	Ref                                                  ContextRef
	Scope, Basis, At, Detail, Body, Percent, SourceLabel string
	Used, Window, Remaining                              ContextAmount
	Categories                                           []ContextCategory
	CategoriesComparable                                 bool
	CategoriesEstimated                                  bool
}

// ContextRead is an immutable reading intent for the original snapshot. Empty
// Category requests full context; it does not execute a model or compression.
type ContextRead struct {
	Ref      ContextRef
	Category string
}

// ContextCapacityState belongs to one original object/window. Retain it while
// hidden. Updates preserve category disclosure; disposal belongs to the host.
// No Context or Element is retained.
type ContextCapacityState struct {
	snapshot       ContextSnapshot
	open, expanded bool
	anchor         ui.Handle
}

// NewContextCapacityState initializes once outside rendering.
func NewContextCapacityState(snapshot ContextSnapshot) *ContextCapacityState {
	snapshot.Categories = slices.Clone(snapshot.Categories)
	return &ContextCapacityState{snapshot: snapshot}
}

// Snapshot returns a detached value, including detached categories.
func (s *ContextCapacityState) Snapshot() ContextSnapshot {
	v := s.snapshot
	v.Categories = slices.Clone(v.Categories)
	return v
}

// Update replaces observations on the owning UI thread, normally through the
// original Window.Update. expected must still be current, and the original
// program/session/window cannot change. The host additionally rejects obsolete
// source revisions and requests before publishing. No selection is consulted.
func (s *ContextCapacityState) Update(expected ContextRef, next ContextSnapshot) bool {
	old := s.snapshot.Ref
	if expected != old || next.Ref.Program != old.Program || next.Ref.Session != old.Session || next.Ref.Window != old.Window {
		return false
	}
	next.Categories = slices.Clone(next.Categories)
	s.snapshot = next
	return true
}

// Close dismisses only local presentation, preserving disclosure preference.
func (s *ContextCapacityState) Close() { s.open = false }

// ContextRatio returns used capacity divided by the window capacity.
// The boolean is false for unknown, non-finite or invalid amounts. Valid ratios
// may exceed one; this function does not clamp over-capacity observations.
func ContextRatio(v ContextSnapshot) (float64, bool) {
	if !v.Used.Known || !v.Window.Known || !contextFinite(v.Used.Amount) || !contextFinite(v.Window.Amount) || v.Used.Amount < 0 || v.Window.Amount <= 0 {
		return 0, false
	}
	ratio := v.Used.Amount / v.Window.Amount
	return ratio, contextFinite(ratio)
}
func contextFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// ContextCapacityOptions configures ContextCapacityWith. Compact renders a
// 28-DIP ring-only icon trigger with an automatic occupancy tooltip.
// Compaction, OnCompact, CompactDisabled, ReserveLabel and ReduceMotion share
// ContextWindowOptions's host-owned compaction contract; Compacting remains a
// shorthand for ContextCompactionRunning when Compaction.Phase is Idle.
// Activating the PixelButton quick-compact action closes the popover and
// invokes OnCompact; reopening the popover while running displays the active
// compacting state and target pulse. Buffer optionally shows reserved capacity
// in the track and expanded budget rows without adding it to observed Used.
// Placement and Appearance forward directly to surface.PopoverWith.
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
	Appearance      *theme.Appearance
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
	t := c.Theme()
	tone := contextPercentTone(c, ratio, known)
	counts := contextCategoryIDCounts(v.Categories)

	catRows := make([]contextCapacityCatRow, 0, len(v.Categories))
	catTrackItems := make([]usageTrackItem, 0, len(v.Categories))
	catsValid := len(v.Categories) > 0 && v.CategoriesComparable
	catSum := 0.0

	for i, cat := range v.Categories {
		key, addressable := contextCategoryKey(i, cat.ID, counts)
		color := contextCapacityCategoryColor(i, cat)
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
		if !cat.Value.Known || !contextFinite(cat.Value.Amount) || cat.Value.Amount < 0 {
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
				} else if math.Abs(catSum-v.Used.Amount) <= usageRelativeTolerance*max(1, v.Used.Amount) {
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
	bufKey := usageItemKey{kind: 3}
	bufLabel := ""
	bufAmt := ""
	bufTrackValid := false
	bufVal := 0.0
	if o.Buffer != nil {
		bufLabel = o.ReserveLabel
		if bufLabel == "" {
			bufLabel = i18n.Text(c, "usageBuffer", nil)
		}
		bufAmt = contextCapacityAmount(*o.Buffer)
		if known && ratio <= 1 && o.Buffer.Known && contextFinite(o.Buffer.Amount) && o.Buffer.Amount >= 0 && v.Used.Amount+o.Buffer.Amount <= v.Window.Amount*(1+usageRelativeTolerance) {
			bufTrackValid = o.Buffer.Amount > 0
			bufVal = o.Buffer.Amount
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
	if v.Remaining.Known && contextWindowAmountValid(v.Remaining) {
		remLabel := i18n.Text(c, "capacityAvailable", nil)
		remAmt := contextCapacityAmount(v.Remaining)
		remRow = &contextCapacityBudgetRow{
			key:        remKey,
			trackIndex: -1,
			label:      remLabel,
			amount:     remAmt,
			share:      contextUsagePercent(v.Remaining, v.Window),
		}
		if known && ratio <= 1 && !v.CategoriesEstimated && (o.Buffer == nil || (o.Buffer.Known && contextFinite(o.Buffer.Amount) && o.Buffer.Amount >= 0)) &&
			math.Abs(v.Used.Amount+bufVal+v.Remaining.Amount-v.Window.Amount) <= usageRelativeTolerance*v.Window.Amount {
			remRow.trackIndex = len(items)
			items = append(items, usageTrackItem{
				key:         remKey,
				label:       remLabel,
				value:       v.Remaining.Amount,
				color:       t.Border.Alpha(0.65),
				amountLabel: remAmt,
			})
		}
	}

	if bufRow != nil && bufTrackValid {
		bufRow.trackIndex = len(items)
		items = append(items, usageTrackItem{
			key:         bufKey,
			label:       bufLabel,
			value:       bufVal,
			color:       t.TextMuted,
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
	v := s.snapshot
	ratio, known := contextPercentRatio(v)
	percent := contextPercentText(c, v, ratio, known)
	label := i18n.Text(c, "capacityTrigger", map[string]any{"percent": percent})
	comp := contextCapacityCompaction(o)
	running := comp.Phase == ContextCompactionRunning

	root := ui.Row(c).Shrink(0).AlignItems(ui.Center)
	local := ui.Local(root, "context-capacity", func() contextCapacityLocal { return contextCapacityLocal{} })
	if !s.open {
		local.inspection = usageInspection{}
	}
	if local.operationID != comp.ID || local.phase != comp.Phase {
		local.operationID = comp.ID
		local.phase = comp.Phase
		local.phaseAt = c.Now()
	}
	switch comp.Phase {
	case ContextCompactionDone, ContextCompactionFailed, ContextCompactionCancelled:
		local.lastReceipt = ContextCompaction{Phase: comp.Phase, Detail: comp.Detail, Released: comp.Released}
	}

	return root.Children(func() {
		c.Key("trigger")
		style := button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: o.Compact}
		b := button.StyleButton(c, ui.ButtonBase(c), style).Bind(&s.anchor).
			Label(label).HasPopup(ui.PopupDialog).Expanded(s.open)
		if s.open && !b.IsDisabled() {
			b.Background(c.Theme().SurfacePressed)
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
			contextRingRender(c, v, running, o.ReduceMotion)
			if !o.Compact {
				ContextPercent(c, v)
			}
		}).OnClick(func() { s.open = !s.open })

		if comp.Phase != ContextCompactionIdle || comp.Detail != "" {
			contextWindowStatus(c, comp)
		}

		c.Key("popover")
		surface.PopoverWith(c, b, &s.open, surface.PopoverOptions{
			Placement:  o.Placement,
			Width:      contextCapacityPopoverWidth,
			Padding:    14,
			Gap:        10,
			Appearance: o.Appearance,
		}, func() {
			renderContextCapacityPopover(c, s, v, o, comp, local, ratio, known)
		})
	})
}

func renderContextCapacityPopover(c *ui.Context, s *ContextCapacityState, v ContextSnapshot, o ContextCapacityOptions, comp ContextCompaction, local *contextCapacityLocal, ratio float64, known bool) {
	t := c.Theme()
	read := o.Read
	inspect := &local.inspection
	running := comp.Phase == ContextCompactionRunning
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	data := buildContextCapacityData(c, v, o, ratio, known)
	inspect.reconcile(data.items)

	hovered, focused := -1, -1
	var cells []ui.Element
	// Collect highlights for this build pass, then apply them after all rows
	// have contributed their hover and keyboard focus.
	var rowMarks, rowBackgrounds []ui.Element
	var rowIndices []int

	// Level 1 · Hero header: percentage + semantic tag/compacting/over-limit badge on left, used / window on right.
	c.Key("hero")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(8).Children(func() {
		ui.Row(c).AlignItems(ui.Baseline).Gap(6).Shrink(0).Children(func() {
			ContextPercent(c, v).FontSize(20).FontWeight(600).Shrink(0).SingleLine()
			switch {
			case running:
				ui.Box(c).Padding(1, 6).Radius(99).Background(t.Accent.Alpha(0.14)).Shrink(0).Children(func() {
					ui.Text(c, i18n.Text(c, "windowCompacting", nil)).FontSize(10.5).FontWeight(600).TextColor(t.Accent).SingleLine()
				})
			case known && ratio > 1:
				ui.Box(c).Padding(1, 6).Radius(99).Background(t.Danger.Alpha(0.14)).Shrink(0).Children(func() {
					ui.Text(c, i18n.Text(c, "capacityOverBadge", nil)).FontSize(10.5).FontWeight(600).TextColor(t.Danger).SingleLine()
				})
			default:
				ui.Text(c, i18n.Text(c, "capacityContextLabel", nil)).FontSize(11).FontWeight(500).TextColor(t.TextMuted).SingleLine()
			}
		})
		ratioText := contextCapacityAmount(v.Used) + " / " + contextCapacityAmount(v.Window)
		ui.Text(c, ratioText).Grow(1).MinWidth(0).FontSize(11.5).FontFeatures("tnum").
			TextColor(t.TextMuted).TextAlign(ui.End).SingleLine().Tooltip(ratioText).Selectable()
	})

	// Level 1 · Interactive segmented capacity track + hover micro-caption.
	var tipSlot ui.Element
	c.Key("track-wrap")
	ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
		if !known {
			capacityTrack(c, contextCapacityTrackHeight).Background(t.Border).
				Role(ui.RoleGroup).Label(i18n.Text(c, "capacityUnknown", nil))
			ui.Text(c, i18n.Text(c, "capacityUnknown", nil)).FontSize(11).TextColor(t.TextMuted).Role(ui.RoleStatus)
		} else if len(data.items) == 0 {
			meterLabel := i18n.Text(c, "capacityContextLabel", nil) + " · " + contextPercentText(c, v, ratio, known) + " · " + contextCapacityAmount(v.Used) + " / " + contextCapacityAmount(v.Window)
			capacityTrack(c, contextCapacityTrackHeight).Background(t.Border).
				Role(ui.RoleMeter).Range(0, data.denominator, 0).Label(meterLabel)
		} else {
			meterLabel := i18n.Text(c, "capacityContextLabel", nil) + " · " + contextPercentText(c, v, ratio, known) + " · " + contextCapacityAmount(v.Used) + " / " + contextCapacityAmount(v.Window)
			trackOpts := usageTrackOptions{
				Height:             contextCapacityTrackHeight,
				Gap:                1.5,
				Used:               min(v.Used.Amount, data.denominator),
				Limit:              data.denominator,
				Label:              meterLabel,
				Keyboard:           false,
				ReduceMotion:       reduced,
				TransitionDuration: 1100 * time.Millisecond,
			}
			if running {
				paused := c.WindowHidden() || !c.WindowActive()
				epoch, surfaceCol, outline := local.phaseAt, t.Surface, t.Text.Alpha(.55)
				targets := comp.Targets
				trackOpts.decorate = func(p *ui.Painter, box ui.Rect, item usageTrackItem) {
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
					if reduced {
						p.Stroke(box, outline, 1, 1/p.Scale())
						return
					}
					if paused {
						return
					}
					p.Fill(box, item.color.Mix(surfaceCol, contextWindowPulse(p.Now().Sub(epoch).Seconds())), 0)
					p.AnimationFrameRate(30)
				}
			}
			track, parts := usageTrack(c, data.items, data.denominator, inspect, &hovered, &focused, trackOpts)
			track.Background(t.Border.Alpha(0.65)).Radius(capacityTrackRadius(contextCapacityTrackHeight))
			cells = parts
		}
		tipSlot = ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6)
	})

	// Level 2 · Expanded breakdown table, optional reserve/remaining budget, and readable actions.
	if s.expanded && data.hasDetails {
		c.Key("details-sep")
		ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.65)).AccessHidden(true)

		c.Key("details")
		ui.Column(c).FillWidth().MinWidth(0).Gap(2).Children(func() {
			for _, row := range data.catRows {
				r := row
				c.Key(r.key)
				rowLabel := r.cat.Name + ", " + r.amount
				if r.cat.Value.Quality != "" && !strings.Contains(r.amount, r.cat.Value.Quality) {
					rowLabel += ", " + r.cat.Value.Quality
				}
				if r.share != "—" {
					rowLabel += ", " + r.share
				}

				var rowEl ui.Element
				clickable := r.addressable && r.cat.Readable && read != nil
				if clickable {
					rowEl = ui.ButtonBase(c).FillWidth().MinWidth(0).MinHeight(24).Padding(0).Radius(6).
						Label(rowLabel).Cursor(ui.CursorPointer).
						OnClick(func() { read(ContextRead{Ref: v.Ref, Category: r.cat.ID}) })
				} else {
					rowEl = ui.Row(c).FillWidth().MinWidth(0).MinHeight(24).Radius(6)
				}
				if r.trackIndex >= 0 {
					if rowEl.Hovered() {
						hovered = r.trackIndex
					}
					if clickable && rowEl.Focused() {
						focused = r.trackIndex
					}
				}
				rowEl.Children(func() {
					bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).
						Radius(6).Background(t.SurfaceHover).AccessHidden(true)
					if r.trackIndex < 0 {
						if clickable && (rowEl.Hovered() || rowEl.Focused()) {
							bg.Opacity(1)
						} else {
							bg.Opacity(0)
						}
					}
					ui.Row(c).FillWidth().MinWidth(0).Padding(2, 6).Gap(7).AlignItems(ui.Center).ZIndex(1).Children(func() {
						mark := ui.Box(c).Size(7, 7).Radius(2).Shrink(0).Background(r.color).AccessHidden(true)
						if r.trackIndex >= 0 {
							rowMarks = append(rowMarks, mark)
							rowBackgrounds = append(rowBackgrounds, bg)
							rowIndices = append(rowIndices, r.trackIndex)
						}
						ui.Text(c, r.cat.Name).Grow(1).MinWidth(0).SingleLine().FontSize(12).TextColor(t.Text).AccessHidden(clickable)
						amtEl := ui.Text(c, r.amount).Width(52).MinWidth(0).Shrink(0).SingleLine().
							FontSize(11.5).FontFeatures("tnum").TextAlign(ui.End).TextColor(t.TextMuted).AccessHidden(clickable)
						if r.cat.Value.Quality != "" && !strings.Contains(r.amount, r.cat.Value.Quality) {
							amtEl.Tooltip(r.amount + " · " + r.cat.Value.Quality)
						}
						ui.Text(c, r.share).Width(44).MinWidth(0).Shrink(0).SingleLine().
							FontSize(11.5).FontWeight(500).FontFeatures("tnum").TextAlign(ui.End).TextColor(t.Text).AccessHidden(clickable)
					})
				})
			}

			if data.bufRow != nil || data.remRow != nil {
				if len(data.catRows) > 0 {
					c.Key("budget-sep")
					ui.Box(c).FillWidth().Height(1).Margin(3, 0).Background(t.Border.Alpha(0.5)).AccessHidden(true)
				}
				for _, brow := range []*contextCapacityBudgetRow{data.bufRow, data.remRow} {
					if brow == nil {
						continue
					}
					br := brow
					c.Key(br.key)
					rowEl := ui.Row(c).FillWidth().MinWidth(0).MinHeight(24).Radius(6)
					if !br.isReserve && local.lastReceipt.Phase != ContextCompactionIdle {
						receipt := i18n.Text(c, "windowLastCompaction", map[string]any{"receipt": contextWindowReceiptText(c, local.lastReceipt)})
						rowEl.Focusable().TabStop(true).Description(receipt).Tooltip(receipt)
					}
					if br.trackIndex >= 0 && rowEl.Hovered() {
						hovered = br.trackIndex
					}
					rowEl.Children(func() {
						bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).
							Radius(6).Background(t.SurfaceHover).AccessHidden(true)
						if br.trackIndex < 0 {
							bg.Opacity(0)
						}
						ui.Row(c).FillWidth().MinWidth(0).Padding(2, 6).Gap(7).AlignItems(ui.Center).ZIndex(1).Children(func() {
							mark := ui.Box(c).Size(7, 7).Radius(2).Shrink(0).AccessHidden(true)
							if br.isReserve {
								surf := t.Surface.Mix(t.Background, .5)
								ink := t.TextMuted
								mark.Draw(func(p *ui.Painter, r ui.Rect) { usageReservePaint(p, r, ink, surf, 2) })
							} else {
								mark.Background(t.Border)
							}
							if br.trackIndex >= 0 {
								rowMarks = append(rowMarks, mark)
								rowBackgrounds = append(rowBackgrounds, bg)
								rowIndices = append(rowIndices, br.trackIndex)
							}
							ui.Text(c, br.label).Grow(1).MinWidth(0).SingleLine().FontSize(12).TextColor(t.TextMuted)
							ui.Text(c, br.amount).Width(52).MinWidth(0).Shrink(0).SingleLine().
								FontSize(11.5).FontFeatures("tnum").TextAlign(ui.End).TextColor(t.TextMuted)
							ui.Text(c, br.share).Width(44).MinWidth(0).Shrink(0).SingleLine().
								FontSize(11.5).FontFeatures("tnum").TextAlign(ui.End).TextColor(t.TextMuted)
						})
					})
				}
			}

			if v.Detail != "" {
				c.Key("detail-note")
				ui.Text(c, v.Detail).FontSize(11).TextColor(t.TextMuted).Padding(4, 0, 0, 0).Selectable()
			}
		})
	}

	// Bidirectional highlight between track segments and breakdown rows, plus Level 1 hover micro-caption.
	active := inspect.active(data.items, hovered, focused)
	if !s.expanded && active >= 0 && active < len(data.items) {
		item := data.items[active]
		share := contextUsagePercent(ContextAmount{Known: true, Amount: item.value}, v.Window)
		tipSlot.Children(func() {
			dot := ui.Box(c).Size(6, 6).Radius(2).Shrink(0).AccessHidden(true)
			if item.key.kind == 3 {
				surf := t.Surface.Mix(t.Background, .5)
				ink := t.TextMuted
				dot.Draw(func(p *ui.Painter, r ui.Rect) { usageReservePaint(p, r, ink, surf, 2) })
			} else {
				dot.Background(item.color)
			}
			ui.Text(c, item.label).Grow(1).MinWidth(0).SingleLine().FontSize(11).TextColor(t.TextMuted)
			meta := item.amountLabel
			if share != "—" {
				meta += " · " + share
			}
			ui.Text(c, meta).Shrink(0).SingleLine().FontSize(11).FontFeatures("tnum").TextColor(t.TextMuted)
		})
	} else {
		tipSlot.Hidden(true)
	}

	for i, cell := range cells {
		contextUsageDim(cell, active >= 0 && i != active)
	}
	for i, index := range rowIndices {
		contextUsageDim(rowMarks[i], active >= 0 && active != index)
		fade := float32(1)
		if active == index {
			fade = 0
		}
		rowBackgrounds[i].AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: usageHoverDuration})
	}

	// Footer action strip: 28-DIP tooltip icon buttons (details + full context) on left,
	// unified PixelButton quick-compact CTA aligned with ContextWindow-02 on right.
	canReadFull := read != nil && v.Readable
	if data.hasDetails || canReadFull || o.OnCompact != nil {
		c.Key("footer-sep")
		ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.65)).AccessHidden(true)

		c.Key("footer")
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
			if data.hasDetails || canReadFull {
				ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
					if data.hasDetails {
						c.Key("toggle-details")
						toggleLabel := i18n.Text(c, "capacityExpandDetails", nil)
						if s.expanded {
							toggleLabel = i18n.Text(c, "capacityCollapseDetails", nil)
						}
						tb := ui.ButtonBase(c).Size(28, 28).Radius(t.Radius).
							AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
							Label(toggleLabel).Tooltip(toggleLabel).Expanded(s.expanded)
						fg := t.TextMuted
						switch {
						case tb.Pressed():
							tb.Background(t.SurfacePressed)
							fg = t.Text
						case s.expanded:
							if tb.Hovered() || tb.Focused() {
								tb.Background(t.SurfacePressed.Mix(t.Text, 0.06))
							} else {
								tb.Background(t.SurfacePressed)
							}
							fg = t.Text
						case tb.Hovered() || tb.Focused():
							tb.Background(t.SurfaceHover)
							fg = t.Text
						}
						tb.Children(func() {
							ui.Icon(c, icons.List()).Size(14, 14).TextColor(fg).Shrink(0).AccessHidden(true)
						}).OnClick(func() { s.expanded = !s.expanded })
					}

					if canReadFull {
						c.Key("read-context")
						readLabel := i18n.Text(c, "capacityRead", nil)
						rb := ui.ButtonBase(c).Size(28, 28).Radius(t.Radius).
							AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
							Label(readLabel).Tooltip(readLabel)
						fg := t.TextMuted
						if rb.Pressed() {
							rb.Background(t.SurfacePressed)
							fg = t.Text
						} else if rb.Hovered() || rb.Focused() {
							rb.Background(t.SurfaceHover)
							fg = t.Text
						}
						rb.Children(func() {
							ui.Icon(c, icons.Maximize2()).Size(14, 14).TextColor(fg).Shrink(0).AccessHidden(true)
						}).OnClick(func() { read(ContextRead{Ref: v.Ref}) })
					}
				})
			}

			ui.Spacer(c)

			if o.OnCompact != nil {
				c.Key("compact-context")
				compactLabel := i18n.Text(c, "windowCompact", nil)
				glyph := icons.Minimize2()
				if comp.Phase == ContextCompactionDone {
					if remaining := local.phaseAt.Add(850 * time.Millisecond).Sub(c.Now()); remaining > 0 {
						glyph = icons.Check()
						c.After(remaining)
					}
				} else if comp.Phase == ContextCompactionFailed {
					glyph = icons.CircleAlert()
				}
				if running {
					compactLabel = i18n.Text(c, "windowSummarizing", nil)
				}
				compactDisabled := !known || o.CompactDisabled
				onCompact := o.OnCompact
				cb := button.PixelButton(c, compactLabel, button.PixelButtonOptions{
					SummaryGlyph: true,
					Icon:         glyph,
					Style: button.ButtonStyle{
						Variant:      button.Neutral,
						Size:         button.Small,
						Busy:         running,
						Disabled:     compactDisabled,
						ReduceMotion: reduced,
					},
				}).MinWidth(148).OnClick(func() {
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

type contextRingLocal struct {
	initialized    bool
	lastKnown      bool
	lastRatio      float64
	lastCompacting bool
	fromColor      ui.Color
	lastColor      ui.Color
	settleAt       time.Time
	settleColor    ui.Color
}

// ContextRing draws a small capacity ring with its fill clamped to one turn.
// Unknown capacity shows a dashed track. This decorative geometry owns no input
// or accessibility label; the containing control supplies those semantics.
func ContextRing(c *ui.Context, v ContextSnapshot) {
	contextRingRender(c, v, false, false)
}

func contextRingRender(c *ui.Context, v ContextSnapshot, compacting, reduceMotion bool) {
	ratio, known := contextPercentRatio(v)
	clamped := float64(0)
	if known {
		clamped = min(1, max(0, ratio))
	}
	t := c.Theme()
	base, accent := t.Border, ContextPercentColor(c, v)
	reduced := reduceMotion || c.Preferences().ReduceMotion
	paused := c.WindowHidden() || !c.WindowActive()

	box := ui.Box(c).Size(theme.IconSmall, theme.IconSmall).Shrink(0)
	rl := ui.Local(box, "context-ring", func() contextRingLocal { return contextRingLocal{} })

	if !rl.initialized {
		rl.initialized = true
		rl.lastKnown = known
		rl.lastRatio = clamped
		rl.lastCompacting = compacting
		rl.fromColor = accent
		rl.lastColor = accent
		box.Jump("ring-ratio", float32(clamped))
		box.Jump("ring-color", 1)
	} else {
		if rl.lastKnown != known || reduced {
			box.Jump("ring-ratio", float32(clamped))
		}
		if known && !reduced && !compacting && ((rl.lastKnown && clamped <= rl.lastRatio-0.05) || (rl.lastCompacting && clamped < rl.lastRatio)) {
			rl.settleAt = c.Now()
			rl.settleColor = accent
		}
		if accent != rl.lastColor {
			rl.fromColor = rl.lastColor
			rl.lastColor = accent
			if reduced {
				box.Jump("ring-color", 1)
			} else {
				box.Jump("ring-color", 0)
			}
		}
		rl.lastKnown = known
		rl.lastRatio = clamped
		rl.lastCompacting = compacting
	}

	var displayRatio float32
	if reduced {
		displayRatio = box.Jump("ring-ratio", float32(clamped))
	} else {
		displayRatio = box.AnimateTo("ring-ratio", float32(clamped), ui.Animation{Spring: ui.SpringOptions{Duration: 1300 * time.Millisecond}})
	}
	var colorT float32
	if reduced {
		colorT = box.Jump("ring-color", 1)
	} else {
		colorT = box.AnimateTo("ring-color", 1, ui.Animation{Duration: 950 * time.Millisecond})
	}
	strokeColor := rl.fromColor.Mix(accent, colorT)
	pulseColor := strokeColor
	if !known {
		pulseColor = t.Accent
	}
	settleAt, settleColor := rl.settleAt, rl.settleColor

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		visible := p.Visible()
		if max(r.X, visible.X) >= min(r.X+r.W, visible.X+visible.W) ||
			max(r.Y, visible.Y) >= min(r.Y+r.H, visible.Y+visible.H) {
			return
		}
		const k float32 = .55228475
		x, y, rad := r.X+r.W/2, r.Y+r.H/2, (r.W-2)/2
		var path ui.Path
		path.MoveTo(x, y-rad).CubeTo(x+k*rad, y-rad, x+rad, y-k*rad, x+rad, y).
			CubeTo(x+rad, y+k*rad, x+k*rad, y+rad, x, y+rad).
			CubeTo(x-k*rad, y+rad, x-rad, y+k*rad, x-rad, y).
			CubeTo(x-rad, y-k*rad, x-k*rad, y-rad, x, y-rad)

		if compacting {
			now := p.Now()
			if !paused {
				if reduced {
					const step = 120 * time.Millisecond
					sample := now.Truncate(step)
					p.After(sample.Add(step).Sub(now))
					now = sample
				} else {
					p.AnimationFrameRate(60)
				}
			}
			sec := float64(now.UnixNano()) / 1e9
			pulse := 0.5 + 0.5*math.Sin(2*math.Pi*sec/1.6)

			// Soft breathing halo around the ring while compaction runs.
			haloR := rad + 0.4
			haloRect := ui.Rect{X: x - haloR, Y: y - haloR, W: haloR * 2, H: haloR * 2}
			p.Stroke(haloRect, pulseColor.Alpha(float32(0.08+0.18*pulse)), haloRect.W/2, 2.2)

			if !known {
				var dashPath ui.Path
				dashPath.MoveTo(x, y-rad).CubeTo(x+k*rad, y-rad, x+rad, y-k*rad, x+rad, y).
					CubeTo(x+rad, y+k*rad, x+k*rad, y+rad, x, y+rad).
					CubeTo(x-k*rad, y+rad, x-rad, y+k*rad, x-rad, y).
					CubeTo(x-rad, y-k*rad, x-k*rad, y-rad, x, y-rad).Close().Dash(0, 3, 2)
				p.StrokePath(&dashPath, 1.5, strokeColor.Alpha(float32(0.45+0.4*pulse)))
			} else {
				p.StrokePath(&path, 1.8, base.Alpha(0.75))
				if displayRatio > 0 {
					var fillPath ui.Path
					fillPath.MoveTo(x, y-rad).CubeTo(x+k*rad, y-rad, x+rad, y-k*rad, x+rad, y).
						CubeTo(x+rad, y+k*rad, x+k*rad, y+rad, x, y+rad).
						CubeTo(x-k*rad, y+rad, x-rad, y+k*rad, x-rad, y).
						CubeTo(x-rad, y-k*rad, x-k*rad, y-rad, x, y-rad).Trim(0, min(1, max(0, displayRatio)))
					p.StrokePath(&fillPath, 2, strokeColor.Alpha(float32(0.30+0.48*pulse)))
				}
			}

			// Orbiting luminous sweep indicating active compaction progress.
			orbitPeriod := 1.45
			if reduced {
				orbitPeriod = 4.5
			}
			head := -math.Pi/2 + (sec/orbitPeriod)*2*math.Pi
			const pieces = 18
			const sweep = 0.78 * math.Pi
			cx, cy, fr := float64(x), float64(y), float64(rad)
			for _, layer := range [...]struct{ width, alpha float32 }{
				{3.2, 0.16},
				{2.0, 0.96},
			} {
				for i := range pieces {
					u := float64(i+1) / pieces
					a := head - sweep*(1-float64(i)/pieces)
					b := head - sweep*(1-u)
					pts := [2][2]float32{
						{float32(cx + fr*math.Cos(a)), float32(cy + fr*math.Sin(a))},
						{float32(cx + fr*math.Cos(b)), float32(cy + fr*math.Sin(b))},
					}
					p.StrokePolyline(pts[:], layer.width, pulseColor.Alpha(layer.alpha*float32(u*u)))
				}
			}
			return
		}

		// Optional 1-shot completion ripple when occupancy retracts significantly.
		if !settleAt.IsZero() && !reduced && !paused {
			elapsed := p.Now().Sub(settleAt).Seconds()
			const settleDuration = 1.35
			if elapsed >= 0 && elapsed < settleDuration {
				p.AnimationFrameRate(60)
				u := float32(elapsed / settleDuration)
				ease := 1 - (1-u)*(1-u)
				hr := rad + 1.3*ease
				halo := ui.Rect{X: x - hr, Y: y - hr, W: hr * 2, H: hr * 2}
				p.Stroke(halo, settleColor.Alpha(0.38*(1-u)), halo.W/2, 1.6*(1-0.4*u))
			}
		}

		if !known {
			path.Close().Dash(0, 3, 2)
			p.StrokePath(&path, 1.5, strokeColor)
			return
		}
		p.StrokePath(&path, 2, base)
		if displayRatio > 0 {
			path.Trim(0, min(1, max(0, displayRatio)))
			p.StrokePath(&path, 2, strokeColor)
		}
	})
}

// ContextCapacityTrack draws comparable category amounts against the window,
// falling back to observed usage when categories are absent or incomparable.
// Known overage saturates the rail and retains a specific over-window notice;
// unknown/invalid observations keep an empty rail and an unavailable reading.
// Invalid comparable compositions retain CompositionTrack's fallback.
func ContextCapacityTrack(c *ui.Context, v ContextSnapshot) {
	ratio, known := contextPercentRatio(v)
	total := v.Window.Amount
	tone := ContextPercentColor(c, v)
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
		unknown := !v.Window.Known || !contextFinite(total) || total <= 0
		categories := len(v.Categories) > 0 && v.CategoriesComparable
		if !known && !categories {
			unknown = true
		}
		if unknown {
			capacityTrack(c, 8).Background(c.Theme().Border).Role(ui.RoleGroup).Label(i18n.Text(c, "capacityUnknown", nil))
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
					parts = append(parts, status.CompositionPart{Amount: amount, Color: contextCapacityCategoryColor(i, cat)})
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
			ui.Text(c, notice).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).SingleLine().Tooltip(notice).Role(ui.RoleStatus)
		}
	})
}

func contextCapacityCategoryColor(index int, cat ContextCategory) ui.Color {
	if cat.Color != ui.Transparent {
		return cat.Color
	}
	return UsageColor(index)
}

// An unformatted quantity must not acquire the integer precision of token counts.
func contextCapacityAmount(v ContextAmount) string {
	if !contextWindowAmountValid(v) {
		return "—"
	}
	if v.Text != "" {
		return v.Text
	}
	return strconv.FormatFloat(v.Amount, 'g', -1, 64)
}

// Open reports whether the capacity popover is currently open.
func (s *ContextCapacityState) Open() bool { return s.open }

// Expanded reports whether category details are currently expanded inside the popover.
func (s *ContextCapacityState) Expanded() bool { return s.expanded }

// AnchorFocused reports whether focus currently resides on the capacity trigger button.
func (s *ContextCapacityState) AnchorFocused(c *ui.Context) bool { return s.anchor.Focused(c) }
