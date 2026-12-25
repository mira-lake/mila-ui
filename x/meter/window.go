package meter

import (
	"maps"
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/pixelbutton"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextCompactionPhase is a host-reported operation fact. Rendering and time
// never advance it. Failed and Cancelled do not edit the supplied snapshot.
type ContextCompactionPhase uint8

const (
	// ContextCompactionIdle indicates no active compaction operation.
	ContextCompactionIdle ContextCompactionPhase = iota
	// ContextCompactionRunning indicates compaction is actively running.
	ContextCompactionRunning
	// ContextCompactionDone indicates compaction completed.
	ContextCompactionDone
	// ContextCompactionFailed indicates compaction failed.
	ContextCompactionFailed
	// ContextCompactionCancelled indicates compaction was cancelled.
	ContextCompactionCancelled
)

// ContextCompactionTarget identifies the older prefix being folded within one
// category. Amount shares the snapshot's unit and must be positive, finite and
// no larger than that category. Omit unknown ranges: they are not guessed.
type ContextCompactionTarget struct {
	// CategoryID identifies the category whose older prefix is being folded.
	CategoryID string
	// Amount is the positive, finite prefix quantity in the snapshot's unit.
	Amount float64
}

// ContextCompaction describes one original request. ID follows its host request,
// Targets identify affected content, and SummaryCategoryID identifies the result
// category. Released is explicitly supplied, not inferred from a total decrease
// that might include unrelated file removal. Detail is caller-localized text.
type ContextCompaction struct {
	// ID identifies the host compaction request associated with this status.
	ID string
	// Phase reports the current host-observed compaction lifecycle stage.
	Phase ContextCompactionPhase
	// Targets lists category prefixes affected by this compaction operation.
	Targets []ContextCompactionTarget
	// SummaryCategoryID identifies the category receiving the compacted summary output.
	SummaryCategoryID string
	// Released holds the explicitly host-reported capacity released by compaction.
	Released ContextAmount
	// Detail provides optional caller-localized explanatory text for the current phase.
	Detail string
}

// ContextWindowOptions configures an advanced context view backed by a
// ContextCapacityState. Snapshot facts (Model, ModelIcon, Reasoning, Threshold,
// Buffer, Compaction) and disclosure preferences (WindowExpanded,
// CategoriesExpanded) live on the state. ReserveLabel optionally names
// ContextSnapshot.Buffer more precisely; the library does not infer whether it
// reserves output or automatic compaction. OnCompact is an intent only; the
// host owns execution, request matching and publishing subsequent snapshots.
// Disable the view with native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type ContextWindowOptions struct {
	// ReserveLabel optionally overrides the default localized name for ContextSnapshot.Buffer.
	ReserveLabel prop.Text
	// OnCompact is invoked when the user requests compaction; nil hides the compact action.
	OnCompact func()
	// CompactDisabled disables the compact action independently of host availability.
	CompactDisabled prop.Bool
}

type contextWindowTransition struct {
	initialized   bool
	from, target  metercore.WindowMetrics
	fromColors    [metercore.WindowCells]s.Color
	cells         [metercore.WindowCells]contextWindowCell
	cellsPub      *publishedSnapshot
	progressAnim  *ui.Animated
	receiptReveal bool
	grid          metercore.WindowGridGeometry
	gridOriginX   float32
	gridOriginY   float32
}

type activeItemKey struct {
	key metercore.ItemKey
	ok  bool
}

type displayWindowMetrics struct {
	m metercore.WindowMetrics
	p float32
}

var contextWindowSnapAnim = ui.Animation{Duration: 620 * time.Millisecond}

