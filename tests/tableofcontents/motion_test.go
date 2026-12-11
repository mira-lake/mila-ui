package tableofcontents_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDirectoryRevealStopsAndResumesWithMotionPolicy(t *testing.T) {
	for _, mode := range []string{"option", "preference", "instant", "disabled ancestor", "inactive window", "hidden window", "offscreen"} {
		t.Run(mode, func(t *testing.T) {
			var state tableofcontents.State
			items := chapters("Section")
			reading := ui.NewSignal(tableofcontents.Reading{Max: 1900, Height: 100})
			optReduce := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			spacer := ui.NewSignal(float32(0))
			var ctx *ui.Context

			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Style(s.Width(s.Fill)).Disabled(disabled).Children(func() {
					ui.Box().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Height(spacer.Get()), s.Shrink(0))
					}))
					tableofcontents.Navigation(&state, items, tableofcontents.Reading{}, tableofcontents.Options{
						Height:             112,
						ReadingReader:      reading,
						ReduceMotionReader: optReduce,
					})
				})
			}, testkit.WithSize(280, 280))

			moving := func() {
				t.Helper()
				start := directoryButton(t, h, items[0].Label).Bounds.Y
				cur := reading.Peek()
				cur.Y = cur.Max
				reading.Set(cur)
				h.Frame()
				h.AssertBudget("glide-paint-only", testkit.Budget{
					Made:     testkit.Zero,
					Measured: testkit.Zero,
				}, func() {
					h.Advance(60 * time.Millisecond)
				})
				if !h.FrameRequested() || directoryButton(t, h, items[0].Label).Bounds.Y >= start ||
					directoryRowVisible(h, directoryButton(t, h, items[19].Label)) {
					t.Fatal("expected an intermediate directory scroll position")
				}
			}

			setReduced := func(on bool) {
				switch mode {
				case "option":
					optReduce.Set(on)
				case "preference":
					h.SetPreferences(ui.Preferences{ReduceMotion: on})
				case "instant":
					if on {
						ctx.DisableAnimations()
					}
				case "disabled ancestor":
					disabled.Set(on)
				case "inactive window":
					h.SetWindowActive(!on)
				case "hidden window":
					h.SetWindowHidden(on)
				case "offscreen":
					if on {
						spacer.Set(480)
					} else {
						spacer.Set(0)
					}
				}
				h.Frame()
				if mode == "disabled ancestor" && on && h.FrameRequested() {
					// Ancestor Disabled is observed during paint; flush the single paint-only
					// frame for the jumped scroll offset and verify zero subsequent frames.
					h.Frame()
				}
			}

			at := func(index int) {
				t.Helper()
				row := directoryButton(t, h, items[index].Label)
				if h.FrameRequested() || h.Timers() != 0 || !directoryRowVisible(h, row) || row.Current != ui.CurrentLocation {
					t.Fatalf("current row %d did not settle in the viewport: %+v, pending=%v, timers=%d",
						index, row, h.FrameRequested(), h.Timers())
				}
			}

			moving()
			setReduced(true)
			if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
				t.Fatalf("the interrupted glide still requests frames: pending=%v animating=%v timers=%d",
					h.FrameRequested(), h.Animating(), h.Timers())
			}
			if mode == "offscreen" {
				dir, ok := h.AccessByRole(ui.RoleNavigation, "")
				if !ok || !dir.Offscreen {
					t.Fatalf("directory still in view: %+v", dir)
				}
			}
			resting := h.Stats().Frames
			h.Advance(100 * time.Millisecond)
			if got := h.Stats().Frames - resting; got != 0 {
				t.Fatalf("directory painted %d idle frames", got)
			}
			if mode != "offscreen" && mode != "hidden window" {
				at(19)
			}
			if mode == "instant" {
				ctx.DisableAnimations()
			}
			cur := reading.Peek()
			cur.Y = 0
			reading.Set(cur)
			h.Frame()
			if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
				t.Fatalf("a reading change requested motion while the directory was at rest: pending=%v animating=%v timers=%d",
					h.FrameRequested(), h.Animating(), h.Timers())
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
	reading := ui.NewSignal(tableofcontents.Reading{Y: 10, Max: 2000, Height: 100})
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, items, tableofcontents.Reading{}, tableofcontents.Options{
			Height:        112,
			ReadingReader: reading,
		})
	}, testkit.WithSize(240, 220), testkit.WithMode(theme.AppearanceLight))

	cur := reading.Peek()
	cur.Y = 1910
	reading.Set(cur)
	h.Frame()
	h.Advance(35 * time.Millisecond)
	if !h.FrameRequested() {
		t.Fatal("expected a moving reading marker")
	}
	cur.Y = 0
	reading.Set(cur)
	h.Frame()
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("losing the active heading left motion pending: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
	img := h.Image()
	viewport, ok := h.AccessByRole(ui.RoleScroll, "")
	if !ok {
		t.Fatal("missing directory viewport")
	}
	ink := markColor(h)
	for y := int(viewport.Bounds.Y); y < int(viewport.Bounds.Y+viewport.Bounds.H); y++ {
		if img.RGBAAt(int(viewport.Bounds.X+4), y) == ink {
			t.Fatal("reading accent remained before the first heading")
		}
	}
}

func TestReadingMarkerSurvivesClockRollback(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")[:3]
	reading := ui.NewSignal(tableofcontents.Reading{Max: 400, Height: 100})
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		tableofcontents.Navigation(&state, items, tableofcontents.Reading{}, tableofcontents.Options{
			Height:        128,
			ReadingReader: reading,
		})
	}, testkit.WithSize(240, 220), testkit.WithMode(theme.AppearanceLight))

	// Advance only moves forward. Restore the test driver's clock while the
	// same mounted view and its committed geometry stay live.
	checkpoint := *h.Tester
	h.Advance(time.Hour)
	// Update reading once at the advanced time so the marker records the future timestamp.
	cur := reading.Peek()
	cur.Y = 50
	reading.Set(cur)
	h.Advance(time.Second)
	future := ctx.Now()

	*h.Tester = checkpoint
	cur.Y = 200
	reading.Set(cur)
	h.Frame()
	if !ctx.Now().Before(future) || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("clock %v after %v: pending=%v timers=%d", ctx.Now(), future, h.FrameRequested(), h.Timers())
	}
	ink := markColor(h)
	last := directoryButton(t, h, items[2].Label).Bounds
	checkDot(t, h.Image(), last.X+4, last.Y, ink)

	cur.Y = 100
	reading.Set(cur)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("marker stopped responding to subsequent reading changes")
	}
	h.Advance(time.Second)
	middle := directoryButton(t, h, items[1].Label).Bounds
	checkDot(t, h.Image(), middle.X+4, middle.Y, ink)
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("marker failed to settle after clock recovery: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}
