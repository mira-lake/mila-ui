package contextmeter

import (
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	contextCapacityPopoverWidth float32 = 296
	contextCapacityTrackHeight  float32 = 7
)

// ContextCapacityOptions configures ContextCapacity. Compact renders a 28-DIP
// ring-only icon trigger with an automatic occupancy tooltip. Read runs only
// on activation with the exact displayed ref; a nil callback disables reading
// independently of statistics and disclosure. OnCompact, CompactDisabled, and
// ReserveLabel share ContextWindowOptions's host-owned compaction contract;
// compaction state and reserved buffer come from ContextSnapshot on st.
// Activating the quick-compact action closes the popover and invokes OnCompact;
// reopening the popover while running displays the active compacting state and
// target pulse. Placement is passed to surface.PopoverWith. Disable the control
// with native Element.Disabled on the returned element or an ancestor
// container, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type ContextCapacityOptions struct {
	// Read handles host read-inspection intents for the currently displayed snapshot or category; nil disables read actions.
	Read func(ContextRead)
	// OnCompact is invoked when the user activates the quick-compact action; nil hides the action.
	OnCompact func()
	// CompactDisabled disables the quick-compact action independently of host availability.
	CompactDisabled prop.Bool
	// ReserveLabel optionally names ContextSnapshot.Buffer more precisely than the default localized label.
	ReserveLabel prop.Text
	// Compact renders a 28-DIP ring-only icon trigger with an automatic occupancy tooltip.
	Compact bool
	// Placement sets the preferred popover placement passed to surface.PopoverWith.
	Placement surface.Placement
}

type ratioState struct {
	ratio float64
	known bool
}

