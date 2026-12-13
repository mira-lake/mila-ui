package mount

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Alive returns a pointer to a bool that stays true until the current reactive
// owner cleans up, avoiding a per-callsite cleanup closure.
func Alive() *bool {
	alive := true
	ui.OnCleanup(func() { alive = false })
	return &alive
}

// Text mounts a static or reactive ui.Text element with optional style attrs.
func Text(static string, dynamic func() string, attrs ...s.Attr) ui.Element {
	var el ui.Element
	if dynamic != nil {
		el = ui.Text(dynamic)
	} else {
		el = ui.Text(static)
	}
	if len(attrs) > 0 {
		el.Style(attrs...)
	}
	return el
}

// OptionalText mounts ui.Text only when non-empty, avoiding per-callsite
// ui.Show and empty-check closures.
func OptionalText(static string, dynamic func() string, attrs ...s.Attr) {
	if dynamic != nil {
		has := ui.NewMemo(func() bool { return dynamic() != "" })
		ui.Show(has, func() {
			el := ui.Text(dynamic)
			if len(attrs) > 0 {
				el.Style(attrs...)
			}
		})
		return
	}
	if static != "" {
		el := ui.Text(static)
		if len(attrs) > 0 {
			el.Style(attrs...)
		}
	}
}

// BindDisabled binds static or reactive Disabled without duplicating branches.
func BindDisabled(el ui.Element, static bool, dynamic func() bool) {
	if dynamic != nil {
		el.Disabled(dynamic)
	} else if static {
		el.Disabled(true)
	}
}

// BindHidden binds static or reactive Hidden without duplicating branches.
func BindHidden(el ui.Element, static bool, dynamic func() bool) {
	if dynamic != nil {
		el.Hidden(dynamic)
	} else if static {
		el.Hidden(true)
	}
}

// BindLabel binds static or reactive Label without duplicating branches.
func BindLabel(el ui.Element, static string, dynamic func() string) {
	if dynamic != nil {
		el.Label(dynamic)
	} else if static != "" {
		el.Label(static)
	}
}

// BindDescription binds static or reactive Description without duplicating branches.
func BindDescription(el ui.Element, static string, dynamic func() string) {
	if dynamic != nil {
		el.Description(dynamic)
	} else if static != "" {
		el.Description(static)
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
