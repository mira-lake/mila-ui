package codechrome

import "github.com/egoist/mygo/ui"

// PanelRenderer binds panel actions to the document that received the
// press. Generation, when set, returns the current host generation or
// zero while unavailable. The zero value renders a stable document.
type PanelRenderer struct {
	Generation func() uint64
}

func (p PanelRenderer) generation() uint64 {
	if p.Generation != nil {
		return p.Generation()
	}
	return 1
}

// A captured pointer can release on a button that has since been hidden,
// disabled or covered. ObserveInput only sees the current hit, while
// OnPointer identifies the press that took capture. Require both for a
// pointer click, leaving keyboard and accessibility activation independent.
func (p PanelRenderer) action(b ui.Element, run func()) {
	c := ui.Current()
	hidden := c.WindowHidden()
	var pointer, space uint64
	var hit, reject bool
	release := func(press uint64) {
		reject = press == 0 || press != p.generation()
		if reject {
			// A release outside the button has no matching click to
			// consume the rejection. Do not carry it into a later action.
			c.Post(func() { reject = false })
		}
	}
	b.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerUp:
			hit = ev.Button == 0 && !ev.Canceled
		case ui.InputKeyDown:
			reject = false
			if ev.Key == ui.KeySpace && ev.Mods == 0 && !ev.Repeat {
				space = p.generation()
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace {
				release(space)
				space = 0
			}
		}
	}).OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointer, hit, reject = 0, false, false
			if ev.Button == 0 {
				pointer = p.generation()
			}
		case ui.PointerCancel:
			pointer, hit, reject = 0, false, false
		case ui.PointerRelease:
			if !hit {
				pointer = 0
			}
			if ev.Button == 0 {
				release(pointer)
			}
			pointer, hit = 0, false
		}
	}).OnClick(func() {
		if reject {
			reject = false
			return
		}
		if !hidden.Peek() && p.generation() != 0 {
			run()
		}
	})
}
