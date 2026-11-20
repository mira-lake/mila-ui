package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// InputAppearance changes the resting face, preserving focus and error feedback.
type InputAppearance uint8

const (
	InputOutlined InputAppearance = iota
	InputFilled
	InputUnderlined
)

// InputOptions describes one native editor and its decorative content.
// Prefix, Suffix and glyphs are not part of the bound editable string.
// Keep value and Reveal with the original host; never bind temporary copies.
type InputOptions struct {
	Label, Placeholder, Prefix, Suffix string
	Icon, EndIcon                      *ui.SVG
	Size                               button.Size
	Appearance                         InputAppearance
	// BorderColor customizes only the resting edge. Focus/errors take priority.
	BorderColor                 *ui.Color
	Disabled, ReadOnly, Invalid bool
	Password                    bool
	// Reveal optionally enables an inline visibility button for a local password.
	// It never reads a stored credential or changes the current text.
	Reveal    *bool
	MaxLength int
}

// Input builds an inset frame around a real native TextInputBase. It returns
// that editor, so labels, handles, OnChange/OnSubmit and selection target the
// actual input, not the surrounding layout. Key before calling; use the result
// only in this build. The host owns current text and all application effects.
func Input(c *ui.Context, value *string, o InputOptions) ui.Element {
	_, editor := inputControl(c, value, o, nil, nil)
	return editor
}

// PasswordInput edits a local secret, optionally revealing it through o.Reveal.
// Reveal affects presentation only. Do not supply an existing saved credential.
func PasswordInput(c *ui.Context, value *string, o InputOptions) ui.Element {
	o.Password = true
	return Input(c, value, o)
}

// inputControl keeps layout handles local to the current build. The native
// editor and frame are separate temporary return values, never retained parts.
func inputControl(c *ui.Context, value *string, o InputOptions, before, after func()) (ui.Element, ui.Element) {
	t := c.Theme()
	frame := ui.Row(c).FillWidth().MinWidth(0).Height(o.Size.Height()).AlignItems(ui.Center).Gap(0).
		Background(theme.PaletteFor(t).Inset).Radius(t.Radius).Border(1, t.Border).Disabled(o.Disabled)
	var editor ui.Element
	frame.Children(func() {
		if before != nil {
			before()
		}
		leading := o.Icon != nil || o.Prefix != ""
		if leading {
			c.Key("leading")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(8).PaddingStart(12).PaddingEnd(8).Children(func() {
				if o.Icon != nil {
					ui.Icon(c, o.Icon).Size(o.Size.IconSize(), o.Size.IconSize()).TextColor(t.TextMuted).AccessHidden(true)
				}
				if o.Prefix != "" {
					ui.Text(c, o.Prefix).FontSize(theme.FontBody).TextColor(t.TextMuted).SingleLine().AccessHidden(true)
				}
			})
		}
		c.Key("editor")
		editor = ui.TextInputBase(c, value).Grow(1).MinWidth(0).Height(o.Size.Height()-2).Padding(0, 12).
			FontSize(theme.FontBody).Label(o.Label).Placeholder(o.Placeholder).ReadOnly(o.ReadOnly).
			Invalid(o.Invalid).FocusRing(false).MaxLength(o.MaxLength)
		if leading {
			editor.PaddingStart(0)
		}
		if o.Password && (o.Reveal == nil || !*o.Reveal) {
			editor.Password()
		}
		if o.Suffix != "" || o.EndIcon != nil {
			editor.PaddingEnd(0)
			c.Key("trailing")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(8).PaddingStart(8).PaddingEnd(12).Children(func() {
				if o.Suffix != "" {
					ui.Text(c, o.Suffix).FontSize(theme.FontBody).TextColor(t.TextMuted).SingleLine().AccessHidden(true)
				}
				if o.EndIcon != nil {
					ui.Icon(c, o.EndIcon).Size(o.Size.IconSize(), o.Size.IconSize()).TextColor(t.TextMuted).AccessHidden(true)
				}
			})
		}
		if o.Password && o.Reveal != nil {
			c.Key("reveal")
			label, glyph := i18n.Text(c, "passwordShow", nil), icons.Eye()
			if *o.Reveal {
				label, glyph = i18n.Text(c, "passwordHide", nil), icons.EyeOff()
			}
			button.IconButton(c, label, glyph, button.ButtonStyle{Variant: button.Quiet, Size: o.Size, Disabled: o.Disabled, ReduceMotion: true}).
				Size(o.Size.Height()-8, o.Size.Height()-8).Margin(3).Radius(max(float32(0), t.Radius-2)).
				DimDisabled(false).Border(0, ui.Transparent).OnClick(func() { *o.Reveal = !*o.Reveal })
		}
		if after != nil {
			after()
		}
	})
	edge := t.Border
	if o.BorderColor != nil {
		edge = *o.BorderColor
	}
	switch o.Appearance {
	case InputFilled:
		frame.Background(t.Surface).BorderColor(ui.Transparent)
		if theme.ModeOf(t) == theme.AppearanceBlack {
			frame.BorderColor(edge)
		}
	case InputUnderlined:
		frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, 1, 0)
	}
	if o.Appearance != InputFilled {
		frame.BorderColor(edge)
	}
	if o.ReadOnly {
		frame.Background(ui.Transparent).BorderColor(edge)
	}
	if frame.FocusWithin() && !frame.IsDisabled() {
		frame.BorderColor(t.Focus).Shadow(0, 0, 0, 2, t.Focus.Alpha(.22)).ZIndex(1)
	}
	if o.Invalid {
		frame.BorderColor(t.Danger)
	}
	return frame, editor
}
