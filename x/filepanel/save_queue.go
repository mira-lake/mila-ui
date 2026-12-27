package filepanel

import (
	"slices"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

// SaveRequest describes one explicit or debounced write. Each Panel or View
// serializes writes per document and coalesces further requests until completion.
// Publish snapshots in order when possible. They may precede or follow complete.
type SaveRequest struct {
	// ID increases with each attempt within one State or ViewState, even across Reset.
	ID uint64
	// Path is the workspace path of the document being saved.
	Path string
	// Revision is the version from which this draft derives. Check it against
	// storage before writing to detect conflicts. If writing changes the
	// version, complete must report the new version.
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

func (a *saveAttempt) markSaved(kind Kind, md *markdowneditor.State, detached bool) {
	if a.source != nil {
		a.source.MarkSavedAt(a.code)
	}
	if kind == KindMarkdown && !detached {
		if !md.Composing() && md.Markdown() == a.markdown {
			md.MarkSaved()
		} else {
			codechrome.SavedMarkdown(md).Set(a.markdown)
		}
	}
}

type saveFlight struct {
	id uint64
	saveAttempt
	latest *Document
	queued bool
	// On departure only the final outgoing snapshot is needed. Its receipt
	// must never mark the editor that later reopens this path.
	left     bool
	outgoing *saveAttempt
}

// key tracks the last observed host revision. Only a completion or an
// accepted external document can change the draft's base.
type saveQueue struct {
	key              docSyncKey
	base             string
	owned            []string
	flight           *saveFlight
	conflict, reload *Document
	failed           bool
}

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

func (q *saveQueue) publish(doc *Document, keepDirty bool) {
	if !doc.ready() || doc.Revision == q.base || slices.Contains(q.owned, doc.Revision) {
		return
	}
	if keepDirty {
		q.conflict = doc
		return
	}
	*q = saveQueue{key: q.key, base: doc.Revision, reload: doc}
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

func (p *savePipeline) reconcile(doc *Document, synced *docSyncKey, dirty bool) *Document {
	if !doc.ready() {
		return doc
	}
	q := &p.queue
	key := docSyncKey{path: doc.Path, revision: doc.Revision, kind: resolveDocumentKind(doc)}
	if key.path != q.key.path || key.kind != q.key.kind {
		*q = saveQueue{key: key, base: key.revision}
		if prior := p.away[key.path]; prior != nil {
			delete(p.away, key.path)
			if prior.key.kind == key.kind {
				*q = *prior
				q.observe(doc, dirty)
			}
		}
		return doc
	}
	q.observe(doc, dirty)
	if q.flight == nil && q.conflict != nil && !dirty {
		q.publish(q.conflict, false)
	}
	if q.reload != nil {
		doc = q.reload
		q.reload = nil
		*synced = docSyncKey{}
		p.cancelAutoSave()
	} else {
		if p.target.path == key.path && p.target.kind == key.kind {
			p.target = key
		}
		if synced.path == key.path && synced.kind == key.kind {
			*synced = key
		}
	}
	return doc
}

func (p *savePipeline) edited() {
	if p.queue.failed {
		p.queue.failed = false
		p.updates.Refresh()
	}
}

func (p *savePipeline) submit(key docSyncKey, e saveEditor, send func(SaveRequest, func(string, error))) {
	p.cancelAutoSave()
	q := &p.queue
	if f := q.flight; f != nil {
		f.queued = true
		f.outgoing = nil
		return
	}
	a := readers.UntrackValue(func() saveAttempt { return e.capture(key.kind) })
	p.start(q, a, false, e, send)
}

func (p *savePipeline) start(q *saveQueue, a saveAttempt, left bool, e saveEditor, send func(SaveRequest, func(string, error))) {
	path := q.key.path
	text := a.markdown
	if q.key.kind != KindMarkdown {
		text = a.code.String()
	}
	p.nextID++
	id := p.nextID
	req := SaveRequest{ID: id, Path: path, Revision: q.base, Content: text}
	q.flight = &saveFlight{id: id, saveAttempt: a, left: left}
	q.remember(q.base)
	if q.failed {
		q.failed = false
		p.updates.Refresh()
	}
	send(req, func(revision string, err error) {
		q := &p.queue
		if q.flight == nil || q.flight.id != id {
			q = p.away[path]
		}
		if q == nil || q.flight == nil || q.flight.id != id {
			return
		}
		defer p.releaseDetached()
		doc, valid := p.source(q.key)
		if !valid {
			q.flight = nil
			delete(p.away, path)
			return
		}
		q.observe(doc, false)
		p.finish(q, q.flight, revision, err, e, send)
		if q != &p.queue && q.flight == nil {
			delete(p.away, path)
		}
	})
}

func (p *savePipeline) finish(q *saveQueue, f *saveFlight, revision string, err error, e saveEditor, send func(SaveRequest, func(string, error))) {
	q.flight = nil
	code, md := e.code, e.md
	kind := q.key.kind
	if err == nil {
		if revision != "" {
			q.base = revision
		} else if q.conflict != nil {
			q.base = q.conflict.Revision
		}
		q.remember(q.base)
		q.conflict = nil
		readers.Untrack(func() { f.markSaved(kind, md, f.left) })
	}
	active := q == &p.queue
	next := f.outgoing
	var dirty, composing bool
	if active {
		readers.Untrack(func() {
			if kind == KindMarkdown {
				composing = md.Composing()
				dirty = md.Dirty()
			} else {
				composing = code.Composing()
				dirty = code.Buffer != nil && code.Buffer.Modified()
			}
			if (f.queued || err != nil && !f.left) && next == nil {
				a := e.capture(kind)
				if !a.same(kind, &f.saveAttempt) {
					if f.queued {
						next = &a
					}
				} else if err != nil && !f.left {
					q.failed = true
					p.cancelAutoSave()
				}
			}
		})
	}
	q.publish(f.latest, p.view && (dirty || composing))
	if err == nil && active && !f.left && p.onSaved != nil {
		key, id := q.key, p.nextID
		p.onSaved(key.path, f.saveAttempt)
		// The host may have reset the panel or started another write.
		if q.key != key || p.nextID != id {
			return
		}
	}
	if q.flight == nil && q.reload == nil && q.conflict == nil && !q.failed {
		if next != nil {
			if active {
				p.cancelAutoSave()
			}
			p.start(q, *next, f.outgoing != nil, e, send)
		} else if active && !f.left && dirty && p.lastAutoSave && !p.activeTarget() && !composing {
			p.target = q.key
		}
	}
	p.updates.Refresh()
}

func (s *State) leave(flush, missing bool) {
	p := &s.save
	q := &p.queue
	if f := q.flight; f != nil {
		if flush || f.queued {
			a := readers.UntrackValue(func() saveAttempt {
				return s.saveEditor().capture(q.key.kind)
			})
			f.outgoing = nil
			if !a.same(q.key.kind, &f.saveAttempt) {
				f.outgoing = &a
			}
		}
		f.left = true
		f.queued = false
		if missing {
			return
		}
		if p.away == nil {
			p.away = make(map[string]*saveQueue)
		}
		prior := *q
		p.away[q.key.path] = &prior
	}
	if !missing {
		*q = saveQueue{}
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
