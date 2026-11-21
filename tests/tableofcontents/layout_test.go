package tableofcontents_test

import (
	"fmt"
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
		tableofcontents.Navigation(c, &state, items, reading, tableofcontents.Options{Label: "Directory", Height: height, ReducedMotion: true})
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
