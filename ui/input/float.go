package input

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FloatStyle selects where a FloatInput label settles when raised.
type FloatStyle uint8

const (
	// FloatNotch rests the raised label inside an opening in the top border
	// while preserving the standard 28 / 36 / 44 DIP input height.
	FloatNotch FloatStyle = iota
	// FloatInside keeps the raised label inside a taller framed lane with zero
	// vertical overhang outside the control bounds.
	FloatInside
)

const (
	floatLabelScale     float32 = 0.85
	floatHorizontalPad  float32 = 12
	floatIconGap        float32 = 8
	floatTrailingText   float32 = 4
	floatRevealOuterPad float32 = 6
)

var floatLabelAnim = ui.Animation{
	Duration: theme.DurationSlow,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
}

type floatMountKey struct{}
type floatProgressKey struct{}
type floatFocusKey struct{}
type floatLabelHandleKey struct{}

type floatMount struct {
	owner        *string
	fallback     string
	editorGen    uint64
	lateDisabled bool
	notchPath    ui.Path
}

type floatMetrics struct {
	height       float32
	editorPadTop float32
	editorPadBot float32
	labelOffsetY float32
}

type floatTrailingLayout struct {
	hasTrailing   bool
	editorPadEnd  float32
	rowPadStart   float32
	rowPadEnd     float32
	gap           float32
	revealSide    float32
	totalEndInset float32
}

func computeFloatTrailingLayout(size button.Size, hasEndIcon, hasReveal bool) floatTrailingLayout {
	revealSide := size.Height() - 8
	switch {
	case hasEndIcon && hasReveal:
		return floatTrailingLayout{
			hasTrailing:   true,
			editorPadEnd:  0,
			rowPadStart:   floatIconGap,
			rowPadEnd:     floatRevealOuterPad,
			gap:           theme.SpaceInline,
			revealSide:    revealSide,
			totalEndInset: floatIconGap + size.IconSize() + theme.SpaceInline + revealSide + floatRevealOuterPad,
		}
	case hasEndIcon:
		return floatTrailingLayout{
			hasTrailing:   true,
			editorPadEnd:  0,
			rowPadStart:   floatIconGap,
			rowPadEnd:     floatHorizontalPad,
			revealSide:    revealSide,
			totalEndInset: floatIconGap + size.IconSize() + floatHorizontalPad,
		}
	case hasReveal:
		return floatTrailingLayout{
			hasTrailing:   true,
			editorPadEnd:  floatTrailingText,
			rowPadStart:   floatTrailingText,
			rowPadEnd:     floatRevealOuterPad,
			revealSide:    revealSide,
			totalEndInset: floatTrailingText + floatTrailingText + revealSide + floatRevealOuterPad,
		}
	default:
		return floatTrailingLayout{
			editorPadEnd:  floatHorizontalPad,
			revealSide:    revealSide,
			totalEndInset: floatHorizontalPad,
		}
	}
}

func floatInsideMetrics(size button.Size) floatMetrics {
	switch size {
	case button.Small:
		return floatMetrics{
			height:       46,
			editorPadTop: 18,
			editorPadBot: 4,
			labelOffsetY: -10.5,
		}
	case button.Large:
		return floatMetrics{
			height:       58,
			editorPadTop: 22,
			editorPadBot: 8,
			labelOffsetY: -13.5,
		}
	default:
		return floatMetrics{
			height:       52,
			editorPadTop: 20,
			editorPadBot: 6,
			labelOffsetY: -12,
		}
	}
}

func floatNotchOffsetY(size button.Size, appearance InputAppearance) float32 {
	ph := size.Height()
	if appearance == InputUnderlined {
		ph -= theme.BorderWidthBase
	}
	targetY := theme.BorderWidthBase * 0.5
	if size == button.Small {
		targetY = floatNotchSmallCenterY
	}
	return targetY - ph*0.5
}

