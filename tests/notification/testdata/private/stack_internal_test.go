package notification

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFirstSeenMapRemainsBoundedUnderStickyToastChurn(t *testing.T) {
	var state State
	var ctx *ui.Context
	tt := ui.NewTesterWith(func() {
		ctx = ui.Current()
		NotificationViewport(&state, NotificationViewportOptions{})
	}, 480, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	defer tt.Close()

	state.Show(Notice{ID: "sticky", Title: "Sticky", Duration: -1})
	tt.Frame()

	// Churn 500 managed notifications while the sticky notice keeps the stack non-empty.
	for i := 0; i < 500; i++ {
		id := fmt.Sprintf("managed-%d", i)
		state.Show(Notice{ID: id, Title: id, Duration: -1})
		tt.Frame()
		state.Dismiss(id)
		tt.Frame()
	}
	if got := len(state.vp.firstSeen); got != 1 {
		t.Fatalf("managed churn leaked firstSeen entries: len=%d, want 1", got)
	}

	// Churn 500 native toasts while the sticky notice keeps the stack non-empty.
	for i := 0; i < 500; i++ {
		id := fmt.Sprintf("native-%d", i)
		ctx.AddToast(ui.Toast{ID: id, Title: id, Timeout: -1})
		tt.Frame()
		ctx.CloseToast(id)
		tt.Frame()
	}
	maxWant := 1 + maxDormantFirstSeen
	if got := len(state.vp.firstSeen); got > maxWant {
		t.Fatalf("native churn leaked firstSeen entries: len=%d, want <= %d", got, maxWant)
	}
}
