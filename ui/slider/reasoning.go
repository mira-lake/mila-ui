package slider

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// ReasoningLevel describes one discrete stop along a ReasoningSlider.
// Set Ultra on peak-tier stops (such as "ultra" or "max") to enable the
// blue-violet gradient track, ambient glow, and drifting particles.
type ReasoningLevel struct {
	ID         string
	Label      string
	ShortLabel string
	Ultra      bool
	Warning    string
}

// ReasoningSliderOptions configures the 24-DIP capsule reasoning effort slider.
// Fast is independent of the selected effort level: when enabled, 14 white
// particles stream linearly right-to-left across the filled track without
// altering the selected stop.
type ReasoningSliderOptions struct {
	Label        string
	Fast         bool
	Disabled     bool
	ReduceMotion bool
	OnChange     func(id string)
}

type reasoningParticle struct {
	delay    float64
	duration float64
	opacity  float32
	scale    float32
	top      float32
	x        float32
}

const (
	reasoningControlHeight float32 = 36
	reasoningTrackHeight   float32 = 24
	reasoningInset         float32 = 16
	reasoningTrackMargin   float32 = 2
	reasoningThumbRest     float32 = 28
	reasoningThumbDrag     float32 = 32
	reasoningTickSize      float32 = 4
	reasoningParticleCount         = 14
)

var (
	reasoningSlideAnim = ui.Animation{Duration: 260 * time.Millisecond}
	reasoningThumbAnim = ui.Animation{Duration: 180 * time.Millisecond}
	reasoningFadeAnim  = ui.Animation{Duration: 220 * time.Millisecond}
	reasoningBlue      = ui.RGB(2, 133, 255)   // #0285ff
	reasoningIndigo    = ui.RGB(95, 100, 235)  // #5f64eb
	reasoningViolet    = ui.RGB(152, 89, 239)  // #9859ef
	reasoningGlowA     = ui.RGB(189, 164, 255) // #bda4ff
	reasoningGlowB     = ui.RGB(116, 93, 238)  // #745dee
	reasoningGlowC     = ui.RGB(230, 179, 255) // #e6b3ff
	reasoningParticles = buildReasoningParticles()
)

func reasoningHash(index, seed int) float64 {
	v := math.Sin(float64(index+1)*12.9898+float64(seed)*78.233) * 43758.5453
	return v - math.Floor(v)
}

func buildReasoningParticles() [reasoningParticleCount]reasoningParticle {
	var out [reasoningParticleCount]reasoningParticle
	for i := range out {
		speed := 0.8 + reasoningHash(i, 21)*0.4
		out[i] = reasoningParticle{
			delay:    float64(i)*0.14 + reasoningHash(i, 17)*1.2,
			duration: 1.9 / speed,
			opacity:  float32(0.42 + reasoningHash(i, 11)*0.55),
			scale:    float32(0.55 + reasoningHash(i, 12)*0.45),
			top:      float32(0.16 + reasoningHash(i, 23)*0.68),
			x:        float32(0.06 + reasoningHash(i, 14)*0.88),
		}
	}
	return out
}

type reasoningLocalState struct {
	numeric float64
}

