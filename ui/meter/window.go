package meter

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextCompactionPhase is a host-reported operation fact. Rendering and time
// never advance it. Failed and Cancelled do not edit the supplied snapshot.
type ContextCompactionPhase uint8

const (
	ContextCompactionIdle ContextCompactionPhase = iota
	ContextCompactionRunning
	ContextCompactionDone
	ContextCompactionFailed
	ContextCompactionCancelled
)

// ContextCompactionTarget identifies the older prefix being folded within one
// category. Amount shares the snapshot's unit and must be positive, finite and
// no larger than that category. Omit unknown ranges: they are not guessed.
type ContextCompactionTarget struct {
	CategoryID string
	Amount     float64
}

// ContextCompaction describes one original request. ID follows its host request,
// Targets identify affected content, and SummaryCategoryID identifies the result
// category. Released is explicitly supplied, not inferred from a total decrease
// that might include unrelated file removal. Detail is caller-localized text.
type ContextCompaction struct {
	ID                string
	Phase             ContextCompactionPhase
	Targets           []ContextCompactionTarget
	SummaryCategoryID string
	Released          ContextAmount
	Detail            string
}

// ContextWindowOptions configures an advanced context view. Usage shares the
// basic panel's host-owned disclosure and budget contract.
// ReserveLabel optionally names Usage.Buffer more precisely; the library does
// not infer whether it reserves output or automatic compaction. Threshold is an
// optional fraction in (0,1], not an automatic execution policy. OnCompact is an
// intent only; the host owns execution, request matching and publishing
// subsequent snapshots. Model and Reasoning are short host-localized identity
// labels; ModelIcon is an optional read-only brand mark. They share one
// noninteractive metadata tag. CategoriesExpanded optionally retains the
// category list's independent disclosure preference; nil uses window-local
// state, initially expanded. Reactive *Func overrides take precedence over
// their static counterparts and never fall back to static values when returning
// nil.
type ContextWindowOptions struct {
	Usage                  ContextUsageOptions
	CategoriesExpanded     *ui.Signal[bool]
	CategoriesExpandedFunc func() *ui.Signal[bool]
	Model                  string
	ModelFunc              func() string
	ReserveLabel           string
	ReserveLabelFunc       func() string
	ModelIcon              *ui.SVG
	ModelIconFunc          func() *ui.SVG
	Reasoning              string
	ReasoningFunc          func() string
	Threshold              float64
	ThresholdFunc          func() float64
	Compaction             ContextCompaction
	CompactionFunc         func() ContextCompaction
	OnCompact              func()
	OnCompactFunc          func() func()
	CompactDisabled        bool
	CompactDisabledFunc    func() bool
	Disabled               bool
	DisabledFunc           func() bool
	ReduceMotion           bool
	ReduceMotionFunc       func() bool
}

type contextWindowTransition struct {
	initialized   bool
	from, target  metercore.WindowMetrics
	fromColors    [metercore.WindowCells]s.Color
	cells         [metercore.WindowCells]contextWindowCell
	progressAnim  *ui.Animated
	receiptReveal bool
	grid          metercore.WindowGridGeometry
	gridOriginX   float32
	gridOriginY   float32
}

var contextWindowSnapAnim = ui.Animation{Duration: 620 * time.Millisecond}

