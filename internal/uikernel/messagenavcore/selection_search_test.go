package messagenavcore

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestChooseCursorUsesDisplayedPosition(t *testing.T) {
	entries := testEntries{{ID: "a", Label: "other"}, {ID: "b", Label: "Hit"}}
	var s State
	s.Directory.Apply(&entries, "hit", true, false)
	entries[0].Label = "Hit"
	if id, ok := s.ChooseCursor(&s.Directory, &entries, "hit", true, false, false); !ok || id != "b" || s.Cursor != 0 {
		t.Fatalf("selected %q at %d, want displayed b at 0", id, s.Cursor)
	}
	entries[1].Label = "other"
	if _, ok := s.ChooseCursor(&s.Directory, &entries, "hit", true, false, false); ok {
		t.Fatal("selected stale match")
	}
}

func TestDenseExcerptAllocations(t *testing.T) {
	text := strings.Repeat("A", 64<<10)
	var scratch TextScratch
	allocs := testing.AllocsPerRun(3, func() {
		_, spans := ExcerptHighlightSpansFit(text, "a", &scratch, nil)
		if len(spans) != len(text) || !spans[len(spans)-1].Matched {
			t.Fatal("lost adjacent matches")
		}
	})
	if allocs > 5 {
		t.Fatalf("dense excerpt allocated %.0f times", allocs)
	}
}

func TestRowTextWithoutMetadata(t *testing.T) {
	if got := RowLabel("", "Zebra"); got != "Zebra" {
		t.Errorf("label = %q", got)
	}
	if got := RowDescription("", "", "Reverted", true); got != "Reverted" {
		t.Errorf("description = %q", got)
	}
	if got := RowDescription("Turn 1", "", "", false); got != "Turn 1" {
		t.Errorf("description = %q", got)
	}
}

func TestCenterAfterEntriesArrive(t *testing.T) {
	var s State
	s.BeginDirectoryMount(true)
	entries := testEntries{}
	s.Inspect(&entries, "c")
	entries = append(entries, Entry{ID: "c"})
	if _, cmd := s.Inspect(&entries, "c"); cmd != ScrollCenter {
		t.Fatalf("first reveal = %v", cmd)
	}
	if _, cmd := s.Inspect(&entries, "c"); cmd != scrollNone {
		t.Fatalf("repeated reveal = %v", cmd)
	}
}

func TestDirectoryFoldedRetention(t *testing.T) {
	entries := testEntries{{ID: "a", Label: "A", Round: 1}, {ID: "b", Kind: KindChapter, Detail: strings.Repeat("X", 10<<10) + "İ", Meta: "Meta"}}
	var p DirectoryProjection
	p.Apply(&entries, "i\nmeta", true, false)
	if p.EntryCount() != 1 || p.EntryAt(0).ID != "b" {
		t.Fatal("lost multiline Unicode hit")
	}
	if p.source.folded != nil && p.source.folded[1] != "" {
		t.Error("retained oversized detail")
	}
	p.Apply(&entries, "x", true, true)
	if p.source.folded != nil && p.source.folded[0] != "" {
		t.Error("retained hidden turn")
	}
	p.Apply(&entries, "#1", true, false)
	if p.source.folded != nil {
		t.Error("retained text in numeric mode")
	}
}

func TestRailGeometryBounds(t *testing.T) {
	for _, pair := range [][2]float32{{float32(math.NaN()), 12}, {100, float32(math.Inf(1))}, {100, math.SmallestNonzeroFloat32}} {
		if v := FitRailHeight(pair[0], 100, pair[1]); !(v >= 0 && v <= 100) {
			t.Errorf("height = %v for %v", v, pair)
		}
	}
	x, y, w, h := ActiveMarkerRect(0, 0, 1, 1, true)
	if x < 0 || y < 0 || x+w > 1 || y+h > 1 {
		t.Errorf("marker escaped row: %v", []float32{x, y, w, h})
	}
	x, y, w, h = TickDrawRect(math.MaxFloat32, math.MaxFloat32, math.MaxFloat32, math.MaxFloat32, 4, 4, -1, 8, true)
	if math.IsInf(float64(x), 0) || math.IsInf(float64(y), 0) || h < 0 || w < 0 {
		t.Errorf("invalid tick: %v", []float32{x, y, w, h})
	}
}

