package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// QueryOptions binds a query embedded in a composite field.
type QueryOptions struct {
	// ValueFunc selects the current signal as in [Options].
	ValueFunc func() *ui.Signal[string]
	// OnEdit runs after an accepted editor change, including TextKey.SetText.
	// Setting the signal directly does not call it.
	OnEdit func(string)
	// OnSwap retires the previous query before focus leaves the editor.
	// A nil signal denotes the local draft.
	OnSwap func(previous, next *ui.Signal[string])
}

// QueryEditor returns a pass-through layout slot and a stable, unstyled
// single-line editor. The host supplies the field appearance and label.
// Changing sources discards composition and undo history and places the
// caret at the end of the new text. A nil source starts an empty local draft.
func QueryEditor(value *ui.Signal[string], o QueryOptions) (ui.Element, *ui.TextInputElement) {
	read := o.ValueFunc
	if read == nil {
		read = func() *ui.Signal[string] { return value }
	}
	_, source := editorValueReaders(value, read)
	bound := source.Peek().sig
	buf := ui.NewTextBuffer(bound.Peek())
	slot := ui.Box().PassThrough(true)
	var ed *ui.TextInputElement
	slot.Children(func() {
		ed = ui.TextInputBufferBase(buf)
		stopCaretOnCleanup(ed)
	})

	version := buf.Version()
	replace := func(text string) {
		buf.Set(text)
		version = buf.Version()
	}
	publish := func() {
		version = buf.Version()
		text := buf.String()
		sig := bound
		if text != sig.Peek() {
			sig.Set(text)
		}
		if o.OnEdit != nil && ed.Valid() && source.Peek().sig == sig && sig.Peek() == text {
			o.OnEdit(text)
		}
	}

	// Native edits have an owner at delivery time, even inside a batch.
	// Restore a rejected edit in case the selector returns to that owner.
	ed.OnChange(func() {
		if !ed.Valid() || version == buf.Version() {
			return
		}
		if source.Peek().sig != bound {
			replace(bound.Peek())
			return
		}
		publish()
	})

	// TextKey.SetText changes only the buffer. Accept it only if the source
	// did not also publish in that batch. Watch the two versions together.
	type snapshot struct {
		owner *ui.Signal[string]
		src   *editorSource
		ver   uint64
	}
	var collapse uint64
	readers.WatchSnapshot(func() snapshot {
		// Observe ownership directly so retirement runs in the same turn
		// as the surrounding field's own source bindings.
		return snapshot{owner: read(), src: source.Get(), ver: buf.Edits()}
	}, func(next, prev snapshot) {
		if prev.src == nil || !ed.Valid() {
			return
		}
		if next.src.sig != bound {
			if o.OnSwap != nil {
				o.OnSwap(prev.owner, next.owner)
			}
			if slot.Valid() && ed.Valid() && ui.Untrack(ed.Focused) {
				slot.IgnoreInput(true)
				slot.IgnoreInput(false)
			}
			bound = next.src.sig
			if next.src.local {
				bound.Set("")
			}
			// Even equal text must start a fresh undo history. Wait until
			// the native editor has loaded the new length before moving.
			replace(bound.Peek())
			collapse = version
			return
		}
		if collapse != 0 && collapse == next.ver {
			collapse = 0
			if !ed.Composing() {
				end := buf.Len()
				ed.SetTextSelection(end, end)
			}
		}
		if next.ver != version && next.src == prev.src {
			publish()
			return
		}
		// OnEdit can restore the previous signal value in the same batch.
		// A published buffer version alone does not mean the host accepted it.
		if next.src.val != buf.String() {
			replace(next.src.val)
		} else {
			version = next.ver
		}
	})
	return slot, ed
}
