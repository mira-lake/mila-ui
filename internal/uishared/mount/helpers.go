package mount

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Alive returns a pointer to a bool that stays true until the current reactive
// owner cleans up, avoiding a per-callsite cleanup closure.
func Alive() *bool {
	alive := true
	ui.OnCleanup(func() { alive = false })
	return &alive
}

// Text mounts a ui.Text element from an optional prop.Text with optional style
// attributes. A nil t mounts an empty static text node without panicking.
func Text(t prop.Text, attrs ...s.Attr) ui.Element {
	var el ui.Element
	if t != nil {
		el = ui.Text(t)
	} else {
		el = ui.Text("")
	}
	if len(attrs) > 0 {
		el.Style(attrs...)
	}
	return el
}

// OptionalText mounts ui.Text only when t is non-nil and evaluates to a
// non-empty string, avoiding per-callsite ui.Show and empty-check closures.
func OptionalText(t prop.Text, attrs ...s.Attr) {
	if t == nil {
		return
	}
	has := ui.NewMemo(func() bool { return t() != "" })
	ui.Show(has, func() {
		el := ui.Text(t)
		if len(attrs) > 0 {
			el.Style(attrs...)
		}
	})
}

// BindDisabled binds an internal child element's disabled state when b is
// non-nil. Never call BindDisabled on a widget's returned root element.
func BindDisabled(el ui.Element, b prop.Bool) {
	if b != nil {
		el.Disabled(b)
	}
}

// BindHidden binds el's hidden state when b is non-nil.
func BindHidden(el ui.Element, b prop.Bool) {
	if b != nil {
		el.Hidden(b)
	}
}

// BindLabel binds el's accessible label when t is non-nil.
func BindLabel(el ui.Element, t prop.Text) {
	if t != nil {
		el.Label(t)
	}
}

// BindDescription binds el's accessible description when t is non-nil.
func BindDescription(el ui.Element, t prop.Text) {
	if t != nil {
		el.Description(t)
	}
}

// BindTooltip binds el's tooltip text when t is non-nil.
func BindTooltip(el ui.Element, t prop.Text) {
	if t != nil {
		el.Tooltip(t)
	}
}

// PostBool schedules sig.Set(v) on c if *alive is still true.
func PostBool(c *ui.Context, alive *bool, sig *ui.Signal[bool], v bool) {
	c.Post(func() {
		if *alive {
			sig.Set(v)
		}
	})
}

// PostRepaint schedules el.Repaint() on c if *alive and el.Valid().
func PostRepaint(c *ui.Context, alive *bool, el ui.Element) {
	c.Post(func() {
		if *alive && el.Valid() {
			el.Repaint()
		}
	})
}

// KeyedBool mounts a DynamicOn branch keyed by bool on the shared core.
func KeyedBool(key func() bool, build func(bool)) {
	var current, revision bool
	keyedCore(func() any {
		next := key()
		if next != current {
			current = next
			revision = !revision
		}
		return revision
	}, func() { build(current) })
}

// KeyedString mounts a DynamicOn branch keyed by string on the shared core.
func KeyedString(key func() string, build func(string)) {
	var current string
	var revision bool
	keyedCore(func() any {
		next := key()
		if next != current {
			current = next
			revision = !revision
		}
		return revision
	}, func() { build(current) })
}

// KeyedInt mounts a DynamicOn branch keyed by int on the shared core.
func KeyedInt(key func() int, build func(int)) {
	var current int
	var revision bool
	keyedCore(func() any {
		next := key()
		if next != current {
			current = next
			revision = !revision
		}
		return revision
	}, func() { build(current) })
}

// KeyedUint64 mounts a DynamicOn branch keyed by uint64 on the shared core.
func KeyedUint64(key func() uint64, build func(uint64)) {
	var current uint64
	var revision bool
	keyedCore(func() any {
		next := key()
		if next != current {
			current = next
			revision = !revision
		}
		return revision
	}, func() { build(current) })
}
