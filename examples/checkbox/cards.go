package checkboxexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// CardModel holds host-owned state for checkbox card examples.
type CardModel struct {
	Desktop *ui.Signal[bool]
	Email   *ui.Signal[bool]
	Mobile  *ui.Signal[bool]
}

// CheckboxCards01 demonstrates multi-select checkbox cards with leading icons.
//
//mila:example CheckboxCards-01
func CheckboxCards01(model *CardModel) {
	// Initialize model.Desktop, model.Email, and model.Mobile with ui.NewSignal on the owning model.
	options := []checkboxcard.Option{
		{
			ID:          "desktop",
			Label:       "Desktop notifications",
			Description: "Receive messages that need attention while you work.",
			Icon:        icons.Monitor(),
			Checked:     model.Desktop,
		},
		{
			ID:          "email",
			Label:       "Email digest",
			Description: "Collect unread updates in one email for a focused review.",
			Icon:        icons.Mail(),
			Checked:     model.Email,
		},
		{
			ID:          "mobile",
			Label:       "Mobile push",
			Description: "Receive important alerts when you are away from your computer.",
			Icon:        icons.Smartphone(),
			Checked:     model.Mobile,
		},
	}
	checkboxcard.CheckboxCards(options, checkboxcard.Options{
		Label: prop.Str("Notification channels"),
	})
}

// CheckboxCards02 demonstrates checkbox cards with right-aligned metadata labels.
//
//mila:example CheckboxCards-02
func CheckboxCards02(model *CardModel) {
	// Initialize model.Desktop, model.Email, and model.Mobile with ui.NewSignal on the owning model.
	options := []checkboxcard.Option{
		{
			ID:          "desktop",
			Label:       "Desktop notifications",
			Description: "Receive messages that need attention while you work.",
			Meta:        "Instant delivery",
			Checked:     model.Desktop,
		},
		{
			ID:          "email",
			Label:       "Email digest",
			Description: "Collect unread updates in one email for a focused review.",
			Meta:        "Once a day",
			Checked:     model.Email,
		},
		{
			ID:          "mobile",
			Label:       "Mobile push",
			Description: "Receive important alerts when you are away from your computer.",
			Meta:        "When away",
			Checked:     model.Mobile,
		},
	}
	checkboxcard.CheckboxCards(options, checkboxcard.Options{
		Label: prop.Str("Notification channels"),
	})
}

// CheckboxCards03 demonstrates full-width list checkbox cards with an unavailable option.
//
//mila:example CheckboxCards-03
func CheckboxCards03(model *CardModel) {
	// Initialize model.Desktop, model.Email, and model.Mobile with ui.NewSignal on the owning model.
	options := []checkboxcard.Option{
		{
			ID:          "desktop",
			Label:       "Desktop notifications",
			Description: "Receive messages that need attention while you work.",
			Meta:        "Instant delivery",
			Checked:     model.Desktop,
		},
		{
			ID:          "email",
			Label:       "Email digest",
			Description: "Collect unread updates in one email for a focused review.",
			Meta:        "Once a day",
			Checked:     model.Email,
		},
		{
			ID:             "mobile",
			Label:          "Mobile push",
			Description:    "Receive important alerts when you are away from your computer.",
			Meta:           "When away",
			Checked:        model.Mobile,
			DisabledReason: "Connect a mobile device first",
		},
	}
	checkboxcard.CheckboxCards(options, checkboxcard.Options{
		Label:  prop.Str("Notification channels"),
		Layout: checkboxcard.List,
	})
}