// ContextWindow adds an approximate occupancy map and host-reported compaction
// to the basic context readings. Totals remain visible during inspection and
// folding. No content is read, removed, summarized or persisted by this view.
// Passing a nil state returns an empty element.
func ContextWindow(st *ContextCapacityState, o ContextWindowOptions) ui.Element {
	if st == nil {
		return ui.Element{}
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readSnap := func() *ContextSnapshot { return &st.published().snap }
	readComp := func() ContextCompaction { return st.published().snap.Compaction }
	winExpSig := st.ensureWindowExpSig()
	catExpSig := st.ensureCategoriesExpSig()
	ambientPace := motion.PaceOf(motion.CadenceAmbient)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)
	tokens := paintutil.ObserveTheme(root)
	avail := observeAvailability(root)

	ic := newInspectionController()
	btnVisibleSig := ui.NewSignal(false).OwnedWrite()
	compCtrl := newCompactionController(c, st, avail.instant, btnVisibleSig)

	planMemo := readers.MemoFunc(func() *contextUsagePlanResult {
		snapshot := computeContextUsagePlan(c, *tokens.Get(), *readSnap(), prop.ReadText(o.ReserveLabel), "windowMismatch", "windowOver")
		return &snapshot
	}, sameContextUsagePlanResult)
	targetIdxMemo := readers.MemoFunc(func() *compactionTargetIndex {
		snapshot := buildCompactionTargetIndex(planMemo.Get().plan.Items, readComp().Targets)
		return &snapshot
	}, sameCompactionTargetIndex)

	activeIdxMemo := ic.follow(&alive, func() []metercore.TrackItem { return planMemo.Get().plan.Items }, avail.disabled)

	activeKeyMemo := readers.MemoFunc(func() *activeItemKey {
		idx := activeIdxMemo.Get()
		items := planMemo.Get().plan.Items
		if idx >= 0 && idx < len(items) {
			ak := activeItemKey{key: items[idx].Key, ok: true}
			return &ak
		}
		return &activeItemKey{}
	}, func(a, b *activeItemKey) bool { return *a == *b })

	// Window cell/metrics transition state.
	tr := &contextWindowTransition{
		progressAnim: ui.NewAnimated(1, contextWindowSnapAnim),
	}
	ui.OnCleanup(tr.progressAnim.Stop)

	metricsRevSig := ui.NewSignal[uint64](0).OwnedWrite()

	type windowTransSnap struct {
		pub     *publishedSnapshot
		plan    *contextUsagePlanResult
		stamp   uint64
		instant bool
	}
	readers.WatchAny(func() any {
		return windowTransSnap{
			pub:     st.published(),
			plan:    planMemo.Get(),
			stamp:   paintutil.TokenStamp(tokens.Get()),
			instant: avail.instant.Get(),
		}
	}, func(nextRaw, _ any) {
		if !alive {
			return
		}
		next := nextRaw.(windowTransSnap)
		snap := next.pub.snap
		res := next.plan
		tok := tokens.Peek()
		var slots [metercore.WindowCells]metercore.WindowCellSlot
		cells := projectContextWindowCells(*tok, snap, res.plan.Items, res.itemCols, &slots)
		target := metercore.ExtractWindowMetrics(toCoreAmount(snap.Used), toCoreAmount(snap.Window), toCoreAmount(snap.Remaining), toCoreAmountPtr(snap.Buffer))
		instant := next.instant || avail.syncDis()
		tr.cellsPub = next.pub
		if !tr.initialized {
			tr.initialized = true
			tr.from = target
			tr.target = target
			tr.cells = cells
			for i := range cells {
				tr.fromColors[i] = cells[i].color
			}
			paintutil.Snap(tr.progressAnim, 1)
			metricsRevSig.Set(metricsRevSig.Peek() + 1)
			return
		}
		if target != tr.target || cells != tr.cells {
			curP := tr.progressAnim.Peek()
			tr.receiptReveal = false
			tr.from = metercore.LerpWindowMetrics(tr.from, tr.target, curP)
			for i := range cells {
				tr.fromColors[i] = tr.fromColors[i].Mix(tr.cells[i].color, metercore.WindowCellProgress(i, curP))
			}
			tr.target = target
			tr.cells = cells
			if instant || !metercore.SameKnownMetrics(tr.from, target) {
				tr.from = target
				paintutil.Snap(tr.progressAnim, 1)
			} else {
				paintutil.Snap(tr.progressAnim, 0)
				tr.progressAnim.Animate(1, contextWindowSnapAnim)
			}
			metricsRevSig.Set(metricsRevSig.Peek() + 1)
			return
		}
		if instant && (tr.progressAnim.Peek() != 1 || !ui.Untrack(tr.progressAnim.Settled)) {
			paintutil.Snap(tr.progressAnim, 1)
		}
	})

	// Mark receiptReveal when a compaction transitions into Done.
	ui.Watch(compCtrl.phaseChangeGen.Get, func(gen, prev uint64) {
		if alive && gen != prev && gen > 0 {
			tr.receiptReveal = st.publishedPeek().snap.Compaction.Phase == ContextCompactionDone
		}
	})

	displayMetricsMemo := readers.MemoFunc(func() *displayWindowMetrics {
		_ = metricsRevSig.Get()
		p := tr.progressAnim.Get()
		dm := displayWindowMetrics{
			m: metercore.LerpWindowMetrics(tr.from, tr.target, p),
			p: p,
		}
		return &dm
	}, func(a, b *displayWindowMetrics) bool { return *a == *b })

	// Escape clears pinned inspection first, bubbling to ExpandableCard when unpinned.
	root.OnKey(ic.escape(avail.inputUnavailable))

	summarySlot := func() {
		ui.Show(func() bool { return readSnap().Model != "" }, func() {
			tipFn := func() string {
				snap := readSnap()
				lbl := snap.Model
				if snap.Reasoning != "" {
					lbl += " · " + snap.Reasoning
				}
				return lbl
			}
			tag.Tag(func() string { return readSnap().Model }, tag.Options{
				Icon:       func() *ui.SVG { return readSnap().ModelIcon },
				Borderless: true,
			}).Style(
				s.MinHeight(20),
				s.Background(func() s.Color { return tokens.Get().Surface.Subtle }),
			).Tooltip(tipFn).Children(func() {
				ui.Text(func() string {
					if r := readSnap().Reasoning; r != "" {
						return "· " + r
					}
					return ""
				}).Style(
					s.SingleLine(true),
					s.NoShrink(true),
					paintutil.Caption(tokens),
				).Hidden(func() bool { return readSnap().Reasoning == "" })
			})
		})
	}

	foldedTrackDataMemo := readers.MemoFunc(func() *usageTrackData {
		res := planMemo.Get()
		return &usageTrackData{
			items:       res.plan.Items,
			colors:      res.itemCols,
			denominator: res.plan.Limit,
			used:        res.plan.Used,
			limit:       readSnap().Window.Amount,
			keyboard:    false,
			saturate:    false,
		}
	}, sameUsageTrackData)

	cardOpts := card.ExpandableCardOptions{
		Title:   i18n.Live(c, "usageContext"),
		Icon:    icons.CircleDot(),
		Summary: summarySlot,
		Overview: func() {
			mountContextWindowSummary(c, readSnap, displayMetricsMemo, winExpSig, tokens)
			estMemo := ui.NewMemo(func() bool { return readSnap().CategoriesEstimated })
			ui.Show(estMemo, func() {
				mountContextUsageEstimateCaption(c, tokens)
			})

			ui.Show(func() bool {
				return !winExpSig.Get() && planMemo.Get().plan.Known
			}, func() {
				runningMemo := ui.NewMemo(func() bool {
					snap := readSnap()
					win := toCoreAmount(snap.Window)
					return snap.Compaction.Phase == ContextCompactionRunning && metercore.AmountValid(win) && win.Amount > 0
				})
				track := mountUsageTrack(c, &alive, foldedTrackDataMemo, ic, activeIdxMemo, tokens, avail, usageTrackConfig{
					height:         4,
					gap:            1,
					dimFade:        .72,
					decorateActive: runningMemo,
					decorateEpoch:  func() time.Time { compCtrl.phaseAtRev.Get(); return compCtrl.phaseAt },
					prefixShare: func(item metercore.TrackItem) float32 {
						if readComp().Phase != ContextCompactionRunning || item.Value <= 0 {
							return 0
						}
						amount := targetIdxMemo.Get().amountFor(item)
						if amount <= 0 {
							return 0
						}
						return float32(amount / item.Value)
					},
					decorate: func(p *ui.Painter, fp *mount.FramePacer, box ui.Rect, item metercore.TrackItem, color s.Color, still bool) {
						if !runningMemo.Peek() {
							fp.Cancel()
							return
						}
						amount := targetIdxMemo.Peek().amountFor(item)
						if amount == 0 {
							fp.Cancel()
							return
						}
						box.W *= float32(amount / item.Value)
						tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
						surf := paintutil.PainterColor(p, tok, tok.Surface.Base)
						outline := paintutil.PainterColor(p, tok, tok.Border.Strong)
						paintCompactionStrip(p, fp, ambientPace.Peek(), box, color, surf, outline, compCtrl.phaseAt, still)
					},
				})
				track.Style(s.Dynamic(func() s.Attr {
					if !readSnap().CategoriesEstimated {
						return s.Attr{}
					}
					tok := tokens.Get()
					return s.Of(
						s.Background(meterEmptyTrackColor(*tok, false)),
						s.Radius(metercore.TrackRadius(4, tok.Radius.Control)),
					)
				}))
			})

			ui.Show(estMemo, func() {
				mountContextUsageNotices(func() contextUsageNotices { return planMemo.Get().notices }, tokens)
			})
		},
	}

	root.Children(func() {
		card.ExpandableCard(winExpSig, cardOpts, func() {
			mountContextWindowGrid(
				c, &alive, st, readSnap,
				planMemo, targetIdxMemo, tr, ic, activeKeyMemo, compCtrl,
				tokens, avail,
				metricsRevSig, ambientPace,
			)
			mountContextWindowCategories(
				c, &alive, readSnap,
				planMemo, catExpSig, winExpSig,
				ic, activeIdxMemo, activeKeyMemo,
				tokens, avail,
			)

			ui.Show(func() bool { return !readSnap().CategoriesEstimated }, func() {
				mountContextUsageNotices(func() contextUsageNotices { return planMemo.Get().notices }, tokens)
			})

			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Wrap(true),
				s.Gap(theme.SpaceInline),
				s.Align(s.Center),
				s.Padding(theme.SpaceInline, 0, 0),
			).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					availText := ui.Text(func() string {
						dm := displayMetricsMemo.Get()
						amt := metercore.DisplayedWindowAmount(toCoreAmount(readSnap().Remaining), dm.m[2], dm.p)
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowAvailable", map[string]any{"amount": amt})
					}).Style(
						s.FontFeatures("tnum"),
						paintutil.CaptionSize(tokens),
					)
					compCtrl.attachReceiptSemantics(c, availText)

					ui.Text(func() string {
						buf := readSnap().Buffer
						if buf == nil {
							return ""
						}
						lbl := prop.TextOr(o.ReserveLabel, i18n.TextFor(i18n.ResolveLocaleIn(c), "usageBuffer", nil))
						dm := displayMetricsMemo.Get()
						return lbl + " · " + metercore.DisplayedWindowAmount(toCoreAmount(*buf), dm.m[3], dm.p)
					}).Style(
						s.FontFeatures("tnum"),
						paintutil.Caption(tokens),
					).Hidden(func() bool { return readSnap().Buffer == nil })
				})

				if o.OnCompact != nil {
					cb := compCtrl.mountActionButton(c, o.CompactDisabled, tokens)
					cbInView := cb.InView(ui.InViewOptions{})
					ui.OnCleanup(func() {
						if btnVisibleSig.Peek() {
							btnVisibleSig.Set(false)
						}
					})
					ui.Watch(func() bool {
						iv := cbInView.Get()
						op := winExpSig.Get()
						return iv && op
					}, func(vis, _ bool) {
						if alive && btnVisibleSig.Peek() != vis {
							btnVisibleSig.Set(vis)
						}
					})
					bindMeterAction(cb, &alive, meterActionOpts{
						unavailable: avail.inputUnavailable,
						token: func() uint64 {
							pub := st.publishedPeek()
							if pub.snap.Compaction.Phase == ContextCompactionRunning || readers.PeekBool(o.CompactDisabled) {
								return 0
							}
							return pub.compactGen + 1
						},
					}, func() {
						pub := st.publishedPeek()
						if pub.snap.Compaction.Phase == ContextCompactionRunning || readers.PeekBool(o.CompactDisabled) {
							return
						}
						o.OnCompact()
					})
				}
			})
		})

		ui.Show(func() bool {
			comp := readComp()
			return comp.Phase != ContextCompactionIdle || comp.Detail != ""
		}, func() {
			mountContextWindowStatus(c, readComp)
		})

		metaMemo := ui.NewMemo(func() string {
			snap := readSnap()
			return metercore.JoinNonEmpty(" · ", snap.Scope, snap.Basis, snap.At, snap.SourceLabel, snap.Detail)
		})
		ui.Text(metaMemo.Get).Style(
			paintutil.Caption(tokens),
		).Selectable().Hidden(func() bool { return metaMemo.Get() == "" })
	})

	return root
}

