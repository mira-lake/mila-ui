package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FieldOptions describes one labelled control. Stacked places its label above
// it; otherwise labels occupy a shared 220 DIP column. Use Stacked in narrow
// containers (not merely narrow windows). Help and Error are read with the
// control. FullWidth is for long body editors and always stacks the label.
type FieldOptions struct {
	Label, Help, Error string
	Stacked, FullWidth bool
}

// SettingRow builds a labelled control with shared spacing and associated help
// and error text. Build must return the actual focusable control or choice
// group. It is called once in this build; never retain its Element. Set keys
// before constructing both the row and the control when siblings can change.
func SettingRow(c *ui.Context, o FieldOptions, build func() ui.Element) ui.Element {
	row := ui.Row(c).AlignItems(ui.Start).Gap(theme.SpaceControl)
	stack := o.Stacked || o.FullWidth
	if stack {
		row.Column().AlignItems(ui.Stretch).Gap(theme.SpaceInline)
	}
	row.Children(func() {
		caption := ui.Text(c, o.Label).FontWeight(500).LineHeight(1.5)
		if !stack {
			caption.Width(220).Shrink(0).Padding(8, 0)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			control := build().LabelledBy(caption)
			if o.Error != "" {
				control.BorderColor(c.Theme().Danger).Invalid(true).ErrorMessage(ui.Text(c, o.Error).FontSize(theme.FontCaption).LineHeight(1.55).TextColor(c.Theme().Danger))
			}
			if o.Help != "" {
				control.DescribedBy(ui.Text(c, o.Help).FontSize(theme.FontCaption).LineHeight(1.55).TextColor(c.Theme().TextMuted))
			}
		})
	})
	return row
}

// SettingsGroup supplies the common surface and four-sided padding for a local
// group of settings. It has no navigation, persistence or page ownership.
func SettingsGroup(c *ui.Context, title, description string, build func()) ui.Element {
	return ui.Column(c).Gap(theme.SpaceControl).Children(func() {
		ui.Text(c, title).FontSize(theme.FontSection).FontWeight(600)
		if description != "" {
			ui.Text(c, description).LineHeight(1.55).TextColor(c.Theme().TextMuted)
		}
		panel := ui.Column(c).Padding(20).Gap(theme.SpaceSection).Radius(theme.RadiusPanel).Background(c.Theme().Surface)
		if theme.ModeOf(c.Theme()) == theme.AppearanceBlack {
			edge := c.Theme().Border.Alpha(.5)
			panel.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, edge, theme.RadiusPanel, 1) })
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
	t := c.Theme()
	return input.MinWidth(0).FillWidth().Padding(8, 12).
		Background(theme.PaletteFor(t).Inset).Border(1, t.Border).Radius(t.Radius).FontSize(theme.FontBody)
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
	if s.Clear {
		return RemoveSecret
	}
	if s.NewValue != "" {
		return ReplaceSecret
	}
	return KeepSecret
}
