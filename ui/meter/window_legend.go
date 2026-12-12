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

	ui.Show(hasCatsMemo.Get, func() {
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
					s.TextColor(func() s.Color { return tokens.Get().Text.Tertiary }),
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
					mountContextWindowLegend(c, alive, probe, planMemo, ic, activeIdxMemo, tokens, syncUnavailable, catInstant)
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
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
		}),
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
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
		}),
	).Hidden(func() bool { return !metercore.ThresholdValid(readThreshold()) })
}

func mountContextWindowLegend(
	c *ui.Context,
	alive *bool,
	probe *hostProbe,
	planMemo ui.Reader[contextUsagePlanResult],
	ic *inspectionController,
	activeIdxMemo ui.Reader[int],
	tokens ui.Reader[*theme.Tokens],
	syncUnavailable func() bool,
	instantMemo ui.Reader[bool],
) {
	type winLegProj struct {
		keys  []string
		byKey map[string]contextUsageTableEntry
	}
	projMemo := ui.NewMemoFunc(func() winLegProj {
		res := planMemo.Get()
		keys := make([]string, 0, len(res.plan.Rows))
		byKey := make(map[string]contextUsageTableEntry, len(res.plan.Rows))
		for i, row := range res.plan.Rows {
			if row.Key.Kind == metercore.ItemFree || row.Key.Kind == metercore.ItemReserve {
				continue
			}
			k := itemKeyString(row.Key)
			keys = append(keys, k)
			var col s.Color
			if i < len(res.rowCols) {
				col = res.rowCols[i]
			}
			byKey[k] = contextUsageTableEntry{row: row, color: col}
		}
		return winLegProj{keys: keys, byKey: byKey}
	}, nil)

	keysMemo := ui.NewMemoFunc(func() []string { return projMemo.Get().keys }, func(a, b []string) bool {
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

	legCol := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(2),
	).FocusGroup(ui.Vertical | ui.Horizontal)
	legCol.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if syncUnavailable() || !ic.core.HasPinned() {
			return false
		}
		ic.ClearPinned()
		return true
	})
	legCol.Children(func() {
		ui.For(keysMemo.Get, func(k string) string { return k }, func(k string) {
			entryMemo := ui.NewMemo(func() contextUsageTableEntry { return projMemo.Get().byKey[k] })

			rowAlive := true
			ui.OnCleanup(func() {
				rowAlive = false
				if e := entryMemo.Peek(); e.row.Key != (metercore.ItemKey{}) {
					ic.SetHovered(e.row.Key, false)
					ic.SetFocused(e.row.Key, false)
				}
			})

			dimAnim := ui.NewAnimated(0, ui.Animation{Duration: usageHoverDuration})
			bgFadeAnim := ui.NewAnimated(1, ui.Animation{Duration: usageHoverDuration})
			rowDisWatcher := newSyncDisableWatcher(probe, &rowAlive, func() bool {
				return !ui.Untrack(dimAnim.Settled) || !ui.Untrack(bgFadeAnim.Settled)
			}, func() {
				paintutil.Snap(dimAnim, 0)
				paintutil.Snap(bgFadeAnim, 1)
			})
			ui.OnCleanup(func() {
				dimAnim.Stop()
				bgFadeAnim.Stop()
			})

			type animIn struct {
				trackIdx int
				active   int
				instant  bool
			}
			animInit := false
			readers.WatchSnapshot(func() animIn {
				return animIn{
					trackIdx: entryMemo.Get().row.TrackIndex,
					active:   activeIdxMemo.Get(),
					instant:  instantMemo.Get(),
				}
			}, func(in, _ animIn) {
				if !rowAlive || !*alive {
					return
				}
				dimT := float32(0)
				if in.trackIdx >= 0 && in.active >= 0 && in.active != in.trackIdx {
					dimT = .72
				}
				bgT := float32(1)
				if in.trackIdx >= 0 && in.active == in.trackIdx {
					bgT = 0
				}
				instant := in.instant || syncUnavailable()
				if !animInit || instant {
					animInit = true
					paintutil.Snap(dimAnim, dimT)
					paintutil.Snap(bgFadeAnim, bgT)
					return
				}
				moving := false
				if dimAnim.Target() != dimT || (ui.Untrack(dimAnim.Settled) && dimAnim.Peek() != dimT) {
					dimAnim.Animate(dimT, ui.Animation{Duration: usageHoverDuration})
					moving = true
				}
				if bgFadeAnim.Target() != bgT || (ui.Untrack(bgFadeAnim.Settled) && bgFadeAnim.Peek() != bgT) {
					bgFadeAnim.Animate(bgT, ui.Animation{Duration: usageHoverDuration})
					moving = true
				}
				if moving {
					rowDisWatcher.Start()
				}
			})

			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
				isInteractive := ui.NewMemo(func() bool { return entryMemo.Get().row.TrackIndex >= 0 })
				ui.Show(isInteractive.Get, func() {
					rowEl := ui.Row().Focusable().Role(ui.RoleToggleButton).
						Checked(func() bool { return ic.IsPinned(entryMemo.Get().row.Key) }).
						Label(func() string {
							r := entryMemo.Get().row
							return r.Label + ", " + metercore.FormatContextUsageAmount(r.Value) + ", " + r.Percent
						}).
						Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Padding(0),
							s.Cursor(s.CursorPointer),
							s.Radius(func() float32 { return tokens.Get().Radius.Control }),
							ui.LiveOpacity(func() float32 { return 1 - dimAnim.Get() }),
						)
					rowEl.OnHover(func(in bool) {
						if rowAlive && *alive {
							ic.SetHovered(entryMemo.Peek().row.Key, in)
						}
					})
					rowEl.OnFocus(func(in bool) {
						if rowAlive && *alive {
							ic.SetFocused(entryMemo.Peek().row.Key, in)
						}
					})
					mount.BindOwnerClick(rowEl, &rowAlive, mount.TrackOwner(func() metercore.ItemKey { return entryMemo.Get().row.Key }),
						func(_ metercore.ItemKey) bool { return entryMemo.Peek().row.TrackIndex >= 0 },
						func(key metercore.ItemKey) { ic.Toggle(key) },
						mount.ClickOptions{Unavailable: syncUnavailable},
					)
					rowEl.Children(func() {
						mountContextWindowLegendInner(entryMemo, bgFadeAnim, tokens)
					})
				}, func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Padding(0),
						s.Radius(func() float32 { return tokens.Get().Radius.Control }),
					).Label(func() string {
						r := entryMemo.Get().row
						return r.Label + ", " + metercore.FormatContextUsageAmount(r.Value) + ", " + r.Percent
					}).Children(func() {
						mountContextWindowLegendInner(entryMemo, bgFadeAnim, tokens)
					})
				})
			})
		})
	})
}

func mountContextWindowLegendInner(
	entryMemo ui.Reader[contextUsageTableEntry],
	bgFadeAnim *ui.Animated,
	tokens ui.Reader[*theme.Tokens],
) {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Insets(0),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.Radius(tok.Radius.Control), s.Background(tok.Surface.Hover))
		}),
		ui.LiveOpacity(func() float32 { return 1 - bgFadeAnim.Get() }),
	).AccessHidden(true)

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(27),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
		s.ZIndex(1),
	).Children(func() {
		ui.Box().Style(
			s.Width(7),
			s.Height(7),
			s.NoShrink(true),
			s.Radius(func() float32 { return tokens.Get().Radius.Micro }),
			s.Background(func() s.Color { return entryMemo.Get().color }),
		)
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(2), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return entryMemo.Get().row.Label }).Style(
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
				}),
			)
		})
		mountContextUsageNumbers(
			func() metercore.Amount { return entryMemo.Get().row.Value },
			func() string { return entryMemo.Get().row.Percent },
			tokens,
		)
	})
}
