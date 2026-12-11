package tableofcontents_test

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func markColor(h *testkit.Harness) color.RGBA {
	mark := h.Tokens().Peek().Selection.Mark
	return color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: mark.A}
}

// The dot covers pixels on both sides of the narrower read stroke.
func checkDot(t *testing.T, img *image.RGBA, x, y float32, mark color.RGBA) {
	t.Helper()
	center := image.Pt(int(x), int(y))
	for _, delta := range []image.Point{{X: -1}, {X: 1}, {Y: -1}, {Y: 1}} {
		at := center.Add(delta)
		if got := img.RGBAAt(at.X, at.Y); got != mark {
			t.Fatalf("marker at (%g, %g): pixel %v = %v, want %v", x, y, at, got, mark)
		}
	}
}

func TestReadingLaneFollowsBendAndSectionBounds(t *testing.T) {
	items := []tableofcontents.Item{
		{ID: "a", Label: "Start", Level: 1, Position: 100},
		{ID: "b", Label: "Nested", Level: 3, Position: 200},
		{ID: "c", Label: "End", Level: 2, Position: 300},
	}
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(dir), func(t *testing.T) {
			var state tableofcontents.State
			reading := ui.NewSignal(tableofcontents.Reading{Max: 400, Height: 50, ActiveID: "a"})
			h := testkit.New(t, func() {
				tableofcontents.Navigation(&state, items, tableofcontents.Reading{}, tableofcontents.Options{
					Height:        160,
					ReduceMotion:  true,
					ReadingReader: reading,
				})
			}, testkit.WithSize(200, 210), testkit.WithMode(theme.AppearanceLight))
			h.SetDirection(dir)
			first := directoryButton(t, h, "Start").Bounds
			x := func(inset float32) float32 {
				if dir == ui.RightToLeft {
					return first.X + first.W - inset
				}
				return first.X + inset
			}
			nested := directoryButton(t, h, "Nested").Bounds
			last := directoryButton(t, h, "End").Bounds
			ink := markColor(h)
			track := image.Pt(int(x(4)), int(first.Y+12))
			unread := h.Image().RGBAAt(track.X, track.Y)
			for _, position := range []struct{ articleY, inset, dotY float32 }{
				{100, 4, first.Y + 4},
				{200, 16, nested.Y}, // halfway through the turn from inset 4 to 28
				{250, 28, (nested.Y + last.Y) / 2},
				{400, 16, last.Y + last.H - 5},
				{200, 16, nested.Y},
			} {
				cur := reading.Peek()
				cur.Y = position.articleY
				reading.Set(cur)
				h.Frame()
				img := h.Image()
				checkDot(t, img, x(position.inset), position.dotY, ink)
				if cur.Y >= 200 && img.RGBAAt(track.X, track.Y) == unread {
					t.Fatalf("section at %g lacks its read stroke", cur.Y)
				}
			}
			cur := reading.Peek()
			cur.Y = 0
			reading.Set(cur)
			h.Frame()
			img := h.Image()
			for y := int(first.Y); y < int(last.Y+last.H); y++ {
				for inset := float32(1); inset < 32; inset++ {
					if img.RGBAAt(int(x(inset)), y) == ink {
						t.Fatal("accent remained before the first heading")
					}
				}
			}
			if img.RGBAAt(track.X, track.Y) != unread || h.FrameRequested() || h.Timers() != 0 {
				t.Fatalf("unread track did not settle: pending=%v timers=%d", h.FrameRequested(), h.Timers())
			}
		})
	}
}