type staleCatalog struct{ *testEntries }

func (s staleCatalog) DisplayEntry(string) (int, Entry) { return 0, Entry{ID: "other"} }

func TestInspectRejectsStaleLookup(t *testing.T) {
	var s State
	entries := testEntries{{ID: "other"}}
	if i, _ := s.Inspect(staleCatalog{&entries}, "gone"); i != -1 {
		t.Fatalf("revealed stale row %d", i)
	}
}

func TestInspectionSurvivesMissingRow(t *testing.T) {
	var s State
	entries := testEntries{{ID: "a"}, {ID: "b"}}
	s.SelectMatchingByID(&entries, "b", "", false, false, false)
	entries = entries[:1]
	s.Inspect(&entries, "a")
	if s.Cursor != -1 {
		t.Fatalf("missing inspected row = %d", s.Cursor)
	}
	entries = entries[:2]
	s.Inspect(&entries, "a")
	if s.Cursor != 1 {
		t.Fatalf("restored row = %d", s.Cursor)
	}
}

func TestExactRoundAndExcerptText(t *testing.T) {
	e := Entry{Round: 42, Label: "Heading", Detail: "body 42"}
	if !MatchesEntry(e, "42", true, false, false) || SourceText(e.Label, e.Detail, "42") != e.Detail {
		t.Fatal("round or detail selection changed")
	}
}

func TestSearchUsesSimpleLowercase(t *testing.T) {
	for _, label := range []string{"Σ", "σ", "ς"} {
		want := strings.ToLower(label) == "σ"
		if MatchesEntry(Entry{Label: label}, "σ", false, false, false) != want || HighlightSpans(label, "Σ", nil)[0].Matched != want {
			t.Errorf("inconsistent lowercase for %q", label)
		}
	}
}

func TestDirectoryFoldedRetentionBudget(t *testing.T) {
	entries := make(testEntries, 1024)
	for i := range entries {
		entries[i] = Entry{ID: strconv.Itoa(i), Label: "Label", Detail: strings.Repeat("A", 5000)}
	}
	entries[len(entries)-1].Detail += " Z"
	var p DirectoryProjection
	p.Apply(&entries, "z", false, false)
	if p.EntryCount() != 1 || p.EntryAt(0).ID != "1023" {
		t.Fatal("miss beyond cache budget")
	}
	total := 0
	for _, s := range p.source.folded {
		total += len(s)
	}
	if total > 4<<20 {
		t.Fatalf("retained %d bytes", total)
	}
	entries[len(entries)-1].Detail = "other"
	p.Apply(&entries, "z", false, false)
	if p.EntryCount() != 0 {
		t.Fatal("stale hit beyond cache budget")
	}
}

func BenchmarkChooseLastMatch(b *testing.B) {
	entries := make(testEntries, 10000)
	for i := range entries {
		entries[i] = Entry{ID: strconv.Itoa(i), Detail: strings.Repeat("X", 1024)}
	}
	entries[len(entries)-1].Label = "Needle"
	var s State
	s.Directory.Apply(&entries, "needle", true, false)
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := s.ChooseCursor(&s.Directory, &entries, "needle", true, false, false); !ok {
			b.Fatal("miss")
		}
	}
}

func BenchmarkDenseExcerpt(b *testing.B) {
	for _, size := range []int{64, 256} {
		b.Run(strconv.Itoa(size)+"KiB", func(b *testing.B) {
			text := strings.Repeat("a", size<<10)
			var scratch TextScratch
			b.ReportAllocs()
			for b.Loop() {
				ExcerptHighlightSpansFit(text, "a", &scratch, func(bool, string, string, bool) bool { return true })
			}
		})
	}
}
