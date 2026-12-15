package stepper_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

func TestStepperZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := stepper.NewState()
	if err := st.Replace([]stepper.StepItem{
		{ID: "prepare", Title: "Prepare", Detail: "Check prerequisites", State: status.Done},
		{ID: "build", Title: "Build", Detail: "Compile artifacts", State: status.Pending},
		{ID: "verify", Title: "Verify", Detail: "Run checks", State: status.Pending},
	}, "build"); err != nil {
		t.Fatal(err)
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				stepper.Stepper(st.StepItems, stepper.Options{
					Label:       prop.Str("Release steps"),
					Current:     st.Current,
					Style:       stepper.Numbers,
					LabelsBelow: true,
					OnSelect:    func(id string) { st.SetCurrent(id) },
				}).Key("stepper-idle")
			})
		})
	}, testkit.WithSize(600, 260))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Advance active step and update step status, then verify zero idle repaints after settling.
	st.Update("build", status.Done, "Compiled cleanly")
	st.SetCurrent("verify")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
