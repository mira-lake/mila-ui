package slider

import (
	"math"
	"slices"
	"strconv"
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

// SliderMark names a position on the numerical scale. Use sparse, short labels
// that remain distinct at the consuming layout's narrowest width.
type SliderMark struct {
	// Value is the numeric position along the slider scale where this mark sits.
	Value float64
	// Label is the short caption displayed beneath Value.
	Label string
}

// Options configures a horizontal precision slider or dual-thumb range slider.
// Step zero is continuous; a positive Step divides Max-Min into equal
// intervals, including both ends. Marks label positions without changing the
// allowed values. Icons decorate the endpoints; Label supplies the control's
// accessible name. Disable the slider by chaining Disabled on the returned
// element or an ancestor; reduced motion follows theme.WithReducedMotion.
type Options struct {
	// Label supplies the accessible name for the slider control.
	Label prop.Text
	// Step sets the discrete step interval; zero selects continuous adjustment.
	Step float64
	// Marks labels positions along the scale without changing allowed values.
	Marks []SliderMark
	// StartIcon optionally decorates the leading endpoint of the slider row.
	StartIcon *ui.SVG
	// EndIcon optionally decorates the trailing endpoint of the slider row.
	EndIcon *ui.SVG
	// OnChange runs when user interaction updates the bound value signal.
	OnChange func()
	// FormatBubble formats the value shown in the floating bubble while
	// dragging or adjusting with the keyboard. When nil, the value is
	// formatted automatically from the step and range precision.
	FormatBubble func(float64) string
	// HideBubble disables the floating value bubble while keeping the
	// precision track and hollow ring thumb.
	HideBubble bool
}

// Slider sets a caller-owned value with a precision monochrome track, hollow
// ring thumb, and an inverse value bubble during active drag or keyboard
// adjustment. It returns the focusable slider control with RoleSlider
// accessibility, pointer/keyboard behavior, and OnChange notifications. Bounds
// must be finite with min < max, and Step must be zero or a positive divisor
// of max-min.
func Slider(value *ui.Signal[float64], minVal, maxVal float64, o Options) ui.Element {
	c := ui.Current()
	marks := slices.Clone(o.Marks)
	checkSliderBoundsValues(minVal, maxVal, o.Step, marks)

	valSig := value
	if valSig == nil {
		valSig = ui.NewSignal(minVal).OwnedWrite()
	}
	reduced := motion.Reduced()
	ticks := slidercore.TickCount(minVal, maxVal, o.Step)
	accStep := accessStepFor(minVal, maxVal, o.Step)
	heightFactor := float32(5)
	if ticks > 0 {
		heightFactor = 7
	}

	return sliderLayout(minVal, maxVal, marks, o.StartIcon, o.EndIcon, func() (ui.Element, ui.Reader[*theme.Tokens], ui.Reader[bool]) {
		control := ui.Box().
			Focusable().
			Role(ui.RoleSlider).
			Orientation(ui.Horizontal).
			FocusRing(false).
			DimDisabled(false)

		bindPropLabel(control, o.Label)
		if o.OnChange != nil {
			control.OnChange(o.OnChange)
		}

		baseTokens := theme.TokensOf()
		tokens := paintutil.ObserveTheme(control)
		disReader, isDisabled := observeControlDisabled(control)
		rtlReader := mount.WatchRTL(c, control, func(bool) {
			control.Repaint()
		})
		inView := control.InView(ui.InViewOptions{})
		ctrlSize := control.Size()
		winActive := c.WindowActive()
		winHidden := c.WindowHidden()
		winSize := c.Size()
		paintutil.RepaintOnWindowState(control)

		hoverAnim := ui.NewAnimated(0, precisionThumbAnim)
		activeAnim := ui.NewAnimated(0, precisionThumbAnim)
		springInit := false
		readers.WatchUint64(func() uint64 {
			return uint64(math.Float32bits(hoverAnim.Get()))<<32 | uint64(math.Float32bits(activeAnim.Get()))
		}, func(_, _ uint64) {
			if springInit {
				control.Repaint()
			}
			springInit = true
		})

		pressedSig := ui.NewSignal(false).OwnedWrite()
		hoveredSig := ui.NewSignal(false).OwnedWrite()
		keyStepRevSig := ui.NewSignal(uint64(0)).OwnedWrite()

		var (
			activeDrag      bool
			hasLastOwnWrite bool
			lastOwnWrite    float64
			seenInView      bool
			pendingKeyStep  bool
			keyStepAt       time.Time
		)

		curInset := func() float32 {
			return paintutil.NativeSpace(tokens.Peek(), 2.5)
		}

		retireDrag := func() {
			if activeDrag {
				activeDrag = false
				pressedSig.Set(false)
			}
		}

		applyUserValue := func(next float64) {
			cur := valSig.Peek()
			if slidercore.SameFloat(cur, next) {
				return
			}
			lastOwnWrite = next
			hasLastOwnWrite = true
			valSig.Set(next)
			control.SetChanged()
		}

		control.Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Shrink(1),
			s.Height(func() float32 { return paintutil.NativeSpace(tokens.Get(), heightFactor) }),
		)

		paintutil.HoverLayer(control, 0, func(in bool) {
			hoveredSig.Set(in)
		}, nil)

		control.OnFocus(func(in bool) {
			if !in && activeDrag {
				retireDrag()
			}
			control.Repaint()
		})

		control.OnPressOutside(func() {
			if activeDrag {
				retireDrag()
			}
		})

		control.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					if activeDrag {
						retireDrag()
					}
					return
				}
				if isDisabled() {
					return
				}
				activeDrag = true
				pressedSig.Set(true)
				lx, _, _ := sliderPointerLocal(control, ev)
				next := valueAtTrackX(lx, control.LayoutBounds().W, curInset(), rtlReader.Peek(), minVal, maxVal, o.Step)
				applyUserValue(next)
			case ui.PointerMove:
				if !activeDrag || ev.Button != 0 {
					return
				}
				if isDisabled() {
					retireDrag()
					return
				}
				lx, _, _ := sliderPointerLocal(control, ev)
				next := valueAtTrackX(lx, control.LayoutBounds().W, curInset(), rtlReader.Peek(), minVal, maxVal, o.Step)
				applyUserValue(next)
			case ui.PointerRelease:
				if !activeDrag || ev.Button != 0 {
					retireDrag()
					return
				}
				if !isDisabled() {
					lx, _, _ := sliderPointerLocal(control, ev)
					next := valueAtTrackX(lx, control.LayoutBounds().W, curInset(), rtlReader.Peek(), minVal, maxVal, o.Step)
					applyUserValue(next)
				}
				retireDrag()
			case ui.PointerCancel:
				retireDrag()
			}
		})

		control.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || isDisabled() {
				return false
			}
			action, ok := sliderKeyAction(ev.Key, rtlReader.Peek())
			if !ok {
				return false
			}
			if activeDrag {
				retireDrag()
			}
			pendingKeyStep = true
			keyStepAt = c.Now()
			keyStepRevSig.Set(keyStepRevSig.Peek() + 1)

			if next, changed := singleApplyKey(valSig.Peek(), minVal, maxVal, o.Step, action); changed {
				applyUserValue(next)
			}
			return true
		})

		// Watch value changes (nil equality handles same-batch host rejection).
		readers.WatchFunc(valSig.Get, func(val, _ float64) {
			if activeDrag && hasLastOwnWrite && !slidercore.SameFloat(val, lastOwnWrite) {
				retireDrag()
			}
			lastOwnWrite = val
			hasLastOwnWrite = true
			control.Range(minVal, maxVal, finiteRangeNow(val, minVal, maxVal))
			control.Step(accStep)
			control.Repaint()
		}, nil)

		// Watch interruptions (disable, hidden, offscreen) to retire active drag.
		interruptInit := false
		readers.WatchInt(func() int {
			bits := 0
			if disReader.Get() {
				bits |= 1
			}
			if inView.Get() {
				bits |= 2
			}
			if winHidden.Get() {
				bits |= 4
			}
			return bits
		}, func(bits, prev int) {
			dis, iv, wh := bits&1 != 0, bits&2 != 0, bits&4 != 0
			if iv {
				seenInView = true
			}
			if dis || wh || (seenInView && !iv) {
				retireDrag()
			}
			if interruptInit && (bits&1) != (prev&1) && prev&2 != 0 && iv && !wh {
				control.Repaint()
			}
			interruptInit = true
		})

		bubble := newSliderBubbleController(c, control, baseTokens)

		// Watch thumb animation targets and floating bubble state.
		var (
			curVal      float64
			curLabel    string
			curDis      bool
			curVis      bool
			curWinAct   bool
			curReduced  bool
			curPressed  bool
			curHovered  bool
			curFocused  bool
			curFocusVis bool
			curRTL      bool
			curWidth    float32
			wasVis      bool
			visualInit  bool
		)
		readers.WatchFunc(func() uint64 {
			val := valSig.Get()
			dis := disReader.Get()
			iv := inView.Get()
			wh := winHidden.Get()
			wa := winActive.Get()
			red := reduced.Get()
			pressed := pressedSig.Get() && !dis && iv && !wh && wa
			hovered := hoveredSig.Get() && !dis && wa
			hasFocus := control.Focused() && !dis && wa
			focusVis := control.FocusVisible() && !dis && wa
			rtl := rtlReader.Get()
			sz := ctrlSize.Get()
			_ = winSize.Get()
			tokStamp := paintutil.TokenStamp(tokens.Get())
			_ = keyStepRevSig.Get()
			_ = bubble.keyStepTickSig.Get()

			var label string
			if !o.HideBubble && !dis {
				label = slidercore.FormatBubbleValue(val, minVal, maxVal, o.Step, o.FormatBubble)
			}

			curVal = val
			curLabel = label
			curDis = dis
			curVis = iv && !wh
			curWinAct = wa
			curReduced = red
			curPressed = pressed
			curHovered = hovered
			curFocused = hasFocus
			curFocusVis = focusVis
			curRTL = rtl
			curWidth = sz.Width

			h := uint64(14695981039346656037)
			h = hashFloat64(h, val)
			h = hashMix(h, hashBoolBits(dis, wa, pressed, hovered, focusVis, rtl))
			h = hashMix(h, tokStamp)
			return h
		}, func(repaintKey, prevKey uint64) {
			ksFired := pendingKeyStep
			ksAt := keyStepAt
			pendingKeyStep = false

			tok := tokens.Peek()
			inset := paintutil.NativeSpace(tok, 2.5)
			visFrac := slidercore.VisualFraction(curVal, minVal, maxVal, curRTL)
			localX := slidercore.ThumbCenterX(0, curWidth, inset, visFrac)
			pal := resolvePrecisionPalette(tok, tok.Native, curDis)

			bf := bubble.update(bubbleUpdateInput{
				now:          c.Now(),
				hideBubble:   o.HideBubble,
				reduced:      curReduced,
				disabled:     curDis,
				visible:      curVis,
				windowActive: curWinAct,
				pressed:      curPressed,
				focusVisible: curFocusVis,
				hasFocus:     curFocused,
				keyStepFired: ksFired,
				keyStepAt:    ksAt,
				value:        curVal,
				minVal:       minVal,
				maxVal:       maxVal,
				step:         o.Step,
				thumbIdx:     0,
				localX:       localX,
				cy:           inset,
				label:        curLabel,
				tok:          tok,
				pal:          pal,
			})

			hoverTarget := float32(0)
			if curHovered || curPressed {
				hoverTarget = 1
			}
			activeTarget := float32(0)
			if curPressed || curFocusVis {
				activeTarget = 1
			}
			if bf.Still {
				if hoverAnim.Peek() != hoverTarget || !ui.Untrack(hoverAnim.Settled) {
					hoverAnim.Jump(hoverTarget)
				}
				if activeAnim.Peek() != activeTarget || !ui.Untrack(activeAnim.Settled) {
					activeAnim.Jump(activeTarget)
				}
			} else {
				if hoverAnim.Target() != hoverTarget {
					hoverAnim.Animate(hoverTarget, precisionThumbAnim)
				}
				if activeAnim.Target() != activeTarget {
					activeAnim.Animate(activeTarget, precisionThumbAnim)
				}
			}
			needRepaint := visualInit && repaintKey != prevKey
			prevVis := wasVis
			wasVis = curVis
			visualInit = true
			if needRepaint && curVis && prevVis {
				control.Repaint()
			}
		}, nil)

		control.Draw(func(p *ui.Painter, r ui.Rect) {
			if winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			drawDis := p.Disabled()
			tok := paintutil.PaintTokens(baseTokens.Peek(), p.Theme())
			pal := resolvePrecisionPalette(tok, p.Theme(), drawDis)
			val := valSig.Peek()
			rtl := rtlReader.Peek()
			inset := paintutil.NativeSpace(tok, 2.5)
			cy := r.Y + inset

			drawHover, drawActive := hoverAnim.Peek(), activeAnim.Peek()
			drawFocused := ui.Untrack(control.FocusVisible) && !drawDis && winActive.Peek()
			if drawDis {
				drawHover, drawActive, drawFocused = 0, 0, false
			}

			visFrac := slidercore.VisualFraction(val, minVal, maxVal, rtl)
			thumbX := slidercore.ThumbCenterX(r.X, r.W, inset, visFrac)
			fillStart := slidercore.PrecisionFillStart(r.X, r.W, inset, rtl)
			paintPrecisionTrack(p, r, inset, cy, pal, ticks, fillStart, thumbX)
			paintPrecisionThumb(p, thumbX, cy, drawHover, drawActive, drawFocused, pal)
		})

		return control, tokens, disReader
	})
}

