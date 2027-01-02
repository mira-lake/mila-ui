package todo

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	todoMaxPanelHeight   float32 = 340
	todoHeaderReserve    float32 = 76
	todoPreferBelowFloor float32 = 260
)

// Popover builds a progress button and a native anchored popup outside the
// message stream. Opening, closing and animation never edit or complete items.
// The panel opens below the trigger when comfortable room is available and
// flips above near the bottom edge. Escape, outside presses and the close button
// dismiss it; explicit close and Escape return focus to the trigger. Closed
// popups build no task rows. Passing a nil state returns an empty element.
func Popover[V ui.ListValue[Item]](st *State, items V, o Options) ui.Element {
	return mountPopover(st, readers.SplitList[Item](items), o)
}

func mountPopover(st *State, src readers.List[Item], o Options) ui.Element {
	if st == nil {
		return ui.Element{}
	}
	mount.Bind(st, (*State).Dismiss)
	snapMemo := todoData(src, st.ensureOpen())
	hasItems := ui.NewMemo(func() bool { return snapMemo.Get().total > 0 })
	if !o.HideWhenEmpty {
		return mountTrigger(st, snapMemo, hasItems, o)
	}
	ui.Watch(func() bool { return st.IsOpen() && !hasItems.Get() }, func(closeNow, _ bool) {
		if closeNow {
			st.Dismiss()
		}
	})
	return mount.StatusEntry(ui.Box(), func() *todoSnapshot {
		if !hasItems.Get() {
			return nil
		}
		return snapMemo.Get()
	}, nil, func(face *ui.Memo[*todoSnapshot]) {
		mountTrigger(st, face, hasItems, o)
	})
}

