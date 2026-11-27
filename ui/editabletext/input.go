package editabletext

import "github.com/egoist/mygo/ui"

type compositionMark uint8

const (
	noSample compositionMark = iota
	unmarked
	marked
)

func sampleMark(composing bool) compositionMark {
	if composing {
		return marked
	}
	return unmarked
}

type editorInput struct {
	mark, press, click compositionMark
}

func observeEditor(editor ui.Element) *editorInput {
	in := ui.Local(editor, "editable-text-input", func() editorInput { return editorInput{} })
	native := sampleMark(editor.Composing())
	// A direct text client can start composition without a surface event.
	// Protect pending gestures when that mark first becomes visible.
	if native == marked && in.mark == unmarked {
		if in.press == unmarked {
			in.press = marked
		}
		if in.click == unmarked {
			in.click = marked
		}
	}
	in.mark = native
	editor.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose:
			in.mark = sampleMark(ev.Text != "")
		case ui.InputText, ui.InputCommand:
			// A native editor commits its marked range before an edit command.
			in.mark = unmarked
		}
	})
	return in
}

func (in *editorInput) bindConfirm(button ui.Element, confirm func()) {
	click := in.click
	if click == noSample {
		click = in.mark // Keyboard or accessibility activation.
	}
	in.click = noSample
	if _, held := button.PressedButton(); !held {
		in.press = noSample
	}
	button.KeepFocus().ObserveInput(func(ev ui.InputEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			in.press = in.mark
		case ui.InputPointerUp:
			// OnClick coalesces releases. Keep a clear click if any
			// complete gesture had both endpoints outside composition.
			if !ev.Canceled && in.press != noSample && in.click != unmarked {
				in.click = max(in.press, in.mark)
			}
			in.press = noSample
		}
	}).OnClick(func() {
		if click == unmarked {
			confirm()
		}
	})
}
