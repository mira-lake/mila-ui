package slider

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ReasoningLevel describes one discrete stop along a ReasoningSlider.
// Set Ultra on peak-tier stops (such as "ultra" or "max") to enable the
// blue-violet gradient track, ambient glow, and drifting particles.
type ReasoningLevel struct {
	ID         string
	Label      string
	ShortLabel string
	Ultra      bool
}

// ReasoningSpeed selects the speed-tier visual treatment on ReasoningSlider.
// Speed is independent of the selected reasoning effort level: Standard keeps
// the calm track fill, Fast streams 14 white particles right-to-left across
// the filled track, and Ultrafast accelerates into a hyper-speed cyan/plasma
// stream with subtle comet tails.
type ReasoningSpeed int

const (
	ReasoningSpeedStandard ReasoningSpeed = iota
	ReasoningSpeedFast
	ReasoningSpeedUltrafast
)

// ReasoningSliderOptions configures the 24-DIP capsule reasoning effort slider.
// Speed (or the legacy Fast boolean) is independent of the selected effort
// level: enabling Fast or Ultrafast animates the filled track without altering
// the selected stop. When Speed is ReasoningSpeedStandard and Fast is true,
// ReasoningSlider treats the effective speed as ReasoningSpeedFast.
type ReasoningSliderOptions struct {
	Label        string
	Fast         bool
	Speed        ReasoningSpeed
	Disabled     bool
	ReduceMotion bool
	OnChange     func(id string)
}

func (o ReasoningSliderOptions) effectiveSpeed() ReasoningSpeed {
	if o.Speed != ReasoningSpeedStandard {
		return o.Speed
	}
	if o.Fast {
		return ReasoningSpeedFast
	}
	return ReasoningSpeedStandard
}

// Unified vertical geometry contract shared by every reasoning bar
// (BasicReasoningSlider, ReasoningSlider, and any custom ExecutionPanel
// level renderer). Keeping these exact dimensions prevents vertical layout
// jumps when switching models inside ExecutionPanel.
const (
	ReasoningBarControlHeight float32 = 36
	ReasoningBarTrackHeight   float32 = 24
	ReasoningBarGap           float32 = 6
	ReasoningBarLabelHeight   float32 = 18
	ReasoningBarTotalHeight   float32 = ReasoningBarControlHeight + ReasoningBarGap + ReasoningBarLabelHeight
)

const (
	reasoningTrackHeight float32 = ReasoningBarTrackHeight
	reasoningInset       float32 = 16
	reasoningTrackMargin float32 = 2
	reasoningThumbRest   float32 = 28
	reasoningThumbDrag   float32 = 32
	reasoningTickSize    float32 = 4
)

var (
	reasoningSlideAnim = ui.Animation{Duration: theme.DurationSlow}
	reasoningThumbAnim = ui.Animation{Duration: theme.DurationNormal}
	reasoningFadeAnim  = ui.Animation{Duration: 220 * time.Millisecond}
)

