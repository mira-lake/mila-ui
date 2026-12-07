package meter

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"time"
)

// Gutters use room inside measured spans, never inflate their quantities.
const (
	usageTrackGap      float32 = 2
	usageTrackHeight           = theme.CapacityTrackHeight
	usageHoverDuration         = 160 * time.Millisecond
)

type usageItemKey struct {
	ID       string
	kind     uint8
	fallback int // one-based position for a display-only category with an invalid ID
}
type usageTrackItem struct {
	key         usageItemKey
	label       string
	value       float64
	color       ui.Color
	amountLabel string
}
type usageInspection struct {
	pinned, lastFocus                  usageItemKey
	hasPinned, hadFocus, suppressFocus bool
}

func (s *usageInspection) reconcile(items []usageTrackItem) {
	if !s.hasPinned {
		return
	}
	for _, item := range items {
		if item.key == s.pinned {
			return
		}
	}
	s.hasPinned = false
}
func (s *usageInspection) toggle(key usageItemKey) {
	if s.hasPinned && s.pinned == key {
		s.hasPinned = false
	} else {
		s.pinned = key
		s.hasPinned = true
	}
}
func (s *usageInspection) active(items []usageTrackItem, hovered, focused int) int {
	if focused < 0 {
		s.hadFocus = false
		s.suppressFocus = false
	} else {
		if !s.hadFocus || s.lastFocus != items[focused].key {
			s.suppressFocus = false
		}
		s.lastFocus = items[focused].key
		s.hadFocus = true
	}
	if hovered >= 0 {
		return hovered
	}
	if focused >= 0 && !s.suppressFocus {
		return focused
	}
	if s.hasPinned {
		for i, item := range items {
			if item.key == s.pinned {
				return i
			}
		}
	}
	return -1
}

func usageTrackItems(c *ui.Context, o UsageMeterOptions, comparable bool) []usageTrackItem {
	tok := theme.TokensOf(c)
	count := 2
	if len(o.Segments) > 0 && comparable {
		count = len(o.Segments) + 1
	}
	items := make([]usageTrackItem, 0, count)
	if len(o.Segments) > 0 && comparable {
		for i, segment := range o.Segments {
			color := segment.Color
			if color == ui.Transparent {
				color = usageColor(tok.Accent, i)
			}
			items = append(items, usageTrackItem{key: usageItemKey{ID: segment.ID}, label: segment.Label, value: segment.Value, color: color})
		}
	} else {
		items = append(items, usageTrackItem{key: usageItemKey{kind: 2}, label: i18n.Text(c, "usageUsed", nil), value: o.Used, color: tok.Accent.Blue.Mark})
	}
	// Keep the zero remainder keyed while crossing the allowance, so its native
	// width transition can shrink to zero instead of disappearing mid-flight.
	items = append(items, usageTrackItem{key: usageItemKey{kind: 1}, label: i18n.Text(c, "usageFree", nil), value: math.Max(0, o.Limit-o.Used), color: meterEmptyTrackColor(tok, false)})
	return items
}

type usageTrackOptions struct {
	decorate             func(*ui.Painter, ui.Rect, usageTrackItem, bool)
	Height, Gap          float32
	Used, Limit          float64
	Label, Unit          string
	Keyboard, WatchWidth bool
	ReduceMotion         bool
	Saturate             bool
	TransitionDuration   time.Duration
}

