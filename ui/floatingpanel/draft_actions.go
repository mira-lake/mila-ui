package floatingpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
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
	pending    *floatingpanelcore.PendingAction
}

func (a *draftActions) current() bool {
	return a.state.core.MatchesSession(a.generation, a.epoch)
}

func (a *draftActions) cancel() {
	a.pending.Queue(floatingpanelcore.ActionCancel, a.generation, a.epoch, a.current(), a.options.Busy)
}

func (a *draftActions) submit() {
	a.pending.Queue(floatingpanelcore.ActionSubmit, a.generation, a.epoch, a.current(), a.options.Busy)
}

func (a *draftActions) bindEditor(c *ui.Context, editor ui.Element) {
	a.pending = ui.Local(editor, "fp-action", func() floatingpanelcore.PendingAction {
		return floatingpanelcore.PendingAction{}
	})
	preedit := overlay.TrackPreedit(editor)
	services := c.Services()
	editor.OnTextKey(func(k ui.TextKey) bool {
		kind := floatingpanelcore.TextKeyOther
		switch k.Key {
		case ui.KeyEnter:
			kind = floatingpanelcore.TextKeyEnter
		case ui.KeyEscape:
			kind = floatingpanelcore.TextKeyEscape
		}
		if kind == floatingpanelcore.TextKeyOther {
			return false
		}
		curr := a.current()
		dec := floatingpanelcore.EvaluateTextKey(floatingpanelcore.TextKeyInput{
			Kind:           kind,
			HasSubmitMod:   k.Mods == ui.Ctrl || k.Mods == ui.Super,
			HasAnyMod:      k.Mods != 0,
			Multiline:      a.options.Multiline,
			Busy:           a.options.Busy,
			SessionCurrent: curr,
			Composing:      preedit.Composing(k),
		})
		switch dec.Action {
		case floatingpanelcore.TextKeyClose:
			a.state.Close()
		case floatingpanelcore.TextKeyConfirm:
			// Consume the confirm key immediately and deliver through the
			// deferred pipeline so the next build syncs live host source,
			// Busy, and OnConfirm before confirmation runs.
			if a.pending.QueueSubmitText(k.Text(), a.generation, a.epoch, curr, a.options.Busy) {
				services.Invalidate()
			}
		}
		return dec.Consumed
	})
}

func (a *draftActions) dispatch(c *ui.Context, probe ui.Element, available func() bool) {
	stage, active := a.pending.PrepareDispatch(a.options.Busy, a.generation, a.epoch)
	if !active {
		return
	}
	services := c.Services()
	switch stage {
	case floatingpanelcore.StageQueued:
		// An ancestor can be hidden after TextPanel returns. Let layout commit
		// before arming the action for delivery in the next frame.
		probe.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if a.pending.AdvanceQueuedPaint() {
				services.Invalidate()
			}
		})
	case floatingpanelcore.StageArmed:
		// The route or anchor can disappear in the delivery frame. Verify both
		// after layout commits, then defer host confirmation to the next build
		// pass so callbacks never execute inside paint.
		probe.Draw(func(_ *ui.Painter, _ ui.Rect) {
			curr := a.current()
			hostAvail := curr && available()
			anchorAvail := false
			if hostAvail {
				_, anchorAvail = a.state.readAnchor(c)
			}
			if a.pending.AdvanceArmedPaint(curr, hostAvail, anchorAvail) {
				services.Invalidate()
			}
		})
	case floatingpanelcore.StageReady:
		key := draftActionKey{
			token:      a.state.core.EnsureKeyToken(),
			generation: a.generation,
			epoch:      a.epoch,
		}
		mount.ScheduleAction(c, key, func() {
			curr := a.current()
			lost := a.state.core.AnchorLost()
			hostAvail := curr && available() && !lost
			anchorAvail := false
			if hostAvail {
				_, anchorAvail = a.state.readAnchor(c)
			}
			kind, value, hasValue, ok := a.pending.TakeReady(a.generation, a.epoch, curr, hostAvail, lost, anchorAvail, a.options.Busy)
			if !ok {
				return
			}
			if kind == floatingpanelcore.ActionCancel {
				a.state.Close()
			} else {
				if !hasValue {
					value = a.state.core.Draft
				}
				a.confirm(value)
			}
			services.Invalidate()
		})
	}
}

func (a *draftActions) confirm(value string) {
	change, invoke := a.state.core.PrepareConfirm(toCoreSource(a.source), value, a.options.OnConfirm != nil, a.options.ConfirmUnchanged)
	if !invoke {
		return
	}
	err := a.options.OnConfirm(Change{ID: change.ID, Revision: change.Revision, Value: change.Value})
	a.state.core.FinishConfirm(a.generation, a.epoch, err)
}
