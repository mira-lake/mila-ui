package meter

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Gutters fit inside measured spans without inflating their quantities.
const usageTrackGap float32 = 2

// UsageSegment is a non-overlapping part in the same unit as used and limit.
// Give each segment a unique, nonempty ID and keep it stable when reordering.
// A transparent Color uses the shared sequence.
type UsageSegment struct {
	// ID uniquely identifies the segment and stays stable when segments are reordered.
	ID string
	// Label is the display name shown in breakdown rows and accessibility text.
	Label string
	// Value is the segment's numeric quantity in the same unit as used and limit.
	Value float64
	// Color overrides the segment swatch; a transparent color uses the shared theme palette sequence.
	Color s.Color
}

// UsageMeterOptions describes capacity, not task completion. Unknown preserves
// missing observations separately from an actual zero. Segments must sum to
// used. Independent estimates require separate tracks. Compact hides
// legends. Disable the meter with native Element.Disabled on the returned
// element or an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type UsageMeterOptions struct {
	// Label is the heading and accessible name for the usage meter.
	Label prop.Text
	// Unit is the optional display unit appended to formatted quantities.
	Unit prop.Text
	// Unknown reports whether the current observation is unavailable rather than zero.
	Unknown prop.Bool
	// Compact hides the legend breakdown and renders the track overview only.
	Compact bool
	// Segments optionally supplies non-overlapping parts whose values sum to used.
	Segments func() []UsageSegment
	// WarnAt defaults to 0.9; it is a fraction of limit.
	WarnAt prop.Float64
	// Layout optionally places the overview and breakdown in separate regions.
	// Build overview once and breakdown at most once, synchronously in this call;
	// retain neither function. Both share hover, focus and pinned inspection.
	// Compact still omits breakdown content. A custom layout also keeps track
	// inspection keyboard-reachable when its breakdown is folded or omitted.
	// Nil preserves the default layout and keyboard order.
	Layout func(overview, breakdown func())
}

// UsageColor returns the categorical slot shared by usage tracks and legends
// for tok. Negative indices use the first slot and indices beyond the palette
// wrap. When tok is nil, it samples a non-reactive fallback snapshot of the
// active window's scoped tokens (or default Light tokens outside a window);
// pass tokens.Get() from [theme.TokensOf] inside reactive closures to track theme changes.
func UsageColor(tok *theme.Tokens, index int) s.Color {
	return metertrack.UsageColor(metertrack.ResolveTokens(tok).Accent, index)
}

func readFloatOrZero(fn func() float64) float64 {
	if fn == nil {
		return 0
	}
	return fn()
}

func sameUsageSegment(a, b UsageSegment) bool {
	return a.ID == b.ID && a.Label == b.Label && a.Color == b.Color && metertrack.SameFloat64(a.Value, b.Value)
}

// UsageMeter shows the actual used/limit pair with optional colored categories.
// Overage uses a total-sized track and a visible limit marker, preserving amounts
// above 100%. Invalid breakdowns fall back to the total with an explicit notice.
func UsageMeter[U, L ui.FloatValue](used U, limit L, o UsageMeterOptions) ui.Element {
	readUsed, _ := floatSource(used)
	readLimit, _ := floatSource(limit)
	return mountUsageMeter(readUsed, readLimit, o)
}

