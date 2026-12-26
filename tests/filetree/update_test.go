package filetree_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func numberedFiles(n int) []*filetree.FileNode {
	nodes := make([]*filetree.FileNode, n)
	for i := range nodes {
		id := "node" + strconv.Itoa(i)
		nodes[i] = &filetree.FileNode{ID: id, Name: id, Path: id}
	}
	return nodes
}

func BenchmarkTreeUpdate(b *testing.B) {
	for _, op := range []string{"status", "active", "selected", "locate", "arrow", "refresh", "idle"} {
		sizes := []int{50000}
		height := float32(160)
		switch op {
		case "refresh", "idle":
			sizes = []int{50, 5000, 100000}
			height = 340
		case "arrow":
			sizes = []int{1000, 10000, 50000, 100000, -50000}
			height = 210
		case "status":
			sizes = append(sizes, -50000)
		}
		// Negative sizes put all files under one expanded directory.
		for _, size := range sizes {
			b.Run(fmt.Sprintf("%s/%d", op, size), func(b *testing.B) {
				files := numberedFiles(max(size, -size))
				st := filetree.State{Nodes: files}
				if size < 0 {
					st.Nodes = []*filetree.FileNode{{ID: "dir", Name: "dir", Directory: true, Loaded: true, Expanded: true, Children: files}}
				}
				tt := ui.NewTester(func() { filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: height}) }, 500, 400)
				defer tt.Close()
				tt.Frame()
				if err := tt.Click(files[1].Name); err != nil {
					b.Fatal(err)
				}
				tt.Frame()
				items := []filetree.Item{st.Item(files[1]), st.Item(files[2])}
				i := 0
				for b.Loop() {
					i = 1 - i
					switch op {
					case "status":
						files[1].Status = []string{"", "M"}[i]
						st.Invalidate()
					case "active":
						st.SetActive(items[i])
					case "selected":
						st.SetSelected(items[i].ID)
					case "locate":
						st.Locate(items[i], false)
					case "arrow":
						tt.Key(0, []ui.Key{ui.KeyUp, ui.KeyDown}[i])
					case "refresh":
						st.SetRefreshing(i != 0)
					}
					tt.Frame()
				}
			})
		}
	}
}

func BenchmarkApplyBatch(b *testing.B) {
	for _, n := range []int{250, 500, 1000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			st := filetree.State{Nodes: numberedFiles(n)}
			reads := make([]filetree.FileTreeRead, n)
			for i := range b.N {
				b.StopTimer()
				for j, node := range st.Nodes {
					node.Directory = true
					reads[j] = st.Begin(node)
				}
				b.StartTimer()
				for _, r := range reads {
					if !st.Apply(r, nil, "") {
						b.Fatal(i, r)
					}
				}
			}
		})
	}
}

func TestUpdateAllocationBounds(t *testing.T) {
	files := numberedFiles(2000)
	st := filetree.State{Nodes: files}
	tt := testkit.New(t, func() { filetree.FileTree(&st, filetree.Options{Height: 160, HideHeader: true}) }, testkit.WithSize(500, 300))
	tt.Frame()
	allocs := testing.AllocsPerRun(3, func() { files[0].Modified = !files[0].Modified; st.Invalidate(); tt.Frame() })
	if allocs >= 1000 {
		t.Errorf("file update allocated %.0f objects", allocs)
	}
	batch := filetree.State{Nodes: numberedFiles(100)}
	reads := make([]filetree.FileTreeRead, len(batch.Nodes))
	for i, n := range batch.Nodes {
		n.Directory = true
		reads[i] = batch.Begin(n)
	}
	i := 0
	allocs = testing.AllocsPerRun(10, func() {
		if !batch.Apply(reads[i], nil, "") {
			t.Fatal("apply failed")
		}
		i++
	})
	if allocs > 5 {
		t.Errorf("read completion allocated %.0f objects", allocs)
	}
}
