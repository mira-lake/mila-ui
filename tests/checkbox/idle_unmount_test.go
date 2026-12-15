package checkbox_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCheckboxZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	checked := ui.NewSignal(false)
	tri := ui.NewSignal(ui.CheckMixed)
	pinned := ui.NewSignal(true)
	email := ui.NewSignal(true)
	digest := ui.NewSignal(false)

	groupItems := []checkbox.Item{
		{ID: "email", Label: prop.Str("Email updates"), Checked: email},
		{ID: "digest", Label: prop.Str("Weekly digest"), Checked: digest},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					checkbox.Checkbox(checked, checkbox.Options{
						Label:       prop.Str("Enable alerts"),
						Description: prop.Str("Notify when a build completes"),
					}).Key("checkbox-idle")
					checkbox.TriState(tri, checkbox.Options{
						Label: prop.Str("Select all environments"),
					}).Key("tristate-idle")
					checkbox.IconCheckbox(pinned, checkbox.IconCheckboxOptions{
						Label:       prop.Str("Pin workspace"),
						Icon:        icons.Plus,
						CheckedIcon: icons.Sparkles,
					}).Key("icon-checkbox-idle")
					checkbox.Group(groupItems, checkbox.CheckboxGroupOptions{
						Label: prop.Str("Notification channels"),
					}).Key("checkbox-group-idle")
				})
			})
		})
	}, testkit.WithSize(460, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Toggle each checkbox variant and verify animated transitions settle cleanly to zero idle repaints.
	h.MustClick("Enable alerts")
	tri.Set(ui.CheckOn)
	pinned.Set(false)
	digest.Set(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
