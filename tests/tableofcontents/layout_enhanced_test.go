//go:build mila_enhanced

package tableofcontents_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"testing"
	"time"
)

func TestActiveRowRemainsVisibleAfterDirectoryResize(t *testing.T) {
	var state tableofcontents.State
	var root ui.Handle
	var bounds ui.Rect
	height := float32(320)
	items := make([]tableofcontents.Item, 20)
	for i := range items {
		items[i] = tableofcontents.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Chapter %d", i), Level: 1, Position: float32(i * 100)}
	}
	reading := tableofcontents.Reading{Y: 1900, Max: 1900, Height: 100}
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		tableofcontents.Navigation(c, &state, items, reading, tableofcontents.Options{Label: "Directory", Height: height, ReducedMotion: true}).Bind(&root)
		bounds = root.Bounds(c)
	}, 280, 420)
	tt.Frame()
	tt.Frame()
	height = 100
	tt.Frame()
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	row, ok := tt.Find("Chapter 19")
	if !ok || row.Y < bounds.Y || row.Y+row.H > bounds.Y+bounds.H-4 {
		t.Fatalf("active row %v outside resized directory %v", row, bounds)
	}
	if tt.FramePending() {
		t.Fatal("resize did not settle")
	}
}
