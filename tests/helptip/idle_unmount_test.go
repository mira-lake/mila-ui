package helptip_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHelpTipZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("ClickTrigger", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		open := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
				ui.Show(mounted, func() {
					helptip.HelpTip(helptip.Options{
						Variant:  helptip.VariantHelp,
						Trigger:  helptip.TriggerClick,
						Label:    prop.Str("Quota help"),
						Title:    prop.Str("Workspace Quota"),
						Markdown: prop.Str("Tracks **active runs** and `cache` usage."),
						Open:     open,
						Sections: []helptip.Section{
							{
								Heading: "Shortcuts",
								Shortcuts: []helptip.ShortcutItem{
									{Label: "Toggle help", Keys: []string{"?"}},
								},
							},
						},
						Footer: &helptip.Action{Label: "Inspect rules", OnClick: func() {}},
					}).Key("helptip-click-idle")
				})
			})
		}, testkit.WithSize(560, 420))
		h.SetLocale("en")
		h.Frame()

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Open the HelpTip popover, verify it is visible and settles to zero idle repaints, then unmount while open.
		h.MustClickRole(ui.RoleButton, "Quota help")
		testkit.Settle(t, h, 120)
		if !open.Peek() || !h.HasText("Workspace Quota") {
			t.Fatalf("HelpTip click popover did not open: open=%t texts=%v", open.Peek(), h.Texts())
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("HoverTrigger", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		var scope hovercard.Scope

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
				ui.Show(mounted, func() {
					helptip.HelpTip(helptip.Options{
						Variant:  helptip.VariantInfo,
						Trigger:  helptip.TriggerHover,
						Scope:    &scope,
						Label:    prop.Str("Hover info"),
						Title:    prop.Str("Retention policy"),
						Markdown: prop.Str("Artifacts are retained for 30 days."),
					}).Key("helptip-hover-idle")
				})
			})
		}, testkit.WithSize(560, 420))
		h.SetLocale("en")
		h.Frame()

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Hover trigger to open via hover delay, verify settled zero idle repaints, then unmount while open.
		trigger := h.MustAccessByRole(ui.RoleButton, "Hover info")
		h.MoveTo(testkit.AccessCenter(trigger))
		testkit.Settle(t, h, 120)
		if !h.HasText("Retention policy") {
			t.Fatalf("HelpTip hover popover did not open: texts=%v", h.Texts())
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
