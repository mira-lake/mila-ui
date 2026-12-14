package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextUsageOptions supplies optional budget and disclosure presentation.
// Buffer reserves capacity; it is never added to observed Used. Nil omits it;
// a non-nil unknown amount remains unknown. Expanded belongs to the original
// object/window; nil keeps the details visible. Reactive *Func overrides take
// precedence over their static counterparts and never fall back to static
// values when returning nil.
type ContextUsageOptions struct {
	Expanded         *ui.Signal[bool]
	ExpandedFunc     func() *ui.Signal[bool]
	Buffer           *ContextAmount
	BufferFunc       func() *ContextAmount
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// ContextUsage preserves the simple panel entry. Use ContextUsagePanel to also
// supply reserved capacity. A nil expanded keeps details visible; a non-nil
// signal belongs to the original object/window.
func ContextUsage[V ContextSnapshotSource](v V, expanded *ui.Signal[bool]) ui.Element {
	read, dynamic := snapshotSource(v)
	return mountContextUsagePanel(read, dynamic, ContextUsageOptions{Expanded: expanded})
}

// ContextUsagePanel builds a compact capacity panel with aligned category,
// amount and window-share columns and optional reserve. Its independently
// interactive summary strip stays visible while details fold. Data and updates
// belong to the caller. Inspection and disclosure perform no I/O, model
// request, compression or file read.
func ContextUsagePanel[V ContextSnapshotSource](v V, o ContextUsageOptions) ui.Element {
	readSnap, snapDyn := snapshotSource(v)
	return mountContextUsagePanel(readSnap, snapDyn, o)
}

func mountContextUsagePanel(readSnap func() ContextSnapshot, snapDyn bool, o ContextUsageOptions) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readBuffer, _ := readers.Pointer(o.Buffer, o.BufferFunc)
	readOwnDisabled, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	panel := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)
	bindAccess(panel, readOwnDisabled, disOptDyn, o.Disabled)

	probe := observeMotion(panel)
	tokens := probe.Tokens()
	availability := probe.availability(panel, readOwnDisabled, reduced)

	ic := newInspectionController()

	planMemo := ui.NewMemoFunc(func() *contextUsagePlanResult {
		snapshot := computeContextUsagePlan(c, *tokens.Get(), readSnap(), readBuffer(), "", "usageContextMismatch", "usageContextOver")
		return &snapshot
	}, nil)

	activeIdxMemo := ic.follow(&alive, func() []metercore.TrackItem { return planMemo.Get().plan.Items }, availability.disabled)

	trackDataMemo := ui.NewMemoFunc(func() *usageTrackData {
		res := planMemo.Get()
		snap := readSnap()
		loc := i18n.ResolveLocaleIn(c)
		title := i18n.TextFor(loc, "usageContext", nil)
		label := title + " · " + metercore.FormatContextPercent(toCoreAmount(snap.Used), toCoreAmount(snap.Window)) + " · " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Used)) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
		if snap.CategoriesEstimated {
			label = i18n.TextFor(loc, "usageReadableComposition", nil) + " · " + metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: res.plan.Used, Quality: "≈"}) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
		}
		return &usageTrackData{
			items:       res.plan.Items,
			colors:      res.itemCols,
			denominator: res.plan.Limit,
			used:        res.plan.Used,
			limit:       snap.Window.Amount,
			label:       label,
			keyboard:    true,
			saturate:    false,
		}
	}, nil)

	// Escape clears pinned inspection first, letting enclosing ExpandableCard handle
	// Escape when nothing is pinned.
	panel.OnKey(ic.escape(availability.unavailable))

	var localReduced ui.Reader[bool]
	if o.ReduceMotion || o.ReduceMotionFunc != nil {
		localReduced = reduced
	}

	cardOpts := card.ExpandableCardOptions{
		Title:         func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageContext", nil) },
		Icon:          icons.CircleDot(),
		OverviewStyle: card.OverviewStrip,
		Overview: func() {
			mountContextUsageSummary(c, &alive, probe, readSnap, snapDyn, tokens, availability.instant.Get, localReduced)

			estCaption := readers.Memo(func() [2]string {
				snap := readSnap()
				if !snap.CategoriesEstimated {
					return [2]string{}
				}
				loc := i18n.ResolveLocaleIn(c)
				res := planMemo.Get()
				lbl := i18n.TextFor(loc, "usageReadableCompositionCaption", nil)
				val := i18n.TextFor(loc, "usageUnknownValue", nil)
				act := activeIdxMemo.Get()
				if act >= 0 && act < len(res.plan.Rows) {
					lbl, val = res.plan.Rows[act].Label, metercore.FormatContextUsageAmount(res.plan.Rows[act].Value)
				} else if res.plan.Known {
					share := metercore.FormatContextPercent(metercore.Amount{Known: true, Amount: res.plan.Used}, toCoreAmount(snap.Window))
					val = i18n.TextFor(loc, "usageReadableWindowShare", map[string]any{"percent": share})
				}
				return [2]string{lbl, val}
			})
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(theme.SpaceInline),
				s.Align(s.Center),
			).Hidden(func() bool { return !readSnap().CategoriesEstimated }).Children(func() {
				ui.Text(func() string { return estCaption.Get()[0] }).Style(
					s.Grow(1),
					s.MinWidth(0),
					s.SingleLine(true),
					paintutil.Caption(tokens),
				)
				ui.Text(func() string { return estCaption.Get()[1] }).Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.SingleLine(true),
					s.TextAlign(s.End),
					s.FontFeatures("tnum"),
					paintutil.Caption(tokens),
				)
			})

			ui.Show(func() bool { return planMemo.Get().plan.Known }, func() {
				track := mountUsageTrack(c, &alive, trackDataMemo, ic, activeIdxMemo, tokens, availability.disabled, availability.unavailable, availability.instant, usageTrackConfig{
					height:  theme.CapacityTrackCompactHeight,
					gap:     1,
					dimFade: .45,
					probe:   probe,
				})
				track.Style(s.Dynamic(func() s.Attr {
					if !readSnap().CategoriesEstimated {
						return s.Attr{}
					}
					tok := tokens.Get()
					return s.Of(
						s.Background(meterEmptyTrackColor(*tok, false)),
						s.Radius(metercore.TrackRadius(theme.CapacityTrackCompactHeight, tok.Radius.Control)),
					)
				}))
			}, func() {
				capacityTrack(func() float32 { return theme.CapacityTrackCompactHeight }, tokens).Style(
					s.Background(func() s.Color { return meterEmptyTrackColor(*tokens.Get(), false) }),
				).Label(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageUnknown", nil) })
			})

			mountContextUsageNotices(func() contextUsageNotices { return planMemo.Get().notices }, tokens)
		},
	}
	legend := usageLegendView{probe, ic, activeIdxMemo, tokens, availability.unavailable, availability.instant}
	panel.Children(func() {
		inner := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceInline),
		)
		bindDisabled(inner, readOwnDisabled, disOptDyn, o.Disabled)

		mountCard := func(exp *ui.Signal[bool]) {
			card.ExpandableCard(exp, cardOpts, func() {
				legend.mount(panelLegend, func() legendRows {
					res := planMemo.Get()
					return contextLegendRows(res.plan.Rows, res.rowCols, false)
				})

				ui.Show(func() bool {
					snap := readSnap()
					return snap.CategoriesEstimated && (snap.Remaining.Known || readBuffer() != nil)
				}, func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Gap(theme.SpaceMicro),
						s.Padding(theme.SpaceInline, 0, 0),
					).Children(func() {
						ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageObservedBudget", nil) }).Style(
							paintutil.Caption(tokens),
						)
						legend.mount(panelLegend, func() legendRows {
							snap := readSnap()
							loc := i18n.ResolveLocaleIn(c)
							rows := metercore.AppendContextBudgetRows(nil, toCoreAmount(snap.Remaining), toCoreAmount(snap.Window), toCoreAmountPtr(readBuffer()), metercore.ContextUsageLabels{
								Free:    i18n.TextFor(loc, "usageFree", nil),
								Reserve: i18n.TextFor(loc, "usageBuffer", nil),
							})
							return contextLegendRows(rows, resolveContextRowColors(nil, *tokens.Get(), snap.Categories, rows), false)
						})
					})
				})
			})
		}

		inner.Children(func() {
			renderCard := func() {
				if o.ExpandedFunc != nil {
					ui.DynamicOn(o.ExpandedFunc, mountCard)
				} else {
					mountCard(o.Expanded)
				}
			}
			if localReduced != nil {
				theme.WithReducedMotion(localReduced, renderCard).Style(s.Width(s.Fill), s.MinWidth(0))
			} else {
				renderCard()
			}

			metaMemo := ui.NewMemo(func() string {
				snap := readSnap()
				return metercore.JoinNonEmpty(" · ", snap.Scope, snap.Basis, snap.At, snap.SourceLabel, snap.Detail)
			})
			ui.Text(metaMemo.Get).Style(
				paintutil.Caption(tokens),
			).Selectable().Hidden(func() bool { return metaMemo.Get() == "" })
		})
	})

	return panel
}

