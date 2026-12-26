package segmented_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedArrowAfterClickShowsFocusInsideSelection(t *testing.T) {
	selected := ui.NewSignal("day")
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		segmented.Segmented(selected, []segmented.SegmentOption{
			{ID: "day", Label: "Day"}, {ID: "week", Label: "Week"},
		}, segmented.Options{Label: prop.Str("Range")})
	}, testkit.WithSize(320, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	tt.MustClick("Day")
	tt.Key(0, ui.KeyRight)
	week := tt.MustAccessByRole(ui.RoleRadio, "Week")
	if !week.Checked || !week.Focused {
		t.Fatalf("arrow did not select and focus Week: %+v", week)
	}
	checkRing := func(width int) {
		t.Helper()
		img := tt.Image()
		tok := theme.TokensFor(ctx.Theme())
		x, y := int(week.Bounds.Center().X), int(week.Bounds.Y)
		face := img.RGBAAt(x, y+6)
		edge, gap := img.RGBAAt(x, y), img.RGBAAt(x, y+1)
		if edge != testkit.ColorFromStyle(tok.Selection.Border) || gap != face {
			t.Fatalf("host width %v: expected separate strokes, edge=%v gap=%v face=%v", tok.Focus.Width, edge, gap, face)
		}
		for i := range width {
			if got := img.RGBAAt(x, y+2+i); got != testkit.ColorFromStyle(tok.Focus.Ring) {
				t.Fatalf("host width %v: focus stroke pixel %d of %d = %v", tok.Focus.Width, i+1, width, got)
			}
		}
	}
	checkRing(2)
	custom := theme.Theme(true)
	custom.FocusRingWidth = 0
	ctx.SetTheme(custom)
	tt.Frame()
	checkRing(2)
	ctx.SetTheme(theme.Resolve(theme.AppearanceDark, true).Native)
	tt.Frame()
	checkRing(3)
}

func TestSegmentedDisabledFaceAndSizeProportions(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			selected := ui.NewSignal("a")
			disabled := ui.NewSignal(false)
			size := ui.NewSignal(button.Small)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
					ui.DynamicOn(size.Get, func(sz button.Size) {
						segmented.Segmented(selected, []segmented.SegmentOption{
							{ID: "a", Label: "Day"},
							{ID: "b", Label: "Week"},
						}, segmented.Options{
							Label: prop.Str("Range"),
							Size:  sz,
						}).Disabled(disabled)
					})
				})
			}, testkit.WithSize(400, 100), testkit.WithMode(mode), testkit.WithReduceMotion(true))

			small := radioMotionBounds(t, tt, "Day")
			size.Set(button.Large)
			tt.Frame()
			large := radioMotionBounds(t, tt, "Day")
			if large.H-small.H < 15 || large.W-small.W < 15 {
				t.Fatalf("size changed only one axis: small=%+v large=%+v", small, large)
			}
			img := tt.Image()
			before := img.RGBAAt(int(large.X+large.W/2), int(large.Y)+5)
			disabled.Set(true)
			tt.Frame()
			after := tt.Image().RGBAAt(int(large.X+large.W/2), int(large.Y)+5)
			if before == after {
				t.Fatal("selected face stayed fully active when disabled")
			}
			info := tt.MustAccessByRole(ui.RoleRadio, "Day")
			if !info.Checked || !info.Disabled {
				t.Fatal("dimmed face lost checked or disabled semantics")
			}
			tt.Click("Week")
			if selected.Peek() != "a" {
				t.Fatal("disabled group accepted input")
			}
		})
	}
}

