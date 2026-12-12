package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func BenchmarkNewComponentDetail(b *testing.B) {
	for _, route := range []string{"slider-input", "slider-elastic", "slider-elastic-slim", "menu-scroll", "menu-session", "menubar-submenu", "breadcrumb-dropdown", "tabs-basic", "stepper-icons", "navigation-scroll"} {
		for _, visited := range []bool{false, true} {
			name := route + "/direct"
			if visited {
				name = route + "/after-catalog"
			}
			for _, op := range []string{"idle", "repaint"} {
				b.Run(name+"/"+op, func(b *testing.B) {
					s := New()
					b.Cleanup(s.Close)
					s.ComponentsOnly = true
					if visited {
						s.RestoreBrowserLocation("#components")
					} else {
						s.RestoreBrowserLocation("#components/" + route)
					}
					tt := newGalleryTester(b, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					if visited {
						s.RestoreBrowserLocation("#components/" + route)
						tt.Frame()
					}
					benchmarkGalleryFrames(b, tt, s.Browser.detailBody, op == "repaint")
				})
			}
		}
	}
}
