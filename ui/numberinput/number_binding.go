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
	c        *ui.Context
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
		c:        ui.Current(),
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

// bindRange writes only changed accessibility values. Empty and invalid
// hosts restore the zero values of a text field with no range metadata.
func (b *numberBinding) bindRange(field ui.Element) {
	type bounds struct {
		lo, hi, now float64
		ok          bool
	}
	var next, prev bounds
	readers.Watch(func() bool {
		b.revision.Get()
		next.lo, next.hi, next.now, next.ok = b.core.Range()
		return next == prev
	}, func() {
		if field.Valid() && (next.ok || prev.ok) {
			field.Range(next.lo, next.hi, next.now)
		}
		prev = next
	})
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

// Let host callbacks and native text bindings settle before checking focus.
func (b *numberBinding) applyBeforeFocusCheck(next string, changed bool) {
	b.apply(next, changed)
	ui.Flush()
}

func canFocusAfterCallback(c *ui.Context, source ui.Element) bool {
	if c == nil {
		return false
	}
	if source.Valid() && ui.Untrack(source.Focused) {
		return true
	}
	return !ui.Untrack(c.FocusInOverlay) && !ui.Untrack(c.Root().FocusWithin)
}

func focusOutsideContainer(c *ui.Context, container ui.Element) bool {
	if c == nil {
		return true
	}
	if container.Valid() && ui.Untrack(container.FocusWithin) {
		return false
	}
	return ui.Untrack(c.FocusInOverlay) || ui.Untrack(c.Root().FocusWithin)
}

func (b *numberBinding) applyStep(btn ui.Element, direction int64, next string, changed bool) bool {
	focused := btn.Valid() && ui.Untrack(btn.Focused)
	keyboard := focused && ui.Untrack(btn.FocusVisible)
	if !changed {
		b.publish()
	}
	if !focused {
		b.apply(next, changed)
		return false
	}
	b.applyBeforeFocusCheck(next, changed)
	if !b.alive || !canFocusAfterCallback(b.c, btn) {
		return false
	}
	return !keyboard || b.core.AtLimit(direction)
}

func (b *numberBinding) finish(draft string, restoreFocus bool) {
	b.core.Draft = draft
	next, changed := b.core.FinishEdit(b.sig.Peek(), restoreFocus, b.clamp)
	if !b.apply(next, changed) {
		// Validation or editing state can change without a host write.
		b.publish()
	}
}

// Native undo and redo update the draft without necessarily sending OnChange.
// Follow the editor through composition, ignoring drafts already applied by
// the host, a step, or blur normalization. Refocus can cancel a pending
// blur after the native editor has already committed its preedit.
func watchNumericDraft[T comparable](ed *ui.TextInputElement, read func() T, current *T, apply func(T)) {
	type draftSnap struct {
		value         T
		comp, focused bool
	}
	var next, prev draftSnap
	readers.Watch(func() bool {
		next = draftSnap{value: read(), comp: ed.Composing(), focused: ed.Element.Focused()}
		return next == prev
	}, func() {
		prev = next
		if !next.comp && next.value != *current && ed.Valid() && next.focused {
			apply(next.value)
		}
	})
}