func sliderLayout(
	minVal, maxVal float64,
	marks []SliderMark,
	startIcon, endIcon *ui.SVG,
	build func() (ui.Element, ui.Reader[*theme.Tokens], ui.Reader[bool]),
) ui.Element {
	var (
		control   ui.Element
		tokens    ui.Reader[*theme.Tokens]
		disReader ui.Reader[bool]
		startEl   ui.Element
		endEl     ui.Element
		markEls   []ui.Element
	)
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Start),
		s.Gap(theme.SpaceControl),
	).Children(func() {
		if startIcon != nil {
			ui.Box().Style(s.Width(theme.IconLarge), s.Height(36), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				startEl = ui.Icon(startIcon).AccessHidden(true).Style(s.Width(theme.IconLarge), s.Height(theme.IconLarge))
			})
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().DimDisabled(false).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(36),
				s.Align(s.Center),
			).Children(func() {
				control, tokens, disReader = build()
			})
			if len(marks) > 0 {
				markEls = sliderMarks(minVal, maxVal, marks, tokens)
			}
		})
		if endIcon != nil {
			ui.Box().Style(s.Width(theme.IconLarge), s.Height(36), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				endEl = ui.Icon(endIcon).AccessHidden(true).Style(s.Width(theme.IconLarge), s.Height(theme.IconLarge))
			})
		}
	})
	if startEl.Valid() || endEl.Valid() {
		iconInk := s.TextColor(func() s.Color {
			tok := tokens.Get()
			if disReader.Get() {
				return tok.Disabled.Icon
			}
			return tok.Text.Muted
		})
		if startEl.Valid() {
			startEl.Style(iconInk)
		}
		if endEl.Valid() {
			endEl.Style(iconInk)
		}
	}
	if len(markEls) > 0 {
		markInk := s.TextColor(func() s.Color {
			tok := tokens.Get()
			if disReader.Get() {
				return tok.Disabled.Text
			}
			return tok.Text.Muted
		})
		for _, m := range markEls {
			m.Style(markInk)
		}
	}
	return control
}