func mountContextWindowSummary(
	c *ui.Context,
	readSnap func() *ContextSnapshot,
	displayMetrics ui.Reader[*displayWindowMetrics],
	openMemo ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
) {
	type interpolatedReading struct {
		usedCore, winCore metercore.Amount
		reading           ContextSnapshot
	}
	interpMemo := readers.MemoFunc(func() *interpolatedReading {
		snap := readSnap()
		dm := displayMetrics.Get()
		usedCore, winCore, clearPct := metercore.InterpolatedSnapshotReading(toCoreAmount(snap.Used), toCoreAmount(snap.Window), dm.m)
		reading := *snap
		reading.Used, reading.Window = fromCoreAmount(usedCore), fromCoreAmount(winCore)
		if clearPct {
			reading.Percent = ""
		}
		return &interpolatedReading{usedCore: usedCore, winCore: winCore, reading: reading}
	}, func(a, b *interpolatedReading) bool {
		if a == nil || b == nil {
			return a == b
		}
		return sameMeterAmount(a.usedCore, b.usedCore) &&
			sameMeterAmount(a.winCore, b.winCore) &&
			sameContextSnapshot(a.reading, b.reading)
	})

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceInline),
		s.Align(s.Baseline),
	).Children(func() {
		ui.Show(openMemo.Get, func() {
			ui.Text(func() string { return metercore.FormatContextUsageAmount(interpMemo.Get().usedCore) }).Style(
				s.FontWeight(s.Semibold),
				s.FontFeatures("tnum"),
				s.FontSize(func() float32 { return tokens.Get().Typography.Title }),
			)
			ui.Text(func() string { return "/ " + metercore.FormatContextUsageAmount(interpMemo.Get().winCore) }).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.FontFeatures("tnum"),
				paintutil.Caption(tokens),
			)
			mountContextWindowPercent(c, func() *ContextSnapshot { return &interpMemo.Get().reading }, tokens, false)
		}, func() {
			mountContextWindowPercent(c, func() *ContextSnapshot { return &interpMemo.Get().reading }, tokens, true)
			ui.Text(i18n.Live(c, "usageUsed")).Style(
				paintutil.Caption(tokens),
			)
			ui.Text(func() string {
				im := interpMemo.Get()
				return metercore.FormatContextUsageAmount(im.usedCore) + " / " + metercore.FormatContextUsageAmount(im.winCore)
			}).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.TextAlign(s.End),
				s.FontFeatures("tnum"),
				paintutil.Caption(tokens),
			)
		})
	})
}

