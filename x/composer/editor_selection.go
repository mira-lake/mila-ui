package composer

import (
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/unicode/bidi"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// TextSelection only bounds a visual selection, which can contain gaps in
// bidirectional text. Leave its ranges and direction intact in the native editor
// unless the clipboard would include synthetic padding.
func selectionHasPads(p composercore.PillProjection, lo, hi int) bool {
	return p.HasPads && (hi-lo != p.DisplayToCanon(hi)-p.DisplayToCanon(lo) || p.HasDisplaySpace(lo, hi))
}

// copyPillSelection writes canonical text so display padding never reaches
// the clipboard. A cut goes through the editor's undoable replacement path.
func (b *composerBinding) copyPillSelection(k ui.TextKey, write func(string), editor *ui.TextAreaElement, lo, hi int) bool {
	proj := b.state.ed.pillProj
	copyKey := k.Mods == ui.Cmd && k.Key == ui.KeyC || ui.Cmd == ui.Ctrl && k.Mods == ui.Ctrl && k.Key == ui.KeyInsert
	cutKey := k.Mods == ui.Cmd && k.Key == ui.KeyX || ui.Cmd == ui.Ctrl && k.Mods == ui.Shift && k.Key == ui.KeyDelete
	if !copyKey && !cutKey || lo >= hi || !selectionHasPads(proj, lo, hi) || k.Text() != proj.Display {
		return false
	}
	if cutKey && readers.PeekBool(b.o.ReadOnly) {
		return true
	}
	write(proj.SliceCanonical(lo, hi))
	if cutKey {
		b.state.dismissDraftPreview()
		b.cut(editor, lo, hi)
	}
	return true
}

// A system command continues to the native editor after observation. Leave
// no selected display padding for it to write over the canonical clipboard,
// and restore a copied selection before the next input or posted callback.
func (b *composerBinding) menuClipboard(editor *ui.TextAreaElement, command string, lo, hi int) func() {
	st := b.state
	if command == "cut" && readers.PeekBool(b.o.ReadOnly) {
		return nil
	}
	b.ctx.WriteClipboard(st.ed.pillProj.SliceCanonical(lo, hi))
	if command == "cut" {
		st.dismissDraftPreview()
		b.cut(editor, lo, hi)
		return nil
	}
	editor.SetTextSelection(lo, lo)
	text, rev := st.Text, st.ed.draftRevision
	return func() {
		if b.current() && b.editor == editor && st.Text == text && st.ed.draftRevision == rev {
			editor.SetTextSelection(lo, hi)
		}
	}
}

func (s *State) preserveSelection() {
	if !s.closed && s.ed.readSelection != nil {
		s.restoreSelection(s.draftSelection())
	}
}

func (s *State) draftSelection() composercore.DraftSelection {
	// A host edit may have reconciled the references already, while the
	// native selection still indexes the previous display.
	if s.Text != s.ed.lastText || !s.ed.hasPendingSel && s.ed.pillProj.Canonical != s.Text {
		return composercore.DraftSelection{}
	}
	return s.nativeSelection(s.TextSelection())
}

func (s *State) nativeSelection(start, end int) composercore.DraftSelection {
	// Native bounds cannot describe the holes in a visual selection.
	// Restoring them as a single range could delete unselected text.
	if start != end && selectedTrackedRefIndex(s.ed.refs, start, end) < 0 && selectedVerbatimSpanIndex(s.ed.pillProj.Spans, start, end) < 0 {
		for _, r := range s.Text {
			prop, _ := bidi.LookupRune(r)
			if prop.Class() == bidi.R || prop.Class() == bidi.AL {
				start = end
				break
			}
		}
	}
	return composercore.DraftSelection{Start: start, End: end, Known: true}
}

func (s *State) restoreSelection(sel composercore.DraftSelection) {
	if sel.Known {
		s.setPendingSelection(sel.Start, sel.End)
	}
}

func (state *State) applyPendingSelection(editor *ui.TextAreaElement) {
	if state.ed.hasPendingSel {
		s0, s1 := state.ed.pillProj.CanonSelectionToDisplay(state.ed.pendingSelStart, state.ed.pendingSelEnd, state.ed.refs)
		editor.SetTextSelection(s0, s1)
		if a, z := editor.TextSelection(); a == min(s0, s1) && z == max(s0, s1) {
			state.ed.hasPendingSel = false
		}
	}
}

func (b *composerBinding) cut(editor *ui.TextAreaElement, lo, hi int) {
	st := b.state
	editor.ReplaceText(lo, hi, "")
	st.ed.editorText = b.display.Peek()
	st.Refresh()
}