func mountTrigger(st *State, snapMemo *ui.Memo[*todoSnapshot], hasItems *ui.Memo[bool], o Options) ui.Element {
	c := ui.Current()
	alive := true
	openSig := st.ensureOpen()
	scrollState := st.ensureScroll()
	titleMemo := todoTitleMemo(c, o.Title, snapMemo)

	countText := ui.NewMemo(func() string {
		sn := snapMemo.Get()
		if sn.total == 0 {
			return "—"
		}
		return fmt.Sprintf("%d / %d", sn.done, sn.total)
	})
	countVal := ui.NewMemo(func() float64 {
		sn := snapMemo.Get()
		if sn.total == 0 {
			return math.NaN()
		}
		return float64(sn.done)
	})
	summaryText := ui.NewMemo(func() string {
		sn := snapMemo.Get()
		loc := i18n.ResolveLocaleIn(c)
		if sn.total == 0 {
			if prop.ReadBool(o.Loading) {
				return i18n.TextFor(loc, "todoUpdating", nil)
			}
			return i18n.TextFor(loc, "todoEmpty", nil)
		}
		return i18n.TextFor(loc, "todoCount", map[string]any{
			"done":  sn.done,
			"total": sn.total,
		})
	})

	triggerRingStatic := ui.NewSignal(false).OwnedWrite()

	ringSize := float32(18)
	emptyIconSize := button.Small.IconSize()
	if o.HideCount {
		ringSize = 16
		emptyIconSize = 13
	}

	trigger := button.Button(titleMemo.Get, button.Options{
		Style: button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		},
		Content: func() {
			ui.Show(func() bool { return snapMemo.Get().total > 0 }, func() {
				theme.WithReducedMotion(triggerRingStatic, func() {
					progressring.Ring(
						func() int { return snapMemo.Get().total },
						func() int { return snapMemo.Get().done },
						progressring.Options{
							InProgress: func() int { return snapMemo.Get().active },
							Size:       ringSize,
						},
					).AccessHidden(true)
				}).Style(s.NoShrink(true))
			})
			ui.Show(func() bool { return snapMemo.Get().total == 0 }, func() {
				ui.Icon(icons.ListTodo()).Style(
					s.Width(emptyIconSize),
					s.Height(emptyIconSize),
				).AccessHidden(true)
			})
			if !o.HideCount {
				motion.NumericText(countText.Get, countVal.Get, motion.NumericOptions{
					Tempo: motion.NumericDefault,
				}).Style(s.SingleLine(true))
			}
		},
	})

	tokens := paintutil.ObserveTheme(trigger)
	effDis := paintutil.EffectiveDisabled(trigger)
	triggerDis := paintutil.DisabledProbe(trigger)
	overlay.BindAnchorLifecycle(trigger)

	gate := overlay.TrackAvailability(trigger, effDis, nil)
	readers.WatchBool(func() bool {
		a := gate.Get()
		return a.Disabled || a.Hidden || a.Inactive
	}, func(next, _ bool) {
		if alive {
			triggerRingStatic.Set(next)
		}
	})

	ui.OnCleanup(func() {
		alive = false
		triggerDis = ui.Element{}
		trigger = ui.Element{}
	})

	if o.HideCount {
		compactH := button.Compact.Height()
		trigger.Style(
			s.FontFeatures("tnum"),
			s.AlignSelf(s.Start),
			s.NoShrink(true),
			s.Width(compactH),
			s.Height(compactH),
			s.Padding(0),
			s.Gap(0),
			s.Radius(func() float32 { return tokens.Get().Radius.Small }),
			paintutil.CaptionSize(tokens),
		)
	} else {
		trigger.Style(
			s.FontFeatures("tnum"),
			s.AlignSelf(s.Start),
			s.NoShrink(true),
			s.Width(s.Auto),
			s.Height(button.Small.Height()),
			paintutil.ControlRadius(tokens),
			paintutil.BodySize(tokens),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				pad := float32(8)
				if tok.Native != nil && tok.Native.Spacing > 0 {
					pad = tok.Native.Spacing * 2
				}
				gap := float32(4)
				if snapMemo.Get().total > 0 {
					gap = 6
				}
				return s.Of(s.Padding(0, pad), s.Gap(gap))
			}),
		)
	}
	trigger.Description(summaryText.Get).HasPopup(ui.PopupDialog).Expanded(openSig.Get)
	var escape mount.EscapePress
	escape.Trigger(trigger, openSig.Peek)
	trigger.OnKey(mount.RepeatActivation)
	mount.IgnoreInheritedRepeat(trigger)

	canToggle := func() bool { return alive && !mount.DisabledSync(trigger, triggerDis) }
	toggle := func() { st.SetOpen(!openSig.Peek()) }
	if o.HideWhenEmpty {
		mount.BindAvailableClick(trigger, func() bool { return !hasItems.Get() }, func() {
			if canToggle() {
				toggle()
			}
		})
	} else {
		mount.BindRootGuardedClick(trigger, canToggle, toggle)
	}

	// Visual tooltip on trigger hover/focus when closed.
	triggerHovered := ui.NewSignal(false).OwnedWrite()
	trigger.Children(func() {
		ui.Box().
			Style(paintutil.UnderlayStyle).
			AccessHidden(true).
			DimDisabled(false).
			OnHover(func(in bool) { triggerHovered.Set(in) })
	})
	overlay.LabelTip{
		Text: func() string {
			title, summary := titleMemo.Get(), summaryText.Get()
			if title == "" {
				return summary
			}
			if summary == "" {
				return title
			}
			return title + " · " + summary
		},
		Dynamic: true,
		Blocked: openSig.Get,
		Style:   paintutil.LabelTipStyle(tokens),
	}.Mount(trigger, triggerHovered)

	winSize := c.Size()
	anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(trigger), effDis)

	type popLayout struct {
		placement  surface.Placement
		scrollMaxH float32
	}
	layoutMemo := ui.NewMemoFunc(func() *popLayout {
		h := winSize.Get().Height
		bounds := anchorLayout.Bounds().Get()
		if bounds.W == 0 && bounds.H == 0 && trigger.Valid() {
			bounds = trigger.Bounds()
		}
		above := max(float32(0), bounds.Y-24)
		below := max(float32(0), h-bounds.Y-bounds.H-24)
		openBelow := below >= todoPreferBelowFloor || below >= above
		room := above
		placement := surface.PlacementAboveEnd
		if openBelow {
			room = below
			placement = surface.PlacementBelowEnd
		}
		panelMaxH := max(float32(1), min(todoMaxPanelHeight, room))
		scrollMaxH := max(float32(1), panelMaxH-todoHeaderReserve)
		return &popLayout{placement: placement, scrollMaxH: scrollMaxH}
	}, func(a, b *popLayout) bool { return *a == *b })

	available := overlay.WatchAnchorWith(trigger, overlay.WatchAnchorOptions{
		Open:     openSig,
		Disabled: effDis,
	})

	restoreTriggerFocus := func() {
		if trigger.Valid() && !paintutil.DisabledNow(trigger, triggerDis) && !effDis.Peek() {
			trigger.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}

	body := popoverBody{
		open: openSig, scroll: scrollState, snapshot: snapMemo, title: titleMemo,
		count: countText, value: countVal, summary: summaryText, hasItems: hasItems,
		loading: o.Loading, tokens: tokens, ringStatic: triggerRingStatic,
		scrollMaxH: func() float32 { return layoutMemo.Get().scrollMaxH },
		available:  available, restoreTriggerFocus: restoreTriggerFocus,
	}
	var closeBtn ui.Element
	var refocus bool
	replacement := ui.NewSignal(ui.Element{}).OwnedWrite()
	ui.Watch(replacement.Get, func(btn, _ ui.Element) {
		if openSig.Peek() && btn.Valid() && trigger.Focused() {
			btn.Focus(ui.FocusOptions{PreventScroll: true})
		}
	})
	paintutil.InertOwner().Disabled(effDis.Get).Children(func() {
		// Placement is fixed at mount. Sample focus before replacing the panel.
		mount.KeyedInt(func() int {
			refocus = openSig.Peek() && ui.Untrack(closeBtn.Focused)
			return int(layoutMemo.Get().placement)
		}, func(pl int) {
			restoreClose := refocus
			if restoreClose {
				// The replacement layer records its return target at mount.
				restoreTriggerFocus()
			}
			// The outgoing popover clears the shared anchor after its
			// replacement mounts. Restore its state without adding another binding.
			mount.ScheduleAction(func() { trigger.Expanded(openSig.Peek()) })
			surface.PopoverWith(trigger, openSig, surface.PopoverOptions{
				Placement: surface.Placement(pl),
				Width:     388,
				MaxHeight: todoMaxPanelHeight,
				NoPadding: true,
				NoScroll:  true,
				Label:     titleMemo.Get,
				Configure: func(panel ui.Element) {
					panel.Style(s.Gap(0))
					dismiss := func() bool {
						if !alive || !openSig.Peek() {
							return false
						}
						escape.Take()
						openSig.Set(false)
						restoreTriggerFocus()
						return true
					}
					panel.OverlayShortcut(0, ui.KeyEscape, func() { dismiss() })
					// A keyboard-visible close button can have its own tooltip.
					panel.OnKey(func(k ui.KeyEvent) bool {
						if k.Mods != 0 || k.Key != ui.KeyEscape {
							return false
						}
						if k.Repeat {
							return true
						}
						return dismiss()
					})
				},
			}, func() {
				btn := body.mount(c)
				closeBtn = btn
				if !restoreClose {
					return
				}
				restoreClose = false
				replacement.Set(btn)
			})
		})
	})

	return trigger
}