func mountContextWindowPercent(c *ui.Context, readReading func() *ContextSnapshot, tokens ui.Reader[*theme.Tokens], large bool) {
	ratioMemo := readers.MemoFunc(func() *ratioState {
		r, k := contextPercentRatio(*readReading())
		rs := ratioState{ratio: r, known: k}
		return &rs
	}, func(a, b *ratioState) bool { return *a == *b })
	textFn := func() string {
		rk := ratioMemo.Get()
		return contextPercentText(c, *readReading(), rk.ratio, rk.known)
	}
	ui.Text(textFn).Style(
		s.NoShrink(true),
		s.FontFeatures("tnum"),
		s.Padding(2, 6),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			rk := ratioMemo.Get()
			tone := contextPercentTone(*tok, rk.ratio, rk.known)
			attrs := []s.Attr{
				s.Radius(tok.Radius.Small),
				s.Background(tone.Surface),
				s.TextColor(tone.Text),
			}
			if large {
				attrs = append(attrs, s.FontSize(tok.Typography.Section), s.FontWeight(s.Semibold))
			} else {
				attrs = append(attrs, s.FontSize(tok.Typography.Caption), s.FontWeight(s.Medium))
			}
			return s.Of(attrs...)
		}),
	)
}

type compactionReceiptSnap struct {
	phase    metercore.CompactionPhase
	detail   string
	released metercore.Amount
}