// Keep row positions stable while the number of items stays the same.
// The row owns the bindings to its current snapshot.
func forPositions(count func() int, build func(int)) {
	n := ui.NewMemo(count)
	var keys []string
	mount.ForStrings(func() []string {
		want := n.Get()
		for len(keys) < want {
			keys = append(keys, strconv.Itoa(len(keys)))
		}
		return keys[:want]
	}, func(key string) {
		idx, _ := strconv.Atoi(key)
		build(idx)
	})
}

func sliderMarks(
	minVal, maxVal float64,
	marks []SliderMark,
	tokens ui.Reader[*theme.Tokens],
) []ui.Element {
	markEls := make([]ui.Element, 0, len(marks))
	// Match the thumb's half-width inset, not the surrounding hit rectangle.
	ui.Box().AccessHidden(true).Style(
		s.Width(s.Fill),
		s.Height(20),
		s.PaddingX(func() float32 { return paintutil.NativeSpace(tokens.Get(), 2.5) }),
	).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(20)).Children(func() {
			for _, mark := range marks {
				place := slidercore.ComputeMarkPlacement(mark.Value, minVal, maxVal, 48)
				el := ui.Text(mark.Label).Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Width(48),
					s.SingleLine(true),
					s.InsetStart(s.Percent(place.StartPercent)),
					s.MarginStart(place.MarginStart),
					s.TextAlign(toStyleAlign(place.Align)),
					paintutil.CaptionSize(tokens),
				)
				markEls = append(markEls, el)
			}
		})
	})
	return markEls
}

