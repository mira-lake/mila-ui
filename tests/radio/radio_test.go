package radio_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/radio"
)

func TestRadioDescriptionAndKeyboardShareOneTarget(t *testing.T) {
	selected := 0
	disableSecond := false
	const description = "Notify me when someone mentions me or replies directly to a message."
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Button(c, "Before")
			ui.RadioGroup(c, func() {
				radio.Radio(c.Key(1), &selected, 1, radio.Options{Label: "All"})
				radio.Radio(c.Key(2), &selected, 2, radio.Options{Label: "Mentions", Description: description, Disabled: disableSecond})
				radio.Radio(c.Key(3), &selected, 3, radio.Options{Label: "Off"})
			}).Label("Notifications").FillWidth()
			ui.Button(c, "After")
		})
	}, 210, 420)
	second, ok := tt.AccessByRole(ui.RoleRadio, "Mentions")
	if !ok || second.Checked || selected != 0 || second.Description != description || second.Bounds.H <= 40 {
		t.Fatal("missing unselected descriptive radio", second)
	}
	x, y := second.Bounds.X+42, second.Bounds.Y+second.Bounds.H-8
	tt.ClickAt(x, y)
	if selected != 2 {
		t.Fatal("clicking the wrapped description did not select its row")
	}
	tt.Key(0, ui.KeyRight)
	if selected != 3 || !tt.Focused("Off") {
		t.Fatal("arrow did not move selection and focus")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("radio group should take one Tab stop")
	}
	tt.Press(x, y)
	disableSecond = true
	tt.Release(x, y)
	second, _ = tt.AccessByRole(ui.RoleRadio, "Mentions")
	if selected != 3 || !second.Disabled || second.Checked {
		t.Fatal("option disabled before release accepted input", second)
	}
}
