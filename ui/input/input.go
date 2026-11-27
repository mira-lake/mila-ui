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

// Options describes one native editor and its decorative content.
// Prefix, Suffix and glyphs are not part of the bound editable string.
// Keep value and Reveal with the original host; never bind temporary copies.
type Options struct {
	Label, Placeholder, Prefix, Suffix string
	Icon, EndIcon                      *ui.SVG
	Size                               button.Size
	Appearance                         InputAppearance
	// BorderColor customizes the enabled edge. Invalid state takes priority.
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
func Input(c *ui.Context, value *string, o Options) ui.Element {
	_, editor := inputControl(c, value, o, nil, nil)
	return editor
}

// PasswordInput edits a local secret, optionally revealing it through o.Reveal.
// Reveal affects presentation only. Do not supply an existing saved credential.
func PasswordInput(c *ui.Context, value *string, o Options) ui.Element {
	o.Password = true
	return Input(c, value, o)
}

// preeditAfter updates the build-time fallback in surface event order.
func preeditAfter(marked bool, ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputCompose:
		return ev.Text != ""
	case ui.InputText:
		return false
	}
	return marked
}

// inputControl keeps layout handles local to the current build. The native
// editor and frame are separate temporary return values, never retained parts.
func inputControl(c *ui.Context, value *string, o Options, before, after func()) (ui.Element, ui.Element) {
	t := c.Theme()
	tok := theme.TokensFor(t)
	frame := ui.Row(c).FillWidth().MinWidth(0).Height(o.Size.Height()).AlignItems(ui.Center).Gap(0).
		Disabled(o.Disabled).DimDisabled(false)
	tok.ApplyControl(frame).Radius(t.Radius)

	edge := tok.Border.Control
	if o.BorderColor != nil {
		edge = *o.BorderColor
	}
	switch o.Appearance {
	case InputFilled:
		frame.Background(tok.Surface.Base)
	case InputUnderlined:
		frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
	}
	if o.ReadOnly {
		frame.Background(ui.Transparent)
	}
	if o.Invalid {
		edge = tok.Status.Danger.Mark
	}
	ink, hint := tok.Text.Primary, tok.Text.Muted
	disabled := frame.IsDisabled()
	if disabled {
		ink, hint, edge = tok.Disabled.Text, tok.Disabled.Text, tok.Disabled.Border
		if !o.ReadOnly && o.Appearance != InputUnderlined {
			frame.Background(tok.Disabled.Surface)
		}
	}
	frame.BorderColor(edge)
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
					ui.Icon(c, o.Icon).Size(o.Size.IconSize(), o.Size.IconSize()).TextColor(hint).AccessHidden(true)
				}
				if o.Prefix != "" {
					ui.Text(c, o.Prefix).FontSize(theme.FontBody).TextColor(hint).SingleLine().AccessHidden(true)
				}
			})
		}
		c.Key("editor")
		editor = ui.TextInputBase(c, value).Grow(1).MinWidth(0).Height(o.Size.Height()-2).Padding(0, 12).
			FontSize(theme.FontBody).TextColor(ink).Label(o.Label).Placeholder(o.Placeholder).PlaceholderColor(hint).ReadOnly(o.ReadOnly).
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
					ui.Text(c, o.Suffix).FontSize(theme.FontBody).TextColor(hint).SingleLine().AccessHidden(true)
				}
				if o.EndIcon != nil {
					ui.Icon(c, o.EndIcon).Size(o.Size.IconSize(), o.Size.IconSize()).TextColor(hint).AccessHidden(true)
				}
			})
		}
		if o.Password && o.Reveal != nil {
			c.Key("reveal")
			label, glyph := i18n.Text(c, "passwordShow", nil), icons.Eye()
			if *o.Reveal {
				label, glyph = i18n.Text(c, "passwordHide", nil), icons.EyeOff()
			}
			button.IconButton(c, label, glyph, button.Style{Variant: button.Quiet, Size: o.Size, Disabled: o.Disabled, ReduceMotion: true}).
				Size(o.Size.Height()-8, o.Size.Height()-8).Margin(3).Radius(max(float32(0), t.Radius-2)).
				DimDisabled(false).Border(0, ui.Transparent).OnClick(func() { *o.Reveal = !*o.Reveal })
		}
		if after != nil {
			after()
		}
	})
	if !disabled && frame.FocusWithin() {
		tok.ApplyFocusRing(frame.ZIndex(1), o.Invalid)
	}
	return frame, editor
}
