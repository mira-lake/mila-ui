package slider

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ReasoningLevel describes one discrete stop along a ReasoningSlider or
// BasicReasoningSlider. Set Ultra on peak-tier stops (such as "ultra" or "max")
// to enable the blue-violet gradient track, ambient glow, and drifting
// particles on ReasoningSlider.
type ReasoningLevel struct {
	// ID is the stable identifier stored in the selected signal and passed to OnChange.
	ID string
	// Label is the full caller-localized name used for accessibility, tooltips, the narrow compact readout, and as fallback when ShortLabel is empty.
	Label string
	// ShortLabel optionally overrides the visible stop text in the side-by-side label row while Label remains the full accessible name and narrow compact readout.
	ShortLabel string
	// Ultra marks peak-tier stops that activate the ReasoningSlider gradient and particle styling.
	Ultra bool
}

// ReasoningSpeed selects the speed-tier visual treatment on ReasoningSlider.
// Speed is independent of the selected reasoning effort level: Standard keeps
// the calm track fill, Fast streams 14 white particles right-to-left across
// the filled track, and Ultrafast accelerates into a hyper-speed cyan/plasma
// stream with subtle comet tails.
type ReasoningSpeed int

const (
	// ReasoningSpeedStandard uses the calm filled track without streaming particles.
	ReasoningSpeedStandard ReasoningSpeed = iota
	// ReasoningSpeedFast streams white particles across the filled track.
	ReasoningSpeedFast
	// ReasoningSpeedUltrafast accelerates into a cyan/plasma stream with comet tails.
	ReasoningSpeedUltrafast
)

// ReasoningSliderOptions configures the 24-DIP capsule reasoning effort slider.
// Speed is independent of the selected effort level: returning Fast or
// Ultrafast animates the filled track without altering the selected stop.
// Disable the slider by chaining Disabled on the returned element or an
// ancestor; reduced motion follows theme.WithReducedMotion.
type ReasoningSliderOptions struct {
	// Label supplies the accessible name for the reasoning slider control.
	Label prop.Text
	// DefaultID optionally marks the default stop below its label when a
	// different stop is selected. It never changes the selection.
	DefaultID prop.Text
	// Speed reactively selects the independent visual speed-tier animation on the filled track.
	Speed func() ReasoningSpeed
	// OnChange runs with the newly selected stop ID after user interaction.
	OnChange func(id string)
}

// Unified vertical geometry contract shared by every reasoning bar
// (BasicReasoningSlider and ReasoningSlider). Keeping these exact dimensions
// prevents vertical layout jumps when switching models.
const (
	// ReasoningBarControlHeight is the fixed height of the interactive slider track.
	ReasoningBarControlHeight float32 = 36
	// ReasoningBarTrackHeight is the painted height of the rounded capsule track.
	ReasoningBarTrackHeight float32 = 24
	// ReasoningBarGap is the vertical spacing between track and stop labels.
	ReasoningBarGap float32 = 6
	// ReasoningBarLabelHeight is the fixed height of the stop-label row.
	ReasoningBarLabelHeight float32 = 18
	// ReasoningBarTotalHeight is the total height shared by both reasoning bars.
	ReasoningBarTotalHeight float32 = ReasoningBarControlHeight + ReasoningBarGap + ReasoningBarLabelHeight
)

var (
	reasoningSlideAnim = ui.Animation{Duration: theme.DurationSlow}
	reasoningThumbAnim = ui.Animation{Duration: theme.DurationNormal}
	reasoningFadeAnim  = ui.Animation{Duration: 220 * time.Millisecond}
)

// ReasoningSlider selects one discrete reasoning effort stop from levels using
// RoleSlider input, keyboard navigation (ArrowLeft/ArrowRight/Home/End), and
// accessibility semantics. When levels is statically empty it renders nothing
// and returns a zero ui.Element; dynamic catalogs hide cleanly when empty
// without disturbing sibling identity or focus. Unknown or empty selections
// render unfilled until the user picks a stop.
func ReasoningSlider[V ui.ListValue[ReasoningLevel]](selected *ui.Signal[string], levels V, o ReasoningSliderOptions) ui.Element {
	return mountReasoningSlider(selected, readers.ListOf[ReasoningLevel](levels), o)
}

