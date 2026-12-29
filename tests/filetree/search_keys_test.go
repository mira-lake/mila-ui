package filetree_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestSearchDownReportsSelection(t *testing.T) {
	st := filetree.State{Nodes: []*filetree.FileNode{
		{ID: "a", Name: "a.go", Path: "/a.go"},
		{ID: "b", Name: "b.go", Path: "/b.go"},
	}}
	var seen []filetree.Item
	calls := 0

	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Search: true, Multiple: true, Height: 240,
			OnSelection: func(items []filetree.Item) {
				seen = items
				calls++
			},
		})
	}, testkit.WithSize(500, 430))

	h.SetLocale("en")
	h.MustClick("a.go")
	h.Key(ui.Shift, ui.KeyDown)
	h.MustClick("Search loaded names or paths")
	h.Type(".go")
	h.Frame()

	before := st.Selection()
	if len(before) != 2 || !slices.Equal(seen, before) {
		t.Fatal("initial selection mismatch")
	}

	calls = 0
	h.Key(0, ui.KeyDown)

	got := st.Selection()
	if len(got) != 1 || got[0].ID != "a" || !slices.Equal(got, seen) || calls != 1 {
		t.Fatalf("selection=%v host=%v calls=%d", got, seen, calls)
	}
}

func TestSearchEnterConsumption(t *testing.T) {
	for _, mode := range []string{"parent", "activate", "open"} {
		t.Run(mode, func(t *testing.T) {
			st := filetree.State{Nodes: []*filetree.FileNode{
				{ID: "a", Name: "a.go", Path: "/a.go"},
			}}

			parent, parentRepeat, opened := 0, 0, 0
			o := filetree.Options{Search: true}

			if mode == "open" {
				o.OnOpen = func(filetree.FileRef) { opened++ }
			} else if mode == "activate" {
				o.OnActivate = func(_ filetree.Item, permanent bool) {
					if permanent {
						opened++
					}
				}
			}

			h := testkit.New(t, func() {
				ui.Column().OnKey(func(k ui.KeyEvent) bool {
					if k.Key != ui.KeyEnter {
						return false
					}
					if k.Repeat {
						parentRepeat++
					} else {
						parent++
					}
					return true
				}).Children(func() {
					filetree.FileTree(&st, o)
				})
			}, testkit.WithSize(500, 400))

			h.SetLocale("en")
			h.MustClick("Search loaded names or paths")
			h.Type("a.go")

			h.Compose("ni", 2)
			h.Key(0, ui.KeyEnter)
			if opened != 0 || parent != 0 {
				t.Fatalf("composition opened=%d parent=%d", opened, parent)
			}
			h.Compose("", 0)
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)

			if parent+opened != 1 || (mode == "parent") != (parent == 1) || (mode != "parent" && parentRepeat != 0) {
				t.Fatalf("parent=%d repeat=%d opened=%d", parent, parentRepeat, opened)
			}
		})
	}
}
