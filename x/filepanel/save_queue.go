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
// After leaving a Panel document, only auto-save can send a follow-up.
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
	code  *editor.State
	md    *markdowneditor.State
	edits *fileEdits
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

type saveQueue struct {
	key            docSyncKey
	base           string
	owned          []string
	flight         *saveFlight
	conflict       *Document
	reload, failed bool
}

func (q *saveSession) conflicted() bool { return q != nil && q.conflict != nil }
func (q *saveSession) paused() bool     { return q != nil && (q.failed || q.conflict != nil) }

func (q *saveSession) remember(rev string) {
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

func (q *saveSession) external(doc *Document) bool {
	return doc.ready() && doc.Revision != q.base && !slices.Contains(q.owned, doc.Revision)
}

func (q *saveSession) adopt(doc *Document) {
	q.base, q.owned, q.conflict = doc.Revision, nil, nil
	q.buffer, q.markdown = nil, nil
	q.reload, q.failed = true, false
}

func (q *saveSession) publish(doc *Document, keepDirty bool) {
	if !q.external(doc) {
		return
	}
	if keepDirty {
		q.conflict = doc
		return
	}
	q.adopt(doc)
}

func (q *saveSession) observe(doc *Document, keepDirty bool) {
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

func (p *savePipeline) owns(q *saveSession) bool {
	return p.queue == q || p.paths[q.key.path] == q
}

// start reports whether the host confirmed the write before returning.
// An inline confirmation has already reported the latest draft to the host.
func (p *savePipeline) start(q *saveSession, a saveAttempt, send func(SaveRequest, func(string, error))) (confirmed bool) {
	p.nextID++
	id := p.nextID
	req := SaveRequest{ID: id, Path: q.key.path, Revision: q.base, Content: a.text(q.key.kind)}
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
		doc, valid := p.source(q.key)
		if !valid {
			if p.view {
				p.retireViewSave()
				q.failed = !q.conflicted()
			} else {
				p.retire(q)
			}
			p.updates.Refresh()
			p.releaseDetached()
			return
		}
		q.observe(doc, false)
		confirmed = err == nil
		p.finish(q, revision, err, send)
	})
	return confirmed
}

func (p *savePipeline) finish(q *saveSession, revision string, err error, send func(SaveRequest, func(string, error))) {
	f := q.flight
	q.flight = nil
	current := !q.reload && q.base == f.base
	ok := err == nil && current
	if ok {
		if revision != "" {
			q.base = revision
		} else if q.conflict != nil {
			q.base = q.conflict.Revision
		}
		q.remember(q.base)
		q.conflict = nil
		readers.Untrack(func() { q.markSaved(&f.saveAttempt) })
	} else if err == nil && revision != "" {
		q.remember(revision)
	}
	active := p.queue == q
	dirty := q.dirty()
	q.publish(f.latest, p.view && (dirty || q.composing()))
	// Refresh may consume reload immediately. The old text is no longer
	// eligible for a follow-up or a draft notification in either case.
	reload := q.reload
	if !reload && q.hasDocument() && (f.queued || current && err != nil) {
		a := readers.UntrackValue(func() saveAttempt { return q.capture() })
		same := current && a.same(q.key.kind, &f.saveAttempt)
		if same && err != nil {
			q.failed = true
			if active {
				p.cancelAutoSave()
			}
		}
		if !same && f.queued && !q.paused() && (active || p.canAutoSave != nil && p.canAutoSave()) {
			if active {
				p.cancelAutoSave()
			}
			if p.start(q, a, send) {
				return
			}
		}
	}
	if !active && q.flight == nil && (!dirty || reload) {
		p.retire(q)
	} else if active && !reload && !q.paused() && q.flight == nil && dirty && p.lastAutoSave && !p.activeTarget() {
		p.target = q.key
	}
	p.updates.Refresh()
	p.releaseDetached()

	// Notify last. The host can synchronously switch documents or reset.
	if ok && p.onSaved != nil {
		var draft func() string
		if !reload && q.hasDocument() {
			a := readers.UntrackValue(func() saveAttempt { return q.capture() })
			if !a.same(q.key.kind, &f.saveAttempt) {
				draft = a.reader(q.key.kind)
			}
		}
		p.onSaved(q.key.path, draft)
	}
}

func (q *saveSession) submitted(e saveEditor) bool {
	if q.flight == nil {
		return false
	}
	a := readers.UntrackValue(func() saveAttempt { return e.capture(q.key.kind) })
	return q.flight.same(q.key.kind, &a)
}

func (key docSyncKey) matchesDocument(doc *Document) bool {
	return doc != nil && doc.Path == key.path && (!doc.ready() || resolveDocumentKind(doc) == key.kind)
}
