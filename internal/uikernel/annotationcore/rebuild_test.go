package annotationcore

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func formattedDoc(t testing.TB, size, spans int) *Document {
	t.Helper()
	parts := make([]SpanSpec, spans)
	for i := range parts {
		parts[i].Text = strings.Repeat("a", size/spans)
	}
	d, err := NewDocument("doc", "v1", []ParagraphSpec{{ID: "p", Spans: parts}})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func addRange(t testing.TB, s *State, p string, start, end int) uint64 {
	t.Helper()
	n, err := s.Add(Range{Position{p, start}, Position{p, end}}, "note")
	if err != nil {
		t.Fatal(err)
	}
	return n.ID
}

func TestSharedCoverageAcrossStyles(t *testing.T) {
	var s State
	s.Reset(formattedDoc(t, 8, 8))
	addRange(t, &s, "p", 0, 8)
	addRange(t, &s, "p", 0, 4)
	addRange(t, &s, "p", 4, 8)
	runs := s.ParagraphRunsFor(s.document, 0)
	for i, r := range runs {
		if len(r.Notes) != 2 || cap(r.Notes) != 2 || &r.Notes[0] != &runs[i/4*4].Notes[0] {
			t.Fatalf("run %d does not share bounded coverage", i)
		}
	}
	if runs[3].Notes[0] == runs[4].Notes[0] {
		t.Fatal("missed simultaneous start and end")
	}
}

func TestDocumentBufferLifetime(t *testing.T) {
	var s State
	large, small := formattedDoc(t, 4096, 4096), formattedDoc(t, 4096, 1)
	s.Reset(large)
	if err := s.Select(large, Range{Position{"p", 1}, Position{"p", 3}}); err != nil {
		t.Fatal(err)
	}
	s.SyncDocument(small)
	if cap(s.runs[0].base) >= 4096 || cap(s.runs[0].draft) >= 4096 {
		t.Error("format change retained large run buffers")
	}
	s.Reset(large)
	s.Reset(small)
	if cap(s.runs[0].base) >= 4096 {
		t.Error("reset retained large run buffer")
	}
	addRange(t, &s, "p", 0, 1)
	s.Reset(nil)
	if cap(s.activeScratch)+cap(s.endScratch)+cap(s.coverScratch)+cap(s.mergeScratch)+cap(s.pointScratch) != 0 {
		t.Error("unbound state retained scratch")
	}
}

func TestNoteEditSkipsUnrelatedRuns(t *testing.T) {
	d, err := NewDocument("doc", "v1", sampleSpecs())
	if err != nil {
		t.Fatal(err)
	}
	var s State
	s.Reset(d)
	last := addRange(t, &s, "second", 0, 2)
	saved := s.ParagraphRunsFor(d, 2)[0].Notes
	check := func(index int) {
		if &s.ParagraphRunsFor(d, 2)[0].Notes[0] != &saved[0] {
			t.Error("unrelated coverage rebuilt")
		}
		if got := s.ParagraphMarkers(2); len(got) != 1 || got[0] != index || s.NoteRecords()[index].ID != last {
			t.Fatalf("stale marker %v", got)
		}
	}
	first := addRange(t, &s, "first", 0, 1)
	check(1)
	s.Remove(first)
	check(0)
}

func TestPickNoteClickAllocations(t *testing.T) {
	var s State
	s.Reset(formattedDoc(t, 64, 1))
	for i := range 64 {
		addRange(t, &s, "p", i, i+1)
	}
	if n := testing.AllocsPerRun(100, func() {
		if s.PickNoteClick([]uint64{1, 2}) != 1 {
			t.Fatal("wrong note")
		}
	}); n != 0 {
		t.Errorf("click allocated %v times", n)
	}
}

func BenchmarkSyncCoverage(b *testing.B) {
	const size = 32 << 10
	for _, nested := range []bool{false, true} {
		for _, spans := range []int{1, size} {
			b.Run(fmt.Sprintf("nested=%t/spans=%d", nested, spans), func(b *testing.B) {
				var s State
				s.Reset(formattedDoc(b, size, 1))
				for i := range 64 {
					offset := 0
					if nested {
						offset = i
					}
					addRange(b, &s, "p", offset, size-offset)
				}
				a, c := formattedDoc(b, size, spans), formattedDoc(b, size, spans)
				var before, after runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&before)
				s.SyncDocument(a)
				runtime.GC()
				runtime.ReadMemStats(&after)
				b.ReportAllocs()
				for b.Loop() {
					if !s.SyncDocument(c) {
						b.Fatal("sync failed")
					}
					a, c = c, a
				}
				b.ReportMetric(float64(int64(after.HeapAlloc)-int64(before.HeapAlloc)), "live-B")
			})
		}
	}
}

func BenchmarkImportNotes(b *testing.B) {
	specs := make([]ParagraphSpec, MaxParagraphs)
	for i := range specs {
		specs[i] = ParagraphSpec{ID: fmt.Sprint(i), Spans: []SpanSpec{{Text: "a"}}}
	}
	specs[0].Spans[0].Text = strings.Repeat("a", 1000)
	d, err := NewDocument("doc", "v1", specs)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		var s State
		s.Reset(d)
		for i := range 1000 {
			addRange(b, &s, "0", i, i+1)
		}
	}
}

func BenchmarkPickSingleNote(b *testing.B) {
	var s State
	s.Reset(formattedDoc(b, 1000, 1))
	for i := range 1000 {
		addRange(b, &s, "p", i, i+1)
	}
	for b.Loop() {
		s.PickNoteClick([]uint64{999})
	}
}

func TestLocalEditPreservesCrossingCoverageAndDraft(t *testing.T) {
	d, err := NewDocument("doc", "v1", sampleSpecs())
	if err != nil {
		t.Fatal(err)
	}
	var s State
	s.Reset(d)
	outer, err := s.Add(Range{Position{"first", 2}, Position{"second", 5}}, "outer")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Select(d, Range{Position{"second", 0}, Position{"second", 1}}); err != nil {
		t.Fatal(err)
	}
	inner := addRange(t, &s, "second", 0, 3)
	run := s.ParagraphRunsFor(d, 2)[0]
	if !run.Draft || len(run.Notes) != 2 || run.Notes[0] != inner || run.Notes[1] != outer.ID {
		t.Fatalf("local insertion lost coverage or draft: %+v", run)
	}
	s.Remove(inner)
	run = s.ParagraphRunsFor(d, 2)[0]
	if !run.Draft || len(run.Notes) != 1 || run.Notes[0] != outer.ID {
		t.Fatalf("local removal lost coverage or draft: %+v", run)
	}
	if _, err := s.Collect("draft"); err != nil {
		t.Fatal(err)
	}
	if s.ParagraphRunsFor(d, 2)[0].Draft {
		t.Fatal("collect retained draft")
	}
}
