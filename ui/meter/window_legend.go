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
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	windowCategoriesOpenAnim = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}
	windowCategoriesColorTr  = motion.ColorTransition(theme.DurationFast)
)

func mountContextWindowCategories(
	c *ui.Context,
	alive *bool,
	probe *hostProbe,
	readSnap func() ContextSnapshot,
	readThreshold func() float64,
	planMemo ui.Reader[contextUsagePlanResult],
	catExpReader ui.Reader[*ui.Signal[bool]],
	catExpVersioned ui.Reader[mount.Owner[*ui.Signal[bool]]],
	cardOpenMemo ui.Reader[bool],
	ic *inspectionController,
	activeIdxMemo ui.Reader[int],
	activeKeyMemo ui.Reader[struct {
		key metercore.ItemKey
		ok  bool
	}],
	tokens ui.Reader[*theme.Tokens],
	syncUnavailable func() bool,
	instantMemo ui.Reader[bool],
) {
	hasCatsMemo := ui.NewMemo(func() bool { return len(readSnap().Categories) > 0 })

	ui.Show(hasCatsMemo, func() {
		group := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(0),
		)
		groupInView := group.InView(ui.InViewOptions{})
		catInstant := readers.Pair[bool]{
			Read:   func() bool { return instantMemo.Get() || !groupInView.Get() },
			Sample: func() bool { return instantMemo.Peek() || !groupInView.Peek() },
		}

		catOpenMemo := ui.NewMemo(func() bool {
			sig := catExpReader.Get()
			return sig == nil || sig.Get()
		})

		initProg := float32(0)
		if ui.Untrack(catOpenMemo.Get) {
			initProg = 1
		}
		progressAnim := ui.NewAnimated(initProg, windowCategoriesOpenAnim)
		curProgTarget := initProg
		catDisWatcher := newSyncDisableWatcher(probe, alive, func() bool {
			return !ui.Untrack(progressAnim.Settled)
		}, func() {
			paintutil.Snap(progressAnim, curProgTarget)
		})
		ui.OnCleanup(progressAnim.Stop)

		type progIn struct {
			open    bool
			instant bool
		}
		progInit := false
		readers.WatchSnapshot(func() progIn {
			return progIn{open: catOpenMemo.Get(), instant: catInstant.Get()}
		}, func(in, _ progIn) {
			if !*alive {
				return
			}
			target := float32(0)
			if in.open {
				target = 1
			}
			curProgTarget = target
			instant := in.instant || syncUnavailable()
			if !progInit || instant {
				progInit = true
				paintutil.Snap(progressAnim, target)
				return
			}
			if progressAnim.Target() != target || (ui.Untrack(progressAnim.Settled) && progressAnim.Peek() != target) {
				progressAnim.Animate(target, windowCategoriesOpenAnim)
				catDisWatcher.Start()
			}
		})

		group.Children(func() {
			trigPressed := ui.NewSignal(false).OwnedWrite()
			winHidden := c.WindowHidden()
			trigger := ui.ButtonBase().Role(ui.RoleDisclosure).
				Label(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowCategories", nil) }).
				Expanded(catOpenMemo.Get).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MinHeight(24),
					s.Padding(3, 0),
					s.Gap(theme.SpaceInline),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						bg := s.Transparent
						if trigPressed.Get() {
							bg = tok.Action.GhostPressed
						}
						attrs := []s.Attr{
							s.Radius(tok.Radius.Control),
							s.Background(bg),
							s.Hover(s.Background(tok.Action.GhostHover)),
						}
						if !catInstant.Get() {
							attrs = append(attrs, ui.Animate(windowCategoriesColorTr))
						}
						return s.Of(attrs...)
					}),
				)

			trigger.OnHover(func(in bool) {
				if !in && *alive && trigPressed.Peek() {
					trigPressed.Set(false)
				}
			})
			trigger.OnFocus(func(in bool) {
				if !in && *alive && trigPressed.Peek() {
					trigPressed.Set(false)
				}
			})
			ui.Watch(func() bool {
				dis := probe != nil && probe.Disabled().Get()
				hid := winHidden.Get()
				return dis || hid
			}, func(unavail, _ bool) {
				if *alive && unavail && trigPressed.Peek() {
					trigPressed.Set(false)
				}
			})

			mount.BindOwnerClick(trigger, alive, catExpVersioned,
				func(sig *ui.Signal[bool]) bool { return sig != nil },
				func(sig *ui.Signal[bool]) {
					sig.Set(!sig.Peek())
				},
				mount.ClickOptions{Unavailable: syncUnavailable,
					Pressed: func(on bool) {
						if *alive && trigPressed.Peek() != on {
							trigPressed.Set(on)
						}
					}},
			)

			trigger.Children(func() {
				ui.Row().Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Wrap(true),
					s.Gap(theme.SpaceInline),
					s.Justify(s.SpaceBetween),
				).Children(func() {
					mountContextWindowCategoryCaption(c, readSnap, readThreshold, planMemo, activeKeyMemo, tokens)
				})
				ui.Icon(icons.ChevronRight()).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					paintutil.TertiaryText(tokens),
					ui.LivePose(func() s.Transform {
						return s.Transform{Rotate: 90 * progressAnim.Get()}
					}),
				).AccessHidden(true)
			})

			clip := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Overflow(s.ClipY),
			).DimDisabled(false).
				AccessHidden(func() bool { return !catOpenMemo.Get() }).
				Hidden(func() bool { return !catOpenMemo.Get() && progressAnim.Get() == 0 })

			// Return focus to the categories trigger when folded while focus is inside the list.
			var hadFocusInList bool
			ui.Watch(func() [2]bool {
				return [2]bool{!catOpenMemo.Get(), clip.FocusWithin()}
			}, func(next, prev [2]bool) {
				closed, inList := next[0], next[1]
				wasClosed := prev[0]
				if !closed {
					hadFocusInList = inList
					return
				}
				if !wasClosed && (inList || hadFocusInList) {
					hadFocusInList = false
					if *alive && trigger.Valid() && !syncUnavailable() && ui.Untrack(cardOpenMemo.Get) {
						trigger.Focus()
					}
				}
			})
			clip.Disabled(func() bool { return !catOpenMemo.Get() })

			var inner ui.Element
			clip.Children(func() {
				inner = ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.NoShrink(true),
					s.Padding(theme.SpaceInline, 0, 0),
					ui.LiveOpacity(func() float32 { return .7 + .3*progressAnim.Get() }),
				)
				inner.Children(func() {
					legend := usageLegendView{probe, ic, activeIdxMemo, tokens, syncUnavailable, catInstant}
					legend.mount(windowLegend, func() legendRows {
						res := planMemo.Get()
						return contextLegendRows(res.plan.Rows, res.rowCols, true)
					})
				})
			})
			innerSize := inner.Size()
			clip.Style(s.Height(func() s.Length {
				p := progressAnim.Get()
				if p >= 1 {
					return s.Auto
				}
				return s.Px(p * innerSize.Get().Height)
			}))
		})
	}, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Wrap(true),
			s.Gap(theme.SpaceInline),
			s.Justify(s.SpaceBetween),
		).Children(func() {
			mountContextWindowCategoryCaption(c, readSnap, readThreshold, planMemo, activeKeyMemo, tokens)
		})
	})
}

