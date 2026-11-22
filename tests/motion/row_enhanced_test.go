//go:build mila_enhanced

package motion_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestEnhancedRowMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		if motion.SetRowMotion(nil, reduced) {
			t.Fatalf("SetRowMotion(nil, %t) reported support", reduced)
		}
	}

	var first, second ui.ListState
	if !motion.SetRowMotion(&first, false) || !motion.SetRowMotion(&second, false) {
		t.Fatal("enhanced SDK did not report row motion support")
	}
	want := ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: .06}
	if first.ReorderAnimation == nil || first.ReorderAnimation.Spring != want {
		t.Fatalf("first state has animation %+v, want spring %+v", first.ReorderAnimation, want)
	}
	first.ReorderAnimation.Spring.Duration = time.Second
	if second.ReorderAnimation == nil || second.ReorderAnimation.Spring != want {
		t.Fatalf("editing first changed second's animation to %+v, want spring %+v", second.ReorderAnimation, want)
	}
	if !motion.SetRowMotion(&first, true) || first.ReorderAnimation != nil {
		t.Fatal("reduced motion did not clear the first state's animation")
	}
	if !motion.SetRowMotion(&first, false) || first.ReorderAnimation == nil || first.ReorderAnimation.Spring != want {
		t.Fatalf("re-enabling did not restore the default animation: %+v", first.ReorderAnimation)
	}
}

func TestEnhancedTableSelectionBorder(t *testing.T) {
	border := ui.RGB(168, 168, 168)
	if !motion.SetTableSelectionBorder(nil, border, 1) {
		t.Fatal("nil state changed enhanced selection border support")
	}
	selected := 0
	state := ui.ListState{Selected: &selected, Label: func(int) string { return "Record" }}
	black := ui.RGB(0, 0, 0)
	motion.SetTableSelectionColors(&state, black, ui.Transparent)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.List(c, &state, 1, func(int) { ui.Box(c).Height(32) }).Fill()
	}, 200, 100)
	tt.SetDirection(ui.RightToLeft)
	tt.SetScale(2)
	for _, tc := range []struct {
		name  string
		color ui.Color
		width float32
		edge  color.RGBA
	}{
		{"one DIP", border, 1, color.RGBA{R: 168, G: 168, B: 168, A: 255}},
		{"zero width", border, 0, color.RGBA{A: 255}},
		{"negative width", border, -1, color.RGBA{A: 255}},
		{"nonfinite width", border, float32(math.Inf(1)), color.RGBA{A: 255}},
		{"zero alpha", border.Alpha(0), 1, color.RGBA{A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			motion.SetTableSelectionBorder(&state, tc.color, tc.width)
			tt.Frame()
			row, ok := tt.AccessByRole(ui.RoleListItem, "Record")
			if !ok {
				t.Fatal("missing selected list row")
			}
			x, top := int((row.Bounds.X+row.Bounds.W/2)*2), int(row.Bounds.Y*2)
			img := tt.Image()
			for y := top; y < top+2; y++ {
				if got := img.RGBAAt(x, y); got != tc.edge {
					t.Errorf("edge pixel at (%d,%d) = %v, want %v", x, y, got, tc.edge)
				}
			}
			if got := img.RGBAAt(x, top+2); got != (color.RGBA{A: 255}) {
				t.Errorf("interior pixel = %v, want opaque black", got)
			}
		})
	}
}

func TestEnhancedTableSurfaces(t *testing.T) {
	var state ui.ListState
	surface, sorted := ui.RGB(250, 250, 250), ui.RGB(240, 240, 240)
	motion.SetTableSurfaces(nil, surface, sorted)
	motion.SetTableSurfaces(&state, surface, sorted)
	if state.RowBackground != surface || state.SortColumnBackground != sorted {
		t.Fatalf("surfaces = %v, %v, want %v, %v", state.RowBackground, state.SortColumnBackground, surface, sorted)
	}
	motion.SetTableSurfaces(&state, ui.Transparent, ui.Transparent)
	if state.RowBackground != ui.Transparent || state.SortColumnBackground != ui.Transparent {
		t.Fatalf("clearing surfaces left %v, %v", state.RowBackground, state.SortColumnBackground)
	}
}

func TestEnhancedTableSelectionColors(t *testing.T) {
	var state ui.ListState
	fill, ink := ui.RGBA(30, 60, 120, .5), ui.RGB(255, 255, 255)
	if !motion.SetTableSelectionColors(nil, fill, ink) {
		t.Fatal("nil state changed enhanced selection color support")
	}
	if !motion.SetTableSelectionColors(&state, fill, ink) || state.SelectedBackground != fill || state.SelectedText != ink {
		t.Fatalf("selection colors = %v, %v, want %v, %v", state.SelectedBackground, state.SelectedText, fill, ink)
	}
	motion.SetTableSelectionColors(&state, fill.Alpha(0), ink)
	if state.SelectedBackground != ui.Transparent || state.SelectedText != ink {
		t.Fatalf("clearing only fill produced %v, %v", state.SelectedBackground, state.SelectedText)
	}
	motion.SetTableSelectionColors(&state, fill, ink.Alpha(0))
	if state.SelectedBackground != fill || state.SelectedText != ui.Transparent {
		t.Fatalf("clearing only ink produced %v, %v", state.SelectedBackground, state.SelectedText)
	}
}
