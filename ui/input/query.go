package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// QueryOptions binds a query embedded in a composite field.
type QueryOptions struct {
	// OnEdit runs after an accepted editor change, including TextKey.SetText
	// (even when TextKey.SetText sets the current text). Setting the bound
	// signal directly does not call OnEdit, and when the host updates the signal
	// in the same reactive batch as TextKey.SetText, the host value takes
	// precedence without invoking OnEdit.
	OnEdit func(string)
}

// QueryEditor returns a pass-through layout slot and a stable, unstyled
// single-line editor. The host supplies the field appearance and label.
// A nil value starts an empty local draft.
func QueryEditor(value *ui.Signal[string], o QueryOptions) (ui.Element, *ui.TextInputElement) {
	if value == nil {
		value = ui.NewSignal("")
	}
	buf := ui.NewTextBuffer(value.Peek())
	slot := ui.Box().PassThrough(true)
	var ed *ui.TextInputElement
	slot.Children(func() {
		ed = ui.TextInputBufferBase(buf)
		inputframe.StopCaretOnCleanup(ed)
	})

	version := buf.Version()
	publish := func() {
		version = buf.Version()
		text := buf.String()
		if text != value.Peek() {
			value.Set(text)
		}
		if o.OnEdit != nil && ed.Valid() && value.Peek() == text {
			o.OnEdit(text)
		}
	}

	ed.OnChange(func() {
		if !ed.Valid() || version == buf.Version() {
			return
		}
		publish()
	})

	// Count host publications separately: a value restored in this batch
	// still takes precedence over a concurrent TextKey.SetText.
	host := readers.VersionMemo(func() bool {
		value.Get()
		return true
	})
	// A signal with custom equality may decline an edit without publishing.
	// Reconcile on every buffer change, even after OnChange ran.
	readers.WatchFunc(func() uint64 {
		buf.Edits()
		return host.Get()
	}, func(nextHost, lastHost uint64) {
		if !ed.Valid() {
			return
		}
		if nextHost == lastHost && buf.Version() != version {
			publish()
		}
		if !ed.Valid() {
			return
		}
		if cur := value.Peek(); cur != buf.String() {
			buf.Set(cur)
		}
		version = buf.Version()
	}, nil)

	return slot, ed
}
