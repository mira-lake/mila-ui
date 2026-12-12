package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// A singular transform on an inert child exposes inherited availability
// synchronously, including when the caller changes it between input events.
func disabledProbe(anchor ui.Element) func() bool {
	var probe ui.Element
	anchor.Children(func() {
		probe = ui.Box().Style(paintutil.DisabledStyle).IgnoreInput(true).AccessHidden(true)
	})
	return func() bool {
		if !probe.Valid() {
			return true
		}
		_, _, ok := probe.WindowToLocal(0, 0)
		return !ok
	}
}

// Guard releases delivered to a different target after a secondary press.
func guardClick(el ui.Element, fn func()) {
	blocked := disabledProbe(el)
	armed, reject := false, false
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			armed = ev.Button == 0 && !blocked()
			reject = false
		case ui.PointerCancel:
			armed = false
		case ui.PointerRelease:
			reject = ev.Button != 0 || !armed
			armed = false
		}
	}).OnKey(func(ui.KeyEvent) bool { reject = false; return false }).OnClick(func() {
		if !reject && !blocked() {
			fn()
		}
		reject = false
	})
}
