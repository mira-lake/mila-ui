package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBarSegmentedGalleryFormsAndInteractions(t *testing.T) {
	forms := []struct {
		route string
		code  string
	}{
		{"#components/BarChart-08", "BarChart-08"},
		{"#components/BarChart-09", "BarChart-09"},
	}

	for _, f := range forms {
		t.Run(f.code, func(t *testing.T) {
			for _, width := range []int{390, 1280} {
				s := New()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation(f.route)
				tt := ui.NewTester(s.View, width, 1280)
				if !tt.HasText(f.code) || !tt.HasText("Antigravity") || !tt.HasText("Codex") {
					t.Fatalf("%s missing expected copy at width=%d", f.code, width)
				}
				tt.SetLocale("en")
				tt.Frame()
				if !tt.HasText("Token spend") || !tt.HasText("Other") {
					t.Fatalf("%s missing English copy at width=%d", f.code, width)
				}

				if width == 1280 {
					// Toggle 14D range and verify live total + date labels update.
					mustClick(t, tt, "14D")
					tt.Frame()
					if !tt.HasText("3.56M") {
						t.Fatalf("%s switching to 14D did not update period total: %v", f.code, tt.Texts())
					}
					// Toggle Grok series inactive and confirm total updates cleanly.
					mustClick(t, tt, "Grok")
					tt.Frame()
					if tt.HasText("3.56M") {
						t.Fatalf("%s toggling Grok inactive did not recalculate period total", f.code)
					}
					// Switch back to 7D and re-enable Grok.
					mustClick(t, tt, "Grok")
					mustClick(t, tt, "7D")
					tt.Frame()
					if !tt.HasText("1.93M") {
						t.Fatalf("%s returning to 7D did not restore total: %v", f.code, tt.Texts())
					}
					// Verify orientation checkbox flips live state and copyable source.
					idx := 0
					if f.code == "BarChart-09" {
						idx = 1
					}
					beforeHoriz := s.BarSegmented.Forms[idx].Horizontal
					mustClick(t, tt, "Horizontal bars")
					tt.Frame()
					if s.BarSegmented.Forms[idx].Horizontal == beforeHoriz {
						t.Fatalf("%s orientation checkbox did not toggle Horizontal", f.code)
					}
					src := s.BarSegmented.Forms[idx].source(idx, "en")
					if !strings.Contains(src, "Segmented: true") || !strings.Contains(src, "HideLabel: true") {
						t.Fatalf("%s copyable source missing segmented options:\n%s", f.code, src)
					}
				}
				s.Close()
			}
		})
	}
}
