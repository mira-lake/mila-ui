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
	inPlaceTransition  = 180 * time.Millisecond
	inPlacePulsePeriod = 1500 * time.Millisecond
)

type inPlaceAction uint8

const (
	inPlaceNoAction inPlaceAction = iota
	inPlaceStart
	inPlaceConfirm
)

type inPlaceEqSpec struct {
	peak    float32
	staticH float32
	period  time.Duration
	phase   float64
	inner   bool
}

// The four bars use different peaks and periods. In reduced motion, staticH
// preserves their distinct heights without scheduling animation frames.
var inPlaceEqBars = [4]inPlaceEqSpec{
	{peak: 0.62, staticH: 0.44, period: 880 * time.Millisecond, phase: 0.42, inner: false},
	{peak: 1.00, staticH: 0.94, period: 660 * time.Millisecond, phase: 0.14, inner: true},
	{peak: 0.78, staticH: 0.66, period: 980 * time.Millisecond, phase: 0.67, inner: true},
	{peak: 0.90, staticH: 0.82, period: 760 * time.Millisecond, phase: 0.29, inner: false},
}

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
	active := phase != Idle
	seconds := int64(max(0, o.Elapsed) / time.Second)
	reading := fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
	sampleBins, sampleEnergy, samplesSupplied := recentInPlaceSamples(o.Samples)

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

		// Respect ancestor Disabled(true) containers in addition to o.Disabled.
		effectiveDisabled := o.Disabled || b.IsDisabled()
		controlDisabled := o.Disabled || (b.IsDisabled() && !nativeDisabled)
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
		s := ui.Local(b, inPlaceStateKey{}, func() inPlaceState { return inPlaceState{} })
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
				if !animPaused {
					elapsed := max(0, p.Now().Sub(started))
					rad := float64(elapsed%inPlacePulsePeriod) / float64(inPlacePulsePeriod) * 2 * math.Pi
					pulse = float32(0.5 - 0.5*math.Cos(rad))
					p.AnimationFrameRate(30)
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
			ink, effectiveDisabled, reduced, animPaused,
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

func inPlaceFaceColors(tok theme.Tokens, appearance Appearance, phase Phase, disabled, hovered, pressed, focused bool) (bg, edge, ink ui.Color) {
	black := tok.Mode == theme.AppearanceBlack
	switch phase {
	case Recording:
		if disabled {
			return tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
		}
		blue := tok.Accent.Blue
		bg = blue.Surface
		if pressed {
			bg = blue.SurfacePressed
		} else if hovered {
			bg = blue.SurfaceHover
		}
		edge = blue.Border
		if tok.HighContrast || hovered || pressed {
			edge = blue.Mark
		}
		ink = blue.Mark
		if tok.Mode != theme.AppearanceLight {
			ink = blue.Text
		}
		return bg, edge, ink

	case Processing:
		if disabled {
			return tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
		}
		ink = tok.Accent.Blue.Mark
		if black {
			return tok.Surface.Canvas, tok.Border.Control, ink
		}
		return tok.Surface.Subtle, tok.Border.Control, ink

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
			hoverEdge, pressEdge := ui.Transparent, ui.Transparent
			if black || tok.HighContrast {
				hoverEdge, pressEdge = tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
			}
			if black {
				switch {
				case pressed:
					return tok.Surface.Canvas, pressEdge, ink
				case hovered:
					return tok.Surface.Canvas, hoverEdge, ink
				default:
					return ui.Transparent, ui.Transparent, ink
				}
			}
			switch {
			case pressed:
				return tok.Action.GhostPressed, pressEdge, ink
			case hovered:
				return tok.Action.GhostHover, hoverEdge, ink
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

func inPlaceGlyphs(
	c *ui.Context,
	b ui.Element,
	tok theme.Tokens,
	phase, fromPhase Phase,
	transitioning bool,
	transitionAt time.Time,
	ink ui.Color,
	disabled, reduced, paused bool,
	recordingAt, processingAt time.Time,
	sampleBins [4]float32,
	samplesSupplied bool,
	metrics recorderMetrics,
) {
	barPrimary, barSecondary := tok.Accent.Blue.Text, tok.Accent.Blue.Mark
	if disabled {
		barPrimary, barSecondary = tok.Disabled.Icon, tok.Disabled.Icon
	}
	ringTrack := tok.Progress.Track

	b.Children(func() {
		c.Key("inplace-glyph")
		ui.Box(c).Size(metrics.glyphBox, metrics.glyphBox).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
			if !rectVisible(p, r) {
				return
			}
			drawPhase := func(target Phase, alpha float32) {
				if alpha <= .01 {
					return
				}
				switch target {
				case Recording:
					reveal := alpha
					if reduced {
						reveal = 1
					}
					drawInPlaceEqualizer(p, r, barPrimary, barSecondary, reveal, alpha, reduced, paused, recordingAt, sampleBins, samplesSupplied, metrics.size)
				case Processing:
					ringInk := ink
					track := ringTrack
					if alpha < .999 {
						ringInk = ringInk.Alpha(alpha)
						track = track.Alpha(alpha)
					}
					drawProcessingRing(p, r, ringInk, track, reduced, paused, processingAt, metrics)
				default:
					micInk := ink
					if alpha < .999 {
						micInk = micInk.Alpha(alpha)
					}
					size := metrics.iconSize
					if !reduced && alpha < .999 {
						size *= .84 + .16*alpha
					}
					iconRect := ui.Rect{
						X: r.X + (r.W-size)/2,
						Y: r.Y + (r.H-size)/2,
						W: size,
						H: size,
					}
					p.Icon(icons.Mic(), iconRect, micInk)
				}
			}

			if !transitioning || reduced || paused || fromPhase == phase {
				drawPhase(phase, 1)
				return
			}
			dt := max(0, p.Now().Sub(transitionAt))
			if dt >= inPlaceTransition {
				drawPhase(phase, 1)
				return
			}
			t := float32(dt) / float32(inPlaceTransition)
			inv := 1 - t
			eased := 1 - inv*inv*inv
			p.AnimationFrameRate(60)
			drawPhase(fromPhase, 1-eased)
			drawPhase(phase, eased)
		})
	})
}

func inPlaceEqualizerMetrics(size Size) (barW, gap, minH, maxH float32) {
	switch size {
	case SizeSmall:
		return 2.0, 2.0, 3.5, 13.0
	case SizeMedium:
		return 3.0, 2.0, 4.5, 16.5
	default:
		return 3.0, 3.0, 5.0, 18.0
	}
}

func drawInPlaceEqualizer(
	p *ui.Painter,
	r ui.Rect,
	barPrimary, barSecondary ui.Color,
	reveal, alpha float32,
	reduced, paused bool,
	started time.Time,
	sampleBins [4]float32,
	samplesSupplied bool,
	size Size,
) {
	if !rectVisible(p, r) {
		return
	}
	barW, gap, minH, maxH := inPlaceEqualizerMetrics(size)
	count := len(inPlaceEqBars)
	totalW := float32(count)*barW + float32(count-1)*gap
	startX := r.X + (r.W-totalW)/2
	midY := r.Y + r.H/2
	radius := barW / 2

	hasAudibleSample := false
	if samplesSupplied {
		for _, v := range sampleBins {
			if v > 0.001 {
				hasAudibleSample = true
				break
			}
		}
	}

	animated := !reduced && !paused && (!samplesSupplied || hasAudibleSample)
	var elapsed time.Duration
	if animated {
		elapsed = max(0, p.Now().Sub(started))
		p.AnimationFrameRate(60)
	}

	for i, spec := range inPlaceEqBars {
		var ratio float32
		if samplesSupplied {
			sample := sampleBins[i]
			if sample > 0.001 {
				base := spec.peak * (0.14 + 0.86*sample)
				if animated {
					sec := float64(elapsed) / float64(spec.period)
					w1 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec+spec.phase))
					w2 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec*1.87+spec.phase*1.73))
					shimmer := float32(0.88 + 0.12*(0.74*w1+0.26*w2))
					ratio = base * shimmer
				} else {
					ratio = base
				}
			}
		} else if animated {
			sec := float64(elapsed) / float64(spec.period)
			w1 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec+spec.phase))
			w2 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec*1.87+spec.phase*1.73))
			organic := float32(0.24 + 0.76*(0.74*w1+0.26*w2))
			ratio = spec.peak * organic
		} else {
			ratio = spec.staticH
		}

		// Scale height smoothly out of the vertical centerline during morph-in/out.
		targetH := minH + (maxH-minH)*ratio
		h := minH + (targetH-minH)*reveal
		x := startX + float32(i)*(barW+gap)
		bar := ui.Rect{X: x, Y: midY - h/2, W: barW, H: h}

		mixWeight := float32(0.18) + 0.52*ratio
		if spec.inner {
			mixWeight = float32(0.55) + 0.45*ratio
		}
		fill := barSecondary.Mix(barPrimary, mixWeight)
		if alpha < .999 {
			fill = fill.Alpha(alpha)
		}
		p.Fill(bar, fill, radius)
	}
}
