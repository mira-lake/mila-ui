package meter

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	contextCapacityPopoverWidth float32 = 296
	contextCapacityTrackHeight  float32 = 7
)

// ContextCapacityOptions configures ContextCapacityWith. Compact renders a
// 28-DIP ring-only icon trigger with an automatic occupancy tooltip.
// Compaction, OnCompact, CompactDisabled, ReserveLabel and ReduceMotion share
// ContextWindowOptions's host-owned compaction contract; Compacting remains a
// shorthand for ContextCompactionRunning when Compaction.Phase is Idle.
// Activating the PixelButton quick-compact action closes the popover and
// invokes OnCompact; reopening the popover while running displays the active
// compacting state and target pulse. Buffer optionally shows reserved capacity
// in the track and expanded budget rows without adding it to observed Used.
// Placement is passed to surface.PopoverWith. The popover inherits the current
// appearance scope. Reactive *Func overrides take precedence over their static
// counterparts and never fall back to static values when returning nil.
type ContextCapacityOptions struct {
	// StateFunc optionally supplies the active *ContextCapacityState reactively
	// when non-nil, overriding the state argument passed to ContextCapacityWith.
	// Returning nil hides the control without falling back to state.
	StateFunc           func() *ContextCapacityState
	Read                func(ContextRead)
	ReadFunc            func() func(ContextRead)
	Compaction          ContextCompaction
	CompactionFunc      func() ContextCompaction
	OnCompact           func()
	OnCompactFunc       func() func()
	CompactDisabled     bool
	CompactDisabledFunc func() bool
	Compacting          bool
	CompactingFunc      func() bool
	Buffer              *ContextAmount
	BufferFunc          func() *ContextAmount
	ReserveLabel        string
	ReserveLabelFunc    func() string
	Compact             bool
	CompactFunc         func() bool
	Disabled            bool
	DisabledFunc        func() bool
	ReduceMotion        bool
	ReduceMotionFunc    func() bool
	Placement           surface.Placement
	PlacementFunc       func() surface.Placement
}

func normalizeCapacityCompaction(comp ContextCompaction, compacting bool) ContextCompaction {
	comp.Phase = ContextCompactionPhase(metercore.NormalizeCompactionPhase(metercore.CompactionPhase(comp.Phase), compacting))
	return comp
}

// ContextCapacity builds a native focusable capacity button and anchored short
// summary. Read runs only on activation with the exact displayed ref. A nil
// callback disables reading independently of statistics and disclosure. Passing
// a nil state returns an empty element.
func ContextCapacity(state *ContextCapacityState, read func(ContextRead)) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	return ContextCapacityWith(state, ContextCapacityOptions{Read: read})
}

