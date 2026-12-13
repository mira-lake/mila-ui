package quotapool

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (item *railItem) popover() {
	r := item.rail
	o := r.o
	size := r.c.Size()
	width := readers.Live(o.CardWidth, o.CardWidthFunc)
	height := readers.Live(o.CardMaxHeight, o.CardMaxHeightFunc)
	align := readers.Live(o.AlignBottom, o.AlignBottomFunc)
	layout := ui.NewMemoFunc(func() *metercore.PopoverLayout {
		v := size.Get()
		item.face.Size().Get()
		r.root.Size().Get()
		a := item.face.Bounds()
		if r.horizontal() {
			a.X, a.W = 0, 0
			room := max(a.Y, v.Height-a.Y-a.H) - 20
			if room > 0 {
				v.Height = room + 24
			}
		}
		value := metercore.ComputePopoverLayout(v.Width, v.Height, toCoreRect(r.root.Bounds()), toCoreRect(a), metercore.PositiveOr(width(), defaultCardWidth), height(), align())
		return &value
	}, func(a, b *metercore.PopoverLayout) bool { return *a == *b })
	// An initial programmatic selection can precede the first layout.
	ui.Watch(item.visible.Get, func(visible, prev bool) {
		if visible {
			return
		}
		retire := func() {
			if !r.alive || item.visible.Peek() || r.shown.Peek() != item.key {
				return
			}
			if r.exiting {
				r.exiting = false
				r.shown.Set(metercore.RailSource{})
			} else {
				r.dismiss(false)
			}
		}
		if prev {
			retire()
			return
		}
		var first bool
		ui.OnFrame(func(ui.Frame) bool {
			if !first {
				first = true
				return true
			}
			retire()
			return false
		})
	})
	ui.Show(item.visible.Get, func() {
		ui.DynamicOn(func() ui.Placement {
			l := layout.Get()
			if !l.UseAnchored {
				return ui.Placement{}
			}
			place := ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: l.MarginStart, EdgeMargin: l.EdgeMargin}
			if r.horizontal() {
				place.Side = ui.SideBottom
				place.Align = s.Center
				return place
			}
			if r.c.Direction() == ui.RightToLeft {
				place.Side = ui.SideLeft
			}
			switch l.Anchor {
			case metercore.PopoverAnchorBottom:
				place.Align = s.End
			case metercore.PopoverAnchorCenter:
				place.Align = s.Center
			}
			return place
		}, func(place ui.Placement) {
			if place.Side == 0 {
				// Neither side has room for a readable card. Use the bounded
				// viewport coordinates, retaining the same trigger ownership.
				overlay.Owner(overlay.AnchorKey(item.face.ID()), func(_ ui.Element) {
					panel := ui.Box().Style(s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
						s.Dynamic(func() s.Attr {
							l := layout.Get()
							return s.Margin(l.AbsTop, 0, 0, l.AbsLeft)
						}))
					panel.Children(func() { item.mountPanel(panel, layout, place) })
				})
				return
			}
			ui.AttachTo(item.face, place, func(panel ui.Element) {
				item.mountPanel(panel, layout, place)
			})
		})
	})
}

