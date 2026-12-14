package meter

import (
	"reflect"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var zeroContextSnapshot ContextSnapshot

func floatSource(value any) (func() float64, bool) {
	switch v := value.(type) {
	case float64:
		return readers.Fixed(v), false
	case float32:
		return readers.Fixed(float64(v)), false
	case int:
		return readers.Fixed(float64(v)), false
	case func() float64:
		if v != nil {
			m := ui.NewMemo(v)
			return m.Get, true
		}
		return readers.Fixed(0.0), false
	case ui.Reader[float64]:
		if !readers.IsNil(v) {
			return v.Get, true
		}
		return readers.Fixed(0.0), false
	default:
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Float32, reflect.Float64:
			return readers.Fixed(rv.Float()), false
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return readers.Fixed(float64(rv.Int())), false
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			return readers.Fixed(float64(rv.Uint())), false
		default:
			return readers.Fixed(0.0), false
		}
	}
}

func snapshotReader(read func() ContextSnapshot) func() *ContextSnapshot {
	if read == nil {
		return func() *ContextSnapshot { return &zeroContextSnapshot }
	}
	m := ui.NewMemoFunc(func() *ContextSnapshot {
		v := cloneContextSnapshot(read())
		return &v
	}, nil)
	return func() *ContextSnapshot {
		if snap := m.Get(); snap != nil {
			return snap
		}
		return &zeroContextSnapshot
	}
}

// observeHostDisabled mounts a passive layout-and-transform probe on root
// without touching root's own Disabled binding. The returned reader updates
// during layout before paint so active transitions settle on the same frame,
// while the synchronous check reads inherited disabled state immediately
// inside input handlers before layout runs.
func observeHostDisabled(root ui.Element) (ui.Reader[bool], func() bool) {
	probe, ok := paintutil.PassiveLeaf(root, paintutil.WatchDisabledStyle)
	if !ok {
		return readers.FlagOf(prop.False), func() bool { return !root.Valid() }
	}
	sz := probe.Size()
	reactive := ui.NewMemo(func() bool {
		return sz.Get().Width > 0
	})
	syncCheck := func() bool {
		if !root.Valid() || !probe.Valid() {
			return true
		}
		if _, _, ok := root.WindowToLocal(0, 0); ok {
			return paintutil.DisabledNow(root, probe)
		}
		return reactive.Peek()
	}
	ui.OnCleanup(func() {
		root = ui.Element{}
		probe = ui.Element{}
	})
	return reactive, syncCheck
}

type hostAvailability struct {
	reduced          ui.Reader[bool]
	disabled         ui.Reader[bool]
	syncDis          func() bool
	paused           ui.Reader[bool]
	instant          ui.Reader[bool]
	unavailable      func() bool
	inputUnavailable func() bool
	inView           ui.Reader[bool]
}

// observeAvailability wires scoped reduced-motion, passive disabled sensing,
// visibility, and window activity for a meter root without touching root's own
// Disabled property or starting any idle frame loop.
func observeAvailability(root ui.Element) hostAvailability {
	c := ui.Current()
	reduced := motion.Reduced(false)
	hostDis, syncDis := observeHostDisabled(root)
	return buildAvailability(c, root, reduced, hostDis, syncDis)
}

func buildAvailability(c *ui.Context, root ui.Element, reduced, hostDis ui.Reader[bool], syncDis func() bool) hostAvailability {
	hidden, active := c.WindowHidden(), c.WindowActive()
	inView := root.InView(ui.InViewOptions{})
	paused := readers.Pair[bool]{
		Read: func() bool {
			dis, wh, wa, iv := hostDis.Get(), hidden.Get(), active.Get(), inView.Get()
			return dis || wh || !wa || !iv
		},
		Sample: func() bool {
			return hostDis.Peek() || syncDis() || hidden.Peek() || !active.Peek() || !inView.Peek()
		},
	}
	instant := readers.Pair[bool]{
		Read: func() bool {
			red, pause := reduced.Get(), paused.Get()
			return red || pause
		},
		Sample: func() bool { return reduced.Peek() || paused.Peek() },
	}
	unavailable := func() bool {
		return syncDis() || hidden.Peek()
	}
	inputUnavailable := func() bool {
		ui.Flush()
		return syncDis() || hidden.Peek()
	}
	return hostAvailability{
		reduced:          reduced,
		disabled:         hostDis,
		syncDis:          syncDis,
		paused:           paused,
		instant:          instant,
		unavailable:      unavailable,
		inputUnavailable: inputUnavailable,
		inView:           inView,
	}
}

type meterActionOpts struct {
	unavailable func() bool
	token       func() uint64 // non-zero while actionable; pointer presses require matching token on release
	pressed     func(bool)
	stale       func()
}

