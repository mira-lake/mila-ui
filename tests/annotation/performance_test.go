package annotation_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func workload(b *testing.B, count int) (*annotation.Document, *annotation.State, annotation.Range) {
	b.Helper()
	paragraphs := make([]annotation.Paragraph, count)
	for i := range paragraphs {
		paragraphs[i] = annotation.Paragraph{ID: fmt.Sprintf("p-%d", i), Spans: []ui.Span{{Text: "Keep the original meaning. "}, {Text: "Add a concrete rollout date for the pilot teams.", Weight: 600}}}
	}
	d, err := annotation.NewDocument("sample", "v1", paragraphs)
	if err != nil {
		b.Fatal(err)
	}
	s := new(annotation.State)
	s.Reset(d)
	for _, p := range paragraphs {
		r := annotation.Range{Start: annotation.Position{Paragraph: p.ID, Offset: 0}, End: annotation.Position{Paragraph: p.ID, Offset: 4}}
		if _, err := s.Add(r, "Keep this passage."); err != nil {
			b.Fatal(err)
		}
	}
	r := annotation.Range{Start: annotation.Position{Paragraph: paragraphs[0].ID, Offset: 5}, End: annotation.Position{Paragraph: paragraphs[0].ID, Offset: 8}}
	return d, s, r
}

func BenchmarkAnnotationCollect(b *testing.B) {
	for _, count := range []int{30, 120} {
		b.Run(fmt.Sprintf("paragraphs%d-notes%d", count, count), func(b *testing.B) {
			d, s, r := workload(b, count)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				b.StopTimer()
				if err := s.Select(d, r); err != nil {
					b.Fatal(err)
				}
				s.Draft = "Use a specific date."
				b.StartTimer()
				note, err := s.Collect()
				if err != nil {
					b.Fatal(err)
				}
				b.StopTimer()
				if !s.Remove(note.ID) {
					b.Fatal("collected note disappeared")
				}
				b.StartTimer()
			}
		})
	}
}

func BenchmarkAnnotationReading(b *testing.B) {
	d, s, _ := workload(b, 30)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(720).Children(func() {
			annotation.Reader(c.Key("reader"), s, d, annotation.ReaderOptions{ReduceMotion: true})
			annotation.Review(c.Key("review"), s, d, annotation.ReviewOptions{ReduceMotion: true})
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
