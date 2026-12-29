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

	t.Run("detail-item-meta-refresh-during-press", func(t *testing.T) {
		st := cp.NewState()
		st.Open.Set(true)
		rows := make([]cp.Item, 12)
		for i := range rows {
			id := fmt.Sprint("C", i)
			rows[i] = cp.Item{ID: id, Label: id, Meta: "1"}
		}
		rows[0].Detail = "Short note"
		src := ui.NewSignalFunc(rows, nil)
		var chosen []string
		tt2 := tester(t, func() {
			cp.Palette(st, src.Get, cp.Options{
				OnChoose: func(id string) { chosen = append(chosen, id) },
			})
		}, 640, 420)

		c1Center := func() ui.Point {
			row, ok := tt2.AccessByRole(ui.RoleListItem, "C1")
			if !ok || row.Offscreen {
				t.Fatal("expected C1 in viewport")
			}
			b := row.Bounds
			return ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		}

		tt2.Scroll(c1Center(), 0, 28)
		before := c1Center()
		tt2.Press(before, 0)

		updated := append([]cp.Item(nil), rows...)
		updated[0].Meta = "2"
		src.Set(updated)
		tt2.Frame()

		afterPt := c1Center()
		tt2.Release(before)
		if afterPt.Y != before.Y || len(chosen) != 1 || chosen[0] != "C1" || st.Open.Peek() {
			t.Fatalf("C1 center Y %v -> %v chosen=%q open=%v", before.Y, afterPt.Y, chosen, st.Open.Peek())
		}
	})
}

func TestPaletteAnchorSwapKeepsOrProtectsActive(t *testing.T) {
	s := cp.NewState()
	s.Open.Set(true)
	items := make([]cp.Item, 80)
	for i := range items {
		id := fmt.Sprint("C", i)
		items[i] = cp.Item{ID: id, Label: id}
	}
	data := ui.NewSignalFunc(items, nil)
	var got []string
	tt := tester(t, func() {
		cp.Palette(s, data.Get, cp.Options{
			OnChoose: func(id string) { got = append(got, id) },
		})
	}, 600, 390)

	tt.Key(0, ui.KeyDown)
	if r, ok := tt.AccessByRole(ui.RoleListItem, "C1"); !ok || r.Offscreen || !r.Selected {
		t.Fatal("expected C1 selected and visible")
	}

	swapped := append([]cp.Item(nil), items...)
	swapped[0], swapped[40] = swapped[40], swapped[0]
	data.Set(swapped)
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleListItem, "C1")
	if !ok || row.Offscreen {
		tt.Key(0, ui.KeyEnter)
		if len(got) != 0 {
			t.Fatalf("executed offscreen C1 after anchor swap: got=%q", got)
		}
		tt.Frame()
		row, ok = tt.AccessByRole(ui.RoleListItem, "C1")
		if !ok || row.Offscreen {
			t.Fatalf("C1 still offscreen after reveal: present=%v offscreen=%v", ok, row.Offscreen)
		}
	}
	tt.Key(0, ui.KeyEnter)
	if len(got) != 1 || got[0] != "C1" || s.Open.Peek() {
		t.Fatalf("expected C1 confirmed once: got=%q open=%v", got, s.Open.Peek())
	}

	t.Run("partially-clipped-anchor-swap", func(t *testing.T) {
		st := cp.NewState()
		st.Open.Set(true)
		rows := make([]cp.Item, 80)
		for i := range rows {
			id := fmt.Sprint("C", i)
			rows[i] = cp.Item{ID: id, Label: id}
		}
		src := ui.NewSignalFunc(rows, nil)
		var chosen []string
		tt2 := tester(t, func() {
			cp.Palette(st, src.Get, cp.Options{
				OnChoose: func(id string) { chosen = append(chosen, id) },
			})
		}, 600, 390)

		for range 5 {
			tt2.Key(0, ui.KeyDown)
		}
		tt2.Scroll(ui.Point{X: 300, Y: 200}, 0, -20)
		tt2.Frame()
		if r, ok := tt2.AccessByRole(ui.RoleListItem, "C5"); !ok || r.Offscreen || !r.Selected {
			t.Fatal("expected C5 partially visible and selected")
		}

		swapped := append([]cp.Item(nil), rows...)
		swapped[0], swapped[40] = swapped[40], swapped[0]
		src.Set(swapped)
		tt2.Frame()

		r, ok := tt2.AccessByRole(ui.RoleListItem, "C5")
		if !ok || r.Offscreen {
			tt2.Key(0, ui.KeyEnter)
			if len(chosen) != 0 || !st.Open.Peek() {
				t.Fatalf("executed offscreen C5 after clipped anchor swap: chosen=%q", chosen)
			}
			tt2.Frame()
			r, ok = tt2.AccessByRole(ui.RoleListItem, "C5")
			if !ok || r.Offscreen {
				t.Fatalf("C5 still offscreen after reveal: present=%v offscreen=%v", ok, r.Offscreen)
			}
		}
		tt2.Key(0, ui.KeyEnter)
		if len(chosen) != 1 || chosen[0] != "C5" || st.Open.Peek() {
			t.Fatalf("expected C5 confirmed once: chosen=%q open=%v", chosen, st.Open.Peek())
		}
	})
}

