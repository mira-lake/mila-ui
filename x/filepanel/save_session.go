package filepanel

import (
	"slices"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

// A path keeps its queue while dirty, saving or holding open tab history.
// Only the selected path uses the mounted editor. Code keeps its native
// buffer. Markdown keeps committed bytes independently of its undo stack.
type saveSession struct {
	saveQueue
	editor      *saveEditor
	buffer      *editor.Buffer
	codeBase    editor.Snapshot
	markdown    *markdownDraft
	keepHistory bool
	autoEnabled bool
	richReceipt *string
	baseline    uint64
	mdBase      string
	hostDraft   *draftSnapshot // Last shared draft, whether imported or reported.
}

type markdownDraft struct {
	text, saved  string
	resume       codechrome.ResumeMarkdown
	forcedSource bool
}

func (q *saveSession) capture() saveAttempt {
	if q.markdown != nil {
		return saveAttempt{markdown: q.markdown.text}
	}
	if q.buffer != nil {
		return saveAttempt{source: q.buffer, code: q.buffer.Snapshot()}
	}
	return q.editor.capture(q.key.kind)
}

// Markdown peer confirmations may advance the saved bytes without
// changing the revision the host assigned to this editor.
type draftSnapshot struct {
	saveAttempt
	baseline uint64
}

func (a *draftSnapshot) text() string {
	if a.source == nil {
		return a.markdown
	}
	return snapshotText(a.code)
}

func (a *draftSnapshot) reader() func() string {
	if a == nil {
		return nil
	}
	if a.source == nil {
		text := a.markdown
		return func() string { return text }
	}
	snap := a.code
	return func() string { return snapshotText(snap) }
}

func (a *draftSnapshot) sameDraft(b *draftSnapshot, kind Kind) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.baseline != b.baseline {
		return false
	}
	if b.source == nil {
		return a.matchesText(kind, b.markdown)
	}
	return a.same(kind, &b.saveAttempt)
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

func (q *saveSession) editorDirty() bool {
	return q.editor.available(q.key.kind) && readers.UntrackValue(func() bool { return q.committedDirty() })
}

func (q *saveSession) committedDirty() bool {
	if e := q.editor; e != nil {
		if q.key.kind == KindMarkdown && e.md.Composing() {
			return q.capture().markdown != codechrome.SavedMarkdown(e.md).Get()
		}
		if q.key.kind != KindMarkdown && e.code.Composing() {
			return e.edits.codeBeforeDirty
		}
	}
	return q.dirty()
}

// Rich preedit can leave the saved text untouched. Wait for the
// composition to settle before retiring a draft or adopting a conflict.
func (q *saveSession) unsettled() bool {
	return q.dirty() || q.editor != nil && q.composing()
}

func (q *saveSession) composing() bool {
	return readers.UntrackValue(func() bool {
		_, composing := q.editor.status(q.key.kind)
		return composing
	})
}

// Even an unversioned write can change the saved bytes. Record the
// baseline before notifying observers that can synchronously switch files.
func (q *saveSession) confirm(changed bool, markdown string) {
	if changed || q.mdBase != markdown {
		q.baseline++
		q.mdBase = markdown
	}
}

func (q *saveSession) markSaved(a *saveAttempt, changed bool) {
	q.confirm(changed, a.markdown)
	if q.key.kind != KindMarkdown {
		q.codeBase = a.code
		a.source.MarkSavedAt(a.code)
		if q.editor != nil && q.editor.edits.composing() {
			committed := q.capture()
			q.editor.edits.codeBeforeDirty = !committed.same(q.key.kind, a)
		}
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
		manual := q.failed || !p.activeTarget() && committed.markdown != q.mdBase
		q.confirm(false, baseline.Text)
		p.settle(q, nil, &saveAttempt{markdown: baseline.Text})
		dirty := committed.markdown != baseline.Text
		if !dirty {
			if manual || q.conflicted() && !inputPending() {
				p.refresh(q)
			}
		} else if !q.paused() && !manual && q.autoEnabled && !p.activeTarget() {
			p.target = q.key
			p.refresh(q)
		}
	})
}

func (q *saveSession) savedMarkdown() string {
	if q.markdown != nil {
		return q.markdown.saved
	}
	return codechrome.SavedMarkdown(q.editor.md).Text
}

// A successful receipt can precede the host snapshot by several tab
// switches. Keep the confirmed bytes without retaining an editor or history.
type confirmedFile struct {
	key   docSyncKey
	owned []string
	text  string
}

func (q *saveSession) hasHistory() bool {
	if q.markdown != nil {
		return q.markdown.resume != nil
	}
	return q.buffer != nil && (q.buffer.CanUndo() || q.buffer.CanRedo())
}

func (p *savePipeline) releaseClean(q *saveSession) {
	if q.conflicted() {
		// An undone conflict has no history or saved baseline to restore.
		p.retire(q)
		return
	}
	if !q.reload && q.keepHistory && q.hasHistory() {
		return
	}
	// Even an unversioned write can leave the host snapshot behind.
	if !q.reload && slices.Contains(q.owned, q.base) && q.hasDocument() {
		const limit = 16
		if len(p.recent) == limit {
			p.recent = slices.Delete(p.recent, 0, 1)
		}
		key := q.key
		key.revision = q.base
		a := q.capture()
		p.recent = append(p.recent, confirmedFile{key, q.owned, a.text(key.kind)})
	}
	p.retire(q)
}

