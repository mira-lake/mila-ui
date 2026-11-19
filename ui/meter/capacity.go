package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"slices"
	"strconv"
	"strings"
)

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
// 28-DIP ring-only icon trigger with an automatic occupancy tooltip. Placement
// and Appearance forward directly to surface.PopoverWith.
type ContextCapacityOptions struct {
	Read       func(ContextRead)
	Compact    bool
	Placement  surface.PopoverPlacement
	Appearance *theme.Appearance
}

// ContextCapacity builds a native focusable capacity button and anchored short
// summary. Read runs only on activation with the exact displayed ref. A nil
// callback disables reading independently of statistics and disclosure.
func ContextCapacity(c *ui.Context, s *ContextCapacityState, read func(ContextRead)) ui.Element {
	return ContextCapacityWith(c, s, ContextCapacityOptions{Read: read})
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
	read := o.Read
	return ui.Row(c).Shrink(0).AlignItems(ui.Center).Children(func() {
		c.Key("context-capacity")
		style := button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: o.Compact}
		b := button.StyleButton(c, ui.ButtonBase(c), style).Bind(&s.anchor).
			Label(label).HasPopup(ui.PopupDialog).Expanded(s.open)
		if s.open && !b.IsDisabled() {
			b.Background(c.Theme().SurfacePressed)
		}
		if o.Compact && !s.open {
			tip := label
			if known && v.Used.Text != "" && v.Window.Text != "" {
				tip += " · " + v.Used.Text + " / " + v.Window.Text
			}
			b.Tooltip(tip)
		}
		b.Children(func() {
			ContextRing(c, v)
			if !o.Compact {
				ContextPercent(c, v)
			}
		}).OnClick(func() { s.open = !s.open })
		surface.PopoverWith(c, b, &s.open, surface.PopoverOptions{
			Placement:  o.Placement,
			Appearance: o.Appearance,
		}, func() {
			ui.Text(c, i18n.Text(c, "capacityTitle", nil)).FontWeight(600)
			meta := []string{}
			for _, text := range []string{v.Scope, v.Basis, v.At, v.SourceLabel} {
				if text != "" {
					meta = append(meta, text)
				}
			}
			if len(meta) > 0 {
				ui.Text(c, strings.Join(meta, " · ")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Selectable()
			}
			contextCapacityValues(c, v)
			ContextCapacityTrack(c, v)
			if v.Detail != "" {
				ui.Text(c, v.Detail).FontSize(theme.FontCaption).Selectable()
			}
			if v.Body != "" {
				ui.Text(c, v.Body).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			}
			c.Key("read-context")
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "capacityRead", nil)), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: read == nil || !v.Readable}).AlignSelf(ui.Start).OnClick(func() {
				if read != nil && v.Readable {
					read(ContextRead{Ref: v.Ref})
				}
			})
			if len(v.Categories) > 0 {
				c.Key("context-categories")
				ui.Collapsible(c, i18n.Text(c, "usageBreakdown", nil), &s.expanded, func() {
					counts := contextCategoryIDCounts(v.Categories)
					for i, cat := range v.Categories {
						key, addressable := contextCategoryKey(i, cat.ID, counts)
						c.Key(key)
						ui.Column(c).Gap(theme.SpaceMicro).Children(func() {
							value := contextCapacityAmount(cat.Value)
							label := cat.Name + " · " + value
							if cat.Value.Quality != "" {
								label += " · " + cat.Value.Quality
							}
							if v.Window.Known && contextFinite(v.Window.Amount) && v.Window.Amount > 0 && cat.Value.Known && contextFinite(cat.Value.Amount) && cat.Value.Amount >= 0 && cat.Percent != "" {
								label += " · " + i18n.Text(c, "capacityWindowShare", map[string]any{"percent": cat.Percent})
							}
							ui.Row(c).MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
								ui.Box(c).Size(7, 7).Radius(2).Shrink(0).Background(contextCapacityCategoryColor(i, cat)).AccessHidden(true)
								if addressable && cat.Readable && read != nil {
									button.StyleFace(c, ui.ButtonBase(c), button.ButtonStyle{Variant: button.Quiet}).Grow(1).MinWidth(0).Padding(theme.SpaceInline).Label(label).Justify(ui.Start).Children(func() { ui.Text(c, label).MinWidth(0) }).OnClick(func() { read(ContextRead{Ref: v.Ref, Category: cat.ID}) })
								} else {
									ui.Text(c, label).MinWidth(0).Selectable()
								}
							})
						})
					}
				})
			}
		})
	})
}

