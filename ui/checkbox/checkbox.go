package checkbox

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type iconDisabledKey struct{}

// Options supplies caller-localized text and an optional selection color.
// A transparent Color uses the window accent. Custom colors become opaque;
// the mark uses whichever of black and white has better contrast.
// Description is associated with the checkbox, below its wrapping label.
// ReduceMotion disables press swell and checkmark stroke animation in addition
// to system reduced-motion preferences.
type Options struct {
	Label, Description string
	Color              ui.Color
	Disabled, Invalid  bool
	// HideLabel keeps Label as the accessible name and renders only the mark.
	// Visible label and description are omitted, for labelled table cells.
	HideLabel    bool
	ReduceMotion bool
}

// Checkbox edits the caller's value using native checkbox input and semantics.
// Click the mark or label, or press Space while focused. Observe OnChange rather
// than toggling the value again. Key before construction to retain identity.
// A nil checked pointer renders a read-only disabled unchecked control.
func Checkbox(c *ui.Context, checked *bool, o Options) ui.Element {
	disabled := o.Disabled || checked == nil
	e := choiceinput.Checkbox(c, checked, disabled).Disabled(disabled).Invalid(o.Invalid)
	state := ui.CheckOff
	if checked != nil && *checked {
		state = ui.CheckOn
	}
	o.Disabled = disabled
	return checkboxFace(c, e, state, o, nil)
}

// CheckboxState is the same face over native off/on/mixed input. A mixed box
// becomes checked when activated. Derive a group state from its children and
// write a derived local value back from OnClick, after native input is applied.
// A nil state pointer renders a read-only disabled unchecked control.
func CheckboxState(c *ui.Context, state *ui.CheckState, o Options) ui.Element {
	disabled := o.Disabled || state == nil
	e := choiceinput.CheckboxState(c, state, disabled).Disabled(disabled).Invalid(o.Invalid)
	cur := ui.CheckOff
	if state != nil {
		cur = *state
	}
	o.Disabled = disabled
	return checkboxFace(c, e, cur, o, nil)
}

// IconCheckboxOptions replaces the square mark with caller-owned read-only SVGs.
// Supply both shapes so selection can differ in shape as well as color. A nil
// icon falls back to the shared square/check glyph. Label names the control and
// its tooltip; it remains a checkbox, not a toggle button or an action.
// ReduceMotion disables press swell animation in addition to system preferences.
type IconCheckboxOptions struct {
	Label             string
	Icon, CheckedIcon *ui.SVG
	Color             ui.Color
	Disabled          bool
	ReduceMotion      bool
}

// IconCheckbox uses the same native checkbox behavior in a 36-DIP icon target.
// A nil checked pointer renders a read-only disabled unchecked control.
func IconCheckbox(c *ui.Context, checked *bool, o IconCheckboxOptions) ui.Element {
	disabled := o.Disabled || checked == nil
	on := checked != nil && *checked
	glyph := o.Icon
	state := ui.CheckOff
	if on {
		state = ui.CheckOn
		glyph = o.CheckedIcon
	}
	if glyph == nil {
		glyph = icons.Square()
		if on {
			glyph = icons.SquareCheck()
		}
	}
	e := choiceinput.Checkbox(c, checked, disabled).Disabled(disabled)
	if o.Label != "" {
		iconCheckboxTooltip(c, e, o.Label)
	}
	return checkboxFace(c, e, state, Options{
		Label:        o.Label,
		Color:        o.Color,
		Disabled:     disabled,
		ReduceMotion: o.ReduceMotion,
	}, glyph)
}

func iconCheckboxTooltip(c *ui.Context, anchor ui.Element, label string) {
	// Element.Tooltip would also expose its text as a description. The
	// tooltip here repeats the accessible name, so only draw it visually.
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		t := c.Theme()
		tok := theme.TokensOf(c)
		paintutil.ApplyInverseFloating(tok, tip).
			MaxWidth(t.Space(80)).Padding(t.Space(1.25), t.Space(2)).Radius(tok.Radius.Control).FontSize(tok.Typography.Label).
			AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, t.Space(1.5), 0).
			Children(func() { ui.Text(c, label) })
	})
}

// StateColors returns an opaque checked fill and the higher-contrast black or
// white foreground. A fully transparent color selects the theme accent.
func StateColors(c *ui.Context, color ui.Color) (ui.Color, ui.Color) {
	if color.A == 0 {
		color = theme.TokensOf(c).Action.Primary
	}
	return opaqueCheckColors(color)
}

// The public custom-color contract uses absolute light and dark ink endpoints.
var checkLightInk, checkDarkInk = func() (ui.Color, ui.Color) {
	tok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}).Tokens()
	return tok.Text.Primary, tok.Surface.Canvas
}()

func opaqueCheckColors(color ui.Color) (ui.Color, ui.Color) {
	color = theme.WithAlpha8(color, 255)
	return color, theme.ContrastInk(color, checkLightInk, checkDarkInk)
}

