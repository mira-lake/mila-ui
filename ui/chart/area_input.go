package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type plotInspection interface {
	Inspect(string) bool
	InspectedID() string
	layoutRevision() uint64
}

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
	legendHighlight   func() string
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

// OnPress tracks only presses accepted by this plot. Raw downs can be
// intercepted by a child or popup. MyGo checks accessibility actions itself
// and sends both pointer callbacks without changing the pressed state.
type plotRelease struct{ pressed, enabled bool }

func (r *plotRelease) bind(area ui.Element) {
	mount.ObservePress(area, func(down bool) { r.pressed = down })
	mount.ObserveInput(area, func(ev ui.InputEvent) { r.observe(ev) })
}

func (r *plotRelease) observe(ev ui.InputEvent) {
	if ev.Button == 0 && ev.Kind == ui.InputPointerUp {
		r.enabled = !ev.Canceled
	}
}

func (r *plotRelease) press() {
	r.enabled = !r.pressed
	r.pressed = false
}

func (in plotInput) hasEnterTarget() bool {
	return in.owner.InspectedID() != "" || in.legendHighlight != nil && ui.Untrack(in.legendHighlight) != ""
}

type pendingPlotActivation struct {
	id        string
	revision  uint64
	inOverlay bool
}

type plotController struct {
	c             *ui.Context
	in            plotInput
	area          ui.Element
	gate          *overlay.AvailabilityGate
	binding       *mount.Binding[plotInspection]
	alive         bool
	host          uint64
	held          bool
	releaseGate   plotRelease
	last          plotEvent
	layout        uint64
	bounds        ui.Rect
	keyInspected  string
	pending       []pendingPlotActivation
	pendingHead   int
	pendingQueued bool
	pendingReq    *ui.Signal[uint64]
	disProbe      ui.Element
	escape        mount.EscapePress
}

func (pc *plotController) available() bool {
	return pc.alive && pc.area.Valid() && pc.binding.Owner() == pc.in.owner && pc.gate.Peek().CanAct()
}

func (pc *plotController) hasPending() bool {
	return pc.pendingHead < len(pc.pending)
}

func (pc *plotController) schedulePendingFlush() {
	if pc.area.Valid() {
		pc.area.Repaint()
	}
	if pc.pendingQueued {
		return
	}
	pc.pendingQueued = true
	if pc.pendingReq != nil {
		pc.pendingReq.Set(pc.pendingReq.Peek() + 1)
	}
}

// Sparkline touch release and touch+key activation clear inspection and activate
// in the same dispatch. Deferring activation until post-layout availability
// settles lets synchronous OnInspect callbacks that unmount, disable, hide,
// scroll offscreen, replace data, or open a modal dialog suppress OnActivate.
// Multiple valid activations queued in one burst step one per AfterLayout frame
// so host mutations at any nesting depth settle before the next item is checked.
// Non-modal overlays that leave the underlying plot active and focusable are
// outside availability bounds.
func (pc *plotController) queuePending(id string, revision uint64, inOverlay bool) {
	pc.pending = append(pc.pending, pendingPlotActivation{
		id:        id,
		revision:  revision,
		inOverlay: inOverlay,
	})
	pc.schedulePendingFlush()
}

func (pc *plotController) clearPending() {
	clear(pc.pending[pc.pendingHead:])
	if cap(pc.pending) > 16 {
		pc.pending = nil
	} else {
		pc.pending = pc.pending[:0]
	}
	pc.pendingHead = 0
}

func (pc *plotController) flushNextPending() {
	pc.pendingQueued = false
	if !pc.alive || !pc.hasPending() {
		pc.clearPending()
		return
	}
	for pc.pendingHead < len(pc.pending) {
		item := pc.pending[pc.pendingHead]
		pc.pending[pc.pendingHead] = pendingPlotActivation{}
		pc.pendingHead++

		if item.revision != pc.in.updates.data.Peek() {
			// Skip stale activations from a superseded snapshot without
			// dropping newer valid activations queued in the same frame.
			continue
		}
		if !pc.available() || (pc.disProbe.Valid() && mount.DisabledSync(pc.area, pc.disProbe)) || (!item.inOverlay && pc.c.FocusInOverlay()) {
			pc.clearPending()
			return
		}
		pc.in.activate(item.id)
		if pc.alive && pc.hasPending() {
			pc.schedulePendingFlush()
		} else {
			pc.clearPending()
		}
		return
	}
	pc.clearPending()
}

