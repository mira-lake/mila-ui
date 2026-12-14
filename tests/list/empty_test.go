package list_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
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
			initItems := numberedItems(128)
			initItems[127].Context = strings.Repeat("z", 2<<20)
			source, detail := weak.Make(&initItems[0]), weak.Make(unsafe.StringData(initItems[127].Context))
			if mode == "initially empty" {
				initItems = nil
			}
			itemsSig := ui.NewSignalFunc(initItems, nil)
			initItems = nil
			var st list.State
			hiddenSig := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Hidden(hiddenSig).Children(func() {
					list.List(&st, itemsSig, list.Options{EmptyMessage: prop.Str("No records")}).
						Style(s.Width(260), s.Height(84))
				})
			}, testkit.WithSize(300, 140))
			if _, ok := h.AccessByRole(ui.RoleListItem, "Record 0"); ok != (mode != "initially empty") {
				t.Fatalf("original first row visible=%t", ok)
			}
			if _, ok := h.AccessByRole(ui.RoleListItem, "Record 127"); ok {
				t.Fatal("last row was built outside the viewport")
			}
			next := []list.Item{{ID: "new", Title: "New record"}}
			if mode == "hidden" {
				hiddenSig.Set(true)
				st.Focus()
				h.Frame()
			}
			switch mode {
			case "empty slice":
				itemsSig.Set([]list.Item{})
			case "direct replacement":
				itemsSig.Set(next)
			default:
				itemsSig.Set(nil)
			}
			settle := func() {
				for range 4 {
					h.Advance(250 * time.Millisecond)
					h.Frame()
				}
			}
			settle()
			if !hiddenSig.Peek() && len(itemsSig.Peek()) == 0 && !h.HasText("No records") {
				t.Fatal("empty message missing")
			}
			if mode == "reloaded" {
				runtime.GC()
				if source.Value() != nil || detail.Value() != nil {
					t.Error("empty list retained the removed rows before reload")
				}
				itemsSig.Set(next)
				settle()
			}
			if len(itemsSig.Peek()) > 0 && !h.HasText("New record") {
				t.Fatal("replacement row missing")
			}
			runtime.GC()
			if source.Value() != nil || detail.Value() != nil {
				t.Fatal("mounted state retained the removed rows or offscreen context")
			}
			runtime.KeepAlive(h)
			runtime.KeepAlive(&st)
		})
	}
}

func TestEmptyListKeepsHiddenFocusAndCancelsReveal(t *testing.T) {
	t.Run("hidden", func(t *testing.T) {
		testHiddenReload(t, func(mount ui.Element, hidden *ui.Signal[bool]) { mount.Hidden(hidden) })
	})
	t.Run("invisible", func(t *testing.T) {
		testHiddenReload(t, func(mount ui.Element, hidden *ui.Signal[bool]) { mount.Style(s.Invisible(hidden)) })
	})
}

func testHiddenReload(t *testing.T, hide func(ui.Element, *ui.Signal[bool])) {
	t.Helper()
	var st list.State
	itemsSig := ui.NewSignalFunc(numberedItems(30), nil)
	selectedSig := ui.NewSignal("0")
	activated := ""
	noteSig := ui.NewSignal("")
	hiddenSig := ui.NewSignal(false)
	h := testkit.New(t, func() {
		mount := ui.Column()
		hide(mount, hiddenSig)
		mount.Children(func() {
			list.List(&st, itemsSig, list.Options{
				Label:      prop.Str("Records"),
				SelectedID: selectedSig.Get,
				OnSelect:   func(id string) { selectedSig.Set(id) },
				OnActivate: func(id string) { activated = id },
			}).Style(s.Width(260), s.Height(84))
		})
		in := ui.TextInput(noteSig)
		in.Element.Style(s.Position(s.Absolute), s.Bottom(0), s.Width(100), s.Height(26)).Label("Note")
	}, testkit.WithSize(300, 140))
	h.MustClick("Note")
	hiddenSig.Set(true)
	st.Focus()
	st.Reveal("25")
	h.Frame()
	itemsSig.Set(nil)
	h.Frame()
	reloaded := numberedItems(30)
	reloaded[0] = list.Item{ID: "new", Title: "New document"}
	itemsSig.Set(reloaded)
	selectedSig.Set("1")
	h.Frame()
	h.Type("draft")
	if noteSig.Peek() != "draft" || activated != "" || selectedSig.Peek() != "1" {
		t.Fatalf("input during hidden reload: note=%q, selected=%q, activated=%q", noteSig.Peek(), selectedSig.Peek(), activated)
	}
	hiddenSig.Set(false)
	h.Frame()
	first, ok := h.AccessByRole(ui.RoleListItem, "New document")
	if !ok || first.Offscreen || first.Bounds.Y != 0 || !h.Focused("Records") {
		t.Fatalf("reloaded list: first=%+v, focused=%t", first, h.Focused("Records"))
	}
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if selectedSig.Peek() != "2" || activated != "2" {
		t.Fatalf("keyboard input after reload: selected=%q, activated=%q", selectedSig.Peek(), activated)
	}
	title, ok := h.AccessByRole(ui.RoleButton, "New document")
	if !ok || title.Offscreen {
		t.Fatal("reloaded title button missing")
	}
	h.ClickAt(ui.Point{X: title.Bounds.X + title.Bounds.W/2, Y: title.Bounds.Y + title.Bounds.H/2})
	if selectedSig.Peek() != "2" || activated != "new" {
		t.Fatalf("title click after reload: selected=%q, activated=%q", selectedSig.Peek(), activated)
	}
}

