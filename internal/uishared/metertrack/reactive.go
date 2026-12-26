package metertrack

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func NormFloat64(v float64) uint64 {
	if math.IsNaN(v) {
		return math.Float64bits(math.NaN())
	}
	if v == 0 {
		return 0
	}
	return math.Float64bits(v)
}

func NormFloat32(v float32) uint32 {
	if math.IsNaN(float64(v)) {
		return math.Float32bits(float32(math.NaN()))
	}
	if v == 0 {
		return 0
	}
	return math.Float32bits(v)
}

type HostAvailability struct {
	Reduced          ui.Reader[bool]
	Disabled         ui.Reader[bool]
	DisabledNow      func() bool
	Instant          ui.Reader[bool]
	Unavailable      func() bool
	InputUnavailable func() bool
	InView           ui.Reader[bool]
}

// ObserveAvailability wires scoped reduced-motion, passive disabled sensing,
// visibility, and window activity for a meter root without touching root's own
// Disabled property or starting any idle frame loop.
func ObserveAvailability(root ui.Element) HostAvailability {
	reduced := motion.Reduced()
	hostDis, syncDis := mount.ObserveHostDisabled(root)
	// The layout probe already publishes inherited disablement before paint.
	// Track the viewport on a matching leaf so paint does not schedule a
	// second disabled notification after the meter has stopped.
	var gate *overlay.AvailabilityGate
	root.Children(func() {
		marker := mount.Text(nil, paintutil.CanvasStyle).AccessHidden(true).HitTest(paintutil.NoHit)
		gate = overlay.TrackAvailability(marker, hostDis, nil)
	})
	inView := readers.Pair[bool]{
		Read:   func() bool { return gate.Get().InView },
		Sample: func() bool { return gate.Peek().InView },
	}
	instant := readers.Pair[bool]{
		Read: func() bool {
			a := gate.Get()
			return reduced.Get() || a.Disabled || a.Hidden || a.Inactive || !a.InView
		},
		Sample: func() bool {
			a := gate.Peek()
			return reduced.Peek() || a.Disabled || syncDis() || a.Hidden || a.Inactive || !a.InView
		},
	}
	unavailable := func() bool {
		return syncDis() || gate.Peek().Hidden
	}
	inputUnavailable := func() bool {
		ui.Flush()
		return unavailable()
	}
	return HostAvailability{
		Reduced:          reduced,
		Disabled:         hostDis,
		DisabledNow:      syncDis,
		Instant:          instant,
		Unavailable:      unavailable,
		InputUnavailable: inputUnavailable,
		InView:           inView,
	}
}

type ActionOptions struct {
	Unavailable func() bool
	Token       func() uint64 // non-zero while actionable; pointer presses require matching token on release
	Pressed     func(bool)
	Stale       func()
}

// BindAction guards an internal child control using mount.GuardTargetRelease
// to lock non-zero target tokens independently across pointer and Space presses,
// preserving press-cancel visual feedback and stale-target focus recovery.
func BindAction(el ui.Element, alive *bool, opts ActionOptions, onActivate func()) {
	if !el.Valid() || onActivate == nil {
		return
	}
	setPressed := func(on bool) {
		if opts.Pressed != nil {
			opts.Pressed(on)
		}
	}
	isUnavail := func() bool {
		return opts.Unavailable != nil && opts.Unavailable()
	}
	sampleToken := func() uint64 {
		if opts.Token == nil {
			return 1
		}
		return opts.Token()
	}

	blocked := mount.GuardTargetRelease(el, func() func() bool {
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
				if opts.Stale != nil {
					opts.Stale()
				}
				return false
			}
			return true
		}
	})

	if opts.Pressed != nil {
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
			if opts.Stale != nil {
				opts.Stale()
			}
			return
		}
		onActivate()
	})
}

// InspectionController wraps metercore.InspectionState with scalar revision
// signals for fine-grained track, legend, and grid highlights.
type InspectionController struct {
	core             metercore.InspectionState
	pinnedGen        *ui.Signal[uint64]
	hoverFocusGen    *ui.Signal[uint64]
	hovered, focused inspectionSource
}

// A bound row owns its state through its mount lifetime. Direct callers
// share the nil owner and cannot clear a row with the same item key.
type inspectionSource struct {
	key    metercore.ItemKey
	owner  *bool
	active bool
}

func NewInspectionController() *InspectionController {
	return &InspectionController{
		pinnedGen:     ui.NewSignal[uint64](0).OwnedWrite(),
		hoverFocusGen: ui.NewSignal[uint64](0).OwnedWrite(),
	}
}

