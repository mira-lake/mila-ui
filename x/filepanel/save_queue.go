package filepanel

import (
	"slices"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

// SaveRequest describes one explicit or debounced write. Only one write per
// document is outstanding in a single State or ViewState. The host coordinates
// other instances and direct writes. Requests during a write coalesce into one
// follow-up. If the write fails, a different queued draft can still be sent
// against the unchanged base unless an external revision intervenes.
// Publish snapshots in order when possible. They may precede or follow complete.
type SaveRequest struct {
	// ID increases with each attempt within one State or ViewState, even across Reset.
	ID uint64
	// Path is the workspace path of the document being saved.
	Path string
	// Revision is the version from which this draft derives. Check it against
	// storage before writing to detect conflicts. If writing changes the
	// version, complete must report the new version. Recent versions are
	// ignored as delayed echoes. Give every change, including a rollback,
	// a fresh identifier. A content hash can repeat and is unsuitable.
	Revision string
	// Content is the committed UTF-8 text to persist.
	Content string
}

type saveAttempt struct {
	code     editor.Snapshot
	markdown string
	source   *editor.Buffer
}

type saveEditor struct {
	code   *editor.State
	md     *markdowneditor.State
	edits  *fileEdits
	edited bool
}

// A queued write can become due while the input method is presenting
// provisional text. Only persist the committed snapshot in that case.
func (e saveEditor) capture(kind Kind) saveAttempt {
	code, md := e.code, e.md
	if before, marked := e.edits.beforeComposition(); marked {
		a := saveAttempt{code: before, source: code.Buffer}
		if kind == KindMarkdown {
			a.source = md.SourceState().Buffer
			a.markdown = sourceMarkdown(before)
		}
		return a
	}
	if kind != KindMarkdown {
		return saveAttempt{source: code.Buffer, code: code.Buffer.Snapshot()}
	}
	a := saveAttempt{markdown: md.Markdown()}
	if md.Mode() == markdowneditor.ModeSource {
		a.source = md.SourceState().Buffer
		if a.source != nil {
			a.code = a.source.Snapshot()
		}
	}
	return a
}

func (a *saveAttempt) same(kind Kind, b *saveAttempt) bool {
	if kind == KindMarkdown {
		return a.markdown == b.markdown
	}
	return codechrome.SnapshotsEqual(a.code, b.code)
}

func (a *saveAttempt) markSaved(kind Kind, md *markdowneditor.State) {
	if a.source != nil {
		a.source.MarkSavedAt(a.code)
	}
	if kind == KindMarkdown {
		if !md.Composing() && md.Markdown() == a.markdown {
			md.MarkSaved()
		} else {
			codechrome.SavedMarkdown(md).Set(a.markdown)
		}
	}
}

func (a *saveAttempt) text(kind Kind) string {
	if kind == KindMarkdown {
		return a.markdown
	}
	return a.code.String()
}

type saveFlight struct {
	id   uint64
	base string
	saveAttempt
	latest *Document
	queued bool
}

// Each path owns its writes. Only the selected path has an attached editor.
// A pending snapshot holds the last committed draft while the editor is away.
type saveQueue struct {
	key            docSyncKey
	base           string
	owned          []string
	editor         *saveEditor
	flight         *saveFlight
	pending        *saveAttempt
	conflict       *Document
	reload, failed bool
}

func (q *saveQueue) conflicted() bool { return q != nil && q.conflict != nil }
func (q *saveQueue) paused() bool     { return q != nil && (q.failed || q.conflict != nil) }

func (q *saveQueue) remember(rev string) {
	// Bound watcher lag without retaining an unbounded editing history.
	const limit = 16
	if len(q.owned) > 0 && q.owned[len(q.owned)-1] == rev {
		return
	}
	if len(q.owned) == limit {
		copy(q.owned, q.owned[1:])
		q.owned = q.owned[:limit-1]
	}
	q.owned = append(q.owned, rev)
}

func (q *saveQueue) external(doc *Document) bool {
	return doc.ready() && doc.Revision != q.base && !slices.Contains(q.owned, doc.Revision)
}

func (q *saveQueue) adopt(doc *Document) {
	q.base, q.owned, q.conflict = doc.Revision, nil, nil
	q.reload, q.failed = true, false
}

func (q *saveQueue) publish(doc *Document, keepDirty bool) {
	if !q.external(doc) {
		return
	}
	if keepDirty {
		q.conflict = doc
		return
	}
	q.adopt(doc)
}

func (q *saveQueue) observe(doc *Document, keepDirty bool) {
	if !doc.ready() || q.key.revision == doc.Revision {
		return
	}
	q.key.revision = doc.Revision
	if q.flight != nil {
		q.flight.latest = doc
		return
	}
	q.publish(doc, keepDirty)
}

func (p *savePipeline) attach(doc *Document, key docSyncKey, e saveEditor) {
	q := p.paths[key.path]
	if q != nil && q.key.kind != key.kind {
		p.paths = nil
		q = nil
	}
	if q == nil {
		q = &saveQueue{key: key, base: key.revision}
		if !p.view {
			if p.paths == nil {
				p.paths = make(map[string]*saveQueue)
			}
			p.paths[key.path] = q
		}
	} else if q.pending != nil {
		// The draft still depends on the previous write. Keep its latest
		// publication until that write completes.
		q.observe(doc, false)
	} else {
		q.key = key
		if q.external(doc) {
			// A reopened editor loads this publication now. The previous
			// write still serializes this path but cannot replace its base.
			q.adopt(doc)
		}
		if q.flight != nil {
			q.flight.latest = nil
		}
	}
	e.edited = doc.Draft != nil && *doc.Draft != doc.Content
	q.editor = &e
	p.queue = q
}

func (p *savePipeline) reconcile(doc *Document, synced *docSyncKey, dirty bool, e saveEditor) {
	if !doc.ready() {
		return
	}
	key := docSyncKey{path: doc.Path, revision: doc.Revision, kind: resolveDocumentKind(doc)}
	q := p.queue
	if q == nil || q.key.path != key.path || q.key.kind != key.kind {
		p.attach(doc, key, e)
		p.queue.reload = false
		return
	}
	q.observe(doc, dirty)
	if q.flight == nil && q.conflict != nil && !dirty {
		// Undo resolved a conflict. Even a previously seen revision can
		// now be the document the host wants to display.
		q.adopt(doc)
	}
	if q.reload {
		q.reload = false
		*synced = docSyncKey{}
		p.cancelAutoSave()
		return
	}
	if p.target.path == key.path && p.target.kind == key.kind {
		p.target = key
	}
	if synced.path == key.path && synced.kind == key.kind {
		*synced = key
	}
}

func (p *savePipeline) retireViewSave() {
	p.cancelAutoSave()
	q := p.queue
	if q == nil || q.flight == nil {
		return
	}
	f := q.flight
	q.flight = nil
	dirty := readers.UntrackValue(func() bool {
		dirty, composing := q.editor.status(q.key.kind)
		return dirty || composing
	})
	q.publish(f.latest, dirty)
	if dirty && !q.paused() && p.lastAutoSave {
		p.target = q.key
	}
}

func (p *savePipeline) edited() {
	if q := p.queue; q != nil {
		q.editor.edited = true
		if q.failed {
			q.failed = false
			p.updates.Refresh()
		}
	}
}

func (e *saveEditor) status(kind Kind) (dirty, composing bool) {
	if kind == KindMarkdown {
		return e.md.Dirty(), e.md.Composing()
	}
	return e.code.Buffer != nil && e.code.Buffer.Modified(), e.code.Composing()
}

func (e *saveEditor) available(kind Kind) bool {
	return e != nil && (kind == KindMarkdown || e.code.Buffer != nil)
}

func (p *savePipeline) submit(key docSyncKey, send func(SaveRequest, func(string, error))) {
	q := p.queue
	if q == nil || key.path == "" || key.kind == KindAuto || key.path != q.key.path || key.kind != q.key.kind || !q.editor.available(key.kind) {
		return
	}
	p.cancelAutoSave()
	if f := q.flight; f != nil {
		f.queued = true
		return
	}
	a := readers.UntrackValue(func() saveAttempt { return q.editor.capture(key.kind) })
	p.start(q, a, send)
}

func (p *savePipeline) owns(q *saveQueue) bool {
	return p.queue == q || p.paths[q.key.path] == q
}

func (p *savePipeline) start(q *saveQueue, a saveAttempt, send func(SaveRequest, func(string, error))) {
	p.nextID++
	id := p.nextID
	req := SaveRequest{ID: id, Path: q.key.path, Revision: q.base, Content: a.text(q.key.kind)}
	origin := q.editor
	q.flight = &saveFlight{id: id, base: q.base, saveAttempt: a}
	q.remember(q.base)
	if q.failed {
		q.failed = false
		p.updates.Refresh()
	}
	send(req, func(revision string, err error) {
		if !p.owns(q) || q.flight == nil || q.flight.id != id {
			return
		}
		defer p.releaseDetached()
		doc, valid := p.source(q.key)
		if !valid {
			if p.view {
				p.retireViewSave()
				q.failed = !q.conflicted()
			} else {
				q.flight = nil
				delete(p.paths, q.key.path)
			}
			return
		}
		q.observe(doc, false)
		p.finish(q, origin, revision, err, send)
		if q.editor == nil && q.flight == nil && !q.failed && p.paths[q.key.path] == q {
			delete(p.paths, q.key.path)
		}
	})
}

func (p *savePipeline) finish(q *saveQueue, origin *saveEditor, revision string, err error, send func(SaveRequest, func(string, error))) {
	f := q.flight
	q.flight = nil
	kind, e := q.key.kind, q.editor
	current := q.base == f.base
	ok := err == nil && current
	if ok {
		if revision != "" {
			q.base = revision
		} else if q.conflict != nil {
			q.base = q.conflict.Revision
		}
		q.remember(q.base)
		q.conflict = nil
	} else if err == nil && revision != "" {
		// A newer document was loaded while this write was away. Its
		// completion identifies an echo without changing the new base.
		q.remember(revision)
	}
	next := q.pending
	q.pending = nil
	var dirty, composing bool
	var saved *saveAttempt
	if e.available(kind) {
		readers.Untrack(func() {
			if ok && origin == e {
				saved = &f.saveAttempt
			}
			if f.queued || origin != e || err != nil {
				a := e.capture(kind)
				same := current && a.same(kind, &f.saveAttempt)
				if same && ok {
					saved = &a
				}
				if same && err != nil {
					q.failed = true
					p.cancelAutoSave()
				}
				if !same && f.queued {
					next = &a
				}
			}
			if saved != nil {
				saved.markSaved(kind, e.md)
			}
			dirty, composing = e.status(kind)
			if saved != nil && !composing {
				e.edited = dirty
			}
		})
	} else if err != nil && current && next == nil {
		q.failed = true
	}
	q.publish(f.latest, p.view && (dirty || composing))
	if ok && p.onSaved != nil && (saved != nil || e == nil && next == nil) {
		id := p.nextID
		p.onSaved(q.key.path, saved)
		if !p.owns(q) || p.nextID != id {
			return
		}
	}
	if !q.reload && !q.paused() {
		if next != nil {
			if e != nil {
				p.cancelAutoSave()
			}
			p.start(q, *next, send)
		} else if dirty && p.lastAutoSave && !p.activeTarget() {
			p.target = q.key
		}
	}
	p.updates.Refresh()
}

func (s *State) leave(flush bool, send func(SaveRequest, func(string, error))) {
	p := &s.save
	q := p.queue
	e, f, kind := q.editor, q.flight, q.key.kind
	queued := f != nil && f.queued
	p.cancelAutoSave()
	p.queue, q.editor = nil, nil
	if f != nil {
		f.queued = false
	}
	// An undo in this editor can differ from the in-flight write even
	// when it restores the old baseline. An untouched reopen has no edit.
	if !q.failed && (flush || queued) && e.available(kind) && (e.edited || queued) {
		a := readers.UntrackValue(func() saveAttempt { return e.capture(kind) })
		if f != nil {
			if q.base != f.base || !a.same(kind, &f.saveAttempt) {
				q.pending = &a
			}
		} else if (s.hasMDSynced && a.markdown != codechrome.SavedMarkdown(&s.Markdown).Text) || (s.hasCodeSynced && s.codeDirty()) {
			p.start(q, a, send)
			return
		}
	}
	if f == nil {
		delete(p.paths, q.key.path)
	}
}

func (q *saveQueue) submitted(e saveEditor) bool {
	if q.flight == nil {
		return false
	}
	a := readers.UntrackValue(func() saveAttempt { return e.capture(q.key.kind) })
	return q.flight.same(q.key.kind, &a)
}

func (key docSyncKey) matchesDocument(doc *Document) bool {
	return doc != nil && doc.Path == key.path && (!doc.ready() || resolveDocumentKind(doc) == key.kind)
}