// ContextWindow adds an approximate occupancy map and host-reported compaction
// to the basic context readings. Totals remain visible during inspection and
// folding. No content is read, removed, summarized or persisted by this view.
func ContextWindow[V ContextSnapshotSource](v V, o ContextWindowOptions) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readSnap, _ := snapshotSource(v)
	readBuffer, _ := readers.Pointer(o.Usage.Buffer, o.Usage.BufferFunc)
	readModel, _ := readers.Option(o.Model, o.ModelFunc)
	readReserveLabel, _ := readers.Option(o.ReserveLabel, o.ReserveLabelFunc)
	readModelIcon, _ := readers.Option(o.ModelIcon, o.ModelIconFunc)
	readReasoning, _ := readers.Option(o.Reasoning, o.ReasoningFunc)
	readThreshold, _ := readers.Option(o.Threshold, o.ThresholdFunc)
	readComp, _ := optCompaction(o.Compaction, o.CompactionFunc)
	readOnCompact, _ := readers.Replace(o.OnCompact, o.OnCompactFunc)
	readCompactDisabled, _ := readers.Option(o.CompactDisabled, o.CompactDisabledFunc)
	readWinDis, winDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readUsageDis, usageDisDyn := readers.Option(o.Usage.Disabled, o.Usage.DisabledFunc)
	readWinRed, _ := readers.Option(o.ReduceMotion, o.ReduceMotionFunc)
	readUsageRed, _ := readers.Option(o.Usage.ReduceMotion, o.Usage.ReduceMotionFunc)

	disOptDyn := winDisDyn || usageDisDyn
	staticDisabled := o.Disabled || o.Usage.Disabled
	readOwnDisabled := func() bool { return readWinDis() || readUsageDis() }

	reduced := mount.Reduced(o.ReduceMotion || o.Usage.ReduceMotion, func() bool {
		return readWinRed() || readUsageRed()
	})

	var (
		expVersioned ui.Reader[mount.Owner[*ui.Signal[bool]]]
		expReader    ui.Reader[*ui.Signal[bool]]
	)
	if o.Usage.ExpandedFunc != nil {
		expVersioned = mount.TrackOwner(o.Usage.ExpandedFunc)
		expReader = ui.NewMemo(func() *ui.Signal[bool] { return expVersioned.Get().Value })
	} else {
		expVersioned = mount.StaticOwner(o.Usage.Expanded)
		expReader = ui.NewSignal(o.Usage.Expanded)
	}

	localCatOpen := ui.NewSignal(true).OwnedWrite()
	var (
		catExpVersioned ui.Reader[mount.Owner[*ui.Signal[bool]]]
		catExpReader    ui.Reader[*ui.Signal[bool]]
	)
	if o.CategoriesExpandedFunc != nil {
		catExpVersioned = mount.TrackOwner(func() *ui.Signal[bool] {
			if sig := o.CategoriesExpandedFunc(); sig != nil {
				return sig
			}
			return localCatOpen
		})
		catExpReader = ui.NewMemo(func() *ui.Signal[bool] { return catExpVersioned.Get().Value })
	} else if o.CategoriesExpanded != nil {
		catExpVersioned = mount.StaticOwner(o.CategoriesExpanded)
		catExpReader = ui.NewSignal(o.CategoriesExpanded)
	} else {
		catExpVersioned = mount.StaticOwner(localCatOpen)
		catExpReader = ui.NewSignal(localCatOpen)
	}

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	ambientPace := motion.PaceOf(motion.CadenceAmbient)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)
	if disOptDyn {
		root.AccessDisabled(readOwnDisabled)
	} else if staticDisabled {
		root.AccessDisabled(true)
	}

	probe := attachHostProbe(root, nil)
	tokens := probe.palette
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
	pausedMemo := readers.Pair[bool]{
		Read: func() bool {
			dis := effectiveDisabled.Get()
			wh := winHidden.Get()
			wa := winActive.Get()
			iv := inView.Get()
			return dis || wh || !wa || !iv
		},
		Sample: func() bool {
			return effectiveDisabled.Peek() || winHidden.Peek() || !winActive.Peek() || !inView.Peek()
		},
	}
	instantMemo := readers.Pair[bool]{
		Read: func() bool {
			red := reduced.Get()
			pau := pausedMemo.Get()
			return red || pau
		},
		Sample: func() bool { return reduced.Peek() || pausedMemo.Peek() },
	}

	openMemo := ui.NewMemo(func() bool {
		exp := expReader.Get()
		return exp == nil || exp.Get()
	})

	ic := newInspectionController()
	btnVisibleSig := ui.NewSignal(false).OwnedWrite()
	compCtrl := newCompactionController(c, readComp, instantMemo, btnVisibleSig)

	planMemo := ui.NewMemoFunc(func() contextUsagePlanResult {
		return computeContextUsagePlan(c, *tokens.Get(), readSnap(), readBuffer(), readReserveLabel(), "windowMismatch", "windowOver")
	}, nil)
	targetIdxMemo := ui.NewMemoFunc(func() compactionTargetIndex {
		return buildCompactionTargetIndex(planMemo.Get().plan.Items, readComp().Targets)
	}, nil)

	ui.WatchFunc(func() []metercore.TrackItem {
		return planMemo.Get().plan.Items
	}, func(items, _ []metercore.TrackItem) {
		if alive {
			ic.Reconcile(items)
		}
	}, nil)

	activeIdxMemo := ui.NewMemo(func() int {
		return ic.ActiveIndex(planMemo.Get().plan.Items, effectiveDisabled.Get())
	})
	activeKeyMemo := ui.NewMemo(func() struct {
		key metercore.ItemKey
		ok  bool
	} {
		idx := activeIdxMemo.Get()
		items := planMemo.Get().plan.Items
		if idx >= 0 && idx < len(items) {
			return struct {
				key metercore.ItemKey
				ok  bool
			}{key: items[idx].Key, ok: true}
		}
		return struct {
			key metercore.ItemKey
			ok  bool
		}{}
	})

	// Window cell/metrics transition state.
	tr := &contextWindowTransition{
		progressAnim: ui.NewAnimated(1, contextWindowSnapAnim),
	}
	winDisWatcher := newSyncDisableWatcher(probe, &alive, func() bool {
		if !ui.Untrack(tr.progressAnim.Settled) {
			return true
		}
		if compCtrl.hasActiveDoneTimer() {
			return true
		}
		return ui.Untrack(readComp).Phase == ContextCompactionRunning && btnVisibleSig.Peek() && !instantMemo.Peek()
	}, func() {
		paintutil.Snap(tr.progressAnim, 1)
		compCtrl.cancelDoneTimer()
	})
	ui.OnCleanup(tr.progressAnim.Stop)

	metricsRevSig := ui.NewSignal[uint64](0).OwnedWrite()

	// Start pre-paint disable watcher whenever the busy PixelButton or finite
	// Done receipt timer is actively running, and stop immediately once folded,
	// clipped, or paused.
	ui.Watch(func() [4]bool {
		return [4]bool{
			readComp().Phase == ContextCompactionRunning,
			btnVisibleSig.Get(),
			instantMemo.Get(),
			compCtrl.doneTimerSig.Get(),
		}
	}, func(in, _ [4]bool) {
		if !alive {
			return
		}
		running, btnVis, inst, doneActive := in[0], in[1], in[2], in[3]
		probe.SetNeedsReenableWake(running && btnVis)
		if ((running && btnVis && !inst) || doneActive) && !probe.SyncDisabled() {
			winDisWatcher.Start()
		} else if ui.Untrack(tr.progressAnim.Settled) {
			winDisWatcher.Stop()
		}
	})

	type snapTransIn struct {
		metrics metercore.WindowMetrics
		cells   [metercore.WindowCells]contextWindowCell
		instant bool
	}
	ui.WatchFunc(func() snapTransIn {
		snap := readSnap()
		res := planMemo.Get()
		tok := tokens.Get()
		var slots [metercore.WindowCells]metercore.WindowCellSlot
		cells := projectContextWindowCells(*tok, snap, res.plan.Items, res.itemCols, &slots)
		target := metercore.ExtractWindowMetrics(toCoreAmount(snap.Used), toCoreAmount(snap.Window), toCoreAmount(snap.Remaining), toCoreAmountPtr(readBuffer()))
		return snapTransIn{
			metrics: target,
			cells:   cells,
			instant: instantMemo.Get(),
		}
	}, func(in, _ snapTransIn) {
		if !alive {
			return
		}
		instant := in.instant || probe.SyncDisabled()
		if !tr.initialized {
			tr.initialized = true
			tr.from = in.metrics
			tr.target = in.metrics
			tr.cells = in.cells
			for i := range in.cells {
				tr.fromColors[i] = in.cells[i].color
			}
			paintutil.Snap(tr.progressAnim, 1)
			metricsRevSig.Set(metricsRevSig.Peek() + 1)
			return
		}
		if in.metrics != tr.target || in.cells != tr.cells {
			curP := tr.progressAnim.Peek()
			tr.receiptReveal = false
			tr.from = metercore.LerpWindowMetrics(tr.from, tr.target, curP)
			for i := range in.cells {
				tr.fromColors[i] = tr.fromColors[i].Mix(tr.cells[i].color, metercore.WindowCellProgress(i, curP))
			}
			tr.target = in.metrics
			tr.cells = in.cells
			if instant || !metercore.SameKnownMetrics(tr.from, in.metrics) {
				tr.from = in.metrics
				paintutil.Snap(tr.progressAnim, 1)
			} else {
				paintutil.Snap(tr.progressAnim, 0)
				tr.progressAnim.Animate(1, contextWindowSnapAnim)
				winDisWatcher.Start()
			}
			metricsRevSig.Set(metricsRevSig.Peek() + 1)
			return
		}
		if instant && (tr.progressAnim.Peek() != 1 || !ui.Untrack(tr.progressAnim.Settled)) {
			paintutil.Snap(tr.progressAnim, 1)
		}
	}, nil)

	// Mark receiptReveal when a compaction transitions into Done.
	ui.Watch(compCtrl.phaseChangeGen.Get, func(gen, prev uint64) {
		if alive && gen != prev && gen > 0 {
			tr.receiptReveal = ui.Untrack(readComp).Phase == ContextCompactionDone
		}
	})

	displayMetricsMemo := ui.NewMemo(func() struct {
		m metercore.WindowMetrics
		p float32
	} {
		_ = metricsRevSig.Get()
		p := tr.progressAnim.Get()
		return struct {
			m metercore.WindowMetrics
			p float32
		}{
			m: metercore.LerpWindowMetrics(tr.from, tr.target, p),
			p: p,
		}
	})

	// Escape clears pinned inspection first, bubbling to ExpandableCard when unpinned.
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

	var summarySlot func()
	if o.Model != "" || o.ModelFunc != nil {
		summarySlot = func() {
			hasModel := ui.NewMemo(func() bool { return readModel() != "" })
			ui.Show(hasModel.Get, func() {
				tipFn := func() string {
					lbl := readModel()
					if r := readReasoning(); r != "" {
						lbl += " · " + r
					}
					return lbl
				}
				tag.Tag(readModel, tag.Options{
					IconFunc:   readModelIcon,
					Borderless: true,
				}).Style(
					s.MinHeight(20),
					s.Background(func() s.Color { return tokens.Get().Surface.Subtle }),
				).Tooltip(tipFn).Children(func() {
					ui.Text(func() string {
						if r := readReasoning(); r != "" {
							return "· " + r
						}
						return ""
					}).Style(
						s.SingleLine(true),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
						}),
					).Hidden(func() bool { return readReasoning() == "" })
				})
			})
		}
	}

	foldedTrackDataMemo := ui.NewMemoFunc(func() usageTrackData {
		res := planMemo.Get()
		return usageTrackData{
			items:       res.plan.Items,
			colors:      res.itemCols,
			denominator: res.plan.Limit,
			used:        res.plan.Used,
			limit:       readSnap().Window.Amount,
			keyboard:    false,
			saturate:    false,
		}
	}, nil)

	cardOpts := card.ExpandableCardOptions{
		TitleFunc:        func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageContext", nil) },
		Icon:             icons.CircleDot(),
		Summary:          summarySlot,
		ReduceMotionFunc: instantMemo.Get,
		Overview: func() {
			mountContextWindowSummary(c, readSnap, displayMetricsMemo, openMemo, tokens)
			estMemo := ui.NewMemo(func() bool { return readSnap().CategoriesEstimated })
			ui.Show(estMemo.Get, func() {
				mountContextUsageEstimateCaption(c, tokens)
			})

			showFoldedTrack := ui.NewMemo(func() bool {
				return !openMemo.Get() && planMemo.Get().plan.Known
			})
			ui.Show(showFoldedTrack.Get, func() {
				runningMemo := ui.NewMemo(func() bool {
					comp := readComp()
					win := toCoreAmount(readSnap().Window)
					return comp.Phase == ContextCompactionRunning && metercore.AmountValid(win) && win.Amount > 0
				})
				track := mountUsageTrack(c, &alive, foldedTrackDataMemo, ic, activeIdxMemo, tokens, effectiveDisabled, syncUnavailable, instantMemo, usageTrackConfig{
					height:         4,
					gap:            1,
					dimFade:        .72,
					probe:          probe,
					decorateActive: runningMemo,
					decorateEpoch:  compCtrl.phaseAtSig,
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
						paintCompactionStrip(p, fp, ambientPace.Peek(), box, color, surf, outline, compCtrl.phaseAtSig.Peek(), still)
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

			ui.Show(estMemo.Get, func() {
				mountContextUsageNotices(func() contextUsageNotices { return planMemo.Get().notices }, tokens)
			})
		},
	}
	if o.Usage.ExpandedFunc != nil {
		cardOpts.ExpandedFunc = o.Usage.ExpandedFunc
	}

	root.Children(func() {
		inner := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceInline),
		)
		if disOptDyn {
			inner.Disabled(readOwnDisabled)
		} else if staticDisabled {
			inner.Disabled(true)
		}

		inner.Children(func() {
			card.ExpandableCard(o.Usage.Expanded, cardOpts, func() {
				mountContextWindowGrid(
					c, &alive, probe, readSnap, readComp, readThreshold,
					planMemo, targetIdxMemo, tr, ic, activeKeyMemo, compCtrl,
					tokens, effectiveDisabled, syncUnavailable, instantMemo,
					metricsRevSig, ambientPace,
				)
				mountContextWindowCategories(
					c, &alive, probe, readSnap, readThreshold,
					planMemo, catExpReader, catExpVersioned, openMemo,
					ic, activeIdxMemo, activeKeyMemo,
					tokens, syncUnavailable, instantMemo,
				)

				notEstMemo := ui.NewMemo(func() bool { return !readSnap().CategoriesEstimated })
				ui.Show(notEstMemo.Get, func() {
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
						avail := ui.Text(func() string {
							dm := displayMetricsMemo.Get()
							amt := metercore.DisplayedWindowAmount(toCoreAmount(readSnap().Remaining), dm.m[2], dm.p)
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowAvailable", map[string]any{"amount": amt})
						}).Style(
							s.FontFeatures("tnum"),
							s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
						)
						compCtrl.attachReceiptSemantics(c, avail)

						ui.Text(func() string {
							buf := readBuffer()
							if buf == nil {
								return ""
							}
							lbl := readReserveLabel()
							if lbl == "" {
								lbl = i18n.TextFor(i18n.ResolveLocaleIn(c), "usageBuffer", nil)
							}
							dm := displayMetricsMemo.Get()
							return lbl + " · " + metercore.DisplayedWindowAmount(toCoreAmount(*buf), dm.m[3], dm.p)
						}).Style(
							s.FontFeatures("tnum"),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
							}),
						).Hidden(func() bool { return readBuffer() == nil })
					})

					type windowCompactKey struct {
						ref    ContextRef
						expSig *ui.Signal[bool]
						compID string
					}
					compactOwnerVer := mount.TrackOwner(func() windowCompactKey {
						snap := readSnap()
						exp := expVersioned.Get().Value
						comp := readComp()
						return windowCompactKey{
							ref:    snap.Ref,
							expSig: exp,
							compID: comp.ID,
						}
					})
					hasCompact := ui.NewMemo(func() bool { return readOnCompact() != nil })
					ui.Show(hasCompact.Get, func() {
						btnPaused := func() bool {
							pau := pausedMemo.Get()
							op := openMemo.Get()
							return pau || !op
						}
						cb := compCtrl.mountButton(c, readCompactDisabled, instantMemo.Get, btnPaused).Style(s.MinWidth(148))
						cbInView := cb.InView(ui.InViewOptions{})
						ui.OnCleanup(func() {
							if btnVisibleSig.Peek() {
								btnVisibleSig.Set(false)
							}
						})
						ui.Watch(func() bool {
							iv := cbInView.Get()
							op := openMemo.Get()
							pau := pausedMemo.Get()
							return iv && op && !pau
						}, func(vis, _ bool) {
							if alive && btnVisibleSig.Peek() != vis {
								btnVisibleSig.Set(vis)
							}
						})
						mount.BindOwnerClick(cb, &alive, compactOwnerVer,
							func(windowCompactKey) bool {
								return ui.Untrack(readComp).Phase != ContextCompactionRunning &&
									!ui.Untrack(readCompactDisabled) &&
									ui.Untrack(readOnCompact) != nil
							},
							func(windowCompactKey) {
								if ui.Untrack(readComp).Phase == ContextCompactionRunning || ui.Untrack(readCompactDisabled) {
									return
								}
								if fn := ui.Untrack(readOnCompact); fn != nil {
									fn()
								}
							},
							mount.ClickOptions{Unavailable: syncUnavailable},
						)
					})
				})
			})

			showStatus := ui.NewMemo(func() bool {
				comp := readComp()
				return comp.Phase != ContextCompactionIdle || comp.Detail != ""
			})
			ui.Show(showStatus.Get, func() {
				mountContextWindowStatus(c, readComp)
			})

			metaMemo := ui.NewMemo(func() string {
				snap := readSnap()
				return metercore.JoinNonEmpty(" · ", snap.Scope, snap.Basis, snap.At, snap.SourceLabel, snap.Detail)
			})
			ui.Text(metaMemo.Get).Style(
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
				}),
			).Selectable().Hidden(func() bool { return metaMemo.Get() == "" })
		})
	})

	return root
}

