package annotation_test

import (
	"fmt"
	"strings"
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
			annotation.Reader(st, d, annotation.ReaderOptions{}).Key("reader")
			annotation.Review(st, d, annotation.ReviewOptions{}).Key("review")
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

func makeLargeDiffDocuments(tb testing.TB, nParas int) (v1, v2, v3 *annotation.Document) {
	tb.Helper()
	p1 := make([]annotation.Paragraph, nParas)
	p2 := make([]annotation.Paragraph, nParas)
	p3 := make([]annotation.Paragraph, nParas)
	for i := range nParas {
		var b1, b2 strings.Builder
		for j := range 24 {
			fmt.Fprintf(&b1, "段落%d第%d句记录旧版本审核细则与发布前验证记录以及上线前检查项。", i, j)
			fmt.Fprintf(&b2, "条目%d序号%d改为全新发布排期安排与灰度验收说明并补充回滚预案。", i, j)
		}
		id := fmt.Sprintf("p-%d", i)
		p1[i] = annotation.Paragraph{ID: id, Spans: []ui.Span{{Text: b1.String()}}}
		p2[i] = annotation.Paragraph{ID: id, Spans: []ui.Span{{Text: b2.String()}}}
		p3[i] = annotation.Paragraph{ID: id, Spans: []ui.Span{{Text: b2.String()}}}
	}
	var err error
	if v1, err = annotation.NewDocument("large-diff", "v1", p1); err != nil {
		tb.Fatal(err)
	}
	if v2, err = annotation.NewDocument("large-diff", "v2", p2); err != nil {
		tb.Fatal(err)
	}
	if v3, err = annotation.NewDocument("large-diff", "v3", p3); err != nil {
		tb.Fatal(err)
	}
	return v1, v2, v3
}

func BenchmarkAnnotationLargeRevisionDiff(b *testing.B) {
	v1, v2, v3 := makeLargeDiffDocuments(b, 112)

	b.Run("InitialSwitchFirstFrame", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			b.StopTimer()
			var st annotation.State
			st.Reset(v1)
			docSig := ui.NewSignal(v2)
			tt := ui.NewTester(func() {
				ui.ScrollView().Style(s.Width(680), s.Height(480)).Children(func() {
					annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{})
				})
			}, 720, 520)
			tt.SetLocale("en")
			tt.Frame()
			b.StartTimer()
			if err := tt.Click("Compare changes"); err != nil {
				b.Fatal(err)
			}
			b.StopTimer()
			tt.Close()
			b.StartTimer()
		}
	})

	b.Run("SameTextNextRevision", func(b *testing.B) {
		var st annotation.State
		st.Reset(v1)
		docSig := ui.NewSignal(v2)
		tt := ui.NewTester(func() {
			ui.ScrollView().Style(s.Width(680), s.Height(480)).Children(func() {
				annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{})
			})
		}, 720, 520)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()
		if err := tt.Click("Compare changes"); err != nil {
			b.Fatal(err)
		}
		for range 80 {
			if !tt.FrameRequested() {
				break
			}
			tt.Frame()
		}
		cur := v2
		next := v3
		b.ReportAllocs()
		for b.Loop() {
			docSig.Set(next)
			tt.Frame()
			cur, next = next, cur
		}
	})
}

func BenchmarkAnnotationHighlightClickManySpans(b *testing.B) {
	spans := make([]ui.Span, 2000)
	for i := range spans {
		spans[i] = ui.Span{Text: "a"}
	}
	d, err := annotation.NewDocument("many-spans", "v1", []annotation.Paragraph{
		{ID: "p0", Spans: spans},
	})
	if err != nil {
		b.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("p0", 0, 2000), "Whole paragraph note"); err != nil {
		b.Fatal(err)
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(640)).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true})
		})
	}, 680, 900)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()
	rect, ok := tt.Find(strings.Repeat("a", 2000))
	if !ok {
		b.Fatal("paragraph missing")
	}
	pt := ui.Point{X: rect.X + rect.W - 4, Y: rect.Y + rect.H - 4}
	// Warm up layout cache.
	tt.ClickAt(pt)
	tt.Frame()
	b.ReportAllocs()
	for b.Loop() {
		tt.ClickAt(pt)
		tt.Frame()
	}
}

