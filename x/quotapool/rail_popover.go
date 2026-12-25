package quotapool

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (item *railItem) popover() {
	r := item.rail
	o := r.o
	size := r.c.Size()
	cardWidth := metercore.PositiveOr(o.CardWidth, defaultCardWidth)
	cardMaxHeight := o.CardMaxHeight
	align := o.AlignBottom
	horizontal := o.Horizontal

	layout := readers.MemoFunc(func() *metercore.PopoverLayout {
		v := size.Get()
		item.face.Size().Get()
		r.root.Size().Get()
		a := item.face.Bounds()
		if horizontal {
			a.X, a.W = 0, 0
			room := max(a.Y, v.Height-a.Y-a.H) - 20
			if room > 0 {
				v.Height = room + 24
			}
		}
		value := metercore.ComputePopoverLayout(v.Width, v.Height, toCoreRect(r.root.Bounds()), toCoreRect(a), cardWidth, cardMaxHeight, align)
		return &value
	}, func(a, b *metercore.PopoverLayout) bool { return *a == *b })

	// An initial programmatic selection can precede the first layout.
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
	var cancelFirstLayout func()
	if !item.visible.Peek() {
		cancelFirstLayout = mount.AfterFirstLayout(retire)
	}
	readers.WatchBool(item.visible.Get, func(visible, prev bool) {
		if visible {
			if cancelFirstLayout != nil {
				cancelFirstLayout()
				cancelFirstLayout = nil
			}
			return
		}
		if prev {
			retire()
		}
	})

	ui.Show(item.visible.Get, func() {
		placeMemo := readers.MemoFunc(func() ui.Placement {
			l := layout.Get()
			if !l.UseAnchored {
				return ui.Placement{}
			}
			place := ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: l.MarginStart, EdgeMargin: l.EdgeMargin}
			if horizontal {
				place.Side = ui.SideBottom
				place.Align = s.Center
				return place
			}
			if r.host.rtl.Get() {
				place.Side = ui.SideLeft
			}
			switch l.Anchor {
			case metercore.PopoverAnchorBottom:
				place.Align = s.End
			case metercore.PopoverAnchorCenter:
				place.Align = s.Center
			}
			return place
		}, func(a, b ui.Placement) bool { return a == b })
		ui.Dynamic(func() {
			place := placeMemo.Get()
			readers.Untrack(func() {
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
	if item.available() && r.state.peek().id == "" {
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
	mount.MirrorDirection(panel, r.host.dir)
	readers.WatchBool(func() bool {
		return panel.Valid() && panel.FocusWithin() && (!panel.Focused() || panel.FocusVisible())
	}, func(f, _ bool) {
		r.focusCard.Set(f)
	})
	ui.OnCleanup(func() {
		alive = false
		r.overCard.Set(false)
		r.focusCard.Set(false)
		panel = ui.Element{}
	})
	panel.ObserveInput(func(ev ui.InputEvent) {
		if !alive || current() {
			return
		}
		if panel.Valid() {
			panel.Disabled(true)
		}
		if r.alive && r.state.peek().key == item.key {
			r.dismiss(false)
		}
	})
	item.panelMotion(panel, place)

	cardStill := ui.NewMemo(func() bool { return r.still.Get() || closing() })
	var onMode func(DisplayMode)
	if o.OnDisplayModeChange != nil {
		onMode = func(next DisplayMode) {
			if current() {
				o.OnDisplayModeChange(next)
			}
		}
	}
	var onRefresh func()
	if o.OnRefresh != nil {
		onRefresh = func() {
			if current() {
				item.refresh()
			}
		}
	}

	theme.WithTokens(r.host.tokens, func() {
		buildCard(item.pool, cardSpec{
			widthLive:           func() float32 { return layout.Get().EffWidth },
			maxHeightLive:       func() float32 { return layout.Get().EffMaxHeight },
			showCloseLive:       func() bool { return r.state.Pinned() || closing() },
			stillOverride:       cardStill,
			displayMode:         o.DisplayMode,
			onDisplayModeChange: onMode,
			onRefresh:           onRefresh,
			onClose: func() {
				if !current() {
					return
				}
				r.state.core.SuppressHover = item.key
				r.dismiss(true)
			},
			renderFooter: o.RenderCardFooter,
			item:         item,
		})
	})
	panel.OnPressOutside(func() {
		if current() && !r.overRail.Peek() {
			r.dismiss(true)
		}
	})
	ui.Show(func() bool { return !closing() }, func() {
		ui.Box().Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).PassThrough(true).AccessHidden(true).OverlayShortcut(0, ui.KeyEscape, func() { item.escape() })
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
	readers.WatchInt(func() int {
		var bits int
		if r.selected.Is(item.id) {
			bits |= 1
		}
		if r.still.Get() {
			bits |= 2
		}
		return bits
	}, func(bits, _ int) {
		if bits&1 != 0 {
			move(anim, 1, bits&2 != 0)
		} else if r.exiting {
			anim.Animate(0, ui.Animation{Duration: overlay.ExitDuration, Ease: ui.EaseIn})
		}
	})
	readers.WatchBool(func() bool { return anim.Settled() && anim.Get() == 0 && !r.selected.Is(item.id) }, func(done, _ bool) {
		if done && r.exiting && r.shown.Peek() == item.key {
			r.exiting = false
			r.shown.Set(metercore.RailSource{})
		}
	})
}
