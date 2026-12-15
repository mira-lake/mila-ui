package numberinput

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type numberLimits struct {
	min, max, step string
}

// numberBinding connects one inputcore.NumberState to a stable host signal
// and the reactive draft/revision signals shared by DecimalInput and NumberInput.
type numberBinding struct {
	core     inputcore.NumberState
	alive    bool
	sig      *ui.Signal[string]
	clamp    bool
	onChange func(string)

	draft    *ui.Signal[string]
	revision *ui.Signal[uint64]
	onSync   func()
}

func bindNumeric(value *ui.Signal[string], limits numberLimits, clamp bool, onChange func(string)) *numberBinding {
	if value == nil {
		value = ui.NewSignal("")
	}
	b := &numberBinding{
		alive:    true,
		sig:      value,
		clamp:    clamp,
		onChange: onChange,
	}
	ui.OnCleanup(func() { b.alive = false })
	if _, err := b.core.SyncLimits(limits.min, limits.max, limits.step); err != nil {
		panic("numberinput: " + err.Error())
	}
	b.core.AdoptHost(value.Peek())
	b.revision = ui.NewSignal(uint64(1)).OwnedWrite()
	b.draft = ui.NewSignal(b.core.Draft).OwnedWrite()
	return b
}

func (b *numberBinding) publish() {
	if !b.alive {
		return
	}
	if b.draft.Peek() != b.core.Draft {
		b.draft.Set(b.core.Draft)
	}
	if b.onSync != nil {
		b.onSync()
	}
	b.revision.Set(b.revision.Peek() + 1)
}

func (b *numberBinding) apply(next string, changed bool) bool {
	if !changed {
		return false
	}
	b.sig.Set(next)
	b.publish()
	if b.onChange != nil {
		b.onChange(next)
	}
	return true
}

func (b *numberBinding) finish(draft string, restoreFocus bool) {
	b.core.Draft = draft
	next, changed := b.core.FinishEdit(b.sig.Peek(), restoreFocus, b.clamp)
	b.apply(next, changed)
	// Validation or editing state can change without a host write. Publish
	// after the callback too, since it may replace the value synchronously.
	b.publish()
}

// Native undo and redo update the draft without necessarily sending OnChange.
// Follow the editor through composition, ignoring drafts already applied by
// the host, a step, or blur normalization.
func watchNumericDraft(ed *ui.TextInputElement, draft *ui.Signal[string], core *inputcore.NumberState, apply func(string)) {
	lastText := draft.Peek()
	lastComp := false
	var rev uint64
	readers.WatchUint64(func() uint64 {
		text := draft.Get()
		comp := ed.Composing()
		if text != lastText || comp != lastComp {
			lastText = text
			lastComp = comp
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !lastComp && lastText != core.Draft && ed.Valid() && ui.Untrack(ed.Element.Focused) {
			apply(lastText)
		}
	})
}
