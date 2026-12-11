package slider

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BasicReasoningSliderOptions configures the neutral discrete reasoning effort
// bar used by models without a custom level renderer.
type BasicReasoningSliderOptions struct {
	Label        string
	Disabled     bool
	ReduceMotion bool
	OnChange     func(id string)
}

var (
	// Use a bounded ease-out duration rather than a velocity-carrying spring so
	// fast flick-and-release drags snap smoothly without flinging the handle
	// outside the track bounds.
	basicReasoningGlideAnim  = ui.Animation{Duration: theme.DurationNormal}
	basicReasoningHandleAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.28}}
)

type basicReasoningPaintScratch struct {
	ticks []slidercore.ReasoningTick
}

// BasicReasoningSlider selects one discrete reasoning effort stop from levels
// using native SliderBase input, keyboard navigation (ArrowLeft/ArrowRight/
// Home/End), and accessibility semantics. It renders a neutral rounded track,
// a flush tonal progress fill, subtle circular tick dots at each model-supplied
// stop, and a prominent narrow vertical handle. When maxed out at the final
// stop of a multi-stop scale, a neutral monochrome pixel field runs an
// accelerating directional pulse stream inside the filled track (frozen to a
// still snapshot when motion is reduced, disabled, or the window is inactive).
// Dragging tracks the pointer continuously and snaps onto the nearest stop on
// release; clicks and keyboard input step along the exact same stops. Keep
// selected non-nil on host state and key the slider before calling. When
// len(levels) == 0, it renders nothing and returns a zero ui.Element. Unknown
// or empty *selected values render unfilled until the user picks a stop.
func BasicReasoningSlider(c *ui.Context, selected *string, levels []ReasoningLevel, o BasicReasoningSliderOptions) ui.Element {
	if selected == nil {
		panic("mila: BasicReasoningSlider requires a non-nil selected pointer")
	}
	// Consume the caller's key even with no stops so it cannot leak onto the
	// following sibling.
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(ReasoningBarGap)
	if len(levels) == 0 {
		root.Hidden(true)
		return ui.Element{}
	}

	selection := bindReasoningSelection(selected, levels, o.OnChange)
	hasSelection := selection.index >= 0

	var control ui.Element
	paintScratch := ui.Local(root, "basic-reasoning-ticks", func() basicReasoningPaintScratch {
		return basicReasoningPaintScratch{}
	})
	root.Children(func() {
		e := selection.track(c, root, o.Label, o.Disabled, slidercore.BasicReasoningTrackInset)
		control = e

		pixels := ui.Local(e, basicReasoningPixelKey{}, func() basicReasoningPixelField {
			return basicReasoningPixelField{}
		})
		watch := paintutil.BindDisabledWatch(c, e)
		disabled := e.IsDisabled() || pixels.disabled
		reduced := motion.Reduced(c, o.ReduceMotion) || disabled
		still := reduced || c.WindowHidden() || !c.WindowActive()
		snap := still || !e.InView()
		focused := e.FocusVisible() && !disabled
		btn, held := e.PressedButton()
		dragging := held && btn == 0 && !disabled
		rtl := c.Direction() == ui.RightToLeft

		targetFrac := selection.fraction()

		layoutW := e.LayoutBounds().W
		px, _, _ := e.PointerPosition()
		var frac float32
		if dragging && len(levels) > 1 && layoutW > 2*slidercore.BasicReasoningTrackInset {
			raw := slidercore.BasicReasoningDragFraction(px, layoutW, slidercore.BasicReasoningTrackInset, rtl)
			frac = e.Jump("basic-reasoning-frac", raw)
		} else if snap {
			frac = e.Jump("basic-reasoning-frac", targetFrac)
		} else {
			frac = e.AnimateTo("basic-reasoning-frac", targetFrac, basicReasoningGlideAnim)
		}
		frac = max(float32(0), min(float32(1), frac))

		targetHandleH := slidercore.BasicReasoningHandleRest
		if dragging && !snap {
			targetHandleH = slidercore.BasicReasoningHandleDrag
		}
		var handleH float32
		if snap {
			handleH = e.Jump("basic-reasoning-handle-h", slidercore.BasicReasoningHandleRest)
		} else {
			handleH = e.AnimateTo("basic-reasoning-handle-h", targetHandleH, basicReasoningHandleAnim)
		}

		tok := theme.TokensOf(c)
		nStops := len(levels)

		atMax := hasSelection && len(levels) > 1 && selection.index == len(levels)-1
		pixels.prepare(c.Now(), e, hasSelection, atMax, still, rtl)
		var pixelPace motion.FramePace
		if !still && pixels.shouldPaint() {
			pixelPace = motion.PaceOf(c, motion.CadenceAmbient)
		}

		baseStyle := resolveBasicReasoningStyle(tok, false)
		disabledStyle := resolveBasicReasoningStyle(tok, true)
		trackRadius := min(tok.Radius.Panel, ReasoningBarTrackHeight/2)
		e.Draw(func(p *ui.Painter, r ui.Rect) {
			paintDisabled, _ := watch.Sample(c, &pixels.disabled)
			if c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			style := baseStyle
			if paintDisabled {
				style = disabledStyle
			}
			geom := slidercore.ComputeReasoningTrack(
				toCoreRect(r),
				ReasoningBarTrackHeight,
				0,
				slidercore.BasicReasoningTrackInset,
				frac,
				rtl, hasSelection, true,
			)
			trackRect := fromCoreRect(geom.TrackRect)

			// 1. Neutral rounded track surface.
			p.Fill(trackRect, style.trackSurface, trackRadius)

			// 2. Flush tonal progress fill + maxed-out neutral pixel-field effect,
			//    both clipped cleanly inside the rounded track.
			if hasSelection && geom.HasFill {
				fillRect := fromCoreRect(geom.FillRect)
				p.Clip(trackRect, trackRadius, func() {
					fillRadius := min(trackRadius, fillRect.W/2)
					p.Fill(fillRect, style.fillColor, fillRadius)
					if pixels.shouldPaint() {
						pixels.baseInk, pixels.litInk, pixels.intensity, pixels.maxAlpha = basicPixelPalette(style.light, style.flatResting, style.secondary, style.primary, style.disabledIcon, paintDisabled)
						pixels.paint(p, trackRect, fillRect, r.Y, paintDisabled || !c.WindowActive(), pixelPace)
					}
				})
			}

			// 3. Theme-aware outer rim drawn over the flush fill.
			p.Stroke(trackRect, style.trackRim, trackRadius, theme.BorderWidthBase)

			// 4. Circular stop ticks along the exact inset stop centers, using
			//    distinct filled/unfilled tokens so dots remain legible even in HC.
			paintScratch.ticks = slidercore.AppendReasoningTicks(paintScratch.ticks[:0], geom, nStops, slidercore.BasicReasoningTickSize, frac, rtl, hasSelection)
			for _, tk := range paintScratch.ticks {
				dotColor := style.tickUnfilled
				if tk.InFill {
					dotColor = style.tickFilled
				}
				p.Fill(fromCoreRect(tk.Rect), dotColor, tk.Radius)
			}

			// 5. Prominent narrow vertical pill handle (4 DIP wide, 15->19 DIP tall inside the 24 DIP track).
			if hasSelection {
				handleRect := fromCoreRect(slidercore.BasicReasoningHandleRect(geom, slidercore.BasicReasoningHandleWidth, handleH))
				p.Fill(handleRect, style.handleColor, slidercore.BasicReasoningHandleWidth/2)
			}

			// 6. Keyboard focus outline around the rounded track.
			if focused && !paintDisabled {
				paintSliderFocus(p, trackRect, trackRadius, style.focus)
			}
		})

		// 7. Adaptive stop labels / compact active readout below the track.
		renderReasoningLabels(c, root, reasoningLabelStyle{
			key:      "basic-reasoning-labels",
			inset:    slidercore.BasicReasoningTrackInset,
			edgePull: slidercore.BasicReasoningEdgePull,
		}, selection, layoutW, disabled, tok)
	})
	return control
}

