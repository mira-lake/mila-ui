package filetree_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestFileTreeSamePathAcrossRoots(t *testing.T) {
	a := &filetree.FileNode{ID: "readme", Name: "Alpha", Path: "README", Ref: filetree.FileRef{Root: "/alpha"}}
	b := &filetree.FileNode{ID: "readme", Name: "Beta", Path: "README", Ref: filetree.FileRef{Root: "/beta"}}
	st := filetree.State{Nodes: []*filetree.FileNode{a, b}}
	want := []filetree.Item{
		{ID: "readme", Ref: filetree.FileRef{Root: "/alpha", Path: "README"}},
		{ID: "readme", Ref: filetree.FileRef{Root: "/beta", Path: "README"}},
	}
	if got := st.Item(b); got != want[1] {
		t.Fatalf("second item = %#v, want %#v", got, want[1])
	}
	h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{Multiple: true}) }, testkit.WithSize(440, 320))
	clickControl(t, h, "Alpha")
	clickWith(t, h, ui.Cmd, "Beta")
	if got := st.Selection(); !slices.Equal(got, want) {
		t.Fatalf("selection = %#v, want %#v", got, want)
	}
}

func TestFileTreeSelectionAcrossSourcesFilterAndRemount(t *testing.T) {
	ten := &filetree.FileNode{ID: "part", Name: "part10.go", Path: "/part.go"}
	two := &filetree.FileNode{ID: "part", Name: "part2.go", Path: "/part.go", Ref: filetree.FileRef{Source: "mounted"}}
	dir := &filetree.FileNode{
		ID: "dir", Name: "files", Path: "/files", Directory: true, Expanded: true, Loaded: true,
		Children: []*filetree.FileNode{ten, two},
	}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{
		dir, {ID: "readme", Name: "README", Path: "/README"},
	}}
	st.SetSort(filetree.FileTreeSortName)
	var callback []filetree.Item
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted.Get, func() {
			filetree.FileTree(&st, filetree.Options{
				Multiple:    true,
				OnSelection: func(items []filetree.Item) { callback = items },
			})
		})
	}, testkit.WithSize(500, 400))
	if got := st.Selection(); got != nil {
		t.Fatalf("initial selection = %v, want nil", got)
	}
	if err := h.Click("part2.go"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Shift, ui.KeyDown)
	want := []filetree.Item{st.Item(ten), st.Item(two)}
	if !slices.Equal(callback, want) {
		t.Fatalf("OnSelection = %v, want %v", callback, want)
	}
	first := st.Selection()
	second := st.Selection()
	if !slices.Equal(second, want) {
		t.Fatalf("selection = %v, want %v", second, want)
	}
	callback[0], second[1] = filetree.Item{}, filetree.Item{}
	if !slices.Equal(first, want) {
		t.Fatalf("editing other results changed the first read to %v, want %v", first, want)
	}

	st.SetQuery("README")
	h.Frame()
	if st.Selected != "" || h.HasText("part10.go") || h.HasText("part2.go") {
		t.Fatal("filter kept a hidden row or cursor")
	}
	if got := st.Selection(); !slices.Equal(got, want) {
		t.Fatalf("hidden selection = %v, want %v", got, want)
	}
	mounted.Set(false)
	h.Frame()
	dir.Children = []*filetree.FileNode{two, ten}
	st.Invalidate()
	slices.Reverse(want)
	if got := st.Selection(); !slices.Equal(got, want) {
		t.Fatalf("selection after unmounted reorder = %v, want %v", got, want)
	}
	st.SetQuery("")
	mounted.Set(true)
	h.Frame()
	for _, name := range []string{two.Name, ten.Name} {
		if row, ok := h.AccessByRole(ui.RoleTreeItem, name); !ok || !row.Selected {
			t.Fatalf("remounted row %q is not selected: %+v", name, row)
		}
	}
	if got := st.Selection(); !slices.Equal(got, want) {
		t.Fatalf("remounted selection = %v, want %v", got, want)
	}
	st.Replace(st.Nodes[1:])
	if got := st.Selection(); got != nil {
		t.Fatalf("selection after removing the chosen files = %v, want nil", got)
	}
}

