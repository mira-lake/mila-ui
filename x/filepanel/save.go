package filepanel

import (
	"strings"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const filesAutoSaveDelay = 780 * time.Millisecond

type saveTimer struct {
	cancel func()
	gen    uint64
}

func (t *saveTimer) stop() {
	if t == nil {
		return
	}
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
}

func (t *saveTimer) invalidate() {
	if t == nil {
		return
	}
	t.gen++
	t.stop()
}

type saveSource func(key docSyncKey, receipt bool) (*Document, bool)

// savePipeline shares debounced auto-save deadline tracking, scheduling, and
// pause/cancel semantics between Panel and View.
type savePipeline struct {
	effects   []saveEffect
	depth     int
	draining  bool
	updates   *panelchrome.Updates
	queue     *saveSession
	nextID    uint64
	mdReceipt uint64
	paths     map[string]*saveSession
	draftIDs  map[string]weak.Pointer[string]
	recent    []confirmedFile
	view      bool
	source    saveSource
	onSaved   func(string, func() string)
	followUp  func(*Document, saveIntent) saveHandler
	gate      *overlay.AvailabilityGate
	timer     saveTimer
	target    docSyncKey
	due       time.Time
	releases  []draftRelease
}

// A host can echo committed text with or without a draft listener.
// Compare only after the incoming file owns the editor.
func (p *savePipeline) observeDraft(doc *Document) {
	if doc.Draft == nil {
		delete(p.draftIDs, doc.Path)
		return
	}
	q := p.queue
	if p.draftIDs[doc.Path].Value() == doc.Draft || !q.hasDocument() {
		return
	}
	committed := ui.Untrack(func() saveAttempt { return q.capture() })
	if committed.matchesText(q.key.kind, *doc.Draft) {
		p.consumeDraft(doc)
	}
}

// Draft identity outlives a retired tab, but must not keep its text alive.
func (p *savePipeline) consumeDraft(doc *Document) {
	if p.draftIDs == nil {
		p.draftIDs = make(map[string]weak.Pointer[string])
	}
	p.draftIDs[doc.Path] = weak.Make(doc.Draft)
}

func (p *savePipeline) bindHost(gate *overlay.AvailabilityGate, updates *panelchrome.Updates, view bool, prefs *Prefs, readOnly prop.Bool, send saveHandler, source saveSource) {
	p.updates = updates
	p.view, p.source = view, source
	p.gate = gate
	p.followUp = func(doc *Document, intent saveIntent) saveHandler {
		if readers.PeekBool(readOnly) || doc != nil && (!doc.ready() || doc.ReadOnly) {
			return nil
		}
		if intent == automaticSave && (p.gate == nil || !prefs.AutoSave || p.unavailable()) {
			return nil
		}
		return send
	}
	ui.OnCleanup(func() {
		if p.gate == gate {
			p.gate = nil
			p.releaseDetached()
			p.onSaved = nil
		}
	})
}

// A retained tab can receive a write result between mounts. Keep only its
// write policy and dirty notification until the last pending request settles.
func (p *savePipeline) releaseDetached() {
	if p.gate != nil || p.queue != nil && p.queue.flight != nil {
		return
	}
	for _, q := range p.paths {
		if q.flight != nil {
			return
		}
	}
	p.source, p.updates, p.followUp = nil, nil, nil
}

func (p *savePipeline) unavailable() bool {
	a := p.gate.Peek()
	return a.Hidden || a.Disabled
}

func (p *savePipeline) activeTarget() bool {
	return p.target.path != ""
}

// The target survives a pause for composition. A clean editor also keeps
// its controls hidden while a provisional replacement changes the buffer.
func (p *savePipeline) needsManualSave(q *saveSession) bool {
	return q != nil && !q.reload && q.flight == nil && (q != p.queue || !p.activeTarget()) && q.committedDirty()
}

func (p *savePipeline) arm(c *ui.Context) {
	p.due = c.Now().Add(filesAutoSaveDelay)
	p.timer.schedule(c, p)
}

func (t *saveTimer) schedule(c *ui.Context, p *savePipeline) {
	t.stop()
	t.gen++
	gen := t.gen
	t.cancel = c.After(filesAutoSaveDelay, func() {
		if t.gen != gen {
			return
		}
		t.cancel = nil
		p.begin()
		p.refresh(p.queue)
		p.end()
	})
}

// pauseAutoSave cancels the active timer while retaining target so resuming
// visibility or finishing an IME composition can resume the pending save.
func (p *savePipeline) pauseAutoSave() {
	p.timer.invalidate()
	p.due = time.Time{}
}

// cancelAutoSave cancels any active timer and revokes the pending target.
func (p *savePipeline) cancelAutoSave() {
	p.pauseAutoSave()
	p.target = docSyncKey{}
}

// updateAutoSave advances or pauses the debounced auto-save timer for key.
// Only an edit or an explicit enable requests a new save; a refresh can resume
// an existing target or report ready once the delay expires.
func (p *savePipeline) updateAutoSave(c *ui.Context, key docSyncKey, dirty, request, inputPending bool) bool {
	if key.path == "" || !dirty {
		p.cancelAutoSave()
		return false
	}
	if request {
		p.target = key
	}
	if p.target != key {
		return false
	}
	if c == nil || p.gate == nil || p.unavailable() || inputPending {
		p.pauseAutoSave()
		return false
	}
	if request || p.due.IsZero() {
		p.arm(c)
		return false
	}
	return !c.Now().Before(p.due)
}

// Native source markers can catch up after typing, a toolbar undo, or
// cancellation of marked text. Rich edits use the Markdown baseline alone.
func syncMarkdownBaseline(md *markdowneditor.State) bool {
	dirty := ui.Untrack(func() bool { return md.Dirty() })
	if !dirty && readers.UntrackValue(func() markdowneditor.Mode { return md.Mode() }) == markdowneditor.ModeSource {
		md.SourceState().Buffer.MarkSaved()
	}
	return dirty
}

// HasUnsavedChanges reports whether the retained editor for path has a local
// edit, an active composition or a different write in flight. Undo during
// a write keeps this true and reports the restored text via OnDraftChange.
// Provisional input alone does not create a draft. Check before replacing
// a document from outside Panel, including while the panel is unmounted.
// Closing a tab after discarding the host draft leaves a dirty buffer here. This method
// still returns true until the file reopens with a fresh Revision and nil
// Draft, or Reset clears all sessions. There is no per-path discard method.
func (s *State) HasUnsavedChanges(path string) bool {
	if s == nil {
		return false
	}
	if q := s.save.paths[path]; q != nil {
		if q.reload {
			return false
		}
		if q.pendingOverwrite() {
			return true
		}
		if q != s.save.queue || q.buffer != nil {
			return q.dirty()
		}
	}
	if s.lastDocKind == KindAuto || s.lastDocPath != path {
		return false
	}
	return s.composing() || s.hasCodeSynced && s.codeDirty() ||
		s.hasMDSynced && ui.Untrack(func() bool { return s.Markdown.Composing() || s.Markdown.Dirty() })
}

func (s *State) codeDirty() bool {
	return s.Code.Buffer != nil && s.Code.Buffer.Modified()
}

func (s *State) syncMarkdownBaseline() bool {
	return syncMarkdownBaseline(&s.Markdown)
}

func (s *State) saveEditor() saveEditor {
	return saveEditor{code: &s.Code, md: &s.Markdown, edits: &s.fileEdits}
}

func isSaveShortcut(k ui.KeyEvent) bool {
	return k.Key == ui.KeyS && (k.Mods == ui.Cmd || (ui.Ctrl != ui.Cmd && k.Mods == ui.Ctrl))
}

func handleSaveShortcut(
	c *ui.Context,
	gate *overlay.AvailabilityGate,
	onSave func(SaveRequest, func(string, error)),
	ready, readOnly bool,
	kind Kind,
	queue *saveSession,
	inputPending bool,
	trigger func(docSyncKey),
) bool {
	if a := gate.Peek(); a.Hidden || a.Disabled || c.FocusInOverlay() || onSave == nil {
		return false
	}
	if !ready || readOnly || kind == KindBinary || queue == nil || queue.reload || !queue.hasDocument() {
		return false
	}
	if !inputPending && queue.editorDirty() {
		trigger(queue.key)
	}
	return true
}

func (s *State) saveDocument(key docSyncKey, send func(SaveRequest, func(string, error))) {
	if !s.inputPending() {
		s.save.submit(key, explicitSave, send)
	}
}

func (s *State) draftSubmitted() bool {
	q := s.save.queue
	return q.paused() || q != nil && !s.inputPending() && q.submitted(s.saveEditor())
}

func (s *State) inputPending() bool {
	return s.composing() || s.hasMDSynced && ui.Untrack(func() bool { return s.Markdown.Composing() })
}

// snapshotText preserves each line ending, including in mixed files.
func snapshotText(before editor.Snapshot) string {
	var b strings.Builder
	b.Grow(before.Len())
	_, _ = before.WriteTo(&b)
	return b.String()
}

func (s *State) cancelAutoSave() {
	s.save.cancelAutoSave()
}

func (s *State) scheduleAutoSave(docPath string, kind Kind, dirty, edited bool) {
	key := s.codeSyncedKey
	if kind == KindMarkdown {
		key = s.mdSyncedKey
	}
	if key.path != docPath || key.kind != kind {
		return
	}
	s.save.updateAutoSave(ui.Current(), key, dirty && !s.save.queue.paused(), edited, s.inputPending())
}

func (s *ViewState) ownsDocument(o *ViewOptions, key docSyncKey) bool {
	return s.scopeKey == o.ScopeKey && s.draft.path == key.path && s.draft.kind == key.kind &&
		s.documentRoot == readers.PeekText(o.RootPath)
}

func (s *ViewState) inputPending() bool {
	return s.composing() || s.draft.kind == KindMarkdown && ui.Untrack(func() bool { return s.Markdown.Composing() })
}

func (s *ViewState) saveDocument(o *ViewOptions, key docSyncKey) {
	if (key.kind == KindMarkdown || s.Code.Buffer != nil) && !s.inputPending() && s.ownsDocument(o, key) {
		s.save.submit(key, explicitSave, o.OnSave)
	}
}

func (s *ViewState) waitForDocument() {
	if s.save.activeTarget() && ui.Untrack(func() bool { return s.HasUnsavedChanges() }) {
		s.pauseAutoSave()
	} else {
		s.cancelAutoSave()
	}
}

func (s *ViewState) pauseAutoSave() {
	s.save.pauseAutoSave()
}

func (s *ViewState) cancelAutoSave() {
	s.save.cancelAutoSave()
}

func (s *ViewState) autoSaveReady(key docSyncKey, enabled, canSave bool) bool {
	q := s.save.queue
	if q == nil || s.draft != key || q.conflicted() {
		s.save.cancelAutoSave()
		return false
	}
	dirty := q.editorDirty()
	turnedOn := enabled && !q.autoEnabled
	q.autoEnabled = enabled
	pending := s.inputPending()
	if turnedOn || !dirty && !pending {
		q.failed = false
	}
	return s.save.updateAutoSave(ui.Current(), key, dirty && enabled && !q.failed, turnedOn, pending || !canSave)
}

func (s *ViewState) updateAutoSave(key docSyncKey, dirty, request bool) {
	if s.draft != key || s.save.queue.conflicted() {
		s.save.cancelAutoSave()
		return
	}
	s.save.updateAutoSave(ui.Current(), key, dirty, request, s.inputPending())
}