func mountReasoningSlider(selected *ui.Signal[string], source readers.List[ReasoningLevel], o ReasoningSliderOptions) ui.Element {
	c := ui.Current()
	readLevels := source.Snapshot()
	levelsDyn, initLevels := source.Live != nil, readers.UntrackValue(readLevels)
	if !levelsDyn && len(initLevels) == 0 {
		return ui.Element{}
	}

	selSig := selected
	if selSig == nil {
		selSig = ui.NewSignal("").OwnedWrite()
	}
	reduced := motion.Reduced()
	pace := motion.PaceOf(motion.CadenceAmbient)

	var speedMemo ui.Reader[int]
	if o.Speed != nil {
		speedMemo = ui.NewMemo(func() int {
			return slidercore.NormalizeReasoningSpeed(int(o.Speed()))
		})
	}
	readSpeed := func() ReasoningSpeed {
		if speedMemo == nil {
			return ReasoningSpeedStandard
		}
		return ReasoningSpeed(speedMemo.Get())
	}
	peekSpeed := func() ReasoningSpeed {
		if speedMemo == nil {
			return ReasoningSpeedStandard
		}
		return ReasoningSpeed(speedMemo.Peek())
	}

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(ReasoningBarGap),
	)
	if levelsDyn {
		root.Hidden(func() bool { return len(readLevels()) == 0 })
	}
	rootDisReader := observeLayoutDisabled(root)

	var control ui.Element
	stream := &reasoningStreamState{}

	root.Children(func() {
		initSel := selSig.Peek()
		initIdx := findReasoningIndex(initLevels, initSel)
		initHasSel := initIdx >= 0
		initUltra := initHasSel && initLevels[initIdx].Ultra
		initSpeed := peekSpeed()
		initHasSpeed := initSpeed != ReasoningSpeedStandard
		initUltrafast := initSpeed == ReasoningSpeedUltrafast

		initFrac := slidercore.ReasoningSelectionFraction(initIdx, len(initLevels))
		initUltraVal := float32(0)
		if initUltra {
			initUltraVal = 1
		}
		initUltrafastVal := float32(0)
		if initUltrafast {
			initUltrafastVal = 1
		}
		initParticleVal := float32(0)
		if initHasSel && (initUltra || initHasSpeed) {
			initParticleVal = 1
		}

		fracAnim := ui.NewAnimated(initFrac, reasoningSlideAnim)
		thumbAnim := ui.NewAnimated(slidercore.ReasoningThumbRest, reasoningThumbAnim)
		ultraAnim := ui.NewAnimated(initUltraVal, reasoningFadeAnim)
		ultrafastAnim := ui.NewAnimated(initUltrafastVal, reasoningFadeAnim)
		particleAnim := ui.NewAnimated(initParticleVal, reasoningFadeAnim)

		paintCount := len(initLevels)
		paintHasSel := initHasSel
		paintIsUltra := initUltra
		paintSpeed := initSpeed

		e, baseTokens, tokens, disReader, isDisabled, rtlReader, draggingSig, selectID := mountReasoningTrack(
			c, selSig, readLevels, levelsDyn,
			o.Label, slidercore.ReasoningInset, o.OnChange,
			reasoningTrackHooks{transitions: []*ui.Animated{fracAnim, thumbAnim, ultraAnim, ultrafastAnim, particleAnim}},
		)
		control = e

		inView := e.InView(ui.InViewOptions{})
		winActive := c.WindowActive()
		winHidden := c.WindowHidden()
		pacer := mount.NewFramePacer(c, e)
		paintutil.RepaintOnWindowState(e)

		// Pure-paint repaint trigger for animated visual channels.
		animInit := false
		readers.WatchFunc(func() uint64 {
			_ = fracAnim.Get()
			_ = thumbAnim.Get()
			_ = ultraAnim.Get()
			_ = ultrafastAnim.Get()
			_ = particleAnim.Get()
			return 0
		}, func(_, _ uint64) {
			if animInit {
				e.Repaint()
			}
			animInit = true
		}, nil)

		var (
			curCount   int
			curHasSel  bool
			curIsUltra bool
			curSpeed   ReasoningSpeed
			curFrac    float32
			curDrag    bool
			curDis     bool
			curReduced bool
			curInView  bool
			curWinHid  bool
			curWinAct  bool
			visualInit bool
		)
		readers.WatchFunc(func() uint64 {
			curLevels := readLevels()
			idx := findReasoningIndex(curLevels, selSig.Get())
			hasSel := idx >= 0
			isUltra := hasSel && idx < len(curLevels) && curLevels[idx].Ultra
			sp := readSpeed()
			dis := disReader.Get()
			drag := draggingSig.Get() && !dis
			red := reduced.Get()
			iv := inView.Get()
			wh := winHidden.Get()
			wa := winActive.Get()
			fv := e.FocusVisible()
			tokStamp := paintutil.TokenStamp(tokens.Get())

			curCount = len(curLevels)
			curHasSel = hasSel
			curIsUltra = isUltra
			curSpeed = sp
			curFrac = slidercore.ReasoningSelectionFraction(idx, len(curLevels))
			curDrag = drag
			curDis = dis
			curReduced = red
			curInView = iv
			curWinHid = wh
			curWinAct = wa

			h := uint64(14695981039346656037)
			h = hashMix(h, uint64(len(curLevels)))
			h = hashMix(h, uint64(idx+1))
			h = hashMix(h, uint64(sp))
			h = hashMix(h, hashBoolBits(hasSel, isUltra, drag, red, iv, wh, wa, fv))
			h = hashMix(h, tokStamp)
			return h
		}, func(nonDisKey, prevKey uint64) {
			paintCount = curCount
			paintHasSel = curHasSel
			paintIsUltra = curIsUltra
			paintSpeed = curSpeed

			isUltrafast := curSpeed == ReasoningSpeedUltrafast
			hasSpeed := curSpeed != ReasoningSpeedStandard
			still := curReduced || curDis || curWinHid || !curWinAct
			snap := still || !curInView

			targetThumb := slidercore.ReasoningThumbRest
			if curDrag {
				targetThumb = slidercore.ReasoningThumbDrag
			}
			targetUltra := float32(0)
			if curIsUltra {
				targetUltra = 1
			}
			targetUltrafast := float32(0)
			if isUltrafast {
				targetUltrafast = 1
			}
			targetParticles := float32(0)
			if curHasSel && (curIsUltra || hasSpeed) {
				targetParticles = 1
			}

			drive := func(a *ui.Animated, target float32, spec ui.Animation) {
				if snap {
					if a.Peek() != target || !ui.Untrack(a.Settled) {
						a.Jump(target)
					}
					return
				}
				if a.Target() != target {
					a.Animate(target, spec)
				}
			}
			drive(fracAnim, curFrac, reasoningSlideAnim)
			drive(thumbAnim, targetThumb, reasoningThumbAnim)
			drive(ultraAnim, targetUltra, reasoningFadeAnim)
			drive(ultrafastAnim, targetUltrafast, reasoningFadeAnim)
			drive(particleAnim, targetParticles, reasoningFadeAnim)

			if (!hasSpeed && !curIsUltra) || !curHasSel || snap {
				stream.core.Stop()
				pacer.Cancel()
			}
			needRepaint := visualInit && nonDisKey != prevKey
			visualInit = true
			if needRepaint && !curWinHid && curInView {
				e.Repaint()
			}
		}, nil)

		e.Draw(func(p *ui.Painter, r ui.Rect) {
			if winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
				stream.core.Stop()
				pacer.Cancel()
				return
			}
			levelCount := paintCount
			if levelCount == 0 {
				stream.core.Stop()
				pacer.Cancel()
				return
			}
			hasSelection := paintHasSel
			isUltra := paintIsUltra
			hasSpeed := paintSpeed != ReasoningSpeedStandard

			paintDisabled := p.Disabled()
			reduceMotion := reduced.Peek()
			tok := paintutil.PaintTokens(baseTokens.Peek(), p.Theme())
			style := resolveReasoningTrackStyle(tok, p.Theme())
			rtl := rtlReader.Peek()

			frac := fracAnim.Peek()
			thumbSize := thumbAnim.Peek()
			ultraBlend := ultraAnim.Peek()
			ultrafastBlend := ultrafastAnim.Peek()
			particleAlpha := particleAnim.Peek()

			trackFill, tickOnFill, thumb := style.blue.Fill, style.blue.OnFill, style.blue.OnFill
			tickFade := 1 - particleAlpha
			if paintDisabled {
				trackFill, tickOnFill, thumb = style.disabledIcon, style.disabledSurface, style.disabledSurface
				tickFade = 1
			}

			geom := slidercore.ComputeReasoningTrack(
				toCoreRect(r),
				ReasoningBarTrackHeight,
				slidercore.ReasoningTrackMargin,
				slidercore.ReasoningInset,
				frac,
				rtl, hasSelection, false,
			)
			trackRect := fromCoreRect(geom.TrackRect)
			trackRadius := geom.TrackRadius

			// 1. Recessed 24-DIP capsule track.
			p.Fill(trackRect, style.trackSurface, trackRadius)
			p.Border(trackRect, style.trackRim, 1, trackRadius)

			// 2. Filled track clipped cleanly inside the 24-DIP capsule.
			scheduledNext := false
			if hasSelection {
				fillRect := fromCoreRect(geom.FillRect)
				if !geom.HasFill {
					stream.core.Stop()
				} else {
					p.Clip(trackRect, trackRadius, func() {
						p.Clip(fillRect, 0, func() {
							if !paintutil.VisibleOverlap(fillRect, p.Visible()) {
								stream.core.Stop()
								return
							}
							effects := !reduceMotion && !paintDisabled
							active := effects && winActive.Peek()
							if active && (ultraBlend > 0.01 || particleAlpha > 0.01) {
								stream.core.Advance(p.Now(), hasSpeed && particleAlpha > 0.01, ultrafastBlend)
							} else {
								stream.core.Stop()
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

								glow := style.purple.Text
								if ultrafastBlend > 0.5 {
									glow = style.teal.Text
								}
								glows := stream.core.SampleUltraGlows(geom.TrackRect, rtl, effects, ultraBlend)
								paintReasoningGlow(p, glows[0], glow)
								paintReasoningGlow(p, glows[1], style.indigo.Mark)
								paintReasoningGlow(p, glows[2], style.purple.Mark)
							}

							if particleAlpha > 0.01 && effects {
								if active && (isUltra || hasSpeed) {
									scheduledNext = true
									pacer.Request(p, pace.Peek())
								}
								stream.paintParticles(p, trackRect, fillRect, hasSpeed, rtl, particleAlpha, ultrafastBlend, style.blue.OnFill)
							}
						})
					})
				}
			}
			if !scheduledNext {
				pacer.Cancel()
			}

			// 3. 4-DIP stop ticks sharing the exact 16-DIP inset range.
			stream.ticks = slidercore.AppendReasoningTicks(stream.ticks[:0], geom, levelCount, slidercore.ReasoningTickSize, frac, rtl, hasSelection)
			for _, tk := range stream.ticks {
				var tickColor s.Color
				if tk.Covered {
					if tickFade <= 0.02 {
						continue
					}
					tickColor = tickOnFill.Alpha(tickFade)
				} else if isUltra && !hasSpeed && !reduceMotion && !paintDisabled {
					if tickFade <= 0.02 {
						continue
					}
					tickColor = theme.ScaleAlpha(style.controlBorder, tickFade)
				} else {
					tickColor = style.controlBorder
				}
				p.Fill(fromCoreRect(tk.Rect), tickColor, tk.Radius)
			}

			// 4. Circular thumb (28 DIP resting -> 32 DIP pressed/dragging).
			focused := ui.Untrack(e.FocusVisible) && !paintDisabled && winActive.Peek()
			if hasSelection {
				half := thumbSize / 2
				thumbRect := ui.Rect{
					X: geom.ThumbCX - half,
					Y: geom.ThumbCY - half,
					W: thumbSize,
					H: thumbSize,
				}
				style.shadow.Paint(p, thumbRect, half)
				p.Fill(thumbRect, thumb, half)
				p.Border(thumbRect, style.controlBorder, 0.75, half)

				if focused {
					paintSliderFocus(p, thumbRect, half, style.focus)
				}
			} else if focused {
				paintSliderFocus(p, trackRect, trackRadius, style.focus)
			}
		})

		// 5. Adaptive clickable stop labels / compact active readout below the track.
		ownTrackDis := ui.NewMemo(func() bool { return disReader.Get() && !rootDisReader.Get() })
		mountReasoningLabels(c, e, tokens, ownTrackDis, isDisabled, reasoningLabelStyle{
			inset:       slidercore.ReasoningInset,
			edgePull:    12,
			ultraAccent: true,
			defaultID:   o.DefaultID,
		}, selSig, readLevels, selectID)
	})
	return control
}

