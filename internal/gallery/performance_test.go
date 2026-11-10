package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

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

func BenchmarkGalleryModel(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		s := New()
		s.Close()
	}
}
