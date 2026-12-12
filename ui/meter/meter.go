package meter

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// UsageSegment is a non-overlapping part in the same unit as Used and Limit.
// Give each segment a unique, nonempty ID and keep it stable when reordering.
// A transparent Color uses the shared sequence.
type UsageSegment struct {
	ID, Label string
	Value     float64
	Color     s.Color
}

// UsageMeterOptions describes capacity, not task completion. Unknown preserves
// missing observations separately from an actual zero. Segments must sum to Used;
// independent estimates belong in ContextUsage instead. Compact hides legends.
// Reactive *Func overrides take precedence over their static counterparts.
type UsageMeterOptions struct {
	Label            string
	LabelFunc        func() string
	Unit             string
	UnitFunc         func() string
	Used             float64
	UsedFunc         func() float64
	Limit            float64
	LimitFunc        func() float64
	Unknown          bool
	UnknownFunc      func() bool
	Compact          bool
	CompactFunc      func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Segments         []UsageSegment
	SegmentsFunc     func() []UsageSegment
	// WarnAt defaults to 0.9; it is a fraction of Limit.
	WarnAt     float64
	WarnAtFunc func() float64
	// Layout optionally places the overview and breakdown in separate regions.
	// Build overview once and breakdown at most once, synchronously in this call;
	// retain neither function. Both share hover, focus and pinned inspection.
	// Compact still omits breakdown content. A custom layout also keeps track
	// inspection keyboard-reachable when its breakdown is folded or omitted.
	// Nil preserves the default layout and keyboard order.
	Layout func(overview, breakdown func())
}

var defaultUsageAccent = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens().Accent

// UsageColor returns a categorical slot from the Light appearance.
// Use UsageColorFor to resolve the same slot for the current theme.
func UsageColor(index int) s.Color {
	return usageColor(defaultUsageAccent, index)
}

// UsageColorFor returns the categorical slot shared by usage tracks and legends
// for t. Resolve a stable index with c.Theme() while building the view so the
// slot follows appearance changes. Like UsageColor, negative indices use the
// first slot and indices beyond the palette wrap. A nil theme uses Light.
func UsageColorFor(t *ui.Theme, index int) s.Color {
	if t == nil {
		return UsageColor(index)
	}
	return usageColor(theme.TokensFor(t).Accent, index)
}

func usageColor(accent theme.AccentTokens, index int) s.Color {
	colors := usageColors(accent)
	return colors[metercore.ColorSlotIndex(index, len(colors))]
}

func usageColors(accent theme.AccentTokens) [7]s.Color {
	return [...]s.Color{accent.Brand.Mark, accent.Amber.Mark, accent.Blue.Mark, accent.Green.Mark, accent.Purple.Mark, accent.Teal.Mark, accent.Indigo.Mark}
}

