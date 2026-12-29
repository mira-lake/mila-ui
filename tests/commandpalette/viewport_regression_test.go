package commandpalette_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	cp "github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPaletteNavigateOnlyOffscreenReplacement(t *testing.T) {
	s := cp.NewState()
	s.Open.Set(true)
	items := make([]cp.Item, 14)
	for i := range items {
		id := fmt.Sprint("C", i)
		items[i] = cp.Item{ID: id, Label: id, Disabled: i > 1}
	}
	data := ui.NewSignalFunc(items, nil)
	var got []string
	tt := tester(t, func() {
		cp.Palette(s, data.Get, cp.Options{
			OnChoose: func(id string) { got = append(got, id) },
		})
	}, 640, 420)

	tt.Scroll(ui.Point{X: 300, Y: 200}, 0, 480)
	if r, ok := tt.AccessByRole(ui.RoleListItem, "C1"); ok && !r.Offscreen {
		t.Fatal("expected C1 to scroll offscreen")
	}

	data.Set(items[1:])
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleListItem, "C1")
	tt.Key(0, ui.KeyEnter)

	if !ok || row.Offscreen || !row.Selected ||
		len(got) != 1 || got[0] != "C1" {
		t.Fatalf(
			"before Enter C1 present=%v offscreen=%v selected=%v got=%q",
			ok, row.Offscreen, row.Selected, got,
		)
	}

	t.Run("first-enter-reveals-offscreen-replacement", func(t *testing.T) {
		st := cp.NewState()
		st.Open.Set(true)
		listItems := make([]cp.Item, 14)
		for i := range listItems {
			id := fmt.Sprint("C", i)
			listItems[i] = cp.Item{ID: id, Label: id, Disabled: i > 1}
		}
		src := ui.NewSignalFunc(listItems, nil)
		var chosen []string
		tt2 := tester(t, func() {
			cp.Palette(st, src.Get, cp.Options{
				OnChoose: func(id string) { chosen = append(chosen, id) },
			})
		}, 640, 420)
		tt2.Scroll(ui.Point{X: 300, Y: 200}, 0, 480)
		src.Set(listItems[1:])
		tt2.Frame()
		tt2.Key(0, ui.KeyEnter)
		tt2.Frame()
		if len(chosen) != 0 || !st.Open.Peek() {
			t.Fatalf("first Enter invoked offscreen replacement: chosen=%q open=%v", chosen, st.Open.Peek())
		}
		r, present := tt2.AccessByRole(ui.RoleListItem, "C1")
		if !present || r.Offscreen || !r.Selected {
			t.Fatalf("first Enter did not reveal C1: present=%v offscreen=%v selected=%v", present, r.Offscreen, r.Selected)
		}
		tt2.Key(0, ui.KeyEnter)
		if len(chosen) != 1 || chosen[0] != "C1" || st.Open.Peek() {
			t.Fatalf("second Enter failed after reveal: chosen=%q open=%v", chosen, st.Open.Peek())
		}
	})
}

func TestPaletteScopeReturnAfterActiveDisabled(t *testing.T) {
	s := cp.NewState()
	s.Open.Set(true)
	items := make([]cp.Item, 20)
	for i := range items {
		id := fmt.Sprint("C", i)
		items[i] = cp.Item{ID: id, Label: id}
	}
	data := ui.NewSignalFunc(items, nil)
	var got []string
	tt := tester(t, func() {
		cp.Palette(s, data.Get, cp.Options{
			Title: prop.Str("Search"),
			Scopes: func() []cp.Scope {
				return []cp.Scope{
					{Label: "All"},
					{ID: "files", Label: "Files"},
				}
			},
			OnChoose: func(id string) { got = append(got, id) },
		})
	}, 640, 420)

	for range 10 {
		tt.Key(0, ui.KeyDown)
	}
	if r, ok := tt.AccessByRole(ui.RoleListItem, "C10"); !ok ||
		!r.Selected || r.Offscreen {
		t.Fatal("expected C10 selected and visible")
	}

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("All") {
		t.Fatal("expected focus on scope strip")
	}

	next := append([]cp.Item(nil), items...)
	next[10].Disabled = true
	data.Set(next)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Search") {
		t.Fatal("expected focus back on search input")
	}

	row, ok := tt.AccessByRole(ui.RoleListItem, "C0")
	tt.Key(0, ui.KeyEnter)

	if !ok || row.Offscreen || !row.Selected ||
		len(got) != 1 || got[0] != "C0" || s.Open.Peek() {
		t.Fatalf(
			"C0 present=%v offscreen=%v selected=%v got=%q open=%v",
			ok, row.Offscreen, row.Selected, got, s.Open.Peek(),
		)
	}
}

func TestPaletteMetaRefreshDuringPointerPress(t *testing.T) {
	s := cp.NewState()
	s.Open.Set(true)
	items := make([]cp.Item, 12)
	for i := range items {
		id := fmt.Sprint("C", i)
		items[i] = cp.Item{ID: id, Label: id, Meta: "1"}
	}
	data := ui.NewSignalFunc(items, nil)
	var got []string
	tt := tester(t, func() {
		cp.Palette(s, data.Get, cp.Options{
			OnChoose: func(id string) { got = append(got, id) },
		})
	}, 640, 420)

	center := func() ui.Point {
		row, ok := tt.AccessByRole(ui.RoleListItem, "C1")
		if !ok || row.Offscreen {
			t.Fatal("expected C1 in viewport")
		}
		b := row.Bounds
		return ui.Point{
			X: b.X + b.W/2,
			Y: b.Y + b.H/2,
		}
	}

	tt.Scroll(center(), 0, 28)
	pt := center()
	tt.Press(pt, 0)

	next := append([]cp.Item(nil), items...)
	next[4].Meta = "2"
	data.Set(next)
	tt.Frame()

	after := center()
	tt.Release(pt)

	if after.Y != pt.Y || len(got) != 1 ||
		got[0] != "C1" || s.Open.Peek() {
		t.Fatalf(
			"C1 center Y %v -> %v got=%q open=%v",
			pt.Y, after.Y, got, s.Open.Peek(),
		)
	}
}
