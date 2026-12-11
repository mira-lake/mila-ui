package annotationcore

// CommentChord identifies one of the three editor-scoped comment shortcuts.
type CommentChord uint8

const (
	// ChordEscape cancels the active draft or finishes inline review editing.
	ChordEscape CommentChord = iota
	// ChordCtrlEnter confirms the active draft or finishes inline review editing.
	ChordCtrlEnter
	// ChordSuperEnter confirms the active draft or finishes inline review editing.
	ChordSuperEnter
)

type commentKey struct {
	chord  CommentChord
	marked *bool
}

// CommentInput retains per-editor composition-boundary state across rebuilds so
// IME candidate keys and pointer clicks started during composition cannot
// accidentally submit or dismiss a comment editor.
type CommentInput struct {
	keys, deferred []commentKey
	nativeMark     *bool
	press, click   *bool
}

// CommentFrame holds the per-frame snapshot and shared live composition mark
// for one build pass of a comment editor and its confirm button.
type CommentFrame struct {
	input *CommentInput
	keys  []commentKey
	click *bool
	mark  *bool
}

// BeginFrame snapshots the previous frame's recorded keys and click mark,
// clears stale deferred chords when unfocused, and resolves direct-client
// native composition samples.
//
// A direct text client updates the native mark without a surface event.
// Resolve its sample on the first rebuild. Surface events instead start
// a new sample, so later composition cannot change an earlier press.
func (in *CommentInput) BeginFrame(focused, composing bool) *CommentFrame {
	keys, click := in.keys, in.click
	in.keys, in.click = nil, nil
	if !focused {
		in.deferred = nil
	}
	current := composing
	if in.nativeMark != nil {
		*in.nativeMark = current
	}
	mark := &current
	in.nativeMark = mark
	return &CommentFrame{
		input: in,
		keys:  keys,
		click: click,
		mark:  mark,
	}
}

// RecordCompose records a surface composition event. A nonempty text starts or
// continues composition; an empty text ends it.
func (f *CommentFrame) RecordCompose(text string) {
	f.input.nativeMark = nil
	if next := text != ""; next != *f.mark {
		f.mark = &next
	}
}

// RecordText records a committed text event, ending any active composition mark
// on a new sample cell so earlier recorded keys retain their original mark.
func (f *CommentFrame) RecordText() {
	f.input.nativeMark = nil
	if *f.mark {
		next := false
		f.mark = &next
	}
}

// RecordKeyDown records a candidate comment shortcut paired with the live
// composition mark active at keydown time.
func (f *CommentFrame) RecordKeyDown(chord CommentChord) {
	f.input.keys = append(f.input.keys, commentKey{chord: chord, marked: f.mark})
}

// Composing reports the live composition state for text-key interception.
func (f *CommentFrame) Composing() bool {
	return *f.mark
}

// TakeShortcut matches a routed shortcut to its keydown. The SDK can consume an
// observed Escape to cancel a drag. Only routed batches can defer more keys.
func (f *CommentFrame) TakeShortcut(chord CommentChord) bool {
	in := f.input
	keys := f.keys
	if len(in.deferred) > 0 {
		keys = append(in.deferred, keys...)
	}
	in.deferred = nil
	for i, press := range keys {
		if press.chord == chord {
			if i+1 < len(keys) {
				in.deferred = keys[i+1 : len(keys) : len(keys)]
			}
			return !*press.marked
		}
	}
	return false
}

// PointerDown captures the live composition mark when the confirm button is
// pressed.
//
// The SDK may deliver the release in a later frame. Keep the mark from
// the press for that click; keyboard and accessibility activations use
// the editor's current mark.
func (f *CommentFrame) PointerDown() {
	f.input.press = f.mark
}

// PointerUp records the press-time composition mark for the upcoming button
// click when not canceled, preserving an earlier composing mark within the same
// frame.
func (f *CommentFrame) PointerUp(canceled bool) {
	in := f.input
	if !canceled && (in.click == nil || *in.click) {
		in.click = in.press
	}
	in.press = nil
}

// AllowClick reports whether a confirm-button activation may commit, consulting
// the captured pointer-press mark when present or currentComposing otherwise.
func (f *CommentFrame) AllowClick(currentComposing bool) bool {
	composing := currentComposing
	if f.click != nil {
		composing = *f.click
	}
	return !composing
}