// ReasoningSlider selects one discrete reasoning effort stop from levels using
// native SliderBase input, keyboard navigation (ArrowLeft/ArrowRight/Home/End),
// and accessibility semantics. Keep selected non-nil on host state and key the
// slider before calling. When len(levels) == 0, it renders nothing and returns
// a zero ui.Element. Unknown or empty *selected values render unfilled until
// the user picks a stop.
func ReasoningSlider(c *ui.Context, selected *string, levels []ReasoningLevel, o ReasoningSliderOptions) ui.Element {
	if selected == nil {
		panic("mila: ReasoningSlider requires a non-nil selected pointer")
	}
	// Consume the caller's key even with no stops so it cannot become
	// the identity of the next sibling.
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(ReasoningBarGap)
	if len(levels) == 0 {
		root.Hidden(true)
		return ui.Element{}
	}

	selection := bindReasoningSelection(selected, levels, o.OnChange)
	hasSelection := selection.index >= 0
	isUltra := hasSelection && levels[selection.index].Ultra

	var control ui.Element
	stream := ui.Local(root, "reasoning-stream", func() reasoningStreamState {
		return reasoningStreamState{}
	})
	root.Children(func() {
		e := selection.track(c, root, o.Label, o.Disabled, reasoningInset)
		control = e

		watch := paintutil.BindDisabledWatch(c, e)
		disabled := e.IsDisabled() || stream.disabled
		reduceMotion := motion.Reduced(c, o.ReduceMotion)
		reduced := reduceMotion || disabled
		still := reduced || c.WindowHidden() || !c.WindowActive()
		snap := still || !e.InView()
		focused := e.FocusVisible() && !disabled
		btn, held := e.PressedButton()
		dragging := held && btn == 0 && !disabled

		speed := o.effectiveSpeed()
		isUltrafast := speed == ReasoningSpeedUltrafast
		hasSpeed := speed != ReasoningSpeedStandard

		targetFrac := selection.fraction()
		targetThumb := reasoningThumbRest
		if dragging {
			targetThumb = reasoningThumbDrag
		}
		targetUltra := float32(0)
		if isUltra {
			targetUltra = 1
		}
		targetUltrafast := float32(0)
		if isUltrafast {
			targetUltrafast = 1
		}
		targetParticles := float32(0)
		if hasSelection && (isUltra || hasSpeed) && !disabled {
			targetParticles = 1
		}

		anim := func(key string, target float32, spec ui.Animation) float32 {
			if snap {
				return e.Jump(key, target)
			}
			return e.AnimateTo(key, target, spec)
		}
		frac := anim("reasoning-frac", targetFrac, reasoningSlideAnim)
		thumbSize := anim("reasoning-thumb", targetThumb, reasoningThumbAnim)
		ultraBlend := anim("reasoning-ultra", targetUltra, reasoningFadeAnim)
		ultrafastBlend := anim("reasoning-ultrafast", targetUltrafast, reasoningFadeAnim)
		particleAlpha := anim("reasoning-particles", targetParticles, reasoningFadeAnim)

		tok := theme.TokensOf(c)
		rtl := c.Direction() == ui.RightToLeft
		if !hasSpeed || !hasSelection || snap {
			stream.ticking = false
		}
		var pace motion.FramePace
		if !still && hasSelection && (isUltra || hasSpeed) {
			pace = motion.PaceOf(c, motion.CadenceAmbient)
		}
		nStops := len(levels)
		style := resolveReasoningTrackStyle(tok)

		e.Draw(func(p *ui.Painter, r ui.Rect) {
			paintDisabled, _ := watch.Sample(c, &stream.disabled)
			if c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
				stream.ticking = false
				return
			}
			trackFill, tickOnFill, thumb := style.blue.Fill, style.blue.OnFill, style.blue.OnFill
			tickFade := 1 - particleAlpha
			if paintDisabled {
				trackFill, tickOnFill, thumb = style.disabledIcon, style.disabledSurface, style.disabledSurface
				tickFade = 1
			}
			trackY := r.Y + (r.H-reasoningTrackHeight)/2
			trackRect := ui.Rect{
				X: r.X + reasoningTrackMargin,
				Y: trackY,
				W: max(reasoningTrackHeight, r.W-2*reasoningTrackMargin),
				H: reasoningTrackHeight,
			}
			trackRadius := reasoningTrackHeight / 2

			// 1. Recessed 24-DIP capsule track.
			p.Fill(trackRect, style.trackSurface, trackRadius)
			p.Stroke(trackRect, style.trackRim, trackRadius, 1)

			// 2. Inset center geometry (16 DIP from each edge so 28-32 DIP thumb + shadow never clip).
			inset := min(reasoningInset, r.W/2)
			centerLeft := r.X + inset
			centerSpan := max(0, r.W-2*inset)
			logicalFrac := frac
			if rtl {
				logicalFrac = 1 - frac
			}
			thumbCX := centerLeft + logicalFrac*centerSpan
			thumbCY := r.Y + r.H/2

			// 3. Filled track clipped cleanly inside the 24-DIP capsule.
			if hasSelection {
				var fillRect ui.Rect
				atFull := frac >= 0.995
				if rtl {
					leftEdge := thumbCX
					if atFull {
						leftEdge = r.X
					}
					fillRect = ui.Rect{X: leftEdge, Y: trackY, W: max(0, (r.X+r.W)-leftEdge), H: reasoningTrackHeight}
				} else {
					rightEdge := thumbCX
					if atFull {
						rightEdge = r.X + r.W
					}
					fillRect = ui.Rect{X: r.X, Y: trackY, W: max(0, rightEdge-r.X), H: reasoningTrackHeight}
				}
				if fillRect.W <= 0 {
					stream.ticking = false
				} else {
					p.Clip(trackRect, trackRadius, func() {
						p.Clip(fillRect, 0, func() {
							if !paintutil.VisibleOverlap(fillRect, p.Visible()) {
								stream.ticking = false
								return
							}
							effects := !reduceMotion && !paintDisabled
							active := effects && c.WindowActive()
							if active && (ultraBlend > 0.01 || particleAlpha > 0.01) {
								stream.advance(p.Now(), hasSpeed && particleAlpha > 0.01, ultrafastBlend)
							} else {
								stream.ticking = false
							}
							p.Fill(trackRect, trackFill, trackRadius)

							angle := float32(90)
							if rtl {
								angle = 270
							}

							if ultrafastBlend > 0.01 && !paintDisabled {
								paintReasoningGradient(p, trackRect, angle, .52, ultrafastBlend, style.tealStop, style.blue.Mark, style.blue.Fill)
							}

							if ultraBlend > 0.01 && !paintDisabled {
								startColor := style.blue.Fill
								if ultrafastBlend > 0.01 {
									startColor = style.tealStop
								}
								paintReasoningGradient(p, trackRect, angle, .64, ultraBlend, startColor, style.indigoStop, style.purpleStop)

								drift := float32(0)
								if effects {
									phase := paintutil.CyclePhase(stream.lastTick, 6*time.Second)
									drift = float32(math.Sin(phase * 2 * math.Pi))
								}
								glow := style.purple.Text
								if ultrafastBlend > 0.5 {
									glow = style.teal.Text
								}
								paintReasoningGlow(p, trackRect, rtl, 0.16+0.04*drift, -14, 42, 52, glow.Alpha(0.45*ultraBlend))
								paintReasoningGlow(p, trackRect, rtl, 0.66-0.05*drift, -10, 48, 46, style.indigo.Mark.Alpha(0.42*ultraBlend))
								paintReasoningGlow(p, trackRect, rtl, 0.88+0.03*drift, -6, 36, 40, style.purple.Mark.Alpha(0.38*ultraBlend))
							}

							if particleAlpha > 0.01 && effects {
								if active && (isUltra || hasSpeed) {
									motion.RequestFrame(p, pace)
								}
								stream.paintParticles(p, trackRect, fillRect, hasSpeed, rtl, particleAlpha, ultrafastBlend, style.blue.OnFill)
							}
						})
					})
				}
			}

			// 5. 4-DIP stop ticks sharing the exact 16-DIP inset range.
			tickR := reasoningTickSize / 2
			for i := range nStops {
				stopFrac := float32(0)
				if nStops == 1 {
					stopFrac = 1
				} else {
					stopFrac = float32(i) / float32(nStops-1)
				}
				visFrac := stopFrac
				if rtl {
					visFrac = 1 - stopFrac
				}
				tx := centerLeft + visFrac*centerSpan
				covered := hasSelection && stopFrac <= frac+0.001
				var tickColor ui.Color
				if covered {
					if tickFade <= 0.02 {
						continue
					}
					tickColor = tickOnFill.Alpha(tickFade)
				} else {
					if isUltra && !hasSpeed && !reduceMotion && !paintDisabled {
						if tickFade <= 0.02 {
							continue
						}
						tickColor = theme.ScaleAlpha(style.controlBorder, tickFade)
					} else {
						tickColor = style.controlBorder
					}
				}
				dot := ui.Rect{X: tx - tickR, Y: thumbCY - tickR, W: reasoningTickSize, H: reasoningTickSize}
				p.Fill(dot, tickColor, tickR)
			}

			// 6. White circular thumb (28 DIP resting -> 32 DIP pressed/dragging).
			if hasSelection {
				half := thumbSize / 2
				thumbRect := ui.Rect{
					X: thumbCX - half,
					Y: thumbCY - half,
					W: thumbSize,
					H: thumbSize,
				}
				style.shadow.Paint(p, thumbRect, half)
				p.Fill(thumbRect, thumb, half)
				p.Stroke(thumbRect, style.controlBorder, half, 0.75)

				if focused && !paintDisabled {
					paintSliderFocus(p, thumbRect, half, style.focus)
				}
			} else if focused && !paintDisabled {
				paintSliderFocus(p, trackRect, trackRadius, style.focus)
			}
		})

		// 7. Adaptive clickable stop labels / compact active readout below the track.
		renderReasoningLabels(c, reasoningLabelStyle{
			key:         "reasoning-slider-labels",
			inset:       reasoningInset,
			edgePull:    12,
			ultraAccent: true,
		}, selection, e.LayoutBounds().W, disabled, tok)
	})
	return control
}

