package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	draft   *ui.Signal[float64]
	ver     *ui.Signal[uint64]
	remount *ui.Signal[uint64]
	gen     uint64
	dirty   bool
	held    bool

	source   *ui.Signal[float64]
	base     float64
	tintSrc  *ui.Signal[theme.Tint]
	tintBase theme.Tint
	tintRef  float64
	tintInit bool

	activeDraft *ui.Signal[float64]
}

func (s *SliderEdit) ensureSignals() {
	if s.draft == nil {
		s.draft = ui.NewSignal(0.0).OwnedWrite()
	}
	if s.ver == nil {
		s.ver = ui.NewSignal[uint64](0).OwnedWrite()
	}
	if s.remount == nil {
		s.remount = ui.NewSignal[uint64](0).OwnedWrite()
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
	return s.draft.Get()
}

// Preview returns the current reactive preview for value, falling back to
// value when the caller has replaced the committed value.
func (s *SliderEdit) Preview(value float64) float64 {
	if s == nil {
		return value
	}
	s.ensureSignals()
	_ = s.ver.Get()
	if s.source != nil && s.base == value {
		return s.draft.Get()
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
	if s.tintSrc != nil && s.tintBase == tint {
		if dv := s.draft.Get(); dv != s.base {
			return theme.TintPercent(float32(dv))
		}
	}
	return tint
}

// ResetDraft cancels any active drag preview and restores the draft to the last
// committed value without mutating the caller's signal.
func (s *SliderEdit) ResetDraft() {
	if s == nil {
		return
	}
	if !s.held && !s.dirty {
		return
	}
	s.gen++
	s.held, s.dirty = false, false
	s.draft.Set(s.base)
	s.remount.Set(s.gen)
	s.bump()
}

func (e *SliderEdit) applyExternalDraft(val float64) {
	e.base = val
	e.draft.Set(val)
	if e.dirty || e.held {
		e.gen++
		e.dirty = false
		e.remount.Set(e.gen)
	} else if e.activeDraft != nil {
		e.activeDraft.Set(val)
	}
	e.bump()
}

func (e *SliderEdit) mountSlider(
	lo, hi float64,
	handoff *mount.HandoffOnRemoval,
	o slider.ElasticSliderOptions,
	onCommit func(dv float64),
	canSettle func() bool,
) {
	userChange := o.OnChange
	userCommit := o.OnCommit
	userCancel := o.OnCancel

	mount.KeyedUint64(e.remount.Get, func(mountGen uint64) {
		if e.activeDraft != nil && (e.dirty || e.draft.Peek() != e.base) {
			e.dirty = false
			e.draft.Set(e.base)
			e.bump()
		}
		sliderDraft := ui.NewSignal(e.draft.Peek())
		e.activeDraft = sliderDraft
		ui.OnCleanup(func() {
			if e.activeDraft == sliderDraft {
				e.held = false
				e.activeDraft = nil
			}
		})

		isActive := func() bool {
			return e.activeDraft == sliderDraft && mountGen == e.gen
		}

		instOpts := o
		instOpts.OnChange = func() {
			if !isActive() {
				return
			}
			dv := sliderDraft.Peek()
			e.dirty = dv != e.base
			e.draft.Set(dv)
			if userChange != nil {
				userChange()
			}
		}
		instOpts.OnCommit = func() {
			if !isActive() || !canSettle() {
				return
			}
			dv := sliderDraft.Peek()
			e.dirty = false
			onCommit(dv)
			if userCommit != nil {
				userCommit()
			}
		}
		instOpts.OnCancel = func() {
			if !isActive() || !canSettle() {
				return
			}
			e.dirty = false
			e.draft.Set(e.base)
			e.bump()
			if userCancel != nil {
				userCancel()
			}
		}
		el := slider.ElasticSlider(sliderDraft, lo, hi, instOpts)
		if handoff != nil {
			handoff.Bind(el)
		}
		mount.ObserveInput(el, func(ev ui.InputEvent) {
			if !isActive() || ev.Button != 0 {
				return
			}
			switch ev.Kind {
			case ui.InputPointerDown:
				e.held = true
			case ui.InputPointerUp:
				e.held = false
			}
		})
	})
}

// ElasticSlider builds a slider that writes to value only when the edit
// commits. OnChange observes live edits through Preview, and OnCommit runs
// after value has been updated. A changed value supersedes the preview.
// Call ResetDraft for resets that may write the same committed value.
// The returned element is the container. Set the slider label through o.Label.
func (e *SliderEdit) ElasticSlider(value *ui.Signal[float64], lo, hi float64, o slider.ElasticSliderOptions) ui.Element {
	if e == nil || value == nil {
		return ui.Element{}
	}
	e.ensureSignals()

	syncDraft := func(val float64) {
		if e.source != value || e.base != val {
			e.tintSrc = nil
			e.source = value
			e.applyExternalDraft(val)
		}
	}

	readers.Watch(func() bool {
		_ = value.Get()
		return false
	}, func() {
		syncDraft(value.Peek())
	})

	host := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
	host.Children(func() {
		e.mountSlider(lo, hi, nil, o, func(dv float64) {
			e.base = dv
			e.draft.Set(dv)
			value.Set(dv)
			e.bump()
		}, func() bool {
			return e.source == value && value.Peek() == e.base
		})
	})
	return host
}