func TestVisibleListFocusBeforeOrAfterBuild(t *testing.T) {
	var st list.State
	var owner ui.Element
	rows := numberedItems(3)
	selectedSig := ui.NewSignal("0")
	activated := ""
	noteSig := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyF6, func() { st.Focus() })
		ui.Column().Children(func() {
			owner = list.List(&st, rows, list.Options{
				Label:      prop.Str("Records"),
				SelectedID: selectedSig.Get,
				OnSelect:   func(id string) { selectedSig.Set(id) },
				OnActivate: func(id string) { activated = id },
			}).Style(s.Height(84))
			in := ui.TextInput(noteSig)
			in.Element.Label("Note").Style(s.Height(24))
		})
	}, testkit.WithSize(320, 150))
	h.MustClick("Note")
	h.Key(0, ui.KeyF6)
	focusedOnCommit := ui.Untrack(owner.FocusWithin)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if !focusedOnCommit || selectedSig.Peek() != "1" || activated != "1" || noteSig.Peek() != "" {
		t.Fatalf("visible focus: committed=%t, selected=%q, activated=%q, note=%q", focusedOnCommit, selectedSig.Peek(), activated, noteSig.Peek())
	}
}

func TestRevealTracksIDMovedAfterLayout(t *testing.T) {
	var st list.State
	items := numberedItems(30)
	itemsSig := ui.NewSignalFunc(items, nil)
	move := false
	h := testkit.New(t, func() {
		items[25].Trailing = func() {
			mark := ui.Box().Style(s.Width(8), s.Height(8))
			sz := mark.Size()
			ui.Watch(sz.Get, func(next, _ ui.Size) {
				if move && next.Width > 0 {
					move = false
					reordered := append([]list.Item(nil), itemsSig.Peek()...)
					reordered[0], reordered[25] = reordered[25], reordered[0]
					itemsSig.Set(reordered)
				}
			})
		}
		list.List(&st, itemsSig, list.Options{}).Style(s.Width(300), s.Height(84))
	}, testkit.WithSize(320, 100))
	move = true
	st.Reveal("25")
	h.Frame()
	h.Frame()
	target, ok := h.AccessByRole(ui.RoleListItem, "Record 25")
	if move || !ok || target.Offscreen || target.Bounds.Y != 0 {
		t.Fatalf("reveal after reorder: moved=%t, visible=%t, bounds=%+v", !move, ok && !target.Offscreen, target.Bounds)
	}
}

func TestFocusBeforeFirstRowStaysInItsWindow(t *testing.T) {
	type window struct {
		state     list.State
		items     *ui.Signal[[]list.Item]
		activated string
	}
	mount := func(w *window, requestOnMount bool) *testkit.Harness {
		return testkit.New(t, func() {
			if requestOnMount {
				w.state.Focus()
			}
			list.List(&w.state, w.items, list.Options{
				Label:      prop.Str("Records"),
				SelectedID: prop.Str("0"),
				OnActivate: func(id string) { w.activated = id },
			})
		}, testkit.WithSize(300, 140))
	}
	a := window{items: ui.NewSignalFunc([]list.Item(nil), nil)}
	b := window{items: ui.NewSignalFunc([]list.Item(nil), nil)}
	first, second := mount(&a, true), mount(&b, false)
	b.items.Set(numberedItems(2))
	second.Frame()
	second.Key(0, ui.KeyEnter)
	if second.Focused("Records") || b.activated != "" {
		t.Fatal("second window took the empty list's pending input")
	}
	a.items.Set(numberedItems(2))
	first.Frame()
	first.Key(0, ui.KeyEnter)
	if !first.Focused("Records") || a.activated != "0" || b.activated != "" {
		t.Fatalf("pending focus on first load: focused=%t, activations=(%q,%q)", first.Focused("Records"), a.activated, b.activated)
	}
}

func TestFocusRevealsReloadedListBelowViewport(t *testing.T) {
	var st list.State
	itemsSig := ui.NewSignalFunc([]list.Item(nil), nil)
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(280), s.Height(100)).Children(func() {
			ui.Box().Style(s.Height(300), s.Shrink(0))
			list.List(&st, itemsSig, list.Options{Label: prop.Str("Records")}).Style(s.Height(56), s.Shrink(0))
		})
	}, testkit.WithSize(300, 140))
	st.Focus()
	h.Frame()
	itemsSig.Set(numberedItems(2))
	h.Frame()
	target, ok := h.AccessByRole(ui.RoleList, "Records")
	if !ok || target.Offscreen || !h.Focused("Records") {
		t.Fatalf("pending focus did not bring the reloaded list into view: %+v", target)
	}
}
