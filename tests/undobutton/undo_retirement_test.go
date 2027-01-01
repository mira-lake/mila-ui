package undobutton_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func TestUndoButtonUnmountStopsPaint(t *testing.T) {
	for _, stage := range []string{"committing", "pending", "retracting"} {
		t.Run(stage, func(t *testing.T) {
			var state undobutton.State
			t.Cleanup(state.Reset)
			var ticket uint64
			shown := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				if stage != "committing" {
					// Keep the next fill or drain paint well beyond the unmount frame.
					motion.Adopt(motion.Policy{MaxFPS: 10})
				}
				ui.Show(shown, func() {
					undobutton.Button(&state, "Archive", undobutton.Options{
						OnCommit: func(id uint64) { ticket = id },
					})
				})
			}, testkit.WithSize(720, 320), testkit.WithoutTheme())
			tt.SetReduceMotion(false)
			tt.Frame()
			if stage == "committing" {
				// Leave the pointer over the button as the busy outline starts.
				tt.MustClick("Archive")
				tt.Advance(2500 * time.Millisecond)
				if state.Phase() != undobutton.Committing || ticket == 0 {
					t.Fatal("missing commit")
				}
			} else {
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeySpace)
				tt.Advance(700 * time.Millisecond)
				if state.Phase() != undobutton.Pending {
					t.Fatal("missing undo window")
				}
				if stage == "retracting" {
					tt.Key(0, ui.KeySpace)
					if state.Phase() != undobutton.Idle {
						t.Fatal("second Space did not cancel the undo window")
					}
				}
			}
			if delay, ok := tt.NextTimer(); !ok || delay > 100*time.Millisecond {
				t.Fatalf("missing scheduled paint before unmount: delay=%v scheduled=%t", delay, ok)
			}
			shown.Set(false)
			tt.Frame()
			switch stage {
			case "retracting":
				if n := tt.Timers(); n != 0 {
					t.Fatalf("unmount left %d timers", n)
				}
				if state.Phase() != undobutton.Idle {
					t.Fatalf("retracting unmount phase=%v, want Idle", state.Phase())
				}
			case "committing":
				if n := tt.Timers(); n != 0 {
					t.Fatalf("committing unmount left %d paint timers", n)
				}
				if state.Phase() != undobutton.Committing || !state.Complete(ticket, nil) {
					t.Fatal("committing unmount lost its attempt or rejected receipt")
				}
				tt.Advance(700 * time.Millisecond)
				if !state.Settled() || tt.Timers() != 0 {
					t.Fatalf("unmounted committing receipt did not settle cleanly: settled=%v timers=%d", state.Settled(), tt.Timers())
				}
			case "pending":
				// Paint pacer timer stopped; only State's countdown deadline timer remains.
				if delay, ok := tt.NextTimer(); !ok || tt.Timers() != 1 || delay < time.Second {
					t.Fatalf("pending unmount timers=%d delay=%v, want only 1 deadline timer", tt.Timers(), delay)
				}
				if tt.FrameRequested() || tt.Animating() {
					t.Fatal("pending unmount kept requesting paint frames")
				}
				tt.Advance(2 * time.Second)
				if state.Phase() != undobutton.Committing || ticket == 0 {
					t.Fatalf("pending unmount did not commit: phase=%v ticket=%d", state.Phase(), ticket)
				}
				if !state.Complete(ticket, nil) {
					t.Fatal("unmounted commit rejected receipt")
				}
				tt.Advance(700 * time.Millisecond)
				if !state.Settled() || tt.Timers() != 0 {
					t.Fatalf("unmounted pending receipt did not settle cleanly: settled=%v timers=%d", state.Settled(), tt.Timers())
				}
			}
			tt.AssertClean()
			tt.AssertIdle()
		})
	}
}
