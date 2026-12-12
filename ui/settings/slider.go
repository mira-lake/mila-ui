package settings

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

type sliderSourceSnap struct {
	sig *ui.Signal[float64]
	val float64
}

// ElasticSlider builds a slider that writes to value only when the edit
// commits. OnChange observes live edits through Preview, and OnCommit runs
// after value has been updated. Apply resets directly to value.
func (s *SliderEdit) ElasticSlider(value *ui.Signal[float64], lo, hi float64, o slider.ElasticSliderOptions) ui.Element {
	if s == nil || (value == nil && o.ValueFunc == nil) {
		return ui.Element{}
	}
	s.ensureSignals()

	userValueFunc := o.ValueFunc
	activeSource := ui.NewMemo(func() *ui.Signal[float64] {
		if userValueFunc != nil {
			return userValueFunc()
		}
		return value
	})

	syncDraft := func(snap sliderSourceSnap) {
		if snap.sig == nil {
			if s.source != nil {
				s.source = nil
				s.tintSrc = nil
				s.base = 0
				s.draftSig.Set(ui.NewSignal(0.0))
				s.bump()
			}
			return
		}
		if s.source != snap.sig || s.base != snap.val {
			s.tintSrc = nil
			s.source = snap.sig
			s.base = snap.val
			s.draftSig.Set(ui.NewSignal(snap.val))
			s.bump()
		}
	}

	readers.WatchSnapshot(func() sliderSourceSnap {
		sig := activeSource.Get()
		if sig == nil {
			return sliderSourceSnap{}
		}
		return sliderSourceSnap{sig: sig, val: sig.Get()}
	}, func(next, _ sliderSourceSnap) {
		syncDraft(next)
	})

	userChange := o.OnChange
	userCommit := o.OnCommit
	userCommitFunc := o.OnCommitFunc
	userCancel := o.OnCancel
	userCancelFunc := o.OnCancelFunc

	o.ValueFunc = s.draftSig.Get
	o.OnChange = func() {
		s.activeDragDraft = s.draftSig.Peek()
		if userChange != nil {
			userChange()
		}
	}
	o.OnCommitFunc = nil
	o.OnCommit = func() {
		sig := activeSource.Peek()
		d := s.draftSig.Peek()
		s.activeDragDraft = nil
		if sig == nil || d == nil || s.source != sig || sig.Peek() != s.base {
			return
		}
		dv := d.Peek()
		s.base = dv
		sig.Set(dv)
		s.bump()
		cb := userCommit
		if userCommitFunc != nil {
			cb = userCommitFunc()
		}
		if cb != nil {
			cb()
		}
	}

	if userCancel != nil || userCancelFunc != nil {
		o.OnCancelFunc = nil
		o.OnCancel = func() {
			dragDraft := s.activeDragDraft
			s.activeDragDraft = nil
			sig := activeSource.Peek()
			curDraft := s.draftSig.Peek()
			if sig == nil || curDraft == nil || s.source != sig || sig.Peek() != s.base {
				return
			}
			if dragDraft != nil && dragDraft != curDraft {
				return
			}
			cb := userCancel
			if userCancelFunc != nil {
				cb = userCancelFunc()
			}
			if cb != nil {
				cb()
			}
		}
	}

	return slider.ElasticSlider(s.draftSig.Peek(), lo, hi, o)
}
