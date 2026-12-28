package filetree_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func BenchmarkExpandLargeDirectory(b *testing.B) {
	for _, compact := range []bool{false, true} {
		name := "non-compact"
		if compact {
			name = "compact"
		}
		b.Run(name, func(b *testing.B) {
			files := numberedFiles(100000)
			root := &filetree.FileNode{
				ID: "dir", Name: "dir", Path: "/dir", Directory: true, Loaded: true, Expanded: false,
				Children: files,
			}
			st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{root}}
			st.SetCompact(compact)
			tt := ui.NewTester(func() {
				filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: 220})
			}, 460, 260)
			defer tt.Close()
			tt.Frame()

			row, ok := tt.AccessByRole(ui.RoleTreeItem, "dir")
			if !ok {
				b.Fatal("missing dir row")
			}
			arrowPt := ui.Point{X: row.Bounds.X + 6 + 9, Y: row.Bounds.Center().Y}

			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.ClickAt(arrowPt) // expand
				if !root.Expanded {
					b.Fatal("expected root to expand")
				}
				tt.ClickAt(arrowPt) // collapse
				if root.Expanded {
					b.Fatal("expected root to collapse")
				}
			}
		})
	}
}

func BenchmarkRowRefreshAndDetach(b *testing.B) {
	b.Run("row-refresh/1000", func(b *testing.B) {
		files := numberedFiles(1000)
		st := filetree.State{Ref: fileTestRef(), Nodes: files}
		tt := ui.NewTester(func() {
			filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: 340})
		}, 460, 400)
		defer tt.Close()
		tt.Frame()

		b.ReportAllocs()
		b.ResetTimer()
		i := 0
		for b.Loop() {
			i = 1 - i
			files[0].Modified = i != 0
			st.Invalidate()
			tt.Frame()
		}
	})

	b.Run("detach-handoff/20000", func(b *testing.B) {
		files := numberedFiles(20000)
		st := filetree.State{Ref: fileTestRef(), Nodes: files}
		ver := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			ui.DynamicOn(ver.Get, func(_ int) {
				filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: 220})
			})
		}, 460, 260)
		defer tt.Close()
		tt.Frame()
		st.Locate(st.Item(files[500]), true)
		tt.Frame()

		b.ReportAllocs()
		b.ResetTimer()
		n := 0
		for b.Loop() {
			n++
			ver.Set(n)
			tt.Frame()
		}
	})

	b.Run("single-select-click", func(b *testing.B) {
		st := outlineTestTree()
		tt := ui.NewTester(func() {
			filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: 220})
		}, 460, 260)
		defer tt.Close()
		tt.Frame()
		r1, ok := tt.AccessByRole(ui.RoleTreeItem, "one.go")
		if !ok {
			b.Fatal("missing one.go")
		}
		r2, ok := tt.AccessByRole(ui.RoleTreeItem, "two.go")
		if !ok {
			b.Fatal("missing two.go")
		}
		pts := [2]ui.Point{
			{X: r1.Bounds.X + 44, Y: r1.Bounds.Center().Y},
			{X: r2.Bounds.X + 44, Y: r2.Bounds.Center().Y},
		}
		b.ReportAllocs()
		b.ResetTimer()
		i := 0
		for b.Loop() {
			tt.ClickAt(pts[i])
			i = 1 - i
		}
	})
}