// ContextCapacity builds a native focusable capacity trigger and anchored
// summary configured by o. Read runs only on activation with the exact
// displayed ref; a nil callback disables reading independently of statistics
// and disclosure. Passing a nil state returns an empty element.
func ContextCapacity(st *ContextCapacityState, o ContextCapacityOptions) ui.Element {
	if st == nil {
		return ui.Element{}
	}
	c := ui.Current()
	alive := true

	readSnap := func() *ContextSnapshot { return &st.published().snap }
	readComp := func() ContextCompaction { return st.published().snap.Compaction }
	ambientPace := motion.PaceOf(motion.CadenceAmbient)

	root := ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
	)
	tokens := paintutil.ObserveTheme(root)
	avail := metertrack.ObserveAvailability(root)

	ratioMemo := readers.MemoFunc(func() *ratioState {
		r, k := contextPercentRatio(*readSnap())
		rs := ratioState{ratio: r, known: k}
		return &rs
	}, func(a, b *ratioState) bool { return *a == *b })

	labelMemo := ui.NewMemo(func() string {
		rk := ratioMemo.Get()
		pct := contextPercentText(c, *readSnap(), rk.ratio, rk.known)
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityTrigger", map[string]any{"percent": pct})
	})

	ic := metertrack.NewInspectionController()
	capBtnVisibleSig := ui.NewSignal(false).OwnedWrite()
	compCtrl := newCompactionController(c, st, avail.Instant, capBtnVisibleSig)

	initOpen := st.ensureOpenSig().Peek()
	popoverOpenSig := ui.NewSignal(initOpen).OwnedWrite()
	popoverMountedSig := ui.NewSignal(initOpen).OwnedWrite()
	var (
		popoverInputBlocked bool
		readBtnFocused      bool
		triggerBtn          ui.Element
	)

	mount.Bind(st, func(b *ContextCapacityState) {
		b.setAnchorFocused(false)
	})
	ui.OnCleanup(func() {
		alive = false
		triggerBtn = ui.Element{}
	})

	// Reconcile state -> popoverOpenSig on programmatic Open/Close or disable.
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if st.Open() {
			bits |= 1 << 0
		}
		if avail.Disabled.Get() {
			bits |= 1 << 1
		}
		return bits
	}, func(bits, _ uint64) {
		if !alive {
			return
		}
		wantOpen := bits&(1<<0) != 0 && bits&(1<<1) == 0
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
			if prev {
				st.SetOpen(false)
			}
		}
	})

	// Restore focus cleanly to the trigger if Update advances refGen while a
	// read button holds focus inside the open popover.
	refWatchInit := false
	readers.WatchUint64(func() uint64 { return st.refGen() }, func(cur, prev uint64) {
		if !alive {
			return
		}
		if refWatchInit && cur != prev && readBtnFocused && popoverOpenSig.Peek() {
			readBtnFocused = false
			if triggerBtn.Valid() && !avail.Unavailable() {
				triggerBtn.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		refWatchInit = true
	})

	popoverUnavailable := func() bool {
		return avail.InputUnavailable() || popoverInputBlocked
	}
	restoreTriggerFocus := func() {
		if alive && triggerBtn.Valid() && !avail.InputUnavailable() {
			triggerBtn.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}

	pv := &capacityPopoverView{
		c:                   c,
		alive:               &alive,
		st:                  st,
		o:                   o,
		readSnap:            readSnap,
		readComp:            readComp,
		ratioMemo:           ratioMemo,
		ic:                  ic,
		compCtrl:            compCtrl,
		tokens:              tokens,
		avail:               avail,
		popoverUnavailable:  popoverUnavailable,
		ambientPace:         ambientPace,
		onReadFocus:         func(in bool) { readBtnFocused = in },
		restoreTriggerFocus: restoreTriggerFocus,
		popoverOpenSig:      popoverOpenSig,
		capBtnVisibleSig:    capBtnVisibleSig,
	}

	root.Children(func() {
		btnStyle := button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		}
		triggerBtn = button.Button(labelMemo.Get, button.Options{
			Style: btnStyle,
			Content: func() {
				buildContextRing(
					readSnap,
					func() bool { return readComp().Phase == ContextCompactionRunning },
				)
				if !o.Compact {
					buildContextPercent(c, readSnap, tokens)
				}
			},
		}).HasPopup(ui.PopupDialog).Expanded(popoverOpenSig.Get)

		if o.Compact {
			triggerBtn.Style(
				s.Width(button.Small.Height()),
				s.Padding(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					attrs := []s.Attr{s.Disabled(s.TextColor(tok.Disabled.Icon))}
					if popoverOpenSig.Get() && !avail.Disabled.Get() {
						attrs = append(attrs, s.Background(tok.Surface.Pressed))
					}
					return s.Of(attrs...)
				}),
			)
			pv.mountPreview(triggerBtn, labelMemo.Get)
		} else {
			triggerBtn.Style(s.Dynamic(func() s.Attr {
				if popoverOpenSig.Get() && !avail.Disabled.Get() {
					return s.Background(tokens.Get().Surface.Pressed)
				}
				return s.Attr{}
			}))
		}

		triggerBtn.OnFocus(func(in bool) {
			if alive {
				st.setAnchorFocused(in)
			}
		})

		mount.BindGuardedClick(triggerBtn, func() bool {
			return alive && !avail.InputUnavailable()
		}, func() {
			st.SetOpen(!st.ensureOpenSig().Peek())
		})

		// Hidden live-region compaction receipt status.
		ui.Show(func() bool {
			comp := readComp()
			return comp.Phase != ContextCompactionIdle || comp.Detail != ""
		}, func() {
			mountContextWindowStatus(c, readComp)
		})

		const capacityPadding, gap = 14, 10
		ui.Show(popoverMountedSig, func() {
			paintutil.InertOwner().Disabled(avail.Disabled.Get).Children(func() {
				surface.PopoverWith(triggerBtn, popoverOpenSig, surface.PopoverOptions{
					Placement: o.Placement,
					Width:     contextCapacityPopoverWidth,
					NoScroll:  true,
					Padding:   capacityPadding,
					Gap:       gap,
					Configure: func(panel ui.Element) {
						// Start pinned while the panel has no size sample. The scroll
						// region can shrink independently of the wrapped controls.
						size := panel.Size()
						panel.Style(s.Overflow(func() s.OverflowMode {
							height := size.Get().Height
							if height == 0 {
								return s.Clip
							}
							// Two border edges, padding and the gap between header and track.
							need := 2*(capacityPadding+1) + gap + pv.header.Size().Get().Height + pv.track.Size().Get().Height
							if pv.footer.Valid() {
								need += 2*gap + 1 + pv.footer.Size().Get().Height
							}
							if pv.st.Expanded() {
								need += 2*gap + 1 + pv.rowHeight()
							}
							if height < need {
								return s.Scroll
							}
							return s.Clip
						}))
						// Capture-phase cross-tree verification: reject floating popover input
						// synchronously if the anchor/host became disabled with zero intermediate frames.
						mount.ObserveInput(panel, func(ev ui.InputEvent) {
							if !alive {
								return
							}
							switch ev.Kind {
							case ui.InputPointerDown, ui.InputPointerUp, ui.InputKeyDown:
								if avail.InputUnavailable() {
									popoverInputBlocked = true
									if popoverOpenSig.Peek() {
										popoverOpenSig.Set(false)
									}
									st.SetOpen(false)
								}
							}
						})
					},
				}, func() {
					mountContextCapacityPopover(pv)
				})
			})
		})
	})

	return root
}

