package sessioncanvas_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestLaunchResetWhileIdle(t *testing.T) {
	for _, tc := range []struct {
		name    string
		reduced bool
	}{{"animated", false}, {"reduced", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var state sessioncanvas.LaunchState
			active := ui.NewSignal(false)
			ended := 0
			tt := panelTester(t, func() {
				sessioncanvas.LaunchCanvas(&state, sessioncanvas.LaunchCanvasOptions{
					Active:          active.Get,
					Title:           func() { ui.Text("Start") },
					SessionView:     func() { ui.Text("Session") },
					OnTransitionEnd: func() { ended++ },
				})
			}, 560, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.reduced}})
			state.Reset()
			tt.Advance(time.Second)
			if ended != 0 || tt.FrameRequested() || !tt.HasText("Start") {
				t.Fatal("reset did not leave the idle canvas at rest")
			}
			active.Set(true)
			tt.Frame()
			if tc.reduced && ended != 1 || !tc.reduced && (ended != 0 || !tt.FrameRequested() || !tt.HasText("Start")) {
				t.Errorf("unexpected first transition frame: ended=%d pending=%v", ended, tt.FrameRequested())
			}
			tt.Advance(time.Second)
			if ended != 1 || !tt.HasText("Session") || tt.HasText("Start") || tt.FrameRequested() {
				t.Fatalf("transition did not settle once: ended=%d pending=%v", ended, tt.FrameRequested())
			}
		})
	}
}

func TestLaunchResetDuringBatchedSwitch(t *testing.T) {
	for _, initial := range []bool{true, false} {
		var state sessioncanvas.LaunchState
		active := ui.NewSignal(initial)
		ended := 0
		tt := panelTester(t, func() {
			ui.Column().Children(func() {
				ui.Button("Switch").OnClick(func() {
					active.Set(!initial)
					state.Reset()
					active.Set(initial)
				})
				sessioncanvas.LaunchCanvas(&state, sessioncanvas.LaunchCanvasOptions{
					Active:          active.Get,
					Title:           func() { ui.Text("Start") },
					SessionView:     func() { ui.Text("Session") },
					OnTransitionEnd: func() { ended++ },
				})
			})
		}, 560, 360, ui.TesterOptions{})
		tt.Frame()
		clickNamed(t, tt, "Switch")
		tt.Advance(time.Second)
		want := 0
		if initial {
			want = 1
		}
		if tt.HasText("Start") == initial || tt.HasText("Session") != initial || ended != want {
			t.Errorf("active=%v start=%v session=%v ended=%d", initial, tt.HasText("Start"), tt.HasText("Session"), ended)
		}
	}
}
