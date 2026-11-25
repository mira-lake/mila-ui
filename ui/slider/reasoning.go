package slider

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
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
	Warning    string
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

type reasoningParticle struct {
	delay    float64
	duration float64
	opacity  float32
	scale    float32
	top      float32
	x        float32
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
	reasoningControlHeight float32 = ReasoningBarControlHeight
	reasoningTrackHeight   float32 = ReasoningBarTrackHeight
	reasoningInset         float32 = 16
	reasoningTrackMargin   float32 = 2
	reasoningThumbRest     float32 = 28
	reasoningThumbDrag     float32 = 32
	reasoningTickSize      float32 = 4
	reasoningParticleCount         = 14
)

var (
	reasoningSlideAnim = ui.Animation{Duration: theme.DurationSlow}
	reasoningThumbAnim = ui.Animation{Duration: theme.DurationNormal}
	reasoningFadeAnim  = ui.Animation{Duration: 220 * time.Millisecond}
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
	numeric     float64
	streamPhase float64
	lastTick    time.Time
}

type reasoningControlSource struct {
	selected *string
	levelKey string
}

func reasoningLevelSignature(levels []ReasoningLevel) string {
	var b strings.Builder
	for _, level := range levels {
		// A byte count keeps boundaries distinct even when an ID contains NUL.
		b.WriteString(strconv.Itoa(len(level.ID)))
		b.WriteByte(':')
		b.WriteString(level.ID)
	}
	return b.String()
}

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
	local := ui.Local(root, "reasoning-val", func() reasoningLocalState {
		return reasoningLocalState{}
	})
	root.Children(func() {
		// Include the ordered stop ID signature so swapping levels mid-drag
		// cleanly retires stale pointer capture while label-only edits keep it.
		keySliderControl(c, root, reasoningControlSource{
			selected: selected,
			levelKey: reasoningLevelSignature(levels),
		}, o.Disabled)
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

		interactive := !o.Disabled && (len(levels) > 1 || !hasSelection)
		e := ui.SliderBase(c, &local.numeric, 0, maxVal).
			FillWidth().MinWidth(2*reasoningInset + 16).Height(reasoningControlHeight).
			PaddingX(reasoningInset).
			Step(1).Label(o.Label).Disabled(!interactive).
			FocusRing(false)
		if interactive {
			e.Cursor(ui.CursorPointer)
		}
		e.OnChange(func() {
			commitIdx(int(math.Round(local.numeric)))
		})
		if !hasSelection && !o.Disabled {
			e.OnClick(func() {
				commitIdx(int(math.Round(local.numeric)))
			})
		}
		control = e

		disabled := e.IsDisabled()
		reduced := o.ReduceMotion || c.Preferences().ReduceMotion || disabled
		focused := e.FocusVisible() && !disabled
		btn, held := e.PressedButton()
		dragging := held && btn == 0 && !disabled

		speed := o.effectiveSpeed()
		isUltrafast := speed == ReasoningSpeedUltrafast
		hasSpeed := speed != ReasoningSpeedStandard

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
		targetUltrafast := float32(0)
		if isUltrafast {
			targetUltrafast = 1
		}
		targetParticles := float32(0)
		if hasSelection && (isUltra || hasSpeed) && !disabled {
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
		ultrafastBlend := anim("reasoning-ultrafast", targetUltrafast, reasoningFadeAnim)
		particleAlpha := anim("reasoning-particles", targetParticles, reasoningFadeAnim)

		tok := theme.TokensFor(c.Theme())
		rtl := c.Direction() == ui.RightToLeft
		windowActive := c.WindowActive()
		streamSpeed := hasSpeed && hasSelection && !disabled
		driftUltra := isUltra && !hasSpeed && !disabled
		shouldTick := windowActive && !reduced && (streamSpeed || driftUltra)
		if !streamSpeed || reduced {
			local.lastTick = time.Time{}
		}
		nStops := len(levels)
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
		trackFill, tickOnFill, thumb := blue.Fill, blue.OnFill, blue.OnFill
		if disabled {
			trackFill, tickOnFill, thumb = tok.Disabled.Icon, tok.Disabled.Surface, tok.Disabled.Surface
		}
		shadow := tok.Shadow.Subtle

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
			p.Fill(trackRect, tok.Surface.Inset, trackRadius)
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
							p.Fill(trackRect, trackFill, trackRadius)

							angle := float32(90)
							if rtl {
								angle = 270
							}

							if ultrafastBlend > 0.01 && !disabled {
								p.FillGradient(trackRect, ui.LinearGradient{
									Angle: angle,
									Stops: []ui.GradientStop{
										{At: 0.00, Color: tealStop.Alpha(ultrafastBlend)},
										{At: 0.52, Color: blue.Mark.Alpha(ultrafastBlend)},
										{At: 1.00, Color: blue.Fill.Alpha(ultrafastBlend)},
									},
								}, trackRadius)
							}

							if ultraBlend > 0.01 && !disabled {
								startColor := blue.Fill
								if ultrafastBlend > 0.01 {
									startColor = tealStop
								}
								p.FillGradient(trackRect, ui.LinearGradient{
									Angle: angle,
									Stops: []ui.GradientStop{
										{At: 0.00, Color: startColor.Alpha(ultraBlend)},
										{At: 0.64, Color: indigoStop.Alpha(ultraBlend)},
										{At: 1.00, Color: purpleStop.Alpha(ultraBlend)},
									},
								}, trackRadius)

								// Soft 6-second ambient glow pools when Ultra is active.
								nowSec := float64(p.Now().UnixNano()) / 1e9
								drift := float32(0)
								if !reduced {
									drift = float32(math.Sin(nowSec * math.Pi / 3.0))
								}
								glowX := func(position, radius float32) float32 {
									if rtl {
										position = 1 - position
									}
									return trackRect.X + trackRect.W*position - radius
								}
								glowA := ui.Rect{
									X: glowX(0.16+0.04*drift, 42),
									Y: trackRect.Y - 14,
									W: 84, H: 52,
								}
								glowAColor := purple.Text
								if ultrafastBlend > 0.5 {
									glowAColor = teal.Text
								}
								p.FillRadialGradient(glowA, ui.RadialGradient{
									Center: ui.Point{X: 0.5, Y: 0.5},
									Radius: 42,
									Stops: []ui.GradientStop{
										{At: 0, Color: glowAColor.Alpha(0.45 * ultraBlend)},
										{At: 1, Color: ui.Transparent},
									},
								}, 0)
								glowB := ui.Rect{
									X: glowX(0.66-0.05*drift, 48),
									Y: trackRect.Y - 10,
									W: 96, H: 46,
								}
								p.FillRadialGradient(glowB, ui.RadialGradient{
									Center: ui.Point{X: 0.5, Y: 0.5},
									Radius: 48,
									Stops: []ui.GradientStop{
										{At: 0, Color: indigo.Mark.Alpha(0.42 * ultraBlend)},
										{At: 1, Color: ui.Transparent},
									},
								}, 0)
								glowC := ui.Rect{
									X: glowX(0.88+0.03*drift, 36),
									Y: trackRect.Y - 6,
									W: 72, H: 40,
								}
								p.FillRadialGradient(glowC, ui.RadialGradient{
									Center: ui.Point{X: 0.5, Y: 0.5},
									Radius: 36,
									Stops: []ui.GradientStop{
										{At: 0, Color: purple.Mark.Alpha(0.38 * ultraBlend)},
										{At: 1, Color: ui.Transparent},
									},
								}, 0)
							}

							// 4. 14 fine white particles: streaming right-to-left in Fast / Ultrafast mode
							// (with warp-velocity comet streaks in Ultrafast), or gently drifting in Ultra mode.
							if particleAlpha > 0.01 && !reduced {
								if shouldTick {
									p.AnimationFrameRate(60)
								}
								now := p.Now()
								nowSec := float64(now.UnixNano()) / 1e9
								velMul := 1.0 + 0.85*float64(ultrafastBlend)
								if streamSpeed {
									if !local.lastTick.IsZero() {
										dt := now.Sub(local.lastTick).Seconds()
										if dt > 0 && dt < 0.25 {
											local.streamPhase += dt * velMul
										}
									}
									local.lastTick = now
								} else {
									local.lastTick = time.Time{}
								}
								for _, pt := range reasoningParticles {
									var px, py, env float32
									py = trackRect.Y + pt.top*trackRect.H
									if streamSpeed {
										cycle := math.Mod(local.streamPhase+pt.delay, pt.duration) / pt.duration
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
									if streamSpeed && ultrafastBlend > 0.05 {
										tailLen := (9 + 8*pt.scale) * ultrafastBlend
										tailH := dotR * 1.35
										tailRect := ui.Rect{X: px, Y: py - tailH/2, W: tailLen, H: tailH}
										tailAngle := float32(90)
										if rtl {
											tailRect.X = px - tailLen
											tailAngle = 270
										}
										p.FillGradient(tailRect, ui.LinearGradient{
											Angle: tailAngle,
											Stops: []ui.GradientStop{
												{At: 0.0, Color: blue.OnFill.Alpha(0.72 * a * ultrafastBlend)},
												{At: 1.0, Color: ui.Transparent},
											},
										}, tailH/2)
									}
									haloR := dotR * 2.4
									halo := ui.Rect{X: px - haloR, Y: py - haloR, W: haloR * 2, H: haloR * 2}
									p.Fill(halo, blue.OnFill.Alpha(0.24*a), haloR)
									dot := ui.Rect{X: px - dotR, Y: py - dotR, W: dotR * 2, H: dotR * 2}
									p.Fill(dot, blue.OnFill.Alpha(0.88*a), dotR)
								}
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
					fade := 1 - particleAlpha
					if fade <= 0.02 {
						continue
					}
					tickColor = tickOnFill.Alpha(fade)
				} else {
					if isUltra && !hasSpeed && !reduced {
						fade := 1 - particleAlpha
						if fade <= 0.02 {
							continue
						}
						tickColor = theme.ScaleAlpha(tok.Border.Control, fade)
					} else {
						tickColor = tok.Border.Control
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
				if shadow.Color.A > 0 {
					p.Shadow(thumbRect, half, shadow.X, shadow.Y, shadow.Blur, shadow.Spread, shadow.Color)
				}
				p.Fill(thumbRect, thumb, half)
				p.Stroke(thumbRect, tok.Border.Control, half, 0.75)

				if focused {
					paintSliderFocus(p, thumbRect, half, tok.Focus)
				}
			} else if focused {
				paintSliderFocus(p, trackRect, trackRadius, tok.Focus)
			}
		})

		// 7. Adaptive clickable stop labels / compact active readout below the track.
		renderReasoningLabels(c, reasoningLabelStyle{
			key:         "reasoning-slider-labels",
			inset:       reasoningInset,
			edgePull:    12,
			ultraAccent: true,
		}, levels, selected, selectedIdx, hasSelection, e.LayoutBounds().W, disabled, tok, o.OnChange)
	})
	return control
}