type reasoningTrackStyle struct {
	trackSurface    s.Color
	trackRim        s.Color
	controlBorder   s.Color
	disabledIcon    s.Color
	disabledSurface s.Color
	teal            theme.Tone
	blue            theme.Tone
	indigo          theme.Tone
	purple          theme.Tone
	tealStop        s.Color
	indigoStop      s.Color
	purpleStop      s.Color
	shadow          theme.ShadowSpec
	focus           theme.FocusTokens
}

func resolveTone(native *ui.Theme, t theme.Tone) theme.Tone {
	t.Fill = paintutil.Color(native, t.Fill)
	t.OnFill = paintutil.Color(native, t.OnFill)
	t.Mark = paintutil.Color(native, t.Mark)
	t.Text = paintutil.Color(native, t.Text)
	t.Border = paintutil.Color(native, t.Border)
	t.Surface = paintutil.Color(native, t.Surface)
	return t
}

func resolveReasoningTrackStyle(tok *theme.Tokens, native *ui.Theme) reasoningTrackStyle {
	if tok == nil {
		tok = theme.TokensPtrFor(native)
	}
	res := func(c s.Color) s.Color { return paintutil.Color(native, c) }
	trackRim := res(tok.ControlInsetBorder())
	teal := resolveTone(native, tok.Accent.Teal)
	blue := resolveTone(native, tok.Accent.Blue)
	indigo := resolveTone(native, tok.Accent.Indigo)
	purple := resolveTone(native, tok.Accent.Purple)
	tealStop, indigoStop, purpleStop := teal.Fill, indigo.Fill, purple.Fill
	if tok.Mode != theme.AppearanceLight {
		tealStop, indigoStop, purpleStop = teal.Mark, indigo.Mark, purple.Mark
	}
	focus := tok.Focus
	focus.Ring = res(focus.Ring)
	focus.Halo = res(focus.Halo)
	return reasoningTrackStyle{
		trackSurface:    res(tok.Surface.Inset),
		trackRim:        trackRim,
		controlBorder:   res(tok.Border.Control),
		disabledIcon:    res(tok.Disabled.Icon),
		disabledSurface: res(tok.Disabled.Surface),
		teal:            teal,
		blue:            blue,
		indigo:          indigo,
		purple:          purple,
		tealStop:        tealStop,
		indigoStop:      indigoStop,
		purpleStop:      purpleStop,
		shadow:          tok.Shadow.Subtle,
		focus:           focus,
	}
}
