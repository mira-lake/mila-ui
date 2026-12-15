package link_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
)

func TestLinkZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	label := ui.NewSignal("Documentation")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					link.Link(label, "https://example.com/docs", link.Options{
						Underline: true,
						External:  true,
						Icon:      icons.Sparkles,
					}).Key("link-external-idle")
					link.Navigation("Release guide", "/releases", link.Options{}, false).Key("link-nav-idle")
					link.Navigation("Archive", "/archive", link.Options{}, true).Key("link-nav-muted-idle")
				})
			})
		})
	}, testkit.WithSize(420, 240))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Hover and update reactive link text, then verify zero idle repaints.
	h.MustHover("Documentation")
	label.Set("API Reference")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
