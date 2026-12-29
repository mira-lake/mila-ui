package markdowneditor

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uikernel/mdroundtrip"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
)

// SetMarkdown loads raw Markdown as the clean baseline, clearing undo history,
// cached exports, lossy-notice dismissal, and open transient overlays.
// Before any edit, Markdown returns raw byte-for-byte.
func (s *State) SetMarkdown(raw string) {
	s.loadMarkdown(raw, raw)
}

// RestoreDraft loads draft as a fresh document with saved as its clean
// baseline. Like SetMarkdown it clears the old document's undo history.
// It preserves the exact draft bytes until editing, including an empty draft.
func (s *State) RestoreDraft(saved, draft string) {
	s.loadMarkdown(saved, draft)
}

func (s *State) loadMarkdown(saved, raw string) {
	if s == nil {
		return
	}
	s.Dismiss()
	s.generation++
	// A retained Document from an older load must never edit its successor.
	s.doc = richtext.NewDocument(richtext.Text{})
	s.richSnapshotText = richtext.Text{}
	s.richSnapshotRaw = ""
	s.richEnding = ""
	s.revealCaret = false
	s.original = nil
	s.serialized = nil
	s.sourceSnapshotRaw = ""
	s.sourceSnapshot = sourceKey{}
	s.raw = raw
	fm, body := mdroundtrip.SplitFrontmatter(raw)
	s.frontmatter = fm
	s.hadTrailingNewline = strings.HasSuffix(raw, "\n")
	s.reportValid = false
	s.reportBuf, s.countsBuf = nil, nil
	s.lossyNoticeDismissed = false
	s.syncedRichVer = 0
	s.syncedSource = sourceKey{}
	s.cachedRichVer = 0
	s.cachedRichMD = ""
	s.cachedSource = sourceKey{}
	s.cachedSourceMD = ""

	if normalizeMode(s.mode) == ModeSource {
		s.richLoaded = false
		s.loadSourceWithBaseline(raw, saved)
	} else {
		s.sourceLoaded = false
		s.sourceState.Buffer = nil
		if !s.loadRichBody(body, raw) {
			return
		}
	}
	s.countsValid = false
	// A baseline change can synchronously wake the paused editor's status.
	baseline := codechrome.SavedMarkdown(s)
	if baseline.Park == nil {
		baseline.Park = func() codechrome.ResumeMarkdown { return s.park() }
		baseline.CommitRich = func() ui.Element { return s.commitRich() }
	}
	baseline.Set(saved)
	s.publish()
}

// Only the native client knows the replacement range. It commits on
// blur, so let the caller restore focus if the same file is still open.
func (s *State) commitRich() ui.Element {
	v := s.view
	if v == nil || v.finishRich == nil || !v.input.Focused() || s.Mode() != ModeRich || !s.Composing() {
		return ui.Element{}
	}
	input, doc := v.input, s.doc
	before := doc.Version()
	v.finishRich(true)
	if s.view == v && s.doc == doc && doc.Version() != before {
		v.changed()
	}
	if s.view != v || s.doc != doc || v.input != input || s.Mode() != ModeRich {
		return ui.Element{}
	}
	return input
}

// Markdown returns the current Markdown document. Before any edit (or after
// undoing back to the loaded snapshot), it returns the exact unedited bytes.
// After rich-mode edits, it preserves fenced code-block info strings and
// leading YAML frontmatter.
func (s *State) Markdown() string {
	if s == nil {
		return ""
	}
	if s.observe() == ModeSource {
		return s.sourceMarkdown()
	}
	return s.exportRichMarkdown()
}

// Composing reports whether the active editor holds uncommitted input method
// text. In rich mode this can be true before the document becomes dirty.
func (s *State) Composing() bool {
	if s == nil {
		return false
	}
	if s.Mode() == ModeSource {
		return s.sourceState.Composing()
	}
	return s.richComposition().Get()
}

func (s *State) richComposition() *ui.Signal[bool] {
	if s.richMarked == nil {
		s.richMarked = ui.NewSignal(false).OwnedWrite()
	}
	return s.richMarked
}

// Dirty reports whether the current Markdown differs from the baseline loaded
// by SetMarkdown or RestoreDraft, or confirmed by MarkSaved, MarkSavedAs
// or SaveConfirmation.
func (s *State) Dirty() bool {
	// Markdown already tracks the revision published by every load and save.
	return s != nil && s.Markdown() != codechrome.SavedMarkdown(s).Text
}

// MarkSaved records the current document state as clean without rewriting
// unedited snapshots or clearing undo history.
func (s *State) MarkSaved() {
	if s != nil {
		s.MarkSavedAs(s.Markdown())
	}
}

