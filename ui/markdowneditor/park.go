package markdowneditor

import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
)

// The panel reuses one mounted State. Only the native models own history,
// so a parked tab need not retain a second editor or copy its undo steps.
func (s *State) park() codechrome.ResumeMarkdown {
	model := s.documentModel
	baseline := codechrome.SavedMarkdown(s).Text
	version := model.doc.Version()
	source := sourceIdentity(s.sourceState.Buffer)
	if !model.doc.CanUndo() && !model.doc.CanRedo() && (source.buf == nil || !source.buf.CanUndo() && !source.buf.CanRedo()) {
		return nil
	}
	model.doc.BreakUndoCoalescing()
	return func(saved string) bool {
		if version != model.doc.Version() || sourceIdentity(source.buf) != source {
			return false
		}
		s.Dismiss()
		s.generation++
		s.documentModel = model
		s.revealCaret = true
		s.sourceState.Buffer = source.buf
		s.reportValid, s.countsValid = false, false
		s.reportBuf, s.countsBuf = nil, nil
		s.lossyNoticeDismissed = false
		if source.buf != nil && saved != baseline {
			source.buf.MarkSavedAt(editor.NewBuffer(saved).Snapshot())
		}
		codechrome.SavedMarkdown(s).Set(saved)
		s.publish()
		return true
	}
}
