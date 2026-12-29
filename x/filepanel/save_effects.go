package filepanel

import "github.com/mira-lake/mila-ui/internal/uishared/readers"

// The host may switch files, reset the panel, or complete another write
// synchronously. State changes take effect immediately. Only the outermost
// transition calls the host, in order, including work appended by callbacks.
type saveEffect struct {
	kind    saveEffectKind
	session *saveSession
	id      uint64
	send    func(SaveRequest, func(string, error))
	draft   *draftSnapshot
	change  func(string, string)
	text    string
}

type saveEffectKind uint8

const (
	allEffects saveEffectKind = iota
	refreshPanel
	sendWrite
	reportDraft
	reportChange
)

func (p *savePipeline) begin() { p.depth++ }

func (p *savePipeline) end() {
	p.depth--
	if p.depth == 0 && !p.draining && len(p.effects) != 0 {
		p.drain()
	}
}

func (p *savePipeline) clearEffects() {
	// A reserved attempt has no host receipt until its effect runs.
	for _, e := range p.effects {
		if e.kind == sendWrite {
			if f := e.session.flight; f != nil && f.id == e.id {
				e.session.flight = nil
			}
		}
	}
	clear(p.effects)
	p.effects = p.effects[:0]
}

// Keep the slice growth path in one place across all event producers.
//
//go:noinline
func (p *savePipeline) enqueue(e saveEffect) {
	old := p.effects
	p.effects = append(old, e)
	if len(old) == cap(old) {
		// A drain may still reuse the original backing array.
		clear(old)
	}
}

func (p *savePipeline) drain() {
	p.draining = true
	defer func() {
		p.draining = false
		p.clearEffects()
		p.releaseDetached()
	}()
	// Expose only the unprocessed tail to reentrant callbacks. Reuse the
	// original storage when the last item is popped.
	storage := p.effects[:0]
	for len(p.effects) != 0 {
		e := p.effects[0]
		p.effects[0] = saveEffect{}
		p.effects = p.effects[1:]
		if len(p.effects) == 0 {
			p.effects = storage
		}
		p.run(e)
	}
}

// Rebuilding a path starts a new reader lifetime. Within one lifetime
// a newer draft or an external replacement can supersede one kind of notice.
func (p *savePipeline) discard(path string, kind saveEffectKind) {
	n := 0
	for i := range p.effects {
		e := &p.effects[i]
		if (kind == allEffects || kind == e.kind) && e.session != nil && e.session.key.path == path {
			continue
		}
		if i != n {
			p.effects[n] = *e
		}
		n++
	}
	clear(p.effects[n:])
	p.effects = p.effects[:n]
}

func (p *savePipeline) run(e saveEffect) {
	q := e.session
	if q == nil {
		// The source was invalidated and its observers still need a refresh.
		p.updates.Refresh()
		return
	}
	owned := p.owns(q)
	if !owned {
		// A clean departed document still owes the host a reader release.
		if e.kind != refreshPanel && (e.kind != reportDraft || e.draft != nil) {
			return
		}
	}
	if e.id != 0 && (q.flight == nil || q.flight.id != e.id) {
		return
	}
	var doc *Document
	if p.source != nil {
		var valid bool
		doc, valid = p.source(q.key)
		if !valid && !(doc != nil && e.kind == reportDraft && e.draft == nil) {
			if e.kind == sendWrite {
				p.invalidate(q, doc)
			}
			return
		}
	}
	// A host update inside a batch is already readable, even though the
	// panel has not reconciled it yet. View keeps its own conflict policy.
	if (e.kind == reportDraft || e.kind == reportChange) && !p.view && owned && q.flight == nil {
		p.observe(q, doc, false)
	}
	switch e.kind {
	case refreshPanel:
		p.updates.Refresh()
	case sendWrite:
		// A callback ahead of this write can publish a new document
		// while the attempt is reserved but has not reached the host.
		f := q.flight
		p.observe(q, doc, false)
		if q.reload || q.base != f.base || q.external(f.latest) {
			q.flight = nil
			p.publish(q, f.latest, p.view && (q.dirty() || q.composing()))
			if p.queue != q && (q.reload || !q.dirty()) {
				p.retire(q)
			}
			p.refresh(q)
			return
		}
		p.dispatch(q, f, e.send)
	case reportDraft:
		if e.draft != nil && e.draft.baseline != q.baseline {
			p.settle(q, nil, nil)
			return
		}
		if p.onSaved != nil && (!q.reload || e.draft == nil) {
			if q.reload {
				// observe may have queued the same release while checking this one.
				p.discard(q.key.path, reportDraft)
			}
			q.withdrawn = nil
			if e.draft == nil && doc != nil && doc.Revision == q.base {
				q.withdrawn = doc.Draft
			}
			q.hostDraft = e.draft
			p.onSaved(q.key.path, e.draft.reader())
		}
	case reportChange:
		if !q.reload {
			e.change(q.key.path, e.text)
		}
	}
}

func (p *savePipeline) refresh(q *saveSession) {
	e := saveEffect{kind: refreshPanel, session: q}
	if q != nil && q.flight != nil {
		e.id = q.flight.id
	}
	p.enqueue(e)
}