// MarkSavedAs records saved as the clean Markdown baseline for the current
// document, even if this editor never held that text. It preserves the text,
// undo and redo history, selection, focus and any active input method
// composition, and invalidates earlier SaveConfirmation callbacks. Dirty and
// the source buffer's Modified then compare against saved, including after
// mode switches. It neither writes to storage nor calls OnChange.
//
// Call it on the UI thread after confirming that saved was persisted for this
// document. The caller orders confirmations and handles revision conflicts.
// For a save started by this editor, prefer SaveConfirmation.
func (s *State) MarkSavedAs(saved string) {
	if s == nil {
		return
	}
	s.saveSeq++
	s.confirmSave(saved, s.saveSeq)
}

func (s *State) confirmSave(saved string, seq uint64) {
	generation := s.generation
	s.confirmedSeq = seq
	if buf := s.sourceState.Buffer; s.sourceLoaded && buf != nil {
		if !ui.Untrack(s.sourceState.Composing) && ui.Untrack(func() bool { return s.sourceMarkdown() == saved }) {
			buf.MarkSaved()
		} else {
			buf.MarkSavedAt(editor.NewBuffer(saved).Snapshot())
		}
	}
	if normalizeMode(s.mode) == ModeRich && s.richLoaded &&
		(s.richMarked == nil || !s.richMarked.Peek()) && ui.Untrack(func() bool { return s.exportRichMarkdown() == saved }) {
		s.doc.BreakUndoCoalescing()
	}
	baseline := codechrome.SavedMarkdown(s)
	baseline.Set(saved)
	s.publish()
	// A synchronous dirty observer can replace this document or confirm
	// a newer save before publication returns.
	if s.generation == generation && s.confirmedSeq == seq {
		baseline.Confirm()
	}
}

// SaveConfirmation captures the current Markdown for an asynchronous save.
// Capture it inside OnSave before starting the write. Call the returned
// function on the UI thread after successful persistence.
// Later edits remain dirty. Confirmations for replaced documents and saves
// older than an already confirmed save are ignored.
func (s *State) SaveConfirmation() func() {
	if s == nil {
		return func() {}
	}
	saved := s.Markdown()
	s.saveSeq++
	seq, generation, owner := s.saveSeq, s.generation, s.revisionSignal()
	return func() {
		state, snapshot := s, saved
		s, saved = nil, ""
		if state == nil || state.revision != owner || generation != state.generation || seq <= state.confirmedSeq {
			return
		}
		state.confirmSave(snapshot, seq)
	}
}

// Mode returns the active editing mode (ModeRich by default).
func (s *State) Mode() Mode {
	if s == nil {
		return ModeRich
	}
	s.revisionSignal().Get()
	return normalizeMode(s.mode)
}

// SetMode switches between ModeRich and ModeSource, synchronizing edits in the
// active surface only when modified so unedited documents never incur a lossy
// rewrite and untouched undo stacks stay intact.
func (s *State) SetMode(mode Mode) {
	if s == nil {
		return
	}
	target := normalizeMode(mode)
	if target == normalizeMode(s.mode) {
		return
	}
	// Switching surfaces keeps the current document and commits its mark.
	s.closeEditor()
	if target == ModeSource {
		cur := s.exportRichMarkdown()
		s.raw = cur
		if !s.sourceLoaded || s.sourceState.Buffer == nil || s.sourceMarkdown() != cur {
			s.loadSource(cur)
		}
		if s.richLoaded {
			s.recordSync()
		} else if s.doc == nil {
			s.doc = richtext.NewDocument(richtext.Text{})
		}
	} else {
		generation := s.generation
		s.Document()
		if generation != s.generation || s.mode != ModeSource {
			return
		}
		s.revealCaret = true
		s.sourceSnapshotRaw = s.sourceMarkdown()
		s.sourceSnapshot = sourceIdentity(s.sourceState.Buffer)
		s.lastSourceVersion = s.sourceSnapshot.version
	}
	s.mode = target
	s.reportValid = false
	s.countsValid = false
	s.publish()
}

func (s *State) recordSync() {
	s.syncedRichVer = s.doc.Version()
	s.syncedSource = sourceIdentity(s.sourceState.Buffer)
}

// FormattingOpen reports whether the inline formatting toolbar controls are
// currently expanded.
func (s *State) FormattingOpen() bool {
	if s == nil {
		return false
	}
	if s.formatting == nil {
		s.formatting = ui.NewSignal(false).OwnedWrite()
	}
	return s.formatting.Get()
}

// SetFormattingOpen expands or collapses the inline formatting toolbar
// controls. Calling SetFormattingOpen before first mount pins the initial state
// so Options.FormattingDefaultOpen does not overwrite caller intent. Collapsing
// immediately dismisses any open formatting dropdown or overflow menu.
func (s *State) SetFormattingOpen(open bool) {
	if s == nil {
		return
	}
	s.formattingInited = true
	if s.formatting == nil {
		s.formatting = ui.NewSignal(open)
		return
	}
	if !open && s.formatting.Peek() && s.view != nil {
		s.view.collapse()
	}
	s.formatting.Set(open)
}

