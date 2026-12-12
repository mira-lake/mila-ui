package appearance

import (
	"hash/maphash"
	"reflect"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

type messages string

func (m messages) text(key string) string {
	return i18n.TextFor(string(m), key, nil)
}

func option[T any](v T, fn func() T) func() T {
	if fn != nil {
		return fn
	}
	return func() T { return v }
}

// A native control needs a writable signal, but only the host can accept
// an edit. Re-read after delivery, including rejected and normalized edits.
func field[T comparable](read func() T, change func(T)) (*ui.Signal[T], func()) {
	src := ui.NewMemo(read)
	v := ui.NewSignal(src.Peek())
	ui.Watch(src.Get, func(next, _ T) { v.Set(next) })
	return v, func() {
		change(v.Peek())
		v.Set(src.Peek())
	}
}

type controls struct {
	locale                     *ui.Memo[messages]
	disabled, reduced, current func() bool
	probe                      ui.Element
}

func (u controls) label(key string) func() string {
	return func() string { return u.locale.Get().text(key) }
}

func (u controls) title(key string, value string, fn func() string) func() string {
	read := option(value, fn)
	return func() string {
		if v := read(); v != "" {
			return v
		}
		return u.locale.Get().text(key)
	}
}

func (u controls) enabled() bool {
	if !u.current() || ui.Untrack(u.disabled) || !u.probe.Valid() {
		return false
	}
	_, _, ok := u.probe.WindowToLocal(0, 0)
	return ok
}

type bindingSource[S any, T comparable] struct {
	state *S
	value ui.Reader[T]
}

// Source identity is process-local. Hash the pointers without reading the
// state or subscribing to the reader when automation inspects the tree.
var sourceSeed = maphash.MakeSeed()

// String returns the compact key shown in the automation tree.
func (src bindingSource[S, T]) String() string {
	return "appearance-source-" + strconv.FormatUint(maphash.Comparable(sourceSeed, src), 16)
}

// Only an owner change replaces a subtree. The old subtree may finish a
// gesture during disposal, after the new owner's controls already exist.
func mount[S any, T comparable](
	state *S, stateFn func() *S, value ui.Reader[T], valueFn func() ui.Reader[T],
	disabled, reduced func() bool, style s.Attr, build func(controls, *S, ui.Reader[T]),
) {
	c := ui.Current()
	locale := ui.NewMemo(func() messages { return messages(i18n.ResolveLocaleIn(c)) })
	fallback := new(S)
	type source = bindingSource[S, T]
	read := func() source {
		st, v := state, value
		if stateFn != nil {
			st = stateFn()
		}
		if st == nil {
			st = fallback
		}
		if valueFn != nil {
			v = valueFn()
		}
		if ptr := reflect.ValueOf(v); ptr.Kind() == reflect.Pointer && ptr.IsNil() {
			v = nil
		}
		return source{st, v}
	}
	render := func(src source, current func() bool) {
		live := src.value
		if live == nil {
			live = ui.NewSignal(*new(T))
		}
		u := controls{locale: locale, current: current, reduced: reduced, disabled: func() bool { return src.value == nil || disabled() }}
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), style).Disabled(u.disabled).DimDisabled(false).Children(func() {
			// A singular disabled pose lets input handlers check inherited
			// availability even before the next paint, including popup edits.
			u.probe = ui.Box().Style(
				s.Position(s.Absolute), s.Width(1), s.Height(1), s.Disabled(s.Skew(45, 45)),
			).IgnoreInput(true).PassThrough(true).AccessHidden(true)
			build(u, src.state, live)
		})
	}
	if stateFn == nil && valueFn == nil {
		render(read(), func() bool { return true })
		return
	}
	// A keyed row retires the previous editor and its composition. Positional
	// focus restoration across unrelated sources would transfer pending input.
	active := ui.NewMemo(read)
	ui.For(func() []source { return []source{active.Get()} }, func(src source) source { return src }, func(src source) {
		render(src, func() bool { return active.Peek() == src })
	})
}

// Native activation can follow a release delivered to the last button
// capturing the pointer. Require the matching primary press on this button.
func (u controls) action(btn ui.Element, fn func()) func() {
	var held, focused, blocked bool
	btn.OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			held = e.Button == 0 && u.enabled()
			focused = ui.Untrack(btn.Focused)
			blocked = false
		case ui.PointerRelease:
			blocked = e.Button == 0 && (!held || focused && !ui.Untrack(btn.Focused))
			held = false
		case ui.PointerCancel:
			held, blocked = false, false
		}
	})
	btn.ObserveInput(func(e ui.InputEvent) {
		if e.Kind == ui.InputKeyDown {
			blocked = false
		}
	})
	return func() {
		if blocked {
			blocked = false
			return
		}
		if u.enabled() {
			fn()
		}
	}
}
