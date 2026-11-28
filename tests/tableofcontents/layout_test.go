package tableofcontents_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
)

func TestActiveRowRemainsVisibleAfterDirectoryResize(t *testing.T) {
	var state tableofcontents.State
	height := float32(320)
	items := make([]tableofcontents.Item, 20)
	for i := range items {
		items[i] = tableofcontents.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Chapter %d", i), Level: 1, Position: float32(i * 100)}
	}
	reading := tableofcontents.Reading{Y: 1900, Max: 1900, Height: 100}
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tableofcontents.Navigation(c, &state, items, reading, tableofcontents.Options{Label: "Directory", Height: height, ReduceMotion: true})
	}, 280, 420)
	assertVisible := func() {
		t.Helper()
		directory, ok := tt.AccessByRole(ui.RoleNavigation, "Directory")
		if !ok {
			t.Fatal("directory landmark missing")
		}
		bounds := directory.Bounds
		row, ok := tt.Find("Chapter 19")
		if !ok || row.H <= 0 || row.Y < bounds.Y || row.Y+row.H > bounds.Y+bounds.H-4 {
			t.Fatalf("active row %v outside directory %v", row, bounds)
		}
	}
	assertVisible()
	height = 100
	tt.Frame()
	tt.Advance(time.Second)
	assertVisible()
	if tt.FramePending() {
		t.Fatal("resize did not settle")
	}
}

func TestNonfiniteHeightUsesDefaultViewport(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Heading")
	o := tableofcontents.Options{}
	tt := ui.NewTester(func(c *ui.Context) {
		tableofcontents.Navigation(c, &state, items, tableofcontents.Reading{}, o)
	}, 300, 700)
	for _, height := range []float64{0, math.Inf(1), math.NaN(), math.Inf(-1)} {
		o.Height = float32(height)
		tt.Frame()
		scroll, ok := tt.AccessByRole(ui.RoleScroll, "")
		if !ok || scroll.Bounds.H != 360 || tt.FramePending() {
			t.Errorf("height %g: scroll bounds %v, pending=%v", height, scroll.Bounds, tt.FramePending())
		}
	}
}
