package filepanel

import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

// A path keeps its queue and document until it is both clean and idle.
// Only the selected path uses the mounted editor. Code keeps its native
// buffer and undo stack. Markdown restores committed text and its baseline.
type saveSession struct {
	saveQueue
	editor      *saveEditor
	buffer      *editor.Buffer
	markdown    *markdownDraft
	autoEnabled bool
	richReceipt *string
	hostDraft   bool // The last reader delivered to the host was non-nil.
}

type markdownDraft struct{ text, saved string }

func (q *saveSession) capture() saveAttempt {
	if q.markdown != nil {
		return saveAttempt{markdown: q.markdown.text}
	}
	if q.buffer != nil {
		return saveAttempt{source: q.buffer, code: q.buffer.Snapshot()}
	}
	return q.editor.capture(q.key.kind)
}

func (a saveAttempt) reader(kind Kind) func() string {
	if kind == KindMarkdown {
		text := a.markdown
		return func() string { return text }
	}
	snap := a.code
	return func() string { return snapshotText(snap) }
}

func (q *saveSession) dirty() bool {
	if q.markdown != nil {
		return q.markdown.text != q.markdown.saved
	}
	if q.buffer != nil {
		return q.buffer.Modified()
	}
	if q.editor == nil {
		return false
	}
	return readers.UntrackValue(func() bool {
		dirty, _ := q.editor.status(q.key.kind)
		return dirty
	})
}

func (q *saveSession) composing() bool {
	return readers.UntrackValue(func() bool {
		_, composing := q.editor.status(q.key.kind)
		return composing
	})
}

func (q *saveSession) markSaved(a *saveAttempt) {
	if q.key.kind != KindMarkdown {
		a.source.MarkSavedAt(a.code)
		return
	}
	if q.markdown != nil {
		q.markdown.saved = a.markdown
		return
	}
	q.editor.md.MarkSavedAs(a.markdown)
}

// watchMarkdown reconciles host confirmations without treating them as edits.
// finish already handles the panel's own writes, even if the watcher runs
// after the surrounding UI event batch.
func (p *savePipeline) watchMarkdown(md *markdowneditor.State, inputPending func() bool) {
	baseline := codechrome.SavedMarkdown(md)
	readers.WatchUint64(baseline.Confirmations().Get, func(seq, _ uint64) {
		q := p.queue
		if seq == p.mdReceipt {
			return
		}
		p.mdReceipt = seq
		if p.depth != 0 || q == nil || q.key.kind != KindMarkdown || q.reload {
			return
		}
		if q.flight != nil {
			q.flight.pendingConfirmation = true
			return
		}
		p.begin()
		defer p.end()
		committed := q.capture()
		failed := q.failed
		dirty := p.applyMarkdownConfirmation(q, committed)
		if !dirty {
			if failed || p.view && q.conflicted() && !inputPending() {
				p.refresh(q)
			}
		} else if !q.paused() && q.autoEnabled && !p.activeTarget() {
			p.target = q.key
			p.refresh(q)
		}
	})
}

// applyMarkdownConfirmation reports whether the committed text is still dirty.
// A receipt can outlive the active tab, so use the parked baseline when present.
func (p *savePipeline) applyMarkdownConfirmation(q *saveSession, committed saveAttempt) bool {
	var saved string
	if q.markdown != nil {
		saved = q.markdown.saved
	} else {
		saved = codechrome.SavedMarkdown(q.editor.md).Text
	}
	dirty := committed.markdown != saved
	if !dirty {
		q.failed = false
		if p.queue == q {
			p.cancelAutoSave()
		}
	}
	if !p.view {
		var read func() string
		if dirty {
			read = committed.reader(KindMarkdown)
		}
		p.notify(q, read)
	}
	return dirty
}

func (p *savePipeline) retire(q *saveSession) {
	if p.queue == q {
		p.queue = nil
		p.cancelAutoSave()
	}
	if p.paths[q.key.path] == q {
		delete(p.paths, q.key.path)
	}
	q.flight = nil
	q.buffer, q.markdown, q.editor = nil, nil, nil
}

func (p *savePipeline) attach(doc *Document, key docSyncKey, e saveEditor) {
	q := p.paths[key.path]
	release := false
	if q != nil && q.key.kind != key.kind {
		release = q.hostDraft
		p.retire(q)
		q = nil
	}
	if q == nil {
		p.discard(key.path, allEffects)
		q = &saveSession{saveQueue: saveQueue{key: key, base: key.revision}}
		if release {
			q.hostDraft = true
			p.notify(q, nil)
		}
		if !p.view {
			if p.paths == nil {
				p.paths = make(map[string]*saveSession)
			}
			p.paths[key.path] = q
		}
	} else {
		if q.flight != nil && q.hasDocument() && !q.submittedSession() {
			p.observe(q, doc, false)
		} else {
			q.key = key
			p.publish(q, doc, false)
			if q.flight != nil {
				q.flight.latest = nil
			}
		}
	}
	q.editor = &e
	p.queue = q
}

func (q *saveSession) hasDocument() bool {
	return q.buffer != nil || q.markdown != nil || q.editor.available(q.key.kind)
}

func (q *saveSession) submittedSession() bool {
	a := q.capture()
	return q.flight.same(q.key.kind, &a)
}

func (s *State) leave(flush bool, send func(SaveRequest, func(string, error))) {
	p := &s.save
	p.begin()
	defer p.end()
	q := p.queue
	s.settleRich()
	p.cancelAutoSave()
	q.autoEnabled = false
	q.richReceipt = nil
	if q.reload {
		// A superseded editor must never become a parked draft.
		s.discardPreedit()
		if q.flight == nil {
			p.retire(q)
		} else {
			p.queue, q.editor = nil, nil
			q.flight.queued = noSave
		}
		return
	}
	if q.key.kind == KindMarkdown {
		replaceSelection := s.richSelection(&s.Markdown) != nil
		a := readers.UntrackValue(func() saveAttempt { return q.editor.capture(KindMarkdown) })
		s.discardPreedit()
		q.markdown = &markdownDraft{text: a.markdown, saved: codechrome.SavedMarkdown(&s.Markdown).Text}
		if replaceSelection && p.onSaved != nil {
			if q.dirty() {
				p.notify(q, a.reader(KindMarkdown))
			} else if q.hostDraft {
				p.notify(q, nil)
			}
		}
	} else if s.hasCodeSynced && s.Code.Buffer != nil {
		s.discardPreedit()
		q.buffer = s.Code.Buffer
	}
	p.queue, q.editor = nil, nil
	if f := q.flight; f != nil {
		if !s.outgoingWritable {
			f.queued = noSave
		} else if flush && q.hasDocument() && !q.submittedSession() {
			f.request(automaticSave)
		} else {
			f.request(noSave)
		}
		return
	}
	if !q.dirty() {
		p.retire(q)
	} else if flush && q.key.path != "" && !q.failed {
		p.start(q, q.capture(), send)
	}
}
