package input

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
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

var floatLabelAnim = ui.Animation{
	Duration: theme.DurationSlow,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
}

type floatMountKey struct{}
type floatProgressKey struct{}
type floatFocusKey struct{}
type floatLabelHandleKey struct{}

type floatMount struct {
	binding      inputcore.BindingGuard
	revealInit   bool
	revealOwner  *bool
	revealGen    uint64
	fallback     string
	lateDisabled bool
	notchPath    ui.Path
}

func floatSizeClass(size theme.ControlSize) inputcore.FloatSizeClass {
	switch size {
	case theme.ControlSmall:
		return inputcore.FloatSizeSmall
	case theme.ControlLarge:
		return inputcore.FloatSizeLarge
	default:
		return inputcore.FloatSizeDefault
	}
}

func buildFloatLabelText(c *ui.Context, label string, fontSize float32, color ui.Color, tr inputcore.FloatLabelTransform) ui.Element {
	return ui.Text(c, label).MaxWidthPercent(100).MinWidth(0).
		FontSize(fontSize).FontWeight(500).TextColor(color).
		SingleLine().Ellipsis("…").PassThrough().AccessHidden(true).
		TransformOrigin(tr.OriginX, 0.5).Scale(tr.Scale, tr.Scale).Translate(tr.TranslateX, tr.OffsetY)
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
	Size        theme.ControlSize
	Appearance  Appearance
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
		m := inputcore.FloatInsideMetrics(floatSizeClass(o.Size))
		frameH = m.Height
		editorPadTop = m.EditorPadTop
		editorPadBot = m.EditorPadBot
		insideOffsetY = m.LabelOffsetY
	}

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Disabled(o.Disabled).DimDisabled(false)
	disabledWatch := paintutil.BindDisabledWatch(c, root)
	mount := ui.Local(root, floatMountKey{}, func() floatMount { return floatMount{} })
	origOwner := value
	if value == nil {
		value = &mount.fallback
	}
	ownerChanged, editorGen := mount.binding.Sync(origOwner)
	if ownerChanged && origOwner == nil {
		mount.fallback = ""
	}
	if !mount.revealInit {
		mount.revealInit = true
		mount.revealOwner = o.Reveal
		mount.revealGen = 1
	} else if ownerChanged || mount.revealOwner != o.Reveal {
		mount.revealOwner = o.Reveal
		mount.revealGen++
	}
	revealGen := mount.revealGen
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
		borderless := o.Appearance == Borderless
		if borderless {
			frameRadius = 0
			borderV = 0
			borderH = 0
			frame.Background(ui.Transparent).Radius(0).BorderWidth(0)
			if notched {
				frame.Padding(0)
			}
		} else if notched {
			if o.Appearance == Underlined {
				frameRadius = 0
				borderV = theme.BorderWidthBase
				borderH = 0
				frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
			} else {
				frame.BorderWidth(0).Padding(theme.BorderWidthBase).Radius(frameRadius)
				if o.Appearance == Filled {
					frame.Background(filledInputSurface(tok))
					edge, filledQuiet = resolveFilledBorder(tok, edge, invalid, focusWithin, o.BorderColor != nil, o.ReadOnly)
				} else {
					frame.Background(ui.Transparent)
				}
			}
		} else {
			tok.ApplyControl(frame).Radius(frameRadius)
			switch o.Appearance {
			case Filled:
				frame.Background(filledInputSurface(tok))
				edge, filledQuiet = resolveFilledBorder(tok, edge, invalid, focusWithin, o.BorderColor != nil, o.ReadOnly)
			case Underlined:
				frameRadius = 0
				borderV = theme.BorderWidthBase
				borderH = 0
				frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
			}
		}
		if o.ReadOnly && !borderless {
			filledQuiet = false
			edge = tok.Disabled.Border
			if o.Appearance != Underlined {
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
			if o.Appearance != Underlined && !borderless {
				frame.Background(tok.Disabled.Surface)
			}
		}
		if !borderless && (!notched || o.Appearance == Underlined) {
			frame.BorderColor(edge)
		}

		innerH := frameH - borderV
		hasLeading := o.Icon != nil
		hasReveal := o.Password && o.Reveal != nil
		trail := inputcore.ComputeFloatTrailingLayout(o.Size.Height(), o.Size.IconSize(), theme.SpaceInline, o.EndIcon != nil, hasReveal)

		padStart := inputcore.FloatHorizontalPad
		if hasLeading {
			padStart = 0
		}

		raisedStart := borderH + inputcore.FloatHorizontalPad
		raisedEnd := borderH + inputcore.FloatHorizontalPad
		restStart := raisedStart
		if hasLeading {
			restStart += o.Size.IconSize() + inputcore.FloatIconGap
		}
		restEnd := borderH + trail.TotalEndInset

		var leadingIcon ui.Element
		var floatProgress, focusProgress float32
		var labelColor ui.Color
		rtl := c.Direction() == ui.RightToLeft

		frame.Children(func() {
			if hasLeading {
				c.Key("leading")
				ui.Row(c).Shrink(0).AlignItems(ui.Center).PaddingStart(inputcore.FloatHorizontalPad).PaddingEnd(inputcore.FloatIconGap).Children(func() {
					leadingIcon = ui.Icon(c, o.Icon).Size(o.Size.IconSize(), o.Size.IconSize()).TextColor(iconRest).AccessHidden(true)
				})
			}

			c.Key("field")
			slot := ui.Box(c).Grow(1).MinWidth(0).Height(innerH).Clip()
			slot.Children(func() {
				c.Key("float-editor-" + strconv.FormatUint(editorGen, 10))
				editor = ui.TextInputBase(c, value).FillWidth().MinWidth(0).Height(innerH).
					FontSize(tok.Typography.Body).TextColor(ink).Label(o.Label).
					ReadOnly(o.ReadOnly).Invalid(invalid).FocusRing(false).MaxLength(o.MaxLength)
				if !notched && o.Label != "" {
					editor.Padding(editorPadTop, 0, editorPadBot, 0)
				} else {
					editor.Padding(0)
				}
				editor.PaddingStart(padStart).PaddingEnd(trail.EditorPadEnd)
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
				showPlaceholder, phAlpha := inputcore.FloatPlaceholderAlpha(floatProgress, o.Label != "")
				if !showPlaceholder {
					placeholder = ""
				} else if phAlpha < 1 {
					placeholderColor = hint.Alpha(phAlpha)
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
						tr := inputcore.ComputeFloatInsideLabelTransform(floatProgress, insideOffsetY, rtl)
						c.Key("label")
						ui.Row(c).Absolute().PassThrough().Start(padStart).End(trail.EditorPadEnd).Top(0).Bottom(0).
							AlignItems(ui.Center).AccessHidden(true).Children(func() {
							buildFloatLabelText(c, o.Label, tok.Typography.Body, labelColor, tr)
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

				if o.Appearance == Underlined && !disabled && !invalid && focusProgress > 0 {
					frame.BorderColor(blendFloatColor(edge, tok.Focus.Ring, focusProgress))
				}
			})

			if trail.HasTrailing {
				c.Key("trailing")
				trailing := ui.Row(c).Shrink(0).AlignItems(ui.Center).
					PaddingStart(trail.RowPadStart).PaddingEnd(trail.RowPadEnd)
				if trail.Gap > 0 {
					trailing.Gap(trail.Gap)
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
						c.Key(genKey(&revealKeys, "reveal-", revealGen))
						label, glyph := i18n.Text(c, "passwordShow", nil), icons.Eye()
						if *o.Reveal {
							label, glyph = i18n.Text(c, "passwordHide", nil), icons.EyeOff()
						}
						button.IconButton(c, label, glyph, button.Style{
							Variant:      button.Quiet,
							Size:         o.Size,
							Disabled:     disabled,
							ReduceMotion: true,
						}).Size(trail.RevealSide, trail.RevealSide).Radius(theme.NestedRadius(tok.Radius.Control, 2)).
							DimDisabled(false).Border(0, ui.Transparent).
							OnClick(func() {
								if !frame.IsDisabled() && !mount.lateDisabled && mount.revealGen == revealGen && o.Reveal != nil {
									*o.Reveal = !*o.Reveal
								}
							})
					}
				})
			}

			if notched && o.Label != "" {
				notchY := inputcore.FloatNotchOffsetY(o.Size.Height(), theme.BorderWidthBase, o.Size == theme.ControlSmall, o.Appearance == Underlined)
				tr := inputcore.ComputeFloatNotchLabelTransform(floatProgress, notchY, raisedStart, raisedEnd, restStart, restEnd, rtl)

				c.Key("label")
				ui.Row(c).Absolute().PassThrough().Start(raisedStart).End(tr.CurrentEnd).Top(0).Bottom(0).
					AlignItems(ui.Center).AccessHidden(true).Children(func() {
					buildFloatLabelText(c, o.Label, tok.Typography.Body, labelColor, tr).Bind(labelHandle)
				})
			}
		})

		var notchHandle *ui.Handle
		if o.Label != "" {
			notchHandle = labelHandle
		}
		notchSpec := floatNotchSpec{
			labelHandle: notchHandle,
			core: inputcore.FloatNotchSpec{
				RaisedStart: raisedStart,
				RaisedEnd:   raisedEnd,
				Radius:      frameRadius,
				Open:        inputcore.FloatNotchOpen(floatProgress),
				RTL:         rtl,
			},
		}
		drawFilledRule := filledQuiet && tok.Traits.StrokeElevation
		filledRuleColor := tok.Border.Control
		frame.Draw(func(p *ui.Painter, r ui.Rect) {
			disabledWatch.Sample(c, &mount.lateDisabled)
			if drawFilledRule {
				drawFilledBottomRule(p, r, filledRuleColor, frameRadius)
			} else if notched && o.Appearance != Underlined && !borderless && edge.A > 0 {
				paintFloatNotchedBorder(c, p, r, edge, notchSpec, &mount.notchPath)
			}
		})

		if focusWithin || (notched && floatProgress > 0) {
			frame.ZIndex(1)
		}
		if focusWithin && !borderless {
			if o.Appearance == Underlined {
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
