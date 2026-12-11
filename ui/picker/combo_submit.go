package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type comboComposition struct {
	core pickercore.ComboState
}

func (s *comboComposition) prepare(c *ui.Context, cb ui.ComboboxParts, query string, keepOpen bool) pickercore.ComboFrameDecision {
	wasOpen := cb.Open()
	svc := c.Services()
	preedit := overlay.TrackPreeditOn(cb.Input, cb.Input, func(ev ui.InputEvent, marked bool) {
		if ev.Kind != ui.InputKeyDown || ev.Mods != 0 {
			return
		}
		delta := 0
		switch ev.Key {
		case ui.KeyDown:
			delta = 1
		case ui.KeyUp:
			delta = -1
		}
		if s.core.RecordPinnedArrow(keepOpen, wasOpen, marked, delta) {
			svc.Invalidate()
		}
	})
	cb.Input.OnTextKey(func(k ui.TextKey) bool {
		// A candidate chord such as Ctrl+Enter can follow a submission
		// before the next build. Keep the earlier Enter pending.
		if k.Key != ui.KeyEnter || k.Mods&^ui.Shift != 0 {
			return false
		}
		consume, invalidate := s.core.HandleEnterKey(preedit.Composing(k), k.Text(), query, keepOpen, wasOpen)
		if invalidate {
			svc.Invalidate()
		}
		return consume
	})
	_, chosen := cb.Chosen()
	decision := s.core.BeginFrame(query, cb.Open(), cb.Filtering(), chosen, cb.Input.Submitted())
	if decision.Reopen {
		cb.SetOpen(true)
	}
	return decision
}

func resolveComboChoice(mode pickercore.SubmitMode, cb ui.ComboboxParts, highlighted, firstEnabled string, keepOpen bool) (string, bool) {
	nativeID, nativeChosen := cb.Chosen()
	res := pickercore.ResolveComboSubmit(mode, highlighted, firstEnabled, nativeID, nativeChosen, cb.Filtering(), keepOpen)
	if res.ShouldClose {
		cb.SetOpen(false)
	}
	return res.ID, res.Chosen
}

// A native choice can arrive before the caller finishes configuring the
// field's ancestors. Deliver it on the rebuild after the enabled scope
// accepts the notice. Callers then validate the ID against their current rows.
func (s *comboComposition) confirmed(c *ui.Context, scope, anchor ui.Element, id string, chosen bool) (string, bool) {
	ready, ok := s.core.TakeConfirmed()
	if chosen && id != "" {
		scope.SetChanged().OnChange(func() {
			if !selectUnavailable(c, anchor) && anchor.InView() {
				s.core.SetConfirmed(id)
			}
		})
	}
	return ready, ok
}