func TestSegmentedDisabledSelectedThumbContrastAcrossModes(t *testing.T) {
	rgbaToStyle := func(c color.RGBA) s.Color { return s.RGB(c.R, c.G, c.B) }
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				selected := ui.NewSignal("a")
				disabled := ui.NewSignal(false)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
						segmented.Segmented(selected, []segmented.SegmentOption{
							{ID: "a", Label: "Day"},
							{ID: "b", Label: "Week"},
						}, segmented.Options{
							Label: prop.Str("Range"),
						}).Disabled(disabled)
					})
				}, testkit.WithSize(320, 100), testkit.WithMode(mode), testkit.WithHighContrast(hc), testkit.WithReduceMotion(true))

				a := radioMotionBounds(t, tt, "Day")
				b := radioMotionBounds(t, tt, "Week")
				activeSnap := tt.SnapshotRGBA()

				disabled.Set(true)
				tt.Frame()
				disImg := tt.Image()

				// Disabled selected thumb must visually soften relative to enabled.
				if testkit.ImagesEqual(activeSnap, disImg) {
					t.Fatal("disabled segmented control looks identical to enabled")
				}

				// Sample the track background (from unselected slot interior), disabled thumb
				// interior, and the rendered 1-DIP thumb border along the top edge of slot "Day".
				trackCol := rgbaToStyle(disImg.RGBAAt(int(b.X+b.W/2), int(b.Y)+4))
				thumbFillCol := rgbaToStyle(disImg.RGBAAt(int(a.X+a.W/2), int(a.Y)+4))

				bestMinRatio := 0.0
				var bestBorder s.Color
				bx := int(a.X + a.W/2)
				for dy := -1; dy <= 2; dy++ {
					py := int(a.Y) + dy
					if py < 0 || py >= disImg.Bounds().Dy() {
						continue
					}
					c := rgbaToStyle(disImg.RGBAAt(bx, py))
					rTrack := theme.ContrastRatio(c, trackCol)
					rFill := theme.ContrastRatio(c, thumbFillCol)
					m := min(rTrack, rFill)
					if m > bestMinRatio {
						bestMinRatio = m
						bestBorder = c
					}
				}
				if bestMinRatio < theme.ContrastNonText {
					t.Fatalf("disabled selected thumb border %v contrast against track %v / fill %v = %.2f, want >= %.2f",
						bestBorder, trackCol, thumbFillCol, bestMinRatio, theme.ContrastNonText)
				}
			})
		}
	}
}

func peakInkLumaInRect(img *image.RGBA, r ui.Rect, darkBackdrop bool) float64 {
	luma := func(c color.RGBA) float64 {
		return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	}
	x0, x1 := int(r.X)+4, int(r.X+r.W)-4
	y0, y1 := int(r.Y)+4, int(r.Y+r.H)-4
	best := 255.0
	if darkBackdrop {
		best = 0.0
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			v := luma(img.RGBAAt(x, y))
			if darkBackdrop {
				if v > best {
					best = v
				}
			} else if v < best {
				best = v
			}
		}
	}
	return best
}

