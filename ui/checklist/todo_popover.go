package checklist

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

// TodoPopover builds a progress button and a native anchored popup outside the
// message stream. Opening, closing and animation never edit or complete items.
// The panel opens below the trigger when comfortable room is available and
// flips above near the bottom edge. Escape, outside presses and the close button
// dismiss it; explicit close and Escape return focus to the trigger. Closed
// popups build no task rows. Passing a nil state returns an empty element.
func TodoPopover[V ui.ListValue[TodoItem]](st *TodoState, items V, o TodoOptions) ui.Element {
	return mountTodoPopover(st, readers.SplitList[TodoItem](items), o)
}

func mountTodoPopover(st *TodoState, src readers.List[TodoItem], o TodoOptions) ui.Element {
	if st == nil {
		return ui.Element{}
	}
	c := ui.Current()
	alive := true
	openSig := st.ensureOpen()
	scrollState := st.ensureScroll()

	snapMemo := todoData(src)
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
	hasItems := ui.NewMemo(func() bool { return snapMemo.Get().total > 0 })

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	effDisSig := ui.NewSignal(false).OwnedWrite()
	triggerRingStatic := ui.NewMemo(func() bool {
		return effDisSig.Get() || winHidden.Get() || !winActive.Get()
	})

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
			ui.Show(hasItems, func() {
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

	readers.WatchBool(effDis.Get, func(next, _ bool) {
		if alive {
			effDisSig.Set(next)
		}
	})

	ui.OnCleanup(func() {
		alive = false
		triggerDis = ui.Element{}
		trigger = ui.Element{}
	})
	mount.Bind(st, func(owner *TodoState) {
		owner.Close()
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

	var primaryDown, primaryBlocked bool
	mount.BindRootGuardedClick(trigger, func() bool {
		if !alive {
			return false
		}
		if primaryBlocked {
			primaryBlocked = false
			return false
		}
		ui.Flush()
		return !paintutil.DisabledNow(trigger, triggerDis) && !effDis.Peek()
	}, func() {
		st.SetOpen(!openSig.Peek())
	})
	trigger.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primaryBlocked = false
			primaryDown = ev.Button == 0 && !paintutil.DisabledNow(trigger, triggerDis)
		case ui.PointerCancel:
			primaryDown = false
			primaryBlocked = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPrimary := primaryDown
			primaryDown = false
			if !wasPrimary {
				primaryBlocked = true
				c.Post(func() {
					if alive {
						primaryBlocked = false
					}
				})
			}
		}
	})
	trigger.OnKey(func(ui.KeyEvent) bool {
		primaryBlocked = false
		return false
	})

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

	paintutil.InertOwner().Disabled(effDis.Get).Children(func() {
		mount.KeyedInt(func() int { return int(layoutMemo.Get().placement) }, func(pl int) {
			surface.PopoverWith(trigger, openSig, surface.PopoverOptions{
				Placement: surface.Placement(pl),
				Width:     388,
				MaxHeight: todoMaxPanelHeight,
				NoPadding: true,
				NoScroll:  true,
				Label:     titleMemo.Get,
				Configure: func(panel ui.Element) {
					panel.Style(s.Gap(0))
					panel.OverlayShortcut(0, ui.KeyEscape, func() {
						if !alive || !openSig.Peek() {
							return
						}
						openSig.Set(false)
						restoreTriggerFocus()
					})
				},
			}, func() {
				mountTodoPopoverBody(c, &alive, openSig, scrollState, snapMemo, titleMemo, countText, countVal, summaryText, hasItems, o.Loading, tokens, effDis, winHidden, winActive, func() float32 { return layoutMemo.Get().scrollMaxH }, available, restoreTriggerFocus)
			})
		})
	})

	return trigger
}

func mountTodoPopoverBody(
	c *ui.Context,
	alive *bool,
	openSig *ui.Signal[bool],
	scrollState *ui.ScrollState,
	snapMemo *ui.Memo[*todoSnapshot],
	titleMemo, countText *ui.Memo[string],
	countVal *ui.Memo[float64],
	summaryText *ui.Memo[string],
	hasItems *ui.Memo[bool],
	loading prop.Bool,
	tokens ui.Reader[*theme.Tokens],
	effDis, winHidden, winActive ui.Reader[bool],
	scrollMaxH func() float32,
	available func() bool,
	restoreTriggerFocus func(),
) {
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
			ui.Show(hasItems, func() {
				panelRingStatic := ui.NewMemo(func() bool {
					return effDis.Get() || winHidden.Get() || !winActive.Get() || !openSig.Get()
				})
				theme.WithReducedMotion(panelRingStatic, func() {
					progressring.Ring(
						func() int { return snapMemo.Get().total },
						func() int { return snapMemo.Get().done },
						progressring.Options{
							InProgress: func() int { return snapMemo.Get().active },
							Size:       progressring.Medium,
							Center:     func() string { return fmt.Sprint(snapMemo.Get().done) },
						},
					).AccessHidden(true)
				}).Style(s.NoShrink(true))
			})
			ui.Text(titleMemo.Get).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.FontWeight(600),
				paintutil.PrimaryBody(tokens),
			)
			motion.NumericText(countText.Get, countVal.Get, motion.NumericOptions{
				Tempo: motion.NumericDefault,
			}).Style(paintutil.Caption(tokens)).Description(summaryText.Get)

			closeBtn := button.IconButton(
				i18n.Live(c, "todoClose"),
				icons.X(),
				button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				},
			)
			var closePrim, closeBlocked bool
			mount.BindGuardedClick(closeBtn, func() bool {
				if closeBlocked {
					closeBlocked = false
					return false
				}
				return available != nil && available()
			}, func() {
				openSig.Set(false)
				restoreTriggerFocus()
			})
			closeBtn.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					closeBlocked = false
					closePrim = ev.Button == 0
				case ui.PointerCancel:
					closePrim = false
					closeBlocked = false
				case ui.PointerRelease:
					if ev.Button != 0 {
						return
					}
					wasPrim := closePrim
					closePrim = false
					if !wasPrim {
						closeBlocked = true
						c.Post(func() {
							if *alive {
								closeBlocked = false
							}
						})
					}
				}
			})
			closeBtn.OnKey(func(ui.KeyEvent) bool {
				closeBlocked = false
				return false
			})
		})
	})

	ui.ScrollView().Style(
		s.Width(s.Fill),
		s.MinHeight(0),
		s.MaxHeight(scrollMaxH),
	).TrackScroll(scrollState).Scrollbars(true).Children(func() {
		buildTodoListWithTokens(c, snapMemo, titleMemo.Get, loading, tokens, 9).Style(
			s.PaddingTop(8),
			s.PaddingRight(18),
			s.PaddingBottom(18),
			s.PaddingLeft(18),
		)
	})
}
