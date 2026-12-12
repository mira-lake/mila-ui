package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// numberBinding connects one NumberState to the selected host and the
// signals observed by the display and native editor.
type numberBinding struct {
	core  inputcore.NumberState
	alive bool

	readValue func() *ui.Signal[string]
	fallback  *ui.Signal[string]
	owner     *ui.Signal[string]
	ownerGen  uint64
	availGen  *ui.Signal[uint64]

	draft     *ui.Signal[string]
	editorGen *ui.Signal[uint64]
	revision  *ui.Signal[uint64]

	readClamp func() bool
	onChange  func(string)
}

type numberLimits struct {
	min, max, step string
}

func newNumberBinding(value *ui.Signal[string], o NumberOptions, limits numberLimits) *numberBinding {
	b := &numberBinding{alive: true, ownerGen: 1, onChange: o.OnChange}
	ui.OnCleanup(func() { b.alive = false })
	b.readClamp, _ = readers.Option(o.ClampOnBlur, o.ClampOnBlurFunc)
	if o.ValueFunc != nil {
		selected := ui.NewMemo(o.ValueFunc)
		b.fallback = ui.NewSignal("")
		b.readValue = func() *ui.Signal[string] {
			if sig := selected.Get(); sig != nil {
				return sig
			}
			return b.fallback
		}
	} else {
		if value == nil {
			value = ui.NewSignal("")
		}
		b.readValue = func() *ui.Signal[string] { return value }
	}

	b.syncLimits(limits)
	b.owner = b.value()
	b.core.AdoptHost(b.owner.Peek())
	b.revision = ui.NewSignal(uint64(1)).OwnedWrite()
	b.editorGen = ui.NewSignal(b.core.EditorGeneration()).OwnedWrite()
	b.availGen = ui.NewSignal(uint64(1)).OwnedWrite()
	b.draft = ui.NewSignal(b.core.Draft).OwnedWrite()
	return b
}

func (b *numberBinding) syncLimits(limits numberLimits) bool {
	changed, err := b.core.SyncLimits(limits.min, limits.max, limits.step)
	if err != nil {
		panic("input: " + err.Error())
	}
	return changed
}

func (b *numberBinding) value() *ui.Signal[string] {
	return ui.Untrack(b.readValue)
}

func (b *numberBinding) publish() {
	if !b.alive {
		return
	}
	b.draft.Set(b.core.Draft)
	b.editorGen.Set(b.core.EditorGeneration())
	b.revision.Set(b.revision.Peek() + 1)
}

func (b *numberBinding) apply(sig *ui.Signal[string], next string, changed bool) {
	if !changed {
		return
	}
	sig.Set(next)
	b.publish()
	if b.onChange != nil {
		b.onChange(next)
	}
}

// A step spanning OnChange and a deferred blur both belong to a specific
// binding. Switching away and back also retires the original action.
type numberTarget struct {
	sig                *ui.Signal[string]
	ownerGen, availGen uint64
}

func (b *numberBinding) target() numberTarget {
	return numberTarget{sig: b.value(), ownerGen: b.ownerGen, availGen: b.availGen.Peek()}
}

func (b *numberBinding) finish(sig *ui.Signal[string], draft string, restoreFocus bool) {
	b.core.Draft = draft
	next, changed := b.core.FinishEdit(sig.Peek(), restoreFocus, ui.Untrack(b.readClamp))
	b.apply(sig, next, changed)
	// Validation or editing state can change without a host write. Publish
	// after the callback too, since it may replace the value synchronously.
	b.publish()
}