func mountContextUsageNotices(readNotices func() contextUsageNotices, tokens ui.Reader[*theme.Tokens]) {
	ui.Text(func() string { return readNotices().overflow }).Style(
		paintutil.DangerCaption(tokens),
	).Role(ui.RoleStatus).Hidden(func() bool { return readNotices().overflow == "" })

	ui.Text(func() string { return readNotices().detail }).Style(
		paintutil.Caption(tokens),
	).Role(ui.RoleStatus).Hidden(func() bool { return readNotices().detail == "" })
}

func mountContextUsageEstimateCaption(c *ui.Context, tokens ui.Reader[*theme.Tokens]) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageReadableComposition", nil) }).Style(
			paintutil.Caption(tokens),
		)
		ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageWindowShare", nil) }).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.TextAlign(s.End),
			paintutil.Caption(tokens),
		)
	})
}

func mountContextUsageSummary(c *ui.Context, alive *bool, probe *motionHost, readSnap func() ContextSnapshot, snapDyn bool, tokens ui.Reader[*theme.Tokens], reduceFunc func() bool, localReduced ui.Reader[bool]) {
	reading := newPercentReading(c, readSnap)
	if snapDyn {
		watchMetricRoll(probe, alive, reading.text, reading.value, reduceFunc)
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
	).Children(func() {
		reading.build(tokens, localReduced).Style(
			s.NoShrink(true),
			s.FontWeight(s.Semibold),
			s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
		)
		ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageUsed", nil) }).Style(
			paintutil.Caption(tokens),
		)
		ui.Text(func() string {
			snap := readSnap()
			return metercore.FormatContextUsageAmount(toCoreAmount(snap.Used)) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
		}).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.FontFeatures("tnum"),
			s.TextAlign(s.End),
			paintutil.Caption(tokens),
		)
	})
}