type popoverBody struct {
	open                  *ui.Signal[bool]
	scroll                *ui.ScrollState
	snapshot              *ui.Memo[*todoSnapshot]
	title, count, summary *ui.Memo[string]
	value                 *ui.Memo[float64]
	hasItems              *ui.Memo[bool]
	loading               prop.Bool
	tokens                ui.Reader[*theme.Tokens]
	ringStatic            ui.Reader[bool]
	scrollMaxH            func() float32
	available             func() bool
	restoreTriggerFocus   func()
}

func (b *popoverBody) mount(c *ui.Context) ui.Element {
	var closeBtn ui.Element
	tokens := b.tokens
	ui.Column().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.PaddingTop(14),
		s.PaddingRight(18),
		s.PaddingBottom(12),
		s.PaddingLeft(18),
		s.BorderWidth(0, 0, 1, 0),
		paintutil.BorderHairline(tokens),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Gap(10),
		).Children(func() {
			ui.Show(b.hasItems, func() {
				panelRingStatic := ui.NewMemo(func() bool {
					return b.ringStatic.Get() || !b.open.Get()
				})
				theme.WithReducedMotion(panelRingStatic, func() {
					progressring.Ring(
						func() int { return b.snapshot.Get().total },
						func() int { return b.snapshot.Get().done },
						progressring.Options{
							InProgress: func() int { return b.snapshot.Get().active },
							Size:       progressring.Medium,
							Center:     func() string { return fmt.Sprint(b.snapshot.Get().done) },
						},
					).AccessHidden(true)
				}).Style(s.NoShrink(true))
			})
			ui.Text(b.title.Get).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.FontWeight(600),
				paintutil.PrimaryBody(tokens),
			).TooltipTruncated()
			motion.NumericText(b.count.Get, b.value.Get, motion.NumericOptions{
				Tempo: motion.NumericDefault,
			}).Style(s.NoShrink(true), s.SingleLine(true), paintutil.Caption(tokens)).Description(b.summary.Get)

			closeBtn = button.IconButton(
				i18n.Live(c, "todoClose"),
				icons.X(),
				button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				},
			)
			closeBtn.Style(s.NoShrink(true))
			mount.BindGuardedClick(closeBtn, b.available, func() {
				b.open.Set(false)
				b.restoreTriggerFocus()
			})
		})
	})

	ui.ScrollView().Style(
		s.Width(s.Fill),
		s.MinHeight(0),
		s.MaxHeight(b.scrollMaxH),
	).TrackScroll(b.scroll).Scrollbars(true).Children(func() {
		buildListWithTokens(c, b.snapshot, b.title.Get, b.loading, tokens, 9).Style(
			s.PaddingTop(8),
			s.PaddingRight(18),
			s.PaddingBottom(18),
			s.PaddingLeft(18),
		)
	})
	return closeBtn
}
