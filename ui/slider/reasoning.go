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
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ReasoningLevel describes one discrete stop along a ReasoningSlider or
// BasicReasoningSlider. Set Ultra on peak-tier stops (such as "ultra" or "max")
// to enable the blue-violet gradient track, ambient glow, and drifting
// particles on ReasoningSlider.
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
// ReasoningSlider treats the effective speed as ReasoningSpeedFast. Reactive
// *Func fields take precedence over their static counterparts.
type ReasoningSliderOptions struct {
	Label            string
	LabelFunc        func() string
	Fast             bool
	FastFunc         func() bool
	Speed            ReasoningSpeed
	SpeedFunc        func() ReasoningSpeed
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OnChange         func(id string)
	// SelectedFunc optionally returns the live selection signal across owner swaps.
	SelectedFunc func() *ui.Signal[string]
}

// Unified vertical geometry contract shared by every reasoning bar
// (BasicReasoningSlider and ReasoningSlider). Keeping these exact dimensions
// prevents vertical layout jumps when switching models.
const (
	ReasoningBarControlHeight float32 = 36
	ReasoningBarTrackHeight   float32 = 24
	ReasoningBarGap           float32 = 6
	ReasoningBarLabelHeight   float32 = 18
	ReasoningBarTotalHeight   float32 = ReasoningBarControlHeight + ReasoningBarGap + ReasoningBarLabelHeight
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

	readSelSig, selSigDyn, selFallback := resolveStringSignal(selected, o.SelectedFunc)
	readDis, _ := readers.Option(o.Disabled, o.DisabledFunc)
	readFast, _ := readers.Option(o.Fast, o.FastFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)
	pace := motion.PaceOf(motion.CadenceAmbient)

	readSpeed := func() ReasoningSpeed {
		sp := o.Speed
		if o.SpeedFunc != nil {
			sp = o.SpeedFunc()
		}
		return ReasoningSpeed(slidercore.EffectiveReasoningSpeed(int(sp), readFast()))
	}
	speedMemo := readers.Memo(readSpeed)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(ReasoningBarGap),
	)
	if levelsDyn {
		root.Hidden(func() bool { return len(readLevels()) == 0 })
	}

	var control ui.Element
	stream := &reasoningStreamState{}

	root.Children(func() {
		initSel := ui.Untrack(readSelSig).Peek()
		initIdx := findReasoningIndex(initLevels, initSel)
		initHasSel := initIdx >= 0
		initUltra := initHasSel && initLevels[initIdx].Ultra
		initSpeed := speedMemo.Peek()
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

		e, probe, rtlReader, draggingSig, selectID := mountReasoningTrack(
			c, readSelSig, selSigDyn, selFallback, readLevels, levelsDyn,
			o.Label, o.LabelFunc, o.Disabled, o.DisabledFunc, readDis,
			slidercore.ReasoningInset, o.OnChange, reasoningTrackHooks{transitions: []*ui.Animated{fracAnim, thumbAnim, ultraAnim, ultrafastAnim, particleAnim}},
		)
		control = e

		inView := e.InView(ui.InViewOptions{})
		winActive := c.WindowActive()
		winHidden := c.WindowHidden()
		pacer := newAmbientPacer(c, e)
		paintutil.RepaintOnWindowState(e)

		// Pure-paint repaint trigger for animated visual channels.
		readers.WatchSnapshot(func() [5]float32 {
			return [5]float32{
				fracAnim.Get(),
				thumbAnim.Get(),
				ultraAnim.Get(),
				ultrafastAnim.Get(),
				particleAnim.Get(),
			}
		}, func(_, _ [5]float32) {
			e.Repaint()
		})

		type visualSnap struct {
			count        int
			hasSel       bool
			isUltra      bool
			speed        ReasoningSpeed
			frac         float32
			dragging     bool
			disabled     bool
			reduced      bool
			inView       bool
			windowHidden bool
			windowActive bool
			focusVis     bool
			tok          *theme.Tokens
		}
		readers.WatchSnapshot(func() visualSnap {
			curLevels := readLevels()
			curSel := readSelSig().Get()
			idx := findReasoningIndex(curLevels, curSel)
			hasSel := idx >= 0
			isUltra := hasSel && idx < len(curLevels) && curLevels[idx].Ultra
			sp := speedMemo.Get()
			dis := readDis() || probe.IsDisabledSync()
			return visualSnap{
				count:        len(curLevels),
				hasSel:       hasSel,
				isUltra:      isUltra,
				speed:        sp,
				frac:         slidercore.ReasoningSelectionFraction(idx, len(curLevels)),
				dragging:     draggingSig.Get() && !dis,
				disabled:     dis,
				reduced:      reduced.Get(),
				inView:       inView.Get(),
				windowHidden: winHidden.Get(),
				windowActive: winActive.Get(),
				focusVis:     e.FocusVisible(),
				tok:          probe.Tokens().Get(),
			}
		}, func(vs, _ visualSnap) {
			paintCount = vs.count
			paintHasSel = vs.hasSel
			paintIsUltra = vs.isUltra
			paintSpeed = vs.speed

			isUltrafast := vs.speed == ReasoningSpeedUltrafast
			hasSpeed := vs.speed != ReasoningSpeedStandard
			still := vs.reduced || vs.disabled || vs.windowHidden || !vs.windowActive
			snap := still || !vs.inView

			targetThumb := slidercore.ReasoningThumbRest
			if vs.dragging {
				targetThumb = slidercore.ReasoningThumbDrag
			}
			targetUltra := float32(0)
			if vs.isUltra {
				targetUltra = 1
			}
			targetUltrafast := float32(0)
			if isUltrafast {
				targetUltrafast = 1
			}
			targetParticles := float32(0)
			if vs.hasSel && (vs.isUltra || hasSpeed) {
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
			drive(fracAnim, vs.frac, reasoningSlideAnim)
			drive(thumbAnim, targetThumb, reasoningThumbAnim)
			drive(ultraAnim, targetUltra, reasoningFadeAnim)
			drive(ultrafastAnim, targetUltrafast, reasoningFadeAnim)
			drive(particleAnim, targetParticles, reasoningFadeAnim)

			if (!hasSpeed && !vs.isUltra) || !vs.hasSel || snap {
				stream.core.Stop()
				pacer.stop()
			}
			if !vs.windowHidden && vs.inView {
				e.Repaint()
			}
		})

		e.Draw(func(p *ui.Painter, r ui.Rect) {
			if winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
				stream.core.Stop()
				pacer.stop()
				return
			}
			levelCount := paintCount
			if levelCount == 0 {
				stream.core.Stop()
				pacer.stop()
				return
			}
			hasSelection := paintHasSel
			isUltra := paintIsUltra
			hasSpeed := paintSpeed != ReasoningSpeedStandard

			paintDisabled := ui.Untrack(readDis) || p.Disabled()
			reduceMotion := reduced.Peek()
			tok := paintutil.PaintTokens(probe.Tokens().Base.Peek(), p.Theme())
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
									pacer.request(p, pace.Peek())
								}
								stream.paintParticles(p, trackRect, fillRect, hasSpeed, rtl, particleAlpha, ultrafastBlend, style.blue.OnFill)
							}
						})
					})
				}
			}
			if !scheduledNext {
				pacer.stop()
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
		mountReasoningLabels(c, e, probe, reasoningLabelStyle{
			inset:       slidercore.ReasoningInset,
			edgePull:    12,
			ultraAccent: true,
		}, readSelSig, readLevels, readDis, selectID)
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
