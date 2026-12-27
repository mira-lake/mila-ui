package filepanel

import (
	"slices"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

// SaveRequest describes one explicit or debounced save from Panel or View.
type SaveRequest struct {
	// ID increases with each attempt within one State or ViewState, even across Reset.
	ID uint64
	// Path is the workspace path of the document being saved.
	Path string
	// Revision is the saved version the draft was based on.
	Revision string
	// Content is the committed UTF-8 text to persist.
	Content string
}

type saveAttempt struct {
	id, edit uint64
	code     editor.Snapshot
	markdown string
}

func (a *saveAttempt) matches(kind Kind, text string) bool {
	if kind == KindMarkdown {
		return a.markdown == text
	}
	return codechrome.SnapshotTextEquals(a.code, text)
}

// key tracks the published document. revision can advance ahead of it
// when the write finishes before the host publishes its new snapshot.
type saveQueue struct {
	key               docSyncKey
	revision          string
	pending           []saveAttempt
	failed, confirmed bool
}

func (p *savePipeline) edited() {
	p.edit++
	if p.queue.failed {
		p.queue.failed = false
		p.updates.Refresh()
	}
}

func (p *savePipeline) submit(key docSyncKey, base string, code *editor.State, md *markdowneditor.State, send func(SaveRequest, func(string, error))) {
	p.cancelAutoSave()
	q := &p.queue
	if q.key != key {
		*q = saveQueue{key: key, revision: base}
	}
	q.failed = false
	p.nextID++
	id := p.nextID
	a := saveAttempt{id: id, edit: p.edit}
	var text string
	if key.kind == KindMarkdown {
		text = readers.UntrackValue(func() string { return md.Markdown() })
		a.markdown = text
	} else {
		a.code = code.Buffer.Snapshot()
		text = a.code.String()
	}
	q.pending = append(q.pending, a)

	send(SaveRequest{ID: id, Path: key.path, Revision: q.revision, Content: text}, func(revision string, err error) {
		i := 0
		for i < len(q.pending) && q.pending[i].id < id {
			i++
		}
		if i == len(q.pending) || q.pending[i].id != id {
			return
		}
		if p.current != nil && !p.current(q.key) {
			*q = saveQueue{}
			return
		}
		attempt := q.pending[i]
		if err != nil {
			q.pending = slices.Delete(q.pending, i, i+1)
			if id == p.nextID && attempt.edit == p.edit {
				q.failed = true
				p.cancelAutoSave()
			}
		} else {
			// Advance the queue before publishing dirty state to observers.
			clear(q.pending[:i+1])
			q.pending = q.pending[i+1:]
			if len(q.pending) == 0 {
				q.pending = nil
			}
			if revision != "" {
				q.revision = revision
			}
			q.confirmed = true
			if q.key.kind == KindMarkdown {
				readers.Untrack(func() {
					if !md.Composing() && md.Markdown() == attempt.markdown {
						md.MarkSaved()
					} else {
						codechrome.SavedMarkdown(md).Set(attempt.markdown)
					}
				})
			} else {
				code.Buffer.MarkSavedAt(attempt.code)
			}
			if p.onSaved != nil {
				p.onSaved(q.key.path, attempt)
			}
		}
		p.updates.Refresh()
	})
}

func (q *saveQueue) awaiting(text string) bool {
	for i := range q.pending {
		if q.pending[i].matches(q.key.kind, text) {
			return true
		}
	}
	return false
}

// A matching snapshot can precede complete. Hold the editor in place, but
// only the request's own completion can advance its saved baseline.
func (p *savePipeline) reconcile(doc *Document, synced *docSyncKey) {
	q := &p.queue
	if q.key.kind == KindAuto {
		return
	}
	if !q.key.matchesDocument(doc) {
		*q = saveQueue{}
		return
	}
	if !doc.ready() {
		return
	}
	if q.key.revision == doc.Revision {
		// An explicit save can resolve a conflict on a retained draft.
		if q.confirmed {
			*synced = q.key
		}
		return
	}
	if q.revision != doc.Revision && !q.awaiting(doc.Content) {
		*q = saveQueue{}
		return
	}
	if p.target == q.key {
		p.target.revision = doc.Revision
	}
	if *synced == q.key || q.confirmed {
		synced.revision = doc.Revision
	}
	q.key.revision = doc.Revision
}

func (key docSyncKey) matchesDocument(doc *Document) bool {
	return doc != nil && doc.Path == key.path && (!doc.ready() || resolveDocumentKind(doc) == key.kind)
}