func TestReadingLaneUsesReflowedRows(t *testing.T) {
	var state tableofcontents.State
	itemsSig := ui.NewSignalFunc([]tableofcontents.Item{
		{ID: "a", Label: "A heading with enough words to wrap across multiple lines", Level: 1},
		{ID: "b", Label: "Middle", Level: 2, Position: 100},
		{ID: "c", Label: "End", Level: 1, Position: 200},
	}, slices.Equal)
	lineHeight := ui.NewSignal(float32(1.25))
	font := ui.NewSignal("sans-serif")
	reading := ui.NewSignal(tableofcontents.Reading{Y: 150, Max: 300, Height: 40})
	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr {
				return s.Of(s.Font(font.Get()), s.LineHeight(lineHeight.Get()))
			}),
		).Children(func() {
			tableofcontents.Navigation(&state, nil, tableofcontents.Reading{}, tableofcontents.Options{
				Height:        300,
				ReduceMotion:  true,
				ItemsReader:   itemsSig,
				ReadingReader: reading,
			})
		})
	}, testkit.WithSize(480, 400), testkit.WithMode(theme.AppearanceLight))

	check := func(inset float32) float32 {
		t.Helper()
		row := directoryButton(t, h, "Middle").Bounds
		checkDot(t, h.Image(), row.X+inset, row.Y+row.H/2, markColor(h))
		return row.Y
	}
	wide := check(16)
	h.Resize(145, 400)
	narrow := check(16)
	if narrow <= wide {
		t.Fatal("narrowing the directory did not wrap the first heading")
	}
	font.Set("monospace")
	lineHeight.Set(2)
	h.Frame()
	if check(16) <= narrow {
		t.Fatal("taller text did not move the middle row")
	}
	next := slices.Clone(itemsSig.Peek())
	next[1].Level = 3
	itemsSig.Set(next)
	h.Frame()
	check(28)
	reordered := []tableofcontents.Item{next[2], next[1]}
	reordered[0].Position, reordered[1].Position = 0, 100
	itemsSig.Set(reordered)
	cur := reading.Peek()
	cur.Y = cur.Max
	reading.Set(cur)
	h.Frame()
	last := directoryButton(t, h, "Middle").Bounds
	checkDot(t, h.Image(), last.X+28, last.Y+last.H-5, markColor(h))
	itemsSig.Set(nil)
	h.Frame()
	if h.HasText("Middle") || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("the emptied directory did not settle: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}

func TestReadingLaneInMotionAndAfterDirectoryScroll(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")
	reading := ui.NewSignal(tableofcontents.Reading{Y: 250, Max: 1900, Height: 100})
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, items, tableofcontents.Reading{}, tableofcontents.Options{
			Height:        200,
			ReadingReader: reading,
		})
	}, testkit.WithSize(240, 250), testkit.WithMode(theme.AppearanceLight))

	row := directoryButton(t, h, items[2].Label).Bounds
	start := int(row.Y + row.H/2)
	endRow := directoryButton(t, h, items[4].Label).Bounds
	end := int(endRow.Y + endRow.H/2)
	ink := markColor(h)
	x := int(row.X + 4)
	read := h.Image().RGBAAt(x, start-8)
	unread := h.Image().RGBAAt(x, start+8)
	if read == unread {
		t.Fatal("read and unread strokes have the same color")
	}
	checkDot(t, h.Image(), float32(x), float32(start), ink)

	for _, move := range []struct {
		target  float32
		settled int
	}{{450, end}, {250, start}} {
		h.Frame()
		cur := reading.Peek()
		cur.Y = move.target
		reading.Set(cur)
		h.Frame()
		h.AssertBudget("marker-paint-only", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			h.Advance(35 * time.Millisecond)
		})
		img := h.Image()
		dot := -1
		for y := start + 3; y < end-3; y++ {
			if img.RGBAAt(x-2, y) == ink && img.RGBAAt(x+1, y) == ink {
				dot = y
				break
			}
		}
		if dot < 0 || img.RGBAAt(x, dot-8) != read || img.RGBAAt(x, dot+8) != unread {
			t.Fatalf("moving to %g: read stroke and marker did not meet between %d and %d (marker %d)", move.target, start, end, dot)
		}
		h.AssertBudget("marker-settle-paint-only", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			h.Advance(time.Second)
		})
		checkDot(t, h.Image(), float32(x), float32(move.settled), ink)
		if h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("marker did not settle cleanly: pending=%v timers=%d", h.FrameRequested(), h.Timers())
		}
	}

	h.Wheel(ui.Point{X: row.X + 50, Y: row.Y + 10}, 0, 17, false, 0)
	h.Advance(time.Second)
	scrolled := directoryButton(t, h, items[2].Label)
	if scrolled.Bounds.Y >= row.Y || scrolled.Current != ui.CurrentLocation {
		t.Fatalf("directory wheel did not move the current row: %+v", scrolled)
	}
	checkDot(t, h.Image(), scrolled.Bounds.X+4, scrolled.Bounds.Y+scrolled.Bounds.H/2, ink)
}

