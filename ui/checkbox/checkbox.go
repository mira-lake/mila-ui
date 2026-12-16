package checkbox

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options supplies caller-localized text and an optional selection color.
// A nil or transparent Color uses the window accent. Custom colors become
// opaque; the mark uses whichever of black and white has better contrast.
// Description is associated with the checkbox, below its wrapping label.
// Disable a checkbox by chaining Disabled on the returned element or an
// ancestor, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type Options struct {
	// Label supplies the caller-localized checkbox label and accessible name.
	Label prop.Text
	// Description provides optional supporting copy associated with the checkbox below Label.
	Description prop.Text
	// Color returns an optional selection fill color (nil or transparent uses the window accent).
	Color func() s.Color
	// Invalid marks the checkbox invalid for validation styling and assistive technology.
	Invalid prop.Bool
	// HideLabel keeps Label as the accessible name and renders only the mark.
	// Visible label and description are omitted, for labelled table cells.
	HideLabel bool
}

// IconCheckboxOptions replaces the square mark with caller-owned read-only SVGs.
// Supply both shapes so selection can differ in shape as well as color. A nil
// icon falls back to the shared square/check glyph. Label names the control and
// its visual tooltip; it remains a checkbox, not a toggle button or an action.
// Disable an icon checkbox by chaining Disabled on the returned element or an
// ancestor, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type IconCheckboxOptions struct {
	// Label names the icon checkbox for assistive technology and supplies its tooltip.
	Label prop.Text
	// Icon returns the caller-owned SVG displayed while unchecked.
	Icon func() *ui.SVG
	// CheckedIcon returns the caller-owned SVG displayed while checked.
	CheckedIcon func() *ui.SVG
	// Color returns an optional selection color (nil or transparent uses the window accent).
	Color func() s.Color
}

var unavailableRowBase = s.Of(
	s.Direction(s.Horizontal),
	s.Align(s.Center),
	s.NoShrink(true),
)

// The public custom-color contract uses absolute light and dark ink endpoints.
func opaqueCheckColors(color s.Color) (s.Color, s.Color) {
	color = theme.WithAlpha8(color, 255)
	return color, theme.ContrastPole(color)
}

// StateColors returns an opaque checked fill and the higher-contrast black or
// white foreground for the current theme scope. A fully transparent color
// selects the theme accent.
func StateColors(color s.Color) (s.Color, s.Color) {
	return StateColorsFor(theme.TokensOf().Peek(), color)
}

// StateColorsFor returns an opaque checked fill and the higher-contrast black
// or white foreground for tok. A fully transparent color selects tok's primary
// accent.
func StateColorsFor(tok *theme.Tokens, color s.Color) (s.Color, s.Color) {
	if tok == nil {
		tok = theme.TokensOf().Peek()
	}
	color = paintutil.TokenColor(tok, color)
	if color.A == 0 {
		color = tok.Action.Primary
	}
	return opaqueCheckColors(color)
}

// Checkbox edits the caller's signal using native checkbox input and semantics.
// Click the mark or label, or press Space while focused. Observe OnChange
// rather than toggling the value again. A nil signal renders an unavailable,
// non-focusable unchecked control.
func Checkbox(checked *ui.Signal[bool], o Options) ui.Element {
	if checked == nil {
		el, _ := buildCheckboxBool(nil, o, nil)
		return el
	}
	el, _ := buildCheckboxBool(checked, o, nil)
	return el
}

// TriState is the same face over native off/on/mixed input. Pass a
// writable *ui.Signal[ui.CheckState] for native toggling; a nil signal renders
// an unavailable, non-focusable unchecked control.
func TriState(state *ui.Signal[ui.CheckState], o Options) ui.Element {
	if state == nil {
		el, _ := buildCheckboxState(nil, true, o)
		return el
	}
	el, _ := buildCheckboxState(state, false, o)
	return el
}

// IconCheckbox uses the same native checkbox behavior in a 36-DIP icon target.
// A nil signal renders an unavailable, non-focusable unchecked control.
func IconCheckbox(checked *ui.Signal[bool], o IconCheckboxOptions) ui.Element {
	var r ui.Reader[bool]
	if checked != nil {
		r = checked
	}
	el, _ := buildCheckboxBool(r, Options{
		Label: o.Label,
		Color: o.Color,
	}, &iconGlyphConfig{
		icon:        o.Icon,
		checkedIcon: o.CheckedIcon,
	})
	return el
}