func (p *savePipeline) restoreConfirmed(q *saveSession) {
	for i, saved := range p.recent {
		if saved.key.path != q.key.path {
			continue
		}
		p.recent = slices.Delete(p.recent, i, i+1)
		if saved.key.kind != q.key.kind {
			return
		}
		q.owned = saved.owned
		if !slices.Contains(saved.owned, q.key.revision) {
			return
		}
		q.base = saved.key.revision
		if q.key.kind == KindMarkdown {
			q.markdown = &markdownDraft{text: saved.text, saved: saved.text}
		} else {
			q.buffer = (&Document{Content: saved.text}).newCodeBuffer(q)
		}
		return
	}
}

func (p *savePipeline) retire(q *saveSession) {
	if p.queue == q {
		p.queue = nil
		p.cancelAutoSave()
	}
	if p.paths[q.key.path] == q {
		delete(p.paths, q.key.path)
	}
	q.flight, q.conflict, q.richReceipt = nil, nil, nil
	q.buffer, q.markdown, q.editor = nil, nil, nil
	q.mdBase = ""
	q.codeBase = editor.Snapshot{}
}

func (p *savePipeline) attach(doc *Document, key docSyncKey, e saveEditor) *Document {
	q := p.paths[key.path]
	existing := q != nil && q.key.kind == key.kind
	if !existing {
		p.discard(key.path, allEffects)
		old := q
		q = &saveSession{saveQueue: saveQueue{key: key, base: key.revision}}
		if old != nil {
			q.hostDraft = old.hostDraft
			p.settle(q, doc, nil)
			p.retire(old)
		}
		if !p.view {
			if p.paths == nil {
				p.paths = make(map[string]*saveSession)
			}
			p.restoreConfirmed(q)
			p.paths[key.path] = q
		}
	}
	p.observe(q, doc, false)
	if existing {
		// Reconsider only a publication deferred by a pending submission.
		// A newer local edit still needs the receipt before it can be replaced.
		if f := q.flight; f != nil && f.latest != nil && !q.pendingOverwrite() {
			p.publish(q, doc, false)
			f.latest = nil
		}
		// A detached receipt can advance the baseline. Reconcile the reader
		// without treating attachment itself as an edit resolving a conflict.
		p.settleDraft(q, nil, nil, nil)
	}
	q.editor = &e
	p.queue = q
	seen := p.draftIDs[key.path].Value() == doc.Draft
	// Hosts without a draft listener can rebuild an older snapshot
	// after a successful write. Only suppress their own delayed revisions.
	lagging := p.onSaved == nil && doc.Revision != q.base && slices.Contains(q.owned, doc.Revision)
	if !q.reload && doc.Draft != nil && (seen || lagging) {
		clean := *doc
		clean.Draft = nil
		return &clean
	}
	return doc
}

func (q *saveSession) hasDocument() bool {
	return q.buffer != nil || q.markdown != nil || q.editor.available(q.key.kind)
}

// A moved write occupies the slot but cannot change this document.
func (q *saveSession) liveWrite() bool { return q.flight != nil && !q.flight.moved }

// Undo can return to the saved baseline while a different snapshot
// is still on its way to storage.
func (q *saveSession) pendingOverwrite() bool {
	return q != nil && q.liveWrite() && q.hasDocument() && !readers.UntrackValue(func() bool { return q.submittedSession() })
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
	// Settling a native commit can rearm the outgoing timer.
	defer p.cancelAutoSave()
	q.richReceipt = nil
	before := s.richSelection(&s.Markdown)
	provisional := before != nil || s.composing()
	s.leaveEditor(q, s.codeHandle, &s.Markdown)
	if q.reload {
		// A superseded editor must never become a parked draft.
		if q.flight == nil {
			p.retire(q)
		} else {
			p.queue, q.editor = nil, nil
			q.flight.queued = noSave
		}
		return
	}
	if q.key.kind == KindMarkdown {
		text := readers.UntrackValue(func() string { return s.Markdown.Markdown() })
		if before != nil {
			text = *before
		}
		q.markdown = &markdownDraft{text: text, saved: codechrome.SavedMarkdown(&s.Markdown).Text}
		if q.keepHistory && !provisional {
			q.markdown.forcedSource = s.reveal.forcedMarkdown
			q.markdown.resume = readers.UntrackValue(codechrome.SavedMarkdown(&s.Markdown).Park)
		}
	} else if s.hasCodeSynced && s.Code.Buffer != nil {
		q.buffer = s.Code.Buffer
	}
	// A same-batch keystroke can precede its change notification.
	manual := false
	if flush && p.needsManualSave(q) {
		a := draftSnapshot{saveAttempt: q.capture(), baseline: q.baseline}
		manual = a.sameDraft(q.hostDraft, q.key.kind)
	}
	q.autoEnabled = q.autoEnabled && manual
	p.queue, q.editor = nil, nil
	p.settle(q, nil, nil)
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
		p.releaseClean(q)
	} else if flush && !manual && q.key.path != "" && !q.paused() {
		p.start(q, q.capture(), send)
	}
}

// Only explicitly open tabs retain idle models. Closing a tab must not
// cancel an outstanding write or discard a draft owned by the host.
func (p *savePipeline) syncHistory(open []string) {
	if len(p.paths) == 0 {
		return
	}
	listed := make(map[string]bool, len(open))
	for _, path := range open {
		listed[path] = true
	}
	for path, q := range p.paths {
		keep := listed[path]
		if q.keepHistory == keep {
			continue
		}
		q.keepHistory = keep
		if keep || q == p.queue {
			continue
		}
		if q.markdown != nil {
			q.markdown.resume = nil
		}
		if q.flight == nil && !q.dirty() {
			p.releaseClean(q)
		}
	}
}