func mountContextWindowCategoryCaption(
	c *ui.Context,
	readSnap func() ContextSnapshot,
	readThreshold func() float64,
	planMemo ui.Reader[contextUsagePlanResult],
	activeKeyMemo ui.Reader[struct {
		key metercore.ItemKey
		ok  bool
	}],
	tokens ui.Reader[*theme.Tokens],
) {
	captionFn := func() string {
		loc := i18n.ResolveLocaleIn(c)
		snap := readSnap()
		res := planMemo.Get()
		label := i18n.TextFor(loc, "windowCellUnknown", nil)
		winCore := toCoreAmount(snap.Window)
		if metercore.AmountValid(winCore) && winCore.Amount > 0 {
			label = i18n.TextFor(loc, "windowCell", map[string]any{
				"amount": metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: winCore.Amount / metercore.WindowCells}),
			})
		}
		if act := activeKeyMemo.Get(); act.ok {
			for _, item := range res.plan.Items {
				if item.Key != act.key {
					continue
				}
				value := toCoreAmount(snap.Used)
				for _, row := range res.plan.Rows {
					if row.Key == item.Key {
						value = row.Value
						break
					}
				}
				label = item.Label + " · " + metercore.FormatContextUsageAmount(value)
				break
			}
		}
		return label
	}

	ui.Text(captionFn).Style(
		s.MinWidth(0),
		paintutil.Caption(tokens),
	)

	ui.Text(func() string {
		th := readThreshold()
		if !metercore.ThresholdValid(th) {
			return ""
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowThreshold", map[string]any{"percent": metercore.FormatThresholdPercent(th)})
	}).Style(
		s.Grow(1),
		s.MinWidth(0),
		s.TextAlign(s.End),
		paintutil.Caption(tokens),
	).Hidden(func() bool { return !metercore.ThresholdValid(readThreshold()) })
}