func buildCheckboxBool(checked ui.Reader[bool], o Options, iconCfg *iconGlyphConfig) (ui.Element, func() bool) {
	nilBinding := readers.IsNil(checked)
	_, writable := checked.(*ui.Signal[bool])
	writable = writable && !nilBinding

	var stateReader ui.Reader[ui.CheckState]
	if !nilBinding {
		stateReader = readers.Pair[ui.CheckState]{
			Read: func() ui.CheckState {
				if checked.Get() {
					return ui.CheckOn
				}
				return ui.CheckOff
			},
			Sample: func() ui.CheckState {
				if checked.Peek() {
					return ui.CheckOn
				}
				return ui.CheckOff
			},
		}
	}
	return buildCheckbox(
		func(unavailable ui.Reader[bool]) ui.Element {
			if !writable {
				return unavailableCheckboxRow(stateReader)
			}
			return choiceinput.Checkbox(checked, unavailable)
		},
		stateReader,
		!writable,
		o,
		iconCfg,
	)
}

func buildCheckboxState(state ui.Reader[ui.CheckState], forceUnavailable bool, o Options) (ui.Element, func() bool) {
	nilBinding := readers.IsNil(state)
	unavail := forceUnavailable || nilBinding
	var stateReader ui.Reader[ui.CheckState]
	if !nilBinding {
		stateReader = state
	}
	return buildCheckbox(
		func(unavailable ui.Reader[bool]) ui.Element {
			if unavail {
				return unavailableCheckboxRow(stateReader)
			}
			return choiceinput.CheckboxState(state, unavailable)
		},
		stateReader,
		unavail,
		o,
		nil,
	)
}

func unavailableCheckboxRow(state ui.Reader[ui.CheckState]) ui.Element {
	row := ui.Row().BaseStyle(unavailableRowBase).Role(ui.RoleCheckBox).AccessDisabled(true)
	if state == nil {
		return row.Checked(false)
	}
	return row.
		Checked(func() bool { return state.Get() == ui.CheckOn }).
		AccessMixed(func() bool { return state.Get() == ui.CheckMixed })
}

type iconGlyphConfig struct {
	icon        func() *ui.SVG
	checkedIcon func() *ui.SVG
}

func (g *iconGlyphConfig) resolve(on bool) *ui.SVG {
	var glyph *ui.SVG
	if on {
		if g.checkedIcon != nil {
			glyph = g.checkedIcon()
		}
		if glyph == nil {
			glyph = icons.SquareCheck()
		}
		return glyph
	}
	if g.icon != nil {
		glyph = g.icon()
	}
	if glyph == nil {
		glyph = icons.Square()
	}
	return glyph
}

func readColorProp(fn func() s.Color) s.Color {
	if fn == nil {
		return s.Color{}
	}
	return fn()
}

// bindClickFocusCheck rejects pointer release activation when an ancestor
// becomes disabled mid-press (dropping focus) or a non-primary button takes the
// press, without mutating Element.Disabled on the returned checkbox root.
func bindClickFocusCheck(el ui.Element, onPress func(bool)) func() bool {
	c := ui.Current()
	alive := mount.Alive()
	var (
		pointerActive   bool
		primaryDown     bool
		pressedFocused  bool
		awaitingRelease bool
		clearPosted     bool
	)
	scheduleClear := func() {
		if clearPosted {
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if *alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
				pressedFocused = false
			}
		})
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				awaitingRelease = true
			case ui.InputPointerUp:
				awaitingRelease = false
			}
		}
	})
	el.OnPress(func(down bool) {
		if onPress != nil {
			onPress(down)
		}
		if !down && awaitingRelease {
			primaryDown = false
			awaitingRelease = false
			scheduleClear()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
			pressedFocused = primaryDown && ui.Untrack(el.Focused)
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			pressedFocused = false
			awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear()
		}
	})
	return func() bool {
		if !pointerActive {
			return true
		}
		pointerActive = false
		ok := primaryDown && (!obsMounted || !awaitingRelease) && (!pressedFocused || ui.Untrack(el.Focused))
		primaryDown = false
		pressedFocused = false
		awaitingRelease = false
		return ok
	}
}

