package gallery

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func BenchmarkNewComponentDetail(b *testing.B) {
	for _, route := range []string{"slider-input", "slider-elastic", "slider-elastic-slim", "menu-scroll", "menu-session", "menubar-submenu", "breadcrumb-dropdown", "tabs-scrollable", "stepper-icons", "navigation-scroll", "session-sidebar"} {
		for _, visited := range []bool{false, true} {
			name := route + "/direct"
			if visited {
				name = route + "/after-catalog"
			}
			b.Run(name, func(b *testing.B) {
				s := New()
				b.Cleanup(s.Close)
				s.ComponentsOnly = true
				if visited {
					s.RestoreBrowserLocation("#components")
				} else {
					s.RestoreBrowserLocation("#components/" + route)
				}
				tt := ui.NewTesterWith(s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				if visited {
					s.RestoreBrowserLocation("#components/" + route)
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
}