func mountContextWindowSummary(
	c *ui.Context,
	readSnap func() ContextSnapshot,
	displayMetrics ui.Reader[struct {
		m metercore.WindowMetrics
		p float32
	}],
	openMemo ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
) {
	interpMemo := ui.NewMemoFunc(func() struct {
		usedCore metercore.Amount
		winCore  metercore.Amount
		reading  ContextSnapshot
	} {
		snap := readSnap()
		dm := displayMetrics.Get()
		usedCore, winCore, clearPct := metercore.InterpolatedSnapshotReading(toCoreAmount(snap.Used), toCoreAmount(snap.Window), dm.m)
		reading := snap
		reading.Used, reading.Window = fromCoreAmount(usedCore), fromCoreAmount(winCore)
		if clearPct {
			reading.Percent = ""
		}
		return struct {
			usedCore metercore.Amount
			winCore  metercore.Amount
			reading  ContextSnapshot
		}{usedCore: usedCore, winCore: winCore, reading: reading}
	}, nil)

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
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
				}),
			)
			mountContextWindowPercent(c, func() ContextSnapshot { return interpMemo.Get().reading }, tokens, false)
		}, func() {
			mountContextWindowPercent(c, func() ContextSnapshot { return interpMemo.Get().reading }, tokens, true)
			ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageUsed", nil) }).Style(
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
				}),
			)
			ui.Text(func() string {
				im := interpMemo.Get()
				return metercore.FormatContextUsageAmount(im.usedCore) + " / " + metercore.FormatContextUsageAmount(im.winCore)
			}).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.TextAlign(s.End),
				s.FontFeatures("tnum"),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
				}),
			)
		})
	})
}

