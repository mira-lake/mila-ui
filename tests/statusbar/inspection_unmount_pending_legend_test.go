package statusbar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/statusbar"
)

func TestInspectionUnmountPendingLegend(t *testing.T) {
	var insp statusbar.Inspection
	show := ui.NewSignal(true)

	dict := ui.NewSignalFunc([]statusbar.Status{{ID: "blue", Label: "Blue"}}, nil)
	opts := statusbar.LegendOptions{Inspection: &insp}
	h := testkit.New(t, func() {
		statusbar.Legend(dict, opts)
		ui.Show(show, func() {
			pending, _ := ui.NewAsyncSource[[]statusbar.Status]()
			statusbar.Legend(pending, opts)
		})
	}, testkit.WithSize(400, 160))
	h.SettleFrames(2)
	h.MoveTo(ui.Point{X: 300, Y: 120})
	insp.SetPinned("blue")
	h.Frame()
	dict.Set([]statusbar.Status{
		{ID: "red", Label: "Red"},
	})
	h.Frame()
	if insp.Pinned() != "blue" {
		t.Fatal("pending legend lost its pin")
	}
	show.Set(false)
	h.SettleFrames(3)
	h.MustAccessByRole(ui.RoleToggleButton, "Red")
	if insp.Pinned() != "" || insp.ActiveStatus() != "" {
		t.Fatalf("pin=%q active=%q", insp.Pinned(), insp.ActiveStatus())
	}
}
