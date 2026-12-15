package divider_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/divider"
)

func TestDividerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	section := ui.NewSignal("General")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
					divider.Divider(divider.Options{
						Text:  section.Get,
						Align: divider.Start,
					}).Key("divider-labeled-idle")
					divider.Divider(divider.Options{
						Variant: divider.Double,
						Inset:   true,
					}).Key("divider-double-idle")
					ui.Row().Style(s.Height(28), s.Gap(12), s.Align(s.Center)).Children(func() {
						ui.Text("Left")
						divider.Divider(divider.Options{
							Orientation: ui.Vertical,
							Length:      16,
						}).Key("divider-vertical-idle")
						ui.Text("Right")
					})
				})
			})
		})
	}, testkit.WithSize(460, 260))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Update reactive divider label and verify zero idle repaints.
	section.Set("Advanced")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
