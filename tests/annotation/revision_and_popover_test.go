package annotation_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRevisionDiffUpdatesAcrossSubsequentRevisions(t *testing.T) {
	makeDoc := func(rev, text string) *annotation.Document {
		d, err := annotation.NewDocument("doc1", rev, []annotation.Paragraph{
			{ID: "p1", Spans: []ui.Span{{Text: text}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	docA := makeDoc("v1", "alpha baseline text")
	docB := makeDoc("v2", "alpha BETA_V2 text")
	docC := makeDoc("v3", "alpha GAMMA_V3 text")

	var st annotation.State
	st.Reset(docA)
	docSig := ui.NewSignal(docB)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{})
		})
	}, testkit.WithSize(640, 400), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Compare changes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	docSig.Set(docC)
	tt.Frame()
	textsV3 := strings.Join(tt.Texts(), " | ")
	if !strings.Contains(textsV3, "GAMMA_V3") || strings.Contains(textsV3, "BETA_V2") {
		t.Fatalf("revision diff stayed stale after v3 update: %s", textsV3)
	}
}

func TestAnnotationNoteExpandScalesWithoutRebuildingAllParagraphs(t *testing.T) {
	paras := make([]annotation.Paragraph, 120)
	for i := range paras {
		paras[i] = annotation.Paragraph{
			ID:    fmt.Sprintf("p%d", i),
			Spans: []ui.Span{{Text: fmt.Sprintf("Paragraph %d has enough text to allow quoting and expansion cleanly.", i)}},
		}
	}
	d, err := annotation.NewDocument("doc-perf", "v1", paras)
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	for i := range 24 {
		if _, err := st.Add(annotation.Range{
			Start: annotation.Position{Paragraph: fmt.Sprintf("p%d", i), Offset: 0},
			End:   annotation.Position{Paragraph: fmt.Sprintf("p%d", i), Offset: 20},
		}, fmt.Sprintf("Note %d", i)); err != nil {
			t.Fatal(err)
		}
	}
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{})
			})
			ui.ScrollView().Style(s.Width(320), s.Height(s.Fill)).Children(func() {
				annotation.Review(&st, d, annotation.ReviewOptions{})
			})
		})
	}, testkit.WithSize(960, 600), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	firstID := st.Notes()[0].ID
	allocs := testing.AllocsPerRun(6, func() {
		st.LocateNote(firstID)
		tt.Frame()
		st.LocateSource(firstID)
		tt.Frame()
	})
	t.Logf("locate cycle allocs on 120 paragraphs / 24 notes = %g", allocs)
	if allocs > 600 {
		t.Fatalf("locating a note rebuilt too much state across 120 paragraphs: allocs=%g", allocs)
	}
}

func TestAnnotationIncrementalAddRetainsLinearHeap(t *testing.T) {
	const nParas = 450
	makeDoc := func() *annotation.Document {
		paras := make([]annotation.Paragraph, nParas)
		for i := range paras {
			paras[i] = annotation.Paragraph{
				ID:    fmt.Sprintf("p%d", i),
				Spans: []ui.Span{{Text: fmt.Sprintf("Paragraph %d text for incremental note retention.", i)}},
			}
		}
		d, err := annotation.NewDocument("doc-mem", "v1", paras)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	measureHeap := func(t *testing.T, incremental bool) uint64 {
		t.Helper()
		d := makeDoc()
		var st annotation.State
		st.Reset(d)
		addNote := func(i, start, end int) {
			if _, err := st.Add(annotation.Range{
				Start: annotation.Position{Paragraph: fmt.Sprintf("p%d", i), Offset: start},
				End:   annotation.Position{Paragraph: fmt.Sprintf("p%d", i), Offset: end},
			}, "note"); err != nil {
				t.Fatal(err)
			}
		}
		if !incremental {
			for i := range nParas {
				addNote(i, 0, 10)
				addNote(i, 12, 22)
			}
		}
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{})
			})
		}, testkit.WithSize(640, 480), testkit.WithMode(theme.AppearanceLight))
		tt.Frame()
		if incremental {
			for i := range nParas {
				addNote(i, 0, 10)
			}
			tt.Frame()
			for i := range nParas {
				addNote(i, 12, 22)
				tt.Frame()
			}
		}
		runtime.GC()
		runtime.GC()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		runtime.KeepAlive(tt)
		runtime.KeepAlive(&st)
		return ms.HeapAlloc
	}

	var batchHeap, incHeap uint64
	// Each subtest closes its own testkit window via t.Cleanup before the next runs.
	t.Run("warmup", func(t *testing.T) { _ = measureHeap(t, false) })
	t.Run("batch", func(t *testing.T) { batchHeap = measureHeap(t, false) })
	t.Run("incremental", func(t *testing.T) { incHeap = measureHeap(t, true) })

	delta := int64(incHeap) - int64(batchHeap)
	t.Logf("retained HeapAlloc on %d paragraphs (900 notes): batch=%d KB incremental=%d KB delta=%d KB",
		nParas, batchHeap/1024, incHeap/1024, delta/1024)
	if delta > 1500*1024 {
		t.Fatalf("incremental per-paragraph Add retained quadratic backing slices: batch=%d KB incremental=%d KB delta=%d KB",
			batchHeap/1024, incHeap/1024, delta/1024)
	}
}
