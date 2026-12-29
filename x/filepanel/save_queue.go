package filepanel

import (
	"slices"
	"strings"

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
// An explicit request takes precedence over any queued auto-save.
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
	if before, marked := e.edits.beforeComposition(); marked {
		if kind == KindMarkdown {
			return saveAttempt{markdown: snapshotText(before)}
		}
		return saveAttempt{code: before, source: e.code.Buffer}
	}
	if kind == KindMarkdown {
		if before := e.edits.richSelection(e.md); before != nil {
			return saveAttempt{markdown: *before}
		}
		return saveAttempt{markdown: e.md.Markdown()}
	}
	return saveAttempt{source: e.code.Buffer, code: e.code.Buffer.Snapshot()}
}

func (a *saveAttempt) same(kind Kind, b *saveAttempt) bool {
	if kind == KindMarkdown {
		return a.markdown == b.markdown
	}
	if !codechrome.SnapshotsEqual(a.code, b.code) {
		return false
	}
	// Line ending conversions can leave both normalized text and version unchanged.
	for i := range a.code.LineCount() - 1 {
		if a.code.LineEndingAt(i) != b.code.LineEndingAt(i) {
			return false
		}
	}
	return true
}

func (a *saveAttempt) text(kind Kind) string {
	if kind == KindMarkdown {
		return a.markdown
	}
	return snapshotText(a.code)
}

type saveHandler func(SaveRequest, func(string, error))

type saveIntent uint8

const (
	noSave saveIntent = iota
	explicitSave
	automaticSave
)

type saveFlight struct {
	id   uint64
	base string
	saveAttempt
	latest              *Document
	queued              saveIntent
	pendingConfirmation bool
	interrupted         bool
	detached            bool
	moved               bool
}

func (f *saveFlight) request(intent saveIntent) {
	if f.queued != explicitSave {
		f.queued = intent
	}
}

// A late receipt can confirm text and honor an explicit request, but
// cannot restart a timer belonging to the previous mount.
func (q *saveSession) endMount() {
	if f := q.flight; f != nil {
		f.detached = true
		f.request(noSave)
	}
}

type saveQueue struct {
	key             docSyncKey
	base            string
	owned           []string
	flight          *saveFlight
	conflict        *Document
	reload, failed  bool
	waitingExplicit bool
	autoStopped     bool
}

// A retained view must wait for a new edit or save request. A detached
// write can leave the draft clean, so settle it before offering manual save.
func (q *saveSession) retainDraft(saved *saveAttempt) {
	switch {
	case q.flight != nil:
		q.autoStopped = false
	case saved != nil && q.composing():
		// A replacement can make a clean editor look dirty during preedit.
		committed := readers.UntrackValue(func() saveAttempt { return q.capture() })
		q.autoStopped = !saved.same(q.key.kind, &committed)
	default:
		q.autoStopped = q.dirty()
	}
}

func (q *saveSession) resumeAutoSave() bool {
	changed := q.failed || q.autoStopped
	q.failed, q.autoStopped = false, false
	return changed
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
	// A watcher can publish an earlier save even after a newer external load.
	q.base, q.conflict = doc.Revision, nil
	q.buffer, q.markdown, q.richReceipt = nil, nil, nil
	q.reload, q.autoEnabled = true, false
	q.resumeAutoSave()
	q.waitingExplicit = false
	// Keep the outstanding write for serialization, but only a new
	// request may save edits to the replacement.
	if q.flight != nil {
		q.flight.queued = noSave
	}
}

func (p *savePipeline) publish(q *saveSession, doc *Document, keepDirty bool) {
	if !q.external(doc) {
		return
	}
	// A host can carry the same draft across a storage change. Preserve
	// its original base so an explicit save can detect the conflict.
	if !p.view && doc.hasDraft() {
		if q.hostDraft == nil && q.conflicted() && q.conflict.Draft != nil && *doc.Draft == *q.conflict.Draft {
			// A publication can race the host's withdrawal of a conflicting
			// draft. Reload its bytes but keep the original write base.
			base := q.base
			p.adopt(q, doc)
			q.base, q.conflict = base, doc
			return
		}
		if q.hostDraft != nil && *doc.Draft == q.hostDraft() && q.unsettled() {
			keepDirty = true
			if p.queue == q {
				p.cancelAutoSave()
			}
		}
	}
	if keepDirty {
		// A save requested after this conflict can resolve it. A request
		// queued before the conflict must not write subsequent edits.
		if f := q.flight; f != nil && (q.conflict == nil || q.conflict.Revision != doc.Revision) {
			f.interrupted = true
			f.queued = noSave
			q.waitingExplicit = false
		}
		q.conflict = doc
		return
	}
	p.adopt(q, doc)
}

