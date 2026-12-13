package appearance

import (
	"hash/maphash"
	"reflect"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	uimount "github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type messages string

func (m messages) text(key string) string {
	return i18n.TextFor(string(m), key, nil)
}

// A native control needs a writable signal, but only the host can accept
// an edit. Re-read after delivery, including rejected and normalized edits.
func field(read func() string, change func(string)) (*ui.Signal[string], func()) {
	src := ui.NewMemo(read)
	v := ui.NewSignal(src.Peek())
	ui.Watch(src.Get, func(next, _ string) { v.Set(next) })
	return v, func() { change(v.Peek()); v.Set(src.Peek()) }
}

type controls struct {
	locale                     func() messages
	disabled, reduced, current func() bool
	probe                      *paintutil.HostProbe
}

func (u controls) label(key string) func() string {
	return func() string { return u.locale().text(key) }
}

func (u controls) title(key string, value string, fn func() string) func() string {
	read := readers.Live(value, fn)
	return func() string {
		if v := read(); v != "" {
			return v
		}
		return u.locale().text(key)
	}
}

func (u controls) enabled() bool {
	return u.current() && !ui.Untrack(u.disabled) && !u.probe.IsDisabledSync()
}

type bindingSource struct {
	state, value any
}

// Source identity is process-local. Hash the pointers without reading the
// state or subscribing to the reader when automation inspects the tree.
var sourceSeed = maphash.MakeSeed()

// String returns the compact key shown in the automation tree.
func (src bindingSource) String() string {
	return "appearance-source-" + strconv.FormatUint(maphash.Comparable(sourceSeed, src), 16)
}

// A reader backed by a slice or function has no comparable identity.
// Give each such publication a stable address for the life of its binding.
type indirectReader struct{ reader any }

func bindingReader(v any) any {
	if readers.IsNil(v) {
		return nil
	}
	if reflect.ValueOf(v).Comparable() {
		return v
	}
	return &indirectReader{v}
}

// Keep the state and reader identities independent. A state notification must
// not give an uncomparable reader a new identity or retire its editor.
func mountControls(state, value func() any, dynamic bool, disabled, reduced func() bool, style s.Attr, build func(controls, any, any)) {
	c := ui.Current()
	locale := func() messages { return messages(i18n.ResolveLocaleIn(c)) }
	readValue := ui.NewMemoFunc(func() *bindingSource { return &bindingSource{value: bindingReader(value())} }, func(a, b *bindingSource) bool { return a.value == b.value })
	read := func() bindingSource { return bindingSource{state(), readValue.Get().value} }
	render := func(src bindingSource) {
		live := src.value
		if indirect, ok := live.(*indirectReader); ok {
			live = indirect.reader
		}
		alive := true
		ui.OnCleanup(func() { alive = false })
		u := controls{locale: locale, reduced: reduced, disabled: func() bool { return live == nil || disabled() }, current: func() bool {
			if !alive {
				return false
			}
			if !dynamic {
				return true
			}
			var now bindingSource
			readers.Untrack(func() { now = read() })
			return now == src
		}}
		root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), style).Disabled(u.disabled).DimDisabled(false)
		u.probe = paintutil.ObserveHost(root)
		root.Children(func() { build(u, src.state, live) })
	}
	if !dynamic {
		var src bindingSource
		readers.Untrack(func() { src = read() })
		render(src)
		return
	}
	// Retire the previous composition without transferring focus across owners.
	uimount.Session(func() (bindingSource, bool) { return read(), true }, render)
}

func (u controls) action(btn ui.Element, fn func()) func() {
	guard := uimount.GuardPress(btn, u.probe, nil, func() bool { return !u.enabled() })
	return func() {
		if guard.AllowClick() {
			fn()
		}
	}
}
