package recorder

import (
	"fmt"
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	inPlaceTransition  = theme.DurationNormal
	inPlacePulsePeriod = 1500 * time.Millisecond
)

type inPlaceAction uint8

const (
	inPlaceNoAction inPlaceAction = iota
	inPlaceStart
	inPlaceConfirm
)

type inPlaceStateKey struct{}

type inPlaceState struct {
	phase         Phase
	phaseSet      bool
	fromPhase     Phase
	transitionAt  time.Time
	transitioning bool
	recordingAt   time.Time
	processingAt  time.Time
	rendered      inPlaceAction
	pressed       inPlaceAction
	rejectRelease bool
	hovered       bool
	suppressTip   bool
	lateDisabled  bool
}

// handleInput remembers the action presented at pointer-down and consumes
// key auto-repeat on Enter/Space so holding a key never crosses phases.
func (s *inPlaceState) handleInput(ev ui.InputEvent) bool {
	if ev.Kind == ui.InputKeyDown && ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
		if ev.Repeat {
			return true
		}
		s.rejectRelease = false
		return false
	}
	if ev.Button == 0 {
		switch ev.Kind {
		case ui.InputPointerDown:
			s.pressed = s.rendered
			s.rejectRelease = false
		case ui.InputPointerUp:
			s.rejectRelease = !ev.Canceled && (s.pressed == inPlaceNoAction || s.pressed != s.rendered)
			s.pressed = inPlaceNoAction
		}
	}
	return false
}

func (s *inPlaceState) allowClick(b ui.Element, action inPlaceAction) bool {
	if s.pressed != action {
		s.pressed = inPlaceNoAction
	}
	allow := action != inPlaceNoAction && action == s.rendered
	if s.rejectRelease {
		if _, held := b.PressedButton(); !held {
			allow = false
			s.rejectRelease = false
		}
	}
	s.rendered = action
	return allow
}

