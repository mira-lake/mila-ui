package tableofcontents_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDirectoryRevealStopsAndResumesWithMotionPolicy(t *testing.T) {
	for _, mode := range []string{"option", "preference", "instant", "disabled ancestor", "inactive window", "hidden window", "offscreen"} {
		t.Run(mode, func(t *testing.T) {
			var state tableofcontents.State
			items := chapters("Section")
			r := tableofcontents.Reading{Max: 1900, Height: 100}
			o := tableofcontents.Options{Height: 112}
			var disabled, instant bool
			var spacer float32
			var builds int
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				if instant {
					c.DisableAnimations()
				}
				ui.Column(c).FillWidth().Disabled(disabled).Children(func() {
					ui.Box(c).Height(spacer).Shrink(0)
					tableofcontents.Navigation(c, &state, items, r, o)
				})
			}, 280, 280)

			moving := func() {
				t.Helper()
				start := directoryButton(t, tt, items[0].Label).Bounds.Y
				r.Y = r.Max
				tt.Frame()
				tt.Advance(60 * time.Millisecond)
				if !tt.FramePending() || directoryButton(t, tt, items[0].Label).Bounds.Y >= start ||
					directoryRowVisible(tt, directoryButton(t, tt, items[19].Label)) {
					t.Fatal("expected an intermediate directory scroll position")
				}
			}
			setReduced := func(on bool) {
				switch mode {
				case "option":
					o.ReduceMotion = on
				case "preference":
					tt.SetPreferences(ui.Preferences{ReduceMotion: on})
				case "instant":
					instant = on
				case "disabled ancestor":
					disabled = on
				case "inactive window":
					tt.SetWindowActive(!on)
				case "hidden window":
					tt.SetWindowHidden(on)
				case "offscreen":
					spacer = 0
					if on {
						spacer = 480
					}
				}
				tt.Frame()
			}
			at := func(index int) {
				t.Helper()
				row := directoryButton(t, tt, items[index].Label)
				if tt.FramePending() || !directoryRowVisible(tt, row) || row.Current != ui.CurrentLocation {
					t.Fatalf("current row %d did not settle in the viewport: %+v, pending=%v", index, row, tt.FramePending())
				}
			}

			moving()
			setReduced(true)
			if tt.FramePending() {
				t.Fatal("the interrupted glide still requests frames")
			}
			if mode == "offscreen" {
				dir, ok := tt.AccessByRole(ui.RoleNavigation, "Contents")
				if !ok || !dir.Offscreen {
					t.Fatalf("directory still in view: %+v", dir)
				}
			}
			resting := builds
			tt.Advance(100 * time.Millisecond)
			if builds != resting {
				t.Fatalf("directory requested %d idle builds", builds-resting)
			}
			if mode != "offscreen" && mode != "hidden window" {
				at(19)
			}
			r.Y = 0
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("a reading change requested motion while the directory was at rest")
			}
			setReduced(false)
			at(0)
			moving()
		})
	}
}

func TestReadingMarkerSettlesBeforeFirstHeading(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")
	for i := range items {
		items[i].Position += 10
	}
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	r := tableofcontents.Reading{Y: 10, Max: 2000, Height: 100}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(a.Theme)
		tableofcontents.Navigation(c, &state, items, r, tableofcontents.Options{Height: 112})
	}, 240, 220)
	r.Y = 1910
	tt.Frame()
	tt.Advance(35 * time.Millisecond)
	if !tt.FramePending() {
		t.Fatal("expected a moving reading marker")
	}
	r.Y = 0
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("losing the active heading left motion pending")
	}
	img := tt.Image()
	viewport, ok := tt.AccessByRole(ui.RoleScroll, "")
	if !ok {
		t.Fatal("missing directory viewport")
	}
	for y := int(viewport.Bounds.Y); y < int(viewport.Bounds.Y+viewport.Bounds.H); y++ {
		if img.RGBAAt(int(viewport.Bounds.X+4), y) == markColor(a) {
			t.Fatal("reading accent remained before the first heading")
		}
	}
}

func TestReadingMarkerSurvivesClockRollback(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")[:3]
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	r := tableofcontents.Reading{Max: 400, Height: 100}
	var frameTime time.Time
	tt := ui.NewTester(func(c *ui.Context) {
		frameTime = c.Now()
		c.SetTheme(a.Theme)
		tableofcontents.Navigation(c, &state, items, r, tableofcontents.Options{Height: 128})
	}, 240, 220)

	// Advance only moves forward. Restore the test driver's clock while the
	// same mounted view and its committed geometry stay live.
	checkpoint := *tt
	tt.Advance(time.Hour)
	tt.Frame()
	future := frameTime
	*tt = checkpoint
	r.Y = 200
	tt.Frame()
	if !frameTime.Before(future) || tt.FramePending() {
		t.Fatalf("clock %v after %v: pending=%v", frameTime, future, tt.FramePending())
	}
	last := directoryButton(t, tt, items[2].Label).Bounds
	checkDot(t, tt.Image(), last.X+4, last.Y, markColor(a))
	r.Y = 100
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("marker stopped responding to subsequent reading changes")
	}
	tt.Advance(time.Second)
	middle := directoryButton(t, tt, items[1].Label).Bounds
	checkDot(t, tt.Image(), middle.X+4, middle.Y, markColor(a))
	if tt.FramePending() {
		t.Fatal("marker failed to settle after clock recovery")
	}
}
