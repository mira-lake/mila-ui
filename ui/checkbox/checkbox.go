package checkbox

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CheckboxOptions supplies caller-localized text and an optional selection color.
// A transparent Color uses the window accent. Custom colors become opaque;
// the mark uses whichever of black and white has better contrast.
// Description is associated with the checkbox, below its wrapping label.
type CheckboxOptions struct {
	Label, Description string
	Color              ui.Color
	Disabled, Invalid  bool
	// HideLabel keeps Label as the accessible name and renders only the mark.
	// Visible label and description are omitted, for labelled table cells.
	HideLabel bool
}

// Checkbox edits the caller's value using native checkbox input and semantics.
// Click the mark or label, or press Space while focused. Observe OnChange rather
// than toggling the value again. Key before construction to retain identity.
func Checkbox(c *ui.Context, checked *bool, o CheckboxOptions) ui.Element {
	e := ui.CheckboxBase(c, checked).Disabled(o.Disabled).Invalid(o.Invalid)
	state := ui.CheckOff
	if *checked {
		state = ui.CheckOn
	}
	return checkboxFace(c, e, state, o, nil)
}

// CheckboxState is the same face over native off/on/mixed input. A mixed box
// becomes checked when activated. Derive a group state from its children and
// write a derived local value back from OnClick, after native input is applied.
func CheckboxState(c *ui.Context, state *ui.CheckState, o CheckboxOptions) ui.Element {
	return checkboxFace(c, ui.CheckboxStateBase(c, state).Disabled(o.Disabled).Invalid(o.Invalid), *state, o, nil)
}

// IconCheckboxOptions replaces the square mark with caller-owned read-only SVGs.
// Supply both shapes so selection can differ in shape as well as color. A nil
// icon falls back to the shared square/check glyph. Label names the control and
// its tooltip; it remains a checkbox, not a toggle button or an action.
type IconCheckboxOptions struct {
	Label             string
	Icon, CheckedIcon *ui.SVG
	Color             ui.Color
	Disabled          bool
}

// IconCheckbox uses the same native checkbox behavior in a 36-DIP icon target.
func IconCheckbox(c *ui.Context, checked *bool, o IconCheckboxOptions) ui.Element {
	glyph := o.Icon
	state := ui.CheckOff
	if *checked {
		state = ui.CheckOn
		glyph = o.CheckedIcon
	}
	if glyph == nil {
		glyph = icons.Square()
		if *checked {
			glyph = icons.SquareCheck()
		}
	}
	e := ui.CheckboxBase(c, checked).Disabled(o.Disabled)
	if o.Label != "" {
		iconCheckboxTooltip(c, e, o.Label)
	}
	return checkboxFace(c, e, state, CheckboxOptions{Label: o.Label, Color: o.Color, Disabled: o.Disabled}, glyph)
}

func iconCheckboxTooltip(c *ui.Context, anchor ui.Element, label string) {
	// Element.Tooltip would also expose its text as a description. The
	// tooltip here repeats the accessible name, so only draw it visually.
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		t := c.Theme()
		fill, ink := t.Inverse, t.InverseText
		if fill == ui.Transparent {
			fill = t.Text
		}
		if ink == ui.Transparent {
			ink = t.Background
		}
		tip.MaxWidth(t.Space(80)).Padding(t.Space(1.25), t.Space(2)).Radius(t.Space(1.25)).
			Background(fill).TextColor(ink).FontSize(t.FontSize-1).
			Shadow(0, 2, 8, 0, ui.RGBA(0, 0, 0, .2)).
			AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, t.Space(1.5), 0).
			Children(func() { ui.Text(c, label) })
	})
}

// StateColors returns an opaque checked fill and the higher-contrast black or
// white foreground. A fully transparent color selects the theme accent.
func StateColors(c *ui.Context, color ui.Color) (ui.Color, ui.Color) {
	if color.A == 0 {
		color = c.Theme().Accent
	}
	color.A = 255
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= .04045 {
			return s / 12.92
		}
		return math.Pow((s+.055)/1.055, 2.4)
	}
	luminance := .2126*linear(color.R) + .7152*linear(color.G) + .0722*linear(color.B)
	ink := ui.RGB(255, 255, 255)
	if (luminance+.05)/.05 >= 1.05/(luminance+.05) {
		ink = ui.RGB(0, 0, 0)
	}
	return color, ink
}

func checkboxFace(c *ui.Context, e ui.Element, state ui.CheckState, o CheckboxOptions, glyph *ui.SVG) ui.Element {
	t := c.Theme()
	if o.HideLabel && glyph == nil {
		e.Label(o.Label).Size(28, 36).Shrink(0).Radius(t.Radius).Center()
		e.Children(func() { checkboxSquare(c, e, state, o) })
		return e
	}
	e.Label(o.Label).MinWidth(0).MaxWidthPercent(100).Gap(theme.SpaceControl).AlignItems(ui.Start).MinHeight(36).Radius(t.Radius)
	e.Children(func() {
		if glyph != nil {
			e.Size(36, 36).Center()
			tone := t.TextMuted
			if state == ui.CheckOn {
				tone, _ = StateColors(c, o.Color)
				e.Background(tone.Alpha(.14))
			} else if e.Hovered() {
				e.Background(t.SurfaceHover)
			}
			ui.Icon(c, glyph).Size(theme.IconLarge, theme.IconLarge).TextColor(tone).AccessHidden(true)
			return
		}
		checkboxSquare(c, e, state, o)
		ui.Column(c).Grow(1).MinWidth(0).Padding(7, 0).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, o.Label).FontSize(theme.FontBody).LineHeight(1.5).AccessHidden(true)
			if o.Description != "" {
				detail := ui.Text(c, o.Description).FontSize(theme.FontCaption).LineHeight(1.6).TextColor(t.TextMuted)
				e.DescribedBy(detail)
			}
		})
	})
	return e
}

func checkboxSquare(c *ui.Context, e ui.Element, state ui.CheckState, o CheckboxOptions) {
	t := c.Theme()
	color, ink := StateColors(c, o.Color)
	mark := ui.Box(c).Size(18, 18).Shrink(0).Margin(9, 0).Radius(4).Center().AccessHidden(true)
	border := t.Border.Mix(t.Text, .25)
	if o.Invalid {
		border = t.Danger
	} else if e.Hovered() {
		border = color
	}
	if state == ui.CheckOn || state == ui.CheckMixed {
		mark.Background(color)
		if o.Invalid {
			mark.Border(1, t.Danger)
		}
		mark.Children(func() {
			shape := icons.Check()
			if state == ui.CheckMixed {
				shape = icons.Minus()
			}
			ui.Icon(c, shape).Size(14, 14).TextColor(ink).AccessHidden(true)
		})
	} else {
		mark.Background(t.Background).Border(1, border)
	}
}
