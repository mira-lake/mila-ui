package floatingpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type draftActionKey struct {
	token      uint64
	generation uint64
	epoch      uint64
}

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

type actionStage uint8

const (
	actionQueued actionStage = iota
	actionArmed
	actionReady
)

type draftAction struct {
	kind  actionKind
	stage actionStage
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
	switch a.pending.stage {
	case actionQueued:
		// An ancestor can be hidden after TextPanel returns. Let layout commit
		// before arming the action for delivery in the next frame.
		probe.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if a.pending.stage == actionQueued {
				a.pending.stage = actionArmed
				services.Invalidate()
			}
		})
	case actionArmed:
		// The route or anchor can disappear in the delivery frame. Verify both
		// after layout commits, then defer host confirmation to the next build
		// pass so callbacks never execute inside paint.
		probe.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if a.pending.stage != actionArmed {
				return
			}
			if !a.current() || !available() {
				*a.pending = draftAction{}
				services.Invalidate()
				return
			}
			if _, ok := a.state.readAnchor(c); !ok {
				*a.pending = draftAction{}
				services.Invalidate()
				return
			}
			a.pending.stage = actionReady
			services.Invalidate()
		})
	case actionReady:
		key := draftActionKey{
			token:      a.state.keyToken,
			generation: a.generation,
			epoch:      a.epoch,
		}
		mount.ScheduleAction(c, key, func() {
			if a.pending == nil || a.pending.kind == noAction || a.pending.stage != actionReady {
				return
			}
			kind := a.pending.kind
			*a.pending = draftAction{}
			if !a.current() || !available() || a.state.anchorLost {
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
			services.Invalidate()
		})
	}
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