// A draft belongs to the host until the committed editor and storage agree.
// During replacement only the old reader can be withdrawn. A different
// draft in the publication already belongs to the replacement.
func (p *savePipeline) settle(q *saveSession, replacement *Document, confirmed *saveAttempt) {
	if q != nil {
		p.settleDraft(q, replacement, confirmed, q.conflict)
	}
}

func (p *savePipeline) settleDraft(q *saveSession, replacement *Document, confirmed *saveAttempt, prior *Document) {
	var next *draftSnapshot
	if replacement != nil {
		if replacement.Draft != nil && q.hostDraft != nil && *replacement.Draft != q.hostDraft.text() {
			q.hostDraft = nil
		}
	} else {
		if q.reload || !q.hasDocument() {
			return
		}
		pending := q.editor != nil && (q.composing() || q.editor.edits.composing())
		if pending && confirmed == nil {
			return
		}
		// A publication deferred until this receipt is not a matching edit.
		if !pending && q.flight == nil && !q.waitingExplicit && q.conflicted() && q.conflict == prior {
			matched := p.resolveMatchingEdit(q)
			if !p.owns(q) || q.reload {
				return
			}
			if p.queue == q && (matched || !q.dirty()) {
				p.refresh(q)
			}
		}
		dirty := q.dirty()
		var a saveAttempt
		if confirmed != nil || !p.view && p.onSaved != nil && (dirty || q.flight != nil) {
			a = readers.UntrackValue(func() saveAttempt { return q.capture() })
			if q.richReceipt != nil {
				a.markdown = readers.UntrackValue(func() string { return q.editor.md.Markdown() })
			}
			if pending {
				dirty = !a.same(q.key.kind, confirmed)
			}
		}
		if confirmed != nil && !dirty {
			q.resumeAutoSave()
			if p.queue == q {
				p.cancelAutoSave()
			}
		}
		if p.view {
			return
		}
		if dirty || q.pendingOverwrite() {
			if p.onSaved == nil {
				return
			}
			next = &draftSnapshot{saveAttempt: a, baseline: q.baseline}
		}
	}
	p.discard(q.key.path, reportDraft)
	if next.sameDraft(q.hostDraft, q.key.kind) {
		return
	}
	if p.onSaved == nil {
		if p.gate == nil {
			p.releases = append(p.releases, draftRelease{q, q.hostDraft.reader()})
		}
		q.hostDraft = nil
		return
	}
	p.enqueue(saveEffect{kind: reportDraft, session: q, draft: next})
}

func (p *savePipeline) change(q *saveSession, fn func(string, string), text string) {
	if q != nil {
		p.enqueue(saveEffect{kind: reportChange, session: q, change: fn, text: text})
	}
}

// Between mounts the host may have replaced its copy of a saved draft.
type draftRelease struct {
	session *saveSession
	read    func() string
}

func (p *savePipeline) releaseDrafts(doc *Document) *Document {
	var pending []draftRelease
	for _, release := range p.releases {
		samePath := doc != nil && doc.Path == release.session.key.path
		if samePath && doc.Loading {
			pending = append(pending, release)
			continue
		}
		if samePath && doc.Draft != nil {
			if *doc.Draft != release.read() {
				continue
			}
			next := *doc
			next.Draft = nil
			doc = &next
		}
		p.enqueue(saveEffect{kind: reportDraft, session: release.session})
	}
	p.releases = pending
	return doc
}

// A release queued during reconciliation runs after the load. Until
// then only that specific reader is stale, even if the text repeats.
func (p *savePipeline) importDraft(doc *Document) *Document {
	q := p.queue
	if q != nil && q.key.kind == KindMarkdown {
		q.mdBase = doc.Content
	}
	if q == nil || !doc.hasDraft() {
		return doc
	}
	draft := *doc.Draft
	for _, e := range p.effects {
		if e.kind == reportDraft && e.session == q && e.draft == nil && q.hostDraft != nil && q.hostDraft.text() == draft {
			clean := *doc
			clean.Draft = nil
			return &clean
		}
	}
	q.withdrawn = nil
	q.hostDraft = &draftSnapshot{saveAttempt: saveAttempt{markdown: draft}, baseline: q.baseline}
	return doc
}

// Both a parked editor and a delayed confirmation can supply the saved
// bytes. A new host draft belongs on top of those bytes, even if the
// published revision has not caught up with the receipt yet.
func (p *savePipeline) restoreDraft(doc *Document) *Document {
	q := p.queue
	if doc.Draft == nil || q.buffer == nil && q.markdown == nil || q.flight != nil || q.dirty() {
		return doc
	}
	if q.withdrawn != nil && *q.withdrawn == *doc.Draft {
		return doc
	}
	a := q.capture()
	saved := a.text(q.key.kind)
	if saved == *doc.Draft {
		return doc
	}
	next := *doc
	next.Content = saved
	p.settle(q, &next, nil)
	q.buffer, q.markdown = nil, nil
	return &next
}
