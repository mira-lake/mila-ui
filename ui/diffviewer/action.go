package diffviewer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func label(key string) func() string {
	c := ui.Current()
	return func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil) }
}

// Capture can move between siblings or outlive the target's owner.
// Tie each primary release and Space activation to the original press.
func activation[T comparable](b ui.Element, owner func() T) func() bool {
	c := ui.Current()
	hidden := c.WindowHidden()
	var pointer, space T
	var pressed, held, reject bool
	var zero T
	// Retire both pending activations even if an ancestor re-enables the
	// control before the physical key or button comes up.
	disabled := disabledProbe(b, func(dis bool) {
		if dis {
			pressed, held = false, false
			pointer, space = zero, zero
		}
	})
	b.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown:
			reject = false
			if ev.Key == ui.KeySpace && !ev.Repeat {
				held = true
				space = owner()
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace {
				reject = !held || space != owner()
				held = false
				space = zero
				if reject {
					c.Post(func() { reject = false })
				}
			}
		}
	}).OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pressed, reject = ev.Button == 0, false
			pointer = owner()
		case ui.PointerCancel:
			pressed = false
			pointer = zero
		case ui.PointerRelease:
			ui.Flush()
			reject = ev.Button == 0 && (!pressed || pointer != owner())
			pressed = false
			pointer = zero
			if reject {
				c.Post(func() { reject = false })
			}
		}
	})
	return func() bool {
		if reject {
			reject = false
			return false
		}
		return b.Valid() && !hidden.Peek() && !disabled()
	}
}

func bindAction[T comparable](b ui.Element, owner func() T, run func()) {
	allow := activation(b, owner)
	act := func() {
		if allow() {
			run()
		}
	}
	b.OnClick(act).OnShortcut(0, ui.KeyEnter, act)
}

// A disabled ancestor also disables this otherwise inert child. The
// singular pose makes that state observable before the next paint.
func disabledProbe(root ui.Element, onChange func(bool)) func() bool {
	var probe ui.Element
	root.Children(func() {
		probe = ui.Box().Style(paintutil.WatchDisabledStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	if onChange != nil {
		ui.Watch(probe.Size().Get, func(sz, _ ui.Size) { onChange(sz.Width > 0) })
	}
	return func() bool {
		if !probe.Valid() {
			return true
		}
		_, _, ok := probe.WindowToLocal(0, 0)
		return !ok
	}
}