func mountContextWindowPercent(c *ui.Context, readReading func() ContextSnapshot, tokens ui.Reader[*theme.Tokens], large bool) {
	ratioMemo := ui.NewMemo(func() struct {
		ratio float64
		known bool
	} {
		r, k := contextPercentRatio(readReading())
		return struct {
			ratio float64
			known bool
		}{r, k}
	})
	textFn := func() string {
		rk := ratioMemo.Get()
		return contextPercentText(c, readReading(), rk.ratio, rk.known)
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
	phaseAtSig     *ui.Signal[time.Time]
	lastReceiptSig *ui.Signal[compactionReceiptSnap]
	doneGlyphSig   *ui.Signal[bool]
	doneTimerSig   *ui.Signal[bool]
	phaseChangeGen *ui.Signal[uint64]
	hostGenSig     *ui.Signal[uint64]
	cancelDone     func()
}

func newCompactionController(
	c *ui.Context,
	readComp func() ContextCompaction,
	instant ui.Reader[bool],
	btnVisible ui.Reader[bool],
) *compactionController {
	cc := &compactionController{
		c:              c,
		alive:          true,
		phaseSig:       ui.NewSignal(metercore.CompactionIdle).OwnedWrite(),
		phaseAtSig:     ui.NewSignal(time.Time{}).OwnedWrite(),
		lastReceiptSig: ui.NewSignal(compactionReceiptSnap{}).OwnedWrite(),
		doneGlyphSig:   ui.NewSignal(false).OwnedWrite(),
		doneTimerSig:   ui.NewSignal(false).OwnedWrite(),
		phaseChangeGen: ui.NewSignal[uint64](0).OwnedWrite(),
		hostGenSig:     ui.NewSignal[uint64](0).OwnedWrite(),
	}
	ui.OnCleanup(func() {
		cc.alive = false
		cc.cancelDoneTimer()
	})

	type obsIn struct {
		hostGen    uint64
		comp       ContextCompaction
		instant    bool
		btnVisible bool
	}
	ui.WatchFunc(func() obsIn {
		return obsIn{
			hostGen:    cc.hostGenSig.Get(),
			comp:       readComp(),
			instant:    instant.Get(),
			btnVisible: btnVisible.Get(),
		}
	}, func(in, prev obsIn) {
		if !cc.alive {
			return
		}
		if in.hostGen != prev.hostGen {
			cc.cancelDoneTimer()
			cc.core = metercore.CompactionStatus{}
			// Do not copy a previous host's terminal receipt onto the new host
			// when StateFunc and CompactionFunc update in separate writes; do
			// re-observe an active Running compaction immediately so a static
			// Running option never displays as idle after host swap.
			if in.comp.Phase != ContextCompactionRunning {
				if cc.phaseSig.Peek() != metercore.CompactionIdle {
					cc.phaseSig.Set(metercore.CompactionIdle)
				}
				if !cc.phaseAtSig.Peek().IsZero() {
					cc.phaseAtSig.Set(time.Time{})
				}
				if cc.lastReceiptSig.Peek() != (compactionReceiptSnap{}) {
					cc.lastReceiptSig.Set(compactionReceiptSnap{})
				}
				if cc.doneGlyphSig.Peek() {
					cc.doneGlyphSig.Set(false)
				}
				return
			}
		}
		now := c.Now()
		changed := cc.core.Observe(now, metercore.CompactionFact{
			ID:                in.comp.ID,
			Phase:             metercore.CompactionPhase(in.comp.Phase),
			SummaryCategoryID: in.comp.SummaryCategoryID,
			Released:          toCoreAmount(in.comp.Released),
			Detail:            in.comp.Detail,
		})
		if cc.phaseSig.Peek() != cc.core.Phase {
			cc.phaseSig.Set(cc.core.Phase)
		}
		if cc.phaseAtSig.Peek() != cc.core.PhaseAt {
			cc.phaseAtSig.Set(cc.core.PhaseAt)
		}
		if rec := receiptSnapOf(cc.core.LastReceipt); cc.lastReceiptSig.Peek() != rec {
			cc.lastReceiptSig.Set(rec)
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
				if in.instant {
					if cc.doneGlyphSig.Peek() {
						cc.doneGlyphSig.Set(false)
					}
					return
				}
				if !cc.doneGlyphSig.Peek() {
					cc.doneGlyphSig.Set(true)
				}
				if in.btnVisible {
					cc.cancelDone = c.After(rem, func() {
						cc.cancelDone = nil
						if cc.alive {
							if cc.doneTimerSig.Peek() {
								cc.doneTimerSig.Set(false)
							}
							if cc.doneGlyphSig.Peek() {
								cc.doneGlyphSig.Set(false)
							}
						}
					})
					if !cc.doneTimerSig.Peek() {
						cc.doneTimerSig.Set(true)
					}
				}
				return
			}
		}
		if cc.doneGlyphSig.Peek() {
			cc.doneGlyphSig.Set(false)
		}
	}, nil)

	return cc
}