func (p *savePipeline) adopt(q *saveSession, doc *Document) {
	q.adopt(doc)
	p.discard(q.key.path, reportChange)
	// A different draft on the replacement already belongs to the host.
	if q.hostDraft != nil && (doc.Draft == nil || *doc.Draft == q.hostDraft()) {
		p.notify(q, nil)
	} else {
		q.hostDraft = nil
		p.discard(q.key.path, reportDraft)
	}
}

func (p *savePipeline) observe(q *saveSession, doc *Document, keepDirty bool) {
	if !doc.ready() || q.key.revision == doc.Revision {
		return
	}
	q.key.revision = doc.Revision
	if q.flight != nil {
		q.flight.latest = doc
		return
	}
	p.publish(q, doc, keepDirty)
}

// A new session or external replacement starts a load. Confirming a
// write only advances the revision of the current editor.
func (p *savePipeline) reconcile(doc *Document, synced *docSyncKey, dirty bool, e saveEditor) bool {
	q := p.queue
	if !doc.ready() {
		// A panel may leave this loading tab before the receipt arrives.
		// Keep the manual request with the document until it is writable.
		if !p.view && doc != nil && doc.Loading && q != nil && q.flight != nil && q.flight.queued == explicitSave {
			q.waitingExplicit = true
			q.flight.queued = noSave
		}
		return false
	}
	key := docSyncKey{path: doc.Path, revision: doc.Revision, kind: resolveDocumentKind(doc)}
	if q == nil || q.key.path != key.path || q.key.kind != key.kind {
		if key.kind == KindMarkdown {
			// An earlier confirmation in this batch belongs to the outgoing file.
			p.mdReceipt = codechrome.SavedMarkdown(e.md).Confirmations().Peek()
		}
		p.attach(doc, key, e)
		p.queue.reload = false
		p.resumeExplicit(doc)
		return true
	}
	p.observe(q, doc, dirty)
	if !q.reload && q.flight == nil && q.conflict != nil && !dirty && (p.view || !q.unsettled()) {
		// Undo resolved a conflict. Even a previously seen revision can
		// now be the document the host wants to display.
		p.adopt(q, doc)
	}
	if q.reload {
		q.reload = false
		*synced = docSyncKey{}
		p.cancelAutoSave()
		return true
	}
	p.resumeExplicit(doc)
	if p.target.path == key.path && p.target.kind == key.kind {
		p.target = key
	}
	if synced.path == key.path && synced.kind == key.kind {
		*synced = key
	}
	return false
}