type reasoningTrackStyle struct {
	trackSurface    ui.Color
	trackRim        ui.Color
	controlBorder   ui.Color
	disabledIcon    ui.Color
	disabledSurface ui.Color
	teal            theme.Tone
	blue            theme.Tone
	indigo          theme.Tone
	purple          theme.Tone
	tealStop        ui.Color
	indigoStop      ui.Color
	purpleStop      ui.Color
	shadow          theme.ShadowSpec
	focus           theme.FocusTokens
}

func resolveReasoningTrackStyle(tok theme.Tokens) reasoningTrackStyle {
	trackRim := tok.Border.Subtle
	if tok.HighContrast || tok.Mode == theme.AppearanceBlack {
		trackRim = tok.Border.Control
	}
	teal, blue := tok.Accent.Teal, tok.Accent.Blue
	indigo, purple := tok.Accent.Indigo, tok.Accent.Purple
	tealStop, indigoStop, purpleStop := teal.Fill, indigo.Fill, purple.Fill
	if tok.Mode != theme.AppearanceLight {
		tealStop, indigoStop, purpleStop = teal.Mark, indigo.Mark, purple.Mark
	}
	return reasoningTrackStyle{
		trackSurface:    tok.Surface.Inset,
		trackRim:        trackRim,
		controlBorder:   tok.Border.Control,
		disabledIcon:    tok.Disabled.Icon,
		disabledSurface: tok.Disabled.Surface,
		teal:            teal,
		blue:            blue,
		indigo:          indigo,
		purple:          purple,
		tealStop:        tealStop,
		indigoStop:      indigoStop,
		purpleStop:      purpleStop,
		shadow:          tok.Shadow.Subtle,
		focus:           tok.Focus,
	}
}
