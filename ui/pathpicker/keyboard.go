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
	c *ui.Context,
	k ui.TextKey,
	state *State,
	o Options,
	selStart, selEnd int,
	isInlineInput bool,
	onEscape func(),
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
		if onEscape != nil {
			onEscape()
			return true
		}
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
		next := stepSelectableIndex(sess.items, sess.activeIdx, delta)
		if next >= 0 {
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
		if sess.activeIdx >= 0 && sess.activeIdx < len(sess.items) && sess.items[sess.activeIdx].entry.IsDir {
			applyKeyboardDirJump(k, state, o, sess.style, sess.items[sess.activeIdx].entry.Path, isInlineInput)
			return true
		}
		return false
	}

	// Typing '/' (or '\' in Windows mode) at the end of the text drills into the highlighted directory.
	isSepKey := k.Mods == 0 && (k.Key == ui.KeySlash || (sess.style == pathcore.StyleWindows && k.Key == ui.KeyBackslash))
	if isSepKey && sess.activeIdx >= 0 && sess.activeIdx < len(sess.items) && sess.items[sess.activeIdx].entry.IsDir {
		liveText := k.Text()
		runeLen := utf8.RuneCountInString(liveText)
		caretAtEnd := selStart == selEnd && selEnd == runeLen
		if caretAtEnd && (sess.parts.Query != "" || state.activeRowManual) {
			applyKeyboardDirJump(k, state, o, sess.style, sess.items[sess.activeIdx].entry.Path, isInlineInput)
			return true
		}
	}

	// Backspace when the filter segment is empty smoothly steps up to the parent directory.
	if k.Key == ui.KeyBackspace && k.Mods == 0 {
		liveText := k.Text()
		runeLen := utf8.RuneCountInString(liveText)
		caretAtEnd := selStart == selEnd && selEnd == runeLen
		if caretAtEnd && sess.parts.Query == "" && liveText == sess.buildText {
			if parentPath, canGoUp := pathcore.Parent(sess.parts.Dir, sess.style); canGoUp {
				applyKeyboardDirJump(k, state, o, sess.style, parentPath, isInlineInput)
				return true
			}
		}
	}

	// Enter confirms the resolved target directly (or drills into a highlighted folder in ModeFile).
	if k.Key == ui.KeyEnter && k.Mods == 0 {
		if k.Text() != sess.buildText {
			return false
		}
		if sess.handleEnter(state, o, isInlineInput) {
			if isInlineInput && state.inputText != k.Text() {
				k.SetText(state.inputText)
				state.setCaretToEnd(state.inputText)
			}
			return true
		}
		return false
	}

	return false
}

func (sess *pickerSession) handleEnter(state *State, o Options, isInlineInput bool) bool {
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
		return true
	}
	if !sess.target.canConfirm {
		return false
	}
	confirmItem(state, o, sess.style, sess.target.path, sess.target.isDir, sess.target.willCreate, isInlineInput)
	return true
}
