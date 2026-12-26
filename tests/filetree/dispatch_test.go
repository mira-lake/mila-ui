package filetree_test

import (
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDragExportEndsAfterDelivery(t *testing.T) {
	st := outlineTestTree()
	var target dragTarget
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Height: 240, AllowExternalDrag: prop.True})
		target.build()
	}, testkit.WithSize(500, 430))
	h.Release(dragFileOver(h, "Drop here"))
	h.Advance(time.Second)
	if target.drops != 1 || target.hover.IsValid() {
		t.Error("export outlived gesture")
	}
}

func TestCompactInitialRead(t *testing.T) {
	st := outlineTestTree()
	st.SetCompact(true)
	leaf := &filetree.FileNode{ID: "leaf", Name: "pkg", Directory: true}
	st.Nodes[0].Children = []*filetree.FileNode{leaf}
	st.Nodes[1].Loaded = false
	reads := []string{}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Read: func(r filetree.FileTreeRead) { reads = append(reads, r.Node) }})
	}, testkit.WithSize(500, 430))
	h.SettleFrames(3)
	if len(reads) != 1 || !leaf.Expanded {
		t.Error("missing compact initial read")
	}
	h.MustClick("docs")
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyRight)
	h.Frame()
	if len(reads) != 2 || reads[0] != "leaf" || reads[1] != "docs" {
		t.Errorf("unexpected reads %v", reads)
	}
}

func TestRecursiveReadDisabledDuringDispatch(t *testing.T) {
	root := &filetree.FileNode{ID: "root", Name: "root", Directory: true, Loaded: true, Children: []*filetree.FileNode{{ID: "a", Directory: true}, {ID: "b", Directory: true}}}
	st := filetree.State{Nodes: []*filetree.FileNode{root}}
	reads := 0
	var tree ui.Element
	h := testkit.New(t, func() {
		tree = filetree.FileTree(&st, filetree.Options{Read: func(r filetree.FileTreeRead) { reads++; tree.Disabled(true) }})
	}, testkit.WithSize(500, 430))
	r := h.MustAccessByRole(ui.RoleTreeItem, "root").Bounds
	mod := ui.Shift
	if runtime.GOOS == "darwin" {
		mod = ui.Alt
	}
	clickAtWith(h, mod, r.X+12, r.Center().Y)
	if reads != 1 || root.Children[1].Loading {
		t.Errorf("reads=%d loading=%t", reads, root.Children[1].Loading)
	}
}

func TestCompactReadAfterMount(t *testing.T) {
	for _, mode := range []string{"locate", "fill", "swap", "compact"} {
		t.Run(mode, func(t *testing.T) {
			st := outlineTestTree()
			leaf := &filetree.FileNode{ID: "leaf", Name: "pkg", Directory: true}
			nodes := st.Nodes
			nodes[0].Children = []*filetree.FileNode{leaf}
			st.SetCompact(mode != "compact")
			switch mode {
			case "locate":
				nodes[0].Expanded = false
				st.Locate(st.Item(leaf), false)
			case "fill":
				st.Nodes = nil
			case "swap":
				st.Nodes = nodes[1:]
			}
			var reads []string
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{Read: func(r filetree.FileTreeRead) { reads = append(reads, r.Node) }})
			}, testkit.WithSize(500, 430))
			h.SettleFrames(3)
			switch mode {
			case "fill", "swap":
				if mode == "swap" {
					st.Ref.Source = "next"
				}
				st.Replace(nodes)
			case "compact":
				st.SetCompact(true)
			}
			h.SettleFrames(3)
			if mode == "locate" {
				if !nodes[0].Expanded || len(reads) != 0 {
					t.Errorf("locate expanded=%v reads=%v", nodes[0].Expanded, reads)
				}
			} else if len(reads) != 1 || reads[0] != "leaf" {
				t.Errorf("initial reads=%v", reads)
			}
		})
	}
}
