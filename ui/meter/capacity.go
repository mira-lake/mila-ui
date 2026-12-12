package meter

import (
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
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

	readComp := ui.NewMemoFunc(func() ContextCompaction {
		return normalizeCapacityCompaction(readCompRaw(), readCompacting())
	}, nil)

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	ambientPace := motion.PaceOf(motion.CadenceAmbient)

	root := ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
	)
	if o.StateFunc != nil {
		root.Hidden(func() bool { return stateReader.Get() == nil })
	}
	if disOptDyn {
		root.AccessDisabled(readOwnDisabled)
	} else if o.Disabled {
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

	snapReader := ui.NewMemoFunc(func() ContextSnapshot {
		st := stateReader.Get()
		if st == nil {
			return ContextSnapshot{}
		}
		return st.Snapshot()
	}, nil)

	ratioMemo := ui.NewMemo(func() struct {
		ratio float64
		known bool
	} {
		r, k := contextPercentRatio(snapReader.Get())
		return struct {
			ratio float64
			known bool
		}{r, k}
	})

	labelMemo := ui.NewMemo(func() string {
		rk := ratioMemo.Get()
		pct := contextPercentText(c, snapReader.Get(), rk.ratio, rk.known)
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityTrigger", map[string]any{"percent": pct})
	})

	ic := newInspectionController()
	capBtnVisibleSig := ui.NewSignal(false).OwnedWrite()
	compCtrl := newCompactionController(c, readComp.Get, instantMemo, capBtnVisibleSig)

	capDisWatcher := newSyncDisableWatcher(probe, &alive, func() bool {
		if compCtrl.hasActiveDoneTimer() {
			return true
		}
		return readComp.Peek().Phase == ContextCompactionRunning && !instantMemo.Peek()
	}, func() {
		compCtrl.cancelDoneTimer()
	})
	ui.Watch(func() [3]bool {
		return [3]bool{
			readComp.Get().Phase == ContextCompactionRunning,
			instantMemo.Get(),
			compCtrl.doneTimerSig.Get(),
		}
	}, func(in, _ [3]bool) {
		if !alive {
			return
		}
		running, inst, doneActive := in[0], in[1], in[2]
		probe.SetNeedsReenableWake(running)
		if ((running && !inst) || doneActive) && !probe.SyncDisabled() {
			capDisWatcher.Start()
		} else {
			capDisWatcher.Stop()
		}
	})

	// Local popover open signal synchronized bidirectionally with the active state owner.
	initOpen := false
	if initSt := ui.Untrack(stateReader.Get); initSt != nil {
		initOpen = initSt.ensureOpenSig().Peek()
	}
	popoverOpenSig := ui.NewSignal(initOpen).OwnedWrite()
	popoverMountedSig := ui.NewSignal(initOpen).OwnedWrite()
	var (
		openOwner           = ui.Untrack(stateReader.Get)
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
			disabled: effectiveDisabled.Get(),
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
			if prev && openOwner != nil && openOwner == ui.Untrack(stateReader.Get) {
				openOwner.SetOpen(false)
			}
		}
	})

	// Track refGen on the active owner: if Update advances refGen while a read button
	// holds focus inside the open popover, restore focus cleanly to the trigger.
	refGenMemo := ui.NewMemo(func() struct {
		st  *ContextCapacityState
		gen uint64
	} {
		st := stateReader.Get()
		if st == nil {
			return struct {
				st  *ContextCapacityState
				gen uint64
			}{}
		}
		return struct {
			st  *ContextCapacityState
			gen uint64
		}{st: st, gen: st.refGen()}
	})
	refWatchInit := false
	readers.WatchSnapshot(refGenMemo.Get, func(cur, prev struct {
		st  *ContextCapacityState
		gen uint64
	}) {
		if !alive {
			return
		}
		if refWatchInit && cur.st != nil && cur.st == prev.st && cur.gen != prev.gen && readBtnFocused && popoverOpenSig.Peek() {
			readBtnFocused = false
			if triggerBtn.Valid() && !syncUnavailable() {
				triggerBtn.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		refWatchInit = true
	})

	popoverUnavailable := func() bool {
		if syncUnavailable() || popoverInputBlocked {
			return true
		}
		cur := ui.Untrack(stateReader.Get)
		return cur == nil || cur != openOwner
	}

	root.Children(func() {
		inner := ui.Row().Style(s.NoShrink(true), s.Align(s.Center))
		if disOptDyn {
			inner.Disabled(readOwnDisabled)
		} else if o.Disabled {
			inner.Disabled(true)
		}

		inner.Children(func() {
			btnStyle := button.Style{
				Variant:          button.Quiet,
				Size:             button.Small,
				DisabledFunc:     effectiveDisabled.Get,
				ReduceMotionFunc: instantMemo.Get,
			}
			triggerBtn = button.Button(labelMemo.Get, button.Options{
				Style: btnStyle,
				Content: func() {
					buildContextRing(
						snapReader.Get,
						func() bool { return readComp.Get().Phase == ContextCompactionRunning },
						reduced,
						effectiveDisabled,
					)
					showPct := ui.NewMemo(func() bool { return !readCompact() })
					ui.Show(showPct.Get, func() {
						buildContextPercent(c, snapReader.Get, tokens, instantMemo.Get)
					})
				},
			}).HasPopup(ui.PopupDialog).Expanded(popoverOpenSig.Get).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				var attrs []s.Attr
				if readCompact() {
					attrs = append(attrs, s.Width(button.Small.Height()), s.Padding(0))
					if effectiveDisabled.Get() {
						attrs = append(attrs, s.TextColor(tok.Disabled.Icon))
					}
				}
				if popoverOpenSig.Get() && !effectiveDisabled.Get() {
					attrs = append(attrs, s.Background(tok.Surface.Pressed))
				}
				return s.Of(attrs...)
			})).Tooltip(func() string {
				if !readCompact() || popoverOpenSig.Get() {
					return ""
				}
				if readComp.Get().Phase == ContextCompactionRunning {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityCompactingTooltip", nil)
				}
				tip := labelMemo.Get()
				v := snapReader.Get()
				if ratioMemo.Get().known && v.Used.Text != "" && v.Window.Text != "" {
					tip += " · " + v.Used.Text + " / " + v.Window.Text
				}
				return tip
			})

			triggerBtn.OnFocus(func(in bool) {
				if !alive {
					return
				}
				cur := ui.Untrack(stateReader.Get)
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
				mount.ClickOptions{Unavailable: syncUnavailable},
			)

			// Hidden live-region compaction receipt status.
			showStatus := ui.NewMemo(func() bool {
				comp := readComp.Get()
				return comp.Phase != ContextCompactionIdle || comp.Detail != ""
			})
			ui.Show(showStatus.Get, func() {
				mountContextWindowStatus(c, readComp.Get)
			})

			ui.Show(popoverMountedSig.Get, func() {
				surface.PopoverWith(triggerBtn, popoverOpenSig, surface.PopoverOptions{
					PlacementFunc: readPlacement,
					Width:         contextCapacityPopoverWidth,
					Padding:       14,
					Gap:           10,
					DisabledFunc:  effectiveDisabled.Get,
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
								cur := ui.Untrack(stateReader.Get)
								if syncUnavailable() || cur == nil || cur != openOwner {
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
							snapReader.Get, ratioMemo,
							readCb, readComp.Get, readOnCompact, readCompactDisabled,
							readBuffer, readReserveLabel,
							ic, compCtrl, tokens,
							effectiveDisabled, pausedMemo, instantMemo,
							popoverUnavailable, ambientPace,
							func(in bool) {
								if ui.Untrack(stateReader.Get) == owner {
									readBtnFocused = in
								}
							},
							func() {
								if alive && ui.Untrack(stateReader.Get) == owner && triggerBtn.Valid() && !syncUnavailable() {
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

	return root
}

func mountContextCapacityPopover(
	c *ui.Context,
	alive *bool,
	probe *hostProbe,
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
	planMemo := ui.NewMemoFunc(func() capPlanSnap {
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
		return capPlanSnap{
			snap:      coreSnap,
			plan:      plan,
			colors:    cols,
			ratioText: ratioText,
		}
	}, nil)

	ui.WatchFunc(func() []metercore.TrackItem {
		return planMemo.Get().plan.Items
	}, func(items, _ []metercore.TrackItem) {
		if popAlive && *alive {
			ic.Reconcile(items)
		}
	}, nil)

	activeIdxMemo := ui.NewMemo(func() int {
		return ic.ActiveIndex(planMemo.Get().plan.Items, effectiveDisabled.Get())
	})

	// Hero header row with inline inspection readout when categories are folded.
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(8),
	).Children(func() {
		buildContextPercent(c, readSnap, tokens, instantMemo.Get).Style(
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
					Tone:       tag.TagProcessing,
					Pill:       true,
					Borderless: true,
				})
			case 2:
				tag.Tag(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityOverBadge", nil) }, tag.Options{
					Size:       tag.TagMicro,
					Tone:       tag.TagDanger,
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
		heroInspMemo := ui.NewMemo(func() heroInsp {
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
				s.Radius(func() float32 { return tokens.Get().Radius.Micro }),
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
			ui.Watch(func() [2]any { return [2]any{heroInspMemo.Get(), tokens.Get()} }, func(_, _ [2]any) {
				if popAlive && *alive && dot.Valid() {
					dot.Repaint()
				}
			})

			ui.Text(func() string { return heroInspMemo.Get().caption }).Style(
				s.MinWidth(0),
				s.SingleLine(true),
				s.FontFeatures("tnum"),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Tertiary))
				}),
			).Hidden(func() bool { return !heroInspMemo.Get().show })
		})

		ui.Text(func() string { return planMemo.Get().ratioText }).Style(
			s.MinWidth(0),
			s.FontFeatures("tnum"),
			s.TextAlign(s.End),
			s.SingleLine(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption-0.5), s.TextColor(tok.Text.Tertiary))
			}),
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
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Tertiary))
					}),
				).Role(ui.RoleStatus)
			case 1:
				capacityTrack(func() float32 { return contextCapacityTrackHeight }, tokens).Style(
					s.Background(func() s.Color { return meterEmptyTrackColor(*tokens.Get(), false) }),
				).Role(ui.RoleMeter).Range(0, mk.hi, 0.0).Label(meterLabelFn)
			default:
				trackData := ui.NewMemoFunc(func() usageTrackData {
					ps := planMemo.Get()
					return usageTrackData{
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
				targetIdxMemo := ui.NewMemoFunc(func() compactionTargetIndex {
					return buildCompactionTargetIndex(planMemo.Get().plan.Items, readComp().Targets)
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
						comp := ui.Untrack(readComp)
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
	showDetailsMemo := ui.NewMemo(func() bool {
		return owner.Expanded() && planMemo.Get().plan.HasDetails
	})
	ui.Show(showDetailsMemo.Get, func() {
		divider.Divider(divider.Options{Decorative: true})
		// Re-key category read rows on refGen changes so input from an old snapshot
		// can never reach a newer target, while preserving focus and held press
		// across same-ref category renames and reorders.
		ui.DynamicOn(func() uint64 { return owner.refGen() }, func(_ uint64) {
			type catRowEntry struct {
				key       string
				clickable bool
				row       metercore.CapacityCategoryRow
				cat       ContextCategory
				color     s.Color
				ref       ContextRef
			}
			type catRowsProj struct {
				keys  []string
				byKey map[string]catRowEntry
			}
			catProjMemo := ui.NewMemoFunc(func() catRowsProj {
				ps := planMemo.Get()
				v := readSnap()
				tok := tokens.Get()
				hasRead := readCb() != nil
				keys := make([]string, 0, len(ps.plan.CatRows))
				byKey := make(map[string]catRowEntry, len(ps.plan.CatRows))
				for i, r := range ps.plan.CatRows {
					if r.SourceIndex < 0 || r.SourceIndex >= len(v.Categories) {
						continue
					}
					cat := v.Categories[r.SourceIndex]
					clickable := r.Addressable && cat.Readable && hasRead
					var k string
					if clickable {
						k = "cat-btn-" + keyutil.KeyPart(cat.ID)
					} else {
						k = "cat-static-" + strconv.Itoa(i)
					}
					keys = append(keys, k)
					byKey[k] = catRowEntry{
						key:       k,
						clickable: clickable,
						row:       r,
						cat:       cat,
						color:     contextCapacityCategoryColor(*tok, r.SourceIndex, cat),
						ref:       v.Ref,
					}
				}
				return catRowsProj{keys: keys, byKey: byKey}
			}, nil)
			catKeysMemo := ui.NewMemoFunc(func() []string { return catProjMemo.Get().keys }, func(a, b []string) bool {
				if len(a) != len(b) {
					return false
				}
				for i := range a {
					if a[i] != b[i] {
						return false
					}
				}
				return true
			})

			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.For(catKeysMemo.Get, func(k string) string { return k }, func(k string) {
					entryMemo := ui.NewMemo(func() catRowEntry { return catProjMemo.Get().byKey[k] })
					initEntry := ui.Untrack(entryMemo.Get)

					rowHoverSig := ui.NewSignal(false).OwnedWrite()
					rowFocusSig := ui.NewSignal(false).OwnedWrite()
					rowAlive := true
					ui.OnCleanup(func() {
						rowAlive = false
						if e := entryMemo.Peek(); e.row.TrackIndex >= 0 {
							ic.SetHovered(e.row.Key, false)
							ic.SetFocused(e.row.Key, false)
						}
					})

					var rowEl ui.Element
					if initEntry.clickable {
						target := ContextRead{Ref: initEntry.ref, Category: initEntry.cat.ID}
						labelFn := func() string {
							e := entryMemo.Get()
							return metercore.CategoryReadLabel(e.cat.Name, e.row.Amount, e.cat.Value.Quality, e.row.Share)
						}
						rowEl = mountContextCategoryReadButton(
							c, &rowAlive, stateVersioned, owner, target, labelFn, readCb, tokens, popoverUnavailable,
							func(in bool) {
								if rowAlive {
									rowFocusSig.Set(in)
									if e := entryMemo.Peek(); e.row.TrackIndex >= 0 {
										ic.SetFocused(e.row.Key, in)
									}
								}
								if onReadFocus != nil {
									onReadFocus(in)
								}
							},
							restoreTriggerFocus,
						)
					} else {
						rowEl = ui.Row().Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.MinHeight(24),
							s.Radius(func() float32 { return tokens.Get().Radius.Control }),
						)
					}
					rowEl.OnHover(func(in bool) {
						if rowAlive {
							rowHoverSig.Set(in)
							if e := entryMemo.Peek(); e.row.TrackIndex >= 0 {
								ic.SetHovered(e.row.Key, in)
							}
						}
					})

					markDim := ui.NewAnimated(0, ui.Animation{Duration: usageHoverDuration})
					bgFade := ui.NewAnimated(1, ui.Animation{Duration: usageHoverDuration})
					ui.OnCleanup(func() {
						markDim.Stop()
						bgFade.Stop()
					})
					animInit := false
					ui.Watch(func() [3]any {
						e := entryMemo.Get()
						if e.row.TrackIndex >= 0 {
							act := activeIdxMemo.Get()
							return [3]any{act >= 0 && act != e.row.TrackIndex, act == e.row.TrackIndex, instantMemo.Get()}
						}
						hl := e.clickable && !effectiveDisabled.Get() && (rowHoverSig.Get() || rowFocusSig.Get())
						return [3]any{false, hl, true}
					}, func(v, _ [3]any) {
						if !rowAlive || !popAlive {
							return
						}
						dimT := float32(0)
						if v[0].(bool) {
							dimT = .45
						}
						bgT := float32(1)
						if v[1].(bool) {
							bgT = 0
						}
						inst := v[2].(bool)
						if !animInit || inst {
							animInit = true
							paintutil.Snap(markDim, dimT)
							paintutil.Snap(bgFade, bgT)
							return
						}
						if markDim.Target() != dimT || (ui.Untrack(markDim.Settled) && markDim.Peek() != dimT) {
							markDim.Animate(dimT, ui.Animation{Duration: usageHoverDuration})
						}
						if bgFade.Target() != bgT || (ui.Untrack(bgFade.Settled) && bgFade.Peek() != bgT) {
							bgFade.Animate(bgT, ui.Animation{Duration: usageHoverDuration})
						}
					})

					rowEl.Children(func() {
						ui.Box().Style(
							s.Position(s.Absolute),
							s.Insets(0),
							s.Dynamic(func() s.Attr {
								t := tokens.Get()
								return s.Of(s.Radius(t.Radius.Control), s.Background(t.Surface.Hover))
							}),
							ui.LiveOpacity(func() float32 { return 1 - bgFade.Get() }),
						).AccessHidden(true)

						ui.Row().Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Padding(2, 6),
							s.Gap(7),
							s.Align(s.Center),
							s.ZIndex(1),
						).Children(func() {
							ui.Box().Style(
								s.Width(7),
								s.Height(7),
								s.NoShrink(true),
								s.Radius(func() float32 { return tokens.Get().Radius.Micro }),
								s.Background(func() s.Color { return entryMemo.Get().color }),
								ui.LiveOpacity(func() float32 { return 1 - markDim.Get() }),
							).AccessHidden(true)

							ui.Text(func() string { return entryMemo.Get().cat.Name }).Style(
								s.Grow(1),
								s.MinWidth(0),
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									t := tokens.Get()
									return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Primary))
								}),
							).AccessHidden(initEntry.clickable)

							ui.Text(func() string { return entryMemo.Get().row.Amount }).Style(
								s.Width(52),
								s.MinWidth(0),
								s.NoShrink(true),
								s.SingleLine(true),
								s.FontFeatures("tnum"),
								s.TextAlign(s.End),
								s.Dynamic(func() s.Attr {
									t := tokens.Get()
									return s.Of(s.FontSize(t.Typography.Caption-0.5), s.TextColor(t.Text.Tertiary))
								}),
							).Tooltip(func() string {
								e := entryMemo.Get()
								if e.cat.Value.Quality != "" && !strings.Contains(e.row.Amount, e.cat.Value.Quality) {
									return e.row.Amount + " · " + e.cat.Value.Quality
								}
								return ""
							}).AccessHidden(initEntry.clickable)

							ui.Text(func() string { return entryMemo.Get().row.Share }).Style(
								s.Width(44),
								s.MinWidth(0),
								s.NoShrink(true),
								s.SingleLine(true),
								s.FontWeight(s.Medium),
								s.FontFeatures("tnum"),
								s.TextAlign(s.End),
								s.Dynamic(func() s.Attr {
									t := tokens.Get()
									return s.Of(s.FontSize(t.Typography.Caption-0.5), s.TextColor(t.Text.Primary))
								}),
							).AccessHidden(initEntry.clickable)
						})
					})
				})

				ui.Dynamic(func() {
					ps := planMemo.Get()
					if ps.plan.BufRow.Present || ps.plan.RemRow.Present {
						if len(ps.plan.CatRows) > 0 {
							divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Margin(3, 0))
						}
						for _, brow := range [...]metercore.CapacityBudgetRow{ps.plan.BufRow, ps.plan.RemRow} {
							if !brow.Present {
								continue
							}
							br := brow
							bAlive := true
							ui.OnCleanup(func() {
								bAlive = false
								if br.TrackIndex >= 0 {
									ic.SetHovered(br.Key, false)
								}
							})

							rowEl := ui.Row().Style(
								s.Width(s.Fill),
								s.MinWidth(0),
								s.MinHeight(24),
								s.Radius(func() float32 { return tokens.Get().Radius.Control }),
							)
							if !br.IsReserve {
								compCtrl.attachReceiptSemantics(c, rowEl)
							}
							if br.TrackIndex >= 0 {
								rowEl.OnHover(func(in bool) {
									if bAlive {
										ic.SetHovered(br.Key, in)
									}
								})
							}

							markDim := ui.NewAnimated(0, ui.Animation{Duration: usageHoverDuration})
							bgFade := ui.NewAnimated(1, ui.Animation{Duration: usageHoverDuration})
							ui.OnCleanup(func() {
								markDim.Stop()
								bgFade.Stop()
							})
							if br.TrackIndex >= 0 {
								animInit := false
								ui.Watch(func() [3]any {
									act := activeIdxMemo.Get()
									return [3]any{act >= 0 && act != br.TrackIndex, act == br.TrackIndex, instantMemo.Get()}
								}, func(v, _ [3]any) {
									if !bAlive || !popAlive {
										return
									}
									dimT := float32(0)
									if v[0].(bool) {
										dimT = .45
									}
									bgT := float32(1)
									if v[1].(bool) {
										bgT = 0
									}
									inst := v[2].(bool)
									if !animInit || inst {
										animInit = true
										paintutil.Snap(markDim, dimT)
										paintutil.Snap(bgFade, bgT)
										return
									}
									if markDim.Target() != dimT || (ui.Untrack(markDim.Settled) && markDim.Peek() != dimT) {
										markDim.Animate(dimT, ui.Animation{Duration: usageHoverDuration})
									}
									if bgFade.Target() != bgT || (ui.Untrack(bgFade.Settled) && bgFade.Peek() != bgT) {
										bgFade.Animate(bgT, ui.Animation{Duration: usageHoverDuration})
									}
								})
							}

							rowEl.Children(func() {
								ui.Box().Style(
									s.Position(s.Absolute),
									s.Insets(0),
									s.Dynamic(func() s.Attr {
										t := tokens.Get()
										return s.Of(s.Radius(t.Radius.Control), s.Background(t.Surface.Hover))
									}),
									ui.LiveOpacity(func() float32 { return 1 - bgFade.Get() }),
								).AccessHidden(true)

								ui.Row().Style(
									s.Width(s.Fill),
									s.MinWidth(0),
									s.Padding(2, 6),
									s.Gap(7),
									s.Align(s.Center),
									s.ZIndex(1),
								).Children(func() {
									mark := ui.Box().Style(
										s.Width(7),
										s.Height(7),
										s.NoShrink(true),
										s.Radius(func() float32 { return tokens.Get().Radius.Micro }),
										s.Background(func() s.Color {
											if br.IsReserve {
												return s.Transparent
											}
											return meterEmptyTrackColor(*tokens.Get(), false)
										}),
										ui.LiveOpacity(func() float32 { return 1 - markDim.Get() }),
									).AccessHidden(true)
									if br.IsReserve {
										mark.Draw(func(p *ui.Painter, r ui.Rect) {
											t := paintutil.PainterTokens(p.Theme(), tokens.Peek())
											usageReservePaint(p, r, paintutil.PainterColor(p, t, t.Text.Tertiary), paintutil.PainterColor(p, t, t.Surface.Subtle), 2)
										})
										ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
											if bAlive && mark.Valid() {
												mark.Repaint()
											}
										})
									}
									ui.Text(br.Label).Style(
										s.Grow(1),
										s.MinWidth(0),
										s.SingleLine(true),
										s.Dynamic(func() s.Attr {
											t := tokens.Get()
											return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Tertiary))
										}),
									)
									ui.Text(br.Amount).Style(
										s.Width(52),
										s.MinWidth(0),
										s.NoShrink(true),
										s.SingleLine(true),
										s.FontFeatures("tnum"),
										s.TextAlign(s.End),
										s.Dynamic(func() s.Attr {
											t := tokens.Get()
											return s.Of(s.FontSize(t.Typography.Caption-0.5), s.TextColor(t.Text.Tertiary))
										}),
									)
									ui.Text(br.Share).Style(
										s.Width(44),
										s.MinWidth(0),
										s.NoShrink(true),
										s.SingleLine(true),
										s.FontFeatures("tnum"),
										s.TextAlign(s.End),
										s.Dynamic(func() s.Attr {
											t := tokens.Get()
											return s.Of(s.FontSize(t.Typography.Caption-0.5), s.TextColor(t.Text.Tertiary))
										}),
									)
								})
							})
						}
					}
				})

				ui.Text(func() string { return readSnap().Detail }).Style(
					s.Padding(4, 0, 0, 0),
					s.Dynamic(func() s.Attr {
						t := tokens.Get()
						return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Tertiary))
					}),
				).Selectable().Hidden(func() bool { return readSnap().Detail == "" })
			})
		})
	})

	// Footer actions (details disclosure toggle, full read button, quick-compact action).
	canReadFullMemo := ui.NewMemo(func() bool {
		return readCb() != nil && readSnap().Readable
	})
	hasFooterMemo := ui.NewMemo(func() bool {
		return planMemo.Get().plan.HasDetails || canReadFullMemo.Get() || readOnCompact() != nil
	})
	ui.Show(hasFooterMemo.Get, func() {
		divider.Divider(divider.Options{Decorative: true})
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Wrap(true),
			s.Gap(8),
		).Children(func() {
			hasLeftMemo := ui.NewMemo(func() bool {
				return planMemo.Get().plan.HasDetails || canReadFullMemo.Get()
			})
			ui.Show(hasLeftMemo.Get, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
					hasDetailsMemo := ui.NewMemo(func() bool { return planMemo.Get().plan.HasDetails })
					ui.Show(hasDetailsMemo.Get, func() {
						toggleLabelFn := func() string {
							loc := i18n.ResolveLocaleIn(c)
							if owner.Expanded() {
								return i18n.TextFor(loc, "capacityCollapseDetails", nil)
							}
							return i18n.TextFor(loc, "capacityExpandDetails", nil)
						}
						tb := button.IconButton(toggleLabelFn, icons.List(), button.Style{
							Variant:          button.Quiet,
							Size:             button.Small,
							SelectedFunc:     owner.Expanded,
							ReduceMotionFunc: instantMemo.Get,
						}).Expanded(owner.Expanded)
						mount.BindOwnerClick(tb, &popAlive, stateVersioned,
							func(cur *ContextCapacityState) bool { return cur != nil && cur == owner },
							func(cur *ContextCapacityState) {
								cur.SetExpanded(!cur.ensureExpandedSig().Peek())
							},
							mount.ClickOptions{Unavailable: popoverUnavailable},
						)
					})

					ui.Show(canReadFullMemo.Get, func() {
						ui.DynamicOn(func() uint64 { return owner.refGen() }, func(_ uint64) {
							ref := ui.Untrack(readSnap).Ref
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
			ui.Show(hasCompactMemo.Get, func() {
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
				ui.Watch(func() bool {
					iv := cbInView.Get()
					pau := pausedMemo.Get()
					return iv && !pau
				}, func(vis, _ bool) {
					if popAlive && *alive && capBtnVisibleSig.Peek() != vis {
						capBtnVisibleSig.Set(vis)
					}
				})
				mount.BindOwnerClick(cb, &popAlive, compactOwnerVer,
					func(k capacityCompactKey) bool {
						return k.state != nil && k.state == owner &&
							ui.Untrack(readComp).Phase != ContextCompactionRunning &&
							!ui.Untrack(compactDisFn) &&
							ui.Untrack(readOnCompact) != nil
					},
					func(k capacityCompactKey) {
						if k.state == nil || k.state != owner || ui.Untrack(stateReader.Get) != owner {
							return
						}
						if owner.refGen() != k.refGen || owner.Snapshot().Ref != k.ref {
							return
						}
						if ui.Untrack(readComp).Phase == ContextCompactionRunning || ui.Untrack(compactDisFn) {
							return
						}
						fn := ui.Untrack(readOnCompact)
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
	c := ui.Current()
	readSnap, _ := snapshotSource(v)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)
	probe := attachHostProbe(root, nil)
	tokens := probe.palette

	planMemo := ui.NewMemo(func() metercore.CapacityTrackPlan {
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
				status.CompositionTrack(plan.Total, []status.CompositionPart{{Amount: plan.Total, Color: tone}}, "")
			case metercore.CapacityTrackCategories:
				parts := make([]status.CompositionPart, 0, len(snap.Categories))
				for i, cat := range snap.Categories {
					amount := math.NaN()
					if cat.Value.Known {
						amount = cat.Value.Amount
					}
					parts = append(parts, status.CompositionPart{Amount: amount, Color: contextCapacityCategoryColor(*tok, i, cat)})
				}
				status.CompositionTrack(plan.Total, parts, i18n.TextFor(loc, "capacityCompositionUnknown", nil))
			default:
				status.CompositionTrack(plan.Total, []status.CompositionPart{{Amount: snap.Used.Amount, Color: tone}}, i18n.TextFor(loc, "capacityCompositionUnknown", nil))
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
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
			}),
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
