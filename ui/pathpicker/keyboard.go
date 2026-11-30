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
	state.inputText = nextText
	state.lastInputText = nextText
	k.SetText(nextText)
	state.setCaretToEnd(nextText)
	if isInlineInput {
		state.popupOpen = true
		state.popupWasOpen = true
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

	// F1 opens or toggles contextual keyboard shortcut help without stealing
	// Tab drill-down or disrupting path editing.
	if k.Key == ui.KeyF1 && k.Mods == 0 {
		if isInlineInput {
			if state.keyboardHelpOpen {
				state.keyboardHelpOpen = false
				state.helpOpen = false
			} else {
				state.popupDismissed = false
				state.dismissedText = ""
				state.popupOpen = true
				state.popupWasOpen = true
				state.keyboardHelpOpen = true
				state.helpOpen = true
			}
			return true
		}
		state.helpOpen = !state.helpOpen
		return true
	}

	if k.Key == ui.KeyEscape && k.Mods == 0 {
		if state.helpOpen {
			// Yield Escape to the top-most HelpTip overlay (PopoverBase or
			// HoverCard) first so the dialog or completion popover stays open.
			return false
		}
		if isInlineInput {
			if state.popupOpen {
				state.popupOpen = false
				state.popupWasOpen = false
				state.popupDismissed = true
				state.dismissedText = k.Text()
				return true
			}
			return false
		}
		if state.creatingOpen {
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
			state.popupWasOpen = true
		}
		if len(sess.items) == 0 {
			return true
		}
		delta := 1
		if k.Key == ui.KeyUp {
			delta = -1
		}
		next := pathcore.StepSelectableIndex(len(sess.items), sess.activeIdx, delta, func(i int) bool { return sess.items[i].selectable })
		if next >= 0 {
			sess.activeIdx = next
			sess.target = resolveTarget(state, o, sess.style, sess.parts, sess.items, next)
			state.activeRowPath = sess.items[next].entry.Path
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
			state.pendingTab = directoryShortcut{before: sess.buildText, folder: folder}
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

type directoryShortcut struct {
	before string
	folder string
}

func (sess *pickerSession) applyPendingTab(ed ui.Element, text *string, state *State, o Options) {
	tab := state.pendingTab
	state.pendingTab = directoryShortcut{}
	if tab.folder == "" || o.Disabled || ed.IsDisabled() || clipped(ed) || ed.Composing() || *text != tab.before {
		return
	}
	ed.Changed()
	if *text != tab.before {
		return
	}
	next := pathcore.WithTrailingSep(tab.folder, sess.style)
	ed.ReplaceText(0, utf8.RuneCountInString(tab.before), next)
	state.navigateTo(tab.folder, sess.style, true, false, o.OnLoadDirectory)
}

func (sess *pickerSession) activeFolder() string {
	if i := sess.activeIdx; i >= 0 && i < len(sess.items) && sess.items[i].entry.IsDir {
		return sess.items[i].entry.Path
	}
	return ""
}

// A native submit can follow an edit in the same input batch. By the time
// the notice runs, the binding includes that edit and the rows may be stale.
func (sess *pickerSession) submit(state *State, o Options, isInlineInput bool) {
	if state.inputText != sess.buildText {
		*sess = prepareSession(state, o, isInlineInput)
	}
	if sess.target.enterDrills && sess.target.drillPath != "" {
		nextText := pathcore.WithTrailingSep(sess.target.drillPath, sess.style)
		state.navigateTo(sess.target.drillPath, sess.style, false, false, o.OnLoadDirectory)
		state.inputText = nextText
		state.lastInputText = nextText
		state.setCaretToEnd(nextText)
		if isInlineInput {
			state.popupOpen = true
			state.popupWasOpen = true
		}
		return
	}
	if sess.target.canConfirm {
		if isInlineInput && state.inputText != sess.target.path {
			state.setCaretToEnd(sess.target.path)
		}
		confirmItem(state, o, sess.style, sess.target.path, sess.target.isDir, sess.target.willCreate, isInlineInput)
	}
}
