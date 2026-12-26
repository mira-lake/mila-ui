package contextmeter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextUsage builds a compact capacity panel with aligned category, amount
// and window-share columns and optional reserve from ContextSnapshot.Buffer.
// Its independently interactive summary strip stays visible while details fold.
// A nil expanded signal keeps details visible; a non-nil signal belongs to the
// original object/window. Data and updates belong to the caller. Inspection
// and disclosure perform no I/O, model request, compression or file read.
// Disable the panel with native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
func ContextUsage(read func() ContextSnapshot, expanded *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readSnap := snapshotReader(read)

	panel := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)
	tokens := paintutil.ObserveTheme(panel)
	avail := metertrack.ObserveAvailability(panel)
	ic := metertrack.NewInspectionController()

	planMemo := readers.MemoFunc(func() *contextUsagePlanResult {
		snapshot := computeContextUsagePlan(c, *tokens.Get(), *readSnap(), "", "usageContextMismatch", "usageContextOver")
		return &snapshot
	}, sameContextUsagePlanResult)

	activeIdxMemo := ic.Follow(&alive, func() []metercore.TrackItem { return planMemo.Get().plan.Items }, avail.Disabled)

	trackDataMemo := readers.MemoFunc(func() *metertrack.Data {
		res := planMemo.Get()
		snap := readSnap()
		loc := i18n.ResolveLocaleIn(c)
		title := i18n.TextFor(loc, "usageContext", nil)
		label := title + " · " + metercore.FormatContextPercent(toCoreAmount(snap.Used), toCoreAmount(snap.Window)) + " · " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Used)) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
		if snap.CategoriesEstimated {
			label = i18n.TextFor(loc, "usageReadableComposition", nil) + " · " + metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: res.plan.Used, Quality: "≈"}) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
		}
		return &metertrack.Data{
			Items:       res.plan.Items,
			Colors:      res.itemCols,
			Denominator: res.plan.Limit,
			Used:        res.plan.Used,
			Limit:       snap.Window.Amount,
			Label:       label,
			Keyboard:    true,
			Saturate:    false,
		}
	}, metertrack.SameData)

	// Escape clears pinned inspection first, letting enclosing ExpandableCard handle
	// Escape when nothing is pinned.
	panel.OnKey(ic.Escape(avail.InputUnavailable))

	cardOpts := card.ExpandableCardOptions{
		Title:         i18n.Live(c, "usageContext"),
		Icon:          icons.CircleDot(),
		OverviewStyle: card.OverviewStrip,
		Overview: func() {
			mountContextUsageSummary(c, readSnap, tokens)

			type estPair struct{ label, value string }
			var curEst estPair
			var hasEst bool
			estVer := readers.VersionMemo(func() bool {
				var next estPair
				snap := readSnap()
				if snap.CategoriesEstimated {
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
					next = estPair{label: lbl, value: val}
				}
				if !hasEst || next != curEst {
					curEst = next
					hasEst = true
					return true
				}
				return false
			})
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(theme.SpaceInline),
				s.Align(s.Center),
			).Hidden(func() bool { return !readSnap().CategoriesEstimated }).Children(func() {
				ui.Text(func() string { estVer.Get(); return curEst.label }).Style(
					s.Grow(1),
					s.MinWidth(0),
					s.SingleLine(true),
					paintutil.Caption(tokens),
				)
				ui.Text(func() string { estVer.Get(); return curEst.value }).Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.SingleLine(true),
					s.TextAlign(s.End),
					s.FontFeatures("tnum"),
					paintutil.Caption(tokens),
				)
			})

			ui.Show(func() bool { return planMemo.Get().plan.Known }, func() {
				track := metertrack.Mount(c, &alive, trackDataMemo, ic, activeIdxMemo, tokens, avail, metertrack.Config{
					Height:  theme.CapacityTrackCompactHeight,
					Gap:     1,
					DimFade: .45,
				})
				track.Style(s.Dynamic(func() s.Attr {
					if !readSnap().CategoriesEstimated {
						return s.Attr{}
					}
					tok := tokens.Get()
					return s.Of(
						s.Background(metertrack.EmptyColor(*tok, false)),
						s.Radius(metercore.TrackRadius(theme.CapacityTrackCompactHeight, tok.Radius.Control)),
					)
				}))
			}, func() {
				metertrack.CapacityTrack(theme.CapacityTrackCompactHeight, tokens, func() s.Color {
					return metertrack.EmptyColor(*tokens.Get(), false)
				}).Label(i18n.Live(c, "usageUnknown"))
			})

			mountContextUsageNotices(func() contextUsageNotices { return planMemo.Get().notices }, tokens)
		},
	}

	legend := metertrack.LegendView{Inspection: ic, Active: activeIdxMemo, Tokens: tokens, Availability: avail}
	panel.Children(func() {
		card.ExpandableCard(expanded, cardOpts, func() {
			legend.Mount(metertrack.PanelLegend, func() metertrack.LegendRows {
				res := planMemo.Get()
				return contextLegendRows(res.plan.Rows, res.rowCols, false)
			})

			ui.Show(func() bool {
				snap := readSnap()
				return snap.CategoriesEstimated && (snap.Remaining.Known || snap.Buffer != nil)
			}, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Gap(theme.SpaceMicro),
					s.Padding(theme.SpaceInline, 0, 0),
				).Children(func() {
					ui.Text(i18n.Live(c, "usageObservedBudget")).Style(
						paintutil.Caption(tokens),
					)
					legend.Mount(metertrack.PanelLegend, func() metertrack.LegendRows {
						snap := readSnap()
						loc := i18n.ResolveLocaleIn(c)
						rows := metercore.AppendContextBudgetRows(nil, toCoreAmount(snap.Remaining), toCoreAmount(snap.Window), toCoreAmountPtr(snap.Buffer), metercore.ContextUsageLabels{
							Free:    i18n.TextFor(loc, "usageFree", nil),
							Reserve: i18n.TextFor(loc, "usageBuffer", nil),
						})
						return contextLegendRows(rows, resolveContextRowColors(nil, *tokens.Get(), snap.Categories, rows), false)
					})
				})
			})
		})

		metaMemo := ui.NewMemo(func() string {
			snap := readSnap()
			return metercore.JoinNonEmpty(" · ", snap.Scope, snap.Basis, snap.At, snap.SourceLabel, snap.Detail)
		})
		ui.Text(metaMemo.Get).Style(
			paintutil.Caption(tokens),
		).Selectable().Hidden(func() bool { return metaMemo.Get() == "" })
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
		ui.Text(i18n.Live(c, "usageReadableComposition")).Style(
			paintutil.Caption(tokens),
		)
		ui.Text(i18n.Live(c, "usageWindowShare")).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.TextAlign(s.End),
			paintutil.Caption(tokens),
		)
	})
}

func mountContextUsageSummary(c *ui.Context, readSnap func() *ContextSnapshot, tokens ui.Reader[*theme.Tokens]) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
	).Children(func() {
		buildContextPercent(c, readSnap, tokens).Style(
			s.NoShrink(true),
			s.FontWeight(s.Semibold),
			s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
		)
		ui.Text(i18n.Live(c, "usageUsed")).Style(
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
