package timerexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	timerexamples "github.com/mira-lake/mila-ui/examples/timer"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestTimerReadoutExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	cases := []struct {
		name      string
		build     func()
		wantCount int
		wantText  string
	}{
		{"Timer-01", timerexamples.Timer01, 1, "12.80"},
		{"Timer-02", timerexamples.Timer02, 3, "12.80"},
		{"Timer-03", timerexamples.Timer03, 3, "12.80"},
		{"Timer-04", timerexamples.Timer04, 4, "01:02:03"},
		{"Timer-05", timerexamples.Timer05, 7, "Overdue"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(640), style.Padding(theme.SpaceGroup)).Children(tc.build)
			}, 720, 240)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if !tt.HasText(tc.wantText) {
				t.Fatalf("missing expected text %q; got %v", tc.wantText, tt.Texts())
			}
			count := 0
			for _, node := range tt.AccessAll() {
				if node.Role == ui.RoleTimer {
					count++
				}
			}
			if count != tc.wantCount {
				t.Fatalf("RoleTimer count = %d, want %d", count, tc.wantCount)
			}
		})
	}
}

func TestTimerInteractiveExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)

	t.Run("Timer-06", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &timerexamples.Model{Clock: ui.NewSignal(timerexamples.Clock{})}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				timerexamples.Timer06(model)
			})
		}, 420, 140)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if a, ok := tt.AccessByRole(ui.RoleTimer, "Remaining time"); !ok || a.Value != "00:15" {
			t.Fatalf("initial countdown = %+v, found %t", a, ok)
		}
		if err := tt.Click("Start timer"); err != nil {
			t.Fatalf("click Start timer: %v", err)
		}
		tt.Advance(2 * time.Second)
		if model.Clock.Peek().Phase != timer.Running {
			t.Fatalf("phase = %v, want Running", model.Clock.Peek().Phase)
		}
		tt.Advance(14 * time.Second)
		a, ok := tt.AccessByRole(ui.RoleTimer, "Remaining time")
		if !ok || a.Value != "00:00" {
			t.Fatalf("countdown did not finish cleanly: ok=%v node=%+v", ok, a)
		}
		if got := model.Clock.Peek(); got.Phase != timer.Finished || got.Elapsed != 15*time.Second {
			t.Fatalf("host clock after finish = %+v, want Finished with 15s elapsed", got)
		}
	})

	t.Run("Timer-07", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &timerexamples.Model{Clock: ui.NewSignal(timerexamples.Clock{})}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				timerexamples.Timer07(model)
			})
		}, 420, 140)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Start timer"); err != nil {
			t.Fatalf("click Start timer: %v", err)
		}
		tt.Advance(1200 * time.Millisecond)
		if err := tt.Click("Pause timer"); err != nil {
			t.Fatalf("click Pause timer: %v", err)
		}
		if model.Clock.Peek().Phase != timer.Paused || model.Clock.Peek().Elapsed < time.Second {
			t.Fatalf("unexpected paused clock: %+v", model.Clock.Peek())
		}
		if err := tt.Click("Reset timer"); err != nil {
			t.Fatalf("click Reset timer: %v", err)
		}
		if model.Clock.Peek().Phase != timer.Idle || model.Clock.Peek().Elapsed != 0 {
			t.Fatalf("reset did not restore idle clock: %+v", model.Clock.Peek())
		}
	})
}
