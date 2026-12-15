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
	readSnap func() *ContextSnapshot,
	planMemo ui.Reader[*contextUsagePlanResult],
	catOpenSig *ui.Signal[bool],
	cardOpenMemo ui.Reader[bool],
	ic *inspectionController,
	activeIdxMemo ui.Reader[int],
	activeKeyMemo ui.Reader[*activeItemKey],
	tokens ui.Reader[*theme.Tokens],
	avail hostAvailability,
) {
	ui.Show(func() bool { return len(readSnap().Categories) > 0 }, func() {
		group := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(0),
		)
		groupInView := group.InView(ui.InViewOptions{})
		catInstant := readers.Pair[bool]{
			Read:   func() bool { return avail.instant.Get() || !groupInView.Get() },
			Sample: func() bool { return avail.instant.Peek() || !groupInView.Peek() },
		}

		initProg := float32(0)
		if catOpenSig.Peek() {
			initProg = 1
		}
		progressAnim := ui.NewAnimated(initProg, windowCategoriesOpenAnim)
		ui.OnCleanup(progressAnim.Stop)

		progInit := false
		readers.WatchUint64(func() uint64 {
			var bits uint64
			if catOpenSig.Get() {
				bits |= 1 << 0
			}
			if catInstant.Get() {
				bits |= 1 << 1
			}
			return bits
		}, func(bits, _ uint64) {
			if !*alive {
				return
			}
			target := float32(0)
			if bits&(1<<0) != 0 {
				target = 1
			}
			instant := bits&(1<<1) != 0 || avail.unavailable()
			if !progInit || instant {
				progInit = true
				paintutil.Snap(progressAnim, target)
				return
			}
			if progressAnim.Target() != target || (ui.Untrack(progressAnim.Settled) && progressAnim.Peek() != target) {
				progressAnim.Animate(target, windowCategoriesOpenAnim)
			}
		})

		group.Children(func() {
			trigPressed := ui.NewSignal(false).OwnedWrite()
			winHidden := c.WindowHidden()
			trigger := ui.ButtonBase().Role(ui.RoleDisclosure).
				Label(i18n.Live(c, "windowCategories")).
				Expanded(catOpenSig.Get).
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
				dis := avail.disabled.Get()
				hid := winHidden.Get()
				return dis || hid
			}, func(unavail, _ bool) {
				if *alive && unavail && trigPressed.Peek() {
					trigPressed.Set(false)
				}
			})

			bindMeterAction(trigger, alive, meterActionOpts{
				unavailable: avail.inputUnavailable,
				pressed: func(on bool) {
					if *alive && trigPressed.Peek() != on {
						trigPressed.Set(on)
					}
				},
			}, func() {
				catOpenSig.Set(!catOpenSig.Peek())
			})

			trigger.Children(func() {
				ui.Row().Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Wrap(true),
					s.Gap(theme.SpaceInline),
					s.Justify(s.SpaceBetween),
				).Children(func() {
					mountContextWindowCategoryCaption(c, readSnap, planMemo, activeKeyMemo, tokens)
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
				AccessHidden(func() bool { return !catOpenSig.Get() }).
				Hidden(func() bool { return !catOpenSig.Get() && progressAnim.Get() == 0 })

			// Return focus to the categories trigger when folded while focus is inside the list.
			mount.RestoreDisclosureFocus(catOpenSig, clip, trigger, readers.Func[bool](func() bool {
				return avail.unavailable() || !cardOpenMemo.Peek()
			}))
			clip.Disabled(func() bool { return !catOpenSig.Get() })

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
					legend := usageLegendView{
						ic:      ic,
						active:  activeIdxMemo,
						tokens:  tokens,
						avail:   avail,
						instant: catInstant,
					}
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
			mountContextWindowCategoryCaption(c, readSnap, planMemo, activeKeyMemo, tokens)
		})
	})
}

func mountContextWindowCategoryCaption(
	c *ui.Context,
	readSnap func() *ContextSnapshot,
	planMemo ui.Reader[*contextUsagePlanResult],
	activeKeyMemo ui.Reader[*activeItemKey],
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
		th := readSnap().Threshold
		if !metercore.ThresholdValid(th) {
			return ""
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowThreshold", map[string]any{"percent": metercore.FormatThresholdPercent(th)})
	}).Style(
		s.Grow(1),
		s.MinWidth(0),
		s.TextAlign(s.End),
		paintutil.Caption(tokens),
	).Hidden(func() bool { return !metercore.ThresholdValid(readSnap().Threshold) })
}