func TestSegmentedSingleDisabledVsEnabledAndGroupDisabledAcrossModes(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, iconOnly := range []bool{false, true} {
			kind := "text-block"
			if iconOnly {
				kind = "icon-only"
			}
			t.Run(fmt.Sprintf("%s/%s", mode, kind), func(t *testing.T) {
				selected := ui.NewSignal("list")
				groupDis := ui.NewSignal(false)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
						segmented.Segmented(selected, []segmented.SegmentOption{
							{ID: "list", Label: "List", Icon: icons.List()},
							{ID: "grid", Label: "Grid", Icon: icons.LayoutGrid()},
							{ID: "columns", Label: "Columns", Icon: icons.Columns3(), Disabled: true},
						}, segmented.Options{
							Label:    prop.Str("Layout"),
							Block:    !iconOnly,
							IconOnly: iconOnly,
						}).Disabled(groupDis)
					})
				}, testkit.WithSize(420, 120), testkit.WithMode(mode), testkit.WithReduceMotion(true))

				dark := mode != theme.AppearanceLight
				listBox := radioMotionBounds(t, tt, "List")
				gridBox := radioMotionBounds(t, tt, "Grid")
				colsBox := radioMotionBounds(t, tt, "Columns")
				groupBox := tt.MustAccessByRole(ui.RoleRadioGroup, "Layout").Bounds

				img := tt.Image()
				trackPx := img.RGBAAt(int(gridBox.X)+2, int(gridBox.Y)+2)
				trackLuma := 0.299*float64(trackPx.R) + 0.587*float64(trackPx.G) + 0.114*float64(trackPx.B)
				selInk := peakInkLumaInRect(img, listBox, dark)
				availInk := peakInkLumaInRect(img, gridBox, dark)
				disInk := peakInkLumaInRect(img, colsBox, dark)

				// Available unselected ink must separate clearly from single-disabled ink
				// while keeping disabled glyphs legible against the track.
				if dark {
					if availInk-disInk < 40 {
						t.Fatalf("enabled unselected ink %.1f too close to single-disabled ink %.1f", availInk, disInk)
					}
					if disInk-trackLuma < 35 {
						t.Fatalf("single-disabled glyph faded into dark track: ink=%.1f track=%.1f", disInk, trackLuma)
					}
				} else {
					if disInk-availInk < 35 {
						t.Fatalf("enabled unselected ink %.1f too close to single-disabled ink %.1f", availInk, disInk)
					}
					if trackLuma-disInk < 45 {
						t.Fatalf("single-disabled glyph faded into light track: ink=%.1f track=%.1f", disInk, trackLuma)
					}
				}

				// Selected thumb stays active when only a sibling option is disabled.
				tok := theme.Resolve(mode, false)
				wantActiveFace := theme.Composite(tok.Selection.Surface, tok.Surface.Base)
				selFacePx := img.RGBAAt(int(listBox.X+listBox.W/2), int(listBox.Y)+3)
				if absChannel(selFacePx.R, wantActiveFace.R) > 2 || absChannel(selFacePx.G, wantActiveFace.G) > 2 || absChannel(selFacePx.B, wantActiveFace.B) > 2 {
					t.Fatalf("single-disabled sibling altered active selected face: got=%v want=%v", selFacePx, wantActiveFace)
				}

				// Clicking disabled option leaves selection intact; clicking enabled option selects it.
				_ = tt.Click("Columns")
				if selected.Peek() != "list" {
					t.Fatalf("single-disabled option accepted click: selected=%q", selected.Peek())
				}

				// Whole-group disable softens selected thumb, selected ink, and available option ink.
				singleSnap := tt.SnapshotRGBA()
				groupDis.Set(true)
				tt.Frame()
				gImg := tt.Image()
				if testkit.ImagesEqual(singleSnap, gImg) {
					t.Fatal("whole-group disabled looks identical to single-option disabled")
				}
				gSelFacePx := gImg.RGBAAt(int(listBox.X+listBox.W/2), int(listBox.Y)+3)
				if gSelFacePx == selFacePx {
					t.Fatalf("whole-group disabled kept active selected face %v", gSelFacePx)
				}
				gSelInk := peakInkLumaInRect(gImg, listBox, dark)
				gGridInk := peakInkLumaInRect(gImg, gridBox, dark)
				if math.Abs(gSelInk-selInk) < 30 {
					t.Fatalf("whole-group disabled kept bright selected ink: before=%.1f after=%.1f", selInk, gSelInk)
				}
				if math.Abs(gGridInk-disInk) > 15 {
					t.Fatalf("whole-group disabled unselected ink %.1f differs from disabled ink %.1f", gGridInk, disInk)
				}
				if mode == theme.AppearanceBlack {
					outerBorder := gImg.RGBAAt(int(groupBox.X+groupBox.W/2), int(groupBox.Y))
					wantDisBorder := tok.Disabled.Border
					if absChannel(outerBorder.R, wantDisBorder.R) > 4 || absChannel(outerBorder.G, wantDisBorder.G) > 4 || absChannel(outerBorder.B, wantDisBorder.B) > 4 {
						t.Fatalf("OLED whole-group disabled outer border = %v, want Disabled.Border %v", outerBorder, wantDisBorder)
					}
				}
				tt.Frame()
				testkit.AssertZeroIdleRepaints(t, tt, 30)
			})
		}
	}
}
