package overlay

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
)

// PointerMoved compares two window-space samples with a per-axis tolerance.
// Callers decide when layout permits recording a sample and who owns hover.
func PointerMoved(x, y, previousX, previousY float32, tolerance float64) bool {
	if tolerance == 0 {
		return x != previousX || y != previousY
	}
	return math.Abs(float64(x-previousX)) > tolerance || math.Abs(float64(y-previousY)) > tolerance
}

// TextKeyComposing reads IME state inside the originating editor's active OnTextKey callback.
// The official SDK uses the supplied fallback.
func TextKeyComposing(k ui.TextKey, snapshot bool) bool {
	marked, _ := TextKeyComposingState(k, snapshot)
	return marked
}

// TextKeyComposingState reads the active editor callback's IME state and
// reports whether the SDK supplied a live value.
func TextKeyComposingState(k ui.TextKey, snapshot bool) (marked, live bool) {
	if probe, ok := any(k).(interface{ Composing() bool }); ok {
		return probe.Composing(), true
	}
	return snapshot, false
}

// PreeditTracker follows one text field's marked text and the shortcuts it owns.
// Obtain it from TrackPreedit each build.
type PreeditTracker struct {
	marked      bool
	chords      []preeditChord
	pressed     []preeditPress // observed before the SDK routes a batch
	waiting     []preeditPress // remaining presses in a batch being delivered
	newBatch    bool
	delivered   bool
	keepWaiting bool
}

type preeditChord struct {
	mods ui.Modifiers
	key  ui.Key
}

type preeditPress struct {
	preeditChord
	marked bool
}

// TrackPreedit installs the field's ObserveInput callback. It samples native
// composition each build and follows surface edits until the next build.
func TrackPreedit(field ui.Element) *PreeditTracker {
	return TrackPreeditOn(field, field, nil)
}

// TrackPreeditOn samples field and installs the observer on surface, which
// may be the field or its enclosing frame. If supplied, after receives each
// surface event with the mark updated for that event.
func TrackPreeditOn(field, surface ui.Element, after func(ui.InputEvent, bool)) *PreeditTracker {
	p := ui.Local(field, "preedit-tracker", func() PreeditTracker { return PreeditTracker{} })
	if p == nil {
		return &PreeditTracker{}
	}
	p.marked = field.Composing()
	if !field.Focused() || field.IsDisabled() {
		p.pressed = p.pressed[:0]
		p.waiting = p.waiting[:0]
	}
	p.keepWaiting = p.delivered
	p.delivered = false
	p.newBatch = true
	p.chords = p.chords[:0]
	if after == nil {
		surface.ObserveInput(p.observe)
	} else {
		surface.ObserveInput(func(ev ui.InputEvent) {
			p.observe(ev)
			after(ev, p.marked)
		})
	}
	return p
}

func (p *PreeditTracker) observe(ev ui.InputEvent) {
	switch ev.Kind {
	case ui.InputCompose:
		p.marked = ev.Text != ""
	case ui.InputText, ui.InputCommand:
		// A native text field commits its marked range before an edit command.
		p.marked = false
	case ui.InputKeyDown:
		chord := preeditChord{ev.Mods, ev.Key}
		if !slices.Contains(p.chords, chord) {
			return
		}
		if p.newBatch {
			// A drag or another native action may have taken an observed key.
			p.pressed = p.pressed[:0]
			if !p.keepWaiting {
				p.waiting = p.waiting[:0]
			}
			p.newBatch = false
		}
		p.pressed = append(p.pressed, preeditPress{chord, p.marked})
	}
}

// Composing reports the mark at this key in the field's OnTextKey callback.
// Returning true for a marked Enter keeps it out of a coalesced native submit.
func (p *PreeditTracker) Composing(k ui.TextKey) bool {
	return TextKeyComposing(k, p.marked)
}

// Marked reports whether an IME composition marked range is currently active.
func (p *PreeditTracker) Marked() bool { return p.marked }

// PendingShortcut reports whether a press observed on the field still awaits
// delivery. A retiring focus scope can drain its own keys without claiming
// shortcuts pressed on the control that now has focus.
func (p *PreeditTracker) PendingShortcut(mods ui.Modifiers, key ui.Key) bool {
	chord := preeditChord{mods, key}
	for _, batch := range [...][]preeditPress{p.pressed, p.waiting} {
		for _, press := range batch {
			if press.preeditChord == chord {
				return true
			}
		}
	}
	return false
}

// Shortcut claims an exact chord in scope and reports an ordinary press seen
// by the tracked field. Use the field or an enclosing focus scope. Call it
// each build before any other native binding for the chord.
// Scoped shortcuts precede OnTextKey and may arrive a build apart even when
// both keys were pressed before the same build.
func (p *PreeditTracker) Shortcut(scope ui.Element, mods ui.Modifiers, key ui.Key) bool {
	chord := preeditChord{mods, key}
	p.chords = append(p.chords, chord)
	if !scope.Shortcut(mods, key) {
		return false
	}
	p.waiting = append(p.waiting, p.pressed...)
	p.pressed = p.pressed[:0]
	for i, press := range p.waiting {
		if press.preeditChord == chord {
			p.waiting = slices.Delete(p.waiting, i, i+1)
			p.delivered = true
			return !press.marked
		}
	}
	// Focus may have moved here since the press in another field.
	return false
}

// Preedit holds the fallback snapshot for use inside the editor's active OnTextKey callback.
type Preedit bool

// Enter reports whether the key confirms the active composition.
func (p Preedit) Enter(k ui.TextKey) bool {
	return k.Key == ui.KeyEnter && TextKeyComposing(k, bool(p))
}

// Escape reports whether an unmodified Escape belongs to the active composition.
func (p Preedit) Escape(k ui.TextKey) bool {
	return k.Key == ui.KeyEscape && k.Mods == 0 && TextKeyComposing(k, bool(p))
}

// TakePreeditSubmit consumes the previous editor event's submit suppression.
func TakePreeditSubmit(pending *bool) bool {
	value := *pending
	*pending = false
	return value
}

// SearchRow aligns the editor and adjacent controls in a popup search header.
func SearchRow(c *ui.Context, height, gap float32) ui.Element {
	return ui.Row(c).Height(height).Gap(gap).AlignItems(ui.Center)
}