func (pc *plotController) dispatch(ev plotEvent) {
	in := pc.in
	ptr := in.pointer
	if pc.binding.Owner() != in.owner {
		return
	}
	if pc.host != in.updates.host {
		pc.host = in.updates.host
		ptr.Clear("")
		pc.keyInspected = ""
	}
	before := in.owner.InspectedID()
	// A stationary release must still hit the original target, even
	// if keyboard navigation moved the inspection while held.
	ev.click = ev.click && pc.layout == in.owner.layoutRevision() && pc.bounds == pc.area.Bounds()
	id, announce := in.step(ev)
	data := in.updates.data.Peek()
	after := in.owner.InspectedID()
	switch {
	case ev.key != chartcore.KeyNone && ev.key != chartcore.KeyEscape:
		pc.keyInspected = after
	case ev.key == chartcore.KeyEscape || (ev.pointerHit() && after != "" && ptr.Inspected == after) || ev.blur || after != pc.keyInspected:
		pc.keyInspected = ""
	}
	if ev.press {
		pc.layout, pc.bounds = in.owner.layoutRevision(), pc.area.Bounds()
	}
	inOverlay := pc.c.FocusInOverlay()
	if before != after {
		notify(in.updates.cursor)
		if announce && after != "" {
			pc.c.Announce(in.reading())
		}
		if in.inspect != nil {
			in.updates.call(in.inspect, after)
		}
	}
	if id != "" && in.activate != nil && pc.available() && in.updates.data.Peek() == data && (inOverlay || !pc.c.FocusInOverlay()) {
		if in.spark && in.inspect != nil && (before != after || pc.hasPending()) {
			pc.queuePending(id, data, inOverlay)
		} else {
			in.activate(id)
		}
	}
}

// Key activation can bypass the selection step that updates ptr.Held.
func (pc *plotController) resetPress() {
	pc.held, pc.releaseGate = false, plotRelease{}
	pc.in.pointer.Held, pc.in.pointer.Canceled = false, false
}

func (pc *plotController) cancel(off, blur bool) {
	pc.resetPress()
	if off || blur {
		pc.clearPending()
	}
	pc.last = plotEvent{}
	pc.dispatch(plotEvent{off: off, blur: blur, cancel: true})
}

func (pc *plotController) move(wx, wy float32, press, release, touch bool) {
	x, y, w, h, ok := paintutil.LocalPoint(pc.area, wx, wy)
	if !ok || !pc.available() {
		if pc.held {
			pc.cancel(true, false)
		}
		return
	}
	over := paintutil.Inside(x, y, w, h)
	if release && over && !pc.releaseGate.enabled {
		pc.cancel(true, false)
		return
	}
	moved := pc.in.pointer.UpdatePosition(wx, wy, w, h)
	if !press && !release && !moved {
		return
	}
	pc.last = plotEvent{x: x, y: y, w: w, h: h, over: over}
	// Only pointer hits depend on the last paint. End a touch scrub
	// even when the new layout has no painted coordinates yet.
	if over && *pc.in.paintedLayout != pc.in.owner.layoutRevision() {
		if release && touch && pc.in.spark {
			pc.cancel(false, false)
		} else {
			pc.in.pointer.AllowPress(pc.held, true)
			pc.bounds = ui.Rect{}
		}
		return
	}
	ev := pc.last
	ev.held, ev.press, ev.touch, ev.click, ev.moved = pc.held, press, touch, release && over, moved || press
	pc.dispatch(ev)
}

func (pc *plotController) onPointer(ev ui.PointerEvent) {
	if ev.Button != 0 || ev.Kind == ui.PointerCancel {
		if pc.held {
			pc.cancel(false, false)
		}
		return
	}
	switch ev.Kind {
	case ui.PointerPress:
		pc.releaseGate.press()
		if !pc.available() {
			return
		}
		pc.held = true
	case ui.PointerMove:
		if !pc.held {
			return
		}
	case ui.PointerRelease:
		if !pc.held {
			return
		}
		pc.held = false
	}
	pc.move(ev.Window.X, ev.Window.Y, ev.Kind == ui.PointerPress, ev.Kind == ui.PointerRelease, ev.Pointer == ui.PointerTouch)
}

