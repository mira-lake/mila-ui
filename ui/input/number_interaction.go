package input

import (
	"math"
	"math/big"
	"strings"

	"github.com/egoist/mygo/ui"
)

// numberBinding applies an input action to this build's caller-owned value.
type numberBinding struct {
	*numberInputState
	value    *string
	onChange func(string)
}

func (b numberBinding) refreshHost() bool {
	if *b.value == b.shown {
		return false
	}
	b.adoptHost(*b.value)
	return true
}

func (b numberBinding) commit(v *big.Int, keepEditing bool) {
	clamped := b.clamp(v)
	formatted := formatExactDecimal(clamped, b.scale)
	changed := formatted != *b.value
	*b.value = formatted
	b.shown, b.draft = formatted, formatted
	b.v = clamped
	b.fault = numberFine
	b.nowF, b.nowFinite = exactDecimalFloat(clamped, b.scale)
	if !keepEditing {
		b.editing = false
		b.hasEditOrigin = false
		b.editOrigin = ""
	}
	if changed && b.onChange != nil {
		b.onChange(formatted)
	}
}

func (s *numberInputState) atLimit(direction int64) bool {
	if s.v == nil {
		return false
	}
	if direction < 0 {
		return s.min != nil && s.v.Cmp(s.min) <= 0
	}
	return s.max != nil && s.v.Cmp(s.max) >= 0
}

func (b numberBinding) stepButton(direction int64) {
	b.refreshHost()
	if !b.atLimit(direction) {
		b.addSteps(direction, false)
	}
}

func (b numberBinding) addSteps(mult int64, keepEditing bool) {
	next := new(big.Int).Mul(b.unit, big.NewInt(mult))
	if b.v != nil {
		next.Add(next, b.v)
	}
	b.commit(next, keepEditing)
}

func (b numberBinding) stepFromEditor(mult int64, useDraft bool) {
	if !b.refreshHost() && useDraft {
		v, f := parseExactDecimal(b.draft, b.scale)
		if f == numberFine && b.rangeFault(v) == numberFine {
			b.commit(v, true)
			// The caller can assign a different value in the draft callback.
			b.refreshHost()
		}
	}
	b.addSteps(mult, useDraft)
}

func (b numberBinding) enterEdit() {
	b.resetScrub()
	b.editing = true
	b.hasEditOrigin = true
	b.editOrigin = *b.value
	b.draft = b.canonical()
	b.pendingFocusEditor = true
}

func (b numberBinding) cancelEdit() {
	if b.refreshHost() {
		return
	}
	origin := b.canonical()
	if b.hasEditOrigin {
		origin = b.editOrigin
	}
	changed := *b.value != origin
	*b.value = origin
	b.adoptHost(origin)
	b.pendingFocusDisplay = true
	if changed && b.onChange != nil {
		b.onChange(origin)
	}
}

func (b numberBinding) finishEdit(restoreFocus, clamp bool) {
	if b.refreshHost() {
		return
	}
	trimmed := strings.TrimSpace(b.draft)
	if trimmed == "" {
		b.adoptHost(*b.value)
		if b.fault != numberFine {
			b.pendingFocusEditor = restoreFocus
			return
		}
	} else {
		v, f := parseExactDecimal(trimmed, b.scale)
		if f == numberFine && !clamp {
			f = b.rangeFault(v)
		}
		if f != numberFine {
			b.fault = f
			return
		}
		b.commit(v, false)
	}
	b.pendingFocusDisplay = restoreFocus
}

// HandleInput runs before the host builds. Keep the ordered events on the
// keyed frame until the host has supplied its current binding and options.
func (s *numberInputState) collectDisplayInput(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerDown, ui.InputPointerMove, ui.InputPointerUp:
		if ev.Button != 0 {
			return false
		}
	case ui.InputKeyDown:
		if ev.Mods != 0 && !(ev.Mods == ui.Shift && (ev.Key == ui.KeyUp || ev.Key == ui.KeyDown)) {
			return false
		}
		switch ev.Key {
		case ui.KeyHome:
			if s.min == nil {
				return false
			}
		case ui.KeyEnd:
			if s.max == nil {
				return false
			}
		case ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown, ui.KeyEnter, ui.KeySpace:
		default:
			return false
		}
	default:
		return false
	}
	s.displayEvents = append(s.displayEvents, ev)
	return true
}

func (b numberBinding) applyDisplayInput(ev ui.InputEvent, scrub bool) {
	b.refreshHost()
	switch ev.Kind {
	case ui.InputPointerDown:
		b.scrubbing = true
		b.scrubMoved = false
		b.scrubStartX = ev.X
		b.scrubBase = new(big.Int)
		if b.v != nil {
			b.scrubBase.Set(b.v)
		}
	case ui.InputPointerMove:
		if b.scrubbing && scrub {
			b.scrubTo(ev.X, ev.Mods)
		}
	case ui.InputPointerUp:
		edit := b.scrubbing && !b.scrubMoved && !ev.Canceled
		b.resetScrub()
		if edit {
			b.enterEdit()
		}
	case ui.InputKeyDown:
		switch ev.Key {
		case ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown:
			mult := int64(1)
			if ev.Key == ui.KeyPageUp || ev.Key == ui.KeyPageDown || ev.Mods == ui.Shift {
				mult = 10
			}
			if ev.Key == ui.KeyDown || ev.Key == ui.KeyPageDown {
				mult = -mult
			}
			b.addSteps(mult, false)
		case ui.KeyHome:
			if b.min != nil {
				b.commit(b.min, false)
			}
		case ui.KeyEnd:
			if b.max != nil {
				b.commit(b.max, false)
			}
		case ui.KeyEnter, ui.KeySpace:
			b.enterEdit()
		}
	}
}

func (b numberBinding) scrubTo(x float32, mods ui.Modifiers) {
	dx := float64(x - b.scrubStartX)
	if math.IsNaN(dx) || math.IsInf(dx, 0) || (!b.scrubMoved && math.Abs(dx) < 4) {
		return
	}
	b.scrubMoved = true
	steps := int64(min(1e9, max(-1e9, math.Round(dx/8))))
	if mods&ui.Shift != 0 {
		steps *= 10
	}
	next := new(big.Int).Mul(b.unit, big.NewInt(steps))
	next.Add(b.scrubBase, next)
	b.commit(next, false)
}
