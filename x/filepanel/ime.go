package filepanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
)

type fileEdits struct {
	ime codechrome.CompositionGuard
}

func (e *fileEdits) composing() bool {
	return e.ime.Active()
}

func (e *fileEdits) clearComposition() {
	e.ime.ClearComposition()
}

func (e *fileEdits) syncCodeBuffer(buf *editor.Buffer) {
	e.ime.SyncBuffer(buf)
}

func (e *fileEdits) resetCodeBuffer(buf *editor.Buffer) {
	e.ime.Reset(buf)
}

func (e *fileEdits) ensureCodeBuffer(buf *editor.Buffer) {
	if e.ime.Buffer() != buf {
		e.ime.Reset(buf)
	}
}

func (e *fileEdits) deferredLocale(c *ui.Context) *ui.Signal[string] {
	return e.ime.DeferredLocale(c)
}

func (e *fileEdits) beforeComposition() (editor.Snapshot, bool) {
	return e.ime.BeforeComposition()
}

func (e *fileEdits) discardComposition(undo func(*editor.Buffer)) {
	e.ime.DiscardComposition(undo)
}

func (e *fileEdits) watchComposition(st *editor.State, handle ui.Element, cancelSave func(), finish func(bool)) {
	e.ime.WatchComposition(st, handle, cancelSave, finish)
}

func (e *fileEdits) watchCode(st *editor.State, handle ui.Element, cancelSave func(), changed func(*editor.Buffer, bool)) {
	e.ime.WatchCode(st, handle, cancelSave, changed)
}

func retireEditor(el ui.Element) {
	if el.Valid() && ui.Untrack(el.FocusWithin) {
		el.IgnoreInput(true)
		el.IgnoreInput(false)
	}
}