type capacityPopoverView struct {
	header, track, footer ui.Element

	c                   *ui.Context
	alive               *bool
	st                  *ContextCapacityState
	o                   ContextCapacityOptions
	readSnap            func() *ContextSnapshot
	readComp            func() ContextCompaction
	ratioMemo           ui.Reader[*ratioState]
	ic                  *metertrack.InspectionController
	compCtrl            *compactionController
	tokens              ui.Reader[*theme.Tokens]
	avail               metertrack.HostAvailability
	popoverUnavailable  func() bool
	ambientPace         ui.Reader[motion.FramePace]
	onReadFocus         func(bool)
	restoreTriggerFocus func()
	popoverOpenSig      *ui.Signal[bool]
	capBtnVisibleSig    *ui.Signal[bool]
}

type capacityPlanSnap struct {
	snap      metercore.ContextSnapshotInput
	plan      metercore.CapacityPlan
	colors    []s.Color
	ratioText string
}

type heroInsp struct {
	show          bool
	isReserve     bool
	color         s.Color
	label, values string
}

type capacityDetailRow struct {
	key                           metercore.ItemKey
	index                         int
	label, amount, share, quality string
	color                         s.Color
	clickable, divider            bool
}

type capacityDetailRows struct {
	keys  []string
	byKey map[string]capacityDetailRow
}

func sameCapacityPlanSnap(a, b *capacityPlanSnap) bool {
	if !(a.ratioText == b.ratioText && sameMeterAmount(a.snap.Used, b.snap.Used) &&
		sameMeterAmount(a.snap.Window, b.snap.Window) && sameMeterAmount(a.snap.Remaining, b.snap.Remaining) &&
		a.snap.CategoriesEstimated == b.snap.CategoriesEstimated && a.snap.CategoriesComparable == b.snap.CategoriesComparable &&
		metertrack.SameFloat64(a.plan.Denominator, b.plan.Denominator) && a.plan.HasDetails == b.plan.HasDetails &&
		a.plan.BufRow == b.plan.BufRow && a.plan.RemRow == b.plan.RemRow &&
		len(a.plan.Items) == len(b.plan.Items) && len(a.plan.CatRows) == len(b.plan.CatRows) &&
		len(a.colors) == len(b.colors)) {
		return false
	}
	for i := range a.plan.Items {
		if !metertrack.SameTrackItem(a.plan.Items[i], b.plan.Items[i]) {
			return false
		}
	}
	for i := range a.plan.CatRows {
		if a.plan.CatRows[i] != b.plan.CatRows[i] {
			return false
		}
	}
	for i := range a.colors {
		if a.colors[i] != b.colors[i] {
			return false
		}
	}
	return true
}

func sameCapacityDetailRows(a, b *capacityDetailRows) bool {
	if len(a.keys) != len(b.keys) || len(a.byKey) != len(b.byKey) {
		return false
	}
	for i := range a.keys {
		if a.keys[i] != b.keys[i] {
			return false
		}
	}
	for k, av := range a.byKey {
		if bv, ok := b.byKey[k]; !ok || av != bv {
			return false
		}
	}
	return true
}

func capacityAmounts(used, window metercore.Amount) string {
	return metercore.FormatContextCapacityAmount(used) + " / " + metercore.FormatContextCapacityAmount(window)
}

