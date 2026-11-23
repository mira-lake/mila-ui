package messagenav_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRailPreviewLeaveGraceHoldsAcrossEdgeJitterAndFades(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Label: "First turn", Detail: "Opening context.", Meta: "Turn 1"},
		{ID: "t2", Label: "Second turn", Detail: "Middle context.", Meta: "Turn 2"},
		{ID: "t3", Label: "Third turn", Detail: "Closing context.", Meta: "Turn 3"},
	}
	var state messagenav.State
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Background(c.Theme().Background).Children(func() {
			messagenav.Rail(c.Key("rail"), &state, entries, messagenav.Options{
				Label:    "Turns",
				ActiveID: "t1",
				Height:   200,
			})
		})
	}, 480, 300)
	bg := tt.Image().RGBAAt(460, 280)

	row, ok := tt.Find("Second turn")
	if !ok {
		t.Fatal("target tick missing")
	}
	cx, cy := row.X+row.W/2, row.Y+row.H/2
	tt.Move(cx, cy)
	tt.Advance(220 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("preview did not open after hover delay")
	}

	// Slipping off the narrow rail briefly (< 80ms) keeps the preview alive.
	tt.Move(420, 250)
	tt.Advance(45 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("preview disappeared before 80ms leave grace expired")
	}

	// Returning to the rail within the grace window keeps it stably open.
	tt.Move(cx, cy)
	tt.Advance(150 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("preview did not remain open after returning during leave grace")
	}

	// Leaving past the 80ms grace enters the 110ms fade-out, then clears overlay pixels.
	tt.Move(420, 250)
	tt.Advance(105 * time.Millisecond) // 80ms grace + 25ms into 110ms fade
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("preview should be logically closed once 80ms leave grace expired")
	}
	if !hasPaintedOverlayPixels(tt, 60, 460, 0, 300, bg) {
		t.Fatal("preview vanished abruptly instead of fading over 110ms")
	}
	tt.Advance(140 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("preview tooltip still present after leave grace + exit fade")
	}
	if hasPaintedOverlayPixels(tt, 60, 460, 0, 300, bg) {
		t.Fatal("preview left painted pixels after exit fade completed")
	}
	// Once the rail's own resting tick spring also finishes (~0.28s response), zero frames remain.
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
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
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Background(c.Theme().Background).Children(func() {
				messagenav.Rail(c.Key("rail"), &state, entries, messagenav.Options{
					Label:    "Turns",
					ActiveID: "t1",
					Height:   200,
				})
			})
		}, 480, 300)
		bg := tt.Image().RGBAAt(460, 280)
		row, _ := tt.Find("Second turn")
		tt.Move(row.X+row.W/2, row.Y+row.H/2)
		tt.Advance(220 * time.Millisecond)
		tt.Move(420, 250)
		tt.Advance(40 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("expected preview still held during leave grace")
		}
		tt.Key(0, ui.KeyEscape)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("Escape during leave grace did not dismiss preview immediately")
		}
		tt.Advance(130 * time.Millisecond)
		if hasPaintedOverlayPixels(tt, 60, 460, 0, 300, bg) {
			t.Fatal("Escape during leave grace left painted pixels after 110ms exit fade")
		}
	})

	t.Run("window-hidden-during-leave-grace", func(t *testing.T) {
		var state messagenav.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Background(c.Theme().Background).Children(func() {
				messagenav.Rail(c.Key("rail"), &state, entries, messagenav.Options{
					Label:    "Turns",
					ActiveID: "t1",
					Height:   200,
				})
			})
		}, 480, 300)
		row, _ := tt.Find("Second turn")
		tt.Move(row.X+row.W/2, row.Y+row.H/2)
		tt.Advance(220 * time.Millisecond)
		tt.Move(420, 250)
		tt.Advance(40 * time.Millisecond)
		tt.SetWindowHidden(true)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("window hidden during leave grace did not clear preview")
		}
		if tt.FramePending() {
			t.Fatal("window hidden left pending leave-grace timer")
		}
	})

	t.Run("reduced-motion-bridges-grace-and-skips-fade", func(t *testing.T) {
		var state messagenav.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Background(c.Theme().Background).Children(func() {
				messagenav.Rail(c.Key("rail"), &state, entries, messagenav.Options{
					Label:        "Turns",
					ActiveID:     "t1",
					Height:       200,
					ReduceMotion: true,
				})
			})
		}, 480, 300)
		bg := tt.Image().RGBAAt(460, 280)
		row, _ := tt.Find("Second turn")
		tt.Move(row.X+row.W/2, row.Y+row.H/2)
		tt.Advance(220 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("reduced-motion preview did not open")
		}
		tt.Move(420, 250)
		tt.Advance(45 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("reduced-motion preview dropped before 80ms leave grace")
		}
		tt.Advance(45 * time.Millisecond) // 90ms total: past 80ms grace, immediate hide with zero fade
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("reduced-motion preview stayed open past 80ms leave grace")
		}
		if hasPaintedOverlayPixels(tt, 60, 460, 0, 300, bg) {
			t.Fatal("reduced-motion preview painted fade frames after leave grace")
		}
		if tt.FramePending() {
			t.Fatal("reduced-motion preview left pending frames after close")
		}
	})
}
