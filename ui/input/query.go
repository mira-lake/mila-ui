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
	replace := func(text string) {
		buf.Set(text)
		version = buf.Version()
	}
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

	// TextKey.SetText writes the buffer without OnChange, and OnEdit can
	// synchronously restore the host value in the same batch. Watch both
	// value and buffer edits together on a scalar counter.
	lastVal := value.Peek()
	lastVer := version
	var watchRev uint64
	var nextVal string
	var nextVer uint64
	var valChanged bool
	readers.WatchUint64(func() uint64 {
		v := value.Get()
		ver := buf.Edits()
		if v != lastVal || ver != lastVer {
			valChanged = v != lastVal
			nextVal = v
			nextVer = ver
			watchRev++
		}
		return watchRev
	}, func(_, _ uint64) {
		if !ed.Valid() {
			return
		}
		lastVal = nextVal
		lastVer = nextVer
		if nextVer != version && !valChanged {
			publish()
			if cur := value.Peek(); cur != buf.String() {
				replace(cur)
				lastVal = cur
				lastVer = version
			}
			return
		}
		if nextVal != buf.String() {
			replace(nextVal)
			lastVer = version
		} else {
			version = nextVer
		}
	})

	return slot, ed
}
