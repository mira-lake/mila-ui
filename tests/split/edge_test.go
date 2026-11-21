package split_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDividerRetiresCaptureWhenOwnerChanges(t *testing.T) {
	for _, layout := range []string{"split", "workbench", "shell"} {
		for _, change := range []string{"window", "hidden", "disabled", "late-disabled", "binding"} {
			t.Run(layout+"/"+change, func(t *testing.T) {
				var hidden, disabled bool
				scale := float32(1)
				original, replacement, tool := float32(200), float32(250), float32(300)
				value := &original
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					host := ui.Box(c).Fill().Hidden(hidden).Disabled(disabled && change == "disabled").
						TransformOrigin(0, 0).Scale(scale, 1)
					host.Children(func() {
						switch layout {
						case "split":
							split.SplitLayout(c, split.SplitOptions{Width: 900, SideWidth: value, Reset: 200}, nil, nil).FillHeight()
						case "workbench":
							split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{Width: 900, NavigationWidth: value, ToolWidth: &tool}, nil, nil, nil).FillHeight()
						case "shell":
							split.ShellLayout(c, split.ShellLayoutOptions{Width: 900, NavigationWidth: value, ToolWidth: &tool}, split.ShellLayoutSlots{}).FillHeight()
						}
					})
					if change == "late-disabled" {
						host.Disabled(disabled)
					}
				}, 900, 400)
				rail, ok := tt.AccessByRole(ui.RoleSplitter, "")
				if !ok {
					t.Fatal("divider missing")
				}
				x, y := rail.Bounds.X+.5, rail.Bounds.Y+rail.Bounds.H/2
				tt.Press(x, y)
				tt.Move(x+15, y)
				saved := original
				if saved == 200 {
					t.Fatal("pointer did not capture the divider")
				}
				switch change {
				case "window":
					tt.SetWindowHidden(true)
					tt.SetWindowHidden(false)
				case "hidden":
					hidden = true
					tt.Frame()
					tt.Move(x+30, y)
					hidden = false
					tt.Frame()
				case "disabled", "late-disabled":
					disabled = true
					tt.Frame()
					disabled = false
					tt.Frame()
				case "binding":
					value = &replacement
					tt.Frame()
				}
				tt.Move(x+45, y)
				tt.Release(x+55, y)
				if original != saved || replacement != 250 || tool != 300 {
					t.Fatalf("retired press edited widths: original=%v (want %v), replacement=%v, tool=%v", original, saved, replacement, tool)
				}
				tt.Advance(time.Second)
				scale = .75
				tt.Frame()
				rail, ok = tt.AccessByRole(ui.RoleSplitter, "")
				if !ok {
					t.Fatal("divider did not return")
				}
				x, y = rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
				delta := float32(20)
				if layout == "split" {
					delta = -delta
				}
				want := *value + delta
				tt.Press(x, y)
				tt.Move(x+15, y)
				tt.Release(x+15, -10)
				tt.Move(x+30, y)
				if math.Abs(float64(*value-want)) > .01 {
					t.Fatalf("scaled fresh drag and outside release: width=%v, want %v", *value, want)
				}
			})
		}
	}
}

func TestSplitExtremeCompressionStaysInBounds(t *testing.T) {
	for _, layout := range []string{"split", "workbench", "shell"} {
		t.Run(layout, func(t *testing.T) {
			width, navigation, tool := float32(900), float32(200), float32(300)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				pane := func(name string) func() {
					return func() { ui.Box(c).Fill().Label(name) }
				}
				switch layout {
				case "split":
					split.SplitLayout(c, split.SplitOptions{Width: width, SideWidth: &navigation}, pane("B"), pane("A")).FillHeight()
				case "workbench":
					split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{Width: width, NavigationWidth: &navigation, ToolWidth: &tool}, pane("A"), pane("B"), pane("C")).FillHeight()
				case "shell":
					split.ShellLayout(c, split.ShellLayoutOptions{Width: width, NavigationWidth: &navigation, ToolWidth: &tool}, split.ShellLayoutSlots{
						Navigation: pane("A"), Conversation: pane("B"), Tool: pane("C"),
					}).FillHeight()
				}
			}, 900, 400)
			for _, w := range []float32{75, 1, 0, -5, float32(math.NaN()), float32(math.Inf(1)), math.MaxFloat32} {
				width = w
				tt.Frame()
				bound := max(0, w)
				if math.IsNaN(float64(w)) {
					bound = 0
				} else if w > 900 {
					bound = 900
				}
				for _, label := range []string{"A", "B", "C"} {
					if r, ok := tt.Find(label); ok && !(r.X >= 0 && r.W >= 0 && r.X+r.W <= bound+.01) {
						t.Errorf("width=%v: pane %s escaped host: %+v", w, label, r)
					}
				}
			}
			width = 900
			tt.Frame()
			if navigation != 200 || tool != 300 {
				t.Fatalf("compression overwrote saved preferences: %v, %v", navigation, tool)
			}
			if r, ok := tt.Find("B"); !ok || r.W <= 0 {
				t.Fatalf("main pane did not recover: %+v", r)
			}
		})
	}
}

func TestSplitInvalidSavedWidthCanBeResized(t *testing.T) {
	for _, tc := range []struct {
		name  string
		saved float32
		shown float64
	}{
		{"zero", 0, 40},
		{"negative", -25, 40},
		{"nan", float32(math.NaN()), 40},
		{"infinite", float32(math.Inf(1)), 559},
		{"huge", math.MaxFloat32, 559},
	} {
		t.Run(tc.name, func(t *testing.T) {
			width := tc.saved
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				split.SplitLayout(c, split.SplitOptions{Width: 600, SideWidth: &width}, nil, nil).FillHeight()
			}, 600, 300)
			rail, ok := tt.AccessByRole(ui.RoleSplitter, "")
			wantX := 600 - float32(tc.shown) - 1
			if !ok || rail.Bounds.X != wantX {
				t.Fatalf("divider did not agree with the visible pane edge: %+v, want X=%v", rail.Bounds, wantX)
			}
			if math.Float32bits(width) != math.Float32bits(tc.saved) {
				t.Fatalf("render overwrote the caller's saved width: %v", width)
			}
			tt.Key(0, ui.KeyTab)
			key, delta := ui.KeyLeft, float32(10)
			if tc.shown > 40 {
				key, delta = ui.KeyRight, -10
			}
			tt.Key(0, key)
			if want := float32(tc.shown) + delta; width != want {
				t.Fatalf("keyboard could not replace the invalid saved width: got %v, want %v", width, want)
			}
		})
	}
}
