package input_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestInputZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	textVal := ui.NewSignal("hello")
	passVal := ui.NewSignal("secret")
	reveal := ui.NewSignal(false)
	searchVal := ui.NewSignal("")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					input.Input(textVal, input.Options{
						Label:       prop.Str("Project name"),
						Placeholder: prop.Str("Enter name"),
						Icon:        icons.Folder,
					}).Key("input-basic-idle")

					input.PasswordInput(passVal, input.Options{
						Label:  prop.Str("Token"),
						Reveal: reveal,
					}).Key("input-password-idle")

					input.SearchInput(searchVal, input.SearchOptions{
						Label: prop.Str("Filter items"),
					}).Key("input-search-idle")
				})
			})
			ui.Button("Outside focus target")
		})
	}, testkit.WithSize(440, 320))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Focus SearchInput, type text, blur to outside button, and verify settling back to zero idle repaints.
	h.MustClick("Filter items")
	h.Type("query")
	h.MustClick("Outside focus target")
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Focus Project name input (starting caret blink) and verify clean unmount cancels timers immediately.
	h.MustClick("Project name")
	h.SettleFrames(4)
	testkit.AssertCleanUnmount(t, h, mounted)
}
