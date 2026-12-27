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
	source   *editor.Buffer
}

func (a *saveAttempt) matches(kind Kind, text string) bool {
	if kind == KindMarkdown {
		return a.markdown == text
	}
	return codechrome.SnapshotTextEquals(a.code, text)
}

// key tracks the published document. ahead holds a completed revision
// only until the host publishes the next snapshot.
type saveQueue struct {
	key               docSyncKey
	ahead             string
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
		*q = saveQueue{key: key}
	}
	retry := q.failed
	q.failed = false
	if q.ahead != "" {
		base = q.ahead
	}
	p.nextID++
	id := p.nextID
	a := saveAttempt{id: id, edit: p.edit}
	var text string
	if key.kind == KindMarkdown {
		text = readers.UntrackValue(func() string { return md.Markdown() })
		a.markdown = text
		if readers.UntrackValue(func() markdowneditor.Mode { return md.Mode() }) == markdowneditor.ModeSource {
			if a.source = md.SourceState().Buffer; a.source != nil {
				a.code = a.source.Snapshot()
			}
		}
	} else {
		a.code = code.Buffer.Snapshot()
		text = a.code.String()
	}
	q.pending = append(q.pending, a)
	if retry {
		p.updates.Refresh()
	}

	send(SaveRequest{ID: id, Path: key.path, Revision: base, Content: text}, func(revision string, err error) {
		i := 0
		for i < len(q.pending) && q.pending[i].id < id {
			i++
		}
		if i == len(q.pending) || q.pending[i].id != id {
			return
		}
		defer p.releaseDetached()
		if p.current == nil || !p.current(q.key) {
			q.pending = slices.Delete(q.pending, i, i+1)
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
			q.confirm(i, revision)
			if q.key.kind == KindMarkdown {
				readers.Untrack(func() { attempt.confirmMarkdown(md) })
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

// Advance the queue before publishing dirty state to observers.
func (q *saveQueue) confirm(i int, revision string) {
	clear(q.pending[:i+1])
	q.pending = q.pending[i+1:]
	if len(q.pending) == 0 {
		q.pending = nil
	}
	if revision != "" {
		q.ahead = revision
		if revision == q.key.revision {
			q.ahead = ""
		}
	}
	q.confirmed = true
}

func (a *saveAttempt) confirmMarkdown(md *markdowneditor.State) {
	// The source buffer may have been replaced during a mode change.
	if a.source != nil && md.SourceState().Buffer == a.source {
		a.source.MarkSavedAt(a.code)
	}
	if !md.Composing() && md.Markdown() == a.markdown {
		md.MarkSaved()
	} else {
		codechrome.SavedMarkdown(md).Set(a.markdown)
	}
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
func (p *savePipeline) reconcile(doc *Document, synced *docSyncKey, retainDirty bool) {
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
	if (q.ahead == "" || doc.Revision != q.ahead) && !q.awaiting(doc.Content) {
		// A dirty View keeps the original editor and its outstanding writes
		// during a conflict. Its draft still uses the prior base until success.
		if retainDirty {
			q.key.revision = doc.Revision
			return
		}
		*q = saveQueue{}
		return
	}
	q.ahead = ""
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