func receiptSnapOf(f metercore.CompactionFact) compactionReceiptSnap {
	return compactionReceiptSnap{
		phase:    f.Phase,
		detail:   f.Detail,
		released: f.Released,
	}
}

// compactionTargetIndex maps each category TrackItem to its largest valid
// compaction target prefix in O(N + T) time without per-segment target scans.
type compactionTargetIndex struct {
	hasTargets bool
	byID       map[string]float64
	byKey      map[metercore.ItemKey]float64
}

func sameFloat64(a, b float64) bool { return a == b || (math.IsNaN(a) && math.IsNaN(b)) }

func sameMeterAmount(a, b metercore.Amount) bool {
	return a.Known == b.Known && sameFloat64(a.Amount, b.Amount) && a.Text == b.Text && a.Quality == b.Quality
}

func sameTrackItem(a, b metercore.TrackItem) bool {
	return a.Key == b.Key && a.Label == b.Label && sameFloat64(a.Value, b.Value) &&
		a.AmountLabel == b.AmountLabel && a.ColorSlot == b.ColorSlot && a.SourceIndex == b.SourceIndex
}

func sameUsageTrackData(a, b *usageTrackData) bool {
	return sameFloat64(a.denominator, b.denominator) && sameFloat64(a.used, b.used) && sameFloat64(a.limit, b.limit) &&
		a.label == b.label && a.unit == b.unit && a.keyboard == b.keyboard && a.saturate == b.saturate &&
		slices.EqualFunc(a.items, b.items, sameTrackItem) && slices.Equal(a.colors, b.colors)
}

func sameCompactionTargetIndex(a, b *compactionTargetIndex) bool {
	return a.hasTargets == b.hasTargets && maps.EqualFunc(a.byID, b.byID, sameFloat64) && maps.EqualFunc(a.byKey, b.byKey, sameFloat64)
}