func (cc *compactionController) hasActiveDoneTimer() bool {
	return cc != nil && cc.cancelDone != nil
}

func (cc *compactionController) cancelDoneTimer() {
	if cc.cancelDone != nil {
		cc.cancelDone()
		cc.cancelDone = nil
	}
	if cc.doneTimerSig != nil && cc.doneTimerSig.Peek() {
		cc.doneTimerSig.Set(false)
	}
}

func (cc *compactionController) resetForNewHost() {
	cc.cancelDoneTimer()
	cc.hostGenSig.Set(cc.hostGenSig.Peek() + 1)
}

func (cc *compactionController) attachReceiptSemantics(c *ui.Context, el ui.Element) {
	receiptFn := func() string {
		rec := cc.lastReceiptSig.Get()
		if rec.phase == metercore.CompactionIdle {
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
		return cc.lastReceiptSig.Get().phase != metercore.CompactionIdle
	}, func(hasReceipt, prev bool) {
		if hasReceipt {
			el.TabStop(true)
		} else if prev {
			el.TabStop(false)
		}
	})
}

func (cc *compactionController) mountButton(c *ui.Context, disabledFn, reducedFn, pausedFn func() bool) ui.Element {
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
	action := button.PixelButton(labelFn, button.PixelButtonOptions{
		SummaryGlyph: true,
		IconFunc:     iconFn,
		Style: button.Style{
			Variant:          button.Neutral,
			Size:             button.Small,
			BusyFunc:         func() bool { return cc.phaseSig.Get() == metercore.CompactionRunning },
			DisabledFunc:     disabledFn,
			ReduceMotionFunc: func() bool { return reducedFn() || pausedFn() },
		},
	})
	return action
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
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Width(0),
		s.Height(0),
	).Role(ui.RoleStatus).Label(func() string {
		return contextWindowReceiptText(c, readComp())
	})
}
