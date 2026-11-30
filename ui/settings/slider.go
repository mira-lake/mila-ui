package settings

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SliderEdit separates an ElasticSlider's live preview from a setting's
// committed value. Retain one zero-initialized SliderEdit per slider and
// window. Use the committed value for modified markers, reset counts and
// persistence, and Preview for the numeric readout or live effects.
type SliderEdit struct {
	source   *float64
	base     float64
	draft    *float64
	tintSrc  *theme.Tint
	tintBase theme.Tint
	tintRef  float64
}

// Preview returns the current preview for value, falling back to value when
// the caller has replaced the committed value.
func (s *SliderEdit) Preview(value float64) float64 {
	if s != nil && s.draft != nil && s.base == value {
		return *s.draft
	}
	return value
}

// ElasticSlider builds a slider that writes to value only when the edit
// commits. OnChange observes live edits through Preview, and OnCommit runs
// after value has been updated. Apply resets directly to value.
func (s *SliderEdit) ElasticSlider(c *ui.Context, value *float64, lo, hi float64, o slider.ElasticSliderOptions) ui.Element {
	if s == nil || value == nil {
		return ui.Element{}
	}

	if s.source != value || s.base != *value {
		s.source, s.base = value, *value
		s.draft = new(float64)
		*s.draft = *value
	}
	draft, base, commit := s.draft, s.base, o.OnCommit
	o.OnCommit = func() {
		if s.draft != draft || *value != base {
			return
		}
		s.base, *value = *draft, *draft
		if commit != nil {
			commit()
		}
	}
	return slider.ElasticSlider(c, draft, lo, hi, o)
}