// ContextCapacityWith builds a native focusable capacity trigger and anchored
// summary configured by o. Read runs only on activation with the exact
// displayed ref; a nil callback disables reading independently of statistics
// and disclosure. Passing a nil state without StateFunc returns an empty element.
func ContextCapacityWith(state *ContextCapacityState, o ContextCapacityOptions) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		stateVersioned ui.Reader[mount.Owner[*ContextCapacityState]]
		stateReader    ui.Reader[*ContextCapacityState]
	)
	if o.StateFunc != nil {
		stateVersioned = mount.TrackOwner(o.StateFunc)
		stateReader = ui.NewMemo(func() *ContextCapacityState { return stateVersioned.Get().Value })
	} else {
		stateVersioned = mount.StaticOwner(state)
		stateReader = ui.NewSignal(state)
	}

	readCb, _ := readers.Replace(o.Read, o.ReadFunc)
	readCompRaw, _ := optCompaction(o.Compaction, o.CompactionFunc)
	readCompacting, _ := readers.Option(o.Compacting, o.CompactingFunc)
	readOnCompact, _ := readers.Replace(o.OnCompact, o.OnCompactFunc)
	readCompactDisabled, _ := readers.Option(o.CompactDisabled, o.CompactDisabledFunc)
	readBuffer, _ := readers.Pointer(o.Buffer, o.BufferFunc)
	readReserveLabel, _ := readers.Option(o.ReserveLabel, o.ReserveLabelFunc)
	readCompact, _ := readers.Option(o.Compact, o.CompactFunc)
	readOwnDisabled, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readPlacement, _ := readers.Option(o.Placement, o.PlacementFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	compaction := ui.NewMemoFunc(func() *ContextCompaction {
		v := normalizeCapacityCompaction(readCompRaw(), readCompacting())
		return &v
	}, nil)
	readComp := func() ContextCompaction { return compaction.Get().orZero() }

	ambientPace := motion.PaceOf(motion.CadenceAmbient)

	root := ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
	)
	if o.StateFunc != nil {
		root.Hidden(func() bool { return stateReader.Get() == nil })
	}
	bindAccess(root, readOwnDisabled, disOptDyn, o.Disabled)

	probe := observeMotion(root)
	tokens := probe.Tokens()
	availability := probe.availability(root, readOwnDisabled, reduced)

	snapshot := ui.NewMemoFunc(func() *ContextSnapshot {
		var v ContextSnapshot
		if st := stateReader.Get(); st != nil {
			v = st.Snapshot()
		}
		return &v
	}, nil)
	readSnapshot := func() ContextSnapshot { return snapshot.Get().orZero() }

	ratioMemo := readers.Memo(func() struct {
		ratio float64
		known bool
	} {
		r, k := contextPercentRatio(readSnapshot())
		return struct {
			ratio float64
			known bool
		}{r, k}
	})

	labelMemo := ui.NewMemo(func() string {
		rk := ratioMemo.Get()
		pct := contextPercentText(c, readSnapshot(), rk.ratio, rk.known)
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityTrigger", map[string]any{"percent": pct})
	})

	ic := newInspectionController()
	capBtnVisibleSig := ui.NewSignal(false).OwnedWrite()
	compCtrl := newCompactionController(c, readComp, availability.instant, capBtnVisibleSig)

	capDisWatcher := newSyncDisableWatcher(probe, &alive, func() bool {
		if compCtrl.hasActiveDoneTimer() {
			return true
		}
		v := compaction.Peek()
		return v != nil && v.Phase == ContextCompactionRunning && !availability.instant.Peek()
	}, func() {
		compCtrl.cancelDoneTimer()
	})
	readers.WatchSnapshot(func() [3]bool {
		return [3]bool{
			compaction.Get().Phase == ContextCompactionRunning,
			availability.instant.Get(),
			compCtrl.doneTimerSig.Get(),
		}
	}, func(in, _ [3]bool) {
		if !alive {
			return
		}
		running, inst, doneActive := in[0], in[1], in[2]
		probe.resume = running
		if ((running && !inst) || doneActive) && !probe.IsDisabledSync() {
			capDisWatcher.Start()
		} else {
			capDisWatcher.Stop()
		}
	})

	// Local popover open signal synchronized bidirectionally with the active state owner.
	initOpen := false
	if initSt := stateReader.Peek(); initSt != nil {
		initOpen = initSt.ensureOpenSig().Peek()
	}
	popoverOpenSig := ui.NewSignal(initOpen).OwnedWrite()
	popoverMountedSig := ui.NewSignal(initOpen).OwnedWrite()
	var (
		openOwner           = stateReader.Peek()
		popoverInputBlocked bool
		readBtnFocused      bool
		triggerBtn          ui.Element
		focusedOwner        *ContextCapacityState
	)

	ui.OnCleanup(func() {
		if focusedOwner != nil {
			focusedOwner.setAnchorFocused(false)
			focusedOwner = nil
		}
	})

	// Reconcile state -> popoverOpenSig on state swap, programmatic Open/Close, or disable.
	type openSyncIn struct {
		st       *ContextCapacityState
		open     bool
		disabled bool
	}
	readers.WatchSnapshot(func() openSyncIn {
		st := stateReader.Get()
		var op bool
		if st != nil {
			op = st.Open()
		}
		return openSyncIn{
			st:       st,
			open:     op,
			disabled: availability.disabled.Get(),
		}
	}, func(in, prev openSyncIn) {
		if !alive {
			return
		}
		if prev.st != nil && prev.st != in.st {
			if focusedOwner == prev.st {
				prev.st.setAnchorFocused(false)
				focusedOwner = nil
			}
			if in.st != nil && triggerBtn.Valid() && triggerBtn.Focused() {
				focusedOwner = in.st
				in.st.setAnchorFocused(true)
			}
			ic.Reset()
			compCtrl.resetForNewHost()
		}
		openOwner = in.st
		wantOpen := in.st != nil && in.open && !in.disabled
		if wantOpen {
			popoverInputBlocked = false
		} else {
			ic.Reset()
		}
		if popoverOpenSig.Peek() != wantOpen {
			if wantOpen && !popoverMountedSig.Peek() {
				popoverMountedSig.Set(true)
			}
			popoverOpenSig.Set(wantOpen)
		}
	})

	// Propagate popover dismissal (Escape, outside press) back to the owning state.
	ui.Watch(popoverOpenSig.Get, func(open, prev bool) {
		if !alive {
			return
		}
		if !open {
			ic.Reset()
			if prev && openOwner != nil && openOwner == stateReader.Peek() {
				openOwner.SetOpen(false)
			}
		}
	})

	// Track refGen on the active owner: if Update advances refGen while a read button
	// holds focus inside the open popover, restore focus cleanly to the trigger.
	type refVersion struct {
		st  *ContextCapacityState
		gen uint64
	}
	refWatchInit := false
	readers.WatchSnapshot(func() refVersion {
		st := stateReader.Get()
		if st == nil {
			return refVersion{}
		}
		return refVersion{st, st.refGen()}
	}, func(cur, prev refVersion) {
		if !alive {
			return
		}
		if refWatchInit && cur.st != nil && cur.st == prev.st && cur.gen != prev.gen && readBtnFocused && popoverOpenSig.Peek() {
			readBtnFocused = false
			if triggerBtn.Valid() && !availability.unavailable() {
				triggerBtn.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		refWatchInit = true
	})

	popoverUnavailable := func() bool {
		if availability.unavailable() || popoverInputBlocked {
			return true
		}
		cur := stateReader.Peek()
		return cur == nil || cur != openOwner
	}

	var localReduced ui.Reader[bool]
	if o.ReduceMotion || o.ReduceMotionFunc != nil {
		localReduced = reduced
	}

	root.Children(func() {
		inner := ui.Row().Style(s.NoShrink(true), s.Align(s.Center))
		bindDisabled(inner, readOwnDisabled, disOptDyn, o.Disabled)

		inner.Children(func() {
			btnStyle := button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}
			triggerBtn = button.Button(labelMemo.Get, button.Options{
				Style: btnStyle,
				Content: func() {
					buildContextRing(
						readSnapshot,
						func() bool { return compaction.Get().Phase == ContextCompactionRunning },
						reduced,
						availability.disabled,
					)
					percent := func() { buildContextPercent(c, readSnapshot, tokens, localReduced) }
					if o.CompactFunc != nil {
						ui.Show(func() bool { return !readCompact() }, percent)
					} else if !o.Compact {
						percent()
					}
				},
			}).Disabled(availability.disabled.Get).HasPopup(ui.PopupDialog).Expanded(popoverOpenSig.Get).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				var attrs []s.Attr
				if readCompact() {
					attrs = append(attrs, s.Width(button.Small.Height()), s.Padding(0))
					if availability.disabled.Get() {
						attrs = append(attrs, s.TextColor(tok.Disabled.Icon))
					}
				}
				if popoverOpenSig.Get() && !availability.disabled.Get() {
					attrs = append(attrs, s.Background(tok.Surface.Pressed))
				}
				return s.Of(attrs...)
			})).Tooltip(func() string {
				if !readCompact() || popoverOpenSig.Get() {
					return ""
				}
				if compaction.Get().Phase == ContextCompactionRunning {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityCompactingTooltip", nil)
				}
				tip := labelMemo.Get()
				v := readSnapshot()
				if ratioMemo.Get().known && v.Used.Text != "" && v.Window.Text != "" {
					tip += " · " + v.Used.Text + " / " + v.Window.Text
				}
				return tip
			})

			triggerBtn.OnFocus(func(in bool) {
				if !alive {
					return
				}
				cur := stateReader.Peek()
				if in {
					if focusedOwner != nil && focusedOwner != cur {
						focusedOwner.setAnchorFocused(false)
					}
					focusedOwner = cur
					if cur != nil {
						cur.setAnchorFocused(true)
					}
				} else if focusedOwner != nil {
					focusedOwner.setAnchorFocused(false)
					focusedOwner = nil
				}
			})

			mount.BindOwnerClick(triggerBtn, &alive, stateVersioned,
				func(cur *ContextCapacityState) bool { return cur != nil },
				func(cur *ContextCapacityState) {
					cur.SetOpen(!cur.ensureOpenSig().Peek())
				},
				mount.ClickOptions{Unavailable: availability.unavailable},
			)

			// Hidden live-region compaction receipt status.
			ui.Show(func() bool {
				comp := readComp()
				return comp.Phase != ContextCompactionIdle || comp.Detail != ""
			}, func() {
				mountContextWindowStatus(c, readComp)
			})

			ui.Show(popoverMountedSig, func() {
				paintutil.InertOwner().Disabled(availability.disabled.Get).Children(func() {
					ui.DynamicOn(readPlacement, func(pl surface.Placement) {
						surface.PopoverWith(triggerBtn, popoverOpenSig, surface.PopoverOptions{
							Placement: pl,
							Width:     contextCapacityPopoverWidth,
							Padding:   14,
							Gap:       10,
							Configure: func(panel ui.Element) {
								// Capture-phase cross-tree verification: reject floating popover input
								// synchronously if the anchor/host became disabled or swapped owners
								// with zero intermediate frames.
								panel.ObserveInput(func(ev ui.InputEvent) {
									if !alive {
										return
									}
									switch ev.Kind {
									case ui.InputPointerDown, ui.InputPointerUp, ui.InputKeyDown:
										cur := stateReader.Peek()
										if availability.unavailable() || cur == nil || cur != openOwner {
											popoverInputBlocked = true
											if popoverOpenSig.Peek() {
												popoverOpenSig.Set(false)
											}
											if openOwner != nil {
												openOwner.SetOpen(false)
											}
										}
									}
								})
							},
						}, func() {
							ui.DynamicOn(stateReader.Get, func(owner *ContextCapacityState) {
								if owner == nil {
									return
								}
								mountContextCapacityPopover(
									c, &alive, probe, stateVersioned, stateReader, owner,
									readSnapshot, ratioMemo,
									readCb, readComp, readOnCompact, readCompactDisabled,
									readBuffer, readReserveLabel,
									ic, compCtrl, tokens,
									availability.disabled, availability.paused, availability.instant, localReduced,
									popoverUnavailable, ambientPace,
									func(in bool) {
										if stateReader.Peek() == owner {
											readBtnFocused = in
										}
									},
									func() {
										if alive && stateReader.Peek() == owner && triggerBtn.Valid() && !availability.unavailable() {
											triggerBtn.Focus(ui.FocusOptions{PreventScroll: true})
										}
									},
									popoverOpenSig,
									capBtnVisibleSig,
								)
							})
						})
					})
				})
			})
		})
	})

	return root
}

