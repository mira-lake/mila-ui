package recorder

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	inPlaceTransition  = 150 * time.Millisecond
	inPlacePulsePeriod = 1400 * time.Millisecond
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
	recordingAt   time.Time
	processingAt  time.Time
	rendered      inPlaceAction
	pressed       inPlaceAction
	rejectRelease bool
	hovered       bool
	suppressTip   bool
}

// handleInput remembers the action presented at pointer-down and consumes
// key auto-repeat on Enter/Space so holding a key never crosses phases.
func (s *inPlaceState) handleInput(ev ui.InputEvent) bool {
	if ev.Kind == ui.InputKeyDown {
		return ev.Repeat && ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace)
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

func (s *inPlaceState) clicked(b ui.Element, action inPlaceAction) bool {
	if s.pressed != action {
		s.pressed = inPlaceNoAction
	}
	clicked := b.Clicked()
	if s.rejectRelease {
		if _, held := b.PressedButton(); !held {
			clicked = false
			s.rejectRelease = false
		}
	}
	sameAction := action == s.rendered
	s.rendered = action
	return clicked && sameAction
}

func inPlaceRecorder(c *ui.Context, o Options, phase Phase, metrics recorderMetrics, reduced, paused bool) ui.Element {
	active := phase != Idle
	seconds := int64(max(0, o.Elapsed) / time.Second)
	reading := fmt.Sprintf("%d:%02d", seconds/60, seconds%60)

	root := ui.Row(c).Size(metrics.slot, metrics.slot).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).
		Label(recorderLabel(c, o.Label, "recorderLabel")).
		Disabled(o.Disabled).Busy(phase == Processing)
	if active {
		root.Value(reading)
	}

	tok := theme.TokensFor(c.Theme())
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
		if !nativeDisabled && action == inPlaceNoAction {
			// Keep focus on the button during Processing (or confirm-less Recording)
			// so Escape continues to cancel and assistive tech sees it as unavailable.
			b.AccessDisabled(true).Scale(1, 1)
		}

		s := ui.Local(b, inPlaceStateKey{}, func() inPlaceState { return inPlaceState{} })
		phaseChanged := s.phaseSet && phase != s.phase
		if !s.phaseSet || phaseChanged {
			if phase == Recording {
				s.recordingAt = c.Now()
			} else if phase == Processing {
				s.processingAt = c.Now()
			}
			s.phaseSet = true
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

		if active && !o.Disabled && o.OnCancel != nil {
			b.OnShortcut(0, ui.KeyEscape, func() {
				if !c.ShortcutRepeated() {
					o.OnCancel()
				}
			})
		}

		hovered := interactive && b.Hovered()
		pressed := interactive && b.Pressed()
		focused := !nativeDisabled && b.Focused()
		bg, edge, ink := inPlaceFaceColors(tok, o.Appearance, phase, o.Disabled || nativeDisabled, hovered, pressed, focused)
		b.Background(bg).Border(theme.BorderWidthBase, edge).TextColor(ink)

		// Paint the subtle live recording breath strictly inside the fixed circle.
		if phase == Recording && !o.Disabled {
			dangerMark := tok.Status.Danger.Mark
			dangerBorder := tok.Status.Danger.Border
			black := tok.Mode == theme.AppearanceBlack
			started := s.recordingAt
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				if !rectVisible(p, r) {
					return
				}
				ring := ui.Rect{X: r.X + 1.5, Y: r.Y + 1.5, W: r.W - 3, H: r.H - 3}
				if ring.W <= 0 || ring.H <= 0 {
					return
				}
				if reduced {
					p.Stroke(ring, dangerBorder, ring.H/2, 1)
					return
				}
				pulse := float32(.5)
				if !paused {
					elapsed := max(0, p.Now().Sub(started))
					rad := float64(elapsed%inPlacePulsePeriod) / float64(inPlacePulsePeriod) * 2 * math.Pi
					pulse = float32(0.5 - 0.5*math.Cos(rad))
					p.AnimationFrameRate(30)
				}
				minA, maxA := float32(.08), float32(.38)
				if black {
					minA, maxA = .12, .48
				}
				alpha := minA + (maxA-minA)*pulse
				p.Stroke(ring, dangerMark.Alpha(alpha), ring.H/2, 1.5)
			})
		}

		inPlaceGlyphs(c, b, tok, phase, ink, reduced, paused || o.Disabled, s.processingAt, metrics)

		b.HandleInput(s.handleInput)
		if s.clicked(b, action) {
			switch action {
			case inPlaceStart:
				o.OnStart()
			case inPlaceConfirm:
				o.OnConfirm()
			}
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

func inPlaceFaceColors(tok theme.Tokens, appearance Appearance, phase Phase, disabled, hovered, pressed, focused bool) (bg, edge, ink ui.Color) {
	black := tok.Mode == theme.AppearanceBlack
	switch phase {
	case Recording:
		if disabled {
			return tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
		}
		danger := tok.Status.Danger
		bg = danger.Surface
		if pressed {
			bg = danger.SurfacePressed
		} else if hovered {
			bg = danger.SurfaceHover
		}
		edge = danger.Border
		if tok.HighContrast || hovered || pressed {
			edge = danger.Mark
		}
		return bg, edge, danger.Text

	case Processing:
		if disabled {
			return tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
		}
		if black {
			return tok.Surface.Canvas, tok.Border.Control, tok.Text.Primary
		}
		return tok.Surface.Subtle, tok.Border.Control, tok.Text.Primary

	default:
		switch appearance {
		case Quiet:
			if disabled {
				return ui.Transparent, ui.Transparent, tok.Disabled.Icon
			}
			ink = tok.Text.Secondary
			if hovered || pressed || focused {
				ink = tok.Text.Primary
			}
			if black {
				switch {
				case pressed:
					return tok.Surface.Canvas, tok.Action.GhostBorderPressed, ink
				case hovered:
					return tok.Surface.Canvas, tok.Border.Strong, ink
				default:
					return ui.Transparent, ui.Transparent, ink
				}
			}
			switch {
			case pressed:
				return tok.Action.GhostPressed, ui.Transparent, ink
			case hovered:
				return tok.Action.GhostHover, ui.Transparent, ink
			default:
				return ui.Transparent, ui.Transparent, ink
			}

		case Soft:
			if disabled {
				edge = ui.Transparent
				if black {
					edge = tok.Disabled.Border
				}
				return tok.Disabled.Surface, edge, tok.Disabled.Icon
			}
			if black {
				switch {
				case pressed:
					return tok.Surface.Canvas, tok.Action.GhostBorderPressed, tok.Text.Primary
				case hovered:
					return tok.Surface.Canvas, tok.Border.Strong, tok.Text.Primary
				default:
					return tok.Surface.Canvas, tok.Border.Subtle, tok.Text.Primary
				}
			}
			switch {
			case pressed:
				return tok.Surface.Pressed, ui.Transparent, tok.Text.Primary
			case hovered:
				return tok.Surface.Hover, ui.Transparent, tok.Text.Primary
			default:
				return tok.Surface.Subtle, ui.Transparent, tok.Text.Primary
			}

		default: // Outline
			if disabled {
				return tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
			}
			if black {
				switch {
				case pressed:
					return tok.Surface.Canvas, tok.Action.SecondaryBorderPressed, tok.Text.Primary
				case hovered:
					return tok.Surface.Canvas, tok.Action.SecondaryBorderHover, tok.Text.Primary
				default:
					return tok.Surface.Canvas, tok.Border.Control, tok.Text.Primary
				}
			}
			switch {
			case pressed:
				return tok.Action.SecondaryPressed, tok.Action.SecondaryBorderPressed, tok.Text.Primary
			case hovered:
				return tok.Action.SecondaryHover, tok.Action.SecondaryBorderHover, tok.Text.Primary
			default:
				edge = tok.Border.Subtle
				if tok.HighContrast {
					edge = tok.Border.Control
				}
				return tok.Surface.Base, edge, tok.Text.Primary
			}
		}
	}
}

func inPlaceGlyphs(c *ui.Context, b ui.Element, tok theme.Tokens, phase Phase, ink ui.Color, reduced, paused bool, processingAt time.Time, metrics recorderMetrics) {
	micTarget, checkTarget, busyTarget := float32(0), float32(0), float32(0)
	switch phase {
	case Recording:
		checkTarget = 1
	case Processing:
		busyTarget = 1
	default:
		micTarget = 1
	}

	var micAlpha, checkAlpha, busyAlpha float32
	if reduced {
		b.Jump("recorder-inplace-mic", micTarget)
		b.Jump("recorder-inplace-check", checkTarget)
		b.Jump("recorder-inplace-busy", busyTarget)
		micAlpha, checkAlpha, busyAlpha = micTarget, checkTarget, busyTarget
	} else {
		anim := ui.Animation{Duration: inPlaceTransition, NonMotion: true}
		micAlpha = b.AnimateTo("recorder-inplace-mic", micTarget, anim)
		checkAlpha = b.AnimateTo("recorder-inplace-check", checkTarget, anim)
		busyAlpha = b.AnimateTo("recorder-inplace-busy", busyTarget, anim)
	}

	inset := (metrics.glyphBox - metrics.iconSize) / 2
	b.Children(func() {
		c.Key("inplace-glyph")
		ui.Box(c).Size(metrics.glyphBox, metrics.glyphBox).Shrink(0).AccessHidden(true).Children(func() {
			if micAlpha > .01 || micTarget > 0 {
				scale := .88 + .12*micAlpha
				if reduced {
					scale = 1
				}
				ui.Icon(c, icons.Mic()).Absolute().Top(inset).Left(inset).
					Size(metrics.iconSize, metrics.iconSize).
					TextColor(ink).Opacity(micAlpha).Scale(scale, scale)
			}
			if checkAlpha > .01 || checkTarget > 0 {
				scale := .86 + .14*checkAlpha
				if reduced {
					scale = 1
				}
				ui.Icon(c, icons.Check()).Absolute().Top(inset).Left(inset).
					Size(metrics.iconSize, metrics.iconSize).
					TextColor(ink).Opacity(checkAlpha).Scale(scale, scale)
			}
			if busyAlpha > .01 || busyTarget > 0 {
				ui.Box(c).Absolute().Top(0).Left(0).Size(metrics.glyphBox, metrics.glyphBox).
					Opacity(busyAlpha).Draw(func(p *ui.Painter, r ui.Rect) {
					drawProcessingRing(p, r, ink, tok.Progress.Track, reduced, paused, processingAt, metrics)
				})
			}
		})
	})
}
