package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/input"
)

// The mounted owner is the only draft this picker may clear on dismissal.
// A replacement may already be visible to readers during a mode switch.
type swappableQueryEditor struct {
	input         *ui.TextInputElement
	ownerBox      ui.Element
	preedit       *overlay.PreeditTracker
	readOrigQuery func() *ui.Signal[string]
	curOwner      *ui.Signal[string]
	proxy         *ui.Signal[string]
}

func mountSwappableQueryEditor(
	readOrigQuery func() *ui.Signal[string],
	queryDyn bool,
	onUserEdit func(text string),
	onSwap func(prev *ui.Signal[string]),
	onInputEvent func(ev ui.InputEvent, marked bool),
) *swappableQueryEditor {
	initOwner := ui.Untrack(readOrigQuery)
	var proxy *ui.Signal[string]
	if !queryDyn && initOwner != nil {
		proxy = initOwner
	} else {
		initText := ""
		if initOwner != nil {
			initText = initOwner.Peek()
		}
		proxy = ui.NewSignal(initText).OwnedWrite()
	}
	ed := &swappableQueryEditor{
		readOrigQuery: readOrigQuery,
		curOwner:      initOwner,
		proxy:         proxy,
	}
	ed.ownerBox, ed.input = input.QueryEditor(proxy, input.QueryOptions{
		OnEdit: func(text string) {
			if queryDyn && ui.Untrack(readOrigQuery) != ed.curOwner {
				restore := ""
				if ed.curOwner != nil {
					restore = ed.curOwner.Peek()
				}
				if proxy.Peek() != restore {
					proxy.Set(restore)
				}
				return
			}
			if ed.curOwner != nil {
				if ed.curOwner != proxy && ed.curOwner.Peek() != text {
					ed.curOwner.Set(text)
				}
				if onUserEdit != nil && (!queryDyn || ui.Untrack(readOrigQuery) == ed.curOwner) && ed.curOwner.Peek() == text {
					onUserEdit(text)
				}
				if ed.curOwner != nil && ed.curOwner != proxy && ed.curOwner.Peek() != text {
					proxy.Set(ed.curOwner.Peek())
				}
				return
			}
			if onUserEdit != nil {
				onUserEdit(text)
			}
		},
	})
	if queryDyn {
		winHidden := ui.Current().WindowHidden()
		ui.Watch(func() *ui.Signal[string] {
			_ = winHidden.Get()
			return readOrigQuery()
		}, func(nextOwner, _ *ui.Signal[string]) {
			if ed.input == nil || !ed.input.Valid() || nextOwner == ed.curOwner {
				return
			}
			prevOwner := ed.curOwner
			if onSwap != nil {
				onSwap(prevOwner)
			}
			if ed.ownerBox.Valid() && ed.input.Valid() && ui.Untrack(ed.input.Focused) {
				ed.ownerBox.IgnoreInput(true)
				ed.ownerBox.IgnoreInput(false)
			}
			ed.curOwner = nextOwner
			nextVal := ""
			if nextOwner != nil {
				nextVal = nextOwner.Peek()
			}
			if proxy.Peek() != nextVal {
				proxy.Set(nextVal)
			}
			if !ed.input.Composing() {
				end := len(nextVal)
				ed.input.SetTextSelection(end, end)
			}
		})
		ui.Watch(func() string {
			_ = winHidden.Get()
			if owner := readOrigQuery(); owner != nil {
				return owner.Get()
			}
			return ""
		}, func(nextVal, _ string) {
			if ed.input == nil || !ed.input.Valid() {
				return
			}
			if ui.Untrack(readOrigQuery) == ed.curOwner && ed.curOwner != nil && proxy.Peek() != nextVal {
				proxy.Set(nextVal)
			}
		})
	}
	hub := overlay.NewInputHub()
	ed.ownerBox.ObserveInput(func(ev ui.InputEvent) {
		hub.Dispatch(ev)
	})
	if queryDyn {
		hub.Observe(func(ui.InputEvent) {
			if ui.Untrack(readOrigQuery) != ed.curOwner {
				ui.Flush()
			}
		})
	}
	ed.preedit = overlay.TrackPreeditOn(ed.input, hub, onInputEvent)
	return ed
}

// Text reads the active query and tracks changes.
func (ed *swappableQueryEditor) Text() string {
	if sig := ed.readOrigQuery(); sig != nil {
		return sig.Get()
	}
	return ""
}

// SetQuiet updates the mounted query without reopening the popup.
func (ed *swappableQueryEditor) SetQuiet(v string) {
	if ed != nil && ed.curOwner != nil && ed.curOwner.Peek() != v {
		ed.curOwner.Set(v)
	}
	if ed != nil && ed.proxy != nil && ed.proxy.Peek() != v {
		ed.proxy.Set(v)
	}
}

// ClearBoundOwner discards the mounted draft on dismissal or unmount.
func (ed *swappableQueryEditor) ClearBoundOwner() {
	ed.SetQuiet("")
}

// ComposingNow reports whether the query editor has an active composition.
func (ed *swappableQueryEditor) ComposingNow() bool {
	if ed == nil {
		return false
	}
	if ed.preedit != nil && ed.preedit.Marked() {
		return true
	}
	return ed.input != nil && ed.input.Valid() && ui.Untrack(ed.input.Composing)
}

// ComposingReader returns the live composition flag.
func (ed *swappableQueryEditor) ComposingReader() ui.Reader[bool] {
	if ed == nil || ed.preedit == nil {
		return readers.Pair[bool]{Read: readers.False, Sample: readers.False}
	}
	return ed.preedit.MarkedReader()
}
