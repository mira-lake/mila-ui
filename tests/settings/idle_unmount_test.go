package settings_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSettingsZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	activeTab := ui.NewSignal("general")
	pinned := ui.NewSignal(true)
	expanded := ui.NewSignal(false)
	autoSave := ui.NewSignal(true)
	tint := ui.NewSignal(theme.TintPercent(40))
	var tintEdit settings.SliderEdit

	items := []settings.SubNavItem{
		{ID: "general", Label: "General"},
		{ID: "appearance", Label: "Appearance"},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(mounted, func() {
				settings.Page(settings.PageOptions{}, func() {
					settings.PageHeader(settings.PageHeaderOptions{
						Title:       prop.Str("Workspace settings"),
						Description: prop.Str("Configure behavior and appearance."),
						Divider:     true,
					})
					settings.SubNavLayout(activeTab, items, settings.SubNavOptions{
						Label:           prop.Str("Settings sections"),
						ViewportHeight:  480,
						PanelOwnsScroll: true,
					}, func(id string) {
						settings.PinnedStage(pinned, settings.PinnedStageOptions{
							Title:          prop.Str("Live preview"),
							ViewportHeight: 420,
						}, func() {
							ui.Text("Preview: " + id)
						}, func() {
							settings.Section(settings.SectionOptions{
								Title: prop.Str("Preferences"),
							}, func(sc *settings.Scope) {
								sc.Row(settings.RowOptions{
									Title:    prop.Str("Auto save"),
									Modified: func() bool { return !autoSave.Get() },
									OnReset:  func() { autoSave.Set(true) },
								}, func() {
									toggle.Switch(autoSave, toggle.SwitchOptions{Label: prop.Str("Auto save")})
								})
								sc.DisclosureRow(expanded, settings.DisclosureRowOptions{
									Title:   prop.Str("Advanced options"),
									Summary: prop.Str("Collapsed"),
								}, func() {
									ui.Text("Advanced detail content")
								})
								settings.TintRow(&tintEdit, tint, settings.TintRowOptions{
									Title: prop.Str("Icon tint"),
								})
							})
						})
					})
				}).Key("settings-page-idle")
			})
		})
	}, testkit.WithSize(840, 680))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Switch section, expand disclosure row, unpin stage, settle, and verify return to zero idle repaints.
	activeTab.Set("appearance")
	expanded.Set(true)
	pinned.Set(false)
	h.Frame()
	testkit.Settle(t, h, 120)
	if !h.HasText("Advanced detail content") {
		t.Fatal("DisclosureRow did not expand")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
