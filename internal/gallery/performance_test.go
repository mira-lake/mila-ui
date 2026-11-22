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
	tt := ui.NewTester(s.View, 1280, 900)
	if s.sidebarForms != nil {
		t.Fatal("text detail initialized unrelated sidebar fixtures")
	}
	s.RestoreBrowserLocation("#components/sidebar-icons")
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

// Software-rendered rebuilds are not browser/GPU frame timings. These probes
// include the actual retained catalog and detail trees at a fixed viewport.
func BenchmarkBrowserRebuild(b *testing.B) {
	for _, scenario := range []string{"catalog", "search", "detail-direct", "detail-after-catalog"} {
		b.Run(scenario, func(b *testing.B) {
			s := New()
			b.Cleanup(s.Close)
			s.ComponentsOnly, s.Page = true, 111
			s.Mode = "catalog"
			if scenario == "search" {
				s.Query = "保持"
			}
			if scenario == "detail-direct" {
				s.Mode = ""
			}
			tt := ui.NewTesterWith(s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if scenario == "detail-after-catalog" {
				s.Mode = ""
				tt.Frame()
			}
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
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
	tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	queries := []string{"input", "input group", "保持", "DatePicker-01"}
	s.Query = queries[0]
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		s.Query = queries[(i+1)%len(queries)]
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
	b.ReportAllocs()
	for range b.N {
		b.StopTimer()
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components")
		b.StartTimer()
		ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		b.StopTimer()
		s.Close()
	}
}

func BenchmarkBrowserCatalogScrollStep(b *testing.B) {
	s := New()
	b.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	for y := float32(0); y <= 40000; y += 600 {
		s.Browser.CatalogScroll.Y = y
		tt.Frame()
	}
	tt.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		s.Browser.CatalogScroll.Y = float32((i * 240) % 36000)
		tt.Frame()
	}
}
