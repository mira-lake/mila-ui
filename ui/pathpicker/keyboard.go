package pathpicker

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

func applyKeyboardDirJump(
	k ui.TextKey,
	state *State,
	o Options,
	style pathcore.Style,
	targetDir string,
	isInlineInput bool,
) {
	nextText := pathcore.WithTrailingSep(targetDir, style)
	state.navigateTo(targetDir, style, false, false, o.OnLoadDirectory)
	if !o.host.allowed() {
		return
	}
	state.inputText = nextText
	state.lastInputText = nextText
	o.host.editor.ReplaceText(0, utf8.RuneCountInString(k.Text()), nextText)
	state.setCaretToEnd(nextText)
	if isInlineInput {
		state.popupOpen = true

		state.popupDismissed = false
		state.dismissedText = ""
	}
}

func (sess *pickerSession) handleTextKey(
	k ui.TextKey,
	state *State,
	o Options,
	selStart, selEnd int,
	isInlineInput bool,
) bool {
	// Never intercept Left/Right arrows — native text caret editing always stays intact.
	if k.Key == ui.KeyLeft || k.Key == ui.KeyRight {
		return false
	}

	if k.Key == ui.KeyEscape && k.Mods == 0 {
		if state.helpOpen {
			return false
		}
		if isInlineInput {
			if state.popupOpen {
				state.popupOpen = false

				state.popupDismissed = true
				state.dismissedText = k.Text()
				return true
			}
			return false
		}
		if state.create.Open {
			state.CancelCreateFolder()
			return true
		}
		// DialogBase handles Escape after the editor and nested help.
		return false
	}

	// Up / Down navigate selectable rows (and reopen a dismissed inline completion popover).
	if k.Mods == 0 && (k.Key == ui.KeyDown || k.Key == ui.KeyUp) {
		if isInlineInput && !state.popupOpen {
			state.popupDismissed = false
			state.dismissedText = ""
			state.popupOpen = true
		}
		if len(sess.items) == 0 {
			return true
		}
		delta := 1
		if k.Key == ui.KeyUp {
			delta = -1
		}
		next := pathcore.StepSelectableIndex(len(sess.items), sess.activeIdx, delta, func(i int) bool { return sess.items[i].Selectable })
		if next >= 0 {
			sess.activeIdx = next
			sess.target = resolveTarget(state, o, sess.style, sess.parts, sess.items, next)
			state.activeRowPath = sess.items[next].Entry.Path
			state.activeRowManual = true
			state.scrollToActive = true
		}
		return true
	}

	// Tab drills into the highlighted directory while keeping browsing/completion open.
	if k.Key == ui.KeyTab && k.Mods == 0 {
		if isInlineInput && !state.popupOpen {
			return false
		}
		if folder := sess.activeFolder(); folder != "" && k.Text() == sess.buildText {
			applyKeyboardDirJump(k, state, o, sess.style, folder, isInlineInput)
			return true
		}
		return false
	}

	// Backspace steps up only from an empty segment at the end of the field.
	if k.Key == ui.KeyBackspace && k.Mods == 0 && (!isInlineInput || state.popupOpen) {
		liveText := k.Text()
		if selStart == selEnd && selEnd == utf8.RuneCountInString(liveText) &&
			sess.parts.HasTrailingSep && liveText == sess.buildText {
			leaf := pathcore.BaseName(liveText, sess.style)
			if leaf != "." && leaf != ".." {
				if parent, exited, ok := pathcore.StepUpSegment(pathcore.WithTrailingSep(sess.parts.Dir, sess.style), sess.style, false); ok {
					applyKeyboardDirJump(k, state, o, sess.style, parent, isInlineInput)
					state.pendingReturnPath = exited
					state.pendingReturnDir = state.currentDir
					return true
				}
			}
		}
	}

	return false
}

func (sess *pickerSession) activeFolder() string {
	if i := sess.activeIdx; i >= 0 && i < len(sess.items) && sess.items[i].Entry.IsDir {
		return sess.items[i].Entry.Path
	}
	return ""
}

// A native submit can follow an edit in the same input batch. By the time
// the notice runs, the binding includes that edit and the rows may be stale.
func (sess *pickerSession) submit(state *State, o Options, isInlineInput bool) {
	if state.inputText != sess.buildText {
		next := prepareSession(state, o, isInlineInput)
		if !o.host.allowed() {
			return
		}
		*sess = next
	}
	if sess.target.EnterDrills && sess.target.DrillPath != "" {
		nextText := pathcore.WithTrailingSep(sess.target.DrillPath, sess.style)
		state.navigateTo(sess.target.DrillPath, sess.style, false, false, o.OnLoadDirectory)
		if !o.host.allowed() {
			return
		}
		state.inputText = nextText
		state.lastInputText = nextText
		state.setCaretToEnd(nextText)
		if isInlineInput {
			state.popupOpen = true
		}
		return
	}
	if sess.target.CanConfirm {
		if isInlineInput && state.inputText != sess.target.Path {
			state.setCaretToEnd(sess.target.Path)
		}
		confirmItem(state, o, sess.style, sess.target.Path, sess.target.IsDir, sess.target.WillCreate, isInlineInput)
	}
}
