package progressring_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/progressring"
)

func TestProgressRingDisabledAncestorStopsBreathingAndTransitions(t *testing.T) {
	disabled := false
	completed := 1
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Disabled(disabled).Children(func() {
			progressring.Ring(c, progressring.Options{
				Total:      4,
				Completed:  completed,
				InProgress: 1,
				Size:       progressring.Large,
				Center:     "1",
				Label:      "Steps",
			})
		})
	}, 120, 120)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("expected enabled in-progress ring to schedule breathing frames")
	}

	disabled = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("disabled progress ring kept scheduling breathing frames")
	}
	snap := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() || !bytes.Equal(snap, tt.Image().Pix) {
		t.Fatal("disabled progress ring changed pixels or scheduled frames over time")
	}

	// State update while disabled snaps cleanly with zero frames.
	completed = 2
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("disabled progress ring animated segment transition")
	}

	// Re-enabling resumes normal breathing.
	disabled = false
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("re-enabled in-progress ring did not resume breathing")
	}
}