func mountContextCapacityPopover(
	c *ui.Context,
	alive *bool,
	probe *motionHost,
	stateVersioned ui.Reader[mount.Owner[*ContextCapacityState]],
	stateReader ui.Reader[*ContextCapacityState],
	owner *ContextCapacityState,
	readSnap func() ContextSnapshot,
	ratioMemo ui.Reader[struct {
		ratio float64
		known bool
	}],
	readCb func() func(ContextRead),
	readComp func() ContextCompaction,
	readOnCompact func() func(),
	readCompactDisabled func() bool,
	readBuffer func() *ContextAmount,
	readReserveLabel func() string,
	ic *inspectionController,
	compCtrl *compactionController,
	tokens ui.Reader[*theme.Tokens],
	effectiveDisabled ui.Reader[bool],
	pausedMemo ui.Reader[bool],
	instantMemo ui.Reader[bool],
	localReduced ui.Reader[bool],
	popoverUnavailable func() bool,
	ambientPace ui.Reader[motion.FramePace],
	onReadFocus func(bool),
	restoreTriggerFocus func(),
	popoverOpenSig *ui.Signal[bool],
	capBtnVisibleSig *ui.Signal[bool],
) {
	popAlive := true
	ui.OnCleanup(func() {
		popAlive = false
		if onReadFocus != nil {
			onReadFocus(false)
		}
	})

	type capPlanSnap struct {
		snap      metercore.ContextSnapshotInput
		plan      metercore.CapacityPlan
		colors    []s.Color
		ratioText string
	}
	planMemo := ui.NewMemoFunc(func() *capPlanSnap {
		tok := tokens.Get()
		loc := i18n.ResolveLocaleIn(c)
		v := readSnap()
		rk := ratioMemo.Get()
		coreSnap, _ := toCoreSnapshot(v, nil)
		resLabel := readReserveLabel()
		if resLabel == "" {
			resLabel = i18n.TextFor(loc, "usageBuffer", nil)
		}
		var scratch metercore.CapacityScratch
		plan := metercore.PlanContextCapacity(&scratch, coreSnap, toCoreAmountPtr(readBuffer()), rk.ratio, rk.known, metercore.CapacityLabels{
			Used:      i18n.TextFor(loc, "capacityUsed", nil),
			Available: i18n.TextFor(loc, "capacityAvailable", nil),
			Reserve:   resLabel,
		})
		tone := contextPercentTone(*tok, rk.ratio, rk.known).Mark
		cols := resolveContextItemColors(nil, *tok, v.Categories, plan.Items, tone, true)
		ratioText := metercore.FormatContextCapacityAmount(coreSnap.Used) + " / " + metercore.FormatContextCapacityAmount(coreSnap.Window)
		return &capPlanSnap{
			snap:      coreSnap,
			plan:      plan,
			colors:    cols,
			ratioText: ratioText,
		}
	}, nil)

	activeIdxMemo := ic.follow(&popAlive, func() []metercore.TrackItem { return planMemo.Get().plan.Items }, effectiveDisabled)

	// Hero header row with inline inspection readout when categories are folded.
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(8),
	).Children(func() {
		buildContextPercent(c, readSnap, tokens, localReduced).Style(
			s.FontWeight(s.Semibold),
			s.NoShrink(true),
			s.SingleLine(true),
			s.FontSize(func() float32 { return tokens.Get().Typography.Heading }),
		)

		ui.DynamicOn(func() uint8 {
			if readComp().Phase == ContextCompactionRunning {
				return 1
			}
			rk := ratioMemo.Get()
			if rk.known && rk.ratio > 1 {
				return 2
			}
			return 0
		}, func(mode uint8) {
			switch mode {
			case 1:
				tag.Tag(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowCompacting", nil) }, tag.Options{
					Size:       tag.TagMicro,
					Tone:       func() tag.Tone { return tag.TagProcessing },
					Pill:       true,
					Borderless: true,
				})
			case 2:
				tag.Tag(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityOverBadge", nil) }, tag.Options{
					Size:       tag.TagMicro,
					Tone:       func() tag.Tone { return tag.TagDanger },
					Pill:       true,
					Borderless: true,
				})
			}
		})

		// Inline inspection chip shown while details are folded and a track segment is hovered/pinned.
		inspSlot := ui.Row().Style(
			s.Width(0),
			s.Grow(1),
			s.MinWidth(0),
			s.Height(16),
			s.Align(s.Center),
			s.Gap(4),
			s.Overflow(s.Clip),
		).IgnoreInput(true)

		type heroInsp struct {
			show      bool
			isReserve bool
			color     s.Color
			caption   string
		}
		heroInspMemo := readers.Memo(func() heroInsp {
			if owner.Expanded() {
				return heroInsp{}
			}
			ps := planMemo.Get()
			act := activeIdxMemo.Get()
			if act < 0 || act >= len(ps.plan.Items) {
				return heroInsp{}
			}
			item := ps.plan.Items[act]
			col := ps.colors[act]
			caption := item.Label + " · " + item.AmountLabel
			reading := metercore.Amount{Known: true, Amount: item.Value}
			if item.Key.Kind == metercore.ItemUsed {
				reading = ps.snap.Used
			}
			if share := metercore.FormatContextPercent(reading, ps.snap.Window); share != "—" {
				caption += " · " + share
			}
			return heroInsp{
				show:      true,
				isReserve: item.Key.Kind == metercore.ItemReserve,
				color:     col,
				caption:   caption,
			}
		})
		inspSlot.Children(func() {
			dot := ui.Box().Style(
				s.Width(6),
				s.Height(6),
				s.NoShrink(true),
				paintutil.MicroRadius(tokens),
				s.Background(func() s.Color {
					hi := heroInspMemo.Get()
					if !hi.show || hi.isReserve {
						return s.Transparent
					}
					return hi.color
				}),
			).AccessHidden(true).Hidden(func() bool { return !heroInspMemo.Get().show })
			dot.Draw(func(p *ui.Painter, r ui.Rect) {
				if hi := heroInspMemo.Peek(); !hi.show || !hi.isReserve {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				usageReservePaint(p, r, paintutil.PainterColor(p, tok, tok.Text.Tertiary), paintutil.PainterColor(p, tok, tok.Surface.Subtle), 2)
			})
			readers.WatchSnapshot(func() [2]any { return [2]any{heroInspMemo.Get(), tokens.Get()} }, func(_, _ [2]any) {
				if popAlive && *alive && dot.Valid() {
					dot.Repaint()
				}
			})

			ui.Text(func() string { return heroInspMemo.Get().caption }).Style(
				s.MinWidth(0),
				s.SingleLine(true),
				s.FontFeatures("tnum"),
				paintutil.MicroCaption(tokens),
			).Hidden(func() bool { return !heroInspMemo.Get().show })
		})

		ui.Text(func() string { return planMemo.Get().ratioText }).Style(
			s.MinWidth(0),
			s.FontFeatures("tnum"),
			s.TextAlign(s.End),
			s.SingleLine(true),
			paintutil.Caption(tokens),
		).Tooltip(func() string { return planMemo.Get().ratioText }).Selectable()
	})

	// Track wrap.
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
		type trackModeKey struct {
			mode uint8 // 0=unknown, 1=empty-known, 2=items
			hi   float64
		}
		readMode := func() trackModeKey {
			if !ratioMemo.Get().known {
				return trackModeKey{mode: 0}
			}
			ps := planMemo.Get()
			if len(ps.plan.Items) == 0 {
				return trackModeKey{mode: 1, hi: ps.plan.Denominator}
			}
			return trackModeKey{mode: 2}
		}
		meterLabelFn := func() string {
			rk := ratioMemo.Get()
			v := readSnap()
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityContextLabel", nil) + " · " +
				contextPercentText(c, v, rk.ratio, rk.known) + " · " + planMemo.Get().ratioText
		}
		mount.Keyed(readMode, func(mk trackModeKey) {
			switch mk.mode {
			case 0:
				capacityTrack(func() float32 { return contextCapacityTrackHeight }, tokens).Style(
					s.Background(func() s.Color { return meterEmptyTrackColor(*tokens.Get(), false) }),
				).Role(ui.RoleGroup).Label(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityUnknown", nil) })
				ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityUnknown", nil) }).Style(
					paintutil.MicroCaption(tokens),
				).Role(ui.RoleStatus)
			case 1:
				capacityTrack(func() float32 { return contextCapacityTrackHeight }, tokens).Style(
					s.Background(func() s.Color { return meterEmptyTrackColor(*tokens.Get(), false) }),
				).Role(ui.RoleMeter).Range(0, mk.hi, 0.0).Label(meterLabelFn)
			default:
				trackData := ui.NewMemoFunc(func() *usageTrackData {
					ps := planMemo.Get()
					return &usageTrackData{
						items:       ps.plan.Items,
						colors:      ps.colors,
						denominator: ps.plan.Denominator,
						used:        readSnap().Used.Amount,
						limit:       ps.plan.Denominator,
						label:       meterLabelFn(),
						keyboard:    false,
						saturate:    true,
					}
				}, nil)
				targetIdxMemo := ui.NewMemoFunc(func() *compactionTargetIndex {
					snapshot := buildCompactionTargetIndex(planMemo.Get().plan.Items, readComp().Targets)
					return &snapshot
				}, nil)
				runningMemo := ui.NewMemo(func() bool { return readComp().Phase == ContextCompactionRunning })
				track := mountUsageTrack(c, &popAlive, trackData, ic, activeIdxMemo, tokens, effectiveDisabled, popoverUnavailable, instantMemo, usageTrackConfig{
					height:             contextCapacityTrackHeight,
					gap:                1.5,
					dimFade:            .45,
					transitionDuration: 1100 * time.Millisecond,
					probe:              probe,
					decorateActive:     runningMemo,
					decorateEpoch:      compCtrl.phaseAtSig,
					decorate: func(p *ui.Painter, fp *mount.FramePacer, box ui.Rect, item metercore.TrackItem, color s.Color, still bool) {
						if !runningMemo.Peek() || item.Key.Kind == metercore.ItemFree || item.Key.Kind == metercore.ItemReserve {
							fp.Cancel()
							return
						}
						comp := readers.UntrackValue(readComp)
						if len(comp.Targets) > 0 {
							amount := targetIdxMemo.Peek().amountFor(item)
							if amount == 0 {
								fp.Cancel()
								return
							}
							box.W *= float32(amount / item.Value)
						}
						tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
						surf := paintutil.PainterColor(p, tok, tok.Surface.Base)
						outline := paintutil.PainterColor(p, tok, tok.Border.Strong)
						paintCompactionStrip(p, fp, ambientPace.Peek(), box, color, surf, outline, compCtrl.phaseAtSig.Peek(), still)
					},
				})
				track.Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.Background(meterEmptyTrackColor(*tok, true)),
						s.Radius(metercore.TrackRadius(contextCapacityTrackHeight, tok.Radius.Control)),
					)
				}))
			}
		})
	})

	// Expanded details section (categories + buffer/remaining + detail note).
	ui.Show(func() bool {
		return owner.Expanded() && planMemo.Get().plan.HasDetails
	}, func() {
		divider.Divider(divider.Options{Decorative: true})
		// Re-key category read rows on refGen changes so input from an old snapshot
		// can never reach a newer target, while preserving focus and held press
		// across same-ref category renames and reorders.
		ui.DynamicOn(func() uint64 { return owner.refGen() }, func(_ uint64) {
			type detailRow struct {
				key                           metercore.ItemKey
				index                         int
				label, amount, share, quality string
				color                         s.Color
				clickable, divider            bool
			}
			type detailRows struct {
				keys  []string
				byKey map[string]detailRow
			}
			ref := readers.UntrackValue(readSnap).Ref
			rows := ui.NewMemoFunc(func() *detailRows {
				plan := planMemo.Get().plan
				v := readSnap()
				tok := tokens.Get()
				hasRead := readCb() != nil
				n := len(plan.CatRows) + 2
				out := detailRows{keys: make([]string, 0, n), byKey: make(map[string]detailRow, n)}
				for _, r := range plan.CatRows {
					if r.SourceIndex < 0 || r.SourceIndex >= len(v.Categories) {
						continue
					}
					cat := v.Categories[r.SourceIndex]
					clickable := r.Addressable && cat.Readable && hasRead
					k := itemKeyString(r.Key)
					if clickable {
						k = "read-" + k
					}
					out.keys = append(out.keys, k)
					out.byKey[k] = detailRow{
						key: r.Key, index: r.TrackIndex, label: cat.Name, amount: r.Amount, share: r.Share, quality: cat.Value.Quality,
						color: contextCapacityCategoryColor(*tok, r.SourceIndex, cat), clickable: clickable,
					}
				}
				separate := len(out.keys) > 0
				for _, b := range [...]metercore.CapacityBudgetRow{plan.BufRow, plan.RemRow} {
					if !b.Present {
						continue
					}
					k := itemKeyString(b.Key)
					color := meterEmptyTrackColor(*tok, false)
					if b.IsReserve {
						color = tok.Text.Tertiary
					}
					out.keys = append(out.keys, k)
					out.byKey[k] = detailRow{key: b.Key, index: b.TrackIndex, label: b.Label, amount: b.Amount, share: b.Share, color: color, divider: separate}
					separate = false
				}
				return &out
			}, nil)

			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
				forMeterRows(func() []string { return rows.Get().keys }, func(k string) {
					entry := readers.Memo(func() detailRow { return rows.Get().byKey[k] })
					initial := entry.Peek()
					key := initial.key
					category := key.Kind == metercore.ItemCategory
					if !category {
						ui.Show(func() bool { return entry.Get().divider }, func() {
							divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Margin(3, 0))
						})
					}
					alive := true
					ui.OnCleanup(func() {
						alive = false
						ic.SetHovered(key, false)
						if initial.clickable {
							ic.SetFocused(key, false)
						}
					})
					var row ui.Element
					var hover, focus *ui.Signal[bool]
					if initial.clickable {
						hover, focus = ui.NewSignal(false).OwnedWrite(), ui.NewSignal(false).OwnedWrite()
						target := ContextRead{Ref: ref, Category: key.ID}
						row = mountContextCategoryReadButton(
							c, &alive, stateVersioned, owner, target, func() string {
								e := entry.Get()
								return metercore.CategoryReadLabel(e.label, e.amount, e.quality, e.share)
							}, readCb, tokens, popoverUnavailable,
							func(in bool) {
								if alive {
									focus.Set(in)
									if entry.Peek().index >= 0 {
										ic.SetFocused(key, in)
									}
								}
								if onReadFocus != nil {
									onReadFocus(in)
								}
							}, restoreTriggerFocus,
						)
					} else {
						row = ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(24), paintutil.ControlRadius(tokens))
						if key.Kind == metercore.ItemFree {
							compCtrl.attachReceiptSemantics(c, row)
						}
					}
					row.OnHover(func(in bool) {
						if !alive {
							return
						}
						if hover != nil {
							hover.Set(in)
						}
						if entry.Peek().index >= 0 {
							ic.SetHovered(key, in)
						}
					})
					fade := watchRowFade(probe, &alive, func() rowHighlight {
						if idx := entry.Get().index; idx >= 0 {
							return trackHighlight(idx, activeIdxMemo.Get(), instantMemo.Get())
						}
						active := initial.clickable && !effectiveDisabled.Get() && (hover.Get() || focus.Get())
						return rowHighlight{active: active, instant: true}
					})
					row.Children(func() {
						fade.background(tokens)
						ui.Row().Style(
							s.Width(s.Fill), s.MinWidth(0), s.Padding(2, 6), s.Gap(7), s.Align(s.Center), s.ZIndex(1),
						).Children(func() {
							mark := legendMark(key, func() s.Color { return entry.Get().color }, tokens)
							mark.Style(ui.LiveOpacity(fade.markOpacity)).AccessHidden(true)
							name := ui.Text(func() string { return entry.Get().label }).Style(
								s.Grow(1), s.MinWidth(0), s.SingleLine(true), paintutil.CaptionSize(tokens),
							).AccessHidden(initial.clickable)
							amount := ui.Text(func() string { return entry.Get().amount }).Style(
								s.Width(52), s.MinWidth(0), s.NoShrink(true), s.SingleLine(true), s.FontFeatures("tnum"), s.TextAlign(s.End), paintutil.Caption(tokens),
							).AccessHidden(initial.clickable)
							share := ui.Text(func() string { return entry.Get().share }).Style(
								s.Width(44), s.MinWidth(0), s.NoShrink(true), s.SingleLine(true), s.FontFeatures("tnum"), s.TextAlign(s.End),
							).AccessHidden(initial.clickable)
							if category {
								name.Style(paintutil.PrimaryText(tokens))
								amount.Tooltip(func() string {
									e := entry.Get()
									if e.quality != "" && !strings.Contains(e.amount, e.quality) {
										return e.amount + " · " + e.quality
									}
									return ""
								})
								share.Style(s.FontWeight(s.Medium), paintutil.PrimaryText(tokens), s.FontSize(func() float32 { return tokens.Get().Typography.Caption - .5 }))
							} else {
								name.Style(paintutil.TertiaryText(tokens))
								share.Style(paintutil.Caption(tokens))
							}
						})
					})
				})

				ui.Text(func() string { return readSnap().Detail }).Style(
					s.Padding(4, 0, 0, 0),
					paintutil.MicroCaption(tokens),
				).Selectable().Hidden(func() bool { return readSnap().Detail == "" })
			})
		})
	})

	// Footer actions (details disclosure toggle, full read button, quick-compact action).
	canReadFullMemo := ui.NewMemo(func() bool {
		return readCb() != nil && readSnap().Readable
	})
	ui.Show(func() bool {
		return planMemo.Get().plan.HasDetails || canReadFullMemo.Get() || readOnCompact() != nil
	}, func() {
		divider.Divider(divider.Options{Decorative: true})
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Wrap(true),
			s.Gap(8),
		).Children(func() {
			ui.Show(func() bool {
				return planMemo.Get().plan.HasDetails || canReadFullMemo.Get()
			}, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
					ui.Show(func() bool { return planMemo.Get().plan.HasDetails }, func() {
						toggleLabelFn := func() string {
							loc := i18n.ResolveLocaleIn(c)
							if owner.Expanded() {
								return i18n.TextFor(loc, "capacityCollapseDetails", nil)
							}
							return i18n.TextFor(loc, "capacityExpandDetails", nil)
						}
						tb := button.IconButton(toggleLabelFn, icons.List(), button.Style{
							Variant:  button.Quiet,
							Size:     button.Small,
							Selected: owner.Expanded,
						}).Expanded(owner.Expanded)
						mount.BindOwnerClick(tb, &popAlive, stateVersioned,
							func(cur *ContextCapacityState) bool { return cur != nil && cur == owner },
							func(cur *ContextCapacityState) {
								cur.SetExpanded(!cur.ensureExpandedSig().Peek())
							},
							mount.ClickOptions{Unavailable: popoverUnavailable},
						)
					})

					ui.Show(canReadFullMemo, func() {
						ui.DynamicOn(func() uint64 { return owner.refGen() }, func(_ uint64) {
							ref := readers.UntrackValue(readSnap).Ref
							mountContextFullReadButton(
								c, &popAlive, stateVersioned, owner, ref, readCb, tokens, effectiveDisabled, popoverUnavailable, onReadFocus, restoreTriggerFocus,
							)
						})
					})
				})
			})

			ui.Spacer()

			type capacityCompactKey struct {
				state  *ContextCapacityState
				ref    ContextRef
				refGen uint64
				compID string
			}
			compactOwnerVer := mount.TrackOwner(func() capacityCompactKey {
				st := stateVersioned.Get().Value
				if st == nil {
					return capacityCompactKey{}
				}
				return capacityCompactKey{
					state:  st,
					ref:    st.Snapshot().Ref,
					refGen: st.refGen(),
					compID: readComp().ID,
				}
			})
			hasCompactMemo := ui.NewMemo(func() bool { return readOnCompact() != nil })
			ui.Show(hasCompactMemo, func() {
				compactDisFn := func() bool {
					return !ratioMemo.Get().known || readCompactDisabled()
				}
				cb := compCtrl.mountButton(c, compactDisFn, instantMemo.Get, pausedMemo.Get).Style(
					s.MinWidth(0),
					s.Width(148),
					s.Shrink(1),
				).Tooltip(func() string {
					comp := readComp()
					if comp.Phase == ContextCompactionFailed && comp.Detail != "" {
						return contextWindowReceiptText(c, comp)
					}
					return ""
				})
				cbInView := cb.InView(ui.InViewOptions{})
				ui.OnCleanup(func() {
					if capBtnVisibleSig.Peek() {
						capBtnVisibleSig.Set(false)
					}
				})
				ui.Watch(cbInView.Get, func(vis, _ bool) {
					if popAlive && *alive && capBtnVisibleSig.Peek() != vis {
						capBtnVisibleSig.Set(vis)
					}
				})
				mount.BindOwnerClick(cb, &popAlive, compactOwnerVer,
					func(k capacityCompactKey) bool {
						return k.state != nil && k.state == owner &&
							readers.UntrackValue(readComp).Phase != ContextCompactionRunning &&
							!ui.Untrack(compactDisFn) &&
							readers.UntrackValue(readOnCompact) != nil
					},
					func(k capacityCompactKey) {
						if k.state == nil || k.state != owner || stateReader.Peek() != owner {
							return
						}
						if owner.refGen() != k.refGen || owner.Snapshot().Ref != k.ref {
							return
						}
						if readers.UntrackValue(readComp).Phase == ContextCompactionRunning || ui.Untrack(compactDisFn) {
							return
						}
						fn := readers.UntrackValue(readOnCompact)
						if fn == nil {
							return
						}
						k.state.SetOpen(false)
						if popoverOpenSig.Peek() {
							popoverOpenSig.Set(false)
						}
						fn()
					},
					mount.ClickOptions{Unavailable: popoverUnavailable},
				)
			})
		})
	})
}

