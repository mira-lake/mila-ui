package markdowneditor

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uikernel/mdroundtrip"
)

// SetMarkdown loads raw Markdown as the clean baseline, clearing undo history,
// cached exports, lossy-notice dismissal, and open transient overlays.
// Before any edit, Markdown returns raw byte-for-byte.
func (s *State) SetMarkdown(raw string) {
	if s == nil {
		return
	}
	s.Close()
	s.savedRaw = raw
	s.raw = raw
	fm, body := mdroundtrip.SplitFrontmatter(raw)
	s.frontmatter = fm
	s.hadTrailingNewline = strings.HasSuffix(raw, "\n")
	s.report = mdroundtrip.Inspect(raw)
	s.reportValid = true
	s.lossyNoticeDismissed = false
	s.richSyncedFromSourceVer = 0
	s.sourceDocSyncedBuf = nil
	s.sourceDocSyncedVer = 0
	s.cachedRichVer = 0
	s.cachedRichMD = ""
	s.cachedSourceBuf = nil
	s.cachedSourceVer = 0
	s.cachedSourceMD = ""

	if normalizeMode(s.mode) == ModeSource {
		s.richLoaded = false
		s.loadSource(raw)
		s.reportMode = ModeSource
		s.reportVersion = s.sourceState.Buffer.Version()
	} else {
		s.sourceLoaded = false
		s.loadRichBody(body, raw)
		s.reportMode = ModeRich
		s.reportVersion = s.doc.Version()
	}
	s.countsValid = false
	s.ensureCounts()
}

// Markdown returns the current Markdown document. Before any edit (or after
// undoing back to the loaded snapshot), it returns the exact unedited bytes.
// After rich-mode edits, it re-injects preserved fenced code-block language
// info strings and leading YAML frontmatter.
func (s *State) Markdown() string {
	if s == nil {
		return ""
	}
	if normalizeMode(s.mode) == ModeSource {
		s.flushPendingDocInSource()
		return s.sourceMarkdown()
	}
	return s.exportRichMarkdown()
}

// Dirty reports whether the current Markdown differs from the baseline loaded
// by SetMarkdown or confirmed by MarkSaved.
func (s *State) Dirty() bool {
	if s == nil {
		return false
	}
	if normalizeMode(s.mode) == ModeRich {
		if !s.richLoaded || s.doc == nil {
			return s.raw != s.savedRaw
		}
		if s.doc.Text().Same(s.richSnapshotText) {
			return s.richSnapshotRaw != s.savedRaw
		}
		return s.exportRichMarkdown() != s.savedRaw
	}
	s.flushPendingDocInSource()
	if s.sourceLoaded && s.sourceState.Buffer != nil && s.sourceState.Buffer.Version() == s.sourceSnapshotVer {
		return s.sourceSnapshotRaw != s.savedRaw
	}
	return s.sourceMarkdown() != s.savedRaw
}

// MarkSaved records the current document state as clean without rewriting
// unedited snapshots or clearing undo history.
func (s *State) MarkSaved() {
	if s == nil {
		return
	}
	cur := s.Markdown()
	s.savedRaw = cur
	s.raw = cur
	if normalizeMode(s.mode) == ModeSource {
		buf := s.sourceState.Buffer
		if s.sourceLoaded && buf != nil {
			buf.MarkSaved()
			s.sourceSnapshotRaw = cur
			s.sourceSnapshotVer = buf.Version()
			s.lastSourceVersion = s.sourceSnapshotVer
		}
		if s.richLoaded {
			if s.doc != nil && buf != nil && buf == s.sourceDocSyncedBuf && buf.Version() == s.sourceDocSyncedVer {
				s.richSnapshotRaw = cur
				s.richSnapshotText = s.doc.Text()
				s.richSyncedFromSourceVer = s.doc.Version()
			} else if s.richSnapshotRaw != cur {
				s.richLoaded = false
				s.richSyncedFromSourceVer = 0
				s.sourceDocSyncedBuf = nil
				s.sourceDocSyncedVer = 0
			}
		}
	} else {
		if s.richLoaded && s.doc != nil {
			s.doc.BreakUndoCoalescing()
			s.richSnapshotRaw = cur
			s.richSnapshotText = s.doc.Text()
		}
		if s.sourceLoaded && s.sourceSnapshotRaw != cur {
			s.sourceLoaded = false
			s.sourceDocSyncedBuf = nil
			s.sourceDocSyncedVer = 0
			s.cachedSourceBuf = nil
			s.cachedSourceVer = 0
			s.cachedSourceMD = ""
		}
	}
}

