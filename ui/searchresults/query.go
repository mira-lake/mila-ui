package searchresults

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

func bindQuery(field, search ui.Element, submit, results func()) {
	marked := field.Composing()
	keys := overlay.TrackPreeditOn(field, field, func(_ ui.InputEvent, composing bool) {
		marked = composing
	})
	field.OnTextKey(func(k ui.TextKey) bool { return k.Key == ui.KeyEnter && keys.Composing(k) }).OnSubmit(submit)
	if keys.Shortcut(field, 0, ui.KeyDown) {
		field.SetChanged().OnChange(results)
	}

	// A press during composition still belongs to the editor if release
	// follows the commit. Keep native IME focus through the gesture.
	type gesture struct{ pressed, markedAtPress, released, allowed bool }
	g := ui.Local(search, "query-press", func() gesture { return gesture{} })
	released := g.released
	allow := !marked
	if released {
		allow = g.allowed
	}
	if _, held := search.PressedButton(); !held {
		*g = gesture{}
	}
	// The observer sees releases over the button. The handler follows its
	// own press to release, including a drag outside or a cancellation.
	search.KeepFocus().ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp && ev.Button == 0 && g.pressed && !ev.Canceled {
			g.released = true
			g.allowed = g.allowed || (!g.markedAtPress && !marked)
		}
	}).HandleInput(func(ev ui.InputEvent) bool {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				g.pressed = true
				g.markedAtPress = marked
			case ui.InputPointerUp:
				g.pressed = false
			}
		}
		return false
	}).OnClick(func() {
		g.released, g.allowed = false, false
		if !allow {
			return
		}
		if released && !marked {
			search.Focus()
		}
		submit()
	})
}