func sameContextUsageRow(a, b metercore.ContextUsageRow) bool {
	return a.Key == b.Key && a.Label == b.Label && sameMeterAmount(a.Value, b.Value) &&
		a.Percent == b.Percent && a.TrackIndex == b.TrackIndex && a.ColorSlot == b.ColorSlot && a.SourceIndex == b.SourceIndex
}

func sameContextUsagePlanResult(a, b *contextUsagePlanResult) bool {
	return a.plan.Notices == b.plan.Notices && sameFloat64(a.plan.Used, b.plan.Used) &&
		sameFloat64(a.plan.Limit, b.plan.Limit) && a.plan.Known == b.plan.Known && a.notices == b.notices &&
		slices.EqualFunc(a.plan.Rows, b.plan.Rows, sameContextUsageRow) &&
		slices.EqualFunc(a.plan.Items, b.plan.Items, sameTrackItem) &&
		slices.Equal(a.itemCols, b.itemCols) && slices.Equal(a.rowCols, b.rowCols)
}

func buildCompactionTargetIndex(items []metercore.TrackItem, targets []ContextCompactionTarget) compactionTargetIndex {
	if len(targets) == 0 || len(items) == 0 {
		return compactionTargetIndex{}
	}
	catFirst := make(map[string]int, len(items))
	var dupIDs map[string]struct{}
	for i := range items {
		it := items[i]
		if it.Key.Kind != metercore.ItemCategory || it.Key.ID == "" || !metercore.FinitePositive(it.Value) {
			continue
		}
		if _, exists := catFirst[it.Key.ID]; exists {
			if dupIDs == nil {
				dupIDs = make(map[string]struct{})
			}
			dupIDs[it.Key.ID] = struct{}{}
		} else {
			catFirst[it.Key.ID] = i
		}
	}
	if len(catFirst) == 0 {
		return compactionTargetIndex{}
	}

	byID := make(map[string]float64, min(len(catFirst), len(targets)))
	var dupCandidates map[string][]float64
	for i := range targets {
		t := targets[i]
		if t.CategoryID == "" || !metercore.IsFinite(t.Amount) || t.Amount <= 0 {
			continue
		}
		idx, ok := catFirst[t.CategoryID]
		if !ok {
			continue
		}
		if dupIDs != nil {
			if _, isDup := dupIDs[t.CategoryID]; isDup {
				if dupCandidates == nil {
					dupCandidates = make(map[string][]float64)
				}
				dupCandidates[t.CategoryID] = append(dupCandidates[t.CategoryID], t.Amount)
				continue
			}
		}
		if t.Amount <= items[idx].Value {
			if prev, exists := byID[t.CategoryID]; !exists || t.Amount > prev {
				byID[t.CategoryID] = t.Amount
			}
		}
	}

	var byKey map[metercore.ItemKey]float64
	if len(dupCandidates) > 0 {
		byKey = make(map[metercore.ItemKey]float64, len(items))
		for i := range items {
			it := items[i]
			if it.Key.Kind != metercore.ItemCategory || it.Key.ID == "" || !metercore.FinitePositive(it.Value) {
				continue
			}
			if cands, ok := dupCandidates[it.Key.ID]; ok {
				var best float64
				for _, amt := range cands {
					if amt <= it.Value && amt > best {
						best = amt
					}
				}
				if best > 0 {
					byKey[it.Key] = best
				}
			} else if amt, ok := byID[it.Key.ID]; ok && amt <= it.Value {
				byKey[it.Key] = amt
			}
		}
	}

	return compactionTargetIndex{
		hasTargets: len(byID) > 0 || len(byKey) > 0,
		byID:       byID,
		byKey:      byKey,
	}
}

func (ix compactionTargetIndex) amountFor(item metercore.TrackItem) float64 {
	if !ix.hasTargets || item.Key.Kind != metercore.ItemCategory || item.Key.ID == "" || !metercore.FinitePositive(item.Value) {
		return 0
	}
	if ix.byKey != nil {
		return ix.byKey[item.Key]
	}
	amt := ix.byID[item.Key.ID]
	if amt > 0 && amt <= item.Value {
		return amt
	}
	return 0
}

