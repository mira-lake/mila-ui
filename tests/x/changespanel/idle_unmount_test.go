package changespanel_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestChangesPanelZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st changespanel.State
	data := sampleChangesData()
	data.Notes = sampleNotes()
	dataSig := ui.NewSignal(&data)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(mounted, func() {
				changespanel.Panel(&st, dataSig, changespanel.Options{}).Key("changes-idle")
			})
		})
	}, testkit.WithSize(960, 720))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
