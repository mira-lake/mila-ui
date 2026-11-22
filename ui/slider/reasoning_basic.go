package slider

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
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
	basicReasoningControlHeight float32 = ReasoningBarControlHeight
	basicReasoningTrackHeight   float32 = ReasoningBarTrackHeight
	basicReasoningTrackRadius   float32 = 7
	basicReasoningTrackInset    float32 = 10
	basicReasoningFillInsetX    float32 = 2
	basicReasoningFillInsetY    float32 = 1
	basicReasoningFillPad       float32 = basicReasoningTrackInset - basicReasoningFillInsetX
	basicReasoningTickSize      float32 = 4
	basicReasoningHandleWidth   float32 = 4
	basicReasoningHandleRest    float32 = 15
	basicReasoningHandleDrag    float32 = 19
	basicReasoningLabelHeight   float32 = ReasoningBarLabelHeight
	basicReasoningLabelGap      float32 = 8
	basicReasoningEdgePull      float32 = 8
	basicReasoningFallbackWidth float32 = 280
)

var (
	basicReasoningGlideAnim  = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0}}
	basicReasoningHandleAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.28}}
)

type basicReasoningLocalState struct {
	numeric float64
}

// BasicReasoningSlider selects one discrete reasoning effort stop from levels
// using native SliderBase input, keyboard navigation (ArrowLeft/ArrowRight/
// Home/End), and accessibility semantics. It renders a neutral rounded track,
// an inset tonal progress fill, subtle circular tick dots at each model-supplied
// stop, and a prominent narrow vertical handle. Dragging tracks the pointer
// continuously and snaps onto the nearest stop on release; clicks and keyboard
// input step along the exact same stops. Keep selected non-nil on host state
// and key the slider before calling. When len(levels) == 0, it renders nothing
// and returns a zero ui.Element. Unknown or empty *selected values render
// unfilled until the user picks a stop.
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

	selectedIdx := -1
	for i, lvl := range levels {
		if lvl.ID == *selected && lvl.ID != "" {
			selectedIdx = i
			break
		}
	}
	hasSelection := selectedIdx >= 0

	var control ui.Element
	local := ui.Local(root, "basic-reasoning-val", func() basicReasoningLocalState {
		return basicReasoningLocalState{}
	})
	root.Children(func() {
		keySliderControl(c, root, selected, o.Disabled)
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
			FillWidth().MinWidth(2*basicReasoningTrackInset + 16).Height(basicReasoningControlHeight).
			PaddingX(basicReasoningTrackInset).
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
		rtl := c.Direction() == ui.RightToLeft

		targetFrac := float32(0)
		if hasSelection {
			if len(levels) == 1 {
				targetFrac = 1
			} else {
				targetFrac = float32(selectedIdx) / float32(len(levels)-1)
			}
		}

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
		} else if reduced {
			frac = e.Jump("basic-reasoning-frac", targetFrac)
		} else {
			frac = e.AnimateTo("basic-reasoning-frac", targetFrac, basicReasoningGlideAnim)
		}

		targetHandleH := basicReasoningHandleRest
		if dragging && !reduced {
			targetHandleH = basicReasoningHandleDrag
		}
		var handleH float32
		if reduced {
			handleH = e.Jump("basic-reasoning-handle-h", basicReasoningHandleRest)
		} else {
			handleH = e.AnimateTo("basic-reasoning-handle-h", targetHandleH, basicReasoningHandleAnim)
		}

		tok := theme.TokensFor(c.Theme())
		trackSurface := tok.Surface.Inset
		trackRim := tok.Border.Subtle
		if tok.HighContrast || tok.Mode == theme.AppearanceBlack {
			trackRim = tok.Border.Control
		}
		fillColor := tok.Status.Neutral.SurfacePressed
		if tok.HighContrast {
			fillColor = tok.Border.Base
		}
		tickColor := tok.Border.Control
		if tok.HighContrast {
			tickColor = tok.Border.Strong
		}
		handleColor := tok.Text.Primary
		if disabled {
			trackSurface = tok.Disabled.Surface
			trackRim = tok.Disabled.Border
			fillColor = tok.Disabled.Border
			tickColor = tok.Disabled.Border
			handleColor = tok.Disabled.Icon
		}
		nStops := len(levels)

		e.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			trackY := r.Y + (r.H-basicReasoningTrackHeight)/2
			trackRect := ui.Rect{
				X: r.X,
				Y: trackY,
				W: r.W,
				H: basicReasoningTrackHeight,
			}
			trackRadius := min(basicReasoningTrackRadius, basicReasoningTrackHeight/2)

			// 1. Neutral rounded track with theme-aware rim (crisp on OLED/HC).
			p.Fill(trackRect, trackSurface, trackRadius)
			p.Stroke(trackRect, trackRim, trackRadius, theme.BorderWidthBase)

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

			// 3. Inset tonal progress fill enclosing the narrow vertical handle at both ends.
			if hasSelection {
				innerLeft := trackRect.X + basicReasoningFillInsetX
				innerRight := trackRect.X + trackRect.W - basicReasoningFillInsetX
				innerY := trackRect.Y + basicReasoningFillInsetY
				innerH := max(0, trackRect.H-2*basicReasoningFillInsetY)
				if innerRight > innerLeft && innerH > 0 {
					innerClip := ui.Rect{X: innerLeft, Y: innerY, W: innerRight - innerLeft, H: innerH}
					innerRadius := min(max(0, trackRadius-1), innerH/2)
					var fillRect ui.Rect
					if rtl {
						leftEdge := max(innerLeft, handleCX-basicReasoningFillPad)
						if frac >= 0.995 {
							leftEdge = innerLeft
						}
						fillRect = ui.Rect{X: leftEdge, Y: innerY, W: max(0, innerRight-leftEdge), H: innerH}
					} else {
						rightEdge := min(innerRight, handleCX+basicReasoningFillPad)
						if frac >= 0.995 {
							rightEdge = innerRight
						}
						fillRect = ui.Rect{X: innerLeft, Y: innerY, W: max(0, rightEdge-innerLeft), H: innerH}
					}
					if fillRect.W > 0 {
						p.Clip(innerClip, innerRadius, func() {
							fillRadius := min(innerRadius, fillRect.W/2)
							p.Fill(fillRect, fillColor, fillRadius)
						})
					}
				}
			}

			// 4. Low-contrast circular stop ticks along the exact inset stop centers.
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
				dot := ui.Rect{X: tx - tickR, Y: trackCY - tickR, W: basicReasoningTickSize, H: basicReasoningTickSize}
				p.Fill(dot, tickColor, tickR)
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
				p.Fill(handleRect, handleColor, basicReasoningHandleWidth/2)
			}

			// 6. Keyboard focus outline around the rounded track.
			if focused {
				paintSliderFocus(p, trackRect, trackRadius, tok.Focus)
			}
		})

		// 7. Adaptive stop labels / compact active readout below the track.
		renderBasicReasoningLabels(c, levels, selected, selectedIdx, hasSelection, layoutW, o.Disabled, tok, o.OnChange)
	})
	return control
}