// Mode returns the active editing mode (ModeRich by default).
func (s *State) Mode() Mode {
	if s == nil {
		return ModeRich
	}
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
	curMode := normalizeMode(s.mode)
	if target == curMode {
		s.mode = target
		s.modeSel = target
		return
	}
	s.closeOverlays()
	if target == ModeSource {
		cur := s.exportRichMarkdown()
		s.raw = cur
		if !s.sourceLoaded || s.sourceState.Buffer == nil || s.sourceSnapshotRaw != cur || s.sourceState.Buffer.Version() != s.sourceSnapshotVer {
			s.loadSource(cur)
		}
		if s.richLoaded && s.doc != nil {
			s.richSyncedFromSourceVer = s.doc.Version()
			s.sourceDocSyncedBuf = s.sourceState.Buffer
			s.sourceDocSyncedVer = s.sourceState.Buffer.Version()
		} else {
			s.richSyncedFromSourceVer = 0
			s.sourceDocSyncedBuf = nil
			s.sourceDocSyncedVer = 0
		}
		s.mode = ModeSource
		s.modeSel = ModeSource
	} else {
		s.flushPendingDocInSource()
		if s.isSourceModified() {
			cur := s.sourceMarkdown()
			s.raw = cur
			buf := s.sourceState.Buffer
			if !s.richLoaded || s.doc == nil || buf != s.sourceDocSyncedBuf || buf.Version() != s.sourceDocSyncedVer {
				fm, body := mdroundtrip.SplitFrontmatter(cur)
				s.frontmatter = fm
				s.hadTrailingNewline = strings.HasSuffix(cur, "\n")
				s.loadRichBody(body, cur)
			}
			s.sourceSnapshotRaw = cur
			s.sourceSnapshotVer = buf.Version()
			s.lastSourceVersion = s.sourceSnapshotVer
		} else if !s.richLoaded || s.doc == nil {
			fm, body := mdroundtrip.SplitFrontmatter(s.raw)
			s.frontmatter = fm
			s.hadTrailingNewline = strings.HasSuffix(s.raw, "\n")
			s.loadRichBody(body, s.raw)
		}
		s.mode = ModeRich
		s.modeSel = ModeRich
	}
	s.reportValid = false
	s.countsValid = false
	s.ensureReport()
	s.ensureCounts()
}

// FormattingOpen reports whether the inline formatting toolbar controls are
// currently expanded.
func (s *State) FormattingOpen() bool {
	if s == nil {
		return false
	}
	return s.formattingOpen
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
	if s.formattingOpen && !open {
		s.toolbarState.Close()
	}
	s.formattingOpen = open
}

// CanUndo reports whether the active mode has an edit step available to undo.
func (s *State) CanUndo() bool {
	if s == nil {
		return false
	}
	if normalizeMode(s.mode) == ModeSource {
		s.flushPendingDocInSource()
		return s.sourceLoaded && s.sourceState.Buffer != nil && s.sourceState.Buffer.CanUndo()
	}
	return s.richLoaded && s.doc != nil && s.doc.CanUndo()
}

