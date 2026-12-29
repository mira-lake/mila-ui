package filepanel

// The host may switch files, reset the panel, or complete another write
// synchronously. State changes take effect immediately. Only the outermost
// transition calls the host, in order, including work appended by callbacks.
type saveEffect struct {
	kind    saveEffectKind
	session *saveSession
	id      uint64
	send    func(SaveRequest, func(string, error))
	read    func() string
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
		if e.kind != refreshPanel && (e.kind != reportDraft || e.read != nil) {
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
		if !valid && !(doc != nil && e.kind == reportDraft && e.read == nil) {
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
		if p.onSaved != nil && (!q.reload || e.read == nil) {
			if q.reload {
				// observe may have queued the same release while checking this one.
				p.discard(q.key.path, reportDraft)
			}
			q.hostDraft = e.read
			p.onSaved(q.key.path, e.read)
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

func (p *savePipeline) notify(q *saveSession, read func() string) {
	if p.onSaved == nil {
		// Only outstanding writes can settle between mounts. Retired
		// sessions have already released their editors and snapshots.
		if p.gate != nil && read == nil {
			q.hostDraft = nil
		} else if p.gate == nil && q.hostDraft != nil && read == nil && (q.reload || !q.dirty()) {
			p.releases = append(p.releases, draftRelease{q, q.hostDraft})
			q.hostDraft = nil
		}
		return
	}
	p.discard(q.key.path, reportDraft)
	p.enqueue(saveEffect{kind: reportDraft, session: q, read: read})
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
			next := *doc
			doc = &next
			if *doc.Draft != release.read() {
				// A replacement draft supersedes parked history, including a
				// confirmed snapshot restored before its revision was published.
				if q := p.queue; q != nil && (q.buffer != nil || q.markdown != nil) && !q.dirty() {
					a := q.capture()
					next.Content = a.text(q.key.kind)
					q.buffer, q.markdown = nil, nil
				}
				continue
			}
			next.Draft = nil
		}
		p.notify(release.session, nil)
	}
	p.releases = pending
	return doc
}

// A release queued during reconciliation runs after the load. Until
// then only that specific reader is stale, even if the text repeats.
func (p *savePipeline) importDraft(doc *Document) *Document {
	q := p.queue
	if q == nil || !doc.hasDraft() {
		return doc
	}
	draft := *doc.Draft
	for _, e := range p.effects {
		if e.kind == reportDraft && e.session == q && e.read == nil && q.hostDraft != nil && q.hostDraft() == draft {
			clean := *doc
			clean.Draft = nil
			return &clean
		}
	}
	q.hostDraft = func() string { return draft }
	return doc
}
