package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type comboComposition struct {
	pending        comboSubmit
	filterOnReopen bool
	lastQuery      string
}

type comboSubmit uint8

const (
	nativeChoice comboSubmit = iota
	keepEditing
	confirmFiltered
)

func (s *comboComposition) prepare(cb ui.ComboboxParts, query string) comboSubmit {
	marked := cb.Input.Composing()
	cb.Input.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose, ui.InputText:
			marked = ev.Kind == ui.InputCompose && ev.Text != ""
		}
	})
	cb.Input.OnTextKey(func(k ui.TextKey) bool {
		// A candidate chord such as Ctrl+Enter can follow a submission
		// before the next build. Keep the earlier Enter pending.
		if k.Key != ui.KeyEnter || k.Mods&^ui.Shift != 0 {
			return false
		}
		switch {
		case overlay.TextKeyComposing(k, marked):
			s.pending = keepEditing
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
	s.pending = nativeChoice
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
