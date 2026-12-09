package list_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/list"
)

func numberedItems(n int) []list.Item {
	items := make([]list.Item, n)
	for i := range items {
		items[i] = list.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Record %d", i)}
	}
	return items
}

func TestMountedListReleasesRemovedItems(t *testing.T) {
	for _, mode := range []string{"initially empty", "nil", "empty slice", "hidden", "reloaded", "direct replacement"} {
		t.Run(mode, func(t *testing.T) {
			items := numberedItems(128)
			items[127].Context = strings.Repeat("z", 2<<20)
			source, detail := weak.Make(&items[0]), weak.Make(unsafe.StringData(items[127].Context))
			if mode == "initially empty" {
				items = nil
			}
			var s list.State
			var hidden, requestFocus bool
			tt := ui.NewTester(func(c *ui.Context) {
				if requestFocus {
					s.Focus(c)
					requestFocus = false
				}
				ui.Column(c).Hidden(hidden).Children(func() {
					list.List(c.Key("records"), &s, items, list.Options{EmptyMessage: "No records"}).Width(260).Height(84)
				})
			}, 300, 140)
			if _, ok := tt.AccessByRole(ui.RoleListItem, "Record 0"); ok != (mode != "initially empty") {
				t.Fatalf("original first row visible=%t", ok)
			}
			if _, ok := tt.AccessByRole(ui.RoleListItem, "Record 127"); ok {
				t.Fatal("last row was built outside the viewport")
			}
			next := []list.Item{{ID: "new", Title: "New record"}}
			if mode == "hidden" {
				hidden, requestFocus = true, true
				tt.Frame()
			}
			items = nil
			switch mode {
			case "empty slice":
				items = []list.Item{}
			case "direct replacement":
				items = next
			}
			settle := func() {
				for range 4 {
					tt.Advance(250 * time.Millisecond)
					tt.Frame()
				}
			}
			settle()
			if !hidden && len(items) == 0 && !tt.HasText("No records") {
				t.Fatal("empty message missing")
			}
			if mode == "reloaded" {
				runtime.GC()
				if source.Value() != nil || detail.Value() != nil {
					t.Error("empty list retained the removed rows before reload")
				}
				items = next
				settle()
			}
			if len(items) > 0 && !tt.HasText("New record") {
				t.Fatal("replacement row missing")
			}
			runtime.GC()
			if source.Value() != nil || detail.Value() != nil {
				t.Fatal("mounted state retained the removed rows or offscreen context")
			}
			runtime.KeepAlive(tt)
			runtime.KeepAlive(&s)
		})
	}
}

func TestEmptyListKeepsHiddenFocusAndCancelsReveal(t *testing.T) {
	t.Run("hidden", func(t *testing.T) {
		testHiddenReload(t, func(mount ui.Element) { mount.Hidden(true) })
	})
	t.Run("invisible", func(t *testing.T) {
		testHiddenReload(t, func(mount ui.Element) { mount.Invisible() })
	})
}

func testHiddenReload(t *testing.T, hide func(ui.Element)) {
	t.Helper()
	var s list.State
	items := numberedItems(30)
	selected, activated, note := "0", "", ""
	var hidden, requestFocus bool
	tt := ui.NewTester(func(c *ui.Context) {
		if requestFocus {
			s.Focus(c)
			requestFocus = false
		}
		mount := ui.Column(c)
		if hidden {
			hide(mount)
		}
		mount.Children(func() {
			list.List(c.Key("records"), &s, items, list.Options{
				Label: "Records", SelectedID: selected,
				OnSelect: func(id string) { selected = id }, OnActivate: func(id string) { activated = id },
			}).Width(260).Height(84)
		})
		ui.TextInput(c.Key("note"), &note).Absolute().Bottom(0).Width(100).Height(26).Label("Note")
	}, 300, 140)
	if err := tt.Click("Note"); err != nil {
		t.Fatal(err)
	}
	hidden, requestFocus = true, true
	s.Reveal("25")
	tt.Frame()
	items = nil
	tt.Frame()
	items, selected = numberedItems(30), "1"
	items[0] = list.Item{ID: "new", Title: "New document"}
	tt.Frame()
	tt.Type("draft")
	if note != "draft" || activated != "" || selected != "1" {
		t.Fatalf("input during hidden reload: note=%q, selected=%q, activated=%q", note, selected, activated)
	}
	hidden = false
	tt.Frame()
	first, ok := tt.AccessByRole(ui.RoleListItem, "New document")
	if !ok || first.Offscreen || first.Bounds.Y != 0 || !tt.Focused("Records") {
		t.Fatalf("reloaded list: first=%+v, focused=%t", first, tt.Focused("Records"))
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "2" || activated != "2" {
		t.Fatalf("keyboard input after reload: selected=%q, activated=%q", selected, activated)
	}
	title, ok := tt.AccessByRole(ui.RoleButton, "New document")
	if !ok || title.Offscreen {
		t.Fatal("reloaded title button missing")
	}
	tt.ClickAt(title.Bounds.X+title.Bounds.W/2, title.Bounds.Y+title.Bounds.H/2)
	if selected != "2" || activated != "new" {
		t.Fatalf("title click after reload: selected=%q, activated=%q", selected, activated)
	}
}

func TestVisibleListFocusBeforeOrAfterBuild(t *testing.T) {
	for _, order := range []string{"before", "after"} {
		t.Run(order, func(t *testing.T) {
			var s list.State
			var owner ui.Handle
			rows := numberedItems(3)
			selected, activated, note := "0", "", ""
			var request, watchPaint, painted, focusedOnCommit bool
			tt := ui.NewTester(func(c *ui.Context) {
				if painted {
					focusedOnCommit, painted = owner.FocusWithin(c), false
				}
				c.OnWindowShortcut(0, ui.KeyF6, func() { request = true })
				if request && order == "before" {
					s.Focus(c)
				}
				list.List(c.Key("records"), &s, rows, list.Options{
					Label: "Records", SelectedID: selected,
					OnSelect: func(id string) { selected = id }, OnActivate: func(id string) { activated = id },
				}).Height(84).Bind(&owner)
				if request && order == "after" {
					s.Focus(c)
				}
				if request {
					watchPaint, request = true, false
				}
				// Sample committed focus at the next build, after all paint callbacks.
				ui.TextInput(c.Key("note"), &note).Label("Note").Height(24).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
					if watchPaint {
						painted, watchPaint = true, false
					}
				})
			}, 320, 150)
			if err := tt.Click("Note"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyF6)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if !focusedOnCommit || selected != "1" || activated != "1" || note != "" {
				t.Fatalf("visible focus: committed=%t, selected=%q, activated=%q, note=%q", focusedOnCommit, selected, activated, note)
			}
		})
	}
}