// projectCompactionAffectedLinear marks which of the 200 occupancy cells fall
// within any valid compaction target prefix in O(N + 200) time using a single
// monotonic cell cursor over pre-indexed targets.
func projectCompactionAffectedLinear(window metercore.Amount, items []metercore.TrackItem, ix compactionTargetIndex, out *[metercore.WindowCells]bool) {
	*out = [metercore.WindowCells]bool{}
	if !metercore.AmountValid(window) || window.Amount <= 0 || !ix.hasTargets {
		return
	}
	winAmt := window.Amount
	start := 0.0
	cell := 0
	for idx := range items {
		item := items[idx]
		if item.Key.Kind != metercore.ItemCategory {
			continue
		}
		val := item.Value
		if !metercore.IsFinite(val) || val < 0 {
			val = 0
		}
		if amount := ix.amountFor(item); amount > 0 {
			end := start + amount
			for cell < metercore.WindowCells {
				at := (float64(cell) + 0.5) / metercore.WindowCells * winAmt
				if at < start {
					cell++
					continue
				}
				if at >= end {
					break
				}
				out[cell] = true
				cell++
			}
		}
		start += val
	}
}

type compactionController struct {
	c              *ui.Context
	alive          bool
	core           metercore.CompactionStatus
	phaseSig       *ui.Signal[metercore.CompactionPhase]
	phaseAt        time.Time
	phaseAtRev     *ui.Signal[uint64]
	lastReceiptSig *ui.Signal[*compactionReceiptSnap]
	doneGlyphSig   *ui.Signal[bool]
	phaseChangeGen *ui.Signal[uint64]
	cancelDone     func()
}

var zeroReceiptSnap = &compactionReceiptSnap{}

func newCompactionController(
	c *ui.Context,
	st *ContextCapacityState,
	instant ui.Reader[bool],
	btnVisible ui.Reader[bool],
) *compactionController {
	cc := &compactionController{
		c:              c,
		alive:          true,
		phaseSig:       ui.NewSignal(metercore.CompactionIdle).OwnedWrite(),
		phaseAtRev:     ui.NewSignal[uint64](0).OwnedWrite(),
		lastReceiptSig: ui.NewSignal(zeroReceiptSnap).OwnedWrite(),
		doneGlyphSig:   ui.NewSignal(false).OwnedWrite(),
		phaseChangeGen: ui.NewSignal[uint64](0).OwnedWrite(),
	}
	ui.OnCleanup(func() {
		cc.alive = false
		cc.cancelDoneTimer()
	})

	type compObsSnap struct {
		pub     *publishedSnapshot
		instant bool
		btnVis  bool
	}
	readers.WatchAny(func() any {
		return compObsSnap{
			pub:     st.published(),
			instant: instant.Get(),
			btnVis:  btnVisible.Get(),
		}
	}, func(nextRaw, _ any) {
		if !cc.alive {
			return
		}
		next := nextRaw.(compObsSnap)
		comp := next.pub.snap.Compaction
		now := c.Now()
		changed := cc.core.Observe(now, metercore.CompactionFact{
			ID:                comp.ID,
			Phase:             metercore.CompactionPhase(comp.Phase),
			SummaryCategoryID: comp.SummaryCategoryID,
			Released:          toCoreAmount(comp.Released),
			Detail:            comp.Detail,
		})
		if cc.phaseSig.Peek() != cc.core.Phase {
			cc.phaseSig.Set(cc.core.Phase)
		}
		if cc.phaseAt != cc.core.PhaseAt {
			cc.phaseAt = cc.core.PhaseAt
			cc.phaseAtRev.Set(cc.phaseAtRev.Peek() + 1)
		}
		rec := receiptSnapOf(cc.core.LastReceipt)
		if cur := cc.lastReceiptSig.Peek(); cur == nil || *cur != rec {
			cp := rec
			cc.lastReceiptSig.Set(&cp)
		}
		if changed {
			cc.phaseChangeGen.Set(cc.phaseChangeGen.Peek() + 1)
		}

		// Schedule or cancel the finite 850 ms Done-check glyph timer bound to
		// the mounted compact button's visibility, stop conditions, and remaining time.
		cc.cancelDoneTimer()
		if cc.core.Phase == metercore.CompactionDone {
			rem := cc.core.DoneGlyphRemaining(now, 850*time.Millisecond)
			if rem > 0 {
				if next.instant {
					if cc.doneGlyphSig.Peek() {
						cc.doneGlyphSig.Set(false)
					}
					return
				}
				if !cc.doneGlyphSig.Peek() {
					cc.doneGlyphSig.Set(true)
				}
				if next.btnVis {
					cc.cancelDone = c.After(rem, func() {
						cc.cancelDone = nil
						if cc.alive && cc.doneGlyphSig.Peek() {
							cc.doneGlyphSig.Set(false)
						}
					})
				}
				return
			}
		}
		if cc.doneGlyphSig.Peek() {
			cc.doneGlyphSig.Set(false)
		}
	})

	return cc
}