func TestFileTreeSelectAllAndDeleteInSourceOrder(t *testing.T) {
	st := outlineTestTree()
	st.SetSort(filetree.FileTreeSortName)
	var request filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Multiple: true,
			OnAction: func(q filetree.FileTreeActionRequest) { request = q },
		})
	}, testkit.WithSize(500, 400))
	if err := h.Click("one.go"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Cmd, ui.KeyA)
	src, docs := st.Nodes[0], st.Nodes[1]
	want := []filetree.Item{st.Item(src), st.Item(src.Children[0]), st.Item(src.Children[1]), st.Item(docs)}
	chosen := st.Selection()
	if !slices.Equal(chosen, want) {
		t.Fatalf("Select All = %v, want %v", chosen, want)
	}
	clear(chosen)
	if err := h.Click("文件操作"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("删除…"); err != nil {
		t.Fatal(err)
	}
	roots := []filetree.Item{st.Item(src), st.Item(docs)}
	if request.Action != filetree.FileTreeDelete || !slices.Equal(request.Items, roots) {
		t.Fatalf("delete = %+v, want roots %v", request, roots)
	}
}

func TestFileTreeSetSelectedAfterToggle(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{Multiple: true}) }, testkit.WithSize(500, 400))
	h.MustClick("one.go")
	r, _ := h.Find("one.go")
	clickAtWith(h, ui.Ctrl, r.X+r.W/2, r.Y+r.H/2)
	if len(st.Selection()) != 0 {
		t.Fatal("toggle did not clear selection")
	}
	st.SetSelected("one")
	h.Frame()
	if got := st.Selection(); len(got) != 1 || got[0].ID != "one" {
		t.Fatalf("reselection = %v", got)
	}
}

func TestFileTreeSetSelectedPublishesChoice(t *testing.T) {
	st := outlineTestTree()
	var seen []filetree.Item
	h := testkit.New(t, func() {
		ui.Effect(func() { seen = st.Selection() })
		filetree.FileTree(&st, filetree.Options{Multiple: true})
	}, testkit.WithSize(500, 400))
	h.MustClick("one.go")
	st.SetSelected("two")
	h.Frame()
	h.Frame()
	if len(seen) != 1 || seen[0].ID != "two" {
		t.Fatalf("observer saw %v, selection = %v", seen, st.Selection())
	}
}

func TestPendingFileSelection(t *testing.T) {
	for _, mode := range []string{"narrow", "switch-back", "override-reveal", "clear-hidden", "reveal", "same-id-reveal"} {
		t.Run(mode, func(t *testing.T) {
			st := outlineTestTree()
			if mode == "same-id-reveal" {
				node := st.Nodes[0].Children[1]
				node.ID = "one"
				node.Ref.Source = "mounted"
			}
			one, two := st.Item(st.Nodes[0].Children[0]), st.Item(st.Nodes[0].Children[1])
			var seen []filetree.Item
			h := testkit.New(t, func() {
				ui.Effect(func() { seen = st.Selection() })
				filetree.FileTree(&st, filetree.Options{Multiple: true})
			}, testkit.WithSize(500, 400))
			h.MustClick("one.go")
			want := []filetree.Item{one}
			switch mode {
			case "narrow":
				h.Key(ui.Shift, ui.KeyDown)
				if st.Selected != "two" || len(st.Selection()) != 2 {
					t.Fatal("expected two choices with cursor on two.go")
				}
				st.SetSelected("two")
				want = []filetree.Item{two}
			case "switch-back", "override-reveal":
				r, _ := h.Find("one.go")
				clickAtWith(h, ui.Ctrl, r.X+r.W/2, r.Y+r.H/2)
				if len(st.Selection()) != 0 {
					t.Fatal("selection was not toggled off")
				}
				runInBatch(func() {
					if mode == "switch-back" {
						st.SetSelected("two")
					} else if !st.Reveal(two) {
						t.Error("reveal failed")
					}
					st.SetSelected("one")
				})
			case "clear-hidden":
				st.SetQuery("two.go")
				h.Frame()
				if st.Selected != "" || !slices.Equal(st.Selection(), want) {
					t.Fatal("filter did not retain hidden choice")
				}
				st.SetSelected("")
				want = nil
			case "reveal", "same-id-reveal":
				if !st.Reveal(two) {
					t.Fatal("reveal failed")
				}
				want = []filetree.Item{two}
			}
			h.Frame()
			if got := st.Selection(); !slices.Equal(got, want) || !slices.Equal(seen, want) {
				t.Fatalf("selection %v, observed %v, want %v", got, seen, want)
			}
		})
	}
}

