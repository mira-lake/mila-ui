package floatingpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// draftActions belongs to one build. Its pending action lives on the keyed
// editor so a replaced draft, closed session or hidden window discards it.
type draftActions struct {
	state      *State
	source     Source
	options    TextPanelOptions
	generation uint64
	epoch      uint64
	pending    *draftAction
}

type actionKind uint8

const (
	noAction actionKind = iota
	cancelAction
	submitAction
)

type draftAction struct {
	kind  actionKind
	ready bool
}

func (a *draftActions) current() bool {
	return a.state.open && a.state.openGeneration == a.generation && a.state.epoch == a.epoch
}

func (a *draftActions) cancel() {
	if a.pending != nil && a.pending.kind == noAction {
		a.pending.kind = cancelAction
	}
}

func (a *draftActions) submit() {
	if a.pending != nil && a.pending.kind == noAction {
		a.pending.kind = submitAction
	}
}

func (a *draftActions) bindEditor(editor ui.Element) {
	a.pending = ui.Local(editor, "fp-action", func() draftAction { return draftAction{} })
	preedit := overlay.TrackPreedit(editor)
	editor.OnTextKey(func(k ui.TextKey) bool {
		if k.Key != ui.KeyEnter && k.Key != ui.KeyEscape {
			return false
		}
		if !a.current() || preedit.Composing(k) {
			return true
		}
		if k.Key == ui.KeyEscape {
			a.state.Close()
			return true
		}
		multiline := a.options.Multiline
		submit := (!multiline && k.Mods == 0) || (multiline && (k.Mods == ui.Ctrl || k.Mods == ui.Super))
		if submit && !a.options.Busy {
			a.confirm(k.Text())
		}
		return submit
	})
}

func (a *draftActions) dispatch(c *ui.Context, probe ui.Element, available func() bool) {
	if a.pending == nil || a.pending.kind == noAction {
		return
	}
	if a.options.Busy && a.pending.kind == submitAction {
		*a.pending = draftAction{}
		return
	}
	services := c.Services()
	if !a.pending.ready {
		// An ancestor can be hidden after TextPanel returns. Let layout commit
		// before arming the action for delivery in the next frame.
		probe.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if !a.pending.ready {
				a.pending.ready = true
				services.Invalidate()
			}
		})
		return
	}
	// The route or the anchor can disappear in the delivery frame. Check
	// both after the current frame's edits and layout have committed.
	probe.Draw(func(_ *ui.Painter, _ ui.Rect) {
		kind := a.pending.kind
		if kind == noAction {
			return
		}
		*a.pending = draftAction{}
		defer services.Invalidate()
		if !a.current() || !available() {
			return
		}
		if _, ok := a.state.readAnchor(c); !ok {
			return
		}
		if kind == cancelAction {
			a.state.Close()
		} else {
			a.confirm(a.state.draft)
		}
	})
}

func (a *draftActions) confirm(value string) {
	s, o := a.state, a.options
	s.draft = value
	if o.OnConfirm == nil {
		s.Close()
		return
	}
	if o.ConfirmUnchanged || value != a.source.Value {
		err := o.OnConfirm(Change{ID: a.source.ID, Revision: a.source.Revision, Value: value})
		if !a.current() {
			return
		}
		if err != nil {
			s.errorText = err.Error()
			s.focusInput = true
			return
		}
	}
	s.errorText = ""
	s.Close()
}