func mountContextCapacityPopover(pv *capacityPopoverView) {
	popAlive := true
	ui.OnCleanup(func() {
		popAlive = false
		if pv.onReadFocus != nil {
			pv.onReadFocus(false)
		}
	})

	inputs := readers.MemoFunc(pv.readSnap, samePlanInputs)
	planMemo := readers.MemoFunc(func() *capacityPlanSnap {
		tok := pv.tokens.Get()
		loc := i18n.ResolveLocaleIn(pv.c)
		v := inputs.Get()
		rk := pv.ratioMemo.Get()
		coreSnap := toCoreSnapshot(*v)
		resLabel := prop.TextOr(pv.o.ReserveLabel, i18n.TextFor(loc, "usageBuffer", nil))
		plan := metercore.PlanContextCapacity(nil, coreSnap, toCoreAmountPtr(v.Buffer), rk.ratio, rk.known, metercore.CapacityLabels{
			Used:      i18n.TextFor(loc, "capacityUsed", nil),
			Available: i18n.TextFor(loc, "capacityAvailable", nil),
			Reserve:   resLabel,
		})
		tone := contextPercentTone(*tok, rk.ratio, rk.known).Mark
		cols := resolveContextItemColors(*tok, v.Categories, plan.Items, tone, true)
		ratioText := capacityAmounts(coreSnap.Used, coreSnap.Window)
		return &capacityPlanSnap{
			snap:      coreSnap,
			plan:      plan,
			colors:    cols,
			ratioText: ratioText,
		}
	}, sameCapacityPlanSnap)

	activeIdxMemo := pv.ic.Follow(&popAlive, func() []metercore.TrackItem { return planMemo.Get().plan.Items }, pv.avail.Disabled)

	pv.mountHeroHeader(planMemo, activeIdxMemo)
	pv.mountTrackSection(&popAlive, planMemo, activeIdxMemo, 1100*time.Millisecond)
	pv.mountDetailRows(inputs, planMemo, activeIdxMemo)
	pv.mountFooterActions(&popAlive, planMemo)
}