type reasoningLabelStyle struct {
	key         string
	inset       float32
	edgePull    float32
	ultraAccent bool
}

const (
	reasoningLabelGap      float32 = 2
	reasoningFallbackWidth float32 = 280
)

func reasoningStopDisplayText(lvl ReasoningLevel) string {
	if lvl.ShortLabel != "" {
		return lvl.ShortLabel
	}
	return lvl.Label
}

func reasoningStopFullText(lvl ReasoningLevel) string {
	if lvl.Label != "" {
		return lvl.Label
	}
	return lvl.ShortLabel
}

func reasoningStopSlotWidth(textW float32) float32 {
	return max(float32(28), textW+8)
}

func reasoningLabelsFit(c *ui.Context, levels []ReasoningLevel, trackW, labelFont, trackInset, edgePull float32) (bool, []float32) {
	n := len(levels)
	widths := make([]float32, n)
	font := c.Theme().Font
	for i, lvl := range levels {
		w, _ := c.MeasureText(0, ui.Span{
			Text:   reasoningStopDisplayText(lvl),
			Font:   font,
			Size:   labelFont,
			Weight: 600,
		})
		widths[i] = w
	}
	if n <= 1 {
		return true, widths
	}
	measureW := trackW
	if measureW <= 0 {
		measureW = reasoningFallbackWidth
	}
	inset := min(trackInset, measureW/2)
	span := max(0, measureW-2*inset)
	var prevRight float32
	for i := range n {
		// Check actual clickable button hit bounds (slotW >= 28 DIP) rather than
		// raw text width so adjacent stop buttons can never overlap or steal clicks.
		slotW := reasoningStopSlotWidth(widths[i])
		var left, right float32
		switch i {
		case 0:
			left = inset - edgePull
			right = left + slotW
		case n - 1:
			right = measureW - inset + edgePull
			left = right - slotW
		default:
			cx := inset + span*float32(i)/float32(n-1)
			left = cx - slotW/2
			right = cx + slotW/2
		}
		if left < -1 || right > measureW+1 {
			return false, widths
		}
		if i > 0 && prevRight+reasoningLabelGap > left {
			return false, widths
		}
		prevRight = right
	}
	return true, widths
}

