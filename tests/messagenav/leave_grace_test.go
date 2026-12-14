package messagenav_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRailPreviewLeaveGraceHoldsAcrossEdgeJitterAndFades(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Label: "First turn", Detail: "Opening context.", Meta: "Turn 1"},
		{ID: "t2", Label: "Second turn", Detail: "Middle context.", Meta: "Turn 2"},
		{ID: "t3", Label: "Third turn", Detail: "Closing context.", Meta: "Turn 3"},
	}
	var state messagenav.State
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
			messagenav.Rail(&state, entries, messagenav.Options{
				Label:    prop.Str("Turns"),
				ActiveID: prop.Str("t1"),
				Height:   200,
			})
		})
	}, testkit.WithSize(480, 300), testkit.WithMode(theme.AppearanceLight))
	bg := h.Image().RGBAAt(460, 280)

	row, ok := h.Find("Second turn")
	if !ok {
		t.Fatal("target tick missing")
	}
	pt := ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2}
	h.MoveTo(pt)
	h.Advance(220 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("preview did not open after hover delay")
	}

	// Slipping off the narrow rail briefly (< 80ms) keeps the preview alive.
	h.MoveTo(ui.Point{X: 420, Y: 250})
	h.Advance(45 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("preview disappeared before 80ms leave grace expired")
	}

	// Returning to the rail within the grace window keeps it stably open.
	h.MoveTo(pt)
	h.Advance(150 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("preview did not remain open after returning during leave grace")
	}

	// Leaving past the 80ms grace enters the 110ms fade-out, then clears overlay pixels.
	h.MoveTo(ui.Point{X: 420, Y: 250})
	h.Advance(105 * time.Millisecond) // 80ms grace + 25ms into 110ms fade
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("preview should be logically closed once 80ms leave grace expired")
	}
	if !hasPaintedOverlayPixels(h.Tester, 60, 460, 0, 300, bg) {
		t.Fatal("preview vanished abruptly instead of fading over 110ms")
	}
	h.Advance(140 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("preview tooltip still present after leave grace + exit fade")
	}
	if hasPaintedOverlayPixels(h.Tester, 60, 460, 0, 300, bg) {
		t.Fatal("preview left painted pixels after exit fade completed")
	}
	// Once the rail's own resting tick spring also finishes (~0.28s response), zero frames remain.
	h.Advance(600 * time.Millisecond)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("rail kept requesting frames after preview exit and tick spring settled")
	}
}

func TestRailPreviewLeaveGraceEscapeWindowHiddenAndReducedMotion(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Label: "First turn", Detail: "Opening context.", Meta: "Turn 1"},
		{ID: "t2", Label: "Second turn", Detail: "Middle context.", Meta: "Turn 2"},
	}

	t.Run("escape-during-leave-grace", func(t *testing.T) {
		var state messagenav.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
				messagenav.Rail(&state, entries, messagenav.Options{
					Label:    prop.Str("Turns"),
					ActiveID: prop.Str("t1"),
					Height:   200,
				})
			})
		}, testkit.WithSize(480, 300), testkit.WithMode(theme.AppearanceLight))
		bg := h.Image().RGBAAt(460, 280)
		row, _ := h.Find("Second turn")
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		h.Advance(220 * time.Millisecond)
		h.MoveTo(ui.Point{X: 420, Y: 250})
		h.Advance(40 * time.Millisecond)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("expected preview still held during leave grace")
		}
		h.Key(0, ui.KeyEscape)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("Escape during leave grace did not dismiss preview immediately")
		}
		h.Advance(140 * time.Millisecond)
		if hasPaintedOverlayPixels(h.Tester, 60, 460, 0, 300, bg) {
			t.Fatal("Escape during leave grace left painted pixels after 110ms exit fade")
		}
	})

	t.Run("window-hidden-during-leave-grace", func(t *testing.T) {
		var state messagenav.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
				messagenav.Rail(&state, entries, messagenav.Options{
					Label:    prop.Str("Turns"),
					ActiveID: prop.Str("t1"),
					Height:   200,
				})
			})
		}, testkit.WithSize(480, 300), testkit.WithMode(theme.AppearanceLight))
		row, _ := h.Find("Second turn")
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		h.Advance(220 * time.Millisecond)
		h.MoveTo(ui.Point{X: 420, Y: 250})
		h.Advance(40 * time.Millisecond)
		h.SetWindowHidden(true)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("window hidden during leave grace did not clear preview")
		}
		if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("window hidden left pending leave-grace work: anim=%t req=%t timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
		}
	})

	t.Run("reduced-motion-bridges-grace-and-skips-fade", func(t *testing.T) {
		var state messagenav.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
				messagenav.Rail(&state, entries, messagenav.Options{
					Label:    prop.Str("Turns"),
					ActiveID: prop.Str("t1"),
					Height:   200,
				})
			})
		}, testkit.WithSize(480, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		bg := h.Image().RGBAAt(460, 280)
		row, _ := h.Find("Second turn")
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		h.Advance(220 * time.Millisecond)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("reduced-motion preview did not open")
		}
		h.MoveTo(ui.Point{X: 420, Y: 250})
		h.Advance(45 * time.Millisecond)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("reduced-motion preview dropped before 80ms leave grace")
		}
		h.Advance(45 * time.Millisecond) // 90ms total: past 80ms grace, immediate hide with zero fade
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("reduced-motion preview stayed open past 80ms leave grace")
		}
		if hasPaintedOverlayPixels(h.Tester, 60, 460, 0, 300, bg) {
			t.Fatal("reduced-motion preview painted fade frames after leave grace")
		}
		if h.Animating() || h.FrameRequested() {
			t.Fatal("reduced-motion preview left pending frames after close")
		}
	})
}
