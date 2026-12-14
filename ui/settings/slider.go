package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SliderEdit separates an ElasticSlider's live preview from a setting's
// committed value. Retain one zero-initialized SliderEdit per slider and
// window; its zero value is ready to use and safe outside an active window.
// Use the committed value for modified markers, reset counts and persistence,
// and Preview or PreviewTint for numeric readouts or live effects.
type SliderEdit struct {
	draftSig        *ui.Signal[*ui.Signal[float64]]
	ver             *ui.Signal[uint64]
	source          *ui.Signal[float64]
	base            float64
	tintSrc         *ui.Signal[theme.Tint]
	tintBase        theme.Tint
	tintRef         float64
	tintInit        bool
	activeDragDraft *ui.Signal[float64]
}

func (s *SliderEdit) ensureSignals() {
	if s.draftSig == nil {
		s.draftSig = ui.NewSignal(ui.NewSignal(0.0))
	}
	if s.ver == nil {
		s.ver = ui.NewSignal[uint64](0)
	}
}

func (s *SliderEdit) bump() {
	s.ensureSignals()
	s.ver.Set(s.ver.Peek() + 1)
}

func (s *SliderEdit) currentDraft() float64 {
	if s == nil {
		return 0
	}
	s.ensureSignals()
	_ = s.ver.Get()
	d := s.draftSig.Get()
	if d == nil {
		return 0
	}
	return d.Get()
}

// Preview returns the current reactive preview for value, falling back to
// value when the caller has replaced the committed value.
func (s *SliderEdit) Preview(value float64) float64 {
	if s == nil {
		return value
	}
	s.ensureSignals()
	_ = s.ver.Get()
	d := s.draftSig.Get()
	if d != nil && s.source != nil && s.base == value {
		return d.Get()
	}
	return value
}

// PreviewTint returns the active reactive drag preview for a TintRow bound to
// this edit, falling back to tint when no drag draft differs from the committed
// tint or when the caller has replaced the committed tint externally.
func (s *SliderEdit) PreviewTint(tint theme.Tint) theme.Tint {
	if s == nil {
		return tint
	}
	s.ensureSignals()
	_ = s.ver.Get()
	d := s.draftSig.Get()
	if d != nil && s.tintSrc != nil && s.tintBase == tint {
		if dv := d.Get(); dv != s.base {
			return theme.TintPercent(float32(dv))
		}
	}
	return tint
}

// ElasticSlider builds a slider that writes to value only when the edit
// commits. OnChange observes live edits through Preview, and OnCommit runs
// after value has been updated. Apply resets directly to value.
func (e *SliderEdit) ElasticSlider(value *ui.Signal[float64], lo, hi float64, o slider.ElasticSliderOptions) ui.Element {
	if e == nil || value == nil {
		return ui.Element{}
	}
	e.ensureSignals()

	syncDraft := func(val float64) {
		if e.source != value || e.base != val {
			e.tintSrc = nil
			e.source = value
			e.base = val
			e.draftSig.Set(ui.NewSignal(val))
			e.bump()
		}
	}

	ui.Watch(value.Get, func(next, _ float64) {
		syncDraft(next)
	})

	userChange := o.OnChange
	userCommit := o.OnCommit
	userCancel := o.OnCancel

	o.OnChange = func() {
		e.activeDragDraft = e.draftSig.Peek()
		if userChange != nil {
			userChange()
		}
	}
	o.OnCommit = func() {
		d := e.draftSig.Peek()
		e.activeDragDraft = nil
		if d == nil || e.source != value || value.Peek() != e.base {
			return
		}
		dv := d.Peek()
		e.base = dv
		value.Set(dv)
		e.bump()
		if userCommit != nil {
			userCommit()
		}
	}

	if userCancel != nil {
		o.OnCancel = func() {
			dragDraft := e.activeDragDraft
			e.activeDragDraft = nil
			curDraft := e.draftSig.Peek()
			if curDraft == nil || e.source != value || value.Peek() != e.base {
				return
			}
			if dragDraft != nil && dragDraft != curDraft {
				return
			}
			userCancel()
		}
	}

	host := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
	host.Children(func() {
		ui.DynamicOn(e.draftSig.Get, func(draft *ui.Signal[float64]) {
			slider.ElasticSlider(draft, lo, hi, o)
		})
	})
	return host
}