func basicReasoningStopDisplayText(lvl ReasoningLevel) string {
	if lvl.ShortLabel != "" {
		return lvl.ShortLabel
	}
	return lvl.Label
}

func basicReasoningStopFullText(lvl ReasoningLevel) string {
	if lvl.Label != "" {
		return lvl.Label
	}
	return lvl.ShortLabel
}

func basicReasoningLabelsFit(c *ui.Context, levels []ReasoningLevel, trackW, labelFont float32) (bool, []float32) {
	n := len(levels)
	widths := make([]float32, n)
	font := c.Theme().Font
	for i, lvl := range levels {
		w, _ := c.MeasureText(0, ui.Span{
			Text:   basicReasoningStopDisplayText(lvl),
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
		measureW = basicReasoningFallbackWidth
	}
	inset := min(basicReasoningTrackInset, measureW/2)
	span := max(0, measureW-2*inset)
	var prevRight float32
	for i := range n {
		w := widths[i]
		var left, right float32
		switch i {
		case 0:
			left = max(0, inset-basicReasoningEdgePull)
			right = left + w
		case n - 1:
			right = min(measureW, measureW-inset+basicReasoningEdgePull)
			left = right - w
		default:
			cx := inset + span*float32(i)/float32(n-1)
			left = cx - w/2
			right = cx + w/2
		}
		if left < -1 || right > measureW+1 {
			return false, widths
		}
		if i > 0 && prevRight+basicReasoningLabelGap > left {
			return false, widths
		}
		prevRight = right
	}
	return true, widths
}

func renderBasicReasoningLabels(
	c *ui.Context,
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
	fits, measured := basicReasoningLabelsFit(c, levels, trackW, labelFont)

	c.Key("basic-reasoning-labels")
	if !fits {
		activeText := "—"
		stepText := fmt.Sprintf("0 / %d", len(levels))
		if hasSelection {
			activeText = basicReasoningStopFullText(levels[selectedIdx])
			stepText = fmt.Sprintf("%d / %d", selectedIdx+1, len(levels))
		}
		primaryColor := tok.Text.Primary
		mutedColor := tok.Text.Muted
		if disabled {
			primaryColor = tok.Disabled.Text
			mutedColor = tok.Disabled.Text
		}
		ui.Row(c).FillWidth().MinWidth(0).Height(basicReasoningLabelHeight).PaddingX(2).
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

	ui.Box(c).FillWidth().Height(basicReasoningLabelHeight).PaddingX(basicReasoningTrackInset).Children(func() {
		ui.Box(c).FillWidth().Height(basicReasoningLabelHeight).Children(func() {
			for i, lvl := range levels {
				c.Key(lvl.ID)
				at := float32(0)
				if len(levels) == 1 {
					at = 0.5
				} else {
					at = float32(i) / float32(len(levels)-1)
				}
				text := basicReasoningStopDisplayText(lvl)
				accName := basicReasoningStopFullText(lvl)
				slotW := max(28, measured[i]+8)
				active := i == selectedIdx
				color := tok.Text.Muted
				weight := 400
				if active {
					weight = 600
					color = tok.Text.Primary
				}
				if disabled {
					color = tok.Disabled.Text
				}
				btn := ui.ButtonBase(c).Absolute().Top(0).StartPercent(at * 100).
					Width(slotW).Height(basicReasoningLabelHeight).MarginStart(-slotW / 2).
					TabStop(false).Disabled(disabled).
					Label(accName).AlignItems(ui.Center).Justify(ui.Center)
				if lvl.Label != "" && lvl.Label != text {
					btn.Tooltip(lvl.Label)
				}
				textAlign := ui.Center
				if len(levels) > 1 {
					if i == 0 {
						btn.MarginStart(-basicReasoningEdgePull).Justify(ui.Start)
						textAlign = ui.Start
					} else if i == len(levels)-1 {
						btn.MarginStart(-slotW + basicReasoningEdgePull).Justify(ui.End)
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