func renderReasoningLabels(
	c *ui.Context,
	style reasoningLabelStyle,
	levels []ReasoningLevel,
	selected *string,
	selectedIdx int,
	hasSelection bool,
	trackW float32,
	disabled bool,
	tok theme.Tokens,
	onChange func(string),
) {
	labelFont := float32(11)
	if len(levels) >= 6 {
		labelFont = 10.5
	}
	fits, measured := reasoningLabelsFit(c, levels, trackW, labelFont, style.inset, style.edgePull)

	c.Key(style.key)
	if !fits {
		activeText := "—"
		stepText := fmt.Sprintf("0 / %d", len(levels))
		primaryColor := tok.Text.Primary
		if hasSelection {
			activeText = reasoningStopFullText(levels[selectedIdx])
			stepText = fmt.Sprintf("%d / %d", selectedIdx+1, len(levels))
			if style.ultraAccent && levels[selectedIdx].Ultra {
				primaryColor = tok.Accent.Purple.Text
			}
		}
		mutedColor := tok.Text.Muted
		if disabled {
			primaryColor = tok.Disabled.Text
			mutedColor = tok.Disabled.Text
		}
		ui.Row(c).FillWidth().MinWidth(0).Height(ReasoningBarLabelHeight).PaddingX(2).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).
			Children(func() {
				ui.Text(c, activeText).
					Grow(1).MinWidth(0).FontSize(11.5).FontWeight(600).
					TextColor(primaryColor).SingleLine().Ellipsis("…")
				ui.Text(c, stepText).
					Shrink(0).FontSize(11).FontWeight(500).
					TextColor(mutedColor).SingleLine()
			})
		return
	}

	ui.Box(c).FillWidth().Height(ReasoningBarLabelHeight).PaddingX(style.inset).Children(func() {
		ui.Box(c).FillWidth().Height(ReasoningBarLabelHeight).Children(func() {
			for i, lvl := range levels {
				c.Key(lvl.ID)
				at := float32(0)
				if len(levels) == 1 {
					at = 0.5
				} else {
					at = float32(i) / float32(len(levels)-1)
				}
				text := reasoningStopDisplayText(lvl)
				accName := reasoningStopFullText(lvl)
				slotW := reasoningStopSlotWidth(measured[i])
				active := i == selectedIdx
				color := tok.Text.Muted
				weight := 400
				if active {
					weight = 600
					if style.ultraAccent && lvl.Ultra {
						color = tok.Accent.Purple.Text
					} else {
						color = tok.Text.Primary
					}
				}
				if disabled {
					color = tok.Disabled.Text
				}
				btn := ui.ButtonBase(c).Absolute().Top(0).StartPercent(at * 100).
					Width(slotW).Height(ReasoningBarLabelHeight).MarginStart(-slotW / 2).
					TabStop(false).Disabled(disabled).
					Label(accName).AlignItems(ui.Center).Justify(ui.Center)
				if lvl.Label != "" && lvl.Label != text {
					btn.Tooltip(lvl.Label)
				}
				textAlign := ui.Center
				if len(levels) > 1 {
					if i == 0 {
						btn.MarginStart(-style.edgePull).Justify(ui.Start)
						textAlign = ui.Start
					} else if i == len(levels)-1 {
						btn.MarginStart(-slotW + style.edgePull).Justify(ui.End)
						textAlign = ui.End
					}
				}
				if !disabled {
					btn.Cursor(ui.CursorPointer)
					levelID := lvl.ID
					btn.OnClick(func() {
						if *selected == levelID {
							return
						}
						*selected = levelID
						if onChange != nil {
							onChange(levelID)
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
}
