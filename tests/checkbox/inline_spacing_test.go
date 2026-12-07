package checkbox_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCheckboxGroupInlineGapExceedsInternalGap(t *testing.T) {
	a, b, cVal := true, false, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			checkbox.CheckboxGroup(c, checkbox.CheckboxGroupOptions{
				Label:  "Notifications",
				Inline: true,
				Items: []checkbox.Item{
					{ID: "mail", Label: "Mail", Checked: &a},
					{ID: "desktop", Label: "Desktop", Checked: &b},
					{ID: "editor", Label: "Sound", Checked: &cVal},
				},
			})
		})
	}, 480, 160)

	mail, ok1 := tt.AccessByRole(ui.RoleCheckBox, "Mail")
	desktop, ok2 := tt.AccessByRole(ui.RoleCheckBox, "Desktop")
	if !ok1 || !ok2 {
		t.Fatalf("missing inline checkboxes: ok1=%t ok2=%t", ok1, ok2)
	}
	gap := desktop.Bounds.X - (mail.Bounds.X + mail.Bounds.W)
	if gap <= float32(theme.SpaceControl) {
		t.Fatalf("inline checkbox horizontal gap = %.1f, want strictly greater than internal gap %.1f", gap, theme.SpaceControl)
	}
}