type basicReasoningStyle struct {
	trackSurface ui.Color
	trackRim     ui.Color
	fillColor    ui.Color
	handleColor  ui.Color
	tickUnfilled ui.Color
	tickFilled   ui.Color
	disabledIcon ui.Color
	secondary    ui.Color
	primary      ui.Color
	focus        theme.FocusTokens
	light        bool
	flatResting  bool
}

func resolveBasicReasoningStyle(tok theme.Tokens, disabled bool) basicReasoningStyle {
	s := basicReasoningStyle{
		trackSurface: tok.Surface.Inset,
		trackRim:     tok.Border.Control,
		fillColor:    tok.Status.Neutral.SurfacePressed,
		handleColor:  tok.Text.Primary,
		tickUnfilled: tok.Border.Control,
		tickFilled:   tok.Text.Muted,
		disabledIcon: tok.Disabled.Icon,
		secondary:    tok.Text.Secondary,
		primary:      tok.Text.Primary,
		focus:        tok.Focus,
		light:        tok.Mode == theme.AppearanceLight,
		flatResting:  tok.Traits.FlatRestingSurfaces,
	}
	if tok.HighContrast {
		s.tickUnfilled, s.tickFilled = tok.Text.Secondary, tok.Text.Primary
	}
	if disabled {
		s.trackSurface, s.trackRim = tok.Disabled.Surface, tok.Disabled.Border
		s.fillColor, s.handleColor = tok.Disabled.Border, tok.Disabled.Icon
		s.tickUnfilled, s.tickFilled = tok.Disabled.Border, tok.Disabled.Icon
	}
	return s
}
