package mount

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var busyShieldStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(100),
)

// bindBusy wires busy accessibility semantics, focus removal, TabStop
// suppression, a parent click-through shield, in-flight press release
// suppression, and Space/Enter/extra-key suppression onto el without binding
// el.Disabled. tabStop supplies the element's non-busy TabStop policy (pass
// prop.True for normally tabbable controls, or nil / prop.False for
// non-tabbable controls so exiting busy never promotes a TabStop(false)
// element into Tab order). A nil busy installs zero bindings.
func bindBusy(el ui.Element, busy prop.Bool, tabStop prop.Bool, keys ...ui.Key) {
	BindLockout(el, busy, busy, tabStop, keys...)
}

// BindLockout wires lockout and optional busy accessibility semantics onto el
// without installing a reactive el.Disabled binding. locked controls the input
// shield, focus removal, TabStop suppression, key suppression, and release
// guard; busy controls el.Busy when non-nil. When both are nil, zero bindings
// are installed.
func BindLockout(el ui.Element, locked, busy, tabStop prop.Bool, keys ...ui.Key) {
	if !el.Valid() {
		return
	}
	if locked == nil {
		locked = busy
	}
	if locked == nil {
		return
	}
	if busy != nil {
		el.Busy(busy)
	}
	el.AccessDisabled(locked)
	el.Children(func() {
		ui.ButtonBase().
			Style(busyShieldStyle).
			Disabled(true).
			AccessHidden(true).
			Hidden(func() bool { return !locked() })
	})

	c := ui.Current()
	alive := Alive()
	disSentinel := paintutil.DisabledProbe(el)
	var pointerPressed bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerPressed = ev.Button == 0
		case ui.PointerRelease:
			wasPressed := pointerPressed
			pointerPressed = false
			if ev.Button == 0 && wasPressed && ui.Untrack(locked) && !paintutil.DisabledNow(el, disSentinel) {
				// Block native pointerUp click dispatch for a press that began
				// before entering busy/locked without touching caller reactive
				// Disabled bindings, then restore immediately before paint.
				el.Disabled(true)
				c.Post(func() {
					if *alive && el.Valid() {
						el.Disabled(false)
					}
				})
			}
		case ui.PointerCancel:
			pointerPressed = false
		}
	})

	hidden := c.WindowHidden()
	var (
		initialized bool
		wasLocked   bool
		lastTab     bool
	)
	readers.WatchInt(func() int {
		_ = hidden.Get()
		isLocked := locked()
		wantTab := !isLocked && prop.ReadBool(tabStop)
		state := 0
		if isLocked {
			state |= 1
			if el.Valid() && el.FocusWithin() {
				state |= 2
			}
		}
		if wantTab {
			state |= 4
		}
		return state
	}, func(next, _ int) {
		if !el.Valid() {
			return
		}
		isLocked := next&1 != 0
		focusWithin := next&2 != 0
		wantTab := next&4 != 0
		if !initialized {
			initialized = true
			wasLocked = isLocked
			lastTab = wantTab
			if isLocked {
				el.TabStop(false)
				if focusWithin {
					Blur(el)
				}
			} else if tabStop != nil {
				el.TabStop(wantTab)
			}
			return
		}
		if isLocked {
			if !wasLocked || lastTab {
				el.TabStop(false)
			}
		} else if tabStop != nil && (wasLocked || wantTab != lastTab) {
			el.TabStop(wantTab)
		}
		wasLocked = isLocked
		lastTab = wantTab
		if focusWithin {
			Blur(el)
		}
	})

	var extra []ui.Key
	if len(keys) > 0 {
		extra = append([]ui.Key(nil), keys...)
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		if !ui.Untrack(locked) || ev.Mods != 0 {
			return false
		}
		if ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter {
			return true
		}
		for _, k := range extra {
			if ev.Key == k {
				return true
			}
		}
		return false
	})
}