func TestReadingLaneDuringHostReplacement(t *testing.T) {
	var state tableofcontents.State
	itemsSig := ui.NewSignalFunc([]tableofcontents.Item{{ID: "part", Label: "Part", Level: 1}}, slices.Equal)
	reading := ui.NewSignal(tableofcontents.Reading{Y: 100, Max: 100, Height: 40})
	slot := ui.NewSignal(0)
	exitTr := &ui.Transition{
		Animation: ui.Animation{Delay: 200 * time.Millisecond, Duration: 200 * time.Millisecond},
		Opacity:   true,
	}
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			for i := range 2 {
				colIndex := i
				ui.Column().Style(s.Width(140), s.Height(160)).Children(func() {
					ui.Show(func() bool { return slot.Get() == colIndex }, func() {
						tableofcontents.Navigation(&state, nil, tableofcontents.Reading{}, tableofcontents.Options{
							Height:        100,
							ReduceMotion:  true,
							ItemsReader:   itemsSig,
							ReadingReader: reading,
						}).Style(ui.Animate(exitTr), s.Exit(s.Opacity(0)))
					})
				})
			}
		})
	}, testkit.WithSize(300, 200), testkit.WithMode(theme.AppearanceLight))

	old := directoryButton(t, h, "Part").Bounds
	ink := markColor(h)
	checkDot(t, h.Image(), old.X+4, old.Y+old.H-5, ink)

	slot.Set(1)
	itemsSig.Set([]tableofcontents.Item{{ID: "part", Label: "Part", Level: 3}})
	reading.Set(tableofcontents.Reading{Y: 0, Max: 100, Height: 40})
	h.Frame()
	row := directoryButton(t, h, "Part").Bounds
	if row.X <= old.X {
		t.Fatal("navigation did not move to the other column")
	}
	img := h.Image()
	checkDot(t, img, old.X+4, old.Y+old.H-5, ink)
	checkDot(t, img, row.X+28, row.Y+4, ink)

	h.Advance(time.Second)
	img = h.Image()
	if img.RGBAAt(int(old.X+4), int(old.Y+old.H-5)) == ink || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("old lane remained after its host exited: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
	checkDot(t, img, row.X+28, row.Y+4, ink)
}

func TestReadingChangeDuringDirectoryGlide(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduce=%t", reduce), func(t *testing.T) {
			var state tableofcontents.State
			items := chapters("Section")
			reading := ui.NewSignal(tableofcontents.Reading{Max: 1900, Height: 100})
			reduceSig := ui.NewSignal(false)
			h := testkit.New(t, func() {
				tableofcontents.Navigation(&state, items, tableofcontents.Reading{}, tableofcontents.Options{
					Height:             155,
					ReadingReader:      reading,
					ReduceMotionReader: reduceSig,
				})
			}, testkit.WithSize(250, 220))

			cur := reading.Peek()
			cur.Y = cur.Max
			reading.Set(cur)
			h.Frame()
			h.Advance(100 * time.Millisecond)
			if !h.FrameRequested() {
				t.Fatal("expected an intermediate directory glide")
			}
			viewport, ok := h.AccessByRole(ui.RoleScroll, "")
			if !ok {
				t.Fatal("missing directory viewport")
			}
			visible := func(row ui.Rect) bool {
				return row.Y >= viewport.Bounds.Y+6 && row.Y+row.H <= viewport.Bounds.Y+viewport.Bounds.H-6
			}
			for _, item := range items[1 : len(items)-1] {
				if !visible(directoryButton(t, h, item.Label).Bounds) {
					continue
				}
				// The reader changes sections before the directory finishes revealing the last row.
				reduceSig.Set(reduce)
				next := reading.Peek()
				next.Y = item.Position
				reading.Set(next)
				h.Frame()
				if !reduce {
					h.Advance(5 * time.Second)
				}
				row := directoryButton(t, h, item.Label)
				if row.Current != ui.CurrentLocation || !visible(row.Bounds) || h.FrameRequested() || h.Timers() != 0 {
					t.Fatalf("new current heading did not settle inside %v: %+v, pending=%v, timers=%d",
						viewport.Bounds, row, h.FrameRequested(), h.Timers())
				}
				return
			}
			t.Fatal("no intermediate heading was visible during the glide")
		})
	}
}

