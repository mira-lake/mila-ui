package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

type plotInspection interface {
	Inspect(string) bool
	inspectionID() string
	layoutRevision() uint64
}

func (s *LineChartState) inspectionID() string { return s.SelectedID() }

func (s *BarChartState) inspectionID() string { return s.SelectedID() }

func (s *PieChartState) inspectionID() string { return s.InspectedID() }

func (s *SparklineState) inspectionID() string { return s.SelectedID() }

type plotEvent struct {
	x, y, w, h                                                       float32
	over, moved, held, press, click, touch, cancel, blur, off, enter bool
	key                                                              chartcore.KeyAction
}

func (e plotEvent) pointerHit() bool {
	return e.over && e.key == chartcore.KeyNone && !e.enter && !e.off
}

type plotInput struct {
	owner             plotInspection
	pointer           *chartcore.PlotPointer
	paintedLayout     *uint64
	updates           *changes
	disabled          ui.Reader[bool]
	inspect, activate func(string)
	reading           func() string
	navigation        func(ui.Key) chartcore.KeyAction
	spark             bool
	step              func(plotEvent) (string, bool)
}

func horizontalKeys(k ui.Key) chartcore.KeyAction {
	switch k {
	case ui.KeyRight:
		return chartcore.KeyNext
	case ui.KeyLeft:
		return chartcore.KeyPrev
	}
	return chartcore.KeyNone
}

