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

func TestWorkingBarEmptyTrailing(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width float32
		opts  working.BarOptions
	}{
		{"wide", 480, working.BarOptions{}},
		{"compact", 120, working.BarOptions{}},
		{"docked", 480, working.BarOptions{Docked: true, ShoulderInset: true}},
		{"minimal", 480, working.BarOptions{Minimal: true}},
		{"status", 480, working.BarOptions{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := working.BarData{Visible: true, Status: "Ready"}
			if tc.name != "status" {
				data.Snapshot.Metrics = []working.Metric{{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "12s", Known: true}}
			}
			show := ui.NewSignal(false)
			makeBar := func(o working.BarOptions) *testkit.Harness {
				return testkit.New(t, func() { working.Bar(barData(data), o) },
					testkit.WithSize(tc.width, 60), testkit.WithReduceMotion(true))
			}
			plain := makeBar(tc.opts)
			o := tc.opts
			o.Trailing = func() {
				ui.Show(show, func() { ui.ButtonBase().Style(s.Size(16, 16)).Label("Pin") })
			}
			h := makeBar(o)
			compare := func(stage string) {
				t.Helper()
				if h.MustAccessByRole(ui.RoleStatus, "Ready").Bounds != plain.MustAccessByRole(ui.RoleStatus, "Ready").Bounds ||
					!bytes.Equal(h.Image().Pix, plain.Image().Pix) {
					t.Fatalf("%s: empty controls changed the bar", stage)
				}
			}
			compare("first frame")
			plain.SetLocale("en")
			h.SetLocale("en")
			plain.SettleFrames(3)
			h.SettleFrames(3)
			compare("settled")
			show.Set(true)
			h.Frame()
			if o.Minimal {
				compare("minimal")
				return
			}
			pin := h.MustFind("Pin")
			if tc.name == "wide" || tc.name == "docked" {
				if d := h.MustAccessByRole(ui.RoleButton, "Details").Bounds; pin.X-d.X-d.W != 15 {
					t.Fatalf("expected the full separator before %v, got Details at %v", pin, d)
				}
			}
			withPin := h.Image().Pix
			h.SettleFrames(3)
			if !bytes.Equal(withPin, h.Image().Pix) {
				t.Fatal("controls shifted after appearing with reduced motion")
			}
			show.Set(false)
			h.Frame()
			compare("removed")
			h.SettleFrames(3)
			h.AssertIdle()
		})
	}
}
