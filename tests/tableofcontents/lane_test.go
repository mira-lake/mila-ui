package tableofcontents_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func markColor(a *theme.Appearance) color.RGBA {
	mark := theme.TokensForAppearance(a).Selection.Mark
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
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			var state tableofcontents.State
			r := tableofcontents.Reading{Max: 400, Height: 50, ActiveID: "a"}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				tableofcontents.Navigation(c, &state, items, r, tableofcontents.Options{Height: 160, ReduceMotion: true})
			}, 200, 210)
			tt.SetDirection(dir)
			first := directoryButton(t, tt, "Start").Bounds
			x := func(inset float32) float32 {
				if dir == ui.RightToLeft {
					return first.X + first.W - inset
				}
				return first.X + inset
			}
			nested := directoryButton(t, tt, "Nested").Bounds
			last := directoryButton(t, tt, "End").Bounds
			ink := markColor(a)
			track := image.Pt(int(x(4)), int(first.Y+12))
			unread := tt.Image().RGBAAt(track.X, track.Y)
			for _, position := range []struct{ articleY, inset, dotY float32 }{
				{100, 4, first.Y + 4},
				{200, 16, nested.Y}, // halfway through the turn from inset 4 to 28
				{250, 28, (nested.Y + last.Y) / 2},
				{400, 16, last.Y + last.H - 5},
				{200, 16, nested.Y},
			} {
				r.Y = position.articleY
				tt.Frame()
				img := tt.Image()
				checkDot(t, img, x(position.inset), position.dotY, ink)
				if r.Y >= 200 && img.RGBAAt(track.X, track.Y) == unread {
					t.Fatalf("section at %g lacks its read stroke", r.Y)
				}
			}
			r.Y = 0
			tt.Frame()
			img := tt.Image()
			for y := int(first.Y); y < int(last.Y+last.H); y++ {
				for inset := float32(1); inset < 32; inset++ {
					if img.RGBAAt(int(x(inset)), y) == ink {
						t.Fatal("accent remained before the first heading")
					}
				}
			}
			if img.RGBAAt(track.X, track.Y) != unread || tt.FramePending() {
				t.Fatal("unread track did not settle")
			}
		})
	}
}

func TestReadingLaneUsesReflowedRows(t *testing.T) {
	var state tableofcontents.State
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	items := []tableofcontents.Item{
		{ID: "a", Label: "A heading with enough words to wrap across multiple lines", Level: 1},
		{ID: "b", Label: "Middle", Level: 2, Position: 100},
		{ID: "c", Label: "End", Level: 1, Position: 200},
	}
	lineHeight := float32(1.25)
	font := "sans-serif"
	r := tableofcontents.Reading{Y: 150, Max: 300, Height: 40}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(a.Theme)
		ui.Column(c).FillWidth().Font(font).LineHeight(lineHeight).Children(func() {
			tableofcontents.Navigation(c, &state, items, r, tableofcontents.Options{Height: 300, ReduceMotion: true})
		})
	}, 480, 400)
	check := func(inset float32) float32 {
		t.Helper()
		row := directoryButton(t, tt, "Middle").Bounds
		checkDot(t, tt.Image(), row.X+inset, row.Y+row.H/2, markColor(a))
		return row.Y
	}
	wide := check(16)
	tt.SetSize(145, 400)
	narrow := check(16)
	if narrow <= wide {
		t.Fatal("narrowing the directory did not wrap the first heading")
	}
	font, lineHeight = "monospace", 2
	tt.Frame()
	if check(16) <= narrow {
		t.Fatal("taller text did not move the middle row")
	}
	items[1].Level = 3
	tt.Frame()
	check(28)
	items = []tableofcontents.Item{items[2], items[1]}
	items[0].Position, items[1].Position = 0, 100
	r.Y = r.Max
	tt.Frame()
	last := directoryButton(t, tt, "Middle").Bounds
	checkDot(t, tt.Image(), last.X+28, last.Y+last.H-5, markColor(a))
	items = nil
	tt.Frame()
	if tt.HasText("Middle") || tt.FramePending() {
		t.Fatal("the emptied directory did not settle")
	}
}