// bindMeterAction guards an internal child control using mount.GuardTargetRelease
// to lock non-zero target tokens independently across pointer and Space presses,
// preserving press-cancel visual feedback and stale-target focus recovery.
func bindMeterAction(el ui.Element, alive *bool, opts meterActionOpts, onActivate func()) {
	if !el.Valid() || onActivate == nil {
		return
	}
	setPressed := func(on bool) {
		if opts.pressed != nil {
			opts.pressed(on)
		}
	}
	isUnavail := func() bool {
		return opts.unavailable != nil && opts.unavailable()
	}
	sampleToken := func() uint64 {
		if opts.token == nil {
			return 1
		}
		return opts.token()
	}

	blocked := mount.GuardTargetRelease(el, nil, func() func() bool {
		if !*alive || isUnavail() {
			return readers.False
		}
		expected := sampleToken()
		if expected == 0 {
			return readers.False
		}
		return func() bool {
			if !*alive || isUnavail() {
				return false
			}
			if sampleToken() != expected {
				if opts.stale != nil {
					opts.stale()
				}
				return false
			}
			return true
		}
	})

	if opts.pressed != nil {
		mount.ObservePress(el, func(down bool) {
			if !*alive {
				return
			}
			if !down {
				setPressed(false)
				return
			}
			setPressed(!isUnavail() && sampleToken() != 0)
		})
		el.OnPointer(func(ev ui.PointerEvent) {
			if !*alive {
				return
			}
			if ev.Kind == ui.PointerCancel || (ev.Kind == ui.PointerPress && ev.Button != 0) {
				setPressed(false)
			}
		})
	}

	el.OnClick(func() {
		setPressed(false)
		if blocked() || !*alive || isUnavail() {
			return
		}
		if sampleToken() == 0 {
			if opts.stale != nil {
				opts.stale()
			}
			return
		}
		onActivate()
	})
}

// inspectionController wraps metercore.InspectionState with scalar revision
// signals for fine-grained track, legend, and grid highlights.
type inspectionController struct {
	core          metercore.InspectionState
	pinnedGen     *ui.Signal[uint64]
	hoverFocusGen *ui.Signal[uint64]
	hoveredKey    metercore.ItemKey
	hasHovered    bool
	focusedKey    metercore.ItemKey
	hasFocused    bool
}

func newInspectionController() *inspectionController {
	return &inspectionController{
		pinnedGen:     ui.NewSignal[uint64](0).OwnedWrite(),
		hoverFocusGen: ui.NewSignal[uint64](0).OwnedWrite(),
	}
}

func (ic *inspectionController) bumpHoverFocus() {
	ic.hoverFocusGen.Set(ic.hoverFocusGen.Peek() + 1)
}

// SetHovered updates pointer inspection for the given item.
func (ic *inspectionController) SetHovered(key metercore.ItemKey, over bool) {
	if over {
		if !ic.hasHovered || ic.hoveredKey != key {
			ic.hoveredKey = key
			ic.hasHovered = true
			ic.bumpHoverFocus()
		}
		return
	}
	if ic.hasHovered && ic.hoveredKey == key {
		ic.hasHovered = false
		ic.bumpHoverFocus()
	}
}

// ClearHover clears the hovered item.
func (ic *inspectionController) ClearHover() {
	if ic.hasHovered {
		ic.hasHovered = false
		ic.bumpHoverFocus()
	}
}

// SetFocused updates keyboard inspection for the given item.
func (ic *inspectionController) SetFocused(key metercore.ItemKey, focused bool) {
	if focused {
		if !ic.hasFocused || ic.focusedKey != key {
			ic.focusedKey = key
			ic.hasFocused = true
			ic.bumpHoverFocus()
		}
		return
	}
	if ic.hasFocused && ic.focusedKey == key {
		ic.hasFocused = false
		ic.bumpHoverFocus()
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

func (ic *inspectionController) bindToggle(el ui.Element, alive *bool, key metercore.ItemKey, valid func() bool, unavailable func() bool) {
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
	mount.BindGuardedClick(el, func() bool {
		return *alive && !unavailable() && valid()
	}, func() {
		ic.Toggle(key)
	})
}

// Reset clears the current inspection state.
func (ic *inspectionController) Reset() {
	hadPin := ic.core.HasPinned()
	hadHF := ic.hasHovered || ic.hasFocused
	ic.core.Reset()
	ic.hasHovered = false
	ic.hasFocused = false
	if hadHF {
		ic.bumpHoverFocus()
	}
	if hadPin || hadHF {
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
	_ = ic.hoverFocusGen.Get()
	if disabled {
		return ic.core.Active(items, -1, -1)
	}
	hovered, focused := -1, -1
	for i, it := range items {
		if ic.hasHovered && it.Key == ic.hoveredKey {
			hovered = i
		}
		if ic.hasFocused && it.Key == ic.focusedKey {
			focused = i
		}
	}
	return ic.core.Active(items, hovered, focused)
}
