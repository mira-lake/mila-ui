package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