func TestReadingLaneInMotionAndAfterDirectoryScroll(t *testing.T) {
	var state tableofcontents.State
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	items := chapters("Section")
	r := tableofcontents.Reading{Y: 250, Max: 1900, Height: 100}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(a.Theme)
		tableofcontents.Navigation(c, &state, items, r, tableofcontents.Options{Height: 200})
	}, 240, 250)
	row := directoryButton(t, tt, items[2].Label).Bounds
	start := int(row.Y + row.H/2)
	endRow := directoryButton(t, tt, items[4].Label).Bounds
	end := int(endRow.Y + endRow.H/2)
	ink := markColor(a)
	x := int(row.X + 4)
	read := tt.Image().RGBAAt(x, start-8)
	unread := tt.Image().RGBAAt(x, start+8)
	if read == unread {
		t.Fatal("read and unread strokes have the same color")
	}
	checkDot(t, tt.Image(), float32(x), float32(start), ink)
	for _, move := range []struct {
		target  float32
		settled int
	}{{450, end}, {250, start}} {
		tt.Frame()
		r.Y = move.target
		tt.Frame()
		tt.Advance(35 * time.Millisecond)
		img := tt.Image()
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
		tt.Advance(time.Second)
		checkDot(t, tt.Image(), float32(x), float32(move.settled), ink)
	}
	tt.Wheel(row.X+50, row.Y+10, 0, 17)
	tt.Advance(time.Second)
	scrolled := directoryButton(t, tt, items[2].Label)
	if scrolled.Bounds.Y >= row.Y || scrolled.Current != ui.CurrentLocation {
		t.Fatalf("directory wheel did not move the current row: %+v", scrolled)
	}
	checkDot(t, tt.Image(), scrolled.Bounds.X+4, scrolled.Bounds.Y+scrolled.Bounds.H/2, ink)
}

func TestReadingLaneDuringHostReplacement(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	var state tableofcontents.State
	items := []tableofcontents.Item{{ID: "part", Label: "Part", Level: 1}}
	r := tableofcontents.Reading{Y: 100, Max: 100, Height: 40}
	slot := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(a.Theme)
		ui.Row(c).FillWidth().Children(func() {
			for i := range 2 {
				ui.Column(c.Key(i)).Width(140).Height(160).Children(func() {
					if i == slot {
						tableofcontents.Navigation(c, &state, items, r, tableofcontents.Options{Height: 100, ReduceMotion: true}).
							Transition(ui.ElementTransition{ExitDelay: 200 * time.Millisecond, Exit: &ui.Motion{Opacity: 0}})
					}
				})
			}
		})
	}, 300, 200)
	old := directoryButton(t, tt, "Part").Bounds
	ink := markColor(a)
	checkDot(t, tt.Image(), old.X+4, old.Y+old.H-5, ink)
	slot, items[0].Level, r.Y = 1, 3, 0
	tt.Frame()
	row := directoryButton(t, tt, "Part").Bounds
	if row.X <= old.X {
		t.Fatal("navigation did not move to the other column")
	}
	img := tt.Image()
	checkDot(t, img, old.X+4, old.Y+old.H-5, ink)
	checkDot(t, img, row.X+28, row.Y+4, ink)
	tt.Advance(time.Second)
	img = tt.Image()
	if img.RGBAAt(int(old.X+4), int(old.Y+old.H-5)) == ink || tt.FramePending() {
		t.Fatal("old lane remained after its host exited")
	}
	checkDot(t, img, row.X+28, row.Y+4, ink)
}

func TestReadingChangeDuringDirectoryGlide(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduce=%t", reduce), func(t *testing.T) {
			var state tableofcontents.State
			items := chapters("Section")
			r := tableofcontents.Reading{Max: 1900, Height: 100}
			o := tableofcontents.Options{Height: 155}
			tt := ui.NewTester(func(c *ui.Context) {
				tableofcontents.Navigation(c, &state, items, r, o)
			}, 250, 220)
			r.Y = r.Max
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("expected an intermediate directory glide")
			}
			viewport, ok := tt.AccessByRole(ui.RoleScroll, "")
			if !ok {
				t.Fatal("missing directory viewport")
			}
			visible := func(row ui.Rect) bool {
				return row.Y >= viewport.Bounds.Y+6 && row.Y+row.H <= viewport.Bounds.Y+viewport.Bounds.H-6
			}
			for _, item := range items[1 : len(items)-1] {
				if !visible(directoryButton(t, tt, item.Label).Bounds) {
					continue
				}
				// The reader changes sections before the directory finishes revealing the last row.
				o.ReduceMotion = reduce
				r.Y = item.Position
				tt.Frame()
				if !reduce {
					tt.Advance(5 * time.Second)
				}
				row := directoryButton(t, tt, item.Label)
				if row.Current != ui.CurrentLocation || !visible(row.Bounds) || tt.FramePending() {
					t.Fatalf("new current heading did not settle inside %v: %+v, pending=%v", viewport.Bounds, row, tt.FramePending())
				}
				return
			}
			t.Fatal("no intermediate heading was visible during the glide")
		})
	}
}
