package meter

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// ContextSnapshotSource accepts a static ContextSnapshot or a reactive source
// returning one.
type ContextSnapshotSource interface {
	ContextSnapshot | func() ContextSnapshot | *ui.Signal[ContextSnapshot] | *ui.Memo[ContextSnapshot] | *ui.Async[ContextSnapshot]
}

func cloneContextSnapshot(v ContextSnapshot) ContextSnapshot {
	v.Categories = slices.Clone(v.Categories)
	return v
}

// Untracked initial reads can precede the first asynchronous publication.
// In a binding, Get still suspends the reader until that publication.
func (v *ContextSnapshot) orZero() ContextSnapshot {
	if v == nil {
		return ContextSnapshot{}
	}
	return *v
}

func (v *ContextCompaction) orZero() ContextCompaction {
	if v == nil {
		return ContextCompaction{}
	}
	return *v
}

func snapshotSource(v any) (func() ContextSnapshot, bool) {
	read, dynamic := readers.CloneSource(v, cloneContextSnapshot)
	if !dynamic {
		return read, false
	}
	snap := ui.NewMemoFunc(func() *ContextSnapshot { v := read(); return &v }, nil)
	return func() ContextSnapshot { return snap.Get().orZero() }, true
}

func optCompaction(static ContextCompaction, fn func() ContextCompaction) (func() ContextCompaction, bool) {
	if fn == nil {
		static.Targets = slices.Clone(static.Targets)
		return readers.Fixed(static), false
	}
	snap := ui.NewMemoFunc(func() *ContextCompaction {
		c := fn()
		c.Targets = slices.Clone(c.Targets)
		return &c
	}, nil)
	return func() ContextCompaction { return snap.Get().orZero() }, true
}

// A meter pauses before paint, while a disabled edge on an idle track must
// not request a frame. Publish only to stop live motion or resume compaction.
type motionHost struct {
	*paintutil.HostProbe
	pulse         *ui.Signal[uint64]
	c             *ui.Context
	alive, resume bool
}

func observeMotion(el ui.Element) *motionHost {
	p := &motionHost{alive: true, c: ui.Current(), HostProbe: paintutil.NewHostProbe(false, nil, nil), pulse: ui.NewSignal[uint64](0).OwnedWrite()}
	ui.OnCleanup(func() { p.alive = false })
	p.Attach(el)
	return p
}

func (p *motionHost) disabled() bool {
	p.pulse.Get()
	return p.IsDisabledSync()
}

func (p *motionHost) notifyDisabledSync() {
	p.pulse.Set(p.pulse.Peek() + 1)
	if !p.resume || p.BeforePaint != nil {
		return
	}
	p.BeforePaint = func() {
		if !p.IsDisabledSync() {
			p.BeforePaint = nil
			if p.resume {
				p.c.Post(func() {
					if p.alive && p.resume && !p.IsDisabledSync() {
						p.pulse.Set(p.pulse.Peek() + 1)
					}
				})
			}
		}
	}
}

func bindAccess(root ui.Element, read func() bool, dynamic, initial bool) {
	if dynamic {
		root.AccessDisabled(read)
	} else if initial {
		root.AccessDisabled(true)
	}
}

func bindDisabled(inner ui.Element, read func() bool, dynamic, initial bool) {
	if dynamic {
		inner.Disabled(read)
	} else if initial {
		inner.Disabled(true)
	}
}

type meterAvailability struct {
	disabled, paused, instant ui.Reader[bool]
	unavailable               func() bool
}