func clampSample(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// recentInPlaceSamples distinguishes omitted samples (supplied=false, simulated
// vocal cadence) from host-supplied samples (supplied=true, strictly driven by
// the newest sanitized amplitudes, settling to a quiet baseline on silence).
func recentInPlaceSamples(samples []float32) (bins [4]float32, energy float32, supplied bool) {
	if len(samples) == 0 {
		return bins, 0, false
	}
	var sum float32
	for i := range bins {
		idx := len(samples) - len(bins) + i
		if idx < 0 {
			idx = 0
		}
		v := clampSample(samples[idx])
		bins[i] = v
		sum += v
	}
	return bins, sum / float32(len(bins)), true
}

func inPlaceRecorder(c *ui.Context, o Options, phase Phase, metrics recorderMetrics, reduced, paused bool) ui.Element {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	active := phase != Idle
	seconds := int64(max(0, o.Elapsed) / time.Second)
	reading := fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
	sampleBins, sampleEnergy, samplesSupplied := recentInPlaceSamples(o.Samples)

	root := ui.Row(c).Size(metrics.slot, metrics.slot).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).
		Label(recorderLabel(c, o.Label, "recorderLabel")).
		Disabled(o.Disabled).Busy(phase == Processing)
	watch := paintutil.BindDisabledWatch(c, root)
	if active {
		root.Value(reading)
	}

	tok := theme.TokensOf(c)
	root.Children(func() {
		label, tip := inPlaceLabels(c, o, phase, reading)
		action := inPlaceNoAction
		if !o.Disabled {
			switch phase {
			case Idle:
				if o.OnStart != nil {
					action = inPlaceStart
				}
			case Recording:
				if o.OnConfirm != nil {
					action = inPlaceConfirm
				}
			}
		}
		nativeDisabled := o.Disabled || (phase == Idle && o.OnStart == nil)
		interactive := !nativeDisabled && action != inPlaceNoAction

		c.Key("inplace-action")
		b := button.StyleButton(c, ui.ButtonBase(c), button.Style{
			Variant:      button.Quiet,
			Size:         metrics.buttonSize,
			IconOnly:     true,
			Disabled:     nativeDisabled,
			ReduceMotion: reduced || !interactive,
		}).Size(metrics.slot, metrics.slot).Radius(metrics.slot / 2).Padding(0).Center().
			Label(label).Description(tip).
			Busy(phase == Processing).DimDisabled(false)
		tok.ConfigureFocusRing(b, false)
		if active {
			b.Value(reading)
		}

		s := ui.Local(b, inPlaceStateKey{}, func() inPlaceState { return inPlaceState{} })
		root.Draw(func(*ui.Painter, ui.Rect) { watch.Sample(c, &s.lateDisabled) })

		// Respect ancestor Disabled(true) containers in addition to o.Disabled.
		effectiveDisabled := o.Disabled || b.IsDisabled() || s.lateDisabled
		controlDisabled := o.Disabled || root.IsDisabled() || s.lateDisabled
		if controlDisabled {
			action = inPlaceNoAction
			interactive = false
		}
		if !effectiveDisabled && action == inPlaceNoAction {
			// Keep focus on the button during Processing (or confirm-less Recording)
			// so Escape continues to cancel and assistive tech sees it as unavailable.
			b.AccessDisabled(true).Scale(1, 1)
		}

		animPaused := paused || effectiveDisabled
		phaseChanged := s.phaseSet && phase != s.phase
		if !s.phaseSet {
			s.fromPhase = phase
			s.rendered = action
			s.phaseSet = true
			if phase == Recording {
				s.recordingAt = c.Now()
			} else if phase == Processing {
				s.processingAt = c.Now()
			}
		} else if phaseChanged {
			if phase == Recording {
				s.recordingAt = c.Now()
			} else if phase == Processing {
				s.processingAt = c.Now()
			}
			if reduced || animPaused {
				s.fromPhase = phase
				s.transitioning = false
			} else {
				s.fromPhase = s.phase
				s.transitionAt = c.Now()
				s.transitioning = true
			}
		} else if reduced || animPaused {
			s.fromPhase = phase
			s.transitioning = false
		}

		// Suppress the visual tooltip when the phase changes under a stationary pointer;
		// restore it after the pointer leaves and returns. Accessible description remains.
		if phaseChanged && s.hovered {
			s.suppressTip = true
		}
		_, _, over := b.PointerPosition()
		if !phaseChanged && b.Bounds().W > 0 && !over {
			s.suppressTip = false
		}
		if !s.suppressTip {
			b.Tooltip(tip)
		}
		if b.Bounds().W > 0 {
			s.hovered = over
		}

		if active && !controlDisabled && o.OnCancel != nil {
			b.OnShortcut(0, ui.KeyEscape, func() {
				if !c.ShortcutRepeated() {
					o.OnCancel()
				}
			})
		}

		hovered := interactive && b.Hovered()
		pressed := interactive && b.Pressed()
		focused := !effectiveDisabled && b.Focused()
		bg, edge, ink := inPlaceFaceColors(tok, o.Appearance, phase, effectiveDisabled, hovered, pressed, focused)
		b.Background(bg).Border(theme.BorderWidthBase, edge).TextColor(ink)

		// Paint a restrained inner acoustic breath strictly inside the fixed circle.
		if phase == Recording && !effectiveDisabled && !reduced {
			blueMark := tok.Accent.Blue.Mark
			black := tok.Mode == theme.AppearanceBlack
			started := s.recordingAt
			snapEnergy := sampleEnergy
			snapSupplied := samplesSupplied
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				if !rectVisible(p, r) {
					return
				}
				ring := ui.Rect{X: r.X + 1.0, Y: r.Y + 1.0, W: r.W - 2, H: r.H - 2}
				if ring.W <= 0 || ring.H <= 0 {
					return
				}
				pulse := float32(.5)
				if !animPaused && !watch.Disabled(c) {
					elapsed := max(0, p.Now().Sub(started))
					rad := float64(elapsed%inPlacePulsePeriod) / float64(inPlacePulsePeriod) * 2 * math.Pi
					pulse = float32(0.5 - 0.5*math.Cos(rad))
					motion.RequestFrame(p, ambientPace)
				}
				if snapSupplied {
					pulse = 0.55*pulse + 0.45*snapEnergy
				}
				minA, maxA := float32(.04), float32(.22)
				if black {
					minA, maxA = .08, .32
				}
				alpha := minA + (maxA-minA)*pulse
				p.Stroke(ring, blueMark.Alpha(alpha), ring.H/2, 2.0)
			})
		}

		inPlaceGlyphs(
			c, b, tok, phase, s.fromPhase, s.transitioning, s.transitionAt,
			ink, effectiveDisabled, reduced, animPaused, watch,
			s.recordingAt, s.processingAt, sampleBins, samplesSupplied, metrics,
		)

		var cb func()
		switch action {
		case inPlaceStart:
			cb = o.OnStart
		case inPlaceConfirm:
			cb = o.OnConfirm
		}
		b.HandleInput(s.handleInput)
		allow := s.allowClick(b, action)
		if cb != nil && (allow || !b.Clicked()) {
			b.OnClick(cb)
		}
		s.phase = phase
	})

	return root
}

func inPlaceLabels(c *ui.Context, o Options, phase Phase, reading string) (label, tip string) {
	switch phase {
	case Recording:
		label = recorderLabel(c, o.ConfirmLabel, "recorderConfirm")
		if o.OnCancel != nil {
			tip = i18n.Text(c, "recorderInPlaceRecordingHint", map[string]any{
				"label":   label,
				"elapsed": reading,
			})
		} else {
			tip = i18n.Text(c, "recorderInPlaceRecordingNoCancelHint", map[string]any{
				"label":   label,
				"elapsed": reading,
			})
		}
	case Processing:
		label = recorderLabel(c, o.BusyLabel, "recorderBusy")
		if o.OnCancel != nil {
			tip = i18n.Text(c, "recorderInPlaceBusyCancelHint", map[string]any{
				"label": label,
			})
		} else {
			tip = label
		}
	default:
		label = recorderLabel(c, o.StartLabel, "recorderStart")
		tip = label
	}
	return label, tip
}
