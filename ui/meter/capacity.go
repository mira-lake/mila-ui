package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"slices"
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
type ContextSnapshot struct {
	Readable                                             bool
	Ref                                                  ContextRef
	Scope, Basis, At, Detail, Body, Percent, SourceLabel string
	Used, Window, Remaining                              ContextAmount
	Categories                                           []ContextCategory
	CategoriesComparable                                 bool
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

// ContextCapacity builds a native focusable capacity button and anchored short
// summary. Read runs only on activation with the exact displayed ref. A nil
// callback disables reading independently of statistics and disclosure.
func ContextCapacity(c *ui.Context, s *ContextCapacityState, read func(ContextRead)) ui.Element {
	v := s.snapshot
	ratio, known := contextPercentRatio(v)
	percent := "未知"
	if known {
		percent = contextPercentText(c, v, ratio, known)
	}
	return ui.Row(c).AlignSelf(ui.Start).Children(func() {
		c.Key("context-capacity")
		b := button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).AlignSelf(ui.Start).Bind(&s.anchor).
			Label("上下文容量 " + percent).Children(func() {
			ContextRing(c, v)
			ContextPercent(c, v)
		}).OnClick(func() { s.open = !s.open })
		surface.Popover(c, b, &s.open, func() {
			ui.Text(c, "上下文窗口").FontWeight(600)
			ui.Text(c, v.Scope+" · "+v.Basis+" · "+v.At+" · "+v.SourceLabel).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Selectable()
			ui.Row(c).Wrap().AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
				for _, item := range []struct {
					name  string
					value ContextAmount
				}{{"占用", v.Used}, {"窗口", v.Window}, {"余量", v.Remaining}} {
					c.Key(item.name)
					status.StableValue(c, status.ValueOptions{Label: item.name, Known: item.value.Known, Value: item.value.Text, Missing: "未知", Quality: item.value.Quality})
				}
			})
			if known && ratio > 1 {
				ui.Text(c, "已超过最大窗口；图形不表示完整占用比例").TextColor(ContextPercentColor(c, v))
			}
			ContextCapacityTrack(c, v)
			if v.Detail != "" {
				ui.Text(c, v.Detail).FontSize(theme.FontCaption).Selectable()
			}
			ui.Text(c, v.Body).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			c.Key("read-context")
			button.StyleButton(c, ui.Button(c, "查看完整上下文"), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: read == nil || !v.Readable}).OnClick(func() {
				if read != nil && v.Readable {
					read(ContextRead{Ref: v.Ref})
				}
			})
			if len(v.Categories) > 0 {
				c.Key("context-categories")
				ui.Collapsible(c, "分类明细", &s.expanded, func() {
					for _, cat := range v.Categories {
						c.Key(cat.ID)
						ui.Column(c).Gap(theme.SpaceMicro).Children(func() {
							value := "未知"
							if cat.Value.Known {
								value = cat.Value.Text
							}
							label := cat.Name + " · " + value
							if cat.Value.Quality != "" {
								label += " · " + cat.Value.Quality
							}
							if v.Window.Known && contextFinite(v.Window.Amount) && v.Window.Amount > 0 && cat.Value.Known && contextFinite(cat.Value.Amount) && cat.Value.Amount >= 0 && cat.Percent != "" {
								label += " · 占窗 " + cat.Percent
							}
							if cat.Readable && read != nil {
								button.StyleFace(c, ui.ButtonBase(c), button.ButtonStyle{Variant: button.Quiet}).MinWidth(0).Padding(theme.SpaceInline).Label(label).Justify(ui.Start).Children(func() { ui.Text(c, label).MinWidth(0) }).OnClick(func() { read(ContextRead{Ref: v.Ref, Category: cat.ID}) })
							} else {
								ui.Text(c, label).Selectable()
							}
						})
					}
				})
			} else {
				ui.Text(c, "未提供分类统计").FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			}
		})
	})
}

// ContextRing draws a small capacity ring with its fill clamped to one turn.
// Unknown capacity shows only the track. This decorative geometry owns no input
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
		p.StrokePath(&path, 2, base)
		if known && ratio > 0 {
			path.Trim(0, float32(min(1, ratio)))
			p.StrokePath(&path, 2, accent)
		}
	})
}

// ContextCapacityTrack draws comparable category amounts against the window,
// falling back to total usage when categories are absent or incomparable.
// Unknown or overflowing capacity uses CompositionTrack's warning presentation.
func ContextCapacityTrack(c *ui.Context, v ContextSnapshot) {
	total := float64(0)
	if v.Window.Known {
		total = v.Window.Amount
	}
	parts := []status.CompositionPart{}
	if len(v.Categories) > 0 && v.CategoriesComparable {
		for i, cat := range v.Categories {
			amount := math.NaN()
			if cat.Value.Known {
				amount = cat.Value.Amount
			}
			color := cat.Color
			if color == ui.Transparent {
				colors := []ui.Color{c.Theme().Accent, theme.Colors(c.Theme().Dark).Brand, c.Theme().Warning}
				color = colors[i%len(colors)]
			}
			parts = append(parts, status.CompositionPart{Amount: amount, Color: color})
		}
	} else if v.Used.Known {
		parts = append(parts, status.CompositionPart{Amount: v.Used.Amount, Color: c.Theme().Accent})
	} else {
		total = 0
	}
	status.CompositionTrack(c, total, parts, "容量比例未知或超出窗口")
}

// Open reports whether the capacity popover is currently open.
func (s *ContextCapacityState) Open() bool { return s.open }

// Expanded reports whether category details are currently expanded inside the popover.
func (s *ContextCapacityState) Expanded() bool { return s.expanded }

// AnchorFocused reports whether focus currently resides on the capacity trigger button.
func (s *ContextCapacityState) AnchorFocused(c *ui.Context) bool { return s.anchor.Focused(c) }
