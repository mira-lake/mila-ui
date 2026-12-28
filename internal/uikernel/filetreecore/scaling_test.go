package filetreecore

import (
	"strconv"
	"testing"
)

func TestSearchOpensOnlyBranches(t *testing.T) {
	pending := dir("pending")
	pending.Incomplete = true
	root := dir("root", file("match"), pending)
	tr := indexed(root)
	open := choice{}
	tr.Project(1, entryAt([]*entry{root}), Options{}, func(string) bool { return true }, choice{}, open)
	if open.Len() != 2 || !open.Has("root") || !open.Has("pending") || !equalStrings(collectVisible(&tr, open), []string{"root", "match", "pending"}) {
		t.Fatalf("search open=%v", open)
	}
	tr.Project(1, entryAt([]*entry{root}), Options{}, nil, choice{}, open)
	if open.Len() != 0 {
		t.Fatal("search persisted")
	}
}

func BenchmarkDeepMove(b *testing.B) {
	for _, n := range []int{1000, 2500} {
		files := make([]*entry, n)
		keys := make([]string, n)
		for i := range n {
			keys[i] = strconv.Itoa(i)
			files[i] = file(keys[i])
		}
		left, right := dir("src", files...), dir("dst")
		for i := 1; i < n; i++ {
			left = dir("a"+keys[i], left)
			right = dir("b"+keys[i], right)
		}
		tr := indexed(left, right)
		b.Run("top/"+strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				if len(tr.TopItems(keys)) != n {
					b.Fatal("missing items")
				}
			}
		})
		b.Run("move/"+strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				if !tr.CanMove(keys, "dst", func(string, string) bool { return true }) {
					b.Fatal("rejected")
				}
			}
		})
	}
}

func BenchmarkSearchFiles(b *testing.B) {
	children := make([]*entry, 100000)
	for i := range children {
		children[i] = file(strconv.Itoa(i))
	}
	root := dir("root", children...)
	tr := indexed(root)
	open := choice{}
	for b.Loop() {
		tr.Project(1, entryAt([]*entry{root}), Options{}, func(string) bool { return true }, choice{}, open)
	}
	b.ReportMetric(float64(open.Len()), "keys")
}

func BenchmarkSingleMove(b *testing.B) {
	tr := indexed(file("src"), dir("root", dir("dst")))
	for b.Loop() {
		if !tr.CanMove([]string{"src"}, "dst", func(string, string) bool { return true }) {
			b.Fatal("rejected")
		}
	}
}

func makeBenchmarkTree(dirs, filesPerDir int) []*entry {
	roots := make([]*entry, dirs)
	for d := range dirs {
		prefix := "dir-" + strconv.Itoa(d)
		kids := make([]*entry, filesPerDir)
		for f := range filesPerDir {
			name := prefix + "-file-" + strconv.Itoa(f) + ".go"
			kids[f] = file(name)
		}
		roots[d] = dir(prefix, kids...)
		roots[d].open = true
	}
	return roots
}

func BenchmarkReindexAndProjectLargeTree(b *testing.B) {
	roots := makeBenchmarkTree(200, 200) // 40,200 nodes across 200 directories

	b.Run("Reindex", func(b *testing.B) {
		tr := indexed(roots...)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tr.Reindex(len(roots), entryAt(roots), nil, choice{}, "")
		}
	})

	b.Run("ProjectHostOrder", func(b *testing.B) {
		tr := indexed(roots...)
		open := choice{}
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tr.Project(len(roots), entryAt(roots), Options{Compact: true}, nil, choice{}, open)
		}
	})

	b.Run("ProjectSortByName", func(b *testing.B) {
		tr := indexed(roots...)
		open := choice{}
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tr.Project(len(roots), entryAt(roots), Options{Compact: true, SortByName: true}, nil, choice{}, open)
		}
	})
}

func BenchmarkProjectHiddenLargeSubtree(b *testing.B) {
	ignoredKids := make([]*entry, 100000)
	for i := range ignoredKids {
		ignoredKids[i] = file("ignored-" + strconv.Itoa(i) + ".tmp")
	}
	ignoredRoot := dir("node_modules", ignoredKids...)
	ignoredRoot.Ignored = true
	visibleFile := file("main.go")
	roots := []*entry{ignoredRoot, visibleFile}
	tr := indexed(roots...)
	open := choice{}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tr.Project(len(roots), entryAt(roots), Options{Compact: true, HideIgnored: true}, nil, choice{}, open)
		if len(tr.Rows) != 1 {
			b.Fatalf("expected 1 visible row, got %d", len(tr.Rows))
		}
	}
}