func toCoreRect(r ui.Rect) slidercore.Rect {
	return slidercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r slidercore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func checkSliderBoundsValues(minVal, maxVal, step float64, marks []SliderMark) {
	switch slidercore.ValidateScale(minVal, maxVal, step) {
	case slidercore.ScaleInvalidBounds:
		panic("mila: slider requires finite increasing bounds")
	case slidercore.ScaleInvalidStep:
		panic("mila: slider step must be finite and nonnegative")
	case slidercore.ScaleIndivisibleStep:
		panic("mila: slider step must divide its range into equal intervals")
	}
	for _, mark := range marks {
		if !slidercore.ValidateMark(mark.Value, minVal, maxVal) {
			panic("mila: slider mark must be within its range")
		}
	}
}

func finiteRangeNow(val, minVal, maxVal float64) float64 {
	if math.IsNaN(val) || val < minVal {
		return minVal
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

// paintSliderFocus follows the native outer ring geometry at the painted
// thumb or track bounds rather than the enclosing slider hit box.
func paintSliderFocus(p *ui.Painter, r ui.Rect, radius float32, focus theme.FocusTokens) {
	ring, ringRadius, width, ok := slidercore.FocusRingGeometry(toCoreRect(r), radius, focus.Offset, focus.Width, theme.BorderWidthStrong)
	if ok {
		p.Border(fromCoreRect(ring), focus.Ring, width, ringRadius)
	}
}