func (pv *capacityPopoverView) mountHeroHeader(planMemo ui.Reader[*capacityPlanSnap], activeIdxMemo ui.Reader[int]) {
	ui.Row().Ref(&pv.header).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(8),
	).Children(func() {
		buildContextPercent(pv.c, pv.readSnap, pv.tokens).Style(
			s.FontWeight(s.Semibold),
			s.NoShrink(true),
			s.SingleLine(true),
			s.FontSize(func() float32 { return pv.tokens.Get().Typography.Heading }),
		)

		mount.KeyedInt(func() int {
			if pv.readComp().Phase == ContextCompactionRunning {
				return 1
			}
			rk := pv.ratioMemo.Get()
			if rk.known && rk.ratio > 1 {
				return 2
			}
			return 0
		}, func(mode int) {
			switch mode {
			case 1:
				tag.Tag(i18n.Live(pv.c, "windowCompacting"), tag.Options{
					Size:       tag.Micro,
					Tone:       func() tag.Tone { return tag.Processing },
					Pill:       true,
					Borderless: true,
				})
			case 2:
				tag.Tag(i18n.Live(pv.c, "capacityOverBadge"), tag.Options{
					Size:       tag.Micro,
					Tone:       func() tag.Tone { return tag.Danger },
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

		heroInspMemo := readers.MemoFunc(func() *heroInsp {
			if pv.st.Expanded() {
				return &heroInsp{}
			}
			ps := planMemo.Get()
			act := activeIdxMemo.Get()
			if act < 0 || act >= len(ps.plan.Items) {
				return &heroInsp{}
			}
			item := ps.plan.Items[act]
			col := ps.colors[act]
			values := item.AmountLabel
			reading := metercore.Amount{Known: true, Amount: item.Value}
			if item.Key.Kind == metercore.ItemUsed {
				reading = ps.snap.Used
			}
			if share := metercore.FormatContextPercent(reading, ps.snap.Window); share != "—" {
				values += " · " + share
			}
			hi := heroInsp{
				show:      true,
				isReserve: item.Key.Kind == metercore.ItemReserve,
				color:     col,
				label:     item.Label,
				values:    values,
			}
			return &hi
		}, func(a, b *heroInsp) bool { return *a == *b })

		inspSlot.Children(func() {
			dot := paintutil.LegendMark(pv.tokens, 6, 6, func() s.Color {
				hi := heroInspMemo.Get()
				if !hi.show || hi.isReserve {
					return s.Transparent
				}
				return hi.color
			}).Hidden(func() bool { return !heroInspMemo.Get().show })
			dot.Draw(func(p *ui.Painter, r ui.Rect) {
				if hi := heroInspMemo.Peek(); !hi.show || !hi.isReserve {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), pv.tokens.Peek())
				metertrack.UsageReservePaint(p, r, paintutil.PainterColor(p, tok, tok.Text.Tertiary), paintutil.PainterColor(p, tok, tok.Surface.Subtle), 2)
			})
			type heroDotSnap struct {
				hi    heroInsp
				stamp uint64
			}
			paintutil.RepaintOn(func() any {
				return heroDotSnap{
					hi:    *heroInspMemo.Get(),
					stamp: paintutil.TokenStamp(pv.tokens.Get()),
				}
			}, dot)

			// Keep the values intact even when the category name needs to elide.
			ui.Text(func() string { return heroInspMemo.Get().label }).Style(
				s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), paintutil.MicroCaption(pv.tokens),
			).Label(func() string {
				hi := heroInspMemo.Get()
				return hi.label + " · " + hi.values
			}).Hidden(func() bool { return !heroInspMemo.Get().show })
			ui.Text(func() string { return "· " + heroInspMemo.Get().values }).Style(
				s.NoShrink(true), s.SingleLine(true), s.FontFeatures("tnum"), paintutil.MicroCaption(pv.tokens),
			).Hidden(func() bool { return !heroInspMemo.Get().show }).AccessHidden(true)
		})

		ui.Text(func() string { return planMemo.Get().ratioText }).Style(
			s.MinWidth(0),
			s.FontFeatures("tnum"),
			s.TextAlign(s.End),
			s.SingleLine(true),
			paintutil.Caption(pv.tokens),
		).Hidden(func() bool { return heroInspMemo.Get().show }).Tooltip(func() string { return planMemo.Get().ratioText }).Selectable()
	})
}

func (pv *capacityPopoverView) mountTrackSection(
	popAlive *bool,
	planMemo ui.Reader[*capacityPlanSnap],
	activeIdxMemo ui.Reader[int],
	trackDur time.Duration,
) {
	ui.Column().Ref(&pv.track).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
		meterLabelFn := func() string {
			rk := pv.ratioMemo.Get()
			v := pv.readSnap()
			return i18n.TextFor(i18n.ResolveLocaleIn(pv.c), "capacityContextLabel", nil) + " · " +
				contextPercentText(pv.c, *v, rk.ratio, rk.known) + " · " + planMemo.Get().ratioText
		}
		mount.KeyedInt(func() int {
			if !pv.ratioMemo.Get().known {
				return 0
			}
			if len(planMemo.Get().plan.Items) == 0 {
				return 1
			}
			return 2
		}, func(mode int) {
			switch mode {
			case 0:
				metertrack.CapacityTrack(contextCapacityTrackHeight, pv.tokens, func() s.Color {
					return metertrack.EmptyColor(*pv.tokens.Get(), false)
				}).Role(ui.RoleGroup).Label(i18n.Live(pv.c, "capacityUnknown"))
				ui.Text(i18n.Live(pv.c, "capacityUnknown")).Style(
					paintutil.MicroCaption(pv.tokens),
				).Role(ui.RoleStatus)
			case 1:
				box := metertrack.CapacityTrack(contextCapacityTrackHeight, pv.tokens, func() s.Color {
					return metertrack.EmptyColor(*pv.tokens.Get(), false)
				})
				box.Children(func() {
					paintutil.MeterSemantics(func() paintutil.MeterReading {
						_ = pv.c.Locale()
						return paintutil.MeterReading{
							Known: true,
							Min:   0,
							Max:   planMemo.Get().plan.Denominator,
							Value: 0,
							Label: meterLabelFn(),
						}
					})
				})
			default:
				trackData := readers.MemoFunc(func() *metertrack.Data {
					ps := planMemo.Get()
					return &metertrack.Data{
						Items:       ps.plan.Items,
						Colors:      ps.colors,
						Denominator: ps.plan.Denominator,
						Used:        pv.readSnap().Used.Amount,
						Limit:       ps.plan.Denominator,
						Label:       meterLabelFn(),
						Keyboard:    false,
						Saturate:    true,
					}
				}, metertrack.SameData)
				targetIdxMemo := readers.MemoFunc(func() *compactionTargetIndex {
					targets := pv.readComp().Targets
					snapshot := buildCompactionTargetIndex(planMemo.Get().plan.Items, targets)
					snapshot.hasTargets = len(targets) > 0
					return &snapshot
				}, sameCompactionTargetIndex)
				runningMemo := ui.NewMemo(func() bool { return pv.readComp().Phase == ContextCompactionRunning })
				// The decoration changes independently of the pulse clock, including
				// successive target changes delivered at the same frame time.
				var epoch time.Time
				decoration := readers.VersionMemo(func() bool {
					targetIdxMemo.Get()
					pv.compCtrl.phaseAtRead()
					now := pv.c.Now()
					if !now.After(epoch) {
						now = epoch.Add(time.Nanosecond)
					}
					epoch = now
					return true
				})
				track := metertrack.Mount(pv.c, popAlive, trackData, pv.ic, activeIdxMemo, pv.tokens, pv.avail, metertrack.Config{
					Height:             contextCapacityTrackHeight,
					Gap:                1.5,
					DimFade:            .45,
					TransitionDuration: trackDur,
					Unavailable:        pv.popoverUnavailable,
					DecorateActive:     runningMemo,
					DecorateEpoch:      func() time.Time { decoration.Get(); return epoch },
					Decorate: func(p *ui.Painter, fp *mount.FramePacer, box ui.Rect, item metercore.TrackItem, color s.Color, still bool) {
						if !runningMemo.Peek() || item.Key.Kind == metercore.ItemFree || item.Key.Kind == metercore.ItemReserve {
							fp.Cancel()
							return
						}
						if ix := targetIdxMemo.Peek(); ix.hasTargets {
							amount := ix.amountFor(item)
							if amount == 0 {
								fp.Cancel()
								return
							}
							box.W *= float32(amount / item.Value)
						}
						tok := paintutil.PainterTokens(p.Theme(), pv.tokens.Peek())
						surf := paintutil.PainterColor(p, tok, tok.Surface.Base)
						outline := paintutil.PainterColor(p, tok, tok.Border.Strong)
						paintCompactionStrip(p, fp, pv.ambientPace.Peek(), box, color, surf, outline, pv.compCtrl.phaseAtPeek(), still)
					},
				})
				track.Style(paintutil.TrackStyle(pv.tokens, contextCapacityTrackHeight, func() s.Color {
					return metertrack.EmptyColor(*pv.tokens.Get(), true)
				}))
			}
		})
	})
}