func TestRevealTracksIDMovedAfterLayout(t *testing.T) {
	var s list.State
	var mark ui.Handle
	items := numberedItems(30)
	move := false
	tt := ui.NewTester(func(c *ui.Context) {
		for i := range items {
			if items[i].ID == "25" {
				items[i].Trailing = func() { ui.Box(c).Size(8, 8).Bind(&mark) }
			}
		}
		// Reorder on the first build that can observe the requested row's layout.
		if b := mark.Bounds(c); move && b.W > 0 && b.Y >= 0 && b.Y+b.H <= 84 {
			items[0], items[25] = items[25], items[0]
			move = false
		}
		list.List(c.Key("records"), &s, items, list.Options{}).Width(300).Height(84)
	}, 320, 100)
	move = true
	s.Reveal("25")
	tt.Frame()
	tt.Frame()
	target, ok := tt.AccessByRole(ui.RoleListItem, "Record 25")
	if move || !ok || target.Offscreen || target.Bounds.Y != 0 {
		t.Fatalf("reveal after reorder: moved=%t, visible=%t, bounds=%+v", !move, ok && !target.Offscreen, target.Bounds)
	}
}

func TestFocusBeforeFirstRowStaysInItsWindow(t *testing.T) {
	type window struct {
		state     list.State
		items     []list.Item
		focus     bool
		activated string
	}
	mount := func(w *window) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			if w.focus {
				w.state.Focus(c)
				w.focus = false
			}
			list.List(c.Key("records"), &w.state, w.items, list.Options{
				Label: "Records", SelectedID: "0", OnActivate: func(id string) { w.activated = id },
			})
		}, 300, 140)
	}
	a, b := window{focus: true}, window{}
	first, second := mount(&a), mount(&b)
	b.items = numberedItems(2)
	second.Frame()
	second.Key(0, ui.KeyEnter)
	if second.Focused("Records") || b.activated != "" {
		t.Fatal("second window took the empty list's pending input")
	}
	a.items = numberedItems(2)
	first.Frame()
	first.Key(0, ui.KeyEnter)
	if !first.Focused("Records") || a.activated != "0" || b.activated != "" {
		t.Fatalf("pending focus on first load: focused=%t, activations=(%q,%q)", first.Focused("Records"), a.activated, b.activated)
	}
}

func TestFocusRevealsReloadedListBelowViewport(t *testing.T) {
	var s list.State
	var items []list.Item
	requestFocus := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Width(280).Height(100).Children(func() {
			ui.Box(c).Height(300).Shrink(0)
			list.List(c.Key("records"), &s, items, list.Options{Label: "Records"}).Height(56).Shrink(0)
		})
		if requestFocus {
			s.Focus(c)
			requestFocus = false
		}
	}, 300, 140)
	requestFocus = true
	tt.Frame()
	items = numberedItems(2)
	tt.Frame()
	target, ok := tt.AccessByRole(ui.RoleList, "Records")
	if !ok || target.Offscreen || !tt.Focused("Records") {
		t.Fatalf("pending focus did not bring the reloaded list into view: %+v", target)
	}
}