func BenchmarkAnnotationEmbeddedMultiParagraphResize(b *testing.B) {
	paras := make([]annotation.Paragraph, 64)
	for i := range paras {
		paras[i] = annotation.Paragraph{
			ID:    fmt.Sprintf("p-%d", i),
			Spans: []ui.Span{{Text: fmt.Sprintf("Paragraph %d body text for embedded layout resizing measurement.", i)}},
		}
	}
	d, err := annotation.NewDocument("embedded-resize", "v1", paras)
	if err != nil {
		b.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	if err := st.Select(d, annotation.Range{
		Start: annotation.Position{Paragraph: "p-0", Offset: 0},
		End:   annotation.Position{Paragraph: "p-63", Offset: 20},
	}); err != nil {
		b.Fatal(err)
	}
	colW := ui.NewSignal[float32](520)
	tt := ui.NewTester(func() {
		ui.ScrollView().Style(s.Width(640), s.Height(480)).Children(func() {
			ui.Column().Style(s.Width(colW.Get)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true})
			})
		})
	}, 680, 520)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()
	w1, w2 := float32(520), float32(600)
	b.ReportAllocs()
	for b.Loop() {
		colW.Set(w1)
		tt.Frame()
		w1, w2 = w2, w1
	}
}

// BenchmarkReaderSyncCoverage includes document adoption, paragraph memo
// refresh, layout and paint for a fully annotated 32 KiB paragraph.
func BenchmarkReaderSyncCoverage(b *testing.B) {
	const size = 32 << 10
	for _, count := range []int{1, size} {
		b.Run(fmt.Sprintf("spans=%d", count), func(b *testing.B) {
			spans := make([]ui.Span, count)
			for i := range spans {
				spans[i].Text = strings.Repeat("a", size/count)
			}
			snapshot := func() *annotation.Document {
				doc, err := annotation.NewDocument("doc", "v1", []annotation.Paragraph{{ID: "p", Spans: spans}})
				if err != nil {
					b.Fatal(err)
				}
				return doc
			}
			a, next := snapshot(), snapshot()
			shown := ui.NewSignal(a)
			var st annotation.State
			st.Reset(a)
			for range 64 {
				if _, err := st.Add(selected("p", 0, size), "Full paragraph"); err != nil {
					b.Fatal(err)
				}
			}
			tt := ui.NewTester(func() {
				annotation.Reader(&st, shown.Get, annotation.ReaderOptions{Embedded: true}).Style(s.Width(640))
			}, 680, 900)
			defer tt.Close()
			tt.Frame()
			tt.Frame()
			b.ReportAllocs()
			for b.Loop() {
				shown.Set(next)
				tt.Frame()
				a, next = next, a
			}
		})
	}
}

func BenchmarkAnnotationReaderVersionUpdate512(b *testing.B) {
	d, st, _ := workload(b, 512, 32)
	notes := st.Notes()
	idA, idB := notes[0].ID, notes[1].ID
	tt := ui.NewTester(func() {
		ui.ScrollView().Style(s.Width(680), s.Height(480)).Children(func() {
			annotation.Reader(st, d, annotation.ReaderOptions{})
		})
	}, 720, 520)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		st.LocateNote(idA)
		tt.Frame()
		idA, idB = idB, idA
	}
}

func BenchmarkAnnotationRevisionDiffReviewChurn(b *testing.B) {
	v1, v2, _ := makeLargeDiffDocuments(b, 112)
	var st annotation.State
	st.Reset(v1)
	n1, err := st.Add(selected("p-0", 0, 12), "First note")
	if err != nil {
		b.Fatal(err)
	}
	n2, err := st.Add(selected("p-1", 0, 12), "Second note")
	if err != nil {
		b.Fatal(err)
	}
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.ScrollView().Style(s.Width(420), s.Height(480)).Children(func() {
				annotation.Reader(&st, v2, annotation.ReaderOptions{})
			})
			ui.ScrollView().Style(s.Width(280), s.Height(480)).Children(func() {
				annotation.Review(&st, v2, annotation.ReviewOptions{})
			})
		})
	}, 720, 520)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Compare changes"); err != nil {
		b.Fatal(err)
	}
	for range 120 {
		if !tt.FrameRequested() {
			break
		}
		tt.Frame()
	}
	if tt.FrameRequested() {
		b.Fatal("revision diff did not settle before benchmark loop")
	}
	tailReady := false
	for _, txt := range tt.Texts() {
		if strings.Contains(txt, "段落") && strings.Contains(txt, "111") && strings.Contains(txt, "条目") {
			tailReady = true
			break
		}
	}
	if !tailReady {
		b.Fatal("tail revision diff paragraph was not computed before benchmark loop")
	}
	idA, idB := n1.ID, n2.ID
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		st.LocateNote(idA)
		tt.Frame()
		idA, idB = idB, idA
	}
}
