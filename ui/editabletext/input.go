package editabletext

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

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
	preedit         *overlay.PreeditTracker
	press, click    compositionMark
	pressSeq        uint64
	clickSeq        uint64
	releaseBlocked  bool
	allowNewlineRep bool
}

func (in *editorInput) observePreedit(_ ui.InputEvent, isMarked bool) {
	if isMarked && in.press == unmarked {
		in.press = marked
	}
}

func (in *editorInput) composing(k ui.TextKey) bool {
	if in == nil || in.preedit == nil {
		return overlay.TextKeyComposing(k, false)
	}
	return in.preedit.Composing(k)
}

func (in *editorInput) markedNow() bool {
	return in != nil && in.preedit != nil && in.preedit.Marked()
}

func (in *editorInput) clearPendingRelease() {
	in.clickSeq = 0
	in.click = noSample
	in.releaseBlocked = false
}

const readDragSlop = float32(3)

func bindReadClick(c *ui.Context, el ui.Element, selectable bool, hasSelection func() bool, activate func()) {
	var pressed, dragged, suppress bool
	var start ui.Point
	var seq uint64
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			pressed = true
			dragged = selectable && ev.Mods&ui.Shift != 0
			suppress = false
			start = ev.Window
			seq++
		case ui.PointerMove:
			if !pressed || ev.Button != 0 || dragged {
				return
			}
			dx, dy := ev.Window.X-start.X, ev.Window.Y-start.Y
			if dx*dx+dy*dy >= readDragSlop*readDragSlop {
				dragged = true
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			if pressed && !dragged {
				dx, dy := ev.Window.X-start.X, ev.Window.Y-start.Y
				if dx*dx+dy*dy >= readDragSlop*readDragSlop {
					dragged = true
				}
			}
			suppress = dragged
			pressed = false
			dragged = false
			if suppress {
				cur := seq
				c.Post(func() {
					if seq == cur {
						suppress = false
					}
				})
			}
		case ui.PointerCancel:
			pressed = false
			dragged = false
			suppress = false
			seq++
		}
	})
	el.OnClick(func() {
		sup := suppress
		suppress = false
		if sup || (hasSelection != nil && hasSelection()) {
			return
		}
		activate()
	})
}

func guardActionRepeat(el ui.Element) {
	el.OnKey(func(k ui.KeyEvent) bool {
		return k.Repeat && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace || k.Key == ui.KeyEscape)
	})
}

func (in *editorInput) bindKeys(
	el ui.Element,
	onTextKey func(func(ui.TextKey) bool),
	st *State,
	multiline bool,
	current func() bool,
	cancel func(bool),
	confirm func(string, bool),
) {
	el.OnFocus(func(on bool) {
		if !on {
			in.allowNewlineRep = false
		}
	})
	el.OnKey(func(ke ui.KeyEvent) bool {
		if !current() {
			return false
		}
		if ke.Key == ui.KeyEscape {
			return ke.Mods != 0 || in.markedNow() || ke.Repeat
		}
		if ke.Key == ui.KeyEnter {
			if in.markedNow() {
				in.allowNewlineRep = false
				return true
			}
			if !ke.Repeat {
				in.allowNewlineRep = multiline && (ke.Mods&^ui.Shift) == 0
				return false
			}
			if multiline && (ke.Mods&^ui.Shift) == 0 && in.allowNewlineRep {
				return false
			}
			return true
		}
		return false
	})
	onTextKey(func(tk ui.TextKey) bool {
		if !current() {
			return false
		}
		if (tk.Key == ui.KeyEnter || tk.Key == ui.KeyEscape) && in.composing(tk) {
			in.allowNewlineRep = false
			return true
		}
		if tk.Key == ui.KeyEscape && tk.Mods == 0 {
			tk.SetText(st.source.Value)
			cancel(true)
			return true
		}
		confirmKey := (!multiline && tk.Mods == 0) || (multiline && (tk.Mods == ui.Ctrl || tk.Mods == ui.Super))
		if tk.Key == ui.KeyEnter && confirmKey {
			confirm(tk.Text(), true)
			return true
		}
		return false
	})
}

func (in *editorInput) bindConfirm(c *ui.Context, groupRow ui.Element, build func() ui.Element, confirm func()) ui.Element {
	confirmHub := overlay.NewInputHub()
	confirmHub.Observe(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				in.clearPendingRelease()
				in.press = sampleMark(in.markedNow())
			}
		case ui.InputPointerUp:
			if ev.Button == 0 && ev.Canceled {
				in.press = noSample
				in.clearPendingRelease()
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeyEnter {
				in.allowNewlineRep = false
			}
			if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
				in.clearPendingRelease()
			}
		}
	})
	return confirmHub.Wrap(func() {
		btn := build()
		btn.KeepFocus()
		var pointerActive, hadFocusWithin bool
		btn.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEnter {
				in.allowNewlineRep = false
			}
			if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
				if k.Repeat {
					return true
				}
				in.clearPendingRelease()
			}
			if k.Key == ui.KeyEscape && k.Mods == 0 && k.Repeat {
				return true
			}
			return false
		})
		btn.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					pointerActive = true
					hadFocusWithin = groupRow.Valid() && ui.Untrack(groupRow.FocusWithin)
					in.pressSeq++
					in.clearPendingRelease()
					if in.press == noSample {
						in.press = sampleMark(in.markedNow())
					}
				}
			case ui.PointerRelease:
				if ev.Button != 0 {
					return
				}
				if !pointerActive {
					in.press = noSample
					return
				}
				lostFocus := hadFocusWithin && !(groupRow.Valid() && ui.Untrack(groupRow.FocusWithin))
				sample := in.press
				if sample != noSample {
					sample = max(sample, sampleMark(in.markedNow()))
				} else {
					sample = sampleMark(in.markedNow())
				}
				seq := in.pressSeq
				pointerActive = false
				hadFocusWithin = false
				in.press = noSample
				in.clickSeq = seq
				in.click = sample
				in.releaseBlocked = lostFocus
				// Discard unconsumed pointer sample and release block immediately
				// after this release dispatch so off-button releases never leak
				// into a subsequent mouse or keyboard confirmation.
				c.Post(func() {
					if in.clickSeq == seq {
						in.clearPendingRelease()
					}
				})
			case ui.PointerCancel:
				pointerActive = false
				hadFocusWithin = false
				in.press = noSample
				in.clearPendingRelease()
			}
		})
		btn.OnClick(func() {
			blocked := in.releaseBlocked
			click := in.click
			in.clearPendingRelease()
			if blocked {
				return
			}
			if click == noSample {
				click = sampleMark(in.markedNow())
			}
			if click == unmarked {
				confirm()
			}
		})
	})
}
