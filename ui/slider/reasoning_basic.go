package slider

import (
	"time"

	"github.com/egoist/mygo/ui"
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

const (
	basicReasoningTrackHeight float32 = ReasoningBarTrackHeight
	basicReasoningTrackInset  float32 = 10
	basicReasoningTickSize    float32 = 4
	basicReasoningHandleWidth float32 = 4
	basicReasoningHandleRest  float32 = 15
	basicReasoningHandleDrag  float32 = 19
	basicReasoningEdgePull    float32 = 8
)

var (
	// Use a bounded ease-out duration rather than a velocity-carrying spring so
	// fast flick-and-release drags snap smoothly without flinging the handle
	// outside the track bounds.
	basicReasoningGlideAnim  = ui.Animation{Duration: theme.DurationNormal}
	basicReasoningHandleAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.28}}
)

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
	root.Children(func() {
		e := selection.track(c, root, o.Label, o.Disabled, basicReasoningTrackInset)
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
		if dragging && len(levels) > 1 && layoutW > 2*basicReasoningTrackInset {
			raw := (px - basicReasoningTrackInset) / (layoutW - 2*basicReasoningTrackInset)
			if raw < 0 {
				raw = 0
			} else if raw > 1 {
				raw = 1
			}
			if rtl {
				raw = 1 - raw
			}
			frac = e.Jump("basic-reasoning-frac", raw)
		} else if snap {
			frac = e.Jump("basic-reasoning-frac", targetFrac)
		} else {
			frac = e.AnimateTo("basic-reasoning-frac", targetFrac, basicReasoningGlideAnim)
		}
		frac = max(float32(0), min(float32(1), frac))

		targetHandleH := basicReasoningHandleRest
		if dragging && !snap {
			targetHandleH = basicReasoningHandleDrag
		}
		var handleH float32
		if snap {
			handleH = e.Jump("basic-reasoning-handle-h", basicReasoningHandleRest)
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
		trackRadius := min(tok.Radius.Panel, basicReasoningTrackHeight/2)
		e.Draw(func(p *ui.Painter, r ui.Rect) {
			paintDisabled, _ := watch.Sample(c, &pixels.disabled)
			if c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			style := baseStyle
			if paintDisabled {
				style = disabledStyle
			}
			trackY := r.Y + (r.H-basicReasoningTrackHeight)/2
			trackRect := ui.Rect{
				X: r.X,
				Y: trackY,
				W: r.W,
				H: basicReasoningTrackHeight,
			}

			// 1. Neutral rounded track surface.
			p.Fill(trackRect, style.trackSurface, trackRadius)

			// 2. Inset stop geometry (10 DIP from each edge, matching the 4-DIP handle).
			inset := min(basicReasoningTrackInset, r.W/2)
			centerLeft := trackRect.X + inset
			centerSpan := max(0, trackRect.W-2*inset)
			logicalFrac := frac
			if rtl {
				logicalFrac = 1 - frac
			}
			handleCX := centerLeft + logicalFrac*centerSpan
			trackCY := trackRect.Y + trackRect.H/2

			// 3. Flush tonal progress fill + maxed-out neutral pixel-field effect,
			//    both clipped cleanly inside the rounded track.
			var fillRect ui.Rect
			if hasSelection {
				if rtl {
					leftEdge := max(trackRect.X, handleCX-inset)
					if frac >= 0.995 {
						leftEdge = trackRect.X
					}
					fillRect = ui.Rect{X: leftEdge, Y: trackRect.Y, W: max(0, trackRect.X+trackRect.W-leftEdge), H: trackRect.H}
				} else {
					rightEdge := min(trackRect.X+trackRect.W, handleCX+inset)
					if frac >= 0.995 {
						rightEdge = trackRect.X + trackRect.W
					}
					fillRect = ui.Rect{X: trackRect.X, Y: trackRect.Y, W: max(0, rightEdge-trackRect.X), H: trackRect.H}
				}
				if fillRect.W > 0 {
					p.Clip(trackRect, trackRadius, func() {
						fillRadius := min(trackRadius, fillRect.W/2)
						p.Fill(fillRect, style.fillColor, fillRadius)
						if pixels.shouldPaint() {
							pixels.baseInk, pixels.litInk, pixels.intensity, pixels.maxAlpha = basicPixelPalette(style.light, style.flatResting, style.secondary, style.primary, style.disabledIcon, paintDisabled)
							pixels.paint(p, trackRect, fillRect, r.Y, paintDisabled || !c.WindowActive(), pixelPace)
						}
					})
				}
			}

			// 3b. Theme-aware outer rim drawn over the flush fill.
			p.Stroke(trackRect, style.trackRim, trackRadius, theme.BorderWidthBase)

			// 4. Circular stop ticks along the exact inset stop centers, using
			//    distinct filled/unfilled tokens so dots remain legible even in HC.
			tickR := basicReasoningTickSize / 2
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
				inFill := hasSelection && fillRect.W > 0 && tx >= fillRect.X && tx <= fillRect.X+fillRect.W
				dotColor := style.tickUnfilled
				if inFill {
					dotColor = style.tickFilled
				}
				dot := ui.Rect{X: tx - tickR, Y: trackCY - tickR, W: basicReasoningTickSize, H: basicReasoningTickSize}
				p.Fill(dot, dotColor, tickR)
			}

			// 5. Prominent narrow vertical pill handle (4 DIP wide, 15->19 DIP tall inside the 24 DIP track).
			if hasSelection {
				clampedH := min(handleH, max(4, trackRect.H-4))
				handleRect := ui.Rect{
					X: handleCX - basicReasoningHandleWidth/2,
					Y: trackCY - clampedH/2,
					W: basicReasoningHandleWidth,
					H: clampedH,
				}
				p.Fill(handleRect, style.handleColor, basicReasoningHandleWidth/2)
			}

			// 6. Keyboard focus outline around the rounded track.
			if focused && !paintDisabled {
				paintSliderFocus(p, trackRect, trackRadius, style.focus)
			}
		})

		// 7. Adaptive stop labels / compact active readout below the track.
		renderReasoningLabels(c, reasoningLabelStyle{
			key:      "basic-reasoning-labels",
			inset:    basicReasoningTrackInset,
			edgePull: basicReasoningEdgePull,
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
