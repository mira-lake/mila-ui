package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestGalleryDefersSidebarExamples(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ExpandableText-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	if s.sidebarForms != nil {
		t.Fatal("text detail initialized unrelated sidebar fixtures")
	}
	s.RestoreBrowserLocation("#components/Sidebar-02")
	tt.Frame()
	fixtures := s.sidebarForms
	if fixtures == nil || fixtures.Forms[1].Selected != "buttons" {
		t.Fatal("sidebar detail failed to initialize its fixtures")
	}
	s.RestoreBrowserLocation("#components/ExpandableText-01")
	tt.Frame()
	if s.sidebarForms != fixtures {
		t.Fatal("navigation discarded retained sidebar fixtures")
	}
}

// Separate idle host calls from explicitly requested software repaints.
func benchmarkGalleryFrames(b *testing.B, tt *ui.Tester, target ui.Element, repaint bool) {
	b.Helper()
	if !target.Valid() {
		b.Fatal("missing browser surface")
	}
	tt.Advance(time.Second)
	before := tt.Stats()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if repaint {
			target.Repaint()
		}
		tt.Frame()
	}
	b.StopTimer()
	after := tt.Stats()
	want := 0
	if repaint {
		want = b.N
	}
	if after.Frames-before.Frames != want || before.Made != after.Made {
		b.Fatalf("want %d frames without remounts, got %d frames, %d new nodes", want, after.Frames-before.Frames, after.Made-before.Made)
	}
}

func BenchmarkBrowserFrames(b *testing.B) {
	for _, scenario := range []string{"catalog", "search", "detail-direct", "detail-after-catalog"} {
		for _, op := range []string{"idle", "repaint"} {
			b.Run(scenario+"/"+op, func(b *testing.B) {
				s := New()
				b.Cleanup(s.Close)
				s.ComponentsOnly, s.Code = true, "TextArea-01"
				s.Mode = "catalog"
				if scenario == "search" {
					s.Query = "保持"
				}
				if scenario == "detail-direct" {
					s.Mode = ""
				}
				tt := newGalleryTester(b, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				if scenario == "detail-after-catalog" {
					s.Mode = ""
					s.routeChanged()
					tt.Frame()
				}
				target := s.Browser.catalogViewport
				if s.Mode == "" {
					target = s.Browser.detailBody
				}
				benchmarkGalleryFrames(b, tt, target, op == "repaint")
			})
		}
	}
}

func BenchmarkCatalogSearch(b *testing.B) {
	for _, query := range []string{"", "保持", "INPUT", "no-such-component"} {
		b.Run("query="+query, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				SearchCatalog(query, "")
			}
		})
	}
}

func BenchmarkBrowserCatalogQueryChange(b *testing.B) {
	s := New()
	b.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := newGalleryTester(b, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	queries := []string{"input", "input group", "保持", "DatePicker-01"}
	s.Query = queries[0]
	s.routeChanged()
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		s.Query = queries[(i+1)%len(queries)]
		s.routeChanged()
		tt.Frame()
	}
}

func BenchmarkGalleryModel(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		s := New()
		s.Close()
	}
}

func BenchmarkBrowserCatalogColdFirstFrame(b *testing.B) {
	ui.TakeTurn(b)
	b.ReportAllocs()
	for range b.N {
		b.StopTimer()
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components")
		b.StartTimer()
		tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		b.StopTimer()
		closeGalleryTester(b, tt)
		s.Close()
	}
}

func BenchmarkBrowserCatalogScrollStep(b *testing.B) {
	s := New()
	b.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := newGalleryTester(b, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	for y := float32(0); y <= 40000; y += 600 {
		s.Browser.CatalogScroll.ScrollTo(0, y)
		tt.Frame()
	}
	tt.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		s.Browser.CatalogScroll.ScrollTo(0, float32((i*240)%36000))
		tt.Frame()
	}
}
