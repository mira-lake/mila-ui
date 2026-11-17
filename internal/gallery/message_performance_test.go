package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMessageDisclosureDoesNotMountCatalogOrRebuildAtRest(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SpeechBubble-04")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1000, 850)
	tt.Advance(time.Second)
	s.MessageImages.Form.ImageCount = 8
	tt.Frame()
	tt.Advance(time.Second)
	for _, open := range []bool{true, false, true, false} {
		s.MessageImages.Form.Messages[0].Expanded = open
		tt.Frame()
		tt.Advance(time.Second)
		if s.Browser.LastFrameVisiblePreviews != 0 || s.Browser.LastFrameHiddenPreviews != 0 {
			t.Fatal("message disclosure mounted unrelated catalog previews")
		}
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatal("message disclosure kept rebuilding after settling")
		}
	}
}

// BenchmarkMessageDisclosure measures warm full-gallery frames at the same
// viewport and message workload; it is not a browser/device FPS measurement.
func BenchmarkMessageDisclosure(b *testing.B) {
	for _, images := range []int{1, 8} {
		for _, phase := range []string{"collapsed", "transition", "expanded"} {
			b.Run(fmt.Sprintf("images=%d/%s", images, phase), func(b *testing.B) {
				s := New()
				b.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/SpeechBubble-04")
				builds := 0
				tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1000, 850)
				tt.Advance(time.Second)
				s.MessageImages.Form.ImageCount = float64(images)
				tt.Frame()
				tt.Advance(time.Second)
				m := s.MessageImages.Form.Messages[0]
				if phase == "expanded" {
					m.Expanded = true
					tt.Frame()
					tt.Advance(time.Second)
				}
				b.ReportAllocs()
				builds = 0
				b.ResetTimer()
				for i := range b.N {
					if phase == "transition" {
						if i%16 == 0 {
							m.Expanded = i%32 < 16
							tt.Frame()
						}
						tt.Advance(time.Second / 60)
					} else {
						tt.Frame()
					}
				}
				b.StopTimer()
				b.ReportMetric(float64(builds)/float64(b.N), "builds/op")
			})
		}
	}
}