func TestFastClickAfterDirectoryToggle(t *testing.T) {
	st := outlineTestTree()
	src := st.Nodes[0]
	src.Expanded = false
	h := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{}) }, testkit.WithSize(500, 320))
	row := h.MustAccessByRole(ui.RoleTreeItem, "src").Bounds
	p := ui.Point{X: row.Center().X, Y: row.Y + row.H - 1}
	h.ClickCount(p, 1)
	p.Y += 2
	h.ClickCount(p, 2)
	if st.Selected != "one" {
		t.Errorf("fast click on newly revealed child selected %q", st.Selected)
	}
	p.Y -= 2
	h.ClickCount(p, 1)
	p.Y += 2
	h.ClickCount(p, 2)
	if st.Selected != "docs" {
		t.Errorf("click at different position after collapse selected %q", st.Selected)
	}
}

func TestCollapseDoubleClickAcrossDisclosure(t *testing.T) {
	for _, arrowFirst := range []bool{true, false} {
		st := outlineTestTree()
		src := st.Nodes[0]
		st.Nodes = nil
		for i := range 16 {
			id := string(rune('a' + i))
			st.Nodes = append(st.Nodes, &filetree.FileNode{ID: id, Name: id, Path: "/" + id})
		}
		deep := &filetree.FileNode{ID: "deep", Name: "deep", Path: "/folder/deep", Directory: true, Loaded: true,
			Children: []*filetree.FileNode{{ID: "child", Name: "child", Path: "/folder/deep/child"}}}
		if !arrowFirst {
			st.Nodes = append(st.Nodes, &filetree.FileNode{ID: "folder", Name: "folder", Path: "/folder", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{deep}})
		}
		st.Nodes = append(st.Nodes, &filetree.FileNode{ID: "last", Name: "last", Path: "/last"}, src)
		var activated string
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{Height: 240, OnActivate: func(item filetree.Item, _ bool) { activated = item.ID }})
		}, testkit.WithSize(500, 320))
		h.Scroll(h.MustFind("a").Center(), 0, 1200)
		h.Frame()
		row := h.MustAccessByRole(ui.RoleTreeItem, "src").Bounds
		p := ui.Point{X: row.X + 15, Y: row.Center().Y}
		if !arrowFirst {
			p.X += 12
		}
		h.ClickCount(p, 1)
		selected := st.Selected
		if src.Expanded {
			t.Fatal("first click did not collapse src")
		}
		h.ClickCount(p, 2)
		if activated != "" || st.Selected != selected || deep.Expanded {
			t.Errorf("arrow first %t: activated %q selected %q expanded %t", arrowFirst, activated, st.Selected, deep.Expanded)
		}
		h.ClickCount(p, 1)
		if arrowFirst && activated == "" || !arrowFirst && !deep.Expanded {
			t.Errorf("arrow first %t: new click did not reach replacement", arrowFirst)
		}
	}
}
