package tableofcontents_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
)

func TestTableOfContentsZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var state tableofcontents.State
	t.Cleanup(state.Reset)

	items := ui.NewSignalFunc([]tableofcontents.Item{
		{ID: "intro", Label: "Introduction", Level: 1, Position: 0},
		{ID: "arch", Label: "Architecture", Level: 2, Position: 320},
		{ID: "perf", Label: "Performance", Level: 2, Position: 680},
		{ID: "deploy", Label: "Deployment", Level: 1, Position: 1040},
	}, slices.Equal)
	reading := ui.NewSignal(tableofcontents.Reading{Y: 0, Max: 1200, Height: 240})

	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(220), s.Height(300), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				tableofcontents.Navigation(&state, items, reading.Get, tableofcontents.Options{
					Label:      prop.Str("On this page"),
					Height:     240,
					OnNavigate: func(string) {},
				}).Key("toc-idle")
			})
		})
	}, testkit.WithSize(260, 320))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Advance reading position to animate the active indicator, settle, and re-verify zero idle repaints.
	reading.Set(tableofcontents.Reading{Y: 720, Max: 1200, Height: 240})
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger another reading change and unmount mid-motion to verify clean teardown.
	reading.Set(tableofcontents.Reading{Y: 160, Max: 1200, Height: 240})
	h.SettleFrames(2)
	testkit.AssertCleanUnmount(t, h, mounted)
	state.Reset()
}
