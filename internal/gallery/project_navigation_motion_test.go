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
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					d.render(false)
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
				tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
				if err := tt.Click(projectNavigationText("zh-Hans", "archive") + " · " + label); err != nil {
					t.Fatal(err)
				}
				shot(t, tt, prefix+"-pending")
				tt.MoveTo(ui.Point{X: 350, Y: 535})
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
				if math.Abs(float64(previousY-(nextBefore.Y-distance))) > .5 || tt.FrameRequested() || tt.Timers() != 0 {
					t.Fatal("archive reflow did not finish in one finite transition")
				}
			})
		}
	}
}

func TestProjectNavigationArchiveReducedMotionSettles(t *testing.T) {
	d := newProjectNavigationForm()
	tt := newGalleryTester(t, func() { d.render(false) }, 352, 540,
		ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	label := d.ItemLabels["conversation-review"]
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal("archive target missing")
	}
	tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
	if err := tt.Click(projectNavigationText("zh-Hans", "archive") + " · " + label); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 350, Y: 535})
	tt.Advance(3100*time.Millisecond + time.Millisecond)
	if !d.Archived["conversation-review"] || !d.ArchiveReflowUntil.IsZero() {
		t.Fatal("reduced motion retained a row exit")
	}
	// Give native hover and focus reconciliation its next frame after removal.
	tt.Advance(time.Second / 60)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("reduced motion kept requesting frames")
	}
}

func TestProjectNavigationArchiveUnderStationaryPointer(t *testing.T) {
	d := newProjectNavigationForm()
	for id, o := range d.Observations {
		o.ReduceMotion = true
		d.Observations[id] = o
	}
	tt := newGalleryTester(t, func() { d.render(false) }, 390, 720)
	tt.Advance(300 * time.Millisecond)
	const id = "conversation-notes"
	label := d.ItemLabels[id]
	if err := tt.Hover(label); err != nil {
		t.Fatal(err)
	}
	action := projectNavigationText("zh-Hans", "archive") + " · " + label
	if err := tt.Click(action); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click(projectNavigationText("zh-Hans", "undo") + " · " + label); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if d.Archived[id] {
		t.Fatal("undo did not cancel the first archive")
	}
	if err := tt.Click(action); err != nil {
		t.Fatal(err)
	}
	// Leave the pointer on the tail as the next row slides into the same slot.
	tt.Advance(2500 * time.Millisecond)
	tt.Advance(600 * time.Millisecond)
	tt.Advance(250 * time.Millisecond)
	tt.Advance(time.Second)
	if !d.Archived[id] || tt.HasText(label) || len(d.Nodes[0].Children) != 6 {
		t.Fatal("stationary pointer lost the archive or triggered a second row")
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("hover did not settle after archive: timers=%d", tt.Timers())
	}
}
