package mila

import (
	"fmt"
	"testing"
)

func BenchmarkGitRefreshReaders(b *testing.B) {
	for _, n := range []int{1000, 8000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := NewGitDiff(RepositoryRef{}, GitUncommitted, "")
			rows := make([]GitFile, n)
			for i := range rows {
				rows[i] = GitFile{ID: fmt.Sprint(i)}
			}
			s.SetFiles(rows)
			b.ResetTimer()
			for b.Loop() {
				s.SetFiles(rows)
			}
		})
	}
}
func TestGitRefreshReaderIdentity(t *testing.T) {
	s := NewGitDiff(RepositoryRef{}, GitUncommitted, "")
	s.SetFiles([]GitFile{{ID: "a", Path: "old"}, {ID: "b"}})
	a := s.Files[0]
	a.Open = false
	s.SetFiles([]GitFile{{ID: "b"}, {ID: "a", Path: "renamed"}})
	if s.Files[1] != a || a.Open || a.File.Path != "renamed" {
		t.Fatal("reader identity or local fold lost")
	}
}