func (pv *capacityPopoverView) rowHeight() float32 {
	return max(24, pv.tokens.Get().Typography.Caption*theme.LineHeightCaption+4)
}

func (pv *capacityPopoverView) mountDetailRows(inputs ui.Reader[*ContextSnapshot], planMemo ui.Reader[*capacityPlanSnap], activeIdxMemo ui.Reader[int]) {
	ui.Show(func() bool {
		return pv.st.Expanded() && planMemo.Get().plan.HasDetails
	}, func() {
		divider.Divider(divider.Options{Decorative: true})
		hasRead := pv.o.Read != nil
		rows := readers.MemoFunc(func() *capacityDetailRows {
			plan := planMemo.Get().plan
			v := inputs.Get()
			tok := pv.tokens.Get()
			n := len(plan.CatRows) + 2
			out := capacityDetailRows{keys: make([]string, 0, n), byKey: make(map[string]capacityDetailRow, n)}
			for _, r := range plan.CatRows {
				if r.SourceIndex < 0 || r.SourceIndex >= len(v.Categories) {
					continue
				}
				cat := v.Categories[r.SourceIndex]
				clickable := r.Addressable && cat.Readable && hasRead
				k := metertrack.ItemKeyString(r.Key)
				if clickable {
					// Only read actions need a new input owner on a version change.
					k = "read-" + strconv.FormatUint(pv.st.refGen(), 10) + "-" + k
				}
				out.keys = append(out.keys, k)
				out.byKey[k] = capacityDetailRow{
					key: r.Key, index: r.TrackIndex, label: cat.Name, amount: r.Amount, share: r.Share, quality: cat.Value.Quality,
					color: contextCapacityCategoryColor(*tok, r.SourceIndex, cat), clickable: clickable,
				}
			}
			separate := len(out.keys) > 0
			for _, b := range [...]metercore.CapacityBudgetRow{plan.BufRow, plan.RemRow} {
				if !b.Present {
					continue
				}
				k := metertrack.ItemKeyString(b.Key)
				color := metertrack.EmptyColor(*tok, false)
				if b.IsReserve {
					color = tok.Text.Tertiary
				}
				out.keys = append(out.keys, k)
				out.byKey[k] = capacityDetailRow{key: b.Key, index: b.TrackIndex, label: b.Label, amount: b.Amount, share: b.Share, color: color, divider: separate}
				separate = false
			}
			return &out
		}, sameCapacityDetailRows)

		ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(func() s.Length { return s.Px(pv.rowHeight()) }), s.Shrink(1), s.PaddingEnd(theme.SpaceTight), s.Gap(2)).Children(func() {
			metertrack.ForRows(func() []string { return rows.Get().keys }, func(k string) {
				entry := readers.MemoFunc(func() *capacityDetailRow {
					r := rows.Get().byKey[k]
					return &r
				}, func(a, b *capacityDetailRow) bool { return *a == *b })
				initial := entry.Peek()
				key := initial.key
				category := key.Kind == metercore.ItemCategory
				if !category {
					ui.Show(func() bool { return entry.Get().divider }, func() {
						divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Margin(3, 0))
					})
				}
				rowAlive := true
				ui.OnCleanup(func() {
					rowAlive = false
					pv.ic.SetHovered(key, false)
					if initial.clickable {
						pv.ic.SetFocused(key, false)
					}
				})
				var row ui.Element
				var hover, focus *ui.Signal[bool]
				if initial.clickable {
					hover, focus = ui.NewSignal(false).OwnedWrite(), ui.NewSignal(false).OwnedWrite()
					pub := pv.st.publishedPeek()
					mountedRefGen := pub.refGen
					target := ContextRead{Ref: pub.snap.Ref, Category: key.ID}
					row = mountContextCategoryReadButton(
						&rowAlive, pv.st, mountedRefGen, target, func() string {
							e := entry.Get()
							return metercore.CategoryReadLabel(e.label, e.amount, e.quality, e.share)
						}, pv.o.Read, pv.tokens, pv.popoverUnavailable,
						func(in bool) {
							if rowAlive {
								focus.Set(in)
								pv.ic.SetFocused(key, in)
							}
							if pv.onReadFocus != nil {
								pv.onReadFocus(in)
							}
						}, pv.restoreTriggerFocus,
					)
				} else {
					row = ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(24), paintutil.ControlRadius(pv.tokens))
					if key.Kind == metercore.ItemFree {
						pv.compCtrl.attachReceiptSemantics(pv.c, row)
					}
				}
				row.OnHover(func(in bool) {
					if !rowAlive {
						return
					}
					if hover != nil {
						hover.Set(in)
					}
					pv.ic.SetHovered(key, in)
				})
				fade := metertrack.WatchRowFade(&rowAlive, pv.avail.DisabledNow, func() metertrack.RowHighlight {
					if idx := entry.Get().index; idx >= 0 {
						return metertrack.TrackHighlight(idx, activeIdxMemo.Get(), pv.avail.Instant.Get())
					}
					active := initial.clickable && !pv.avail.Disabled.Get() && (hover.Get() || focus.Get())
					return metertrack.RowHighlight{Active: active, Instant: true}
				})
				row.Children(func() {
					fade.Background(pv.tokens)
					ui.Row().Style(
						s.Width(s.Fill), s.MinWidth(0), s.Padding(2, 6), s.Gap(7), s.Align(s.Center), s.ZIndex(1),
					).Children(func() {
						mark := metertrack.LegendMark(key, func() s.Color { return entry.Get().color }, pv.tokens)
						mark.Style(ui.LiveOpacity(func() float32 { return fade.MarkOpacity() })).AccessHidden(true)
						name := ui.Text(func() string { return entry.Get().label }).Style(
							s.Grow(1), s.MinWidth(0), s.SingleLine(true), paintutil.CaptionSize(pv.tokens),
						).AccessHidden(initial.clickable)
						amount := ui.Text(func() string { return entry.Get().amount }).Style(
							s.Width(52), s.MinWidth(0), s.NoShrink(true), s.SingleLine(true), s.FontFeatures("tnum"), s.TextAlign(s.End), paintutil.Caption(pv.tokens),
						).AccessHidden(initial.clickable)
						share := ui.Text(func() string { return entry.Get().share }).Style(
							s.Width(44), s.MinWidth(0), s.NoShrink(true), s.SingleLine(true), s.FontFeatures("tnum"), s.TextAlign(s.End),
						).AccessHidden(initial.clickable)
						if category {
							name.Style(paintutil.PrimaryText(pv.tokens))
							amount.Tooltip(func() string {
								e := entry.Get()
								if e.quality != "" && !strings.Contains(e.amount, e.quality) {
									return e.amount + " · " + e.quality
								}
								return ""
							})
							share.Style(s.FontWeight(s.Medium), paintutil.PrimaryText(pv.tokens), s.FontSize(func() float32 { return pv.tokens.Get().Typography.Caption - .5 }))
						} else {
							name.Style(paintutil.TertiaryText(pv.tokens))
							share.Style(paintutil.Caption(pv.tokens))
						}
					})
				})
			})

			ui.Text(func() string { return pv.readSnap().Detail }).Style(
				s.Padding(4, 0, 0, 0),
				paintutil.MicroCaption(pv.tokens),
			).Selectable().Hidden(func() bool { return pv.readSnap().Detail == "" })
		})
	})
}

