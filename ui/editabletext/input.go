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
	preedit        *overlay.PreeditTracker
	press, click   compositionMark
	pressSeq       uint64
	clickSeq       uint64
	releaseBlocked bool
}

func newEditorInput[F overlay.TextField](field F, hub *overlay.InputHub) *editorInput {
	in := &editorInput{}
	in.preedit = overlay.TrackPreeditOn(field, hub, func(_ ui.InputEvent, isMarked bool) {
		if isMarked && in.press == unmarked {
			in.press = marked
		}
	})
	return in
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
			if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
				in.clearPendingRelease()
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