func (ic *InspectionController) bumpHoverFocus() {
	ic.hoverFocusGen.Set(ic.hoverFocusGen.Peek() + 1)
}

func (ic *InspectionController) inspect(dst *inspectionSource, owner *bool, key metercore.ItemKey, in bool) {
	if in {
		changed := !dst.active || dst.key != key
		*dst = inspectionSource{key: key, owner: owner, active: true}
		if changed {
			ic.bumpHoverFocus()
		}
	} else if dst.active && dst.key == key && dst.owner == owner {
		*dst = inspectionSource{}
		ic.bumpHoverFocus()
	}
}

// SetHovered updates pointer inspection for the given item.
func (ic *InspectionController) SetHovered(key metercore.ItemKey, over bool) {
	ic.inspect(&ic.hovered, nil, key, over)
}

// SetFocused updates keyboard inspection for the given item.
func (ic *InspectionController) SetFocused(key metercore.ItemKey, focused bool) {
	ic.inspect(&ic.focused, nil, key, focused)
}

// Toggle pins or unpins the selected item for inspection.
func (ic *InspectionController) Toggle(key metercore.ItemKey) {
	ic.core.Toggle(key)
	ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
}

// Escape belongs to the enclosing disclosure when nothing is pinned.
func (ic *InspectionController) Escape(unavailable func() bool) func(ui.KeyEvent) bool {
	return func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape || unavailable() {
			return false
		}
		hadPin := ic.core.HasPinned()
		if hadPin {
			ic.core.ClearPinned()
			ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
		}
		if ic.focused.active {
			ic.focused = inspectionSource{}
			ic.bumpHoverFocus()
		}
		return hadPin
	}
}

func (ic *InspectionController) bindToggle(el ui.Element, alive *bool, key metercore.ItemKey, valid func() bool, unavailable func() bool) {
	ui.OnCleanup(func() {
		*alive = false
		ic.inspect(&ic.hovered, alive, key, false)
		ic.inspect(&ic.focused, alive, key, false)
	})
	el.Focusable().Role(ui.RoleToggleButton).Checked(func() bool { return ic.IsPinned(key) })
	el.OnHover(func(in bool) {
		if *alive {
			ic.inspect(&ic.hovered, alive, key, in)
		}
	})
	el.OnFocus(func(in bool) {
		if *alive {
			ic.inspect(&ic.focused, alive, key, in)
		}
	})
	mount.BindGuardedClick(el, func() bool {
		return *alive && !unavailable() && valid()
	}, func() {
		ic.Toggle(key)
	})
}

// Reset clears the current inspection state.
func (ic *InspectionController) Reset() {
	hadPin := ic.core.HasPinned()
	hadHF := ic.hovered.active || ic.focused.active
	ic.core.Reset()
	ic.hovered = inspectionSource{}
	ic.focused = inspectionSource{}
	if hadHF {
		ic.bumpHoverFocus()
	}
	if hadPin || hadHF {
		ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
	}
}

// Follow the same ordered source for pin removal and the active index.
func (ic *InspectionController) Follow(alive *bool, read func() []metercore.TrackItem, disabled ui.Reader[bool]) *ui.Memo[int] {
	var nextItems []metercore.TrackItem
	readers.Watch(func() bool {
		nextItems = read()
		return false
	}, func() {
		if !*alive || !ic.core.HasPinned() {
			return
		}
		ic.core.Reconcile(nextItems)
		if !ic.core.HasPinned() {
			ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
		}
	})
	return ui.NewMemo(func() int {
		return ic.ActiveIndex(read(), disabled.Get())
	})
}

// IsPinned reports whether the specified item is pinned.
func (ic *InspectionController) IsPinned(key metercore.ItemKey) bool {
	_ = ic.pinnedGen.Get()
	return ic.core.IsPinned(key)
}

// ActiveIndex resolves the inspected item in the current track order.
func (ic *InspectionController) ActiveIndex(items []metercore.TrackItem, disabled bool) int {
	_ = ic.pinnedGen.Get()
	_ = ic.hoverFocusGen.Get()
	if disabled {
		return ic.core.Active(items, -1, -1)
	}
	hovered, focused := -1, -1
	for i, it := range items {
		if ic.hovered.active && it.Key == ic.hovered.key {
			hovered = i
		}
		if ic.focused.active && it.Key == ic.focused.key {
			focused = i
		}
	}
	return ic.core.Active(items, hovered, focused)
}
