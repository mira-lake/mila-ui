package meter

import (
	"maps"
	"math"
	"slices"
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
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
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

type capacityAnchorBinding struct {
	st *ContextCapacityState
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
	avail := observeAvailability(root)

	ratioMemo := ui.NewMemoFunc(func() *ratioState {
		r, k := contextPercentRatio(*readSnap())
		rs := ratioState{ratio: r, known: k}
		return &rs
	}, func(a, b *ratioState) bool { return *a == *b })

	labelMemo := ui.NewMemo(func() string {
		rk := ratioMemo.Get()
		pct := contextPercentText(c, *readSnap(), rk.ratio, rk.known)
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "capacityTrigger", map[string]any{"percent": pct})
	})

	ic := newInspectionController()
	capBtnVisibleSig := ui.NewSignal(false).OwnedWrite()
	compCtrl := newCompactionController(c, st, avail.instant, capBtnVisibleSig)

	initOpen := st.ensureOpenSig().Peek()
	popoverOpenSig := ui.NewSignal(initOpen).OwnedWrite()
	popoverMountedSig := ui.NewSignal(initOpen).OwnedWrite()
	var (
		popoverInputBlocked bool
		readBtnFocused      bool
		triggerBtn          ui.Element
	)

	mount.Bind(capacityAnchorBinding{st: st}, func(b capacityAnchorBinding) {
		b.st.setAnchorFocused(false)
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
		if avail.disabled.Get() {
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
			if triggerBtn.Valid() && !avail.unavailable() {
				triggerBtn.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		refWatchInit = true
	})

	popoverUnavailable := func() bool {
		return avail.inputUnavailable() || popoverInputBlocked
	}
	restoreTriggerFocus := func() {
		if alive && triggerBtn.Valid() && !avail.inputUnavailable() {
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
					if popoverOpenSig.Get() && !avail.disabled.Get() {
						attrs = append(attrs, s.Background(tok.Surface.Pressed))
					}
					return s.Of(attrs...)
				}),
			)
			pv.mountPreview(triggerBtn, labelMemo.Get)
		} else {
			triggerBtn.Style(s.Dynamic(func() s.Attr {
				if popoverOpenSig.Get() && !avail.disabled.Get() {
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
			return alive && !avail.inputUnavailable()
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

		ui.Show(popoverMountedSig, func() {
			paintutil.InertOwner().Disabled(avail.disabled.Get).Children(func() {
				surface.PopoverWith(triggerBtn, popoverOpenSig, surface.PopoverOptions{
					Placement: o.Placement,
					Width:     contextCapacityPopoverWidth,
					Padding:   14,
					Gap:       10,
					Configure: func(panel ui.Element) {
						// Capture-phase cross-tree verification: reject floating popover input
						// synchronously if the anchor/host became disabled with zero intermediate frames.
						panel.ObserveInput(func(ev ui.InputEvent) {
							if !alive {
								return
							}
							switch ev.Kind {
							case ui.InputPointerDown, ui.InputPointerUp, ui.InputKeyDown:
								if avail.inputUnavailable() {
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
	c                   *ui.Context
	alive               *bool
	st                  *ContextCapacityState
	o                   ContextCapacityOptions
	readSnap            func() *ContextSnapshot
	readComp            func() ContextCompaction
	ratioMemo           ui.Reader[*ratioState]
	ic                  *inspectionController
	compCtrl            *compactionController
	tokens              ui.Reader[*theme.Tokens]
	avail               hostAvailability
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
	show      bool
	isReserve bool
	color     s.Color
	caption   string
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
	return a.ratioText == b.ratioText && sameMeterAmount(a.snap.Used, b.snap.Used) &&
		sameMeterAmount(a.snap.Window, b.snap.Window) && sameMeterAmount(a.snap.Remaining, b.snap.Remaining) &&
		a.snap.CategoriesEstimated == b.snap.CategoriesEstimated && a.snap.CategoriesComparable == b.snap.CategoriesComparable &&
		sameFloat64(a.plan.Denominator, b.plan.Denominator) && a.plan.HasDetails == b.plan.HasDetails &&
		a.plan.BufRow == b.plan.BufRow && a.plan.RemRow == b.plan.RemRow &&
		slices.EqualFunc(a.plan.Items, b.plan.Items, sameTrackItem) &&
		slices.Equal(a.plan.CatRows, b.plan.CatRows) && slices.Equal(a.colors, b.colors)
}

func sameCapacityDetailRows(a, b *capacityDetailRows) bool {
	return slices.Equal(a.keys, b.keys) && maps.Equal(a.byKey, b.byKey)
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

	planMemo := ui.NewMemoFunc(func() *capacityPlanSnap {
		tok := pv.tokens.Get()
		loc := i18n.ResolveLocaleIn(pv.c)
		v := pv.readSnap()
		rk := pv.ratioMemo.Get()
		coreSnap, _ := toCoreSnapshot(*v, nil)
		resLabel := prop.TextOr(pv.o.ReserveLabel, i18n.TextFor(loc, "usageBuffer", nil))
		plan := metercore.PlanContextCapacity(nil, coreSnap, toCoreAmountPtr(v.Buffer), rk.ratio, rk.known, metercore.CapacityLabels{
			Used:      i18n.TextFor(loc, "capacityUsed", nil),
			Available: i18n.TextFor(loc, "capacityAvailable", nil),
			Reserve:   resLabel,
		})
		tone := contextPercentTone(*tok, rk.ratio, rk.known).Mark
		cols := resolveContextItemColors(nil, *tok, v.Categories, plan.Items, tone, true)
		ratioText := capacityAmounts(coreSnap.Used, coreSnap.Window)
		return &capacityPlanSnap{
			snap:      coreSnap,
			plan:      plan,
			colors:    cols,
			ratioText: ratioText,
		}
	}, sameCapacityPlanSnap)

	activeIdxMemo := pv.ic.follow(&popAlive, func() []metercore.TrackItem { return planMemo.Get().plan.Items }, pv.avail.disabled)

	pv.mountHeroHeader(&popAlive, planMemo, activeIdxMemo)
	pv.mountTrackSection(&popAlive, planMemo, activeIdxMemo, 1100*time.Millisecond)
	pv.mountDetailRows(planMemo, activeIdxMemo)
	pv.mountFooterActions(&popAlive, planMemo)
}

func (pv *capacityPopoverView) mountHeroHeader(popAlive *bool, planMemo ui.Reader[*capacityPlanSnap], activeIdxMemo ui.Reader[int]) {
	ui.Row().Style(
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

		heroInspMemo := ui.NewMemoFunc(func() *heroInsp {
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
			caption := item.Label + " · " + item.AmountLabel
			reading := metercore.Amount{Known: true, Amount: item.Value}
			if item.Key.Kind == metercore.ItemUsed {
				reading = ps.snap.Used
			}
			if share := metercore.FormatContextPercent(reading, ps.snap.Window); share != "—" {
				caption += " · " + share
			}
			hi := heroInsp{
				show:      true,
				isReserve: item.Key.Kind == metercore.ItemReserve,
				color:     col,
				caption:   caption,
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
				usageReservePaint(p, r, paintutil.PainterColor(p, tok, tok.Text.Tertiary), paintutil.PainterColor(p, tok, tok.Surface.Subtle), 2)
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

			ui.Text(func() string { return heroInspMemo.Get().caption }).Style(
				s.MinWidth(0),
				s.SingleLine(true),
				s.FontFeatures("tnum"),
				paintutil.MicroCaption(pv.tokens),
			).Hidden(func() bool { return !heroInspMemo.Get().show })
		})

		ui.Text(func() string { return planMemo.Get().ratioText }).Style(
			s.MinWidth(0),
			s.FontFeatures("tnum"),
			s.TextAlign(s.End),
			s.SingleLine(true),
			paintutil.Caption(pv.tokens),
		).Tooltip(func() string { return planMemo.Get().ratioText }).Selectable()
	})
}

func (pv *capacityPopoverView) mountTrackSection(
	popAlive *bool,
	planMemo ui.Reader[*capacityPlanSnap],
	activeIdxMemo ui.Reader[int],
	trackDur time.Duration,
) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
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
				capacityTrack(contextCapacityTrackHeight, pv.tokens, func() s.Color {
					return meterEmptyTrackColor(*pv.tokens.Get(), false)
				}).Role(ui.RoleGroup).Label(i18n.Live(pv.c, "capacityUnknown"))
				ui.Text(i18n.Live(pv.c, "capacityUnknown")).Style(
					paintutil.MicroCaption(pv.tokens),
				).Role(ui.RoleStatus)
			case 1:
				box := capacityTrack(contextCapacityTrackHeight, pv.tokens, func() s.Color {
					return meterEmptyTrackColor(*pv.tokens.Get(), false)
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
				trackData := ui.NewMemoFunc(func() *usageTrackData {
					ps := planMemo.Get()
					return &usageTrackData{
						items:       ps.plan.Items,
						colors:      ps.colors,
						denominator: ps.plan.Denominator,
						used:        pv.readSnap().Used.Amount,
						limit:       ps.plan.Denominator,
						label:       meterLabelFn(),
						keyboard:    false,
						saturate:    true,
					}
				}, sameUsageTrackData)
				targetIdxMemo := ui.NewMemoFunc(func() *compactionTargetIndex {
					snapshot := buildCompactionTargetIndex(planMemo.Get().plan.Items, pv.readComp().Targets)
					return &snapshot
				}, sameCompactionTargetIndex)
				runningMemo := ui.NewMemo(func() bool { return pv.readComp().Phase == ContextCompactionRunning })
				track := mountUsageTrack(pv.c, popAlive, trackData, pv.ic, activeIdxMemo, pv.tokens, pv.avail, usageTrackConfig{
					height:             contextCapacityTrackHeight,
					gap:                1.5,
					dimFade:            .45,
					transitionDuration: trackDur,
					unavailable:        pv.popoverUnavailable,
					decorateActive:     runningMemo,
					decorateEpoch:      pv.compCtrl.phaseAtSig,
					decorate: func(p *ui.Painter, fp *mount.FramePacer, box ui.Rect, item metercore.TrackItem, color s.Color, still bool) {
						if !runningMemo.Peek() || item.Key.Kind == metercore.ItemFree || item.Key.Kind == metercore.ItemReserve {
							fp.Cancel()
							return
						}
						comp := pv.st.publishedPeek().snap.Compaction
						if len(comp.Targets) > 0 {
							amount := targetIdxMemo.Peek().amountFor(item)
							if amount == 0 {
								fp.Cancel()
								return
							}
							box.W *= float32(amount / item.Value)
						}
						tok := paintutil.PainterTokens(p.Theme(), pv.tokens.Peek())
						surf := paintutil.PainterColor(p, tok, tok.Surface.Base)
						outline := paintutil.PainterColor(p, tok, tok.Border.Strong)
						paintCompactionStrip(p, fp, pv.ambientPace.Peek(), box, color, surf, outline, pv.compCtrl.phaseAtSig.Peek(), still)
					},
				})
				track.Style(paintutil.TrackStyle(pv.tokens, contextCapacityTrackHeight, func() s.Color {
					return meterEmptyTrackColor(*pv.tokens.Get(), true)
				}))
			}
		})
	})
}

func (pv *capacityPopoverView) mountDetailRows(planMemo ui.Reader[*capacityPlanSnap], activeIdxMemo ui.Reader[int]) {
	ui.Show(func() bool {
		return pv.st.Expanded() && planMemo.Get().plan.HasDetails
	}, func() {
		divider.Divider(divider.Options{Decorative: true})
		// Re-key category read rows on refGen changes so input from an old snapshot
		// can never reach a newer target, while preserving focus and held press
		// across same-ref category renames and reorders.
		mount.KeyedUint64(func() uint64 { return pv.st.refGen() }, func(mountedRefGen uint64) {
			ref := pv.st.publishedPeek().snap.Ref
			hasRead := pv.o.Read != nil
			rows := ui.NewMemoFunc(func() *capacityDetailRows {
				plan := planMemo.Get().plan
				v := pv.readSnap()
				tok := pv.tokens.Get()
				n := len(plan.CatRows) + 2
				out := capacityDetailRows{keys: make([]string, 0, n), byKey: make(map[string]capacityDetailRow, n)}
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
					k := itemKeyString(b.Key)
					color := meterEmptyTrackColor(*tok, false)
					if b.IsReserve {
						color = tok.Text.Tertiary
					}
					out.keys = append(out.keys, k)
					out.byKey[k] = capacityDetailRow{key: b.Key, index: b.TrackIndex, label: b.Label, amount: b.Amount, share: b.Share, color: color, divider: separate}
					separate = false
				}
				return &out
			}, sameCapacityDetailRows)

			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
				forMeterRows(func() []string { return rows.Get().keys }, func(k string) {
					entry := ui.NewMemoFunc(func() *capacityDetailRow {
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
						target := ContextRead{Ref: ref, Category: key.ID}
						row = mountContextCategoryReadButton(
							&rowAlive, pv.st, mountedRefGen, target, func() string {
								e := entry.Get()
								return metercore.CategoryReadLabel(e.label, e.amount, e.quality, e.share)
							}, pv.o.Read, pv.tokens, pv.popoverUnavailable,
							func(in bool) {
								if rowAlive {
									focus.Set(in)
									if entry.Peek().index >= 0 {
										pv.ic.SetFocused(key, in)
									}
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
						if entry.Peek().index >= 0 {
							pv.ic.SetHovered(key, in)
						}
					})
					fade := watchRowFade(&rowAlive, pv.avail.syncDis, func() rowHighlight {
						if idx := entry.Get().index; idx >= 0 {
							return trackHighlight(idx, activeIdxMemo.Get(), pv.avail.instant.Get())
						}
						active := initial.clickable && !pv.avail.disabled.Get() && (hover.Get() || focus.Get())
						return rowHighlight{active: active, instant: true}
					})
					row.Children(func() {
						fade.background(pv.tokens)
						ui.Row().Style(
							s.Width(s.Fill), s.MinWidth(0), s.Padding(2, 6), s.Gap(7), s.Align(s.Center), s.ZIndex(1),
						).Children(func() {
							mark := legendMark(key, func() s.Color { return entry.Get().color }, pv.tokens)
							mark.Style(ui.LiveOpacity(func() float32 { return fade.markOpacity() })).AccessHidden(true)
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
									pv.avail.disabled, pv.popoverUnavailable, pv.onReadFocus, pv.restoreTriggerFocus,
								)
							})
						})
					}
				})
			})

			if hasCompact {
				compactDisFn := func() bool {
					return !pv.ratioMemo.Get().known || prop.ReadBool(pv.o.CompactDisabled)
				}
				cb := pv.compCtrl.mountActionButton(pv.c, compactDisFn, pv.tokens).Style(
					s.MarginStart(s.AutoMargin),
				).Tooltip(func() string {
					comp := pv.readComp()
					if comp.Phase == ContextCompactionFailed && comp.Detail != "" {
						return contextWindowReceiptText(pv.c, comp)
					}
					return ""
				})
				cbInView := cb.InView(ui.InViewOptions{})
				ui.OnCleanup(func() {
					if pv.capBtnVisibleSig.Peek() {
						pv.capBtnVisibleSig.Set(false)
					}
				})
				ui.Watch(cbInView.Get, func(vis, _ bool) {
					if *popAlive && *pv.alive && pv.capBtnVisibleSig.Peek() != vis {
						pv.capBtnVisibleSig.Set(vis)
					}
				})
				bindMeterAction(cb, popAlive, meterActionOpts{
					unavailable: pv.popoverUnavailable,
					token: func() uint64 {
						pub := pv.st.publishedPeek()
						if pub.snap.Compaction.Phase == ContextCompactionRunning || ui.Untrack(compactDisFn) {
							return 0
						}
						return pub.compactGen + 1
					},
				}, func() {
					pub := pv.st.publishedPeek()
					if pub.snap.Compaction.Phase == ContextCompactionRunning || ui.Untrack(compactDisFn) {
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

// ContextCapacityTrack draws comparable category amounts against the window,
// falling back to observed usage when categories are absent or incomparable.
// Known overage saturates the rail and retains a specific over-window notice;
// unknown/invalid observations keep an empty rail and an unavailable reading.
// Invalid comparable compositions retain CompositionTrack's fallback.
func ContextCapacityTrack(read func() ContextSnapshot) ui.Element {
	c := ui.Current()
	readSnap := snapshotReader(read)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)
	tokens := paintutil.ObserveTheme(root)

	planMemo := ui.NewMemo(func() metercore.CapacityTrackPlan {
		snap := readSnap()
		return metercore.PlanContextCapacityTrack(
			toCoreAmount(snap.Used),
			toCoreAmount(snap.Window),
			len(snap.Categories) > 0 && snap.CategoriesComparable,
		)
	})

	root.Children(func() {
		ui.Show(func() bool { return planMemo.Get().Mode == metercore.CapacityTrackUnknown }, func() {
			capacityTrack(8, tokens, func() s.Color {
				return meterEmptyTrackColor(*tokens.Get(), true)
			}).Role(ui.RoleGroup).Label(i18n.Live(c, "capacityUnknown"))
		}, func() {
			partsMemo := ui.NewMemoFunc(func() *[]status.CompositionPart {
				plan := planMemo.Get()
				tok := tokens.Get()
				snap := readSnap()
				tone := contextPercentTone(*tok, plan.Ratio, plan.Known).Mark
				var parts []status.CompositionPart
				switch plan.Mode {
				case metercore.CapacityTrackOver:
					// This is observed overage, not an invalid category decomposition.
					parts = []status.CompositionPart{{Amount: plan.Total, Color: tone}}
				case metercore.CapacityTrackCategories:
					parts = make([]status.CompositionPart, 0, len(snap.Categories))
					for i, cat := range snap.Categories {
						amount := math.NaN()
						if cat.Value.Known {
							amount = cat.Value.Amount
						}
						parts = append(parts, status.CompositionPart{Amount: amount, Color: contextCapacityCategoryColor(*tok, i, cat)})
					}
				default:
					parts = []status.CompositionPart{{Amount: snap.Used.Amount, Color: tone}}
				}
				return &parts
			}, func(a, b *[]status.CompositionPart) bool {
				return slices.EqualFunc(*a, *b, func(x, y status.CompositionPart) bool {
					return x.Color == y.Color && x.Text == y.Text && sameFloat64(x.Amount, y.Amount)
				})
			})
			status.CompositionTrack(
				func() float64 { return planMemo.Get().Total },
				func() []status.CompositionPart { return *partsMemo.Get() },
				status.CompositionOptions{Fallback: i18n.Live(c, "capacityCompositionUnknown")},
			)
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
