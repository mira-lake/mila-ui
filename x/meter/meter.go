package meter

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
// used; independent estimates belong in ContextUsage instead. Compact hides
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
	return usageColor(resolveTokens(tok).Accent, index)
}

func usageColor(accent theme.AccentTokens, index int) s.Color {
	colors := usageColors(accent)
	return colors[metercore.ColorSlotIndex(index, len(colors))]
}

func usageColors(accent theme.AccentTokens) [7]s.Color {
	return [...]s.Color{accent.Brand.Mark, accent.Amber.Mark, accent.Blue.Mark, accent.Green.Mark, accent.Purple.Mark, accent.Teal.Mark, accent.Indigo.Mark}
}

func readFloatOrZero(fn func() float64) float64 {
	if fn == nil {
		return 0
	}
	return fn()
}

func readUsageSegments(fn func() []UsageSegment) []UsageSegment {
	if fn == nil {
		return nil
	}
	return slices.Clone(fn())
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
	avail := observeAvailability(root)
	ic := newInspectionController()

	type usagePlanSnap struct {
		plan     metercore.UsageMeterPlan
		colors   []s.Color
		status   string
		tone     s.Color
		segments []UsageSegment
	}
	planMemo := readers.MemoFunc(func() *usagePlanSnap {
		tok := tokens.Get()
		loc := i18n.ResolveLocaleIn(c)
		segs := readUsageSegments(o.Segments)
		segIn := make([]metercore.UsageSegmentInput, len(segs))
		for i, seg := range segs {
			segIn[i] = metercore.UsageSegmentInput{ID: seg.ID, Label: seg.Label, Value: seg.Value}
		}
		seen := make(map[string]struct{}, len(segs))
		plan := metercore.PlanUsageMeter(
			nil, seen, readUsed(), readLimit(), readFloatOrZero(o.WarnAt), prop.ReadBool(o.Unknown),
			segIn, i18n.TextFor(loc, "usageUsed", nil), i18n.TextFor(loc, "usageFree", nil),
		)
		if !plan.Classification.Valid {
			return &usagePlanSnap{plan: plan, segments: segs}
		}
		cls := plan.Classification
		unit := prop.ReadText(o.Unit)
		statusStr := i18n.TextFor(loc, "usageRemaining", map[string]any{"amount": metercore.FormatUsageQuantity(cls.Remaining, unit)})
		tone := tok.Text.Tertiary
		switch cls.Severity {
		case metercore.UsageOver:
			statusStr = i18n.TextFor(loc, "usageOver", map[string]any{"amount": metercore.FormatUsageQuantity(cls.Overage, unit)})
			tone = tok.Status.Danger.Text
		case metercore.UsageNear:
			statusStr = i18n.TextFor(loc, "usageNear", nil)
			tone = tok.Status.Warning.Text
		}
		cols := resolveUsageTrackColors(nil, *tok, segs, plan.Items)
		return &usagePlanSnap{
			plan:     plan,
			colors:   cols,
			status:   statusStr,
			tone:     tone,
			segments: segs,
		}
	}, func(a, b *usagePlanSnap) bool {
		if a == nil || b == nil {
			return a == b
		}
		return a.status == b.status &&
			a.tone == b.tone &&
			a.plan.Validation == b.plan.Validation &&
			a.plan.Classification.Valid == b.plan.Classification.Valid &&
			a.plan.Classification.Severity == b.plan.Classification.Severity &&
			sameFloat64(a.plan.Classification.Ratio, b.plan.Classification.Ratio) &&
			sameFloat64(a.plan.Classification.WarnAt, b.plan.Classification.WarnAt) &&
			sameFloat64(a.plan.Classification.Remaining, b.plan.Classification.Remaining) &&
			sameFloat64(a.plan.Classification.Overage, b.plan.Classification.Overage) &&
			sameFloat64(a.plan.Denominator, b.plan.Denominator) &&
			slices.Equal(a.colors, b.colors) &&
			slices.EqualFunc(a.plan.Items, b.plan.Items, sameTrackItem) &&
			slices.EqualFunc(a.segments, b.segments, func(x, y UsageSegment) bool {
				return x.ID == y.ID && x.Label == y.Label && x.Color == y.Color && sameFloat64(x.Value, y.Value)
			})
	})

	activeIdxMemo := ic.follow(&alive, func() []metercore.TrackItem { return planMemo.Get().plan.Items }, avail.disabled)

	trackDataMemo := readers.MemoFunc(func() *usageTrackData {
		ps := planMemo.Get()
		if !ps.plan.Classification.Valid {
			return &usageTrackData{}
		}
		lbl := prop.ReadText(o.Label)
		cls := ps.plan.Classification
		comparable := ps.plan.Validation.Comparable
		return &usageTrackData{
			items:       ps.plan.Items,
			colors:      ps.colors,
			denominator: ps.plan.Denominator,
			used:        readUsed(),
			limit:       readLimit(),
			label:       lbl + " · " + fmt.Sprintf("%.1f%%", cls.Ratio*100) + " · " + ps.status,
			unit:        prop.ReadText(o.Unit),
			keyboard:    o.Compact || o.Layout != nil || len(ps.segments) == 0 || !comparable,
			saturate:    false,
		}
	}, sameUsageTrackData)

	// Escape clears pinned inspection; bubble cleanly when nothing is pinned.
	root.OnKey(ic.escape(avail.inputUnavailable))

	renderLabel := func() {
		if o.Label == nil {
			return
		}
		ui.Text(o.Label).Style(s.FontWeight(s.Medium), s.MinWidth(0)).Hidden(func() bool { return o.Label() == "" })
	}

	overview := func() {
		ui.Show(func() bool { return planMemo.Get().plan.Classification.Valid }, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
				renderLabel()
				mountUsageInspectionHeadline(c, readUsed, readLimit, o.Unit, trackDataMemo, activeIdxMemo, tokens)
			})
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
				mountUsageTrack(c, &alive, trackDataMemo, ic, activeIdxMemo, tokens, avail, usageTrackConfig{
					height:     usageTrackHeight,
					gap:        usageTrackGap,
					watchWidth: true,
					dimFade:    .72,
				})
				ui.Text(func() string { return planMemo.Get().status }).Style(
					paintutil.CaptionSize(tokens),
					s.TextColor(func() s.Color { return planMemo.Get().tone }),
				).Role(ui.RoleStatus)

				mismatchKey := ui.NewMemo(func() string {
					ps := planMemo.Get()
					if len(ps.segments) == 0 || ps.plan.Validation.Comparable {
						return ""
					}
					if ps.plan.Validation.Aligned {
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
			unkTrack := capacityTrack(usageTrackHeight, tokens, nil)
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
			return ps.plan.Classification.Valid && len(ps.segments) > 0
		}, func() {
			ui.Show(func() bool { return planMemo.Get().plan.Validation.Comparable }, func() {
				legend := usageLegendView{ic: ic, active: activeIdxMemo, tokens: tokens, avail: avail}
				legend.mount(quantityLegend, func() legendRows {
					d := trackDataMemo.Get()
					rows := newLegendRows(len(d.items))
					for i, it := range d.items {
						rows.add(legendEntry{key: it.Key, index: i, label: it.Label, value: metercore.Amount{Known: true, Amount: it.Value}, unit: d.unit}, d.colors, i)
					}
					return rows
				})
			}, func() {
				// Invalid estimates stay readable; they cannot select fabricated geometry.
				ui.Dynamic(func() {
					ps := planMemo.Get()
					tok := tokens.Get()
					colors := usageColors(tok.Accent)
					loc := i18n.ResolveLocaleIn(c)
					unit := prop.ReadText(o.Unit)
					for i, seg := range ps.segments {
						val := i18n.TextFor(loc, "usageUnknown", nil)
						if metercore.IsFinite(seg.Value) && seg.Value >= 0 {
							val = metercore.FormatUsageQuantity(seg.Value, unit)
						}
						col := seg.Color
						if !col.Themed() && (col == s.Transparent || !col.IsSet()) {
							col = colors[i%len(colors)]
						}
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

func resolveUsageTrackColors(dst []s.Color, tok theme.Tokens, segments []UsageSegment, items []metercore.TrackItem) []s.Color {
	dst = dst[:0]
	for i := range items {
		item := items[i]
		switch item.Key.Kind {
		case metercore.ItemUsed:
			dst = append(dst, tok.Accent.Blue.Mark)
		case metercore.ItemFree:
			dst = append(dst, meterEmptyTrackColor(tok, false))
		default:
			color := s.Transparent
			if item.SourceIndex >= 0 && item.SourceIndex < len(segments) {
				color = segments[item.SourceIndex].Color
			}
			if !color.Themed() && (color == s.Transparent || !color.IsSet()) {
				color = usageColor(tok.Accent, item.ColorSlot)
			}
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