func buildFloatLabelText(c *ui.Context, label string, fontSize float32, color ui.Color, originX, scale, translateX, offsetY float32) ui.Element {
	return ui.Text(c, label).MaxWidthPercent(100).MinWidth(0).
		FontSize(fontSize).FontWeight(500).TextColor(color).
		SingleLine().Ellipsis("…").PassThrough().AccessHidden(true).
		TransformOrigin(originX, 0.5).Scale(scale, scale).Translate(translateX, offsetY)
}

// FloatOptions configures FloatInput, a single-line native text editor whose
// label rests centered inside an empty unfocused field and smoothly rises at a
// reduced scale when focused, populated, or composing with an input method.
// Placeholders appear only after the label floats clear of the input line.
// Style defaults to FloatNotch (standard 28 / 36 / 44 DIP height with a notched
// top border); FloatInside selects a taller contained field with zero overhang.
// Keep value and Reveal with the original host; never bind temporary copies.
type FloatOptions struct {
	Label       string
	Placeholder string
	Help        string
	Error       string
	Icon        *ui.SVG
	EndIcon     *ui.SVG
	Size        button.Size
	Appearance  InputAppearance
	Style       FloatStyle
	// BorderColor customizes the enabled resting edge. Invalid and disabled states take priority.
	BorderColor *ui.Color
	Disabled    bool
	ReadOnly    bool
	Invalid     bool
	Password    bool
	// Reveal optionally enables an inline visibility button for a local password.
	// It affects presentation only and never alters the bound string.
	Reveal       *bool
	MaxLength    int
	ReduceMotion bool
}

