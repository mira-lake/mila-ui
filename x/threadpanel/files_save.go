package threadpanel

import (
	"crypto/sha256"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

// Only one document can have outstanding saves. Retain a digest per
// request so even a slow host never pins a series of full document copies.
type filesSaves struct {
	key     filesDocSyncKey
	pending [][sha256.Size]byte
}

// HasUnsavedChanges reports whether the retained editor for path has a local
// edit or an active composition. Check before replacing a document from
// outside FilesPanel, including while the panel is unmounted.
func (s *FilesState) HasUnsavedChanges(path string) bool {
	if s == nil || s.lastDocKind == FileKindAuto || s.lastDocPath != path {
		return false
	}
	return s.composing() || s.hasCodeSynced && s.codeDirty() ||
		s.hasMDSynced && ui.Untrack(func() bool { return s.Markdown.Composing() || s.Markdown.Dirty() })
}

func (s *FilesState) saveDocument(key filesDocSyncKey, content string, send func(string, string)) {
	s.cancelAutoSave()
	if s.composing() {
		return
	}
	// The host can publish the new revision from inside OnSave.
	if s.submitted == nil || s.submitted.key != key {
		s.submitted = &filesSaves{key: key}
	}
	s.submitted.pending = append(s.submitted.pending, sha256.Sum256([]byte(content)))
	send(key.path, content)
}

// A partial receipt can make a previously clean draft dirty. Check the
// latest request before arming a timer that a file switch could flush.
func (s *FilesState) draftSubmitted() bool {
	saves := s.submitted
	if saves == nil || s.composing() {
		return false
	}
	var text string
	if saves.key.kind == FileKindMarkdown {
		text = readers.UntrackValue(func() string { return s.Markdown.Markdown() })
	} else if s.Code.Buffer != nil {
		text = s.Code.Buffer.String()
	}
	return sha256.Sum256([]byte(text)) == saves.pending[len(saves.pending)-1]
}

// Revisions are opaque. Consume through the first matching save, including
// any intermediate snapshots skipped by the host. A different revision with
// unrelated content invalidates the entire queue and reloads as usual.
// The result reports whether this revision acknowledged a save.
func (s *FilesState) acceptSave(doc *FileDocument) bool {
	saves := s.submitted
	if saves == nil {
		return false
	}
	if doc == nil || doc.Loading || doc.Error != "" || doc.TooLarge || saves.key.path != doc.Path || saves.key.kind != resolveDocumentKind(doc) {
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
	markdown := saves.key.kind == FileKindMarkdown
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
func (s *FilesState) draftAfterSave(saved string) func() string {
	before, marked := s.ime.BeforeComposition()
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

// MarkSaved only accepts the live text. Until it catches up, compare the
// normalized bytes sent to OnSave, even if Modified still reports clean.
func (s *FilesState) codeDirty() bool {
	buf := s.Code.Buffer
	if buf == nil {
		return false
	}
	if s.codeBaseline == nil {
		return buf.Modified()
	}
	return !codechrome.BufferTextEquals(buf, *s.codeBaseline)
}

func (s *FilesState) syncCodeBaseline() bool {
	dirty := s.codeDirty()
	if !dirty && s.codeBaseline != nil && s.Code.Buffer != nil && !s.composing() {
		s.Code.Buffer.MarkSaved()
		s.codeBaseline = nil
	}
	return dirty
}

// Native source markers can catch up after typing, a toolbar undo, or
// cancellation of marked text. Rich edits use the Markdown baseline alone.
func (s *FilesState) syncMarkdownBaseline() bool {
	dirty := ui.Untrack(func() bool { return s.Markdown.Dirty() })
	if !dirty && readers.UntrackValue(func() markdowneditor.Mode { return s.Markdown.Mode() }) == markdowneditor.ModeSource {
		s.Markdown.SourceState().Buffer.MarkSaved()
	}
	return dirty
}