// UsageMeter shows the actual used/limit pair with optional colored categories.
// Overage uses a total-sized track and a visible limit marker, preserving amounts
// above 100%. Invalid breakdowns fall back to the total with an explicit notice.
func UsageMeter(o UsageMeterOptions) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readLabel, _ := readers.Option(o.Label, o.LabelFunc)
	readUnit, _ := readers.Option(o.Unit, o.UnitFunc)
	readUsed, _ := readers.Option(o.Used, o.UsedFunc)
	readLimit, _ := readers.Option(o.Limit, o.LimitFunc)
	readUnknown, _ := readers.Option(o.Unknown, o.UnknownFunc)
	readCompact, _ := readers.Option(o.Compact, o.CompactFunc)
	readOwnDisabled, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readSegments, _ := readers.Slice(o.Segments, o.SegmentsFunc)
	readWarnAt, _ := readers.Option(o.WarnAt, o.WarnAtFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceControl),
	)
	if disOptDyn {
		root.AccessDisabled(readOwnDisabled)
	} else if o.Disabled {
		root.AccessDisabled(true)
	}

	probe := attachHostProbe(root, nil)
	tokens := probe.Tokens()
	inView := root.InView(ui.InViewOptions{})
	effectiveDisabled := readers.Pair[bool]{
		Read: func() bool {
			own := readOwnDisabled()
			anc := probe.Disabled().Get()
			return own || anc
		},
		Sample: func() bool { return ui.Untrack(readOwnDisabled) || probe.SyncDisabled() },
	}
	syncUnavailable := func() bool {
		return ui.Untrack(readOwnDisabled) || probe.SyncDisabled() || winHidden.Peek()
	}
	instantMemo := readers.Pair[bool]{
		Read: func() bool {
			red := reduced.Get()
			dis := effectiveDisabled.Get()
			wh := winHidden.Get()
			wa := winActive.Get()
			iv := inView.Get()
			return red || dis || wh || !wa || !iv
		},
		Sample: func() bool {
			return reduced.Peek() || effectiveDisabled.Peek() || winHidden.Peek() || !winActive.Peek() || !inView.Peek()
		},
	}

	ic := newInspectionController()

	type usagePlanSnap struct {
		plan     metercore.UsageMeterPlan
		colors   []s.Color
		status   string
		tone     s.Color
		segments []UsageSegment
	}
	planMemo := ui.NewMemoFunc(func() usagePlanSnap {
		tok := tokens.Get()
		loc := i18n.ResolveLocaleIn(c)
		segs := readSegments()
		segIn := make([]metercore.UsageSegmentInput, len(segs))
		for i, seg := range segs {
			segIn[i] = metercore.UsageSegmentInput{ID: seg.ID, Label: seg.Label, Value: seg.Value}
		}
		seen := make(map[string]struct{}, len(segs))
		plan := metercore.PlanUsageMeter(
			nil, seen, readUsed(), readLimit(), readWarnAt(), readUnknown(),
			segIn, i18n.TextFor(loc, "usageUsed", nil), i18n.TextFor(loc, "usageFree", nil),
		)
		if !plan.Classification.Valid {
			return usagePlanSnap{plan: plan, segments: segs}
		}
		cls := plan.Classification
		unit := readUnit()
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
		return usagePlanSnap{
			plan:     plan,
			colors:   cols,
			status:   statusStr,
			tone:     tone,
			segments: segs,
		}
	}, nil)

	ui.WatchFunc(func() []metercore.TrackItem {
		return planMemo.Get().plan.Items
	}, func(items, _ []metercore.TrackItem) {
		if alive {
			ic.Reconcile(items)
		}
	}, nil)

	trackDataMemo := ui.NewMemoFunc(func() usageTrackData {
		ps := planMemo.Get()
		if !ps.plan.Classification.Valid {
			return usageTrackData{}
		}
		lbl := readLabel()
		cls := ps.plan.Classification
		comparable := ps.plan.Validation.Comparable
		return usageTrackData{
			items:       ps.plan.Items,
			colors:      ps.colors,
			denominator: ps.plan.Denominator,
			used:        readUsed(),
			limit:       readLimit(),
			label:       lbl + " · " + fmt.Sprintf("%.1f%%", cls.Ratio*100) + " · " + ps.status,
			unit:        readUnit(),
			keyboard:    readCompact() || o.Layout != nil || len(ps.segments) == 0 || !comparable,
			saturate:    false,
		}
	}, nil)

	activeIdxMemo := ui.NewMemo(func() int {
		ps := planMemo.Get()
		if !ps.plan.Classification.Valid {
			return -1
		}
		return ic.ActiveIndex(ps.plan.Items, effectiveDisabled.Get())
	})

	validMemo := ui.NewMemo(func() bool { return planMemo.Get().plan.Classification.Valid })

	// Escape clears pinned inspection; bubble cleanly when nothing is pinned.
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if syncUnavailable() || !ic.core.HasPinned() {
			return false
		}
		ic.ClearPinned()
		return true
	})

	renderLabel := func() {
		ui.Text(readLabel).Style(s.FontWeight(s.Medium), s.MinWidth(0)).Hidden(func() bool { return readLabel() == "" })
	}

	overview := func() {
		ui.Show(validMemo.Get, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
				renderLabel()
				mountUsageInspectionHeadline(c, &alive, probe, readUsed, readLimit, readUnit, trackDataMemo, activeIdxMemo, tokens, instantMemo)
			})
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
				mountUsageTrack(c, &alive, trackDataMemo, ic, activeIdxMemo, tokens, effectiveDisabled, syncUnavailable, instantMemo, usageTrackConfig{
					height:     usageTrackHeight,
					gap:        usageTrackGap,
					watchWidth: true,
					dimFade:    .72,
					probe:      probe,
				})
				ui.Text(func() string { return planMemo.Get().status }).Style(
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(planMemo.Get().tone))
					}),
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
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
					}),
				).Hidden(func() bool { return mismatchKey.Get() == "" })
			})
		}, func() {
			renderLabel()
			ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageUnknown", nil) }).Style(
				s.TextColor(func() s.Color { return tokens.Get().Text.Tertiary }),
			)
			unkTrack := capacityTrack(func() float32 { return usageTrackHeight }, tokens)
			unkTrack.Draw(func(p *ui.Painter, r ui.Rect) {
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				paintUnknownTrack(p, r, paintutil.PainterColor(p, tok, tok.Border.Control), tok.Radius.Control)
			})
			ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
				if alive && unkTrack.Valid() {
					unkTrack.Repaint()
				}
			})
		})
	}

	breakdown := func() {
		showBreakdown := ui.NewMemo(func() bool {
			ps := planMemo.Get()
			return ps.plan.Classification.Valid && !readCompact() && len(ps.segments) > 0
		})
		ui.Show(showBreakdown.Get, func() {
			isComp := ui.NewMemo(func() bool { return planMemo.Get().plan.Validation.Comparable })
			ui.Show(isComp.Get, func() {
				mountUsageInteractiveLegend(c, &alive, probe, trackDataMemo, ic, activeIdxMemo, tokens, syncUnavailable, instantMemo)
			}, func() {
				// Invalid estimates stay readable; they cannot select fabricated geometry.
				ui.Dynamic(func() {
					ps := planMemo.Get()
					tok := tokens.Get()
					colors := usageColors(tok.Accent)
					loc := i18n.ResolveLocaleIn(c)
					unit := readUnit()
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
		inner := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceControl),
		)
		if disOptDyn {
			inner.Disabled(readOwnDisabled)
		} else if o.Disabled {
			inner.Disabled(true)
		}
		inner.Children(func() {
			if o.Layout == nil {
				overview()
				breakdown()
			} else {
				o.Layout(overview, breakdown)
			}
		})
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
		ui.Box().Style(
			s.Width(7),
			s.Height(7),
			s.NoShrink(true),
			s.Radius(func() float32 { return tokens.Get().Radius.Micro }),
			s.Background(color),
		)
		ui.Text(label).Style(
			s.MinWidth(0),
			s.Grow(1),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
			}),
		)
		ui.Text(value).Style(
			s.MinWidth(0),
			s.MaxWidth(140),
			s.FontFeatures("tnum"),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
			}),
		)
	})
}
