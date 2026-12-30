package pathpicker

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

// Confirmation and navigation share the same pending-creation guard.
// Cancellation and explicit host updates remain available.
func (s *State) canActivate() bool { return !s.closed && !s.create.Pending }

func (h *binding) navigationDisabled() bool {
	return h.navDisabled.Get()
}

func (h *binding) jump(dir string, style pathcore.Style) bool {
	return h.applyJump(dir, style, false)
}

// Install the directory and text together before a synchronous loader can
// publish a listing. The host can replace the binding during that callback.
func (h *binding) applyJump(dir string, baseStyle pathcore.Style, keyboard bool) bool {
	state := h.state
	if !h.editable() || !state.canActivate() {
		return false
	}
	generation, external := state.generation, state.externalValue
	previous, base := state.currentDir, state.relativeBaseDir
	snapshot := state.snapshot()
	style := navigationStyle(h.opts.PathStyle.toCore(), baseStyle, dir)
	norm := pathcore.Normalize(dir, style)
	if norm == "" {
		return false
	}
	before := state.lastInputText
	editing := keyboard || state.inputText != before
	state.navigateTo(norm, style, h.opts.OnLoadDirectory, false)
	if editing && base != "" {
		h.undoText, h.undoBase, h.undoJump = before, base, state.inputText
	}
	// Tab and Backspace are separate undo steps. A typed delimiter
	// belongs to the edit that inserted it.
	if keyboard && h.editor != nil && h.editable() {
		h.editor.ReplaceText(0, utf8.RuneCountInString(h.text.Peek()), state.inputText)
	}
	if h.value != nil {
		// Synchronize the native edit before flushing. Otherwise the undo
		// watcher would interpret the typed delimiter as a second edit.
		h.text.Set(state.inputText)
		ui.Flush()
		if state.generation != generation || !h.alive || state.closed {
			return false
		}
		if !h.editable() || h.value.Peek() != external {
			if state.externalValue == external {
				state.seedDirectory(previous, baseStyle, snapshot)
				state.currentDir, state.relativeBaseDir, state.style = previous, base, baseStyle
				state.hasSyncedValue = false
				state.readInput(h.value.Peek())
				h.text.Set(state.inputText)
				state.changed()
			}
			return false
		}
		state.popupOpen = true
		state.popupDismissed = false
		state.dismissedText = ""
	}
	return h.editable()
}

func (h *binding) jumpUp(parent, from string, style pathcore.Style) {
	if h.jump(parent, style) {
		h.state.pendingReturnPath = pathcore.Normalize(from, style)
		h.state.pendingReturnDir = h.state.currentDir
	}
}

func (sess *pickerSession) handleTextKey(
	h *binding,
	k ui.TextKey,
	selStart, selEnd int,
	isInlineInput bool,
) bool {
	state := h.state
	o := h.opts.Options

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
				h.escape.Take()
				state.popupOpen = false
				state.popupDismissed = true
				state.dismissedText = k.Text()
				return true
			}
			return false
		}
		if h.open == nil && state.create.Open {
			state.CancelCreateFolder()
			return true
		}
		// DialogBase handles Escape after the editor and nested help.
		return false
	}

	if !state.canActivate() && k.Mods == 0 {
		switch k.Key {
		case ui.KeyUp, ui.KeyDown, ui.KeyTab:
			return true
		case ui.KeyBackspace:
			if sess.parts.HasTrailingSep && selStart == selEnd && selEnd == utf8.RuneCountInString(k.Text()) {
				return true
			}
		}
	}
	// Up / Down navigate selectable rows (and reopen a dismissed inline completion popover).
	if k.Mods == 0 && (k.Key == ui.KeyDown || k.Key == ui.KeyUp) {
		current := sess.activeIdx
		if isInlineInput && !state.popupOpen {
			state.popupDismissed = false
			state.dismissedText = ""
			// Opening completion refreshes favorite order. Step from the
			// edge of the refreshed list, ignoring the previous highlight.
			state.changed()
			sess = &h.syncView().sess
			current = -1
		}
		if len(sess.items) == 0 {
			return true
		}
		delta := 1
		if k.Key == ui.KeyUp {
			delta = -1
		}
		next := pathcore.StepSelectableIndex(len(sess.items), current, delta, func(i int) bool { return sess.items[i].Selectable })
		if next >= 0 {
			sess.activeIdx = next
			sess.target = resolveTarget(state, o, sess.style, sess.parts, sess.listing, next)
			state.activeRowPath = sess.itemAt(next).Entry.Path
			state.activeRowKey = sess.rowKeys[next]
			state.activeListing = sess.listing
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
			h.applyJump(folder, sess.style, true)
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
					if h.applyJump(parent, sess.style, true) {
						state.pendingReturnPath = exited
						state.pendingReturnDir = state.currentDir
					}
					return true
				}
			}
		}
	}

	return false
}

func (sess *pickerSession) activeFolder() string {
	if i := sess.activeIdx; i >= 0 && i < len(sess.items) && sess.itemAt(i).Entry.IsDir {
		return sess.itemAt(i).Entry.Path
	}
	return ""
}

func (h *binding) syncView() *view {
	ui.Flush()
	return h.view.Peek()
}

// A native submit can follow an edit in the same input batch. By the time
// the notice runs, the binding includes that edit and the rows may be stale.
func (sess *pickerSession) submit(h *binding, isInlineInput bool) {
	state := h.state
	if !state.canActivate() {
		return
	}
	if state.inputText != sess.buildText {
		state.changed()
		v := h.syncView()
		if !h.editable() || !state.canActivate() {
			return
		}
		sess = &v.sess
	}
	if !isInlineInput && sess.offerCreate && h.canCreate() {
		state.BeginCreateFolder(sess.parts.Query)
		return
	}
	if sess.target.EnterDrills && sess.target.DrillPath != "" {
		h.jump(sess.target.DrillPath, sess.style)
		return
	}
	if sess.target.CanConfirm {
		if isInlineInput && state.inputText != sess.target.Path {
			state.setCaretToEnd(sess.target.Path)
		}
		confirmItem(h, sess.style, sess.target.Path, sess.target.IsDir, sess.target.WillCreate, isInlineInput)
	}
}
