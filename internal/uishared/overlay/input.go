package overlay

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ApplySearchRowFocus paints a focus cue around a popup search row while a
// descendant holds focus. Apply it to the row containing the input with its
// own focus ring disabled. Row borders and layout dimensions stay intact.
func ApplySearchRowFocus(tok theme.Tokens, row ui.Element, radius float32) ui.Element {
	if !row.FocusWithin() {
		return row
	}
	if tok.Mode == theme.AppearanceBlack {
		ring, width := tok.Focus.Ring, tok.Focus.Width
		return row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(r, ring, radius, width)
		})
	}
	return tok.ApplyFocusRingRadius(row, radius, false)
}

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

// EditSource follows direct single-character typing versus IME commits and
// paste commands on a text field. Obtain it from TrackEditSourceOn each build.
type EditSource struct {
	preedit *PreeditTracker
	state   *editSourceState
}

type editSourceState struct {
	typed, pasted bool
	endedCompose  bool
}

// TrackEditSourceOn samples field, installs preedit and edit-source tracking
// on surface, and forwards each surface event to after when non-nil. The
// directChar argument to after is true only for an InputText event carrying a
// single non-composed byte (not preceded by an IME composition commit).
func TrackEditSourceOn(field, surface ui.Element, after func(ev ui.InputEvent, marked, directChar bool)) *EditSource {
	state := ui.Local(field, "edit-source", func() editSourceState { return editSourceState{} })
	if state == nil {
		state = &editSourceState{}
	}
	marked := field.Composing()
	// A pending commit belongs to an unmarked, focused field. A new native
	// mark supersedes it even if the surface missed that composition event.
	if marked || !field.Focused() || field.IsDisabled() {
		state.endedCompose = false
	}
	preedit := TrackPreeditOn(field, surface, func(ev ui.InputEvent, nextMarked bool) {
		directChar := false
		switch ev.Kind {
		case ui.InputText:
			state.pasted = false
			directChar = !marked && !state.endedCompose && len(ev.Text) == 1
			state.typed = directChar
			state.endedCompose = false
		case ui.InputCommand:
			state.endedCompose = false
			state.pasted = ev.Text == "paste" || ev.Text == "pasteAndMatchStyle"
			state.typed = false
		case ui.InputKeyDown:
			state.endedCompose = false
			state.pasted = state.pasted || (ev.Mods == ui.Cmd && ev.Key == ui.KeyV)
		case ui.InputPointerDown:
			state.endedCompose = false
		case ui.InputCompose:
			// On Linux a cancellation followed by bare text can look exactly
			// like an IME commit if no key or pointer press intervenes.
			state.endedCompose = !nextMarked && (marked || state.endedCompose)
			state.typed = false
		}
		marked = nextMarked
		if after != nil {
			after(ev, nextMarked, directChar)
		}
	})
	return &EditSource{preedit: preedit, state: state}
}

// Preedit returns the underlying PreeditTracker bound to the same field and surface.
func (e *EditSource) Preedit() *PreeditTracker {
	if e == nil {
		return nil
	}
	return e.preedit
}

// ConsumeDirectChar reports whether the pending change came from a direct
// single-character keystroke (neither pasted nor composed) and resets the
// recorded source state for the next change.
func (e *EditSource) ConsumeDirectChar() bool {
	if e == nil || e.state == nil {
		return false
	}
	direct := e.state.typed && !e.state.pasted && (e.preedit == nil || !e.preedit.Marked())
	e.state.typed, e.state.pasted = false, false
	return direct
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