func (item *railItem) escape() {
	r := item.rail
	if !item.owns() {
		return
	}
	if r.hovered != nil {
		r.state.core.SuppressHover = r.hovered.key
	}
	r.dismiss(true)
	if item.available() && r.state.selection.Peek().id == "" {
		item.face.Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func (item *railItem) mountPanel(panel ui.Element, layout ui.Reader[*metercore.PopoverLayout], place ui.Placement) {
	r := item.rail
	o := r.o
	alive := true
	closing := func() bool { return !r.selected.Is(item.id) }
	current := func() bool { return alive && item.owns() }
	panel.Key("quotapool-rail-popover").Role(ui.RoleDialog).Label(func() string { return item.pool.Get().Label }).TabStop(false).FocusRing(false).
		AccessHidden(closing).IgnoreInput(closing).OnHover(func(over bool) {
		if alive {
			r.overCard.Set(over)
		}
	})
	ui.Watch(func() bool { return panel.FocusWithin() && (!panel.Focused() || panel.FocusVisible()) }, func(f, _ bool) { r.focusCard.Set(f) })
	ui.OnCleanup(func() {
		alive = false
		r.overCard.Set(false)
		r.focusCard.Set(false)
	})
	panel.ObserveInput(func(ev ui.InputEvent) {
		if !alive || current() {
			return
		}
		panel.Disabled(true)
		if r.alive && r.state.selection.Peek().key == item.key {
			r.dismiss(false)
		}
	})
	item.panelMotion(panel, place)
	onMode := readers.Live(o.OnDisplayModeChange, o.OnDisplayModeChangeFunc)
	theme.WithTokens(r.host.tokens, func() {
		buildCard(item.pool, DetailCardOptions{
			WidthFunc:        func() float32 { return layout.Get().EffWidth },
			MaxHeightFunc:    func() float32 { return layout.Get().EffMaxHeight },
			ShowCloseFunc:    func() bool { return r.state.Pinned() || closing() },
			ReduceMotionFunc: func() bool { return r.still.Get() || closing() },
			DisplayMode:      o.DisplayMode, DisplayModeFunc: o.DisplayModeFunc,
			OnDisplayModeChangeFunc: func() func(DisplayMode) {
				if onMode() == nil {
					return nil
				}
				return func(next DisplayMode) {
					var fn func(DisplayMode)
					readers.Untrack(func() { fn = onMode() })
					if current() && fn != nil {
						fn(next)
					}
				}
			},
			OnRefreshFunc: func() func() {
				if r.onRefresh() == nil {
					return nil
				}
				return func() {
					if current() {
						item.refresh()
					}
				}
			},
			OnClose: func() {
				if !current() {
					return
				}
				r.state.core.SuppressHover = item.key
				r.dismiss(true)
			},
			RenderFooter: o.RenderCardFooter, RenderFooterFunc: o.RenderCardFooterFunc,
		}, item)
	})
	panel.OnPressOutside(func() {
		if current() && !r.overRail.Peek() {
			r.dismiss(true)
		}
	})
	ui.Show(func() bool { return !closing() }, func() {
		ui.Box().Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).PassThrough(true).AccessHidden(true).OverlayShortcut(0, ui.KeyEscape, item.escape)
	})
	if r.keyboard {
		r.keyboard = false
		panel.AutoFocus(ui.FocusOptions{PreventScroll: true})
	}
}

// Keep the outgoing layer inert and disposable. A hidden or disabled owner
// can immediately stop even a fade that has already begun.
func (item *railItem) panelMotion(panel ui.Element, place ui.Placement) {
	r := item.rail
	anim := ui.NewAnimated(0, ui.Animation{Duration: 150 * time.Millisecond, Ease: overlay.EnterEase})
	ui.OnCleanup(anim.Stop)
	panel.Style(ui.LiveOpacity(anim.Get), ui.LivePose(func() s.Transform {
		delta := 1 - anim.Get()
		if !r.selected.Is(item.id) {
			delta *= 0.5
		}
		pose := s.Transform{Scale: 1 - 0.04*delta, X: -4 * delta}
		if place.Side == ui.SideLeft {
			pose.X = -pose.X
		}
		if place.Side == ui.SideBottom {
			pose.Y, pose.X = pose.X, 0
		}
		return pose
	}))
	readers.WatchSnapshot(func() [2]bool { return [2]bool{r.selected.Is(item.id), r.still.Get()} }, func(state, _ [2]bool) {
		if state[0] {
			move(anim, 1, state[1])
		} else if r.exiting {
			anim.Animate(0, ui.Animation{Duration: overlay.ExitDuration, Ease: ui.EaseIn})
		}
	})
	ui.Watch(func() bool { return anim.Settled() && anim.Get() == 0 && !r.selected.Is(item.id) }, func(done, _ bool) {
		if done && r.exiting && r.shown.Peek() == item.key {
			r.exiting = false
			r.shown.Set(metercore.RailSource{})
		}
	})
}