func (cc *compactionController) cancelDoneTimer() {
	if cc.cancelDone != nil {
		cc.cancelDone()
		cc.cancelDone = nil
	}
}

func (cc *compactionController) attachReceiptSemantics(c *ui.Context, el ui.Element) {
	receiptFn := func() string {
		rec := cc.lastReceiptSig.Get()
		if rec == nil || rec.phase == metercore.CompactionIdle {
			return ""
		}
		last := ContextCompaction{
			Phase:    ContextCompactionPhase(rec.phase),
			Detail:   rec.detail,
			Released: fromCoreAmount(rec.released),
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowLastCompaction", map[string]any{"receipt": contextWindowReceiptText(c, last)})
	}
	el.Description(receiptFn).Tooltip(receiptFn)
	ui.Watch(func() bool {
		rec := cc.lastReceiptSig.Get()
		return rec != nil && rec.phase != metercore.CompactionIdle
	}, func(hasReceipt, prev bool) {
		if hasReceipt {
			el.TabStop(true)
		} else if prev {
			el.TabStop(false)
		}
	})
}

const compactActionMinWidth float32 = 148

func compactActionWidth(c *ui.Context, tok *theme.Tokens) float32 {
	loc := i18n.ResolveLocaleIn(c)
	fs := buttonface.Style{Size: button.Small}
	fontSize := buttonface.FontSize(tok, fs)
	wIdle := buttonface.MeasureLabelWidth(c, tok, i18n.TextFor(loc, "windowCompact", nil), fontSize)
	wBusy := buttonface.MeasureLabelWidth(c, tok, i18n.TextFor(loc, "windowSummarizing", nil), fontSize)
	padding, gap := buttonface.SizeSpacing(button.Small, tok)
	natural := float32(math.Ceil(float64(max(wIdle, wBusy) + button.Small.IconSize() + gap + 2*padding + 2*theme.BorderWidthBase)))
	return max(compactActionMinWidth, natural)
}

func (cc *compactionController) mountActionButton(c *ui.Context, disabledProp prop.Bool, tokens ui.Reader[*theme.Tokens]) ui.Element {
	labelFn := func() string {
		key := "windowCompact"
		if cc.phaseSig.Get() == metercore.CompactionRunning {
			key = "windowSummarizing"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}
	iconFn := func() *ui.SVG {
		switch cc.phaseSig.Get() {
		case metercore.CompactionDone:
			if cc.doneGlyphSig.Get() {
				return icons.Check()
			}
		case metercore.CompactionFailed:
			return icons.CircleAlert()
		}
		return icons.Minimize2()
	}
	action := pixelbutton.Button(labelFn, pixelbutton.Options{
		SummaryGlyph: true,
		Icon:         iconFn,
		Style: button.Style{
			Variant: button.Neutral,
			Size:    button.Small,
			Busy:    func() bool { return cc.phaseSig.Get() == metercore.CompactionRunning },
		},
	})
	mount.BindDisabled(action, disabledProp)
	return action.Style(
		s.MinWidth(func() float32 { return compactActionWidth(c, tokens.Get()) }),
		s.MaxWidth(s.Fill),
		s.Shrink(1),
	)
}

func contextWindowReceiptText(c *ui.Context, o ContextCompaction) string {
	loc := i18n.ResolveLocaleIn(c)
	label := i18n.TextFor(loc, "indicatorUnknown", nil)
	if o.Phase == ContextCompactionIdle {
		label = o.Detail
	}
	switch o.Phase {
	case ContextCompactionRunning:
		label = i18n.TextFor(loc, "windowRunning", nil)
	case ContextCompactionDone:
		label = i18n.TextFor(loc, "windowCompleted", nil)
		released := toCoreAmount(o.Released)
		if metercore.AmountValid(released) {
			label = i18n.TextFor(loc, "windowReleased", map[string]any{"amount": metercore.FormatContextUsageAmount(released)})
		}
	case ContextCompactionFailed:
		label = i18n.TextFor(loc, "windowFailed", nil)
	case ContextCompactionCancelled:
		label = i18n.TextFor(loc, "windowCancelled", nil)
	}
	if o.Detail != "" && o.Phase != ContextCompactionIdle {
		label += " · " + o.Detail
	}
	return label
}

func mountContextWindowStatus(c *ui.Context, readComp func() ContextCompaction) {
	// Retain the explicit receipt for assistive technology without a visible
	// result row, a second spinner or any contribution to the card's geometry.
	ui.Box().Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).Role(ui.RoleStatus).Label(func() string {
		return contextWindowReceiptText(c, readComp())
	})
}