func buildCheckbox(
	makeEl func(unavailable ui.Reader[bool]) ui.Element,
	stateReader ui.Reader[ui.CheckState],
	forceUnavailable bool,
	o Options,
	iconCfg *iconGlyphConfig,
) (ui.Element, func() bool) {
	hovered := ui.NewSignal(false).OwnedWrite()
	pressed := ui.NewSignal(false).OwnedWrite()

	var (
		effDis     ui.Reader[bool]
		checkClick func() bool
	)
	unavailable := readers.Pair[bool]{
		Read: func() bool {
			return forceUnavailable || (effDis != nil && effDis.Get())
		},
		Sample: func() bool {
			if forceUnavailable || (effDis != nil && effDis.Peek()) {
				return true
			}
			return checkClick != nil && !checkClick()
		},
	}

	e := makeEl(unavailable)
	tokens := paintutil.ObserveTheme(e)
	if forceUnavailable {
		effDis = choiceinput.Static(true)
	} else {
		effDis = paintutil.EffectiveDisabled(e)
		checkClick = bindClickFocusCheck(e, pressed.Set)
	}
	e.DimDisabled(false)

	if o.Invalid != nil {
		e.Invalid(o.Invalid)
	}
	if o.Label != nil {
		e.Label(o.Label)
	}
	if !forceUnavailable {
		paintutil.BindFocusRing(e, tokens, o.Invalid)
	}

	reduced := motion.Reduced()
	readState := func() ui.CheckState {
		if stateReader == nil {
			return ui.CheckOff
		}
		return stateReader.Get()
	}

	isUnavailable := func() bool { return unavailable.Peek() }

	if iconCfg != nil {
		mountIconCheckbox(e, tokens, stateReader, readState, effDis, pressed, hovered, reduced, o, iconCfg)
		return e, isUnavailable
	}

	renderSquare := func() {
		mountCheckboxSquare(e, tokens, stateReader, effDis, pressed, hovered, reduced, o)
	}

	if o.HideLabel {
		e.Style(
			s.Direction(s.Horizontal),
			s.Width(28),
			s.Height(36),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			paintutil.ControlRadius(tokens),
		)
		e.Children(renderSquare)
		paintutil.HoverLayer(e, 0, hovered.Set, nil)
		return e, isUnavailable
	}

	if o.Description != nil {
		e.Description(o.Description)
	}

	e.Style(
		s.Direction(s.Horizontal),
		s.MinWidth(0),
		s.MaxWidth(s.Percent(100)),
		s.NoShrink(false),
		s.Shrink(1),
		s.Gap(theme.SpaceControl),
		s.Align(s.Start),
		s.MinHeight(36),
		paintutil.ControlRadius(tokens),
	)
	e.Children(func() {
		renderSquare()
		mountCheckboxText(tokens, effDis, o)
	})
	paintutil.HoverLayer(e, 0, hovered.Set, nil)
	return e, isUnavailable
}

func mountIconCheckbox(
	e ui.Element,
	tokens ui.Reader[*theme.Tokens],
	stateReader ui.Reader[ui.CheckState],
	readState func() ui.CheckState,
	effDis ui.Reader[bool],
	pressed, hovered *ui.Signal[bool],
	reduced ui.Reader[bool],
	o Options,
	iconCfg *iconGlyphConfig,
) {
	e.Style(
		s.Direction(s.Horizontal),
		s.Width(36),
		s.Height(36),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			on := readState() == ui.CheckOn
			dis := effDis.Get()
			customCol := paintutil.TokenColor(tok, readColorProp(o.Color))

			bg, edge := s.Transparent, s.Transparent
			var borderW float32
			hoverBg := s.Transparent

			switch {
			case dis:
				if on {
					bg = tok.Disabled.Surface
				}
			case on:
				fill := tok.RestingSurface(tok.Selection.Surface)
				edge = tok.Selection.Outline
				if customCol.A != 0 {
					tone := tok.ToneFromSeed(customCol)
					fill = tone.Surface
					if edge.A != 0 {
						edge = tone.Border
					}
				}
				if edge.A != 0 {
					borderW = theme.BorderWidthBase
				}
				bg = fill
			default:
				hoverBg = tok.Action.GhostHover
			}

			attrs := make([]s.Attr, 0, 5)
			attrs = append(attrs,
				s.Radius(tok.Radius.Control),
				s.Background(bg),
				s.BorderWidth(borderW),
				s.BorderColor(edge),
			)
			if hoverBg.A != 0 {
				attrs = append(attrs, s.Hover(s.Background(hoverBg)))
			}
			return s.Of(attrs...)
		}),
	)

	e.Children(func() {
		var tokenReader ui.Reader[uint8]
		if stateReader != nil {
			tokenReader = ui.NewMemo(func() uint8 { return uint8(stateReader.Get()) })
		}
		swell := choiceface.PressSwell(e, choiceface.PressSwellOptions{
			PressedReader:      pressed,
			TokenReader:        tokenReader,
			DisabledReader:     effDis,
			ReduceMotionReader: reduced,
		})

		var ic ui.Element
		if stateReader != nil || iconCfg.icon != nil || iconCfg.checkedIcon != nil {
			ic = ui.Icon(func() *ui.SVG {
				return iconCfg.resolve(readState() == ui.CheckOn)
			})
		} else {
			ic = ui.Icon(iconCfg.resolve(false))
		}
		ic.AccessHidden(true).Style(
			s.Width(theme.IconLarge),
			s.Height(theme.IconLarge),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				on := readState() == ui.CheckOn
				dis := effDis.Get()
				customCol := paintutil.TokenColor(tok, readColorProp(o.Color))

				ink := tok.Text.Muted
				switch {
				case dis:
					ink = tok.Disabled.Icon
				case on:
					ink = tok.Selection.Mark
					if customCol.A != 0 {
						ink = tok.ToneFromSeed(customCol).Text
					}
				}
				return s.TextColor(ink)
			}),
			ui.LivePose(func() s.Transform {
				sw := swell.Get()
				if sw == 0 {
					return s.Transform{}
				}
				scale := max(float32(0.92), min(float32(1.22), 1+0.16*sw))
				return s.Transform{Scale: scale}
			}),
		)
	})
	paintutil.HoverLayer(e, 0, hovered.Set, nil)

	if o.Label != nil {
		labelFn := o.Label
		overlay.LabelTip{
			Text:    labelFn,
			Dynamic: true,
			Blocked: func() bool { return labelFn() == "" },
			Style:   paintutil.LabelTipStyle(tokens),
		}.Mount(e, hovered)
	}
}

