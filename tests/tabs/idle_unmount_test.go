package tabs_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestTabsZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	selected := ui.NewSignal("overview")
	items := []tabs.Item{
		{ID: "overview", Label: "Overview", Content: func() { ui.Text("Overview content") }},
		{ID: "metrics", Label: "Metrics", Content: func() { ui.Text("Metrics content") }},
		{ID: "settings", Label: "Settings", Closable: true, Content: func() { ui.Text("Settings content") }},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				tabs.Tabs(selected, items, tabs.Options{
					OnClose: func(string) {},
				}).Key("tabs-idle")
			})
		})
	}, testkit.WithSize(560, 320))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Switch tabs by click, settle indicator motion, and re-verify zero idle repaints.
	h.MustClick("Metrics")
	testkit.Settle(t, h, 120)
	if selected.Peek() != "metrics" || !h.HasText("Metrics content") {
		t.Fatalf("tab switch failed: selected=%q texts=%v", selected.Peek(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("Settings")
	testkit.Settle(t, h, 120)
	if selected.Peek() != "settings" || !h.HasText("Settings content") {
		t.Fatalf("second tab switch failed: selected=%q texts=%v", selected.Peek(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}