func TestReadingLaneSubtreeFixedDirectionHonoredAcrossWindowDirectionSwitch(t *testing.T) {
	items := []tableofcontents.Item{
		{ID: "a", Label: "Start", Level: 1, Position: 100},
		{ID: "b", Label: "Nested", Level: 3, Position: 200},
	}
	var state tableofcontents.State
	h := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Width(s.Fill)).Children(func() {
			tableofcontents.Navigation(&state, items, tableofcontents.Reading{Y: 300, Max: 300, Height: 50}, tableofcontents.Options{
				Height:       160,
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(200, 210), testkit.WithMode(theme.AppearanceLight))

	ink := markColor(h)
	checkRTLMarker := func(stage string) {
		t.Helper()
		nested := directoryButton(t, h, "Nested").Bounds
		// Level 3 inset is 28 from the right edge in RTL.
		checkDot(t, h.Image(), nested.X+nested.W-28, nested.Y+nested.H-5, ink)
		if got := h.Image().RGBAAt(int(nested.X+28), int(nested.Y+nested.H-5)); got == ink {
			t.Fatalf("%s: LTR side unexpectedly painted accent %v", stage, got)
		}
	}

	checkRTLMarker("initial-window-ltr")
	h.SetDirection(ui.RightToLeft)
	checkRTLMarker("window-rtl")
	h.SetDirection(ui.LeftToRight)
	checkRTLMarker("window-back-to-ltr")
}

func TestReadingLaneRawDynamicThemedSubtreeToggle(t *testing.T) {
	lightNative := theme.Resolve(theme.AppearanceLight, false).Native
	darkNative := theme.Resolve(theme.AppearanceDark, false).Native
	themeSig := ui.NewSignal(lightNative)
	items := []tableofcontents.Item{
		{ID: "a", Label: "Start", Level: 1, Position: 0},
		{ID: "b", Label: "End", Level: 1, Position: 100},
	}
	var state tableofcontents.State
	h := testkit.New(t, func() {
		ui.Themed(themeSig).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			tableofcontents.Navigation(&state, items, tableofcontents.Reading{Y: 200, Max: 200, Height: 50}, tableofcontents.Options{
				Height:       140,
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(200, 180), testkit.WithoutTheme())

	lightMark := theme.TokensPtrFor(lightNative).Selection.Mark
	darkMark := theme.TokensPtrFor(darkNative).Selection.Mark
	lightRGBA := color.RGBA{R: lightMark.R, G: lightMark.G, B: lightMark.B, A: lightMark.A}
	darkRGBA := color.RGBA{R: darkMark.R, G: darkMark.G, B: darkMark.B, A: darkMark.A}
	if lightRGBA == darkRGBA {
		t.Fatalf("expected distinct light and dark selection marks, both %v", lightRGBA)
	}

	endRow := directoryButton(t, h, "End").Bounds
	checkDot(t, h.Image(), endRow.X+4, endRow.Y+endRow.H-5, lightRGBA)

	// Toggle raw ui.Themed(signal) Light -> Dark -> Light live without theme.WithAppearance.
	themeSig.Set(darkNative)
	h.Frame()
	checkDot(t, h.Image(), endRow.X+4, endRow.Y+endRow.H-5, darkRGBA)

	// Also toggle to raw SDK DarkTheme and verify lane pixel updates from lightRGBA.
	themeSig.Set(ui.DarkTheme())
	h.Frame()
	if got := h.Image().RGBAAt(int(endRow.X+4), int(endRow.Y+endRow.H-5)); got == lightRGBA {
		t.Fatalf("raw ui.DarkTheme toggle retained stale light mark %v", got)
	}

	themeSig.Set(lightNative)
	h.Frame()
	checkDot(t, h.Image(), endRow.X+4, endRow.Y+endRow.H-5, lightRGBA)
}
