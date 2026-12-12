package meter

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func snapshotSource[V ContextSnapshotSource](v V) (func() ContextSnapshot, bool) {
	var read func() ContextSnapshot
	switch x := any(v).(type) {
	case ContextSnapshot:
		snap := cloneContextSnapshot(x)
		return func() ContextSnapshot { return snap }, false
	case func() ContextSnapshot:
		read = x
	case *ui.Signal[ContextSnapshot]:
		if x != nil {
			read = x.Get
		}
	case *ui.Memo[ContextSnapshot]:
		if x != nil {
			read = x.Get
		}
	case *ui.Async[ContextSnapshot]:
		if x != nil {
			read = x.Get
		}
	}
	if read == nil {
		return func() ContextSnapshot { return ContextSnapshot{} }, false
	}
	m := ui.NewMemoFunc(func() ContextSnapshot { return cloneContextSnapshot(read()) }, nil)
	return m.Get, true
}

func optCompaction(static ContextCompaction, fn func() ContextCompaction) (read func() ContextCompaction, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() ContextCompaction {
			c := fn()
			c.Targets = slices.Clone(c.Targets)
			return c
		}, nil)
		return m.Get, true
	}
	snap := static
	snap.Targets = slices.Clone(snap.Targets)
	return func() ContextCompaction { return snap }, false
}

type hostProbe struct {
	c             *ui.Context
	palette       paintutil.ScopedTokens
	disPulse      *ui.Signal[uint64]
	ownDisabled   func() bool
	syncDisProbe  ui.Element
	disabled      bool
	wasDisabled   bool
	needsReenWake bool
	alive         bool
	postGen       uint64
	pending       bool
	pendingReen   bool
	latestHasOv   bool
	latestOv      ui.Theme
}

func attachHostProbe(el ui.Element, ownDisabled func() bool) *hostProbe {
	c := ui.Current()
	base := theme.TokensOf()
	initOv := paintutil.InitialThemeOverride(base.Peek())
	p := &hostProbe{
		c:           c,
		palette:     paintutil.ScopedTokens{Base: base, Override: ui.NewSignal[*ui.Theme](initOv).OwnedWrite()},
		disPulse:    ui.NewSignal[uint64](0).OwnedWrite(),
		ownDisabled: ownDisabled,
		alive:       true,
	}
	if initOv != nil {
		p.latestHasOv = true
		p.latestOv = *initOv
	}
	var paintProbe ui.Element
	ui.OnCleanup(func() {
		p.alive = false
		p.postGen++
		p.syncDisProbe.Remove()
		paintProbe.Remove()
	})
	if !el.Valid() {
		return p
	}
	el.Children(func() {
		p.syncDisProbe = ui.Box().
			Style(paintutil.DisabledStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)

		paintProbe = ui.Box().
			Style(paintutil.ProbeStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(pt *ui.Painter, _ ui.Rect) {
				if !p.alive {
					return
				}
				d := pt.Disabled() && (p.ownDisabled == nil || !ui.Untrack(p.ownDisabled))
				var nt *ui.Theme
				if paintProbe.Valid() {
					paintProbe.Children(func() {
						nt = ui.Untrack(c.Theme)
					})
				}
				if nt == nil {
					nt = pt.Theme()
				}
				hasOv := false
				var ovVal ui.Theme
				if nt != nil {
					if curBase := p.palette.Base.Peek(); !paintutil.MatchesNativeTheme(nt, curBase) {
						hasOv = true
						ovVal = *nt
					}
				}
				p.recordSample(d, hasOv, ovVal)
			})
	})
	return p
}

func (p *hostProbe) recordSample(d bool, hasOv bool, ovVal ui.Theme) {
	if !p.alive {
		return
	}
	p.disabled = d
	p.latestHasOv = hasOv
	p.latestOv = ovVal

	// Only notify via Post on true->false re-enable when a running animation
	// needs to wake up after a disable transition (never on false->true or idle).
	if !d && p.wasDisabled {
		p.wasDisabled = false
		if p.needsReenWake {
			p.pendingReen = true
		}
	}

	curOv := p.palette.Override.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	if (!ovDiff && !p.pendingReen) || p.pending {
		return
	}
	p.pending = true
	gen := p.postGen
	p.c.Post(func() {
		p.pending = false
		if !p.alive || gen != p.postGen {
			return
		}
		if p.pendingReen {
			p.pendingReen = false
			p.disPulse.Set(p.disPulse.Peek() + 1)
		}
		committedOv := p.palette.Override.Peek()
		if p.latestHasOv {
			if committedOv == nil || *committedOv != p.latestOv {
				cp := p.latestOv
				p.palette.Override.Set(&cp)
			}
		} else if committedOv != nil {
			p.palette.Override.Set(nil)
		}
	})
}

// SyncDisabled checks the current disabled state of the host and its ancestors.
func (p *hostProbe) SyncDisabled() bool {
	if p == nil {
		return false
	}
	if p.syncDisProbe.Valid() {
		_, _, ok := p.syncDisProbe.WindowToLocal(0, 0)
		return !ok
	}
	return p.disabled
}

// SetNeedsReenableWake controls whether re-enabling the host wakes the drawing.
func (p *hostProbe) SetNeedsReenableWake(on bool) {
	if p != nil {
		p.needsReenWake = on
		if !on {
			p.pendingReen = false
		}
	}
}

func (p *hostProbe) notifyDisabledSync() {
	if p == nil || !p.alive {
		return
	}
	p.wasDisabled = true
	p.pendingReen = false
	p.disPulse.Set(p.disPulse.Peek() + 1)
}

// Disabled returns the disabled state observed by the host.
func (p *hostProbe) Disabled() ui.Reader[bool] {
	return readers.Pair[bool]{
		Read: func() bool {
			_ = p.disPulse.Get()
			return p.SyncDisabled()
		},
		Sample: func() bool {
			return p.SyncDisabled()
		},
	}
}

type meterAvailability struct {
	disabled, paused, instant ui.Reader[bool]
	unavailable               func() bool
}

// Inactive or clipped meters stop moving but still accept inspection. Input
// must sample the host synchronously even before its next paint.
func (p *hostProbe) availability(root ui.Element, own func() bool, reduced ui.Reader[bool]) meterAvailability {
	hidden, active := p.c.WindowHidden(), p.c.WindowActive()
	inView := root.InView(ui.InViewOptions{})
	ancestor := p.Disabled()
	disabled := readers.Pair[bool]{
		Read: func() bool {
			local, inherited := own(), ancestor.Get()
			return local || inherited
		},
		Sample: func() bool { return ui.Untrack(own) || p.SyncDisabled() },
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
	probe      *hostProbe
	alive      *bool
	stillAlive func() bool
	onDisable  func()
	loop       *ui.FrameLoop
}

func newSyncDisableWatcher(probe *hostProbe, alive *bool, stillAlive func() bool, onDisable func()) *syncDisableWatcher {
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
	if w.probe != nil && w.probe.SyncDisabled() {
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
		if w.probe != nil && w.probe.SyncDisabled() {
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
	ui.WatchFunc(read, func(items, _ []metercore.TrackItem) {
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
