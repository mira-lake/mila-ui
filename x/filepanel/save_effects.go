package filepanel

import "slices"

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
	clear(p.effects)
	p.effects = p.effects[:0]
}

func (p *savePipeline) drain() {
	p.draining = true
	defer func() {
		p.draining = false
		p.clearEffects()
		p.releaseDetached()
	}()
	for len(p.effects) != 0 {
		e := p.effects[0]
		p.effects = slices.Delete(p.effects, 0, 1)
		p.run(e)
	}
}

// Rebuilding a path starts a new reader lifetime. Within one lifetime
// a newer draft or an external replacement can supersede one kind of notice.
func (p *savePipeline) discard(path string, kind saveEffectKind) {
	for i := len(p.effects) - 1; i >= 0; i-- {
		e := &p.effects[i]
		if (kind == allEffects || kind == e.kind) && e.session != nil && e.session.key.path == path {
			p.effects = slices.Delete(p.effects, i, i+1)
		}
	}
}

func (p *savePipeline) run(e saveEffect) {
	q := e.session
	if q == nil {
		// The source was invalidated and its observers still need a refresh.
		p.updates.Refresh()
		return
	}
	if !p.owns(q) {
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
		if !valid {
			if e.kind == sendWrite {
				p.invalidate(q)
			}
			return
		}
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
	p.effects = append(p.effects, e)
}

func (p *savePipeline) notify(q *saveSession, read func() string) {
	if p.onSaved == nil {
		return
	}
	p.discard(q.key.path, reportDraft)
	p.effects = append(p.effects, saveEffect{kind: reportDraft, session: q, read: read})
}

func (p *savePipeline) change(q *saveSession, fn func(string, string), text string) {
	if q != nil {
		p.effects = append(p.effects, saveEffect{kind: reportChange, session: q, change: fn, text: text})
	}
}
