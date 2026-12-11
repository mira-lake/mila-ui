package annotation_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func workload(b *testing.B, count, noteCount int) (*annotation.Document, *annotation.State, annotation.Range) {
	b.Helper()
	paragraphs := make([]annotation.Paragraph, count)
	for i := range paragraphs {
		paragraphs[i] = annotation.Paragraph{ID: fmt.Sprintf("p-%d", i), Spans: []ui.Span{{Text: "Keep the original meaning. "}, {Text: "Add a concrete rollout date for the pilot teams.", Style: s.FontWeight(600)}}}
	}
	d, err := annotation.NewDocument("sample", "v1", paragraphs)
	if err != nil {
		b.Fatal(err)
	}
	st := new(annotation.State)
	st.Reset(d)
	for i := range noteCount {
		p := paragraphs[i*count/noteCount]
		if _, err := st.Add(selected(p.ID, 0, 4), "Keep this passage."); err != nil {
			b.Fatal(err)
		}
	}
	return d, st, selected(paragraphs[0].ID, 5, 8)
}

func BenchmarkAnnotationCollect(b *testing.B) {
	for _, count := range []int{30, 120} {
		b.Run(fmt.Sprintf("paragraphs%d-notes%d", count, count), func(b *testing.B) {
			d, st, r := workload(b, count, count)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				b.StopTimer()
				if err := st.Select(d, r); err != nil {
					b.Fatal(err)
				}
				st.SetDraft("Use a specific date.")
				b.StartTimer()
				note, err := st.Collect()
				if err != nil {
					b.Fatal(err)
				}
				b.StopTimer()
				if !st.Remove(note.ID) {
					b.Fatal("collected note disappeared")
				}
				b.StartTimer()
			}
		})
	}
}

func BenchmarkAnnotationReading(b *testing.B) {
	d, st, _ := workload(b, 30, 30)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(720)).Children(func() {
			annotation.Reader(st, d, annotation.ReaderOptions{ReduceMotion: true}).Key("reader")
			annotation.Review(st, d, annotation.ReviewOptions{ReduceMotion: true}).Key("review")
		})
	}, 760, 960)
	tt.SetLocale("en")
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func BenchmarkAnnotationSelection(b *testing.B) {
	for _, count := range []int{32, 512} {
		notes := count / 4
		b.Run(fmt.Sprintf("paragraphs%d-notes%d", count, notes), func(b *testing.B) {
			d, st, first := workload(b, count, notes)
			cross := first
			cross.End.Paragraph = "p-2"
			for _, move := range []struct {
				name string
				a, b annotation.Range
			}{
				{"WithinParagraph", first, selected("p-0", 1, 6)},
				{"AcrossParagraphs", cross, annotation.Range{Start: first.Start, End: annotation.Position{Paragraph: "p-2", Offset: 12}}},
				{"DistantParagraphs", first, selected(fmt.Sprintf("p-%d", count-1), 1, 6)},
			} {
				b.Run(move.name, func(b *testing.B) {
					st.Cancel()
					r, next := move.a, move.b
					b.ReportAllocs()
					for b.Loop() {
						if err := st.Select(d, r); err != nil {
							b.Fatal(err)
						}
						r, next = next, r
					}
				})
			}
			b.Run("SelectCancel", func(b *testing.B) {
				st.Cancel()
				b.ReportAllocs()
				for b.Loop() {
					if err := st.Select(d, first); err != nil {
						b.Fatal(err)
					}
					st.Cancel()
				}
			})
			b.Run("CancelIdle", func(b *testing.B) {
				st.Cancel()
				b.ReportAllocs()
				for b.Loop() {
					st.Cancel()
				}
			})
		})
	}
}
