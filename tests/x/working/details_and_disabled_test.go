package working_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestWorkingDetailIndexScalingAndDuplicateIDPrecedence(t *testing.T) {
	t.Run("thousand-toned-rows", func(t *testing.T) {
		const count = 1000
		metrics := make([]working.Metric, count)
		for i := range count {
			metrics[i] = working.Metric{
				ID:        fmt.Sprintf("m-%04d", i),
				Label:     fmt.Sprintf("Metric %04d", i),
				Value:     fmt.Sprintf("%d", i),
				Known:     true,
				Group:     "Stress",
				Tone:      working.MetricToneWarning,
				AlertNote: fmt.Sprintf("Alert %04d", i),
			}
		}
		ref := working.MetricsRef{Round: "9", Window: "scale"}
		snap := working.MetricsSnapshot{Ref: ref, Metrics: metrics}
		snapSig := ui.NewSignalFunc(snap, nil)
		tt := newWindow(t, func() {
			working.Bar(func() working.BarData {
				return working.BarData{Visible: true, Status: "Ready", Slot: ref, Snapshot: snapSig.Get()}
			}, working.BarOptions{MetricsOptions: working.MetricsOptions{IDs: []string{}}})
		}, 640, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		tt.AssertBudget("toned details initial open", testkit.Budget{
			Made:    testkit.AtMost(count*18 + 64),
			Remakes: testkit.Zero,
		}, func() {
			tt.MustClick("Details")
			tt.Frame()
		})
		if !tt.HasText("Alert 0000") || !tt.HasText("Alert 0999") {
			t.Fatal("details popover missing first or last toned metric alert")
		}

		// Update first and last toned rows and confirm refresh stays bounded without rebuilding all 1000 rows.
		updated := make([]working.Metric, count)
		copy(updated, metrics)
		updated[0].Value, updated[0].AlertNote = "9999", "Updated 0000"
		updated[count-1].Value, updated[count-1].AlertNote = "8888", "Updated 0999"
		snap.Metrics = updated
		tt.AssertBudget("toned details update", testkit.Budget{
			Made:    testkit.AtMost(32),
			Remakes: testkit.Zero,
		}, func() {
			snapSig.Set(snap)
			tt.Frame()
		})
		if !tt.HasText("Updated 0000") || tt.HasText("Alert 0000") {
			t.Fatal("details popover did not reflect updated first toned metric")
		}
		if !tt.HasText("Updated 0999") || tt.HasText("Alert 0999") {
			t.Fatal("details popover did not reflect updated last toned metric")
		}
	})

	t.Run("grouped-first-id-wins", func(t *testing.T) {
		ref := working.MetricsRef{Round: "2", Window: "dup-grouped"}
		snap := working.MetricsSnapshot{
			Ref: ref,
			Metrics: []working.Metric{
				{ID: "hit", Label: "Cache hit", Value: "11%", Known: true, Group: "Cache", Tone: working.MetricToneWarning, AlertNote: "First alert"},
				{ID: "hit", Label: "Cache hit", Value: "99%", Known: true, Group: "Cache", Tone: working.MetricToneDanger, AlertNote: "Second alert"},
			},
		}
		tt := newWindow(t, func() {
			working.Bar(barData(working.BarData{
				Visible: true, Status: "Ready", Slot: ref, Snapshot: snap,
			}), working.BarOptions{MetricsOptions: working.MetricsOptions{IDs: []string{}}})
		}, 640, 420, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.MustClick("Details")
		tt.Frame()
		if !tt.HasText("First alert") {
			t.Fatal("grouped details did not preserve first-occurrence toned metric")
		}
		if tt.HasText("Second alert") {
			t.Fatal("grouped details overwrote first-occurrence metric with duplicate ID")
		}
	})

	t.Run("structured-last-id-wins", func(t *testing.T) {
		ref := working.MetricsRef{Round: "3", Window: "dup-structured"}
		snap := working.MetricsSnapshot{
			Ref:      ref,
			Terminal: true,
			Metrics: []working.Metric{
				{ID: working.MetricIDHit, Label: "Cache hit", Value: "11%", Known: true, Tone: working.MetricToneWarning, AlertNote: "Earlier hit"},
				{ID: working.MetricIDHit, Label: "Cache hit", Value: "88%", Known: true, Tone: working.MetricTonePositive, AlertNote: "Latest hit"},
			},
		}
		tt := newWindow(t, func() {
			working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{IDs: []string{}})
		}, 640, 420, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.MustClick("Details")
		tt.Frame()
		if !tt.HasText("88%") || !tt.HasText("Latest hit") {
			t.Fatal("structured details did not preserve last-occurrence semantics")
		}
		if tt.HasText("Earlier hit") {
			t.Fatal("structured details retained earlier duplicate value")
		}
	})

	t.Run("empty-detail-ids-preserves-heading-and-metadata", func(t *testing.T) {
		ref := working.MetricsRef{Round: "5", Window: "empty-details"}
		snap := working.MetricsSnapshot{
			Ref:          ref,
			Terminal:     true,
			RequestCount: "4",
			Metrics: []working.Metric{
				{ID: "total", Label: "Total", Value: "120", Known: true, Group: "Usage"},
			},
		}
		tt := newWindow(t, func() {
			working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{
				IDs:       []string{},
				DetailIDs: []string{},
			})
		}, 640, 420, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.MustClick("Details")
		tt.Frame()
		if !tt.HasText("Round 5") || !tt.HasText("4") {
			t.Fatal("empty DetailIDs dropped round heading or request metadata")
		}
		if tt.HasText("120") {
			t.Fatal("empty DetailIDs leaked metric rows")
		}
	})
}

func TestWorkingDisabledContract(t *testing.T) {
	t.Run("WorkingBar", func(t *testing.T) {
		ref := working.MetricsRef{Round: "1", Window: "dis-bar"}
		base := working.BarData{
			Visible: true,
			Status:  "Ready",
			Slot:    ref,
			Snapshot: working.MetricsSnapshot{
				Ref: ref,
				Metrics: []working.Metric{
					{ID: "total", Label: "Total", Value: "42", Known: true},
				},
			},
		}
		data := ui.NewSignalFunc(base, nil)
		opens := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return working.Bar(data.Get, working.BarOptions{
					MetricsOptions: working.MetricsOptions{IDs: []string{}},
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				next := base
				next.Status = "Working"
				data.Set(next)
				h.Frame()
				data.Set(base)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				btn, ok := h.AccessByRole(ui.RoleButton, "")
				if !ok {
					t.Fatal("missing WorkingBar details button")
				}
				h.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
				h.Frame()
				if _, open := h.AccessByRole(ui.RolePopup, ""); open {
					opens++
					h.Key(0, ui.KeyEscape)
					h.Frame()
				}
			},
			Fires: func() int { return opens },
		})
	})

	t.Run("RoundMetrics", func(t *testing.T) {
		ref := working.MetricsRef{Round: "1", Window: "dis-round"}
		base := working.MetricsSnapshot{
			Ref:      ref,
			Terminal: true,
			Metrics: []working.Metric{
				{ID: "total", Label: "Total", Value: "42", Known: true},
			},
		}
		snap := ui.NewSignalFunc(base, nil)
		opens := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return working.RoundMetrics(snap.Get, refOf(ref), working.MetricsOptions{IDs: []string{}})
			},
			ChurnInternal: func(h *testkit.Harness) {
				next := base
				next.Metrics = []working.Metric{{ID: "total", Label: "Total", Value: "43", Known: true}}
				snap.Set(next)
				h.Frame()
				snap.Set(base)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				btn, ok := h.AccessByRole(ui.RoleButton, "")
				if !ok {
					t.Fatal("missing RoundMetrics details button")
				}
				h.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
				h.Frame()
				if _, open := h.AccessByRole(ui.RolePopup, ""); open {
					opens++
					h.Key(0, ui.KeyEscape)
					h.Frame()
				}
			},
			Fires: func() int { return opens },
		})
	})
}
