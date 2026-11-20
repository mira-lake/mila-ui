package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The ordinary fixture has two projects and eight conversations, five visible.
func BenchmarkProjectNavigation(b *testing.B) {
	for _, host := range []bool{false, true} {
		name := "control"
		if host {
			name = "detail"
		}
		b.Run(name, func(b *testing.B) {
			d := newSidebarForm(projectNavigationFormIndex)
			s := New()
			b.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/project-session-navigation")
			view := func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				renderSidebarForm(c, projectNavigationFormIndex, &d, false)
			}
			w, h := 352, 540
			if host {
				view = s.View
				w, h = 1280, 900
			}
			tt := ui.NewTesterWith(view, w, h, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

// Paint-driven running marks may repaint, but must not rebuild the host.
func TestProjectNavigationIdleBuilds(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/project-session-navigation")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 900)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before {
		t.Fatalf("running marks rebuilt host: %d -> %d", before, builds)
	}
	t.Logf("visible running marks: %d additional builds over 2s", builds-before)
	d := &s.sidebarExamples().Forms[projectNavigationFormIndex]
	for id, o := range d.Observations {
		o.ReduceMotion = true
		d.Observations[id] = o
	}
	tt.Frame()
	for _, label := range []string{"studio-app", "studio-app", galleryText("zh-Hans", "projectNavigationmore", map[string]any{"count": 2}), projectNavigationText("zh-Hans", "less")} {
		start := builds
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Advance(350 * time.Millisecond)
		if tt.FramePending() {
			t.Fatalf("%s did not settle", label)
		}
		t.Logf("%s: %d builds through 350ms transition", label, builds-start)
	}
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("finite transition kept building")
	}
	s.RestoreBrowserLocation("#components/" + holdMenuID)
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before {
		t.Fatal("hidden navigation rebuilt host")
	}
}