// Inactive or clipped meters stop moving but still accept inspection. Input
// must sample the host synchronously even before its next paint.
func (p *motionHost) availability(root ui.Element, own func() bool, reduced ui.Reader[bool]) meterAvailability {
	c := ui.Current()
	hidden, active := c.WindowHidden(), c.WindowActive()
	inView := root.InView(ui.InViewOptions{})
	disabled := readers.Pair[bool]{
		Read: func() bool {
			local, inherited := own(), p.disabled()
			return local || inherited
		},
		Sample: func() bool { return ui.Untrack(own) || p.IsDisabledSync() },
	}
	paused := readers.Pair[bool]{
		Read: func() bool {
			dis, wh, wa, iv := disabled.Get(), hidden.Get(), active.Get(), inView.Get()
			return dis || wh || !wa || !iv
		},
		Sample: func() bool { return disabled.Peek() || hidden.Peek() || !active.Peek() || !inView.Peek() },
	}
	instant := readers.Pair[bool]{
		Read: func() bool {
			red, pause := reduced.Get(), paused.Get()
			return red || pause
		},
		Sample: func() bool { return reduced.Peek() || paused.Peek() },
	}
	return meterAvailability{
		disabled: disabled, paused: paused, instant: instant,
		unavailable: func() bool { return disabled.Peek() || hidden.Peek() },
	}
}

// syncDisableWatcher lazily runs a pre-paint FrameLoop only while a component
// has active motion or timers, settling them synchronously inside e.loops
// before e.motion.tick and e.paint when an ancestor becomes Disabled.
type syncDisableWatcher struct {
	probe      *motionHost
	alive      *bool
	stillAlive func() bool
	onDisable  func()
	loop       *ui.FrameLoop
}

func newSyncDisableWatcher(probe *motionHost, alive *bool, stillAlive func() bool, onDisable func()) *syncDisableWatcher {
	w := &syncDisableWatcher{
		probe:      probe,
		alive:      alive,
		stillAlive: stillAlive,
		onDisable:  onDisable,
	}
	ui.OnCleanup(func() {
		if w.loop != nil {
			w.loop.Stop()
			w.loop = nil
		}
	})
	return w
}

// Start starts checking for changes in inherited availability.
func (w *syncDisableWatcher) Start() {
	if w == nil || !*w.alive {
		return
	}
	if w.probe != nil && w.probe.IsDisabledSync() {
		w.probe.notifyDisabledSync()
		if w.onDisable != nil {
			w.onDisable()
		}
		w.Stop()
		return
	}
	if w.loop != nil {
		w.loop.Start()
		if w.loop.Running() {
			return
		}
		w.loop = nil
	}
	w.loop = ui.OnFrame(func(ui.Frame) bool {
		if !*w.alive {
			return false
		}
		if w.probe != nil && w.probe.IsDisabledSync() {
			w.probe.notifyDisabledSync()
			if w.onDisable != nil {
				w.onDisable()
			}
			return false
		}
		if w.stillAlive != nil && !w.stillAlive() {
			return false
		}
		return true
	})
}

// Stop stops checking for changes in inherited availability.
func (w *syncDisableWatcher) Stop() {
	if w != nil && w.loop != nil {
		w.loop.Stop()
	}
}

// inspectionController wraps metercore.InspectionState with reactive hover,
// focus, and pin signals for fine-grained track, legend, and grid highlights.
type inspectionController struct {
	core       metercore.InspectionState
	pinnedGen  *ui.Signal[uint64]
	hoveredKey *ui.Signal[metercore.ItemKey]
	hasHovered *ui.Signal[bool]
	focusedKey *ui.Signal[metercore.ItemKey]
	hasFocused *ui.Signal[bool]
}

func newInspectionController() *inspectionController {
	return &inspectionController{
		pinnedGen:  ui.NewSignal[uint64](0).OwnedWrite(),
		hoveredKey: ui.NewSignal(metercore.ItemKey{}).OwnedWrite(),
		hasHovered: ui.NewSignal(false).OwnedWrite(),
		focusedKey: ui.NewSignal(metercore.ItemKey{}).OwnedWrite(),
		hasFocused: ui.NewSignal(false).OwnedWrite(),
	}
}

// SetHovered updates pointer inspection for the given item.
func (ic *inspectionController) SetHovered(key metercore.ItemKey, over bool) {
	if over {
		if !ic.hasHovered.Peek() || ic.hoveredKey.Peek() != key {
			ic.hoveredKey.Set(key)
			ic.hasHovered.Set(true)
		}
		return
	}
	if ic.hasHovered.Peek() && ic.hoveredKey.Peek() == key {
		ic.hasHovered.Set(false)
	}
}

