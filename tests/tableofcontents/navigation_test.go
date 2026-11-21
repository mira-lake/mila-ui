package tableofcontents_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"reflect"
	"testing"
	"time"
)

func TestProgressBoundaries(t *testing.T) {
	items := []tableofcontents.Item{{ID: "a", Position: 100}, {ID: "b", Position: 500}, {ID: "tail", Position: 950}}
	for _, tc := range []struct {
		y     float32
		index int
	}{{0, -1}, {100, 0}, {500, 1}, {800, 2}} {
		i, f := tableofcontents.Progress(items, tableofcontents.Reading{Y: tc.y, Max: 800, Height: 200})
		if i != tc.index || f < 0 || f > 1 {
			t.Fatalf("y=%g got %d %g", tc.y, i, f)
		}
	}
	if i, _ := tableofcontents.Progress(nil, tableofcontents.Reading{}); i != -1 {
		t.Fatal(i)
	}
}
func TestNavigationIdentityKeyboardAndIdle(t *testing.T) {
	var s tableofcontents.State
	var chosen string
	items := []tableofcontents.Item{{ID: "a", Label: "Repeated", Level: 1}, {ID: "b", Label: "重复 Unicode 中文 heading wraps across multiple lines", Level: 3, Position: 400}, {ID: "c", Label: "Repeated", Level: 2, Position: 800}}
	r := tableofcontents.Reading{Max: 900, Height: 200}
	o := tableofcontents.Options{Height: 150, OnNavigate: func(id string) { chosen = id }}
	tt := ui.NewTester(func(c *ui.Context) { tableofcontents.Navigation(c, &s, items, r, o) }, 180, 220)
	if err := tt.Click(items[1].Label); err != nil {
		t.Fatal(err)
	}
	if chosen != "b" {
		t.Fatal(chosen)
	}
	// Reordering the live headings preserves focus by ID.
	items[1], items[2] = items[2], items[1]
	items[1].Position, items[2].Position = 400, 800
	tt.Frame()
	chosen = ""
	tt.Key(0, ui.KeyEnter)
	if chosen != "b" {
		t.Fatalf("focus followed the previous index: activated %q", chosen)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if chosen != "a" {
		t.Fatal(chosen)
	}
	r.Y = 650
	tt.Frame()
	tt.Advance(time.Second)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("static navigation keeps animating")
	}
	items = []tableofcontents.Item{{ID: "new", Label: "Replacement"}}
	tt.Frame()
	tt.Advance(time.Second)
	if err := tt.Click("Replacement"); err != nil {
		t.Fatal(err)
	}
	if chosen != "new" {
		t.Fatal(chosen)
	}
}

func TestRowTurnoverKeepsWindowHandlesBounded(t *testing.T) {
	var state tableofcontents.State
	var rows []tableofcontents.Item
	setRow := func(id string) { rows = []tableofcontents.Item{{ID: id, Label: id}} }
	setRow("Initial row")
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		tableofcontents.Navigation(c, &state, rows, tableofcontents.Reading{}, tableofcontents.Options{ReducedMotion: true})
		// MyGo registers native focus handles for the lifetime of the window.
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 640, 480)
	tt.Frame()
	want := registered
	for i := range 10 {
		id := fmt.Sprintf("Replacement %d", i)
		setRow(id)
		tt.Frame()
		if !tt.HasText(id) {
			t.Fatalf("replacement %q did not render", id)
		}
		if registered != want {
			t.Fatalf("replacement %d registered %d handles, want %d", i, registered, want)
		}
	}
}
