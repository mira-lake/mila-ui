// Package inputexamples contains canonical, compilable Mila UI input,
// input group, verification code, number input, and text area usage examples.
package inputexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned state for basic input and text area examples.
type Model struct {
	Value     *ui.Signal[string]
	Secondary *ui.Signal[string]
	Tertiary  *ui.Signal[string]
	Fourth    *ui.Signal[string]
	Fifth     *ui.Signal[string]
	Reveal    *ui.Signal[bool]
	Visible   *ui.Signal[bool]
}

// Input01 demonstrates a plain single-line text input bound to a host signal.
//
//mila:example Input-01
func Input01(model *Model) {
	// Initialize model.Value with ui.NewSignal("") on the owning model.
	input.Input(model.Value, input.Options{
		Label:       prop.Str("Project name"),
		Placeholder: prop.Str("Enter a project name"),
	})
}

// Input02 demonstrates inputs with leading and trailing icons.
//
//mila:example Input-02
func Input02(model *Model) {
	// Leading icon
	input.Input(model.Value, input.Options{
		Label:       prop.Str("Search by name"),
		Placeholder: prop.Str("Search projects"),
		Icon:        icons.Search,
	})

	// Trailing icon
	input.Input(model.Secondary, input.Options{
		Label:       prop.Str("Email address"),
		Placeholder: prop.Str("name@example.com"),
		EndIcon:     icons.Mail,
	})
}

// Input03 demonstrates a single-line input with a leading text prefix.
//
//mila:example Input-03
func Input03(model *Model) {
	// Initialize model.Value with ui.NewSignal("") on the owning model.
	input.Input(model.Value, input.Options{
		Label:       prop.Str("Amount (USD)"),
		Placeholder: prop.Str("Enter an amount"),
		Prefix:      prop.Str("$"),
	})
}

// Input04 demonstrates a single-line input with both prefix and suffix affixes.
//
//mila:example Input-04
func Input04(model *Model) {
	// Initialize model.Value with ui.NewSignal("100") on the owning model.
	input.Input(model.Value, input.Options{
		Label:       prop.Str("Monthly budget (CNY)"),
		Placeholder: prop.Str("Enter content"),
		Prefix:      prop.Str("¥"),
		Suffix:      prop.Str("/month"),
	})
}

// Input05 demonstrates a single-line input with an example placeholder.
//
//mila:example Input-05
func Input05(model *Model) {
	// Initialize model.Value with ui.NewSignal("") on the owning model.
	input.Input(model.Value, input.Options{
		Label:       prop.Str("Project name"),
		Placeholder: prop.Str("e.g. mila-ui"),
	})
}

// Input06 demonstrates a stacked field with label and helper text via SettingRow.
//
//mila:example Input-06
func Input06(model *Model) {
	// Initialize model.Value with ui.NewSignal("") on the owning model.
	input.SettingRow(input.FieldOptions{
		Label:   prop.Str("Project name"),
		Help:    prop.Str("Use a name you can recognize."),
		Stacked: true,
	}, func() ui.Element {
		ed := input.Input(model.Value, input.Options{
			Label:       prop.Str("Project name"),
			Placeholder: prop.Str("e.g. mila-ui"),
		})
		return ed.Element
	})
}

// Input07 demonstrates attaching a native tooltip to a text input.
//
//mila:example Input-07
func Input07(model *Model) {
	// Initialize model.Value with ui.NewSignal("") on the owning model.
	ed := input.Input(model.Value, input.Options{
		Label:       prop.Str("Additional hint"),
		Placeholder: prop.Str("Enter an identifier"),
	})
	ed.Tooltip("The ID can contain letters and numbers.")
}

// Input08 demonstrates built-in, external-toggle, and disabled password inputs.
//
//mila:example Input-08
func Input08(model *Model) {
	// Built-in visibility button
	input.PasswordInput(model.Value, input.Options{
		Label:       prop.Str("Password"),
		Placeholder: prop.Str("Enter your password"),
		Password:    true,
		Reveal:      model.Reveal,
	})

	// Separate visibility button
	ui.Row().Style(style.Width(style.Fill), style.Gap(theme.SpaceTight)).Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
			ed := input.Input(model.Secondary, input.Options{
				Label:       prop.Str("Password with separate toggle"),
				Placeholder: prop.Str("Enter your password"),
			})
			ed.Password(func() bool { return !model.Visible.Get() })
		})
		button.Button(func() string {
			if model.Visible.Get() {
				return "Hide"
			}
			return "Show"
		}, button.Options{}).OnClick(func() {
			model.Visible.Set(!model.Visible.Peek())
		})
	})

	// Disabled password field
	input.PasswordInput(model.Tertiary, input.Options{
		Label:       prop.Str("Disabled password"),
		Placeholder: prop.Str("Enter content"),
		Password:    true,
	}).Disabled(true)
}

// Input09 demonstrates outlined, filled, underlined, custom-border, and styled multiline inputs.
//
//mila:example Input-09
func Input09(model *Model) {
	// Outlined input
	input.Input(model.Value, input.Options{
		Label:       prop.Str("Input example"),
		Placeholder: prop.Str("Enter content"),
	})

	// Filled input
	input.Input(model.Secondary, input.Options{
		Label:       prop.Str("Input example"),
		Placeholder: prop.Str("Enter content"),
		Appearance:  input.Filled,
	})

	// Underlined input
	input.Input(model.Tertiary, input.Options{
		Label:       prop.Str("Input example"),
		Placeholder: prop.Str("Enter content"),
		Appearance:  input.Underlined,
	})

	// Custom border color
	tokens := theme.TokensOf()
	input.Input(model.Fourth, input.Options{
		Label:       prop.Str("Custom border"),
		Placeholder: prop.Str("Enter content"),
		BorderColor: func() style.Color { return tokens.Get().Brand.Primary.Alpha(0.6) },
	})

	// Multiline input
	input.StyleInput(ui.TextArea(model.Fifth)).
		Placeholder("Enter multiple lines…").
		Style(style.Height(100)).
		Label("Body text")
}
