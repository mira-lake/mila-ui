package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestShellLayoutGalleryRoute(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ShellLayout-01")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		s.View(c)
	}, 1440, 900)
	if got := s.BrowserLocation(); got != "#components/ShellLayout-01" {
		t.Fatalf("unexpected form route %q", got)
	}
	rail, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok || rail.Offscreen {
		t.Fatal("wide form has no visible native divider")
	}
	x, y := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
	tt.Press(x, y)
	tt.Move(x+20, y)
	if got := s.Layouts.Code.Navigation; got != 240 {
		t.Fatalf("wide form drag set A2 width to %v, want 240", got)
	}
	tt.SetSize(390, 900)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok {
		t.Fatal("compact form exposed a native divider")
	}
	tt.SetSize(1440, 900)
	tt.Frame()
	tt.Release(x+40, y)
	if got := s.Layouts.Code.Navigation; got != 240 {
		t.Fatalf("wide form resumed the old drag after restoring wide mode: A2=%v", got)
	}

	tt.SetSize(390, 900)
	tt.Frame()
	mustClick(t, tt, layoutCopy("zh-Hans", "ToggleA"))
	mustClick(t, tt, "02")
	if s.Layouts.Code.ToolID != 1 {
		t.Fatal("compact C2 did not select the second tool")
	}
	mustClick(t, tt, layoutCopy("zh-Hans", "ToggleCards"))
	if _, ok := tt.Find("B2"); !ok {
		t.Fatal("compact cards action did not reveal B2")
	}
	tt.Advance(time.Second)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatalf("settled shell form rebuilt: %d -> %d, pending=%v", before, builds, tt.FramePending())
	}
}

func TestShellGalleryCapturedRailPresentation(t *testing.T) {
	for _, toolRail := range []bool{false, true} {
		for _, compact := range []bool{false, true} {
			t.Run(fmt.Sprintf("tool=%v/compact=%v", toolRail, compact), func(t *testing.T) {
				d := newLayoutFamily().Code
				width := float32(1400)
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					renderCodeLayout(c, &d, width)
				}, 1400, 600)
				x, delta := float32(52+220), float32(20)
				if toolRail {
					x, delta = 1400-320, -20
				}
				tt.Press(x, 300)
				tt.Move(x+delta, 300)
				want := [2]float32{240, 320}
				if toolRail {
					want = [2]float32{220, 340}
				}
				if got := [2]float32{d.Navigation, d.Tool}; got != want {
					t.Fatalf("actual caller native drag: %v, want %v", got, want)
				}
				if compact {
					width = 390
					tt.SetSize(390, 600)
				} else {
					d.NavigationClosed, d.ToolClosed = !toolRail, toolRail
				}
				tt.Frame()
				tt.Move(x+2*delta, 300)
				tt.Release(x+2*delta, 300)
				if got := [2]float32{d.Navigation, d.Tool}; got != want {
					t.Fatalf("actual caller hidden drag overwrote preferences: %v, want %v", got, want)
				}
				if err := tt.Click("02"); err != nil {
					t.Fatal(err)
				}
				width = 1400
				d.NavigationClosed, d.ToolClosed = false, false
				tt.SetSize(1400, 600)
				tt.Frame()
				if got := [2]float32{d.Navigation, d.Tool}; got != want {
					t.Fatalf("tool choice/restore overwrote preferences: %v, want %v", got, want)
				}
			})
		}
	}
}