func usageTrack(c *ui.Context, items []usageTrackItem, denominator float64, s *usageInspection, hovered, focused *int, o usageTrackOptions) (ui.Element, []ui.Element) {
	tok := theme.TokensOf(c)
	root := ui.Box(c).FillWidth().MinWidth(0).Height(o.Height).FocusGroup(ui.Horizontal | ui.Vertical)
	railHasWidth := !o.WatchWidth || root.LayoutBounds().W > 0
	services := c.Services()
	var rail ui.Rect
	var needsLeadingGap bool
	// Draw runs before the children on each paint. All spans share this vertical
	// plane, including when native width transitions change their own boxes.
	root.Draw(func(_ *ui.Painter, r ui.Rect) {
		rail, needsLeadingGap = r, false
		// A host can resize the whole rail to zero independently of the values.
		// Rebuild only when the committed width crosses that boundary.
		if o.WatchWidth && railHasWidth != (r.W > 0) {
			services.Invalidate()
		}
	})
	var parts []ui.Element
	surface := tok.Surface.Subtle
	trackDur := o.TransitionDuration
	if trackDur <= 0 {
		trackDur = 350 * time.Millisecond
	}
	reduced := motion.Reduced(c, o.ReduceMotion) || motionPaused(c, root)
	root.Children(func() {
		capacityTrack(c, o.Height).Children(func() {
			end := 0.0
			for i, item := range items {
				end += item.value
				if item.key.kind == 3 && end < denominator {
					// Anchor a known reserve at the end even when the remaining
					// budget is unknown. The unclaimed gap is not called available.
					c.Key("unclaimed-budget")
					ui.Box(c).WidthPercent(float32((denominator - end) / denominator * 100)).Shrink(0).AccessHidden(true)
				}
				c.Key(item.key.String())
				chosen := s.hasPinned && s.pinned == item.key
				amountLabel := item.amountLabel
				if amountLabel == "" {
					amountLabel = usageQuantity(item.value, o.Unit)
				}
				// Keep zero spans keyed for width transitions, without invisible actions.
				width := float32(item.value / denominator * 100)
				actionable := item.value > 0 && (!o.WatchWidth || railHasWidth && width > 0)
				keyboard := o.Keyboard && actionable
				cell := ui.ToggleBase(c, &chosen).WidthPercent(width).Height(o.Height).MinWidth(0).Shrink(0).Padding(0).
					Label(item.label + ", " + amountLabel).TabStop(keyboard).AccessHidden(!keyboard).
					Disabled(item.value == 0).IgnoreInput(o.WatchWidth && !actionable).DimDisabled(false).
					Cursor(ui.CursorPointer).OnClick(func() { s.toggle(item.key) })
				if !reduced {
					cell.Transition(ui.ElementTransition{Position: true, Width: true, Animation: &ui.Animation{Spring: ui.SpringOptions{Duration: trackDur}}})
				}
				if cell.Hovered() {
					*hovered = i
				}
				if cell.Focused() {
					*focused = i
				}
				amount, rest, color := item.value, math.Max(0, denominator-end), item.color
				if item.key.kind == 3 {
					rest = 0
				}
				cell.Draw(func(p *ui.Painter, r ui.Rect) {
					if amount <= 0 || r.W <= 0 {
						return
					}
					scale := p.Scale()
					x0 := float32(math.Round(float64(r.X * scale)))
					x1 := float32(math.Round(float64((r.X + r.W) * scale)))
					width := x1 - x0
					if width <= 0 {
						return
					}
					gap := max(1, float32(math.Round(float64(o.Gap*scale))))
					left, right := float32(0), float32(0)
					// A narrow span keeps its visible pixel. Its following neighbor
					// supplies the gutter instead of erasing it and widening the hole.
					if needsLeadingGap && width > gap {
						left = gap
					}
					if rest > 0 && width-left > gap {
						right = gap
					}
					needsLeadingGap = rest > 0 && right == 0
					y0 := float32(math.Round(float64(rail.Y * scale)))
					y1 := float32(math.Round(float64((rail.Y + rail.H) * scale)))
					box := ui.Rect{X: (x0 + left) / scale, Y: y0 / scale, W: (width - left - right) / scale, H: (y1 - y0) / scale}
					if !paintutil.VisibleOverlap(box, p.Visible()) {
						return
					}
					if item.key.kind == 3 {
						usageReservePaint(p, box, color, surface, 0)
					} else {
						p.Fill(box, color, 0)
					}
					if o.decorate != nil {
						o.decorate(p, box, item, reduced)
					}
				})
				parts = append(parts, cell)
			}
		})
		if o.Label != "" {
			// MyGo exposes a meter as a leaf. Give its reading a separate node
			// so the track's actionable segments stay in the accessibility tree.
			c.Key("reading")
			ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).Height(o.Height).IgnoreInput(true).
				Role(ui.RoleMeter).Range(0, max(denominator, o.Used), o.Used).Label(o.Label)
		}
	})
	if !o.Saturate && o.Used > o.Limit {
		ink, background, share := tok.Text.Primary, tok.Surface.Canvas, o.Limit/denominator
		root.DrawOver(func(p *ui.Painter, r ui.Rect) {
			capacityReference(p, r, share, capacityMarkHeight(o.Height), background, ink)
		})
	}
	return root, parts
}