func TestPaletteSeenReplacementAllowsManualScrollCommit(t *testing.T) {
	for _, mode := range []string{"auto-revealed", "manually-scrolled"} {
		t.Run(mode, func(t *testing.T) {
			s := cp.NewState()
			s.Open.Set(true)
			items := make([]cp.Item, 40)
			for i := range items {
				id := fmt.Sprint("C", i)
				items[i] = cp.Item{ID: id, Label: id}
			}
			data := ui.NewSignalFunc(items, nil)
			var got []string
			tt := tester(t, func() {
				cp.Palette(s, data.Get, cp.Options{
					OnChoose: func(id string) { got = append(got, id) },
				})
			}, 640, 420)

			if mode == "manually-scrolled" {
				tt.Scroll(ui.Point{X: 300, Y: 200}, 0, 1200)
				tt.Frame()
				data.Set(items[1:])
				tt.Frame()
				tt.Scroll(ui.Point{X: 300, Y: 200}, 0, -1500)
				tt.Frame()
			} else {
				data.Set(items[1:])
				tt.Frame()
			}

			if r, ok := tt.AccessByRole(ui.RoleListItem, "C1"); !ok || r.Offscreen || !r.Selected {
				t.Fatalf("expected C1 visible and selected: present=%v offscreen=%v selected=%v", ok, r.Offscreen, r.Selected)
			}

			tt.Scroll(ui.Point{X: 300, Y: 200}, 0, 1200)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if len(got) != 1 || got[0] != "C1" || s.Open.Peek() {
				t.Fatalf("seen replacement blocked manual-scroll Enter: got=%q open=%v", got, s.Open.Peek())
			}
		})
	}
}