// ReasoningSlider selects one discrete reasoning effort stop from levels using
// native SliderBase input, keyboard navigation (ArrowLeft/ArrowRightWorkspace),
// and accessibility semantics. Keep selected non-nil on host state and key the
// slider before calling. When len(levels) == 0, it renders nothing and returns
// a zero ui.Element. Unknown or empty *selected values render unfilled until
// the user picks a stop.
func ReasoningSlider(c *ui.Context, selected *string, levels []ReasoningLevel, o ReasoningSliderOptions) ui.Element {
	if selected == nil {
		panic("mila: ReasoningSlider requires a non-nil selected pointer")
	}
	if len(levels) == 0 {
		return ui.Element{}
	}

	selectedIdx := -1
	for i, lvl := range levels {
		if lvl.ID == *selected && lvl.ID != "" {
			selectedIdx = i
			break
		}
	}
	hasSelection := selectedIdx >= 0
	isUltra := hasSelection && levels[selectedIdx].Ultra

	var control ui.Element
	c.Key("reasoning-slider-root")
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(6)
	local := ui.Local(root, "reasoning-val", func() reasoningLocalState {
		return reasoningLocalState{}
	})
	root.Children(func() {
		c.Key("reasoning-slider-track")
		maxVal := float64(max(1, len(levels)-1))
		if hasSelection {
			local.numeric = float64(selectedIdx)
		} else {
			local.numeric = 0
		}

		commitIdx := func(idx int) {
			if idx < 0 {
				idx = 0
			}
			if idx >= len(levels) {
				idx = len(levels) - 1
			}
			nextID := levels[idx].ID
			if nextID != *selected {
				*selected = nextID
				if o.OnChange != nil {
					o.OnChange(nextID)
				}
			}
		}

		e := ui.SliderBase(c, &local.numeric, 0, maxVal).
			FillWidth().MinWidth(0).Height(reasoningControlHeight).
			Step(1).Label(o.Label).Disabled(o.Disabled || len(levels) == 1).
			FocusRing(false)
		if !o.Disabled && len(levels) > 1 {
			e.Cursor(ui.CursorPointer)
		}
		e.OnChange(func() {
			commitIdx(int(math.Round(local.numeric)))
		})
		if !hasSelection && !o.Disabled {
			e.OnClick(func() {
				if *selected == "" {
					commitIdx(int(math.Round(local.numeric)))
				}
			})
		}
		control = e

		disabled := e.IsDisabled()
		reduced := o.ReduceMotion || c.Preferences().ReduceMotion || disabled
		focused := e.FocusVisible() && !disabled
		btn, held := e.PressedButton()
		dragging := held && btn == 0 && !disabled

		targetFrac := float32(0)
		if hasSelection {
			if len(levels) == 1 {
				targetFrac = 1
			} else {
				targetFrac = float32(selectedIdx) / float32(len(levels)-1)
			}
		}
		targetThumb := reasoningThumbRest
		if dragging {
			targetThumb = reasoningThumbDrag
		}
		targetUltra := float32(0)
		if isUltra {
			targetUltra = 1
		}
		targetParticles := float32(0)
		if hasSelection && (isUltra || o.Fast) && !disabled {
			targetParticles = 1
		}

		anim := func(key string, target float32, spec ui.Animation) float32 {
			if reduced {
				return e.Jump(key, target)
			}
			return e.AnimateTo(key, target, spec)
		}
		frac := anim("reasoning-frac", targetFrac, reasoningSlideAnim)
		thumbSize := anim("reasoning-thumb", targetThumb, reasoningThumbAnim)
		ultraBlend := anim("reasoning-ultra", targetUltra, reasoningFadeAnim)
		particleAlpha := anim("reasoning-particles", targetParticles, reasoningFadeAnim)

		dark := c.Theme().Dark
		rtl := c.Direction() == ui.RightToLeft
		windowActive := c.WindowActive()
		streamFast := o.Fast && hasSelection && !disabled
		driftUltra := isUltra && !o.Fast && !disabled
		shouldTick := windowActive && !reduced && (streamFast || driftUltra)
		nStops := len(levels)
		textColor := c.Theme().Text

		e.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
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
			trackBg := ui.RGBA(0, 0, 0, 0.065)
			trackRim := ui.RGBA(0, 0, 0, 0.09)
			if dark {
				trackBg = ui.RGBA(255, 255, 255, 0.10)
				trackRim = ui.RGBA(255, 255, 255, 0.08)
			}
			p.Fill(trackRect, trackBg, trackRadius)
			p.Stroke(trackRect, trackRim, trackRadius, 1)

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
				if fillRect.W > 0 {
					p.Clip(trackRect, trackRadius, func() {
						p.Clip(fillRect, 0, func() {
							baseColor := reasoningBlue
							if disabled {
								baseColor = textColor.Alpha(0.28)
							}
							p.Fill(trackRect, baseColor, trackRadius)

							if ultraBlend > 0.01 && !disabled {
								angle := float32(90)
								if rtl {
									angle = 270
								}
								p.FillGradient(trackRect, ui.LinearGradient{
									Angle: angle,
									Stops: []ui.GradientStop{
										{At: 0.00, Color: reasoningBlue.Alpha(ultraBlend)},
										{At: 0.68, Color: reasoningIndigo.Alpha(ultraBlend)},
										{At: 1.00, Color: reasoningViolet.Alpha(ultraBlend)},
									},
								}, trackRadius)

								// Soft 6-second ambient glow pools when Ultra is active.
								nowSec := float64(p.Now().UnixNano()) / 1e9
								drift := float32(0)
								if !reduced {
									drift = float32(math.Sin(nowSec * math.Pi / 3.0))
								}
								glowA := ui.Rect{
									X: trackRect.X + trackRect.W*(0.16+0.04*drift) - 42,
									Y: trackRect.Y - 14,
									W: 84, H: 52,
								}
								p.FillRadialGradient(glowA, ui.RadialGradient{
									Center: ui.Point{X: 0.5, Y: 0.5},
									Radius: 42,
									Stops: []ui.GradientStop{
										{At: 0, Color: reasoningGlowA.Alpha(0.45 * ultraBlend)},
										{At: 1, Color: reasoningGlowA.Alpha(0)},
									},
								}, 0)
								glowB := ui.Rect{
									X: trackRect.X + trackRect.W*(0.66-0.05*drift) - 48,
									Y: trackRect.Y - 10,
									W: 96, H: 46,
								}
								p.FillRadialGradient(glowB, ui.RadialGradient{
									Center: ui.Point{X: 0.5, Y: 0.5},
									Radius: 48,
									Stops: []ui.GradientStop{
										{At: 0, Color: reasoningGlowB.Alpha(0.42 * ultraBlend)},
										{At: 1, Color: reasoningGlowB.Alpha(0)},
									},
								}, 0)
								glowC := ui.Rect{
									X: trackRect.X + trackRect.W*(0.88+0.03*drift) - 36,
									Y: trackRect.Y - 6,
									W: 72, H: 40,
								}
								p.FillRadialGradient(glowC, ui.RadialGradient{
									Center: ui.Point{X: 0.5, Y: 0.5},
									Radius: 36,
									Stops: []ui.GradientStop{
										{At: 0, Color: reasoningGlowC.Alpha(0.38 * ultraBlend)},
										{At: 1, Color: reasoningGlowC.Alpha(0)},
									},
								}, 0)
							}

							// 4. 14 fine white particles: streaming right-to-left in Fast mode,
							// or gently drifting in place in Ultra mode.
							if particleAlpha > 0.01 && !reduced {
								if shouldTick {
									p.AnimationFrameRate(60)
								}
								nowSec := float64(p.Now().UnixNano()) / 1e9
								for _, pt := range reasoningParticles {
									var px, py, env float32
									py = trackRect.Y + pt.top*trackRect.H
									if streamFast {
										cycle := math.Mod(nowSec+pt.delay, pt.duration) / pt.duration
										// Travel right-to-left in LTR (left-to-right in RTL).
										travel := float32(1 - cycle)
										if rtl {
											travel = float32(cycle)
										}
										px = fillRect.X + travel*fillRect.W
										switch {
										case cycle < 0.08:
											env = float32(cycle / 0.08)
										case cycle > 0.92:
											env = float32((1 - cycle) / 0.08)
										default:
											env = 1
										}
									} else {
										phase := 2 * math.Pi * math.Mod(nowSec+pt.delay, pt.duration) / pt.duration
										dx := float32(math.Sin(phase)) * 3.5
										dy := float32(math.Cos(phase*0.85)) * 2.2
										px = trackRect.X + pt.x*trackRect.W + dx
										py += dy
										env = 1
									}
									a := pt.opacity * env * particleAlpha
									if a <= 0.01 {
										continue
									}
									dotR := 1.65 * pt.scale
									haloR := dotR * 2.4
									halo := ui.Rect{X: px - haloR, Y: py - haloR, W: haloR * 2, H: haloR * 2}
									p.Fill(halo, ui.RGBA(255, 255, 255, 0.24*a), haloR)
									dot := ui.Rect{X: px - dotR, Y: py - dotR, W: dotR * 2, H: dotR * 2}
									p.Fill(dot, ui.RGBA(255, 255, 255, 0.88*a), dotR)
								}
							}
						})
					})
				}
			}

			// 5. 4-DIP stop ticks sharing the exact 14-DIP inset range.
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
					fade := 1 - particleAlpha
					if fade <= 0.02 {
						continue
					}
					tickColor = ui.RGBA(255, 255, 255, 0.42*fade)
				} else {
					if isUltra && !o.Fast && !reduced {
						fade := 1 - particleAlpha
						if fade <= 0.02 {
							continue
						}
						tickColor = textColor.Alpha(0.28 * fade)
					} else {
						tickColor = textColor.Alpha(0.28)
					}
				}
				dot := ui.Rect{X: tx - tickR, Y: thumbCY - tickR, W: reasoningTickSize, H: reasoningTickSize}
				p.Fill(dot, tickColor, tickR)
			}

			// 6. White circular thumb (28 DIP resting -> 32 DIP pressed/dragging).
			if hasSelection {
				half := thumbSize / 2
				shadowRect := ui.Rect{
					X: thumbCX - half - 0.5,
					Y: thumbCY - half + 1.5,
					W: thumbSize + 1,
					H: thumbSize + 1,
				}
				p.Fill(shadowRect, ui.RGBA(0, 0, 0, 0.16), half+0.5)
				thumbRect := ui.Rect{
					X: thumbCX - half,
					Y: thumbCY - half,
					W: thumbSize,
					H: thumbSize,
				}
				thumbFill := ui.RGB(255, 255, 255)
				if disabled {
					thumbFill = ui.RGBA(255, 255, 255, 0.72)
				}
				p.Fill(thumbRect, thumbFill, half)
				p.Stroke(thumbRect, ui.RGBA(0, 0, 0, 0.20), half, 0.75)

				if focused {
					p.FocusRing(thumbRect, [4]float32{half, half, half, half})
				}
			} else if focused {
				p.FocusRing(trackRect, [4]float32{trackRadius, trackRadius, trackRadius, trackRadius})
			}
		})

		// 7. Clickable stop labels aligned to the exact 16-DIP inset centers.
		slotW := float32(52)
		labelFont := float32(11)
		if len(levels) == 5 {
			slotW = 42
		} else if len(levels) >= 6 {
			slotW = 38
			labelFont = 10.5
		}
		const edgePull float32 = 12
		c.Key("reasoning-slider-labels")
		ui.Box(c).FillWidth().Height(18).PaddingX(reasoningInset).Children(func() {
			ui.Box(c).FillWidth().Height(18).Children(func() {
				for i, lvl := range levels {
					c.Key(lvl.ID)
					at := float32(0)
					if len(levels) == 1 {
						at = 0.5
					} else {
						at = float32(i) / float32(len(levels)-1)
					}
					text := lvl.ShortLabel
					if text == "" {
						text = lvl.Label
					}
					active := i == selectedIdx
					color := c.Theme().TextMuted
					weight := 400
					if active {
						weight = 600
						if lvl.Ultra {
							if dark {
								color = reasoningGlowA
							} else {
								color = ui.RGB(135, 86, 232)
							}
						} else {
							color = c.Theme().Text
						}
					}
					accName := lvl.Label
					if accName == "" {
						accName = text
					}
					btn := ui.ButtonBase(c).Absolute().Top(0).StartPercent(at * 100).
						Width(slotW).Height(18).MarginStart(-slotW / 2).
						TabStop(false).Disabled(o.Disabled).
						Label(accName).AlignItems(ui.Center).Justify(ui.Center)
					textAlign := ui.Center
					if len(levels) > 1 {
						if i == 0 {
							btn.MarginStart(-edgePull).Justify(ui.Start)
							textAlign = ui.Start
						} else if i == len(levels)-1 {
							btn.MarginStart(-slotW + edgePull).Justify(ui.End)
							textAlign = ui.End
						}
					}
					if !o.Disabled {
						btn.Cursor(ui.CursorPointer)
						levelID := lvl.ID
						btn.OnClick(func() {
							if *selected == levelID {
								return
							}
							*selected = levelID
							if o.OnChange != nil {
								o.OnChange(levelID)
							}
						})
					}
					btn.Children(func() {
						ui.Text(c, text).FontSize(labelFont).FontWeight(weight).TextColor(color).
							SingleLine().TextAlign(textAlign).AccessHidden(true)
					})
				}
			})
		})
	})
	return control
}