func mountCheckboxSquare(
	e ui.Element,
	tokens ui.Reader[*theme.Tokens],
	stateReader ui.Reader[ui.CheckState],
	effDis ui.Reader[bool],
	pressed, hovered *ui.Signal[bool],
	reduced ui.Reader[bool],
	o Options,
) {
	choiceface.CheckboxBox(e, choiceface.CheckboxBoxOptions{
		Size:               18,
		RadiusFunc:         func() float32 { return tokens.Get().Radius.Small },
		StateReader:        stateReader,
		PressedReader:      pressed,
		HoveredReader:      hovered,
		DisabledReader:     effDis,
		InvalidReader:      readers.FlagOf(o.Invalid),
		ReduceMotionReader: reduced,
		Colors: func(dis bool) choiceface.CheckboxColors {
			tok := tokens.Get()
			inv := prop.ReadBool(o.Invalid)
			customCol := paintutil.TokenColor(tok, readColorProp(o.Color))

			checkedFill, markInk := tok.Selection.ControlFill, tok.Selection.ControlInk
			if customCol.A != 0 {
				checkedFill, markInk = opaqueCheckColors(customCol)
			} else if checkedFill.A != 255 {
				checkedFill, markInk = opaqueCheckColors(checkedFill)
			}

			uncheckedFill, uncheckedBorder, hoverBorder := tok.Surface.Inset, tok.Border.Control, tok.Border.Strong
			checkedBorder := s.Transparent
			if inv {
				uncheckedBorder, hoverBorder, checkedBorder = tok.Status.Danger.Mark, tok.Status.Danger.Mark, tok.Status.Danger.Mark
			}
			if dis {
				uncheckedFill, checkedFill = tok.Disabled.Surface, tok.Disabled.Surface
				uncheckedBorder, hoverBorder, checkedBorder = tok.Disabled.Border, tok.Disabled.Border, tok.Disabled.Border
				markInk = tok.Disabled.Icon
			}

			pressGlow, uncheckedPressGlow := s.Transparent, s.Transparent
			if !dis && tok.Shadow.Subtle.Color.A != 0 {
				if inv {
					pressGlow = tok.Status.Danger.Mark
					uncheckedPressGlow = pressGlow
				} else {
					pressGlow = checkedFill
					uncheckedPressGlow = tok.Border.Strong
				}
			}

			return choiceface.CheckboxColors{
				UncheckedFill:      uncheckedFill,
				UncheckedBorder:    uncheckedBorder,
				HoverBorder:        hoverBorder,
				CheckedFill:        checkedFill,
				CheckedBorder:      checkedBorder,
				MarkInk:            markInk,
				PressGlow:          pressGlow,
				UncheckedPressGlow: uncheckedPressGlow,
			}
		},
	}).Style(s.MarginY(9))
}

func mountCheckboxText(tokens ui.Reader[*theme.Tokens], effDis ui.Reader[bool], o Options) {
	ui.Column().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.PaddingY(7),
		s.Gap(theme.SpaceMicro),
	).Children(func() {
		labelStyle := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			col := tok.Text.Primary
			if effDis.Get() {
				col = tok.Disabled.Text
			}
			return s.Of(
				s.FontSize(tok.Typography.Body),
				s.TextColor(col),
				s.Disabled(s.TextColor(tok.Disabled.Text)),
			)
		})
		if o.Label != nil {
			ui.Text(o.Label).Style(s.LineHeight(1.5), labelStyle).AccessHidden(true)
		} else {
			ui.Text("").Style(s.LineHeight(1.5), labelStyle).AccessHidden(true)
		}

		if o.Description != nil {
			descFn := o.Description
			descStyle := s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				col := tok.Text.Muted
				if effDis.Get() {
					col = tok.Disabled.Text
				}
				return s.Of(
					s.FontSize(tok.Typography.Caption),
					s.TextColor(col),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			})
			ui.Show(func() bool { return descFn() != "" }, func() {
				ui.Text(descFn).Style(s.LineHeight(1.6), descStyle).AccessHidden(true)
			})
		}
	})
}
