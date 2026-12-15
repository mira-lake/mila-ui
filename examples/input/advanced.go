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

// FloatModel holds host-owned signals for Input-10 floating label examples.
type FloatModel struct {
	Email      *ui.Signal[string]
	Alias      *ui.Signal[string]
	Host       *ui.Signal[string]
	Note       *ui.Signal[string]
	Query      *ui.Signal[string]
	Recipient  *ui.Signal[string]
	Passphrase *ui.Signal[string]
	Reveal     *ui.Signal[bool]
	Webhook    *ui.Signal[string]
	Region     *ui.Signal[string]
	Archive    *ui.Signal[string]
	Identifier *ui.Signal[string]
}

// Input10 demonstrates floating label inputs across notch, inside, icon, password, and validation states.
//
//mila:example Input-10
func Input10(model *FloatModel) {
	// Basic floating label
	input.FloatInput(model.Email, input.FloatOptions{
		Label:       prop.Str("Work email"),
		Placeholder: prop.Str("name@example.com"),
		Help:        prop.Str("Used for build receipts and account alerts."),
	})

	// Notch alignment and contained style
	// Default FloatNotch keeps the 36 DIP height of Input and Button with zero sibling shift.
	ui.Row().Style(style.Width(style.Fill), style.Gap(theme.SpaceTight), style.Align(style.Center)).Children(func() {
		ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
			input.FloatInput(model.Alias, input.FloatOptions{
				Label:       prop.Str("Service alias"),
				Placeholder: prop.Str("api-gateway"),
			})
		})
		ui.Box().Style(style.Width(132)).Children(func() {
			input.Input(model.Host, input.Options{
				Label:       prop.Str("Peer host"),
				Placeholder: prop.Str("127.0.0.1"),
			})
		})
		button.Button("Toggle value", button.Options{}).OnClick(func() {
			if model.Alias.Peek() == "" {
				model.Alias.Set("api-gateway")
			} else {
				model.Alias.Set("")
			}
		})
	})

	// FloatInside keeps the raised label inside a 52 DIP frame with zero vertical overhang.
	input.FloatInput(model.Note, input.FloatOptions{
		Label:       prop.Str("Contained mobile field"),
		Placeholder: prop.Str("mobile-checkout"),
		Help:        prop.Str("FloatInside (52 DIP) keeps the label strictly inside the frame for narrow mobile forms and zero-overhang containers."),
		Style:       input.FloatInside,
	})

	// Leading icon and preset value
	input.FloatInput(model.Query, input.FloatOptions{
		Label:       prop.Str("Filter workspaces"),
		Placeholder: prop.Str("Search by repository, branch, or path"),
		Icon:        icons.Search,
	})

	// Mounted with an existing value: label starts elevated immediately.
	input.FloatInput(model.Recipient, input.FloatOptions{
		Label:       prop.Str("Notification recipient"),
		Placeholder: prop.Str("team@example.com"),
		Icon:        icons.Mail,
	})

	// Password masking
	input.FloatInput(model.Passphrase, input.FloatOptions{
		Label:       prop.Str("Access passphrase"),
		Placeholder: prop.Str("Enter a local test passphrase"),
		Help:        prop.Str("Local UI demonstration only; never stored or transmitted."),
		Icon:        icons.Lock,
		Password:    true,
		Reveal:      model.Reveal,
	})

	// Error, read-only, disabled, and long-label states
	input.FloatInput(model.Webhook, input.FloatOptions{
		Label: prop.Str("Webhook URL"),
		Error: prop.Str("Use an HTTPS URL."),
	})

	input.FloatInput(model.Region, input.FloatOptions{
		Label:    prop.Str("Runtime region"),
		Help:     prop.Str("Read-only text remains focusable, selectable, and copyable."),
		ReadOnly: prop.True,
	})

	input.FloatInput(model.Archive, input.FloatOptions{
		Label: prop.Str("Archive identifier"),
	}).Disabled(true)

	input.FloatInput(model.Identifier, input.FloatOptions{
		Label:       prop.Str("Organization workspace deployment environment identifier with a deliberately long floating label"),
		Placeholder: prop.Str("prod-us-west"),
		Icon:        icons.Globe,
	})
}

// Input11 demonstrates an auto-value input with automatic fallback and manual override seeding.
//
//mila:example Input-11
func Input11(model *Model) {
	// Initialize model.Value with ui.NewSignal(""); empty string selects automatic mode.
	input.AutoValue(model.Value, input.AutoValueOptions{
		Label:      prop.Str("Branch name"),
		AutoValue:  prop.Str("sa-amber-tide"),
		BadgeLabel: prop.Str("Auto"),
		SeedText:   prop.Str("sa-"),
		ResetLabel: prop.Str("Reset to auto branch"),
		Icon:       icons.GitBranchPlus,
		Monospace:  true,
	})
}
