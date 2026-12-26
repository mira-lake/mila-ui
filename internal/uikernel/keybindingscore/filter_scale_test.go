package keybindingscore

import (
	"strconv"
	"strings"
	"testing"
)

func TestShortCandidateLongQuery(t *testing.T) {
	for _, tc := range []struct {
		candidate, query string
		want             bool
	}{
		{"Ctrl+K", "ctrl   + k", true},
		{"I+K", "İ K", true},
		{"İ+K", "i k", true},
		{"Ⱥ", "ⱥ", true},
		{"A", "++++", false},
		{"Ctrl+K", strings.Repeat("x", 65), false},
	} {
		q, c := NormalizeQuery(tc.query)
		if got := MatchesCandidate(tc.candidate, q, c); got != tc.want {
			t.Errorf("MatchesCandidate(%q, %q, %q) = %v, want %v", tc.candidate, q, c, got, tc.want)
		}
	}
	q, c := NormalizeQuery(strings.Repeat("x", 65))
	if got := testing.AllocsPerRun(10, func() { MatchesCandidate("Ctrl+K", q, c) }); got != 0 {
		t.Errorf("long query allocated %v times, want 0", got)
	}
}

func TestIndicesBorrowedCapacity(t *testing.T) {
	var g GroupIndex
	g.GroupFiltered(0, nil, 3, func(int) string { return "g" }, func(int, string, []string) bool { return true })
	g.GroupFiltered(0, nil, 1, func(int) string { return "g" }, func(int, string, []string) bool { return true })
	if got := g.Indices("g"); len(got) != 1 || cap(got) != 1 {
		t.Errorf("indices len=%d cap=%d, want 1 each", len(got), cap(got))
	}
}

func rotateGroups() int {
	var g GroupIndex
	var ids [100]string
	for i := range ids {
		ids[i] = strconv.Itoa(i)
	}
	for _, id := range ids {
		g.GroupFiltered(len(ids), func(i int) (string, string, []string) { return ids[i], "", nil }, 10000, func(int) string { return id }, func(int, string, []string) bool { return true })
	}
	total := 0
	for _, bucket := range g.grouped {
		total += cap(bucket)
	}
	return total
}

func TestGroupRotationCapacity(t *testing.T) {
	if n := rotateGroups(); n > 40000 {
		t.Errorf("retained capacity = %d for 10000 items, want <= 40000", n)
	}
}

func BenchmarkGroupRotation(b *testing.B) {
	var capacity int
	for b.Loop() {
		capacity = rotateGroups()
	}
	b.ReportMetric(float64(capacity), "retained-ints")
}

func BenchmarkFilterShortFields(b *testing.B) {
	for _, n := range []int{64, 4096, 65536, 262144} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			q, c := NormalizeQuery(strings.Repeat("x", n))
			for b.Loop() {
				for range 1000 {
					MatchesQueryNormalized("editor.copy", "Always", "Copy", "Editor", nil, nil, nil, q, c)
				}
			}
		})
	}
}

func BenchmarkGroupSharedText(b *testing.B) {
	for _, n := range []int{4, 65536} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var g GroupIndex
			title := strings.Repeat("s", n)
			for b.Loop() {
				g.GroupFiltered(1, func(int) (string, string, []string) { return "id", title, nil }, 1000, func(int) string { return "id" }, func(_ int, s string, terms []string) bool {
					return MatchesQueryNormalized("a", "b", "c", s, nil, terms, nil, "abc", "abc")
				})
			}
		})
	}
}