func (s *State) codeStyleRevSignal() *ui.Signal[uint64] {
	if s.codeStyleRev == nil {
		s.codeStyleRev = ui.NewSignal(uint64(0))
	}
	return s.codeStyleRev
}

func (s *State) effectiveCodeStyle(fallback codeblock.CodeStyle) codeblock.CodeStyle {
	s.codeStyleRevSignal().Get()
	if s.codeStyleSet {
		return s.codeStyleVal
	}
	return fallback
}

// CodeStyle returns the syntax color scheme override currently configured on
// State. Reading CodeStyle inside a reactive binding subscribes to changes.
func (s *State) CodeStyle() codeblock.CodeStyle {
	if s == nil {
		return codeblock.CodeStyleAuto
	}
	return s.effectiveCodeStyle(codeblock.CodeStyleAuto)
}

// SetCodeStyle updates the syntax color scheme used in ModeSource.
// Safe to call on a nil receiver or before first mount.
func (s *State) SetCodeStyle(style codeblock.CodeStyle) {
	if s == nil {
		return
	}
	if s.codeStyleSet && s.codeStyleVal == style {
		return
	}
	s.codeStyleVal = style
	s.codeStyleSet = true
	sig := s.codeStyleRevSignal()
	sig.Set(sig.Peek() + 1)
}

func (s *State) colorModeRevSignal() *ui.Signal[uint64] {
	if s.colorModeRev == nil {
		s.colorModeRev = ui.NewSignal(uint64(0))
	}
	return s.colorModeRev
}

func (s *State) effectiveColorMode(fallback codeblock.CodeColorMode) codeblock.CodeColorMode {
	s.colorModeRevSignal().Get()
	if s.colorModeSet {
		return s.colorModeVal
	}
	return fallback
}

// ColorMode returns the syntax color mode override currently configured on
// State. Reading ColorMode inside a reactive binding subscribes to changes.
func (s *State) ColorMode() codeblock.CodeColorMode {
	if s == nil {
		return codeblock.CodeColorAuto
	}
	return s.effectiveColorMode(codeblock.CodeColorAuto)
}

// SetColorMode updates the light or dark syntax color mode override used in
// ModeSource. Safe to call on a nil receiver or before first mount.
func (s *State) SetColorMode(mode codeblock.CodeColorMode) {
	if s == nil {
		return
	}
	if s.colorModeSet && s.colorModeVal == mode {
		return
	}
	s.colorModeVal = mode
	s.colorModeSet = true
	sig := s.colorModeRevSignal()
	sig.Set(sig.Peek() + 1)
}

// CanUndo reports whether the active mode has an edit step available to undo.
func (s *State) CanUndo() bool {
	if s == nil {
		return false
	}
	if s.observe() == ModeSource {
		return s.sourceState.Buffer.CanUndo()
	}
	return s.doc.CanUndo()
}

// CanRedo reports whether the active mode has an undone step available to redo.
func (s *State) CanRedo() bool {
	if s == nil {
		return false
	}
	if s.observe() == ModeSource {
		return s.sourceState.Buffer.CanRedo()
	}
	return s.doc.CanRedo()
}

// ReadOnly limits interactive commands. Host history operations still use
// the native command path so they restore all selections with the edit.
func (s *State) sourceHistory(cmd editor.Command) bool {
	s.flushPendingDocInSource()
	st := &s.sourceState
	if !s.sourceLoaded || st.Buffer == nil {
		return false
	}
	readOnly := st.ReadOnly
	st.ReadOnly = false
	// Outside a UI event the version watcher can run inside Run.
	if v := s.view; v != nil && !v.runningHistory {
		v.runningHistory = true
		defer func() { v.runningHistory = false }()
	}
	changed := st.Run(cmd)
	if readOnly {
		st.ReadOnly = true
		st.Refresh()
	}
	if changed {
		s.lastSourceVersion = st.Buffer.Version()
		s.publish()
	}
	return changed
}

// Undo reverts the last undo step in the active mode, even in a read-only view.
// A mounted editor reports a successful undo through OnChange unless committing
// and undoing rich composition in the same action leaves the draft unchanged.
func (s *State) Undo() { s.applyHistory(editor.Undo) }

// Redo reapplies the last undone step in the active mode, even in a read-only view.
// A mounted editor reports a successful redo through OnChange.
func (s *State) Redo() { s.applyHistory(editor.Redo) }

