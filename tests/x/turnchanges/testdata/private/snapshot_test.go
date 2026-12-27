package turnchanges

import (
	"strconv"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestSnapshotReuse(t *testing.T) {
	var cache snapshotCache
	rows := make([]FileChange, 1000)
	for i := range rows {
		rows[i].ID = strconv.Itoa(i)
	}
	first := cache.resolve(rows, nil)
	if cache.resolve(rows, nil) != first {
		t.Error("equivalent files rebuilt snapshot")
	}
	rows[0].Stats.Added = 1
	next := cache.resolve(rows, nil)
	if next == first || first.files[0].Stats.Added != 0 || next.files[0].Stats.Added != 1 {
		t.Fatal("host mutation escaped snapshot isolation")
	}
	if &next.keys[0] != &first.keys[0] {
		t.Error("count update rebuilt keys")
	}
}

func TestCountWidthsLargeUpdate(t *testing.T) {
	var widths countWidths
	font := diffviewercore.FontKey{FontSize: 12}
	rows := make([]FileChange, 300)
	for i := range rows {
		rows[i].Stats = diffviewer.DiffCounts{Added: uint64(i), Deleted: uint64(i + 300), Status: diffviewer.StatsComplete}
	}
	calls := 0
	measure := func(s string) float32 {
		calls++
		if s == "+700" {
			return 20
		}
		return 10
	}
	widths.resolve(rows, font, measure)
	calls = 0
	rows[0].Path = "updated.go"
	widths.resolve(rows, font, measure)
	if calls != 0 {
		t.Errorf("metadata update measured %d counts", calls)
	}
	calls = 0
	rows[0].Stats.Added = 700
	if w := widths.resolve(rows, font, measure); w != 20 || calls > 2 {
		t.Errorf("one count update measured %d counts, width %v", calls, w)
	}
	font.FontSize++
	calls = 0
	widths.resolve(rows, font, measure)
	if calls != 600 {
		t.Errorf("font change measured %d counts", calls)
	}
	if w := widths.resolve(rows[1:3], font, measure); w != 10 {
		t.Errorf("stale maximum %v", w)
	}
}

func BenchmarkSnapshotUpdates(b *testing.B) {
	for _, change := range []bool{false, true} {
		b.Run("CountChange="+strconv.FormatBool(change), func(b *testing.B) {
			var cache snapshotCache
			rows := make([]FileChange, 1000)
			for i := range rows {
				rows[i].ID = strconv.Itoa(i)
			}
			cache.resolve(rows, nil)
			b.ReportAllocs()
			for b.Loop() {
				if change {
					rows[0].Stats.Added ^= 1
				}
				cache.resolve(rows, nil)
			}
		})
	}
}

func TestCountWidthsContinuousUpdate(t *testing.T) {
	var widths countWidths
	rows := make([]FileChange, 300)
	for i := range rows {
		rows[i].Stats = diffviewer.DiffCounts{Added: uint64(i), Deleted: uint64(i + 300), Status: diffviewer.StatsComplete}
	}
	calls := 0
	measure := func(string) float32 { calls++; return 10 }
	widths.resolve(rows, diffviewercore.FontKey{}, measure)
	for i := range 1200 {
		rows[0].Stats.Added = uint64(700 + i)
		calls = 0
		widths.resolve(rows, diffviewercore.FontKey{}, measure)
		if calls != 1 {
			t.Fatalf("update %d measured %d counts, want 1", i+1, calls)
		}
	}
}