func mountUsageMeter(readUsed, readLimit func() float64, o UsageMeterOptions) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceControl),
	)
	tokens := paintutil.ObserveTheme(root)
	avail := metertrack.ObserveAvailability(root)
	ic := metertrack.NewInspectionController()

	var segments []UsageSegment
	var seen map[string]struct{}
	var inputs []metercore.UsageSegmentInput
	segmentVersion := readers.VersionMemo(func() bool {
		if o.Segments == nil {
			return false
		}
		next := o.Segments()
		if slices.EqualFunc(segments, next, sameUsageSegment) {
			return false
		}
		segments = slices.Clone(next)
		if cap(inputs) < len(segments) || cap(inputs) > 2*len(segments) {
			inputs = make([]metercore.UsageSegmentInput, len(segments))
			seen = make(map[string]struct{}, len(segments))
		} else {
			clear(inputs)
			inputs = inputs[:len(segments)]
		}
		for i, seg := range segments {
			inputs[i] = metercore.UsageSegmentInput{ID: seg.ID, Label: seg.Label, Value: seg.Value}
		}
		return true
	})
	planMemo := readers.MemoFunc(func() *metercore.UsageMeterPlan {
		segmentVersion.Get()
		// Thresholds and localized labels do not affect geometry.
		plan := metercore.PlanUsageMeter(nil, seen, readUsed(), readLimit(), 0, prop.ReadBool(o.Unknown), inputs, "", "")
		if o.Compact {
			// With no legend, a zero-width segment has no inspection target.
			visible := plan.Items[:0]
			for _, item := range plan.Items {
				if metercore.Percent(item.Value, plan.Denominator) > 0 {
					visible = append(visible, item)
				}
			}
			clear(plan.Items[len(visible):])
			plan.Items = visible
		}
		return &plan
	}, nil)
	activeIdxMemo := ic.Follow(&alive, func() []metercore.TrackItem { return planMemo.Get().Items }, avail.Disabled)
	severity := ui.NewMemo(func() int {
		return int(metercore.ClassifyUsage(readUsed(), readLimit(), readFloatOrZero(o.WarnAt), prop.ReadBool(o.Unknown)).Severity)
	})
	status := ui.NewMemo(func() string {
		cls := planMemo.Get().Classification
		loc := i18n.ResolveLocaleIn(c)
		switch metercore.UsageSeverity(severity.Get()) {
		case metercore.UsageNear:
			return i18n.TextFor(loc, "usageNear", nil)
		case metercore.UsageOver:
			return i18n.TextFor(loc, "usageOver", map[string]any{"amount": metercore.FormatUsageQuantity(cls.Overage, prop.ReadText(o.Unit))})
		}
		return i18n.TextFor(loc, "usageRemaining", map[string]any{"amount": metercore.FormatUsageQuantity(cls.Remaining, prop.ReadText(o.Unit))})
	})
	tone := func() s.Color {
		tok := tokens.Get()
		switch metercore.UsageSeverity(severity.Get()) {
		case metercore.UsageNear:
			return tok.Status.Warning.Text
		case metercore.UsageOver:
			return tok.Status.Danger.Text
		}
		return tok.Text.Tertiary
	}
	var items []metercore.TrackItem
	itemVersion := readers.VersionMemo(func() bool {
		list := slices.Clone(planMemo.Get().Items)
		loc := i18n.ResolveLocaleIn(c)
		for i, it := range list {
			switch it.Key.Kind {
			case metercore.ItemUsed:
				list[i].Label = i18n.TextFor(loc, "usageUsed", nil)
			case metercore.ItemFree:
				list[i].Label = i18n.TextFor(loc, "usageFree", nil)
			}
		}
		items = list
		return true
	})
	readItems := func() []metercore.TrackItem { itemVersion.Get(); return items }
	var colors []s.Color
	colorVersion := readers.VersionMemo(func() bool {
		plan := planMemo.Get()
		colors = resolveUsageTrackColors(tokens.Get(), segments, plan.Items)
		return true
	})
	trackDataMemo := readers.MemoFunc(func() *metertrack.Data {
		plan := planMemo.Get()
		if !plan.Classification.Valid {
			return &metertrack.Data{}
		}
		colorVersion.Get()
		return &metertrack.Data{
			Items:       readItems(),
			Colors:      colors,
			Denominator: plan.Denominator,
			Used:        readUsed(),
			Limit:       readLimit(),
			Label:       prop.ReadText(o.Label) + " · " + fmt.Sprintf("%.1f%%", plan.Classification.Ratio*100) + " · " + status.Get(),
			Unit:        prop.ReadText(o.Unit),
			Keyboard:    o.Compact || o.Layout != nil || len(segments) == 0 || !plan.Validation.Comparable,
		}
	}, metertrack.SameData)

	// Escape clears pinned inspection; bubble cleanly when nothing is pinned.
	root.OnKey(ic.Escape(avail.InputUnavailable))

	renderLabel := func() {
		if o.Label == nil {
			return
		}
		ui.Text(o.Label).Style(s.FontWeight(s.Medium), s.MinWidth(0)).Hidden(func() bool { return o.Label() == "" })
	}

	overview := func() {
		ui.Show(func() bool { return planMemo.Get().Classification.Valid }, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
				renderLabel()
				mountUsageInspectionHeadline(c, readUsed, readLimit, o.Unit, readItems, activeIdxMemo, tokens)
			})
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
				metertrack.Mount(c, &alive, trackDataMemo, ic, activeIdxMemo, tokens, avail, metertrack.Config{
					Height:     theme.CapacityTrackHeight,
					Gap:        usageTrackGap,
					WatchWidth: true,
					DimFade:    .72,
				})
				ui.Text(status.Get).Style(
					paintutil.CaptionSize(tokens),
					s.TextColor(tone),
				).Role(ui.RoleStatus)

				mismatchKey := ui.NewMemo(func() string {
					ps := planMemo.Get()
					if len(segments) == 0 || ps.Validation.Comparable {
						return ""
					}
					if ps.Validation.Aligned {
						return "usageUnidentifiedSegments"
					}
					return "usageMismatch"
				})
				ui.Text(func() string {
					k := mismatchKey.Get()
					if k == "" {
						return ""
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), k, nil)
				}).Style(
					paintutil.Caption(tokens),
				).Hidden(func() bool { return mismatchKey.Get() == "" })
			})
		}, func() {
			headlineHeight := ui.NewMemo(func() float32 {
				tok := tokens.Get()
				font := tok.Typography.UIFont
				if font == "" {
					font = c.Theme().Font
				}
				attrs := []s.Attr{
					s.FontSize(tok.Typography.Section),
					s.FontWeight(s.Semibold),
					s.SingleLine(true),
				}
				if font != "" {
					attrs = append(attrs, s.Font(font))
				}
				return c.ShapeText("0", s.Of(attrs...), 0).Height
			})
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
				renderLabel()
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MinHeight(headlineHeight.Get),
					s.Align(s.End),
				).Children(func() {
					ui.Text(i18n.Live(c, "usageUnknown")).Style(
						paintutil.TertiaryText(tokens),
					)
				})
			})
			unkTrack := metertrack.CapacityTrack(theme.CapacityTrackHeight, tokens, nil)
			unkTrack.Draw(func(p *ui.Painter, r ui.Rect) {
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				paintUnknownTrack(p, r, paintutil.PainterColor(p, tok, tok.Border.Control), tok.Radius.Control)
			})
			unkWatchInit := false
			readers.WatchUint64(func() uint64 { return paintutil.TokenStamp(tokens.Get()) }, func(_, _ uint64) {
				if !unkWatchInit {
					unkWatchInit = true
					return
				}
				if alive && unkTrack.Valid() {
					unkTrack.Repaint()
				}
			})
		})
	}

	breakdown := func() {
		if o.Compact {
			return
		}
		ui.Show(func() bool {
			ps := planMemo.Get()
			return ps.Classification.Valid && len(segments) > 0
		}, func() {
			ui.Show(func() bool { return planMemo.Get().Validation.Comparable }, func() {
				legend := metertrack.LegendView{Inspection: ic, Active: activeIdxMemo, Tokens: tokens, Availability: avail}
				legend.Mount(metertrack.QuantityLegend, func() metertrack.LegendRows {
					d := trackDataMemo.Get()
					rows := metertrack.NewLegendRows(len(d.Items))
					for i, it := range d.Items {
						rows.Add(metertrack.LegendEntry{Key: it.Key, Index: i, Label: it.Label, Value: metercore.Amount{Known: true, Amount: it.Value}, Unit: d.Unit}, d.Colors, i)
					}
					return rows
				})
			}, func() {
				// Invalid estimates stay readable; they cannot select fabricated geometry.
				ui.Dynamic(func() {
					segmentVersion.Get()
					tok := tokens.Get()
					colors := metertrack.UsageColors(tok.Accent)
					loc := i18n.ResolveLocaleIn(c)
					unit := prop.ReadText(o.Unit)
					for i, seg := range segments {
						val := i18n.TextFor(loc, "usageUnknown", nil)
						if metercore.IsFinite(seg.Value) && seg.Value >= 0 {
							val = metercore.FormatUsageQuantity(seg.Value, unit)
						}
						col := meterInk(nil, tok, seg.Color, colors[i%len(colors)])
						usageLegend(seg.Label, val, col, tokens)
					}
				})
			})
		})
	}

	root.Children(func() {
		if o.Layout == nil {
			overview()
			breakdown()
		} else {
			o.Layout(overview, breakdown)
		}
	})

	return root
}