func (in plotInput) bind(area ui.Element) {
	c := ui.Current()
	gate := overlay.TrackAvailability(area, in.disabled, nil)
	host := in.updates.host
	ptr := in.pointer
	ptr.Rebind(in.owner)
	binding := mount.Bind(in.owner, func(old plotInspection) {
		if host == in.updates.host && ptr.Retire(old, old.inspectionID()) {
			old.Inspect("")
		}
	})
	var (
		held           bool
		releaseEnabled bool
		last           plotEvent
		pressed        string
		layout         uint64
		bounds         ui.Rect
		pending        string
		revision       uint64
	)
	mount.ObserveInput(area, func(ev ui.InputEvent) {
		if ev.Button == 0 && ev.Kind == ui.InputPointerUp {
			releaseEnabled = !ev.Canceled
		}
	})
	ui.OnCleanup(func() {
		area = ui.Element{}
	})
	available := func() bool {
		return area.Valid() && binding.Owner() == in.owner && gate.Peek().CanAct()
	}
	// A touch release clears inspection first. Let the host's callback
	// unmount or disable the plot before committing the tap.
	if in.spark && in.activate != nil && in.inspect != nil {
		ui.AfterFrame(func() {
			id := pending
			pending = ""
			if id != "" && available() && revision == in.updates.data.Peek() {
				in.activate(id)
			}
		})
	}
	dispatch := func(ev plotEvent) {
		if binding.Owner() != in.owner {
			return
		}
		if host != in.updates.host {
			host = in.updates.host
			ptr.Clear("")
		}
		before := in.owner.inspectionID()
		// A stationary release must still hit the original target, even
		// if keyboard navigation moved the inspection while held.
		ev.click = ev.click && pressed != "" && layout == in.owner.layoutRevision() && bounds == area.Bounds()
		id, announce := in.step(ev)
		data := in.updates.data.Peek()
		after := in.owner.inspectionID()
		if ev.press {
			pressed, layout, bounds = ptr.Inspected, in.owner.layoutRevision(), area.Bounds()
		}
		if ev.click && id != pressed {
			id = ""
			if in.activate != nil || ptr.Inspected != pressed {
				ptr.Clicked = false
			}
		}
		if before != after {
			notify(in.updates.cursor)
			if announce && after != "" {
				c.Announce(in.reading())
			}
			if in.inspect != nil {
				in.updates.call(in.inspect, after)
			}
		}
		if id != "" && in.activate != nil && available() && in.updates.data.Peek() == data {
			if ev.touch && before != after && in.inspect != nil && in.spark {
				pending, revision = id, data
				area.Repaint()
			} else {
				in.activate(id)
			}
		}
	}
	// Key activation can bypass the selection step that updates ptr.Held.
	resetPress := func() {
		held, releaseEnabled = false, false
		ptr.Held, ptr.Canceled = false, false
		pressed, pending = "", ""
	}
	cancel := func(off, blur bool) {
		resetPress()
		last = plotEvent{}
		dispatch(plotEvent{off: off, blur: blur, cancel: true})
	}
	ui.Watch(func() bool {
		return !gate.Get().CanAct()
	}, func(off, prev bool) {
		if off && (prev != off && area.Valid() && area.LayoutBounds().W > 0 || in.disabled.Peek()) {
			cancel(true, false)
		}
	})
	area.Focusable().Value(in.reading)
	area.OnPressOutside(func() {
		if held {
			cancel(false, false)
		}
	})
	area.OnFocus(func(focus bool) {
		if !focus && (held || in.spark) {
			cancel(!available(), true)
		}
	})
	area.OnHover(func(over bool) {
		if !over && !held {
			ptr.Known = false
		}
		if !over && !held && last.over {
			last = plotEvent{}
			dispatch(last)
		}
	})
	move := func(wx, wy float32, press, release, touch bool) {
		x, y, w, h, ok := paintutil.LocalPoint(area, wx, wy)
		if !ok || !available() {
			if held {
				cancel(true, false)
			}
			return
		}
		over := paintutil.Inside(x, y, w, h)
		if release && over && !releaseEnabled {
			cancel(true, false)
			return
		}
		moved := ptr.UpdatePosition(wx, wy, w, h)
		if !press && !release && !moved {
			return
		}
		last = plotEvent{x: x, y: y, w: w, h: h, over: over}
		// Only pointer hits depend on the last paint. End a touch scrub
		// even when the new layout has no painted coordinates yet.
		if over && *in.paintedLayout != in.owner.layoutRevision() {
			if release && touch && in.spark {
				cancel(false, false)
			} else {
				ptr.AllowPress(held, true)
				pressed = ""
			}
			return
		}
		ev := last
		ev.held, ev.press, ev.touch, ev.click, ev.moved = held, press, touch, release && over, moved || press
		dispatch(ev)
	}
	area.OnPointerMove(func(x, y float32) {
		if !held {
			wx, wy := area.LocalToWindow(x, y)
			move(wx, wy, false, false, false)
		}
	})
	area.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 || ev.Kind == ui.PointerCancel {
			if held {
				cancel(false, false)
			}
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if !available() {
				return
			}
			held = true
			pending, pressed = "", ""
			releaseEnabled = false
		case ui.PointerMove:
			if !held {
				return
			}
		case ui.PointerRelease:
			if !held {
				return
			}
			held = false
		}
		move(ev.Window.X, ev.Window.Y, ev.Kind == ui.PointerPress, ev.Kind == ui.PointerRelease, ev.Pointer == ui.PointerTouch)
	})
	area.OnKey(func(key ui.KeyEvent) bool {
		if key.Mods != 0 || !available() || !area.Focused() {
			return false
		}
		ev := last
		ev.held = held
		switch key.Key {
		case ui.KeyHome:
			ev.key = chartcore.KeyHome
		case ui.KeyEnd:
			ev.key = chartcore.KeyEnd
		case ui.KeyEscape:
			if !held && in.owner.inspectionID() == "" {
				return false
			}
			ev.key = chartcore.KeyEscape
		case ui.KeySpace, ui.KeyEnter:
			if key.Key == ui.KeySpace && !in.spark {
				return true
			}
			if in.activate == nil {
				return false
			}
			ev.enter = true
		default:
			ev.key = in.navigation(key.Key)
			if ev.key == chartcore.KeyNone {
				return false
			}
		}
		if ev.key == chartcore.KeyEscape || ev.enter {
			resetPress()
			ev.held = false
		}
		dispatch(ev)
		return true
	})
}

func trendInput(area ui.Element, s *LineChartState, o LineChartOptions, disabled ui.Reader[bool], paint *lineChartPaint, reading func() string) {
	var ptr chartcore.PlotPointer
	in := plotInput{owner: s, updates: &s.updates, paintedLayout: &paint.layout, pointer: &ptr, disabled: disabled, inspect: o.OnInspect, activate: o.OnActivate, reading: reading, navigation: horizontalKeys}
	in.step = func(e plotEvent) (string, bool) {
		if e.enter {
			return s.SelectedID(), false
		}
		xs, _ := s.core.XPositions()
		if e.pointerHit() {
			xs = paint.painted
		}
		res := chartcore.StepTrendSelection(&ptr, s.core.SelectedIndex(), xs, func(i int) string { return s.core.Points()[i].ID }, chartcore.TrendSelectInput{
			Interactive: !e.off, Over: e.over, Moved: e.moved, Held: e.held, Pressed: e.press, PressedInside: e.over, Clicked: e.click, LocalX: e.x, Width: e.w, Key: e.key, Unordered: paint.unordered, SelectClick: false, Activatable: o.OnActivate != nil,
		})
		s.core.SetSelectedIndex(res.Selected)
		return res.Activated, res.Announce
	}
	in.bind(area)
}