// CanRedo reports whether the active mode has an undone step available to redo.
func (s *State) CanRedo() bool {
	if s == nil {
		return false
	}
	if normalizeMode(s.mode) == ModeSource {
		s.flushPendingDocInSource()
		return s.sourceLoaded && s.sourceState.Buffer != nil && s.sourceState.Buffer.CanRedo()
	}
	return s.richLoaded && s.doc != nil && s.doc.CanRedo()
}

// Undo reverts the last undo step in the active mode.
func (s *State) Undo() {
	if s == nil {
		return
	}
	if normalizeMode(s.mode) == ModeSource {
		s.flushPendingDocInSource()
		if s.sourceLoaded && s.sourceState.Buffer != nil && s.sourceState.Buffer.Undo() {
			s.syncSourceState()
		}
		return
	}
	if s.richLoaded && s.doc != nil && s.doc.CanUndo() {
		s.doc.Undo()
		s.syncRichState()
	}
}

// Redo reapplies the last undone step in the active mode.
func (s *State) Redo() {
	if s == nil {
		return
	}
	if normalizeMode(s.mode) == ModeSource {
		s.flushPendingDocInSource()
		if s.sourceLoaded && s.sourceState.Buffer != nil && s.sourceState.Buffer.Redo() {
			s.syncSourceState()
		}
		return
	}
	if s.richLoaded && s.doc != nil && s.doc.CanRedo() {
		s.doc.Redo()
		s.syncRichState()
	}
}

// Info returns the cached structural round-trip report for the active document.
func (s *State) Info() RoundTripInfo {
	if s == nil {
		return RoundTripInfo{}
	}
	s.flushPendingDocInSource()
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
	s.flushPendingDocInSource()
	s.ensureCounts()
	return s.wordCount
}

// CharCount returns the cached Unicode rune count (trimmed of leading and
// trailing whitespace) for the active editing surface.
func (s *State) CharCount() int {
	if s == nil {
		return 0
	}
	s.flushPendingDocInSource()
	s.ensureCounts()
	return s.charCount
}

// Document returns the underlying rich-text document, lazily parsing or
// synchronizing from the current source buffer when needed. Programmatic
// mutations through Document are reflected by Markdown, Dirty, Info,
// WordCount, CharCount, mode switches, and the rendered source editor in both
// modes.
func (s *State) Document() *richtext.Document {
	if s == nil {
		return nil
	}
	if normalizeMode(s.mode) == ModeSource {
		s.flushPendingDocInSource()
		buf := s.sourceState.Buffer
		if !s.sourceLoaded || buf == nil {
			s.loadSource(s.raw)
			buf = s.sourceState.Buffer
		}
		if !s.richLoaded || s.doc == nil || buf != s.sourceDocSyncedBuf || buf.Version() != s.sourceDocSyncedVer {
			cur := s.sourceMarkdown()
			s.raw = cur
			fm, body := mdroundtrip.SplitFrontmatter(cur)
			s.frontmatter = fm
			s.hadTrailingNewline = strings.HasSuffix(cur, "\n")
			s.loadRichBody(body, cur)
			s.richSyncedFromSourceVer = s.doc.Version()
			s.sourceDocSyncedBuf = buf
			s.sourceDocSyncedVer = buf.Version()
		}
		return s.doc
	}
	s.ensureRichLoaded()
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
	s.ensureSourcePrefs()
	return &s.sourceState
}

// Frontmatter returns the leading YAML frontmatter block for the active
// document, or an empty string when none is present.
func (s *State) Frontmatter() string {
	if s == nil {
		return ""
	}
	s.flushPendingDocInSource()
	if normalizeMode(s.mode) == ModeSource && s.isSourceModified() {
		fm, _ := mdroundtrip.SplitFrontmatter(s.sourceMarkdown())
		return fm
	}
	return s.frontmatter
}

// Close dismisses open toolbar overflow and inline dropdown menus, the link
// URL popover, and the slash-command popover. It is idempotent and safe to
// call on a nil or zero-value State.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.closeOverlays()
}
