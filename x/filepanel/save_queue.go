package filepanel

import (
	"slices"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

// SaveRequest describes one explicit or debounced save from Panel or View.
// Serialize writes and publish snapshots in write order. If overlapping
// requests submit identical text, report each new revision in write order.
// A snapshot with multiple possible sources cannot by itself advance the base.
type SaveRequest struct {
	// ID increases with each attempt within one State or ViewState, even across Reset.
	ID uint64
	// Path is the workspace path of the document being saved.
	Path string
	// Revision is the version from which the draft derives. Check it against
	// storage before writing. A conflicting View keeps this base even when
	// the host publishes a newer version. A snapshot uniquely matching a
	// pending write advances the base and prevents earlier replies from
	// rolling it back. Later successes advance it to their non-empty
	// revision. During a View conflict, a newly submitted save that succeeds
	// with an empty revision adopts the published version.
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

// key tracks the host's published document. base tracks the draft's
// revision independently of publications and out-of-order completions.
type saveQueue struct {
	key          docSyncKey
	base         string
	reflected    uint64   // highest request ID represented by a host snapshot
	candidates   []uint64 // possible sources of the current publication, only when ambiguous
	conflictFrom uint64   // first request eligible to resolve a View conflict, or zero
	pending      []saveAttempt
	failed       bool
}

func (q *saveQueue) reset(key docSyncKey) {
	*q = saveQueue{key: key, base: key.revision}
}

func (p *savePipeline) edited() {
	p.edit++
	if p.queue.failed {
		p.queue.failed = false
		p.updates.Refresh()
	}
}

func (p *savePipeline) submit(key docSyncKey, code *editor.State, md *markdowneditor.State, send func(SaveRequest, func(string, error))) {
	p.cancelAutoSave()
	q := &p.queue
	if q.key.path != key.path || q.key.kind != key.kind {
		q.reset(key)
	}
	retry := q.failed
	q.failed = false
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

	send(SaveRequest{ID: id, Path: key.path, Revision: q.base, Content: text}, func(revision string, err error) {
		i := 0
		for i < len(q.pending) && q.pending[i].id < id {
			i++
		}
		if i == len(q.pending) || q.pending[i].id != id {
			return
		}
		defer p.releaseDetached()
		// A host may publish and reply in one UI callback. Reconcile the
		// live document while the matching request is still in the queue.
		if p.syncHost == nil || !p.syncHost(q.key) {
			q.pending = slices.Delete(q.pending, i, i+1)
			return
		}
		if len(q.pending) == 0 { // An unrelated publication replaced the editor.
			return
		}
		attempt := q.pending[i]
		if err != nil {
			q.pending = slices.Delete(q.pending, i, i+1)
			q.resolvePublication(id, "", true)
			if id == p.nextID && attempt.edit == p.edit {
				q.failed = true
				p.cancelAutoSave()
			}
		} else {
			q.confirm(i, revision)
			current := readers.UntrackValue(func() bool { return attempt.markSaved(q.key.kind, code, md) })
			if current && q.conflictFrom != 0 && id >= q.conflictFrom {
				q.conflictFrom = 0
			}
			// Undo can return to the old baseline while a save is pending.
			// Recheck that draft on refresh without extending a running timer.
			if !current && p.lastAutoSave && !p.activeTarget() && !q.failed && q.conflictFrom == 0 && !q.submitted(code, md) {
				p.target = q.key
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
	id := q.pending[i].id
	q.resolvePublication(id, revision, false)
	clear(q.pending[:i+1])
	q.pending = q.pending[i+1:]
	if len(q.pending) == 0 {
		q.pending = nil
		q.candidates = nil
	}
	switch {
	case revision != "" && id > q.reflected:
		q.base = revision
	case revision == "" && q.conflictFrom != 0 && id >= q.conflictFrom:
		q.base = q.key.revision
	}
}

func (a *saveAttempt) markSaved(kind Kind, code *editor.State, md *markdowneditor.State) bool {
	if kind != KindMarkdown {
		code.Buffer.MarkSavedAt(a.code)
		return !code.Composing() && !code.Buffer.Modified()
	}
	// The source buffer may have been replaced during a mode change.
	if a.source != nil && md.SourceState().Buffer == a.source {
		a.source.MarkSavedAt(a.code)
	}
	if !md.Composing() && md.Markdown() == a.markdown {
		md.MarkSaved()
		return true
	}
	codechrome.SavedMarkdown(md).Set(a.markdown)
	return false
}

func (q *saveQueue) submitted(code *editor.State, md *markdowneditor.State) bool {
	if len(q.pending) == 0 {
		return false
	}
	latest := &q.pending[len(q.pending)-1]
	if q.key.kind == KindMarkdown {
		return latest.markdown == readers.UntrackValue(func() string { return md.Markdown() })
	}
	return codechrome.SnapshotsEqual(latest.code, code.Buffer.Snapshot())
}

// Identical pending writes cannot be distinguished by text. Retain just
// their IDs until receipts identify which write the publication reflects.
func (q *saveQueue) matchPublication(text string) bool {
	var first uint64
	for i := range q.pending {
		a := &q.pending[i]
		if !a.matches(q.key.kind, text) {
			continue
		}
		if first == 0 {
			first = a.id
			continue
		}
		if len(q.candidates) == 0 {
			q.candidates = append(q.candidates, first)
		}
		q.candidates = append(q.candidates, a.id)
	}
	if first != 0 && len(q.candidates) == 0 {
		q.reflect(first)
	}
	return first != 0
}

func (q *saveQueue) reflect(id uint64) {
	q.reflected = max(q.reflected, id)
	q.base = q.key.revision
	q.candidates = nil
}

// A failed write cannot have published the snapshot. A versioned success
// either identifies its source or rules out one candidate. An empty success
// provides no version evidence.
func (q *saveQueue) resolvePublication(id uint64, revision string, failed bool) {
	i := slices.Index(q.candidates, id)
	if i < 0 || !failed && revision == "" {
		return
	}
	if !failed && revision == q.key.revision {
		q.reflect(id)
		return
	}
	q.candidates = slices.Delete(q.candidates, i, i+1)
	if len(q.candidates) == 1 {
		remaining := q.candidates[0]
		q.candidates = nil
		// Never restore a version belonging to an already superseded write.
		for i := range q.pending {
			if q.pending[i].id == remaining {
				q.reflect(remaining)
				break
			}
		}
	}
}

// A publication may precede its completion. Advance the version used for
// subsequent writes, but only the completion can mark the snapshot saved.
func (p *savePipeline) reconcile(doc *Document, synced *docSyncKey, retainDirty bool) {
	q := &p.queue
	if !doc.ready() {
		if !q.key.matchesDocument(doc) {
			*q = saveQueue{}
		}
		return
	}
	key := docSyncKey{path: doc.Path, revision: doc.Revision, kind: resolveDocumentKind(doc)}
	if q.key.path != key.path || q.key.kind != key.kind {
		q.reset(key)
		return
	}
	if key == q.key {
		return
	}
	previous := q.key
	q.key = key
	q.candidates = nil
	// A published version already returned by complete belongs to that
	// write, even when a later pending write has exactly the same text.
	if key.revision != q.base && !q.matchPublication(doc.Content) {
		if !retainDirty {
			q.reset(key)
			return
		}
		q.conflictFrom = p.nextID + 1
		p.cancelAutoSave()
	}
	if p.target == previous {
		p.target = key
	}
	if *synced == previous {
		*synced = key
	}
}

func (key docSyncKey) matchesDocument(doc *Document) bool {
	return doc != nil && doc.Path == key.path && (!doc.ready() || resolveDocumentKind(doc) == key.kind)
}
