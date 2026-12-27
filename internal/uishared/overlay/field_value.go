package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// GuardFieldBlur keeps a native field bound directly to the host signal.
// A blur can finish a composition before Hidden or Disabled has propagated.
func GuardFieldBlur(field ui.Element, composing func() bool, value *ui.Signal[string]) {
	c := ui.Current()
	root := c.Root()
	gate := TrackAvailability(field, nil, nil)
	var marked, inOverlay bool
	var before string
	var pending func()
	readers.WatchBool(composing, func(active, _ bool) {
		marked = active
		if active {
			before = value.Peek()
			inOverlay = c.FocusInOverlay()
		} else {
			before = ""
			if pending != nil {
				afterLayout(c, true, pending)
			}
		}
		pending = nil
	})
	field.OnChange(func() {
		pending = nil
		if !marked || ui.Untrack(field.Focused) || ui.Untrack(root.FocusWithin) {
			return
		}
		// A normal transfer commits before the next control's click. If focus
		// was cleared, keep the edit out of the host's observation batch until
		// layout and paint can distinguish blur from retirement.
		old, next := before, value.Peek()
		value.Set(old)
		pending = func() {
			if field.Valid() && gate.Peek().CanAct() && (inOverlay || !c.FocusInOverlay()) && value.Peek() == old {
				value.Set(next)
			}
		}
	})
}