func checkboxFace(c *ui.Context, e ui.Element, state ui.CheckState, o Options, glyph *ui.SVG) ui.Element {
	tok := theme.TokensOf(c)
	disabled := e.IsDisabled()
	e.DimDisabled(false)
	tok.ConfigureFocusRing(e, o.Invalid)
	if o.HideLabel && glyph == nil {
		e.Label(o.Label).Size(28, 36).Shrink(0).Radius(tok.Radius.Control).Center()
		e.Children(func() { checkboxSquare(c, e, tok, state, o) })
		return e
	}
	e.Label(o.Label).MinWidth(0).MaxWidthPercent(100).Gap(theme.SpaceControl).AlignItems(ui.Start).MinHeight(36).Radius(tok.Radius.Control)
	e.Children(func() {
		if glyph != nil {
			e.Size(36, 36).Center()
			ink := tok.Text.Muted
			switch {
			case disabled:
				ink = tok.Disabled.Icon
				if state == ui.CheckOn {
					e.Background(tok.Disabled.Surface)
				}
			case state == ui.CheckOn:
				fill := tok.Selection.Surface
				ink = tok.Action.InlineText
				if tok.Mode == theme.AppearanceBlack {
					fill = tok.Surface.Canvas
					ink = tok.Text.Primary
					e.Border(theme.BorderWidthBase, tok.Selection.Border)
				}
				if o.Color.A != 0 {
					tone := tok.ToneFromSeed(o.Color)
					fill, ink = tone.Surface, tone.Text
					if tok.Mode == theme.AppearanceBlack {
						e.Border(theme.BorderWidthBase, tone.Border)
					}
				}
				e.Background(fill)
			case e.Hovered():
				e.Background(tok.Action.GhostHover)
			}
			icon := ui.Icon(c, glyph).Size(theme.IconLarge, theme.IconLarge).TextColor(ink).AccessHidden(true)
			reduced := motion.Reduced(c, o.ReduceMotion)
			lateDisabled := ui.Local(e, iconDisabledKey{}, func() bool { return false })
			if disabled {
				*lateDisabled = false
			}
			effectiveDisabled := disabled || *lateDisabled
			snap := reduced || effectiveDisabled || c.WindowHidden() || !c.WindowActive() || !e.InView()
			swell, moving := choiceface.PressSwell(c, e, e.Pressed() && !effectiveDisabled, snap, uint8(state))
			if (moving || *lateDisabled) && !disabled {
				watch := paintutil.BindDisabledWatch(c, icon)
				icon.DrawOver(func(_ *ui.Painter, _ ui.Rect) { watch.Sample(c, lateDisabled) })
			}
			if swell != 0 {
				scale := max(float32(0.92), min(float32(1.22), 1+0.16*swell))
				icon.Scale(scale, scale)
			}
			return
		}
		checkboxSquare(c, e, tok, state, o)
		labelInk, descriptionInk := tok.Text.Primary, tok.Text.Muted
		if disabled {
			labelInk, descriptionInk = tok.Disabled.Text, tok.Disabled.Text
		}
		ui.Column(c).Grow(1).MinWidth(0).Padding(7, 0).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, o.Label).FontSize(tok.Typography.Body).LineHeight(1.5).TextColor(labelInk).AccessHidden(true)
			if o.Description != "" {
				detail := ui.Text(c, o.Description).FontSize(tok.Typography.Caption).LineHeight(1.6).TextColor(descriptionInk)
				e.DescribedBy(detail)
			}
		})
	})
	return e
}

func checkboxSquare(c *ui.Context, e ui.Element, tok theme.Tokens, state ui.CheckState, o Options) {
	disabled := e.IsDisabled()
	checkedFill, markInk := tok.Action.Primary, tok.Action.OnPrimary
	if o.Color.A != 0 {
		checkedFill, markInk = opaqueCheckColors(o.Color)
	} else if tok.Mode == theme.AppearanceBlack {
		checkedFill, markInk = tok.Text.Primary, tok.Surface.Canvas
	} else if checkedFill.A != 255 {
		checkedFill, markInk = opaqueCheckColors(checkedFill)
	}

	uncheckedFill, uncheckedBorder, hoverBorder := tok.Surface.Inset, tok.Border.Control, tok.Border.Strong
	checkedBorder := ui.Transparent
	if o.Invalid {
		uncheckedBorder, hoverBorder, checkedBorder = tok.Status.Danger.Mark, tok.Status.Danger.Mark, tok.Status.Danger.Mark
	}
	if disabled {
		uncheckedFill, checkedFill = tok.Disabled.Surface, tok.Disabled.Surface
		uncheckedBorder, hoverBorder, checkedBorder = tok.Disabled.Border, tok.Disabled.Border, tok.Disabled.Border
		markInk = tok.Disabled.Icon
	}

	var pressGlow, uncheckedPressGlow ui.Color
	if !disabled && tok.Mode != theme.AppearanceBlack {
		if o.Invalid {
			pressGlow = tok.Status.Danger.Mark
			uncheckedPressGlow = pressGlow
		} else {
			pressGlow = checkedFill
			uncheckedPressGlow = tok.Border.Strong
		}
	}

	choiceface.CheckboxBox(c, e, choiceface.CheckboxBoxOptions{
		Size:               18,
		Radius:             tok.Radius.Small,
		State:              state,
		Pressed:            e.Pressed(),
		Hovered:            e.Hovered(),
		Disabled:           disabled,
		Invalid:            o.Invalid,
		ReduceMotion:       o.ReduceMotion,
		UncheckedFill:      uncheckedFill,
		UncheckedBorder:    uncheckedBorder,
		HoverBorder:        hoverBorder,
		CheckedFill:        checkedFill,
		CheckedBorder:      checkedBorder,
		MarkInk:            markInk,
		PressGlow:          pressGlow,
		UncheckedPressGlow: uncheckedPressGlow,
	}).Margin(9, 0)
}