// ClearHover clears the hovered item.
func (ic *inspectionController) ClearHover() {
	if ic.hasHovered.Peek() {
		ic.hasHovered.Set(false)
	}
}

// SetFocused updates keyboard inspection for the given item.
func (ic *inspectionController) SetFocused(key metercore.ItemKey, focused bool) {
	if focused {
		if !ic.hasFocused.Peek() || ic.focusedKey.Peek() != key {
			ic.focusedKey.Set(key)
			ic.hasFocused.Set(true)
		}
		return
	}
	if ic.hasFocused.Peek() && ic.focusedKey.Peek() == key {
		ic.hasFocused.Set(false)
	}
}

// Toggle pins or unpins the selected item for inspection.
func (ic *inspectionController) Toggle(key metercore.ItemKey) {
	ic.core.Toggle(key)
	ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
}

// Escape belongs to the enclosing disclosure when nothing is pinned.
func (ic *inspectionController) escape(unavailable func() bool) func(ui.KeyEvent) bool {
	return func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape || unavailable() || !ic.core.HasPinned() {
			return false
		}
		ic.core.ClearPinned()
		ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
		return true
	}
}

func (ic *inspectionController) bindToggle(el ui.Element, alive *bool, key metercore.ItemKey, readKey func() metercore.ItemKey, valid func(metercore.ItemKey) bool, unavailable func() bool) {
	el.Focusable().Role(ui.RoleToggleButton).Checked(func() bool { return ic.IsPinned(key) })
	el.OnHover(func(in bool) {
		if *alive {
			ic.SetHovered(key, in)
		}
	})
	el.OnFocus(func(in bool) {
		if *alive {
			ic.SetFocused(key, in)
		}
	})
	mount.BindOwnerClick(el, alive, mount.TrackOwner(readKey), valid, ic.Toggle, mount.ClickOptions{Unavailable: unavailable})
}

// Reset clears the current inspection state.
func (ic *inspectionController) Reset() {
	had := ic.core.HasPinned() || ic.hasHovered.Peek() || ic.hasFocused.Peek()
	ic.core.Reset()
	if ic.hasHovered.Peek() {
		ic.hasHovered.Set(false)
	}
	if ic.hasFocused.Peek() {
		ic.hasFocused.Set(false)
	}
	if had {
		ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
	}
}

// Follow the same ordered source for pin removal and the active index.
func (ic *inspectionController) follow(alive *bool, read func() []metercore.TrackItem, disabled ui.Reader[bool]) *ui.Memo[int] {
	readers.WatchFunc(read, func(items, _ []metercore.TrackItem) {
		if !*alive || !ic.core.HasPinned() {
			return
		}
		ic.core.Reconcile(items)
		if !ic.core.HasPinned() {
			ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
		}
	}, nil)
	return ui.NewMemo(func() int {
		return ic.ActiveIndex(read(), disabled.Get())
	})
}

// IsPinned reports whether the specified item is pinned.
func (ic *inspectionController) IsPinned(key metercore.ItemKey) bool {
	_ = ic.pinnedGen.Get()
	return ic.core.IsPinned(key)
}

// ActiveIndex resolves the inspected item in the current track order.
func (ic *inspectionController) ActiveIndex(items []metercore.TrackItem, disabled bool) int {
	_ = ic.pinnedGen.Get()
	hasH := ic.hasHovered.Get()
	hKey := ic.hoveredKey.Get()
	hasF := ic.hasFocused.Get()
	fKey := ic.focusedKey.Get()
	if disabled {
		return ic.core.Active(items, -1, -1)
	}
	hovered, focused := -1, -1
	for i, it := range items {
		if hasH && it.Key == hKey {
			hovered = i
		}
		if hasF && it.Key == fKey {
			focused = i
		}
	}
	return ic.core.Active(items, hovered, focused)
}