func resolveUsageTrackColors(tok *theme.Tokens, segments []UsageSegment, items []metercore.TrackItem) []s.Color {
	dst := make([]s.Color, 0, len(items))
	for i := range items {
		item := items[i]
		switch item.Key.Kind {
		case metercore.ItemUsed:
			dst = append(dst, tok.Accent.Blue.Mark)
		case metercore.ItemFree:
			dst = append(dst, metertrack.EmptyColor(*tok, false))
		default:
			color := s.Transparent
			if item.SourceIndex >= 0 && item.SourceIndex < len(segments) {
				color = segments[item.SourceIndex].Color
			}
			color = meterInk(nil, tok, color, metertrack.UsageColor(tok.Accent, item.ColorSlot))
			dst = append(dst, color)
		}
	}
	return dst
}

func usageLegend(label, value string, color s.Color, tokens ui.Reader[*theme.Tokens]) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		paintutil.LegendMark(tokens, 7, 7, readers.Fixed(color))
		ui.Text(label).Style(
			s.MinWidth(0),
			s.Grow(1),
			paintutil.Caption(tokens),
		)
		ui.Text(value).Style(
			s.MinWidth(0),
			s.MaxWidth(140),
			s.FontFeatures("tnum"),
			paintutil.Caption(tokens),
		)
	})
}
