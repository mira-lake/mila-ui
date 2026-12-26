package composer_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestOrchestrationPreviewLeaveGraceAndUnifiedExit(t *testing.T) {
	_, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("alpha", nil, []composer.QueuedAttachment{{ID: "a", Kind: "file", Name: "alpha.pdf"}})
		f.state.EnqueueBlock("beta", nil, []composer.QueuedAttachment{{ID: "b", Kind: "file", Name: "beta.pdf"}})
	})

	pill, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
	if !ok || pill.Offscreen {
		t.Fatal("queue pill #1 alpha missing")
	}
	cx, cy := pill.Bounds.X+pill.Bounds.W/2, pill.Bounds.Y+pill.Bounds.H/2
	tt.MoveTo(ui.Point{X: cx, Y: cy})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("alpha.pdf") {
		t.Fatal("orchestration preview did not open on hover")
	}

	// Moving off the pill holds the preview across the unified 80ms leave grace.
	tt.MoveTo(ui.Point{X: 10, Y: 460})
	tt.Advance(45 * time.Millisecond)
	if !tt.HasText("alpha.pdf") {
		t.Fatal("orchestration preview closed before 80ms leave grace expired")
	}

	// Returning before 80ms cancels dismissal without reopening delay.
	tt.MoveTo(ui.Point{X: cx, Y: cy})
	tt.Advance(120 * time.Millisecond)
	if !tt.HasText("alpha.pdf") {
		t.Fatal("orchestration preview did not remain open on return during leave grace")
	}

	// Leaving past 80ms triggers the unified 110ms fade-out and settles idle.
	tt.MoveTo(ui.Point{X: 10, Y: 460})
	tt.Advance(95 * time.Millisecond) // 80ms grace + 15ms into 110ms fade
	if !tt.HasText("alpha.pdf") {
		t.Fatal("orchestration preview vanished before 110ms exit fade completed")
	}
	tt.Advance(140 * time.Millisecond)
	if tt.HasText("alpha.pdf") {
		t.Fatal("orchestration preview stayed mounted after leave grace + 110ms exit fade")
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("orchestration preview left pending frames after settling closed")
	}
}

func TestOrchestrationPreviewLeaveGraceReducedMotion(t *testing.T) {
	_, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("alpha", nil, []composer.QueuedAttachment{{ID: "a", Kind: "file", Name: "alpha.pdf"}})
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})

	pill, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
	if !ok || pill.Offscreen {
		t.Fatal("queue pill #1 alpha missing")
	}
	tt.MoveTo(ui.Point{X: pill.Bounds.X + pill.Bounds.W/2, Y: pill.Bounds.Y + pill.Bounds.H/2})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("alpha.pdf") {
		t.Fatal("reduced-motion orchestration preview did not open")
	}

	// Still bridges the 80ms gap, then disappears immediately without fade frames.
	tt.MoveTo(ui.Point{X: 10, Y: 460})
	tt.Advance(45 * time.Millisecond)
	if !tt.HasText("alpha.pdf") {
		t.Fatal("reduced-motion preview dropped before 80ms leave grace")
	}
	tt.Advance(45 * time.Millisecond) // 90ms total
	if tt.HasText("alpha.pdf") {
		t.Fatal("reduced-motion preview lingered past 80ms leave grace")
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("reduced-motion preview left pending fade frames")
	}
}

func TestQueuePreviewUnmountDuringExit(t *testing.T) {
	var state composer.State
	state.EnqueueBlock("alpha", nil, []composer.QueuedAttachment{{ID: "a", Kind: "file", Name: "alpha.pdf"}})
	mounted := ui.NewSignal(true)
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		ui.Show(mounted.Get, func() {
			composer.Composer(&state, composer.Options{
				Orchestration: composer.OrchestrationOptions{Enabled: true},
			})
		})
	})
	pill, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
	if !ok {
		t.Fatal("queue pill missing")
	}
	r := pill.Bounds
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("alpha.pdf") {
		t.Fatal("queue preview did not open")
	}
	tt.MoveTo(ui.Point{X: 5, Y: 460})
	tt.Advance(95 * time.Millisecond)
	if !tt.HasText("alpha.pdf") {
		t.Fatal("queue preview should still be exiting")
	}
	mounted.Set(false)
	tt.Frame()
	if tt.HasText("alpha.pdf") {
		t.Fatal("preview outlived the unmounted rail")
	}
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("alpha.pdf") || (tt.FrameRequested() || tt.Animating()) {
		t.Fatal("unmounted queue preview left an exit copy or pending frame")
	}
}