func (p *savePipeline) resumeExplicit(doc *Document) {
	q := p.queue
	if !q.waitingExplicit {
		return
	}
	q.waitingExplicit = false
	if !q.paused() && (q.flight != nil || q.dirty()) {
		if send := p.followUp(doc, explicitSave); send != nil {
			p.submit(q.key, explicitSave, send)
		}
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
	p.publish(q, f.latest, dirty)
	if dirty && !q.paused() && q.autoEnabled {
		p.target = q.key
	}
}

func (p *savePipeline) edited() {
	q := p.queue
	if q == nil {
		return
	}
	if q.flight != nil {
		// A new edit can arm the current mount even when the original
		// attempt belonged to an earlier one.
		q.flight.detached = false
	}
	if p.view && p.resolveMatchingEdit(q) || q.resumeAutoSave() {
		p.refresh(q)
	}
}

// The existing editor already holds the published bytes. Confirm them
// in place so the next edit, even in this event, uses the published base.
func (p *savePipeline) resolveMatchingEdit(q *saveSession) bool {
	if !q.conflicted() || q.flight != nil || !q.hasDocument() || q.editor != nil && q.composing() {
		return false
	}
	content := q.conflict.Content
	a := readers.UntrackValue(func() saveAttempt { return q.capture() })
	// Code snapshots count one byte for every line break, including CRLF.
	if q.key.kind != KindMarkdown && a.code.Len() != len(content)-strings.Count(content, "\r\n") {
		return false
	}
	if a.text(q.key.kind) != content {
		return false
	}
	q.base, q.conflict = q.conflict.Revision, nil
	q.remember(q.base)
	q.resumeAutoSave()
	readers.Untrack(func() { q.markSaved(&a) })
	if p.queue == q {
		p.cancelAutoSave()
		if q.key.kind == KindMarkdown {
			p.mdReceipt = codechrome.SavedMarkdown(q.editor.md).Confirmations().Peek()
		}
	}
	return true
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

func (p *savePipeline) submit(key docSyncKey, intent saveIntent, send func(SaveRequest, func(string, error))) {
	p.begin()
	defer p.end()
	q := p.queue
	if q == nil || q.reload || key.path == "" || key.kind == KindAuto || key.path != q.key.path || key.kind != q.key.kind || !q.hasDocument() {
		return
	}
	p.cancelAutoSave()
	if f := q.flight; f != nil {
		f.request(intent)
		return
	}
	a := readers.UntrackValue(func() saveAttempt { return q.capture() })
	p.start(q, a, send)
}

func (p *savePipeline) owns(q *saveSession) bool {
	return p.queue == q || p.paths[q.key.path] == q
}

func (p *savePipeline) start(q *saveSession, a saveAttempt, send func(SaveRequest, func(string, error))) {
	p.nextID++
	q.flight = &saveFlight{id: p.nextID, base: q.base, saveAttempt: a}
	q.remember(q.base)
	if q.resumeAutoSave() {
		p.refresh(q)
	}
	p.enqueue(saveEffect{kind: sendWrite, session: q, id: p.nextID, send: send})
}

func (p *savePipeline) invalidate(q *saveSession, doc *Document) {
	if p.view {
		p.retireViewSave()
		q.failed = !q.conflicted()
	} else {
		p.retire(q)
		if doc != nil && q.hostDraft != nil && (doc.Draft == nil || *doc.Draft == q.hostDraft()) {
			p.notify(q, nil)
		}
	}
	p.refresh(nil)
}

func (p *savePipeline) dispatch(q *saveSession, f *saveFlight, send func(SaveRequest, func(string, error))) {
	id := f.id
	req := SaveRequest{ID: id, Path: q.key.path, Revision: f.base, Content: f.text(q.key.kind)}
	send(req, func(revision string, err error) {
		if !p.owns(q) || q.flight == nil || q.flight.id != id {
			return
		}
		p.begin()
		defer p.end()
		doc, valid := p.source(q.key)
		if !valid {
			// An unmounted panel can lose its data source before the host
			// settles a write. Only a mounted root change retires its drafts.
			if !p.view && p.gate == nil && doc == nil {
				p.finish(q, revision, err, nil, true)
				return
			}
			p.invalidate(q, doc)
			return
		}
		p.observe(q, doc, false)
		var followUp saveHandler
		if f.queued != noSave && p.followUp != nil {
			followUp = p.followUp(doc, f.queued)
		}
		if f.moved {
			p.retireViewSave()
			if f.queued == explicitSave && !q.paused() && q.dirty() {
				if doc == nil || doc.Loading {
					q.waitingExplicit = true
				} else if followUp != nil {
					p.submit(q.key, explicitSave, followUp)
				}
			}
			p.refresh(q)
			return
		}
		p.finish(q, revision, err, followUp, doc != nil && doc.Loading)
	})
}

func (p *savePipeline) finish(q *saveSession, revision string, err error, send saveHandler, loading bool) {
	f := q.flight
	// Undo already handed the host the previous baseline. A successful
	// write changes its saved status without changing the reader.
	undo := err == nil && q.hostDraft != nil && !q.dirty() && q.pendingOverwrite()
	q.flight = nil
	// Revision identifiers have no ordering. Only an exact echo can
	// confirm a publication that interrupted this attempt.
	conflict := q.conflict
	interrupted := f.interrupted && conflict != nil &&
		(err != nil || revision == "" || revision != conflict.Revision || f.text(q.key.kind) != conflict.Content)
	current := !interrupted && !q.reload && q.base == f.base
	ok := err == nil && current
	if ok {
		if revision != "" {
			q.base = revision
		} else if q.conflict != nil {
			q.base = q.conflict.Revision
		}
		q.remember(q.base)
		q.conflict = nil
		owner, base := q.editor, q.base
		// A dirty observer may switch tabs before finish returns. Queue the
		// release now so a newer draft can replace it or Reset can cancel it.
		if !undo && owner != nil && q.hostDraft != nil && p.onSaved != nil {
			p.notify(q, nil)
		}
		readers.Untrack(func() { q.markSaved(&f.saveAttempt) })
		// A dirty observer can reset or replace the document synchronously.
		if !p.owns(q) || q.editor != owner || q.base != base || q.flight != nil || q.reload {
			return
		}
		if q.key.kind == KindMarkdown && p.queue == q {
			baseline := codechrome.SavedMarkdown(q.editor.md)
			p.mdReceipt = baseline.Confirmations().Peek()
			if baseline.Text != f.markdown {
				p.applyMarkdownConfirmation(q, readers.UntrackValue(func() saveAttempt { return q.capture() }))
				return
			}
		}
	} else if err == nil && revision != "" && (!interrupted || revision != conflict.Revision) {
		q.remember(revision)
	}
	active := p.queue == q
	dirty := q.dirty()
	p.publish(q, f.latest, p.view && q.unsettled())
	var draft func() string
	if !q.reload && q.hasDocument() && (f.queued != noSave || current && err != nil || ok && p.onSaved != nil) {
		a := readers.UntrackValue(func() saveAttempt { return q.capture() })
		same := current && a.same(q.key.kind, &f.saveAttempt)
		if same && err != nil {
			q.failed = true
			if active {
				p.cancelAutoSave()
			}
		}
		// Success supersedes a peer receipt. On failure, reconcile the
		// latest committed draft before retrying any queued write.
		if current && err != nil && f.pendingConfirmation {
			dirty = p.applyMarkdownConfirmation(q, a)
			if !dirty {
				f.queued = noSave
			}
		} else if current && err != nil && q.hostDraft != nil && !q.unsettled() {
			// The failed write left storage unchanged. A queued retry
			// below can only submit the same committed text.
			p.notify(q, nil)
		}
		canFollow := !q.paused() || interrupted && q.conflict == conflict && f.queued == explicitSave
		if !same && f.queued == explicitSave && canFollow && loading {
			q.waitingExplicit = true
		}
		if !same && f.queued != noSave && canFollow && send != nil {
			if active {
				p.cancelAutoSave()
			}
			p.start(q, a, send)
		}
		// The mounted rich editor exposes the selection deletion to draft
		// observers. A queued write above still needs the pre-composition text.
		if ok && active && q.key.kind == KindMarkdown && p.onSaved != nil && q.editor.edits.richSelection(q.editor.md) != nil {
			before := q.editor.edits.richBefore
			a.markdown = readers.UntrackValue(func() string { return q.editor.md.Markdown() })
			if a.markdown != *before {
				q.richReceipt = before
			}
			same = a.markdown == f.markdown
		}
		if ok && !same && p.onSaved != nil {
			draft = a.reader(q.key.kind)
		}
	}
	// A publication deferred until this receipt is not a user edit.
	if conflict != nil && q.conflict == conflict && q.flight == nil && !q.waitingExplicit && p.resolveMatchingEdit(q) {
		dirty, draft = false, nil
		if !p.view && !ok {
			p.notify(q, nil)
		}
	}
	if p.view && f.detached && !p.activeTarget() {
		if ok {
			q.retainDraft(&f.saveAttempt)
		} else {
			q.retainDraft(nil)
		}
	}
	if !active && q.flight == nil && (!dirty || q.reload) {
		p.releaseClean(q)
	} else if active && !q.reload && !q.paused() && q.flight == nil && dirty && !f.detached && q.autoEnabled && !p.activeTarget() {
		p.target = q.key
	}
	p.refresh(q)
	if ok && !q.reload && (!undo || q.richReceipt != nil) {
		p.notify(q, draft)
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