// ContextCapacityTrack draws comparable category amounts against the window,
// falling back to observed usage when categories are absent or incomparable.
// Known overage saturates the rail and retains a specific over-window notice;
// unknown/invalid observations keep an empty rail and an unavailable reading.
// Invalid comparable compositions retain CompositionTrack's fallback.
func ContextCapacityTrack[V ContextSnapshotSource](v V) ui.Element {
	readSnap, _ := snapshotSource(v)
	return mountContextCapacityTrack(readSnap)
}

func mountContextCapacityTrack(readSnap func() ContextSnapshot) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)
	tokens := paintutil.ObserveTheme(root)

	planMemo := readers.Memo(func() metercore.CapacityTrackPlan {
		snap := readSnap()
		return metercore.PlanContextCapacityTrack(
			toCoreAmount(snap.Used),
			toCoreAmount(snap.Window),
			len(snap.Categories) > 0 && snap.CategoriesComparable,
		)
	})

	root.Children(func() {
		ui.Dynamic(func() {
			plan := planMemo.Get()
			tok := tokens.Get()
			snap := readSnap()
			loc := i18n.ResolveLocaleIn(c)
			tone := contextPercentTone(*tok, plan.Ratio, plan.Known).Mark
			switch plan.Mode {
			case metercore.CapacityTrackUnknown:
				capacityTrack(func() float32 { return 8 }, tokens).Style(
					s.Background(meterEmptyTrackColor(*tok, true)),
				).Role(ui.RoleGroup).Label(i18n.TextFor(loc, "capacityUnknown", nil))
			case metercore.CapacityTrackOver:
				// This is observed overage, not an invalid category decomposition.
				status.CompositionTrack(plan.Total, []status.CompositionPart{{Amount: plan.Total, Color: tone}}, status.CompositionOptions{})
			case metercore.CapacityTrackCategories:
				parts := make([]status.CompositionPart, 0, len(snap.Categories))
				for i, cat := range snap.Categories {
					amount := math.NaN()
					if cat.Value.Known {
						amount = cat.Value.Amount
					}
					parts = append(parts, status.CompositionPart{Amount: amount, Color: contextCapacityCategoryColor(*tok, i, cat)})
				}
				status.CompositionTrack(plan.Total, parts, status.CompositionOptions{Fallback: func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityCompositionUnknown", nil) }})
			default:
				status.CompositionTrack(plan.Total, []status.CompositionPart{{Amount: snap.Used.Amount, Color: tone}}, status.CompositionOptions{Fallback: func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityCompositionUnknown", nil) }})
			}
		})

		noticeMemo := ui.NewMemo(func() string {
			loc := i18n.ResolveLocaleIn(c)
			switch planMemo.Get().Notice {
			case metercore.NoticeContextUnknown:
				return i18n.TextFor(loc, "capacityUnknown", nil)
			case metercore.NoticeOver:
				return i18n.TextFor(loc, "capacityOver", nil)
			default:
				return ""
			}
		})
		ui.Text(noticeMemo.Get).Style(
			s.SingleLine(true),
			paintutil.Caption(tokens),
		).Tooltip(noticeMemo.Get).Role(ui.RoleStatus).Hidden(func() bool { return noticeMemo.Get() == "" })
	})

	return root
}

func contextCapacityCategoryColor(tok theme.Tokens, index int, cat ContextCategory) s.Color {
	if cat.Color.Themed() {
		return cat.Color
	}
	if cat.Color != s.Transparent && cat.Color.IsSet() {
		return cat.Color
	}
	return usageColor(tok.Accent, index)
}
