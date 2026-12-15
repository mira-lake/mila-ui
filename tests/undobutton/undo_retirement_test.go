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
					tt.Key(0, ui.KeyEscape)
					if state.Phase() != undobutton.Idle {
						t.Fatal("Escape did not cancel the undo window")
					}
				}
			}
			if delay, ok := tt.NextTimer(); !ok || delay > 100*time.Millisecond {
				t.Fatalf("missing scheduled paint before unmount: delay=%v scheduled=%t", delay, ok)
			}
			shown.Set(false)
			tt.Frame()
			if n := tt.Timers(); n != 0 {
				t.Fatalf("unmount left %d timers", n)
			}
			if state.Phase() != undobutton.Idle || state.Complete(ticket, nil) {
				t.Fatal("unmount retained the attempt")
			}
		})
	}
}
