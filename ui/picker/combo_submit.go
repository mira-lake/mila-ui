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
}

func mountSwappableQueryEditor(
	readOrigQuery func() *ui.Signal[string],
	onUserEdit func(text string),
	onSwap func(prev *ui.Signal[string]),
	onInputEvent func(ev ui.InputEvent, marked bool),
) *swappableQueryEditor {
	ed := &swappableQueryEditor{
		readOrigQuery: readOrigQuery,
		curOwner:      ui.Untrack(readOrigQuery),
	}
	ed.ownerBox, ed.input = input.QueryEditor(nil, input.QueryOptions{
		ValueFunc: readOrigQuery,
		OnEdit:    onUserEdit,
		OnSwap: func(prev, next *ui.Signal[string]) {
			if onSwap != nil {
				onSwap(prev)
			}
			ed.curOwner = next
		},
	})
	hub := overlay.NewInputHub()
	ed.ownerBox.ObserveInput(hub.Dispatch)
	hub.Observe(func(ui.InputEvent) {
		if ui.Untrack(readOrigQuery) != ed.curOwner {
			ui.Flush()
		}
	})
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

func checkFocusedEnabled(focused ui.Element, probe *disabledProbe) bool {
	ui.Flush()
	if probe != nil && probe.Peek() {
		return false
	}
	return focused.Valid() && ui.Untrack(focused.Focused)
}
