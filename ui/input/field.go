package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FieldOptions describes one labelled control. Stacked and FullWidth always
// place the label above the control. Otherwise the label and control share a
// line when 220 DIP for the label, 160 DIP for the control and the gap fit.
// Help and Error are read with the control.
type FieldOptions struct {
	Label, Help, Error string
	Stacked, FullWidth bool
}

// SettingRow builds a labelled control with shared spacing and associated help
// and error text. Build must return the actual focusable control or choice
// group. It is called once in this build; never retain its Element. Set keys
// before constructing both the row and the control when siblings can change.
func SettingRow(c *ui.Context, o FieldOptions, build func() ui.Element) ui.Element {
	const labelWidth, controlBasis = 220, 160
	tok := theme.TokensOf(c)
	row := ui.Row(c).AlignItems(ui.Start).Gap(theme.SpaceControl)
	stack := o.Stacked || o.FullWidth
	if stack {
		row.Column().AlignItems(ui.Stretch).Gap(theme.SpaceInline)
	} else {
		row.MinWidth(0).Wrap().GapY(theme.SpaceInline)
	}
	row.Children(func() {
		caption := ui.Text(c, o.Label).FontWeight(500).LineHeight(1.5)
		field := ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro)
		if !stack {
			caption.Width(labelWidth).MaxWidthPercent(100).Shrink(0).Padding(8, 0)
			// Reserve usable space in the flex line. After wrapping, this
			// column grows across the row and still fits below its basis.
			field.Basis(controlBasis).MaxWidthPercent(100)
		}
		field.Children(func() {
			control := build().LabelledBy(caption)
			if o.Error != "" {
				control.BorderColor(tok.Status.Danger.Mark).Invalid(true).FocusRingColor(tok.Focus.InvalidRing).
					ErrorMessage(ui.Text(c, o.Error).FontSize(tok.Typography.Caption).LineHeight(1.55).TextColor(tok.Status.Danger.Text))
			}
			if o.Help != "" {
				control.DescribedBy(ui.Text(c, o.Help).FontSize(tok.Typography.Caption).LineHeight(1.55).TextColor(tok.Text.Muted))
			}
		})
	})
	return row
}

// SettingsGroup supplies the common surface and four-sided padding for a local
// group of settings. It has no navigation, persistence or page ownership.
func SettingsGroup(c *ui.Context, title, description string, build func()) ui.Element {
	tok := theme.TokensOf(c)
	cardRadius := tok.Radius.Card
	return ui.Column(c).Gap(theme.SpaceControl).Children(func() {
		ui.Text(c, title).FontSize(tok.Typography.Section).FontWeight(600)
		if description != "" {
			ui.Text(c, description).LineHeight(1.55).TextColor(tok.Text.Muted)
		}
		panel := ui.Column(c).Padding(20).Gap(theme.SpaceSection).Radius(cardRadius).Background(tok.Surface.Base)
		if tok.Traits.StrongBorders {
			border := tok.Border.Base
			panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Stroke(r, border, cardRadius, theme.BorderWidthBase)
			})
		}
		panel.Children(build)
	})
}

// StyleInput gives a native TextInput, TextArea or Select the shared field face.
// It does not change editing, submission, focus, disabled or read-only policy.
// Call before attaching actions. Text areas should set their height afterward.
func StyleInput(c *ui.Context, input ui.Element) ui.Element {
	return StyleFace(c, input).Height(button.Medium.Height())
}

// StyleFace applies shared field width, padding, surface, border and typography
// without imposing height or changing native editing, focus or read-only policy.
func StyleFace(c *ui.Context, input ui.Element) ui.Element {
	tok := theme.TokensOf(c)
	tok.ApplyControl(input)
	ink, hint := tok.Text.Primary, tok.Text.Muted
	if input.IsDisabled() {
		tok.ApplyDisabled(input).DimDisabled(false)
		ink, hint = tok.Disabled.Text, tok.Disabled.Text
	}
	return input.MinWidth(0).FillWidth().Padding(8, 12).Radius(tok.Radius.Control).FontSize(tok.Typography.Body).
		TextColor(ink).PlaceholderColor(hint).FocusRingColor(tok.Focus.Ring).FocusRingOffset(tok.Focus.Offset)
}

// SecretIntent distinguishes leaving a saved secret alone, replacing it with
// a local new value, and explicitly removing it. Never load the saved value.
type SecretIntent int

const (
	KeepSecret SecretIntent = iota // Empty input is unchanged, not removal.
	ReplaceSecret
	RemoveSecret
)

// SecretEdit holds only a local new secret and explicit removal intent.
// Failed/unknown results must leave this model alone. Clear takes precedence;
// the draft stays available if removal is unchecked. On confirmed completion
// the caller clears NewValue and changes the input key to discard undo history.
// Never log this struct, its field or a replacement payload.
type SecretEdit struct {
	NewValue string
	Clear    bool
}

// Intent returns the edit's meaning without reading any saved credential.
func (s SecretEdit) Intent() SecretIntent {
	switch inputcore.ClassifySecretEdit(s.NewValue, s.Clear) {
	case inputcore.SecretRemove:
		return RemoveSecret
	case inputcore.SecretReplace:
		return ReplaceSecret
	default:
		return KeepSecret
	}
}
