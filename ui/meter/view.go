package meter

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Gutters use room inside measured spans, never inflate their quantities.
const (
	usageTrackGap      float32 = 2
	usageTrackHeight           = theme.CapacityTrackHeight
	usageHoverDuration         = 160 * time.Millisecond
)

type usageTrackOptions struct {
	decorate             func(*ui.Painter, ui.Rect, metercore.TrackItem, ui.Color, bool)
	Height, Gap          float32
	Used, Limit          float64
	Label, Unit          string
	Keyboard, WatchWidth bool
	ReduceMotion         bool
	Saturate             bool
	TransitionDuration   time.Duration
}

type usageTrackScratch struct {
	layouts []metercore.TrackSegmentLayout
}

func usageTrack(c *ui.Context, items []metercore.TrackItem, itemColors []ui.Color, denominator float64, s *metercore.InspectionState, hovered, focused *int, o usageTrackOptions) (ui.Element, []ui.Element) {
	tok := theme.TokensOf(c)
	root := ui.Box(c).FillWidth().MinWidth(0).Height(o.Height).FocusGroup(ui.Horizontal | ui.Vertical)
	railHasWidth := !o.WatchWidth || root.LayoutBounds().W > 0
	services := c.Services()
	scratch := ui.Local(root, "usage-track-scratch", func() usageTrackScratch { return usageTrackScratch{} })
	scratch.layouts = metercore.ProjectTrackLayout(scratch.layouts, items, denominator, o.WatchWidth, railHasWidth)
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
			for i, item := range items {
				lay := scratch.layouts[i]
				if lay.UnclaimedBeforePercent > 0 {
					// Anchor a known reserve at the end even when the remaining
					// budget is unknown. The unclaimed gap is not called available.
					c.Key("unclaimed-budget")
					ui.Box(c).WidthPercent(lay.UnclaimedBeforePercent).Shrink(0).AccessHidden(true)
				}
				c.Key(itemKeyString(item.Key))
				chosen := s.IsPinned(item.Key)
				amountLabel := item.AmountLabel
				if amountLabel == "" {
					amountLabel = metercore.FormatUsageQuantity(item.Value, o.Unit)
				}
				// Keep zero spans keyed for width transitions, without invisible actions.
				keyboard := o.Keyboard && lay.Actionable
				cell := ui.ToggleBase(c, &chosen).WidthPercent(lay.WidthPercent).Height(o.Height).MinWidth(0).Shrink(0).Padding(0).
					Label(item.Label + ", " + amountLabel).TabStop(keyboard).AccessHidden(!keyboard).
					Disabled(item.Value == 0).IgnoreInput(o.WatchWidth && !lay.Actionable).DimDisabled(false).
					Cursor(ui.CursorPointer).OnClick(func() { s.Toggle(item.Key) })
				if !reduced {
					cell.Transition(ui.ElementTransition{Position: true, Width: true, Animation: &ui.Animation{Spring: ui.SpringOptions{Duration: trackDur}}})
				}
				if cell.Hovered() {
					*hovered = i
				}
				if cell.Focused() {
					*focused = i
				}
				amount, rest, color := item.Value, lay.RestAfter, itemColors[i]
				cell.Draw(func(p *ui.Painter, r ui.Rect) {
					box, nextLead, visible := metercore.ResolveSegmentBox(toCoreRect(rail), toCoreRect(r), amount, rest, o.Gap, p.Scale(), needsLeadingGap)
					needsLeadingGap = nextLead
					if !visible {
						return
					}
					uiBox := fromCoreRect(box)
					if !paintutil.VisibleOverlap(uiBox, p.Visible()) {
						return
					}
					if item.Key.Kind == metercore.ItemReserve {
						usageReservePaint(p, uiBox, color, surface, 0)
					} else {
						p.Fill(uiBox, color, 0)
					}
					if o.decorate != nil {
						o.decorate(p, uiBox, item, color, reduced)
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
			capacityReference(p, r, share, metercore.MarkHeight(o.Height), background, ink)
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
	var stackBuf [32][2][2]float32
	for _, seg := range metercore.ReserveHatchLines(stackBuf[:0], toCoreRect(r)) {
		p.StrokePolyline(seg[:], .7, ink)
	}
}

func usageInteractiveLegend(c *ui.Context, items []metercore.TrackItem, itemColors []ui.Color, o UsageMeterOptions, s *metercore.InspectionState, hovered, focused *int) ([]ui.Element, []ui.Element) {
	tok := theme.TokensOf(c)
	var elements, backgrounds []ui.Element
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceMicro).FocusGroup(ui.Horizontal | ui.Vertical).Children(func() {
		for i, item := range items {
			c.Key(itemKeyString(item.Key))
			chosen := s.IsPinned(item.Key)
			quantity := metercore.FormatUsageQuantity(item.Value, o.Unit)
			b := ui.ToggleBase(c, &chosen).Column().AlignItems(ui.Stretch).Justify(ui.Start).MinWidth(0).Basis(100).Grow(1).Shrink(1).Padding(0).Radius(tok.Radius.Control).
				Label(item.Label + ", " + quantity).Cursor(ui.CursorPointer).OnClick(func() { s.Toggle(item.Key) })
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
						ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Background(itemColors[i]).Shrink(0)
						ui.Text(c, item.Label).MinWidth(0).Grow(1).SingleLine().FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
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

func usageInspectionHeadline(c *ui.Context, slot ui.Element, o UsageMeterOptions, items []metercore.TrackItem, active int, reduced bool) {
	tok := theme.TokensOf(c)
	reduced = reduced || motionPaused(c, slot)
	value := o.Used
	caption := i18n.Text(c, "usageTotalCaption", map[string]any{"limit": metercore.FormatUsageQuantity(o.Limit, o.Unit), "percent": fmt.Sprintf("%.1f%%", o.Used/o.Limit*100)})
	if active >= 0 {
		item := items[active]
		value = item.Value
		caption = i18n.Text(c, "usageCategoryCaption", map[string]any{"label": item.Label, "percent": fmt.Sprintf("%.1f%%", value/o.Limit*100)})
	}
	slot.Children(func() {
		metricText(c, metercore.FormatUsageNumber(value), value, reduced).FontSize(tok.Typography.Section).FontWeight(600).Shrink(0).SingleLine()
		if o.Unit != "" {
			ui.Text(c, o.Unit).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).Shrink(0)
		}
		capText := ui.Text(c, caption).MinWidth(0).Grow(1).SingleLine().FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
		if !reduced && capText.InView() {
			capText.ContentTransition(ui.ContentTransition{Animation: &ui.Animation{Duration: 240 * time.Millisecond}})
		}
	})
}
