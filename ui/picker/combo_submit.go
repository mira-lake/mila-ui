package picker

import (
	"cmp"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type comboComposition struct {
	pending        comboSubmit
	filterOnReopen bool
	lastQuery      string
	confirmedID    string
	pinnedID       string
	pinnedStep     int
	pinnedScroll   bool
	pinnedPtr      [2]float32
	hasPinnedPtr   bool
}

func (s *comboComposition) clearPin() {
	s.pinnedID = ""
	s.pinnedStep = 0
	s.pinnedScroll = false
	s.hasPinnedPtr = false
}

type comboSubmit uint8

const (
	noEnter comboSubmit = iota
	nativeChoice
	keepEditing
	confirmFiltered
	confirmKeepOpen
)

func (s *comboComposition) prepare(c *ui.Context, cb ui.ComboboxParts, query string, keepOpen bool) comboSubmit {
	wasOpen := cb.Open()
	svc := c.Services()
	preedit := overlay.TrackPreeditOn(cb.Input, cb.Input, func(ev ui.InputEvent, marked bool) {
		if !keepOpen || !wasOpen || s.pinnedID == "" || marked || ev.Kind != ui.InputKeyDown || ev.Mods != 0 {
			return
		}
		switch ev.Key {
		case ui.KeyDown:
			s.pinnedStep++
			svc.Invalidate()
		case ui.KeyUp:
			s.pinnedStep--
			svc.Invalidate()
		}
	})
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
			svc.Invalidate()
			return true
		case keepOpen && wasOpen:
			// Keep multi-select open across Enter confirmation so the native
			// combobox preserves its active keyboard highlight index.
			s.pending = confirmKeepOpen
			svc.Invalidate()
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
	if query != s.lastQuery && (submit == confirmKeepOpen || (chosen && submit == nativeChoice)) {
		submit = confirmFiltered
	}
	s.lastQuery = query
	if (chosen && submit != nativeChoice) || (submit == confirmFiltered && !cb.Filtering()) {
		cb.SetOpen(true)
		s.filterOnReopen = true
	}
	if !cb.Open() || cb.Filtering() {
		s.filterOnReopen = false
	}
	if submit == confirmKeepOpen && s.filterOnReopen {
		submit = confirmFiltered
	}
	if submit == nativeChoice && s.filterOnReopen && cb.Input.Submitted() {
		return confirmFiltered
	}
	return submit
}

func (submit comboSubmit) chosen(cb ui.ComboboxParts, highlighted, firstEnabled string, keepOpen bool) (string, bool) {
	switch submit {
	case keepEditing:
		return "", false
	case confirmKeepOpen:
		candidate := highlighted
		if candidate == "" && cb.Filtering() {
			candidate = firstEnabled
		}
		if candidate == "" {
			return "", false
		}
		return candidate, true
	case confirmFiltered:
		candidate := cmp.Or(highlighted, firstEnabled)
		if candidate == "" {
			return "", false
		}
		if !keepOpen {
			cb.SetOpen(false)
		}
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
