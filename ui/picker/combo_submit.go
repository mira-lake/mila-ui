package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type comboComposition struct {
	pending        comboSubmit
	filterOnReopen bool
	lastQuery      string
	confirmedID    string
}

type comboSubmit uint8

const (
	noEnter comboSubmit = iota
	nativeChoice
	keepEditing
	confirmFiltered
)

func (s *comboComposition) prepare(cb ui.ComboboxParts, query string) comboSubmit {
	preedit := overlay.TrackPreedit(cb.Input)
	cb.Input.OnTextKey(func(k ui.TextKey) bool {
		// A candidate chord such as Ctrl+Enter can follow a submission
		// before the next build. Keep the earlier Enter pending.
		if k.Key != ui.KeyEnter || k.Mods&^ui.Shift != 0 {
			return false
		}
		switch {
		case preedit.Composing(k):
			if s.pending == noEnter {
				s.pending = keepEditing
			}
		case k.Text() != query:
			// The editor is ahead of the rendered rows. Let the edit and any
			// arrow navigation reach Popup before resolving this Enter.
			s.pending = confirmFiltered
			return true
		default:
			s.pending = nativeChoice
		}
		return false
	})
	submit := s.pending
	s.pending = noEnter
	if submit == noEnter {
		submit = nativeChoice
	}
	// Before Popup, Chosen can only be a keyboard choice from the previous
	// rows. The caller may also have replaced the bound query since then.
	_, chosen := cb.Chosen()
	if chosen && query != s.lastQuery && submit == nativeChoice {
		submit = confirmFiltered
	}
	s.lastQuery = query
	if chosen && submit != nativeChoice {
		cb.SetOpen(true)
		s.filterOnReopen = true
	}
	if !cb.Open() || cb.Filtering() {
		s.filterOnReopen = false
	}
	if submit == nativeChoice && s.filterOnReopen && cb.Input.Submitted() {
		return confirmFiltered
	}
	return submit
}

func (submit comboSubmit) chosen(cb ui.ComboboxParts, candidate string) (string, bool) {
	switch submit {
	case keepEditing:
		return "", false
	case confirmFiltered:
		if candidate == "" {
			return "", false
		}
		cb.SetOpen(false)
		return candidate, true
	default:
		return cb.Chosen()
	}
}

// A native choice can arrive before the caller finishes configuring the
// field's ancestors. Deliver it on the rebuild after the enabled scope
// accepts the notice. Callers then validate the ID against their current rows.
func (s *comboComposition) confirmed(c *ui.Context, scope, anchor ui.Element, id string, chosen bool) (string, bool) {
	ready := s.confirmedID
	s.confirmedID = ""
	if chosen && id != "" {
		scope.SetChanged().OnChange(func() {
			if !selectUnavailable(c, anchor) && anchor.InView() {
				s.confirmedID = id
			}
		})
	}
	return ready, ready != ""
}
