package contextmeter

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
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
	ic *metertrack.InspectionController,
	activeIdxMemo ui.Reader[int],
	activeKeyMemo ui.Reader[*activeItemKey],
	tokens ui.Reader[*theme.Tokens],
	avail metertrack.HostAvailability,
) {
	ui.Show(func() bool { return len(readSnap().Categories) > 0 }, func() {
		group := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(0),
		)
		groupInView := group.InView(ui.InViewOptions{})
		catInstant := readers.Pair[bool]{
			Read:   func() bool { return avail.Instant.Get() || !groupInView.Get() },
			Sample: func() bool { return avail.Instant.Peek() || !groupInView.Peek() },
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
			instant := bits&(1<<1) != 0 || avail.Unavailable()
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
					s.Direction(s.Vertical),
					s.Align(s.Stretch),
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MinHeight(24),
					s.Padding(3, 0),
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
			rtl := mount.WatchRTL(c, trigger)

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
				dis := avail.Disabled.Get()
				hid := winHidden.Get()
				return dis || hid
			}, func(unavail, _ bool) {
				if *alive && unavail && trigPressed.Peek() {
					trigPressed.Set(false)
				}
			})

			metertrack.BindAction(trigger, alive, metertrack.ActionOptions{
				Unavailable: avail.InputUnavailable,
				Pressed: func(on bool) {
					if *alive && trigPressed.Peek() != on {
						trigPressed.Set(on)
					}
				},
			}, func() {
				catOpenSig.Set(!catOpenSig.Peek())
			})

			trigger.Children(func() {
				mountContextWindowInfoBlock(c, readSnap, planMemo, activeKeyMemo, tokens, trigger, func() {
					ui.Icon(func() *ui.SVG {
						if rtl.Get() {
							return icons.ChevronLeft()
						}
						return icons.ChevronRight()
					}).Style(
						s.Width(theme.IconSmall),
						s.Height(theme.IconSmall),
						s.NoShrink(true),
						paintutil.TertiaryText(tokens),
						ui.LivePose(func() s.Transform {
							deg := 90 * progressAnim.Get()
							if rtl.Get() {
								deg = -deg
							}
							return s.Transform{Rotate: deg}
						}),
					).AccessHidden(true)
				})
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
				return avail.Unavailable() || !cardOpenMemo.Peek()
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
					legend := metertrack.LegendView{
						Inspection:   ic,
						Active:       activeIdxMemo,
						Tokens:       tokens,
						Availability: avail,
						Instant:      catInstant,
					}
					legend.Mount(metertrack.WindowLegend, func() metertrack.LegendRows {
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
		mountContextWindowInfoBlock(c, readSnap, planMemo, activeKeyMemo, tokens, ui.Element{}, nil)
	})
}

type windowCaption struct {
	full   string
	lead   string
	amount string
}

func mountContextWindowInfoBlock(
	c *ui.Context,
	readSnap func() *ContextSnapshot,
	planMemo ui.Reader[*contextUsagePlanResult],
	activeKeyMemo ui.Reader[*activeItemKey],
	tokens ui.Reader[*theme.Tokens],
	trigger ui.Element,
	trailing func(),
) {
	lineHeight := func() float32 { return tokens.Get().Typography.Caption * theme.LineHeightCompact }
	captionStyle := s.Of(
		s.FontFeatures("tnum"),
		s.FixedLineHeight(lineHeight),
		paintutil.Caption(tokens),
	)
	textStyle := s.Of(captionStyle, s.SingleLine(true))
	rowStyle := s.Of(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(theme.SpaceInline),
	)
	threshold := ui.NewMemo(func() string {
		th := readSnap().Threshold
		if !metercore.ThresholdValid(th) {
			return ""
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowThreshold", map[string]any{"percent": metercore.FormatThresholdPercent(th)})
	})
	var curCap windowCaption
	var hasCap bool
	capVer := readers.VersionMemo(func() bool {
		loc := i18n.ResolveLocaleIn(c)
		snap := readSnap()
		res := planMemo.Get()
		var next windowCaption
		var matched bool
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
				amt := metercore.FormatContextUsageAmount(value)
				next = windowCaption{
					full:   metercore.JoinNonEmpty(" · ", item.Label, amt),
					lead:   item.Label,
					amount: amt,
				}
				matched = true
				break
			}
		}
		if !matched {
			idle := i18n.TextFor(loc, "windowCellUnknown", nil)
			if winCore := toCoreAmount(snap.Window); metercore.AmountValid(winCore) && winCore.Amount > 0 {
				idle = i18n.TextFor(loc, "windowCell", map[string]any{
					"amount": metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: winCore.Amount / metercore.WindowCells}),
				})
			}
			next = windowCaption{full: idle, lead: idle}
		}
		if !hasCap || next != curCap {
			curCap = next
			hasCap = true
			return true
		}
		return false
	})
	readCap := func() windowCaption { capVer.Get(); return curCap }

	// A disclosure exposes its own description instead of its child text.
	if trigger.Valid() {
		trigger.Description(func() string { return metercore.JoinNonEmpty(" · ", threshold.Get(), readCap().full) })
	}

	mountCaption := func(grow bool) {
		widthAttr := s.Width(s.Fill)
		if grow {
			widthAttr = s.Grow(1)
		}
		ui.Row().Role(ui.RoleText).Label(func() string { return readCap().full }).Style(
			widthAttr,
			s.MinWidth(0),
			s.MinHeight(func() s.Length { return s.Px(lineHeight()) }),
			s.Align(s.Center),
			s.Gap(theme.SpaceMicro),
			s.Overflow(s.ClipX),
		).Children(func() {
			ui.Text(func() string { return readCap().lead }).Style(
				s.MinWidth(0),
				s.Shrink(1),
				textStyle,
			).Hidden(func() bool { return readCap().lead == "" }).AccessHidden(true)

			ui.Box().Style(
				s.Width(2),
				s.Height(2),
				s.Radius(theme.RadiusPill),
				s.NoShrink(true),
				s.Background(func() s.Color { return tokens.Get().Text.Tertiary }),
			).Hidden(func() bool {
				cap := readCap()
				return cap.lead == "" || cap.amount == ""
			}).AccessHidden(true)

			ui.Text(func() string { return readCap().amount }).Style(
				s.MinWidth(0),
				s.MaxWidth(s.Fill),
				s.NoShrink(true),
				textStyle,
			).Hidden(func() bool { return readCap().amount == "" }).AccessHidden(true)
		})
	}

	ui.Show(func() bool { return threshold.Get() != "" }, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Row().Style(rowStyle).Children(func() {
				ui.Text(threshold.Get).Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), captionStyle)
				if trailing != nil {
					trailing()
				}
			})
			mountCaption(false)
		})
	}, func() {
		ui.Row().Style(rowStyle).Children(func() {
			mountCaption(true)
			if trailing != nil {
				trailing()
			}
		})
	})
}
