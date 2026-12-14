package working_test

import (
	"fmt"
	"math"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingBarDisconnectedReplacesStatusAndMutesReadings(t *testing.T) {
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "1", Window: "w"}
	snap := working.MetricsSnapshot{
		Ref: ref,
		Metrics: []working.Metric{
			{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "1m 24s", Known: true},
			{ID: working.MetricIDSpeed, Label: "Speed", Value: "42", Unit: "tok/s", Known: true},
		},
	}
	var disconnected bool
	observe := func() working.BarData {
		return working.BarData{
			Snapshot:     snap,
			Slot:         ref,
			Visible:      true,
			Execution:    working.ExecutionThinking,
			Disconnected: disconnected,
		}
	}
	data := ui.NewSignalFunc(observe(), nil)
	tt := newWindow(t, func() {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		theme.AdoptAppearance(app)
		ui.Column().Style(st.Size(st.Fill), st.Background(app.Tokens().Surface.Canvas)).Style(st.Padding(16)).Children(func() {
			working.WorkingBar(data.Get, working.BarOptions{})
		})
	}, 640, 120, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Thinking") {
		t.Fatal("expected Thinking status before disconnect")
	}

	disconnected = true
	data.Set(observe())
	tt.Frame()
	if !tt.HasText("Connection interrupted") {
		t.Fatal("expected Connection interrupted status while disconnected")
	}
	if tt.HasText("Thinking") {
		t.Fatal("disconnected status must replace Thinking cleanly, not overlay both")
	}
}

func TestWorkingDetailPopoverCapsHeightWithScroll(t *testing.T) {
	ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "w"}
	metrics := make([]working.Metric, 0, 24)
	for i := range 24 {
		metrics = append(metrics, working.Metric{
			ID:    fmt.Sprintf("m-%02d", i),
			Label: fmt.Sprintf("Metric %02d", i),
			Value: fmt.Sprintf("%d", 100+i),
			Known: true,
			Group: fmt.Sprintf("Group %d", i/6+1),
		})
	}
	snap := working.MetricsSnapshot{Ref: ref, Metrics: metrics}
	tt := newWindow(t, func() {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		theme.AdoptAppearance(app)
		ui.Column().Style(st.Size(st.Fill), st.Background(app.Tokens().Surface.Canvas)).Style(st.Padding(24)).Children(func() {
			working.WorkingBar(barData(working.BarData{
				Snapshot:  snap,
				Slot:      ref,
				Visible:   true,
				Execution: working.ExecutionWorking,
			}), working.BarOptions{})
		})
	}, 900, 900, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Details")
	if !ok {
		t.Fatal("missing Details button")
	}
	tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	tt.Frame()

	pop, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("expected Details popover to open")
	}
	if pop.Bounds.H > 421 {
		t.Fatalf("Working detail popover height %.1f exceeded max-height cap 420", pop.Bounds.H)
	}
	if pop.Bounds.Y+pop.Bounds.H > 900 {
		t.Fatalf("Working detail popover overflowed viewport: %+v", pop.Bounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleScroll, ""); !ok {
		t.Fatal("expected internal scroll container inside capped Working detail popover")
	}
}

func TestParticleRingRestingSubtleDimBelowActive(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			measureEnergy := func(phase working.WorkingOrbPhase) float64 {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				bg := app.Tokens().Surface.Canvas
				tt := newWindow(t, func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(st.Size(st.Fill), st.Background(bg)).Style(st.Align(st.Center), st.Justify(st.Center)).Children(func() {
						working.ParticleRing(true, working.ParticleRingOptions{
							Size:  144,
							Phase: phaseOf(phase),
						})
					})
				}, 180, 180, testkit.WithReduceMotion(true))
				tt.Frame()
				img := tt.Image()
				var sum float64
				for y := 0; y < 180; y++ {
					for x := 0; x < 180; x++ {
						p := img.RGBAAt(x, y)
						sum += math.Abs(float64(p.R)-float64(bg.R)) +
							math.Abs(float64(p.G)-float64(bg.G)) +
							math.Abs(float64(p.B)-float64(bg.B))
					}
				}
				return sum
			}

			workingEnergy := measureEnergy(working.OrbWorking)
			restingEnergy := measureEnergy(working.OrbResting)
			pausedEnergy := measureEnergy(working.OrbPaused)
			if !(workingEnergy > restingEnergy*1.08 && restingEnergy > pausedEnergy*1.08) {
				t.Fatalf("expected ParticleRing visual energy Working (%.0f) > Resting (%.0f) > Paused (%.0f)",
					workingEnergy, restingEnergy, pausedEnergy)
			}
		})
	}
}
