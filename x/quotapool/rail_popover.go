package quotapool

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (item *railItem) popover() {
	r := item.rail
	// An initial programmatic selection can precede the first layout.
	retire := func() {
		if !r.alive || item.visible.Peek() || r.shown.Peek() != item.key {
			return
		}
		if r.exiting {
			r.exiting = false
			r.show(metercore.RailSource{})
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
		// Keep the native layer attached through reflow so a moving trigger
		// and its input surface move together in the same layout pass.
		l := item.panelLayout(r.c.Size().Peek(), item.face.Bounds(), r.root.Bounds())
		place := ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: l.MarginStart, EdgeMargin: l.EdgeMargin}
		if r.o.Horizontal {
			place.Side, place.Align = ui.SideBottom, s.Center
		} else {
			if r.host.rtl.Peek() {
				place.Side = ui.SideLeft
			}
			switch l.Anchor {
			case metercore.PopoverAnchorCenter:
				place.Align = s.Center
			case metercore.PopoverAnchorBottom:
				place.Align = s.End
			}
		}
		ui.AttachTo(item.face, place, func(panel ui.Element) {
			item.mountPanel(panel, l)
		})
	})
}

func (item *railItem) panelLayout(v ui.Size, a, root ui.Rect) metercore.PopoverLayout {
	o := item.rail.o
	if o.Horizontal {
		a.X, a.W = 0, 0
		if room := max(a.Y, v.Height-a.Y-a.H) - 20; room > 0 {
			v.Height = room + 24
		}
	}
	return metercore.ComputePopoverLayout(v.Width, v.Height, toCoreRect(root), toCoreRect(a),
		metercore.PositiveOr(o.CardWidth, defaultCardWidth), o.CardMaxHeight, o.AlignBottom)
}

// AttachTo fixes placement at mount. Apply only the difference from native
// placement when alignment, reading direction or side room changes.
func (item *railItem) panelOffset(v ui.Size, a, b ui.Rect, l metercore.PopoverLayout) ui.Point {
	r := item.rail
	if !l.UseAnchored {
		return ui.Point{X: l.AbsLeft - b.X, Y: l.AbsTop - b.Y}
	}
	x, y := b.X, a.Y
	if r.host.rtl.Peek() {
		if left := a.X - l.MarginStart - b.W; left >= l.EdgeMargin {
			x = left
		}
	} else if right := a.X + a.W + l.MarginStart; right+b.W <= v.Width-l.EdgeMargin {
		x = right
	}
	switch l.Anchor {
	case metercore.PopoverAnchorCenter:
		y += (a.H - b.H) / 2
	case metercore.PopoverAnchorBottom:
		y += a.H - b.H
	}
	y = max(l.EdgeMargin, min(y, v.Height-l.EdgeMargin-b.H))
	return ui.Point{X: x - b.X, Y: y - b.Y}
}

func (item *railItem) escape() {
	r := item.rail
	if !item.owns() {
		return
	}
	if r.hovered != nil {
		r.state.core.SuppressHover = r.hovered.key
	}
	// Escape can also close a hover preview with no keyboard focus.
	unfocused := func() bool { return !r.c.FocusInOverlay() && !ui.Untrack(r.c.Root().FocusWithin) }
	preview := unfocused()
	r.dismiss(true)
	if r.state.peek().id == "" && item.available() && (ui.Untrack(item.panel.FocusWithin) || preview && unfocused()) {
		item.face.Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func (item *railItem) mountPanel(panel ui.Element, layout metercore.PopoverLayout) {
	r := item.rail
	o := r.o
	alive := true
	closing := func() bool { return !r.selected.Is(item.id) }
	current := func() bool { return alive && item.owns() }
	item.panel = panel
	panel.Key("quotapool-rail-popover").Role(ui.RoleDialog).Label(func() string { return poolLabel(r.c, item.pool.Get()) }).TabStop(false).
		AccessHidden(closing).IgnoreInput(closing).OnHover(func(over bool) {
		if alive {
			r.overCard.Set(over)
		}
	})
	paintutil.BindFocusRing(panel, r.host.tokens, nil)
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
		item.panel = ui.Element{}
		panel = ui.Element{}
	})
	mount.ObserveInput(panel, func(ev ui.InputEvent) {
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
	width, height := ui.NewSignal(layout.EffWidth), ui.NewSignal(layout.EffMaxHeight)
	dx, dy := ui.NewSignal(float32(0)), ui.NewSignal(float32(0))
	anchor, railHeight := layout.Anchor, r.root.Bounds().H
	// Size alone misses translations. AfterFrame observes committed geometry
	// without requesting frames while the rail is at rest.
	ui.AfterFrame(func() {
		v, a, root := r.c.Size().Peek(), item.face.Bounds(), r.root.Bounds()
		l := item.panelLayout(v, a, root)
		width.Set(l.EffWidth)
		height.Set(l.EffMaxHeight)
		if !o.Horizontal {
			// Let native scrolling carry the card through alignment boundaries.
			// Reconsider its vertical alignment only when the rail resizes.
			if root.H != railHeight {
				anchor, railHeight = l.Anchor, root.H
			}
			l.Anchor = anchor
			d := item.panelOffset(v, a, panel.LayoutBounds(), l)
			dx.Set(d.X)
			dy.Set(d.Y)
		}
	})
	item.panelMotion(panel, dx, dy)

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
			widthLive:           width.Get,
			maxHeightLive:       height.Get,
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
	if r.focusNext {
		r.focusNext = false
		panel.AutoFocus(ui.FocusOptions{PreventScroll: true, FocusVisible: true})
	} else if item.keyboard == r.state.peek() {
		panel.AutoFocus(ui.FocusOptions{PreventScroll: true})
	}
	item.keyboard = nil
}

// Keep the outgoing layer inert and disposable. A hidden or disabled owner
// can immediately stop even a fade that has already begun.
func (item *railItem) panelMotion(panel ui.Element, dx, dy *ui.Signal[float32]) {
	r := item.rail
	anim := ui.NewAnimated(0, ui.Animation{Duration: 150 * time.Millisecond, Ease: overlay.EnterEase})
	ui.OnCleanup(anim.Stop)
	panel.Style(ui.LiveOpacity(anim.Get), ui.LivePose(func() s.Transform {
		delta := 1 - anim.Get()
		if !r.selected.Is(item.id) {
			delta *= 0.5
		}
		pose := s.Transform{Scale: 1 - 0.04*delta, X: -4 * delta}
		if !r.o.Horizontal && r.host.rtl.Get() {
			pose.X = -pose.X
		}
		if r.o.Horizontal {
			pose.Y, pose.X = pose.X, 0
		} else {
			pose.X += dx.Get()
			pose.Y += dy.Get()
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
			r.show(metercore.RailSource{})
		}
	})
}
