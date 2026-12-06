package slider

import "github.com/egoist/mygo/ui"

type elasticCommit struct {
	value       *float64
	start, last float64
	onCancel    func()
	services    ui.Services
}

// Close discards an unfinished preview while preserving external value edits.
func (s *elasticCommit) Close() error {
	if s.value == nil {
		s.onCancel = nil
		return nil
	}
	cancel := s.onCancel
	changed := *s.value == s.last && s.last != s.start
	if changed {
		*s.value = s.start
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
		edit.value = nil
		edit.onCancel = nil
		if edit.last != edit.start && *value == edit.last {
			// Deliver after bound input and view construction, like a native
			// change action. The separate scope preserves the slider's notice.
			scope.SetChanged().OnChange(o.OnCommit)
		}
	}
	control.ObserveInput(func(ev ui.InputEvent) {
		// The native binding can process the initial step before the
		// next build. Record its starting value before that input.
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
			edit.value, edit.start, edit.last, edit.onCancel = value, *value, *value, o.OnCancel
		}
	}).OnChange(func() {
		if edit.value != nil {
			edit.last = *value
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