func (s *State) applyHistory(cmd editor.Command) {
	if s == nil {
		return
	}
	v, generation := s.view, s.generation
	if s.Mode() == ModeSource {
		if !s.sourceHistory(cmd) {
			return
		}
		if v != nil {
			// History already reports the result of ending the source mark.
			v.sourcePending = false
		}
	} else {
		doc := s.doc
		if !s.richLoaded || doc == nil {
			return
		}
		if v != nil {
			v.flushChange()
			if s.view != v || s.doc != doc || s.Mode() != ModeRich || s.generation != generation {
				return
			}
		}
		before := doc.Version()
		if v != nil && v.finishRich != nil && s.Composing() {
			v.finishRich(true)
			if v.input.Valid() && v.State.view == v {
				v.input.Focus()
			}
		}
		if cmd == editor.Undo {
			doc.Undo()
		} else {
			doc.Redo()
		}
		// Committing preedit can itself change the document and retire redo.
		if doc.Version() == before {
			return
		}
	}
	if v != nil && s.generation == generation {
		v.changed()
	}
}

// Info returns the cached structural round-trip report for the active document.
func (s *State) Info() RoundTripInfo {
	if s == nil {
		return RoundTripInfo{}
	}
	s.observe()
	s.ensureReport()
	return infoFromReport(s.report)
}

// WordCount returns the cached word count for the active editing surface. Each
// CJK ideograph, kana, or Hangul syllable counts as one word alongside
// contiguous Latin and numeric tokens.
func (s *State) WordCount() int {
	if s == nil {
		return 0
	}
	s.observe()
	s.ensureCounts()
	return s.wordCount
}

// CharCount returns the cached Unicode rune count (trimmed of leading and
// trailing whitespace) for the active editing surface.
func (s *State) CharCount() int {
	if s == nil {
		return 0
	}
	s.observe()
	s.ensureCounts()
	return s.charCount
}

// Document returns the underlying rich-text document, lazily parsing or
// synchronizing from the current source buffer when needed. Programmatic
// mutations through Document are reflected by Markdown, Dirty, Info,
// WordCount, CharCount, mode switches, and the rendered source editor in both
// modes. A programmatic edit that changes the serialized source replaces
// its buffer and resets source history. Equivalent writes preserve history.
func (s *State) Document() *richtext.Document {
	if s == nil {
		return nil
	}
	// Keep observers attached through two interruptions. Publish before
	// reparsing so revision listeners' writes join the same snapshot.
	const retries = 2
	for attempt := 0; attempt <= retries+1; attempt++ {
		if attempt >= retries {
			s.publish()
		}
		if s.observe() != ModeSource {
			break
		}
		buf := s.sourceState.Buffer
		if s.richLoaded && sourceIdentity(buf) == s.syncedSource {
			break
		}
		// A listener may edit the source on every parse. Finish on an
		// unobserved document in that case so the caller can edit it.
		if attempt > retries {
			s.doc = richtext.NewDocument(richtext.Text{})
			s.richLoaded = false
		}
		if s.syncRich(s.sourceMarkdown()) {
			if attempt > retries {
				// Rebind version observers after the replacement has a baseline.
				s.publish()
			}
			break
		}
	}
	return s.doc
}

// SourceState returns the retained MyGo editor.State used in ModeSource,
// initializing default source preferences (SoftWrap enabled) once on first use.
// Subsequent mode switches and SetMarkdown reloads preserve caller-adjusted
// preferences. Returns nil when s is nil.
func (s *State) SourceState() *editor.State {
	if s == nil {
		return nil
	}
	readers.Untrack(func() { s.flushPendingDocInSource() })
	s.ensureSourcePrefs()
	return &s.sourceState
}

// Frontmatter returns the leading YAML frontmatter block for the active
// document, or an empty string when none is present.
func (s *State) Frontmatter() string {
	if s == nil {
		return ""
	}
	if s.observe() == ModeSource && s.isSourceModified() {
		fm, _ := mdroundtrip.SplitFrontmatter(s.sourceMarkdown())
		return fm
	}
	if s.richEnding != "" {
		return convertLineEndings(s.frontmatter, s.richEnding)
	}
	return s.frontmatter
}

// Dismiss closes open toolbar overflow and inline dropdown menus, the link
// URL popover, and the slash-command popover, and releases editing focus.
// It cancels rich composition and restores the previous selection and text
// unless the host edited the document. Restoring replaced text clears rich
// undo and redo history. Host edits retain their selection and history.
// Dismiss is idempotent and safe on a nil or zero-value receiver.
func (s *State) Dismiss() {
	if s == nil {
		return
	}
	if v := s.view; v != nil && v.finishRich != nil {
		v.finishRich(false)
	}
	s.closeEditor()
}

func (s *State) closeEditor() {
	s.resumeSlash = false
	if s.view != nil {
		s.view.close()
	}
}