// FloatInput builds a framed single-line field with an animated floating label
// around a real native TextInputBase. It returns that editor so handles,
// OnChange/OnSubmit, input hooks and native selection target the actual text
// control. Key before calling and control outer width from the parent layout.
// Never retain the returned Element across builds; the host owns value.
func FloatInput(c *ui.Context, value *string, o FloatOptions) ui.Element {
	tok := theme.TokensOf(c)
	notched := o.Style != FloatInside
	invalid := o.Invalid || o.Error != ""

	var frameH, editorPadTop, editorPadBot, insideOffsetY float32
	if notched {
		frameH = o.Size.Height()
	} else {
		m := floatInsideMetrics(o.Size)
		frameH = m.height
		editorPadTop = m.editorPadTop
		editorPadBot = m.editorPadBot
		insideOffsetY = m.labelOffsetY
	}

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Disabled(o.Disabled).DimDisabled(false)
	disabledWatch := paintutil.BindDisabledWatch(c, root)
	mount := ui.Local(root, floatMountKey{}, func() floatMount { return floatMount{} })
	if value == nil {
		value = &mount.fallback
	}
	ownerChanged := mount.owner != nil && mount.owner != value
	if ownerChanged {
		mount.editorGen++
	}
	mount.owner = value
	disabled := root.IsDisabled() || mount.lateDisabled

	frameRadius := tok.Radius.Control
	borderV := theme.BorderWidthBase * 2
	borderH := theme.BorderWidthBase
	edge := tok.Border.Control
	if o.BorderColor != nil {
		edge = *o.BorderColor
	}

	var editor ui.Element
	root.Children(func() {
		c.Key("frame")
		frame := ui.Row(c).FillWidth().MinWidth(0).Height(frameH).AlignItems(ui.Center).Gap(0).DimDisabled(false)
		labelHandle := handlepool.Local(c, frame, floatLabelHandleKey{})
		focusWithin := !disabled && frame.FocusWithin()
		filledQuiet := false
		borderless := o.Appearance == InputBorderless
		if borderless {
			frameRadius = 0
			borderV = 0
			borderH = 0
			frame.Background(ui.Transparent).Radius(0).BorderWidth(0)
			if notched {
				frame.Padding(0)
			}
		} else if notched {
			if o.Appearance == InputUnderlined {
				frameRadius = 0
				borderV = theme.BorderWidthBase
				borderH = 0
				frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
			} else {
				frame.BorderWidth(0).Padding(theme.BorderWidthBase).Radius(frameRadius)
				if o.Appearance == InputFilled {
					frame.Background(filledInputSurface(tok))
					edge, filledQuiet = resolveFilledBorder(tok, edge, invalid, focusWithin, o.BorderColor != nil, o.ReadOnly)
				} else {
					frame.Background(ui.Transparent)
				}
			}
		} else {
			tok.ApplyControl(frame).Radius(frameRadius)
			switch o.Appearance {
			case InputFilled:
				frame.Background(filledInputSurface(tok))
				edge, filledQuiet = resolveFilledBorder(tok, edge, invalid, focusWithin, o.BorderColor != nil, o.ReadOnly)
			case InputUnderlined:
				frameRadius = 0
				borderV = theme.BorderWidthBase
				borderH = 0
				frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
			}
		}
		if o.ReadOnly && !borderless {
			filledQuiet = false
			edge = tok.Disabled.Border
			if o.Appearance != InputUnderlined {
				frame.Background(tok.Disabled.Surface)
			} else {
				frame.Background(ui.Transparent)
			}
		}
		if invalid {
			edge = tok.Status.Danger.Mark
		}

		ink, hint := tok.Text.Primary, tok.Text.Muted
		iconRest := tok.Text.Muted
		if disabled {
			ink, hint, edge = tok.Disabled.Text, tok.Disabled.Text, tok.Disabled.Border
			iconRest = tok.Disabled.Icon
			filledQuiet = false
			if o.Appearance != InputUnderlined && !borderless {
				frame.Background(tok.Disabled.Surface)
			}
		}
		if !borderless && (!notched || o.Appearance == InputUnderlined) {
			frame.BorderColor(edge)
		}

		innerH := frameH - borderV
		hasLeading := o.Icon != nil
		hasReveal := o.Password && o.Reveal != nil
		trail := computeFloatTrailingLayout(o.Size, o.EndIcon != nil, hasReveal)

		padStart := floatHorizontalPad
		if hasLeading {
			padStart = 0
		}

		raisedStart := borderH + floatHorizontalPad
		raisedEnd := borderH + floatHorizontalPad
		restStart := raisedStart
		if hasLeading {
			restStart += o.Size.IconSize() + floatIconGap
		}
		restEnd := borderH + trail.totalEndInset

		var leadingIcon ui.Element
		var floatProgress, focusProgress float32
		var labelColor ui.Color
		rtl := c.Direction() == ui.RightToLeft

		frame.Children(func() {
			if hasLeading {
				c.Key("leading")
				ui.Row(c).Shrink(0).AlignItems(ui.Center).PaddingStart(floatHorizontalPad).PaddingEnd(floatIconGap).Children(func() {
					leadingIcon = ui.Icon(c, o.Icon).Size(o.Size.IconSize(), o.Size.IconSize()).TextColor(iconRest).AccessHidden(true)
				})
			}

			c.Key("field")
			slot := ui.Box(c).Grow(1).MinWidth(0).Height(innerH).Clip()
			slot.Children(func() {
				c.Key("float-editor-" + strconv.FormatUint(mount.editorGen, 10))
				editor = ui.TextInputBase(c, value).FillWidth().MinWidth(0).Height(innerH).
					FontSize(tok.Typography.Body).TextColor(ink).Label(o.Label).
					ReadOnly(o.ReadOnly).Invalid(invalid).FocusRing(false).MaxLength(o.MaxLength)
				if !notched && o.Label != "" {
					editor.Padding(editorPadTop, 0, editorPadBot, 0)
				} else {
					editor.Padding(0)
				}
				editor.PaddingStart(padStart).PaddingEnd(trail.editorPadEnd)
				if o.Password && (o.Reveal == nil || !*o.Reveal) {
					editor.Password()
				}

				focused := !disabled && editor.Focused()
				composing := !disabled && !o.ReadOnly && editor.Composing()
				hasValue := *value != ""
				floating := hasValue || focused || composing

				targetFloat := float32(0)
				if floating {
					targetFloat = 1
				}
				targetFocus := float32(0)
				if focused {
					targetFocus = 1
				}

				instant := motion.Reduced(c, o.ReduceMotion) || c.Instant() ||
					c.WindowHidden() || !c.WindowActive() || !frame.InView() ||
					ownerChanged || disabled

				if instant {
					floatProgress = frame.Jump(floatProgressKey{}, targetFloat)
					focusProgress = frame.Jump(floatFocusKey{}, targetFocus)
				} else {
					floatProgress = frame.AnimateTo(floatProgressKey{}, targetFloat, floatLabelAnim)
					focusProgress = frame.AnimateTo(floatFocusKey{}, targetFocus, floatLabelAnim)
				}

				placeholder := o.Placeholder
				placeholderColor := hint
				if o.Label != "" {
					if floatProgress <= 0.5 {
						placeholder = ""
					} else if floatProgress < 1 {
						placeholderColor = hint.Alpha(min(float32(1), (floatProgress-0.5)*2))
					}
				}
				editor.Placeholder(placeholder).PlaceholderColor(placeholderColor)

				if o.Label != "" {
					restColor := blendFloatColor(tok.Text.Muted, tok.Text.Secondary, floatProgress)
					activeColor := tok.Action.InlineText
					if invalid {
						restColor = tok.Status.Danger.Text
						activeColor = tok.Status.Danger.Text
					}
					if disabled {
						restColor = tok.Disabled.Text
						activeColor = tok.Disabled.Text
					}
					labelColor = blendFloatColor(restColor, activeColor, focusProgress)

					if !notched {
						scale := 1 - (1-floatLabelScale)*floatProgress
						offsetY := insideOffsetY * floatProgress
						originX := float32(0)
						if rtl {
							originX = 1
						}
						c.Key("label")
						ui.Row(c).Absolute().PassThrough().Start(padStart).End(trail.editorPadEnd).Top(0).Bottom(0).
							AlignItems(ui.Center).AccessHidden(true).Children(func() {
							buildFloatLabelText(c, o.Label, tok.Typography.Body, labelColor, originX, scale, 0, offsetY)
						})
					}
				}

				if leadingIcon.Valid() {
					activeIcon := tok.Action.InlineText
					if invalid {
						iconRest = tok.Status.Danger.Text
						activeIcon = tok.Status.Danger.Text
					}
					if disabled {
						iconRest = tok.Disabled.Icon
						activeIcon = tok.Disabled.Icon
					}
					leadingIcon.TextColor(blendFloatColor(iconRest, activeIcon, focusProgress))
				}

				if o.Appearance == InputUnderlined && !disabled && !invalid && focusProgress > 0 {
					frame.BorderColor(blendFloatColor(edge, tok.Focus.Ring, focusProgress))
				}
			})

			if trail.hasTrailing {
				c.Key("trailing")
				trailing := ui.Row(c).Shrink(0).AlignItems(ui.Center).
					PaddingStart(trail.rowPadStart).PaddingEnd(trail.rowPadEnd)
				if trail.gap > 0 {
					trailing.Gap(trail.gap)
				}
				trailing.Children(func() {
					if o.EndIcon != nil {
						endColor := tok.Text.Muted
						if invalid {
							endColor = tok.Status.Danger.Text
						}
						if disabled {
							endColor = tok.Disabled.Icon
						}
						ui.Icon(c, o.EndIcon).Size(o.Size.IconSize(), o.Size.IconSize()).TextColor(endColor).AccessHidden(true)
					}
					if hasReveal {
						c.Key("reveal")
						label, glyph := i18n.Text(c, "passwordShow", nil), icons.Eye()
						if *o.Reveal {
							label, glyph = i18n.Text(c, "passwordHide", nil), icons.EyeOff()
						}
						button.IconButton(c, label, glyph, button.Style{
							Variant:      button.Quiet,
							Size:         o.Size,
							Disabled:     disabled,
							ReduceMotion: true,
						}).Size(trail.revealSide, trail.revealSide).Radius(theme.NestedRadius(tok.Radius.Control, 2)).
							DimDisabled(false).Border(0, ui.Transparent).
							OnClick(func() {
								if !disabled && o.Reveal != nil {
									*o.Reveal = !*o.Reveal
								}
							})
					}
				})
			}

			if notched && o.Label != "" {
				scale := 1 - (1-floatLabelScale)*floatProgress
				offsetY := floatNotchOffsetY(o.Size, o.Appearance) * floatProgress
				shiftX := restStart - raisedStart
				dir := float32(1)
				originX := float32(0)
				if rtl {
					dir = -1
					originX = 1
				}
				translateX := dir * shiftX * (1 - floatProgress)
				currentEnd := raisedEnd + (restEnd-raisedEnd+shiftX)*(1-floatProgress)

				c.Key("label")
				ui.Row(c).Absolute().PassThrough().Start(raisedStart).End(currentEnd).Top(0).Bottom(0).
					AlignItems(ui.Center).AccessHidden(true).Children(func() {
					buildFloatLabelText(c, o.Label, tok.Typography.Body, labelColor, originX, scale, translateX, offsetY).Bind(labelHandle)
				})
			}
		})

		var notchHandle *ui.Handle
		if o.Label != "" {
			notchHandle = labelHandle
		}
		notchSpec := floatNotchSpec{
			labelHandle: notchHandle,
			raisedStart: raisedStart,
			raisedEnd:   raisedEnd,
			radius:      frameRadius,
			open:        floatNotchOpen(floatProgress),
			rtl:         rtl,
		}
		drawFilledRule := filledQuiet && tok.Mode == theme.AppearanceBlack
		filledRuleColor := tok.Border.Control
		frame.Draw(func(p *ui.Painter, r ui.Rect) {
			disabledWatch.Sample(c, &mount.lateDisabled)
			if drawFilledRule {
				drawFilledBottomRule(p, r, filledRuleColor, frameRadius)
			} else if notched && o.Appearance != InputUnderlined && !borderless && edge.A > 0 {
				paintFloatNotchedBorder(c, p, r, edge, notchSpec, &mount.notchPath)
			}
		})

		if focusWithin || (notched && floatProgress > 0) {
			frame.ZIndex(1)
		}
		if focusWithin && !borderless {
			if o.Appearance == InputUnderlined {
				paintUnderlinedFocus(frame, tok, invalid)
			} else if notched {
				focusStyle := resolveFloatFocusStyle(tok, invalid)
				frame.FocusRingColor(focusStyle.ring).FocusRingOffset(focusStyle.offset).DrawOver(func(p *ui.Painter, r ui.Rect) {
					paintFloatNotchedFocusRing(c, p, r, focusStyle, notchSpec, &mount.notchPath)
				})
			} else {
				tok.ApplyFocusRingRadius(frame, frameRadius, invalid)
			}
		}

		if o.Error != "" {
			c.Key("error")
			errText := ui.Text(c, o.Error).Padding(theme.SpaceMicro, 0, 0, 0).
				FontSize(tok.Typography.Caption).LineHeight(theme.LineHeightCaption).
				TextColor(tok.Status.Danger.Text)
			if editor.Valid() {
				editor.ErrorMessage(errText)
			}
		}
		if o.Help != "" {
			c.Key("help")
			helpColor := tok.Text.Muted
			if disabled {
				helpColor = tok.Disabled.Text
			}
			helpText := ui.Text(c, o.Help).Padding(theme.SpaceMicro, 0, 0, 0).
				FontSize(tok.Typography.Caption).LineHeight(theme.LineHeightCaption).
				TextColor(helpColor)
			if editor.Valid() {
				editor.DescribedBy(helpText)
			}
		}
	})
	return editor
}

func blendFloatColor(from, to ui.Color, t float32) ui.Color {
	if t <= 0 || from == to {
		return from
	}
	if t >= 1 {
		return to
	}
	return from.Mix(to, t)
}