func TestPaletteScopeReturnAfterAnchorShift(t *testing.T) {
	s := cp.NewState()
	s.Open.Set(true)
	items := make([]cp.Item, 40)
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
				return []cp.Scope{{Label: "All"}, {ID: "files", Label: "Files"}}
			},
			OnChoose: func(id string) { got = append(got, id) },
		})
	}, 640, 420)

	for range 10 {
		tt.Key(0, ui.KeyDown)
	}
	if r, ok := tt.AccessByRole(ui.RoleListItem, "C10"); !ok || !r.Selected || r.Offscreen {
		t.Fatal("expected C10 selected and visible")
	}

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("All") {
		t.Fatal("expected focus on scope strip")
	}

	next := make([]cp.Item, 0, len(items)+1)
	next = append(next, cp.Item{ID: "top", Label: "Top"})
	next = append(next, items...)
	// Move C10 (now at index 11) to the far end while preserving the top visible anchor.
	c10 := next[11]
	next = append(next[:11], next[12:]...)
	next = append(next, c10)
	data.Set(next)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Search") {
		t.Fatal("expected focus back on search input")
	}

	row, ok := tt.AccessByRole(ui.RoleListItem, "C10")
	tt.Key(0, ui.KeyEnter)
	if !ok || row.Offscreen || !row.Selected || len(got) != 1 || got[0] != "C10" || s.Open.Peek() {
		t.Fatalf("C10 present=%v offscreen=%v selected=%v got=%q open=%v", ok, row.Offscreen, row.Selected, got, s.Open.Peek())
	}

	t.Run("manual-scroll-on-scope-cancels-follow-but-protects-enter", func(t *testing.T) {
		st := cp.NewState()
		st.Open.Set(true)
		rows := make([]cp.Item, 40)
		for i := range rows {
			id := fmt.Sprint("C", i)
			rows[i] = cp.Item{ID: id, Label: id}
		}
		src := ui.NewSignalFunc(rows, nil)
		var chosen []string
		tt2 := tester(t, func() {
			cp.Palette(st, src.Get, cp.Options{
				Title: prop.Str("Search"),
				Scopes: func() []cp.Scope {
					return []cp.Scope{{Label: "All"}, {ID: "files", Label: "Files"}}
				},
				OnChoose: func(id string) { chosen = append(chosen, id) },
			})
		}, 640, 420)

		for range 10 {
			tt2.Key(0, ui.KeyDown)
		}
		tt2.Key(0, ui.KeyTab)
		if !tt2.Focused("All") {
			t.Fatal("expected focus on scope strip")
		}
		next := append([]cp.Item(nil), rows...)
		next[10].Disabled = true
		src.Set(next)
		tt2.Frame()

		// User manually scrolls further down while on scope strip.
		tt2.Scroll(ui.Point{X: 300, Y: 200}, 0, 400)
		tt2.Frame()

		tt2.Key(0, ui.KeyTab)
		tt2.Frame()
		if r, ok := tt2.AccessByRole(ui.RoleListItem, "C0"); ok && !r.Offscreen {
			t.Fatal("Tab return overrode manual scroll on scope strip")
		}

		// First Enter reveals unseen replacement C0 without invoking.
		tt2.Key(0, ui.KeyEnter)
		tt2.Frame()
		if len(chosen) != 0 || !st.Open.Peek() {
			t.Fatalf("first Enter invoked unseen C0: chosen=%q open=%v", chosen, st.Open.Peek())
		}
		if r, ok := tt2.AccessByRole(ui.RoleListItem, "C0"); !ok || r.Offscreen {
			t.Fatalf("first Enter did not reveal C0: present=%v offscreen=%v", ok, r.Offscreen)
		}
		tt2.Key(0, ui.KeyEnter)
		if len(chosen) != 1 || chosen[0] != "C0" || st.Open.Peek() {
			t.Fatalf("second Enter failed after reveal: chosen=%q open=%v", chosen, st.Open.Peek())
		}
	})
}

func TestPaletteOffscreenReplacementArrowsRevealFirst(t *testing.T) {
	for _, tc := range []struct {
		name      string
		key       ui.Key
		afterNext string
	}{
		{"down", ui.KeyDown, "C2"},
		{"up", ui.KeyUp, "C13"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := cp.NewState()
			s.Open.Set(true)
			items := make([]cp.Item, 14)
			for i := range items {
				id := fmt.Sprint("C", i)
				items[i] = cp.Item{ID: id, Label: id}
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
				t.Fatal("expected C1 offscreen")
			}

			data.Set(items[1:])
			tt.Frame()

			tt.Key(0, tc.key)
			tt.Frame()
			r1, ok1 := tt.AccessByRole(ui.RoleListItem, "C1")
			if !ok1 || r1.Offscreen || !r1.Selected {
				t.Fatalf("first %s did not reveal C1 without skipping: present=%v offscreen=%v selected=%v", tc.name, ok1, r1.Offscreen, r1.Selected)
			}

			tt.Key(0, tc.key)
			tt.Frame()
			rn, okn := tt.AccessByRole(ui.RoleListItem, tc.afterNext)
			if !okn || rn.Offscreen || !rn.Selected {
				t.Fatalf("second %s did not move to %s: present=%v offscreen=%v selected=%v", tc.name, tc.afterNext, okn, rn.Offscreen, rn.Selected)
			}
			tt.Key(0, ui.KeyEnter)
			if len(got) != 1 || got[0] != tc.afterNext || s.Open.Peek() {
				t.Fatalf("got=%q open=%v, want [%s] closed", got, s.Open.Peek(), tc.afterNext)
			}
		})
	}
}
