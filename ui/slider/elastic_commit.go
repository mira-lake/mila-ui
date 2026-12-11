package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
)

type elasticCommit struct {
	core     slidercore.ElasticCommit
	value    *float64
	onCancel func()
	services ui.Services
}

// Close discards an unfinished preview while preserving external value edits.
func (s *elasticCommit) Close() error {
	if s.value == nil {
		s.core.Clear()
		s.onCancel = nil
		return nil
	}
	cancel := s.onCancel
	restore, changed := s.core.Abort(*s.value)
	if changed {
		*s.value = restore
	}
	s.value = nil
	s.onCancel = nil
	if changed {
		s.services.Invalidate()
		if cancel != nil {
			cancel()
		}
	}
	return nil
}

func bindElasticCommit(c *ui.Context, scope, control ui.Element, value *float64, pressed, cut bool, o ElasticSliderOptions) {
	edit := ui.Local(scope, "elastic-commit", func() elasticCommit {
		return elasticCommit{services: c.Services()}
	})
	if o.OnCommit == nil {
		// The binding resumes live-only edits. Retire the pending commit so
		// reinstalling a callback can only observe subsequent gestures.
		edit.core.Clear()
		edit.value = nil
		edit.onCancel = nil
		control.OnChange(o.OnChange)
		return
	}
	if edit.value != nil && edit.value == value {
		edit.onCancel = o.OnCancel
	}
	if cut || control.PressCanceled() || edit.value != nil && edit.value != value {
		edit.Close()
	}
	if !pressed && edit.value != nil {
		shouldCommit := edit.core.Release(*value)
		edit.value = nil
		edit.onCancel = nil
		if shouldCommit {
			// Deliver after bound input and view construction, like a native
			// change action. The separate scope preserves the slider's notice.
			scope.SetChanged().OnChange(o.OnCommit)
		}
	}
	control.ObserveInput(func(ev ui.InputEvent) {
		// The native binding can process the initial step before the
		// next build. Record its starting value before that input.
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
			edit.core.Begin(*value)
			edit.value, edit.onCancel = value, o.OnCancel
		}
	}).OnChange(func() {
		if edit.value != nil {
			edit.core.Preview(*value)
			edit.onCancel = o.OnCancel
		}
		if o.OnChange != nil {
			o.OnChange()
		}
		if !pressed && !cut {
			o.OnCommit()
		}
	})
}
