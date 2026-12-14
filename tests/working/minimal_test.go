package working_test

import (
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingBarMinimalModeAndOptionalActivity(t *testing.T) {
	ref := working.MetricsRef{Session: "s1", Thread: "t1", Round: "1", Window: "w1"}
	snap := working.MetricsSnapshot{
		Ref: ref,
		Metrics: []working.Metric{
			{ID: "elapsed", Label: "Elapsed", Value: "12s", Known: true},
			{ID: "total", Label: "Total", Value: "24.8k", Known: true},
		},
	}

	type layoutMode struct {
		minimal      bool
		hideActivity bool
	}
	mode := ui.NewSignal(layoutMode{minimal: true, hideActivity: false})
	visible := ui.NewSignal(true)
	trailingRendered := false

	data := func() working.BarData {
		return working.BarData{
			Snapshot:        snap,
			Slot:            ref,
			Visible:         visible.Get(),
			Execution:       working.ExecutionWorking,
			AnimateActivity: true,
		}
	}
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		trailingRendered = false
		ui.Column().Style(st.Width(st.Fill)).Children(func() {
			ui.DynamicOn(mode.Get, func(m layoutMode) {
				working.WorkingBar(data, working.BarOptions{
					Docked:       true,
					Minimal:      m.minimal,
					HideActivity: m.hideActivity,
					Activity:     working.ActivityOrb,
					Trailing: func() {
						trailingRendered = true
						ui.Text("Utility")
					},
				})
			})

			ui.Text("Below bar")
		})
	}, 640, 200, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Minimal mode reserves 28 DIP, shows status text, and omits metrics, Details, and Trailing.
	below, ok := tt.Find("Below bar")
	if !ok || below.Y != 28 {
		t.Fatalf("minimal WorkingBar height = %v, want 28", below.Y)
	}
	if !tt.HasText("Working") {
		t.Fatal("minimal WorkingBar did not render status text")
	}
	if tt.HasText("24.8k") || tt.HasText("Details") || trailingRendered {
		t.Fatalf("minimal WorkingBar leaked workbench chrome: trailing=%v", trailingRendered)
	}
	statusWithMark, ok := tt.Find("Working")
	if !ok {
		t.Fatal("missing Working status bounds")
	}

	// HideActivity omits the leading mark so status text shifts to the leading edge.
	mode.Set(layoutMode{minimal: true, hideActivity: true})
	tt.Frame()
	statusPureText, ok := tt.Find("Working")
	if !ok || statusPureText.X >= statusWithMark.X {
		t.Fatalf("HideActivity did not remove leading mark: with=%v without=%v", statusWithMark.X, statusPureText.X)
	}

	// Invisible minimal bar still reserves its exact 28-DIP one-line slot so content never shifts.
	visible.Set(false)
	tt.Frame()
	belowHidden, ok := tt.Find("Below bar")
	if !ok || belowHidden.Y != 28 {
		t.Fatalf("hidden minimal WorkingBar collapsed slot: Y=%v want 28", belowHidden.Y)
	}
	if tt.HasText("Working") {
		t.Fatal("hidden minimal WorkingBar still rendered status text")
	}

	// Static minimal bar requests zero extra animation frames.
	visible.Set(true)
	tt.Frame()
	tt.Advance(time.Second - refresh)
	if pending(tt) {
		t.Fatal("reduced-motion minimal WorkingBar kept requesting frames")
	}

	// Switching back to Workbench mode restores metrics, Details, and Trailing (while honoring HideActivity).
	mode.Set(layoutMode{minimal: false, hideActivity: true})
	tt.Frame()
	belowWorkbench, ok := tt.Find("Below bar")
	if !ok || belowWorkbench.Y != 32 {
		t.Fatalf("docked workbench WorkingBar height = %v, want 32", belowWorkbench.Y)
	}
	if !tt.HasText("24.8k") || !tt.HasText("Details") || !trailingRendered {
		t.Fatalf("workbench mode did not restore readings/Details/Trailing: trailing=%v", trailingRendered)
	}
}
