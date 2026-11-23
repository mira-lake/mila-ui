package gallery

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProjectNavigationArchiveMotionContinuity(t *testing.T) {
	for _, showAll := range []bool{false, true} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("all=%t/dark=%t", showAll, dark), func(t *testing.T) {
				d := newProjectNavigationForm()
				d.ShowAll["project-studio"] = showAll
				for id, observation := range d.Observations {
					observation.ReduceMotion = true // Isolate finite list motion from the status painter.
					d.Observations[id] = observation
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					d.render(c, false)
				}, 352, 540)
				tt.Advance(300 * time.Millisecond)
				bounds := func(label string) ui.Rect {
					t.Helper()
					r, ok := tt.Find(label)
					if !ok {
						t.Fatalf("missing %q", label)
					}
					return r
				}
				label := d.ItemLabels["conversation-review"]
				r := bounds(label)
				nextLabel := d.ItemLabels["conversation-notes"]
				nextBefore, projectBefore := bounds(nextLabel), bounds("docs-site")
				distance := nextBefore.Y - r.Y
				prefix := fmt.Sprintf("archive-all-%t-dark-%t", showAll, dark)
				tt.Move(r.X+10, r.Y+r.H/2)
				if err := tt.Click(projectNavigationText("zh-Hans", "archive") + " · " + label); err != nil {
					t.Fatal(err)
				}
				shot(t, tt, prefix+"-pending")
				tt.Move(350, 535)
				tt.Advance(1250 * time.Millisecond)
				shot(t, tt, prefix+"-half")
				tt.Advance(1250 * time.Millisecond)
				shot(t, tt, prefix+"-success")
				tt.Advance(600 * time.Millisecond)
				previousY := nextBefore.Y
				for frame := 0; frame <= 12; frame++ {
					next, project := bounds(nextLabel), bounds("docs-site")
					if next.Y > previousY+.5 || next.Y < nextBefore.Y-distance-.5 || math.Abs(float64(next.H-nextBefore.H)) > .01 {
						t.Fatalf("%dms: reflow reversed, overshot or resized text: before=%v previousY=%v next=%v", frame*25, nextBefore, previousY, next)
					}
					projectDelta := float32(0)
					if showAll {
						projectDelta = next.Y - nextBefore.Y
					}
					if math.Abs(float64(project.Y-projectBefore.Y-projectDelta)) > .5 {
						t.Fatalf("%dms: following project bounced during remove/refill: before=%v now=%v", frame*25, projectBefore, project)
					}
					if frame == 1 && !(next.Y < nextBefore.Y && next.Y > nextBefore.Y-distance) {
						t.Fatal("the surviving row jumped to its final position")
					}
					if frame > 0 {
						if _, ok := tt.Find(label); ok {
							t.Fatal("exiting row remained in the live tree")
						}
					}
					previousY = next.Y
					shot(t, tt, fmt.Sprintf("%s-exit-%03d", prefix, frame*25))
					tt.Advance(25 * time.Millisecond)
				}
				if math.Abs(float64(previousY-(nextBefore.Y-distance))) > .5 || tt.FramePending() {
					t.Fatal("archive reflow did not finish in one finite transition")
				}
			})
		}
	}
}

func TestProjectNavigationArchiveReducedMotionSettles(t *testing.T) {
	d := newProjectNavigationForm()
	tt := ui.NewTesterWith(func(c *ui.Context) { d.render(c, false) }, 352, 540,
		ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	label := d.ItemLabels["conversation-review"]
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal("archive target missing")
	}
	tt.Move(r.X+10, r.Y+r.H/2)
	if err := tt.Click(projectNavigationText("zh-Hans", "archive") + " · " + label); err != nil {
		t.Fatal(err)
	}
	tt.Move(350, 535)
	tt.Advance(3100*time.Millisecond + time.Millisecond)
	if !d.Archived["conversation-review"] || !d.ArchiveReflowUntil.IsZero() {
		t.Fatal("reduced motion retained a row exit")
	}
	// Give native hover and focus reconciliation its next frame after removal.
	tt.Advance(time.Second / 60)
	if tt.FramePending() {
		t.Fatal("reduced motion kept requesting frames")
	}
}
