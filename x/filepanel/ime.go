package filepanel

import (
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

type fileEdits struct {
	codeBeforeDirty  bool
	ime              codechrome.CompositionGuard
	richBefore       *string
	pendingRich      func()
	confirmed        weak.Pointer[editor.Buffer]
	confirmedVersion uint64
}

func (e *fileEdits) settleRich() {
	if finish := e.pendingRich; finish != nil {
		e.pendingRich = nil
		finish()
	}
}

// Rich preedit is virtual, but its first event can delete a selection.
// Keep the committed text available to a receipt or a departing tab.
func (e *fileEdits) watchRichComposition(md *markdowneditor.State, handle ui.Element, p *savePipeline, changed func(string, bool)) {
	c := ui.Current()
	mount.ObserveInput(handle, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputCompose && ev.Text == "" && e.richBefore != nil {
			// Cancellation can leave a deletion without a final edit event.
			// A following commit owns the notification if it advances the document.
			before, doc := e.richBefore, md.Document()
			version := doc.Version()
			e.pendingRich = func() {
				if md.Document() == doc && doc.Version() == version && !md.Composing() {
					if text := md.Markdown(); text != *before {
						changed(text, true)
					}
				}
			}
			c.Post(func() { e.settleRich() })
		} else if ev.Kind == ui.InputText {
			e.pendingRich = nil
		}
		if ev.Kind == ui.InputText || ev.Kind == ui.InputCompose && ev.Text == "" {
			e.richBefore = nil
			return
		}
		if ev.Kind != ui.InputCompose || md.Mode() != markdowneditor.ModeRich || md.Composing() {
			return
		}
		e.settleRich()
		e.richBefore = nil
		// The observer covers the toolbar as well as the editor. Only
		// an editable text client with keyboard focus can start a mark.
		if !c.WindowActive().Peek() || c.WindowHidden().Peek() || !c.FocusTakesText() {
			return
		}
		// An input method can replace an explicit range even at a caret.
		text := md.Markdown()
		e.richBefore = &text
		// Capture precedes the editor's decision. Revoke a rejected
		// snapshot without touching any later composition.
		c.Post(func() {
			if e.richBefore == &text && !md.Composing() {
				e.richBefore = nil
			}
		})
	})
	readers.WatchBool(func() bool {
		return md.Mode() == markdowneditor.ModeRich && md.Composing()
	}, func(active, was bool) {
		if !was || active {
			return
		}
		e.richBefore = nil
		q := p.queue
		if q == nil {
			return
		}
		q.richReceipt = nil
		key, doc := q.key, md.Document()
		// Unmark can precede a committed rich edit in the same event.
		c.Post(func() {
			if !handle.Valid() || p.queue != q || q.key != key || q.reload || md.Document() != doc || md.Composing() {
				return
			}
			p.begin()
			defer p.end()
			p.settle(q, nil, nil)
			p.refresh(q)
		})
	})
	ui.OnCleanup(func() { e.settleRich(); e.richBefore = nil })
}

// Receipts and departures can run before the composition watcher settles.
func (e *fileEdits) richSelection(md *markdowneditor.State) *string {
	if e.richBefore != nil && ui.Untrack(func() bool {
		return md.Mode() == markdowneditor.ModeRich && md.Composing()
	}) {
		return e.richBefore
	}
	return nil
}

func (e *fileEdits) composing() bool {
	return e.ime.Active()
}

func (e *fileEdits) clearComposition() {
	e.richBefore, e.pendingRich = nil, nil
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
	return e.ime.ProvisionalSnapshot()
}

// Undo leaves provisional text on the native redo stack. Replace only
// this editor's buffer so other readers keep their history and listeners.
func (e *fileEdits) discardPreedit(q *saveSession) {
	e.richBefore = nil
	if !e.composing() {
		return
	}
	if q == nil || q.editor == nil {
		e.ime.DiscardComposition(nil)
		return
	}
	ed := q.editor
	before, provisional := e.beforeComposition()
	buf := ed.code.Buffer
	source := q.key.kind == KindMarkdown &&
		readers.UntrackValue(func() markdowneditor.Mode { return ed.md.Mode() }) == markdowneditor.ModeSource
	if source {
		buf = ed.md.SourceState().Buffer
	}
	e.ime.DiscardComposition(func(b *editor.Buffer) {
		if source && buf == b {
			readers.Untrack(func() { ed.md.Undo() })
		} else {
			b.Undo()
		}
	})
	if source {
		syncMarkdownBaseline(ed.md)
	}
	if !provisional || buf == nil || before.Version() == buf.Version() || !buf.CanRedo() {
		return
	}
	if source && ed.md.SourceState().Buffer == buf {
		readers.Untrack(func() { ed.md.RestoreDraft(q.savedMarkdown(), snapshotText(before)) })
		e.resetCodeBuffer(ed.md.SourceState().Buffer)
	} else if ed.code.Buffer == buf {
		d := Document{Content: snapshotText(q.codeBase), Draft: new(snapshotText(before))}
		next := d.newCodeBuffer(q)
		next.SetLanguage(buf.Language())
		ed.code.Buffer = next
		e.resetCodeBuffer(next)
		if q.flight != nil && q.flight.source == buf {
			q.flight.source = next
		}
	}
}

func (e *fileEdits) watchComposition(st *editor.State, handle ui.Element, cancelSave func(), finish func(bool)) {
	e.ime.WatchComposition(st, handle, cancelSave, func(edited bool) {
		e.confirmed, e.confirmedVersion = weak.Make(st.Buffer), st.Buffer.Version()
		finish(edited)
	})
}

func (e *fileEdits) watchCode(st *editor.State, handle ui.Element, readOnly func() bool, cancelSave func(), changed func(*editor.Buffer, bool)) {
	e.ime.WatchReadOnly(st, readOnly)
	e.ime.WatchCode(st, handle, func() {
		e.codeBeforeDirty = st.Buffer.Modified()
		cancelSave()
	}, changed)
}

// Unmark before blur can commit provisional text to the shared buffer.
func (e *fileEdits) leaveEditor(q *saveSession, el ui.Element, md *markdowneditor.State) {
	e.discardPreedit(q)
	md.Dismiss()
	if el.Valid() && ui.Untrack(el.FocusWithin) {
		el.IgnoreInput(true)
		el.IgnoreInput(false)
	}
}

// Both the composition guard and the Markdown source editor report an
// unchanged final mark. Only the guard compares it with the original text.
func (e *fileEdits) sourceConfirmed(md *markdowneditor.State) bool {
	if md.Mode() != markdowneditor.ModeSource {
		return false
	}
	buf := md.SourceState().Buffer
	return buf != nil && buf == e.confirmed.Value() && buf.Version() == e.confirmedVersion
}