func (pc *plotController) onKey(key ui.KeyEvent) bool {
	if key.Mods != 0 || !pc.available() || !pc.area.Focused() {
		return false
	}
	ev := pc.last
	ev.held = pc.held
	switch key.Key {
	case ui.KeyHome:
		ev.key = chartcore.KeyHome
	case ui.KeyEnd:
		ev.key = chartcore.KeyEnd
	case ui.KeyEscape:
		if !pc.held && pc.in.owner.InspectedID() == "" {
			return false
		}
		pc.escape.Take()
		ev.key = chartcore.KeyEscape
	case ui.KeySpace, ui.KeyEnter:
		if key.Key == ui.KeySpace && !pc.in.spark {
			return true
		}
		if pc.in.activate == nil {
			return false
		}
		if mount.RepeatActivation(key) {
			return true
		}
		if key.Key == ui.KeyEnter && !pc.in.hasEnterTarget() {
			return false
		}
		ev.enter = true
	default:
		ev.key = pc.in.navigation(key.Key)
		if ev.key == chartcore.KeyNone {
			return false
		}
	}
	if ev.key == chartcore.KeyEscape || ev.enter {
		pc.resetPress()
		ev.held = false
	}
	pc.dispatch(ev)
	return true
}

func (in plotInput) bind(area ui.Element) *plotController {
	c := ui.Current()
	in.pointer.Rebind(in.owner)
	pc := &plotController{
		c:     c,
		in:    in,
		area:  area,
		gate:  overlay.TrackAvailability(area, in.disabled, nil),
		alive: true,
		host:  in.updates.host,
	}
	if in.spark && in.activate != nil && in.inspect != nil {
		pc.disProbe = paintutil.DisabledProbe(area)
		pc.pendingReq = ui.NewSignal[uint64](0).OwnedWrite()
		readers.WatchUint64(pc.pendingReq.Get, func(seq, prev uint64) {
			if seq == 0 || seq == prev || !pc.alive {
				return
			}
			overlay.AfterLayout(pc.c, func() {
				pc.flushNextPending()
			})
		})
	}
	pc.binding = mount.Bind(in.owner, func(old plotInspection) {
		if pc.host == in.updates.host && in.pointer.Retire(old, old.InspectedID()) {
			old.Inspect("")
		}
	})
	pc.releaseGate.bind(area)
	ui.OnCleanup(func() {
		pc.alive = false
		pc.area = ui.Element{}
		if pc.disProbe.Valid() {
			pc.disProbe.Remove()
		}
		pc.disProbe = ui.Element{}
		pc.clearPending()
	})
	ui.Watch(func() bool {
		return !pc.gate.Get().CanAct()
	}, func(off, prev bool) {
		if off && (prev != off && pc.area.Valid() && pc.area.LayoutBounds().W > 0 || in.disabled.Peek()) {
			pc.cancel(true, false)
		}
	})
	area.Focusable().Value(in.reading)
	area.OnPressOutside(func() {
		if pc.held {
			pc.cancel(false, false)
		}
	})
	area.OnFocus(func(focus bool) {
		if focus {
			return
		}
		if in.spark {
			pc.cancel(!pc.available(), true)
			return
		}
		if pc.held {
			pc.cancel(!pc.available(), false)
		}
		if pc.keyInspected != "" && pc.host == in.updates.host && in.owner.InspectedID() == pc.keyInspected {
			// Clear keyboard inspection on blur while keeping host Inspect calls.
			pc.dispatch(plotEvent{blur: true, key: chartcore.KeyEscape})
		}
	})
	area.OnHover(func(over bool) {
		if !over && !pc.held {
			in.pointer.Known = false
		}
		if !over && !pc.held && pc.last.over {
			pc.last = plotEvent{}
			pc.dispatch(pc.last)
		}
	})
	area.OnPointerMove(func(x, y float32) {
		if !pc.held {
			wx, wy := area.LocalToWindow(x, y)
			pc.move(wx, wy, false, false, false)
		}
	})
	area.OnPointer(pc.onPointer)
	area.OnKey(pc.onKey)
	pc.escape.Bind(area)
	return pc
}

func trendInput(area ui.Element, s *LineChartState, o LineChartOptions, disabled ui.Reader[bool], paint *lineChartPaint, reading func() string) {
	var ptr chartcore.PlotPointer
	in := plotInput{owner: s, updates: &s.updates, paintedLayout: &paint.layout, pointer: &ptr, disabled: disabled, inspect: o.OnInspect, activate: o.OnActivate, reading: reading, navigation: horizontalKeys}
	in.step = func(e plotEvent) (string, bool) {
		if e.enter {
			return s.InspectedID(), false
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
