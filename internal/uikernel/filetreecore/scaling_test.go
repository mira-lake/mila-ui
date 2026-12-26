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