// Reserved capacity is distinct from both consumed content and available space.
func usageReservePaint(p *ui.Painter, r ui.Rect, ink, surface ui.Color, radius float32) {
	if !paintutil.VisibleOverlap(r, p.Visible()) {
		return
	}
	p.Fill(r, ink.Mix(surface, .88), radius)
	p.Stroke(r, ink, radius, 1/p.Scale())
	left, right, top, bottom := r.X+1, r.X+r.W-1, r.Y+1, r.Y+r.H-1
	height := bottom - top
	for x := left - height; height > 0 && x < right; x += 5 {
		from, to := max(0, left-x), min(height, right-x)
		if to > from {
			points := [2][2]float32{{x + from, bottom - from}, {x + to, bottom - to}}
			p.StrokePolyline(points[:], .7, ink)
		}
	}
}

func usageInteractiveLegend(c *ui.Context, items []usageTrackItem, o UsageMeterOptions, s *usageInspection, hovered, focused *int) ([]ui.Element, []ui.Element) {
	tok := theme.TokensOf(c)
	var elements, backgrounds []ui.Element
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceMicro).FocusGroup(ui.Horizontal | ui.Vertical).Children(func() {
		for i, item := range items {
			c.Key(item.key.String())
			chosen := s.hasPinned && s.pinned == item.key
			quantity := usageQuantity(item.value, o.Unit)
			b := ui.ToggleBase(c, &chosen).Column().AlignItems(ui.Stretch).Justify(ui.Start).MinWidth(0).Basis(100).Grow(1).Shrink(1).Padding(0).Radius(tok.Radius.Control).
				Label(item.label + ", " + quantity).Cursor(ui.CursorPointer).OnClick(func() { s.toggle(item.key) })
			if b.Hovered() {
				*hovered = i
			}
			if b.Focused() {
				*focused = i
			}
			b.Children(func() {
				bg := ui.Box(c).Absolute().Left(0).Top(0).WidthPercent(100).HeightPercent(100).Radius(tok.Radius.Control).Background(tok.Surface.Hover).AccessHidden(true)
				backgrounds = append(backgrounds, bg)
				ui.Column(c).FillWidth().Padding(6, 8).Gap(theme.SpaceMicro).MinWidth(0).ZIndex(1).Children(func() {
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
						ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Background(item.color).Shrink(0)
						ui.Text(c, item.label).MinWidth(0).Grow(1).SingleLine().FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
					})
					ui.Text(c, quantity).MinWidth(0).FontSize(tok.Typography.Body).FontFeatures("tnum").FontWeight(500)
				})
			})
			elements = append(elements, b)
		}
	})
	return elements, backgrounds
}

func usageFade(e ui.Element, fade float32, reduced bool) {
	if reduced || e.IsDisabled() || !e.InView() {
		e.Opacity(1 - fade)
		return
	}
	e.AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: usageHoverDuration})
}

func usageHighlight(e ui.Element, dim, reduced bool) {
	fade := float32(0)
	if dim {
		fade = .72
	}
	usageFade(e, fade, reduced)
}

func usageInspectionHeadline(c *ui.Context, slot ui.Element, o UsageMeterOptions, items []usageTrackItem, active int, reduced bool) {
	tok := theme.TokensOf(c)
	reduced = reduced || motionPaused(c, slot)
	value := o.Used
	caption := i18n.Text(c, "usageTotalCaption", map[string]any{"limit": usageQuantity(o.Limit, o.Unit), "percent": fmt.Sprintf("%.1f%%", o.Used/o.Limit*100)})
	if active >= 0 {
		item := items[active]
		value = item.value
		caption = i18n.Text(c, "usageCategoryCaption", map[string]any{"label": item.label, "percent": fmt.Sprintf("%.1f%%", value/o.Limit*100)})
	}
	slot.Children(func() {
		metricText(c, usageNumber(value), value, reduced).FontSize(tok.Typography.Section).FontWeight(600).Shrink(0).SingleLine()
		if o.Unit != "" {
			ui.Text(c, o.Unit).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).Shrink(0)
		}
		capText := ui.Text(c, caption).MinWidth(0).Grow(1).SingleLine().FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
		if !reduced && capText.InView() {
			capText.ContentTransition(ui.ContentTransition{Animation: &ui.Animation{Duration: 240 * time.Millisecond}})
		}
	})
}
