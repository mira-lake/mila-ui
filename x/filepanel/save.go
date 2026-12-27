package filepanel

import (
	"crypto/sha256"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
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

func (t *saveTimer) schedule(c *ui.Context, delay time.Duration, fn func()) {
	if t == nil || c == nil || fn == nil {
		return
	}
	t.stop()
	t.gen++
	gen := t.gen
	t.cancel = c.After(delay, func() {
		if t.gen != gen {
			return
		}
		t.cancel = nil
		fn()
	})
}

// Only one document can have outstanding receipt-tracked saves. Retain a digest
// per request so even a slow host never pins a series of full document copies.
type pendingSaves struct {
	key     docSyncKey
	pending [][sha256.Size]byte
}

// savePipeline shares debounced auto-save deadline tracking, scheduling, and
// pause/cancel semantics between Panel and View.
type savePipeline struct {
	gate         *overlay.AvailabilityGate
	timer        saveTimer
	target       docSyncKey
	due          time.Time
	lastAutoSave bool
}

func (p *savePipeline) bindHost(gate *overlay.AvailabilityGate) {
	p.gate = gate
	ui.OnCleanup(func() {
		if p.gate == gate {
			p.gate = nil
		}
	})
}

func (p *savePipeline) activeTarget() bool {
	return p.target.path != ""
}

func (p *savePipeline) arm(c *ui.Context, refresh func()) {
	p.due = c.Now().Add(filesAutoSaveDelay)
	p.timer.schedule(c, filesAutoSaveDelay, refresh)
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

// scheduleAutoSave arms a fresh debounced auto-save deadline for key when
// editing is active, auto-save is enabled, and the document is dirty.
func (p *savePipeline) scheduleAutoSave(c *ui.Context, key docSyncKey, enabled, canSave, dirty, inputPending bool, refresh func()) {
	if c == nil || p.gate == nil || p.gate.Peek().Hidden || inputPending || !enabled || !canSave || key.path == "" || !dirty {
		p.cancelAutoSave()
		return
	}
	p.target = key
	p.arm(c, refresh)
}

// updateAutoSave advances or pauses the debounced auto-save timer for key.
// Only an edit or an explicit enable requests a new save; a refresh can resume
// an existing target or report ready once the delay expires.
func (p *savePipeline) updateAutoSave(c *ui.Context, key docSyncKey, dirty, request, inputPending bool, refresh func()) bool {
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
	if c == nil || p.gate == nil || p.gate.Peek().Hidden || inputPending {
		p.pauseAutoSave()
		return false
	}
	if request || p.due.IsZero() {
		p.arm(c, refresh)
		return false
	}
	return !c.Now().Before(p.due)
}

// autoSaveReady reconciles auto-save enablement transitions for key and reports
// whether a debounced save is due now.
func (p *savePipeline) autoSaveReady(c *ui.Context, key docSyncKey, enabled, canSave, dirty, inputPending bool, refresh func()) bool {
	turnedOn := enabled && !p.lastAutoSave
	p.lastAutoSave = enabled
	if !enabled || !canSave {
		p.cancelAutoSave()
		return false
	}
	return p.updateAutoSave(c, key, dirty, turnedOn, inputPending, refresh)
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
// edit or an active composition. Check before replacing a document from
// outside Panel, including while the panel is unmounted.
func (s *State) HasUnsavedChanges(path string) bool {
	if s == nil || s.lastDocKind == KindAuto || s.lastDocPath != path {
		return false
	}
	return s.composing() || s.hasCodeSynced && s.codeDirty() ||
		s.hasMDSynced && ui.Untrack(func() bool { return s.Markdown.Composing() || s.Markdown.Dirty() })
}

// MarkSaved only accepts the live text. Until it catches up, compare the
// normalized bytes sent to OnSave, even if Modified still reports clean.
func (s *State) codeDirty() bool {
	if s.Code.Buffer == nil {
		return false
	}
	if s.codeBaseline == nil {
		return s.Code.Buffer.Modified()
	}
	return !codechrome.BufferTextEquals(s.Code.Buffer, *s.codeBaseline)
}

func (s *State) syncCodeBaseline() bool {
	dirty := s.codeDirty()
	if !dirty && s.codeBaseline != nil && s.Code.Buffer != nil && !s.composing() {
		s.Code.Buffer.MarkSaved()
		s.codeBaseline = nil
	}
	return dirty
}

func (s *State) syncMarkdownBaseline() bool {
	return syncMarkdownBaseline(&s.Markdown)
}

func (s *State) saveDocument(key docSyncKey, content string, send func(string, string)) {
	if s.inputPending() {
		return
	}
	s.save.cancelAutoSave()
	// The host can publish the new revision from inside OnSave.
	if s.submitted == nil || s.submitted.key != key {
		s.submitted = &pendingSaves{key: key}
	}
	s.submitted.pending = append(s.submitted.pending, sha256.Sum256([]byte(content)))
	send(key.path, content)
}

// A partial receipt can make a previously clean draft dirty. Check the
// latest request before arming a timer that a file switch could flush.
func (s *State) draftSubmitted() bool {
	saves := s.submitted
	if saves == nil || s.composing() {
		return false
	}
	return sha256.Sum256([]byte(s.submittedText())) == saves.pending[len(saves.pending)-1]
}

func (s *State) submittedText() string {
	if s.submitted.key.kind == KindMarkdown {
		return readers.UntrackValue(func() string { return s.Markdown.Markdown() })
	}
	return s.Code.Buffer.String()
}

func (s *State) inputPending() bool {
	return s.composing() || s.hasMDSynced && ui.Untrack(func() bool { return s.Markdown.Composing() })
}

// Revisions are opaque. Consume through the first matching save, including
// any intermediate snapshots skipped by the host. A different revision with
// unrelated content invalidates the entire queue and reloads as usual.
// The result reports whether this revision acknowledged a save.
func (s *State) acceptSave(doc *Document) bool {
	saves := s.submitted
	if saves == nil {
		return false
	}
	if doc != nil && doc.Path == saves.key.path && !doc.ready() {
		return false
	}
	if doc == nil || saves.key.path != doc.Path || saves.key.kind != resolveDocumentKind(doc) {
		s.submitted = nil
		return false
	}
	if doc.Revision == saves.key.revision {
		return false
	}
	s.submitted = nil
	i := slices.Index(saves.pending, sha256.Sum256([]byte(doc.Content)))
	if i < 0 {
		return false
	}
	markdown := saves.key.kind == KindMarkdown
	if markdown {
		if !s.hasMDSynced || s.mdSyncedKey != saves.key {
			return false
		}
		s.mdSyncedKey.revision = doc.Revision
	} else {
		if !s.hasCodeSynced || s.codeSyncedKey != saves.key || s.Code.Buffer == nil {
			return false
		}
		s.codeSyncedKey.revision = doc.Revision
	}
	if s.save.target == saves.key {
		s.save.target.revision = doc.Revision
	}
	// Publish the new baseline only after advancing the queue. A host
	// observing Dirty may submit another save from that notification.
	if i+1 < len(saves.pending) {
		saves.pending = saves.pending[i+1:]
		saves.key.revision = doc.Revision
		s.submitted = saves
	}
	if markdown {
		readers.Untrack(func() {
			if !s.composing() && s.Markdown.Markdown() == doc.Content {
				s.Markdown.MarkSaved()
			} else {
				codechrome.SavedMarkdown(&s.Markdown).Set(doc.Content)
			}
		})
	} else {
		s.codeBaseline = new(doc.Content)
		s.syncCodeBaseline()
	}
	return true
}

// A receipt moves the baseline even when the user has undone the submitted
// edit. Report the latest committed text, excluding provisional input.
func (s *State) draftAfterSave(saved string) func() string {
	before, marked := s.beforeComposition()
	if s.hasMDSynced {
		var text string
		if marked {
			// Source Markdown preserves the original line endings.
			var b strings.Builder
			b.Grow(before.Len())
			_, _ = before.WriteTo(&b)
			text = b.String()
		} else {
			text = s.Markdown.Markdown()
		}
		if text != saved {
			return func() string { return text }
		}
	} else if marked {
		if !codechrome.SnapshotTextEquals(before, saved) {
			return before.String
		}
	} else if s.codeBaseline != nil {
		// acceptSave already compared this buffer and cleared a matching baseline.
		return s.Code.Buffer.Snapshot().String
	}
	return nil
}

func (s *State) cancelAutoSave() {
	s.save.cancelAutoSave()
}

func (s *State) scheduleAutoSave(autoSave bool, docPath string, kind Kind, dirty, readOnly bool) {
	s.scheduleAutoSaveIn(ui.Current(), autoSave, docPath, kind, dirty, readOnly)
}

func (s *State) scheduleAutoSaveIn(c *ui.Context, autoSave bool, docPath string, kind Kind, dirty, readOnly bool) {
	key := s.codeSyncedKey
	if kind == KindMarkdown {
		key = s.mdSyncedKey
	}
	if key.path != docPath || key.kind != kind {
		return
	}
	s.save.scheduleAutoSave(c, key, autoSave, !readOnly, dirty, s.composing(), func() { s.Refresh() })
}

func (s *State) pendingAutoSaveContent() (string, bool) {
	if s.inputPending() || !s.save.activeTarget() {
		return "", false
	}
	target := s.save.target
	if target.kind == KindMarkdown {
		if s.hasMDSynced && s.mdSyncedKey == target && ui.Untrack(func() bool { return s.Markdown.Dirty() }) {
			return readers.UntrackValue(func() string { return s.Markdown.Markdown() }), true
		}
		return "", false
	}
	if s.hasCodeSynced && s.codeSyncedKey == target && s.Code.Buffer != nil && s.codeDirty() {
		return s.Code.Buffer.String(), true
	}
	return "", false
}

func (s *ViewState) ownsDocument(o *ViewOptions, key docSyncKey) bool {
	return s.scopeKey == o.ScopeKey && s.draft.path == key.path && s.draft.kind == key.kind &&
		s.documentRoot == readers.PeekText(o.RootPath)
}

func (s *ViewState) inputPending() bool {
	return s.composing() || s.draft.kind == KindMarkdown && ui.Untrack(func() bool { return s.Markdown.Composing() })
}

func (s *ViewState) markdownText() string {
	return readers.UntrackValue(func() string { return s.Markdown.Markdown() })
}

// Both explicit and delayed saves can synchronously update the host. Only
// acknowledge the editor and text that actually produced the save.
func (s *ViewState) deliverSave(docSig *ui.Signal[*Document], o *ViewOptions, key docSyncKey, text string) bool {
	root, gen := s.documentRoot, s.documentGeneration().Peek()
	s.save.cancelAutoSave()
	o.OnSave(key.path, text)
	doc := docSig.Peek()
	if s.documentGeneration().Peek() != gen || s.documentRoot != root || !s.ownsDocument(o, key) {
		return false
	}
	s.saveFailed = !doc.ready() || doc.Binary || doc.Path != key.path || resolveDocumentKind(doc) != key.kind ||
		doc.Revision != key.revision && doc.Content != text
	if s.saveFailed {
		return false
	}
	// Follow a synchronous receipt even if another edit arrived during OnSave.
	// Only the caller can tell whether the submitted text is still current.
	key.revision = doc.Revision
	s.draft = key
	return true
}

func (s *ViewState) saveMarkdown(docSig *ui.Signal[*Document], o *ViewOptions, key docSyncKey, text string) {
	if s.inputPending() || !s.ownsDocument(o, key) {
		return
	}
	if s.deliverSave(docSig, o, key, text) && s.markdownText() == text {
		readers.Untrack(func() { s.Markdown.MarkSaved() })
		s.Refresh()
	}
}

func (s *ViewState) saveCode(docSig *ui.Signal[*Document], o *ViewOptions, key docSyncKey) {
	buf := s.Code.Buffer
	if buf == nil || s.inputPending() || !s.ownsDocument(o, key) {
		return
	}
	ver := buf.Version()
	if s.deliverSave(docSig, o, key, buf.String()) && s.Code.Buffer == buf && buf.Version() == ver {
		buf.MarkSaved()
		s.syncCodeBuffer(buf)
		s.Refresh()
	}
}

func (s *ViewState) pauseAutoSave() {
	s.save.pauseAutoSave()
}

func (s *ViewState) cancelAutoSave() {
	s.save.cancelAutoSave()
}

func (s *ViewState) autoSaveReady(key docSyncKey, enabled, canSave, dirty bool) bool {
	if s.draft != key {
		s.save.lastAutoSave = enabled
		s.save.cancelAutoSave()
		return false
	}
	return s.save.autoSaveReady(ui.Current(), key, enabled, canSave, dirty, s.inputPending(), func() { s.Refresh() })
}

func (s *ViewState) updateAutoSave(key docSyncKey, dirty, request bool) bool {
	if s.draft != key {
		s.save.cancelAutoSave()
		return false
	}
	return s.save.updateAutoSave(ui.Current(), key, dirty, request, s.inputPending(), func() { s.Refresh() })
}