// ContextRing draws a small capacity ring with its fill clamped to one turn.
// Unknown capacity shows a dashed track. This decorative geometry owns no input
// or accessibility label; the containing control supplies those semantics.
func ContextRing(c *ui.Context, v ContextSnapshot) {
	ratio, known := contextPercentRatio(v)
	base, accent := c.Theme().Border, ContextPercentColor(c, v)
	ui.Box(c).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		const k float32 = .55228475
		x, y, rad := r.X+r.W/2, r.Y+r.H/2, (r.W-2)/2
		var path ui.Path
		path.MoveTo(x, y-rad).CubeTo(x+k*rad, y-rad, x+rad, y-k*rad, x+rad, y).
			CubeTo(x+rad, y+k*rad, x+k*rad, y+rad, x, y+rad).
			CubeTo(x-k*rad, y+rad, x-rad, y+k*rad, x-rad, y).
			CubeTo(x-rad, y-k*rad, x-k*rad, y-rad, x, y-rad)
		if !known {
			path.Close().Dash(0, 3, 2)
			p.StrokePath(&path, 1.5, accent)
			return
		}
		p.StrokePath(&path, 2, base)
		if ratio > 0 {
			path.Trim(0, float32(min(1, ratio)))
			p.StrokePath(&path, 2, accent)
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

func contextCapacityValues(c *ui.Context, v ContextSnapshot) {
	items := []struct {
		label string
		value ContextAmount
	}{
		{i18n.Text(c, "capacityUsed", nil), v.Used},
		{i18n.Text(c, "capacityWindow", nil), v.Window},
		{i18n.Text(c, "capacityRemaining", nil), v.Remaining},
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
		ui.Row(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
			for i, item := range items {
				t := ui.Text(c, item.label).Grow(1).Basis(0).MinWidth(0).SingleLine().FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				if i > 0 {
					t.TextAlign(ui.End)
				}
			}
		})
		ui.Row(c).FillWidth().Gap(theme.SpaceControl).AlignItems(ui.Baseline).Children(func() {
			for i, item := range items {
				c.Key(i)
				text := contextCapacityAmount(item.value)
				t := ui.Text(c, text).Grow(1).Basis(0).MinWidth(0).SingleLine().Tooltip(text).FontFeatures("tnum").Selectable()
				if i == 0 {
					t.FontSize(theme.FontSection).FontWeight(600).TextColor(ContextPercentColor(c, v))
				} else {
					t.FontSize(theme.FontBody).TextAlign(ui.End)
				}
			}
		})
		if v.Used.Quality != "" || v.Window.Quality != "" || v.Remaining.Quality != "" {
			ui.Row(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				for i, item := range items {
					t := ui.Text(c, item.value.Quality).Grow(1).Basis(0).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					if i > 0 {
						t.TextAlign(ui.End)
					}
				}
			})
		}
	})
}

// Open reports whether the capacity popover is currently open.
func (s *ContextCapacityState) Open() bool { return s.open }

// Expanded reports whether category details are currently expanded inside the popover.
func (s *ContextCapacityState) Expanded() bool { return s.expanded }

// AnchorFocused reports whether focus currently resides on the capacity trigger button.
func (s *ContextCapacityState) AnchorFocused(c *ui.Context) bool { return s.anchor.Focused(c) }
