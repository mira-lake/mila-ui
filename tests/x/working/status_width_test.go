package working_test

import (
	"bytes"
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestFailedStatusWithTrailingActions(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, docked := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dock=%t", dir.String(), docked), func(t *testing.T) {
				ref := working.MetricsRef{Round: "1", Window: "main"}
				d := working.BarData{
					Slot:            ref,
					Visible:         true,
					Execution:       working.ExecutionWorking,
					AnimateActivity: true,
					Snapshot: working.MetricsSnapshot{
						Ref: ref,
						Metrics: []working.Metric{
							{ID: "elapsed", Label: "Elapsed", Value: "12s", Known: true},
						},
					},
				}
				data := ui.NewSignalFunc(d, nil)
				width := ui.NewSignal(float32(336))
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(width)).Children(func() {
						working.Bar(data.Get, working.BarOptions{
							Docked: docked,
							Trailing: func() {
								for i, v := range []float32{28, 58, 48} {
									ui.ButtonBase().Style(s.Size(v, 24)).
										Label([]string{"Todos", "Goal", "Tasks"}[i])
								}
							},
						})
					})
				}, testkit.WithSize(760, 200), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SetDirection(dir)
				status := func(label string) float32 {
					h.SettleFrames(4)
					return h.MustAccessByRole(ui.RoleStatus, label).Bounds.W
				}
				initial := status("Working")
				width.Set(230)
				status("Working")
				d.Execution = working.ExecutionFailed
				d.Snapshot.Terminal, d.Snapshot.Outcome = true, "Failed"
				data.Set(d)
				narrow := status("Failed")
				detail := h.MustAccessByRole(ui.RoleButton, "Details").Bounds.W
				changed := func() bool {
					before := bytes.Clone(h.Image().Pix)
					d.Status = "Failed!"
					data.Set(d)
					status("Failed!")
					diff := !bytes.Equal(before, h.Image().Pix)
					d.Status = ""
					data.Set(d)
					status("Failed")
					return diff
				}
				smallDiff := changed()
				width.Set(336)
				restored := status("Failed")
				largeDiff := changed()
				if initial <= 0 || restored <= 0 || !largeDiff {
					t.Fatal("wide control failed")
				}
				if narrow < 32 || !smallDiff || detail < 24 {
					t.Error("Failed invisible at 230 DIP")
				}
			})
		}
	}
}

func TestWorkingBarInitialSpacing(t *testing.T) {
	var positions []float32
	h := testkit.New(t, func() {
		working.Bar(barData(working.BarData{Visible: true, Status: "Ready"}), working.BarOptions{Trailing: func() {
			el := ui.Button("Task")
			size := el.Size()
			ui.Watch(size.Get, func(sz, _ ui.Size) {
				if sz.Width > 0 {
					positions = append(positions, el.LayoutBounds().X)
				}
			})
			ui.AfterFrame(func() { positions = append(positions, el.LayoutBounds().X) })
		}})
	}, testkit.WithSize(600, 100))
	h.SettleFrames(4)
	if len(positions) < 2 || positions[0] != positions[len(positions)-1] {
		t.Errorf("trailing positions = %v", positions)
	}
}
