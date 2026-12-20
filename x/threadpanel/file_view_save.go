package threadpanel

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func (s *FileViewState) ownsDocument(o *FileViewOptions, key filesDocSyncKey) bool {
	return s.scopeKey == o.ScopeKey && s.draft.path == key.path && s.draft.kind == key.kind &&
		s.documentRoot == readers.PeekText(o.RootPath)
}

func (s *FileViewState) inputPending() bool {
	return s.composing() || s.draft.kind == FileKindMarkdown && ui.Untrack(func() bool { return s.Markdown.Composing() })
}

func (s *FileViewState) markdownText() string {
	return readers.UntrackValue(func() string { return s.Markdown.Markdown() })
}

// Both explicit and delayed saves can synchronously update the host. Only
// acknowledge the editor and text that actually produced the save.
func (s *FileViewState) deliverSave(o *FileViewOptions, key filesDocSyncKey, text string) bool {
	root, gen := s.documentRoot, s.documentGeneration().Peek()
	s.cancelAutoSave()
	o.OnSave(key.path, text)
	return s.documentGeneration().Peek() == gen && s.documentRoot == root && s.ownsDocument(o, key)
}

func (s *FileViewState) saveMarkdown(o *FileViewOptions, key filesDocSyncKey, text string) {
	if s.inputPending() || !s.ownsDocument(o, key) {
		return
	}
	if s.deliverSave(o, key, text) && s.markdownText() == text {
		readers.Untrack(func() { s.Markdown.MarkSaved() })
		s.draft = key
	}
}

func (s *FileViewState) saveCode(o *FileViewOptions, key filesDocSyncKey) {
	buf := s.Code.Buffer
	if buf == nil || s.inputPending() || !s.ownsDocument(o, key) {
		return
	}
	ver := buf.Version()
	if s.deliverSave(o, key, buf.String()) && s.Code.Buffer == buf && buf.Version() == ver {
		buf.MarkSaved()
		s.draft = key
		s.syncCodeBuffer(buf)
		s.Refresh()
	}
}

// A paused save keeps its exact target. A move or unmount revokes it, so
// becoming visible or cancelling a composition cannot revive an old save.
func (s *FileViewState) pauseAutoSave() {
	s.timer.invalidate()
	s.autoSaveDue = time.Time{}
}

func (s *FileViewState) cancelAutoSave() {
	s.pauseAutoSave()
	s.autoSaveTarget = filesDocSyncKey{}
}

func (s *FileViewState) autoSaveReady(key filesDocSyncKey, enabled, canSave, dirty bool) bool {
	turnedOn := enabled && !s.lastAutoSave
	s.lastAutoSave = enabled
	if !enabled || !canSave {
		s.cancelAutoSave()
		return false
	}
	return s.updateAutoSave(key, dirty, turnedOn)
}

// Only an edit or an explicit switch to auto-save requests a new save.
// A refresh can resume an existing request or deliver it once the delay expires.
func (s *FileViewState) updateAutoSave(key filesDocSyncKey, dirty, request bool) bool {
	if key.path == "" || s.draft != key || !dirty {
		s.cancelAutoSave()
		return false
	}
	if request {
		s.autoSaveTarget = key
	}
	if s.autoSaveTarget != key {
		return false
	}
	c := ui.Current()
	if c == nil || c.WindowHidden().Peek() || s.inputPending() {
		s.pauseAutoSave()
		return false
	}
	if request || s.autoSaveDue.IsZero() {
		s.autoSaveDue = c.Now().Add(filesAutoSaveDelay)
		s.timer.schedule(c, filesAutoSaveDelay, func() { s.Refresh() })
		return false
	}
	return !c.Now().Before(s.autoSaveDue)
}