func (pv *capacityPopoverView) mountFooterActions(popAlive *bool, planMemo ui.Reader[*capacityPlanSnap]) {
	hasRead := pv.o.Read != nil
	hasCompact := pv.o.OnCompact != nil
	canReadFullMemo := ui.NewMemo(func() bool {
		return hasRead && pv.readSnap().Readable
	})
	expSig := pv.st.ensureExpandedSig()

	ui.Show(func() bool {
		return planMemo.Get().plan.HasDetails || canReadFullMemo.Get() || hasCompact
	}, func() {
		divider.Divider(divider.Options{Decorative: true})
		ui.Row().Ref(&pv.footer).Style(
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
							loc := i18n.ResolveLocaleIn(pv.c)
							if pv.st.Expanded() {
								return i18n.TextFor(loc, "capacityCollapseDetails", nil)
							}
							return i18n.TextFor(loc, "capacityExpandDetails", nil)
						}
						tb := button.IconButton(toggleLabelFn, icons.List(), button.Style{
							Variant:  button.Quiet,
							Size:     button.Small,
							Selected: expSig.Get,
						}).Expanded(expSig.Get)
						mount.BindGuardedClick(tb, func() bool {
							return *popAlive && !pv.popoverUnavailable()
						}, func() {
							pv.st.SetExpanded(!expSig.Peek())
						})
					})

					if hasRead {
						ui.Show(canReadFullMemo, func() {
							mount.KeyedUint64(func() uint64 { return pv.st.refGen() }, func(mountedRefGen uint64) {
								ref := pv.st.publishedPeek().snap.Ref
								mountContextFullReadButton(
									pv.c, popAlive, pv.st, mountedRefGen, ref, pv.o.Read, pv.tokens,
									pv.avail.Disabled, pv.popoverUnavailable, pv.onReadFocus, pv.restoreTriggerFocus,
								)
							})
						})
					}
				})
			})

			if hasCompact {
				cb := pv.compCtrl.mountActionButton(pv.c, pv.o.CompactDisabled, pv.tokens).Style(
					s.MarginStart(s.AutoMargin),
				).Tooltip(func() string {
					comp := pv.readComp()
					if comp.Phase == ContextCompactionFailed && comp.Detail != "" {
						return contextWindowReceiptText(pv.c, comp)
					}
					return ""
				})
				cbGate := overlay.TrackAvailability(cb, pv.avail.Disabled, nil)
				ui.OnCleanup(func() {
					if pv.capBtnVisibleSig.Peek() {
						pv.capBtnVisibleSig.Set(false)
					}
				})
				ui.Watch(func() bool { return cbGate.Get().InView }, func(vis, _ bool) {
					if *popAlive && *pv.alive && pv.capBtnVisibleSig.Peek() != vis {
						pv.capBtnVisibleSig.Set(vis)
					}
				})
				metertrack.BindAction(cb, popAlive, metertrack.ActionOptions{
					Unavailable: pv.popoverUnavailable,
					Token: func() uint64 {
						pub := pv.st.publishedPeek()
						if pub.snap.Compaction.Phase == ContextCompactionRunning || readers.PeekBool(pv.o.CompactDisabled) {
							return 0
						}
						return pub.compactGen + 1
					},
				}, func() {
					pub := pv.st.publishedPeek()
					if pub.snap.Compaction.Phase == ContextCompactionRunning || readers.PeekBool(pv.o.CompactDisabled) {
						return
					}
					pv.st.SetOpen(false)
					if pv.popoverOpenSig.Peek() {
						pv.popoverOpenSig.Set(false)
					}
					pv.o.OnCompact()
				})
			}
		})
	})
}