// MirrorString mirrors a controlled read source into a writable signal for
// native controls and returns a commit callback that delivers edits to apply
// and resynchronizes the signal from the source afterward.
func MirrorString(read func() string, apply func(string)) (*ui.Signal[string], func()) {
	if read == nil {
		read = readers.Empty
	}
	src := ui.NewMemo(read)
	v := ui.NewSignal(src.Peek())
	readers.WatchString(src.Get, func(next, _ string) {
		v.Set(next)
	})
	return v, func() {
		if apply != nil {
			apply(v.Peek())
		}
		v.Set(src.Peek())
	}
}

func finitePositive32(v float32) bool {
	return v > 0 && !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

// WatchSize observes el's laid-out size for finite positive dimensions using a
// 0.5-DIP change threshold. Only axes exceeding the threshold update last so
// height-only changes do not reset accumulated sub-threshold width deltas.
func WatchSize(el ui.Element, last *ui.Size, changed func(width, height bool)) {
	if !el.Valid() || changed == nil {
		return
	}
	if last == nil {
		var local ui.Size
		last = &local
	}
	sizeSig := el.Size()
	readers.WatchUint64(func() uint64 {
		sz := sizeSig.Get()
		return uint64(math.Float32bits(sz.Width))<<32 | uint64(math.Float32bits(sz.Height))
	}, func(bits, _ uint64) {
		w := math.Float32frombits(uint32(bits >> 32))
		h := math.Float32frombits(uint32(bits))
		wChanged := finitePositive32(w) && math.Abs(float64(w-last.Width)) > 0.5
		hChanged := finitePositive32(h) && math.Abs(float64(h-last.Height)) > 0.5
		if !wChanged && !hChanged {
			return
		}
		if wChanged {
			last.Width = w
		}
		if hChanged {
			last.Height = h
		}
		changed(wChanged, hChanged)
	})
}

// AfterFirstLayout waits across one display frame so layout commits before
// invoking fn once. Unmounting the current reactive owner or calling cancel
// aborts the pending callback cleanly.
func AfterFirstLayout(fn func()) (cancel func()) {
	if fn == nil {
		return noopCancel
	}
	var (
		loop     *ui.FrameLoop
		canceled bool
		step     int
	)
	cancel = func() {
		canceled = true
		if loop != nil {
			loop.Stop()
			loop = nil
		}
	}
	ui.OnCleanup(cancel)
	loop = ui.OnFrame(func(_ ui.Frame) bool {
		if canceled {
			loop = nil
			return false
		}
		if step == 0 {
			step = 1
			return true
		}
		loop = nil
		canceled = true
		fn()
		return false
	})
	return cancel
}

// RestoreDisclosureFocus restores keyboard focus to trigger when open
// transitions from true to false while focus was inside body and disabled is
// not active.
func RestoreDisclosureFocus(open *ui.Signal[bool], body, trigger ui.Element, disabled ui.Reader[bool]) {
	if open == nil {
		return
	}
	alive := true
	ui.OnCleanup(func() { alive = false })
	hadFocus := body.Valid() && open.Peek() && ui.Untrack(body.FocusWithin)
	if body.Valid() {
		readers.WatchBool(body.FocusWithin, func(in, _ bool) {
			if !alive {
				return
			}
			if open.Peek() {
				hadFocus = in
			}
		})
	}
	readers.WatchBool(open.Get, func(next, prev bool) {
		if !alive {
			return
		}
		if prev && !next {
			inBody := hadFocus || (body.Valid() && ui.Untrack(body.FocusWithin))
			hadFocus = false
			if !inBody || !trigger.Valid() {
				return
			}
			if !readers.IsNil(disabled) && disabled.Peek() {
				return
			}
			trigger.Focus()
			return
		}
		if next && body.Valid() {
			hadFocus = ui.Untrack(body.FocusWithin)
		}
	})
}

func stringIdentity(k string) string { return k }

// ForStrings mounts a keyed list over string keys on a single shared
// ui.For[string, string] instantiation.
func ForStrings(keys func() []string, row func(string)) {
	if keys == nil || row == nil {
		return
	}
	ui.For(keys, stringIdentity, row)
}
