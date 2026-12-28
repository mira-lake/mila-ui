package filepanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

type fileEdits struct {
	ime        codechrome.CompositionGuard
	richBefore *string
}

// Rich preedit is virtual, but its first event can delete a selection.
// Keep the committed text available to a receipt or a departing tab.
func (e *fileEdits) watchRichComposition(md *markdowneditor.State, handle ui.Element) {
	mount.ObserveInput(handle, func(ev ui.InputEvent) {
		if ev.Kind != ui.InputCompose || ev.Text == "" || md.Mode() != markdowneditor.ModeRich || md.Composing() {
			return
		}
		a, b := md.Document().Selection()
		if a != b {
			text := md.Markdown()
			e.richBefore = &text
		}
	})
	readers.WatchBool(func() bool { return md.Composing() }, func(active, _ bool) {
		if !active {
			e.richBefore = nil
		}
	})
	ui.OnCleanup(func() { e.richBefore = nil })
}

func (e *fileEdits) composing() bool {
	return e.ime.Active()
}

func (e *fileEdits) clearComposition() {
	e.ime.ClearComposition()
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
