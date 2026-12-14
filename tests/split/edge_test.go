package split_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDividerRetiresCaptureWhenOwnerChanges(t *testing.T) {
	for _, layout := range []string{"split", "shell"} {
		for _, change := range []string{"window", "hidden", "disabled", "late-disabled", "binding"} {
			t.Run(layout+"/"+change, func(t *testing.T) {
				hidden := ui.NewSignal(false)
				disabled := ui.NewSignal(false)
				scale := ui.NewSignal(float32(1))
				original := ui.NewSignal(float32(200))
				replacement := ui.NewSignal(float32(250))
				tool := ui.NewSignal(float32(300))
				useReplacement := ui.NewSignal(false)

				h := testkit.New(t, func() {
					host := ui.Box().
						Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Origin(0, 0),
							s.ScaleX(scale),
						).
						Hidden(hidden)
					if change == "disabled" {
						host.Disabled(disabled)
					}
					host.Children(func() {
						ui.DynamicOn(useReplacement.Get, func(swapped bool) {
							sig := original
							if swapped {
								sig = replacement
							}
							switch layout {
							case "split":
								split.SplitLayout(split.Options{
									Width:     900,
									SideWidth: sig,
									Reset:     200,
								}, nil, nil).Style(s.Height(s.Fill))
							case "shell":
								split.ShellLayout(split.ShellLayoutOptions{
									Width:           900,
									NavigationWidth: sig,
									ToolWidth:       tool,
								}, split.ShellLayoutSlots{}).Style(s.Height(s.Fill))
							}
						})
					})
					if change == "late-disabled" {
						host.Disabled(disabled)
					}
				}, testkit.WithSize(900, 400), testkit.WithMode(theme.AppearanceLight))

				rail, ok := h.AccessByRole(ui.RoleSplitter, "")
				if !ok {
					t.Fatal("divider missing")
				}
				x, y := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
				h.Press(ui.Point{X: x, Y: y}, 0)
				h.MoveTo(ui.Point{X: x + 15, Y: y})
				if original.Peek() == 200 {
					t.Fatal("pointer did not capture the divider")
				}
				switch change {
				case "window":
					h.SetWindowHidden(true)
					h.Frame()
					h.SetWindowHidden(false)
					h.Frame()
				case "hidden":
					hidden.Set(true)
					h.Frame()
					h.MoveTo(ui.Point{X: x + 30, Y: y})
					hidden.Set(false)
					h.Frame()
				case "disabled", "late-disabled":
					disabled.Set(true)
					h.Frame()
					disabled.Set(false)
					h.Frame()
				case "binding":
					useReplacement.Set(true)
					h.Frame()
				}
				h.MoveTo(ui.Point{X: x + 45, Y: y})
				h.Release(ui.Point{X: x + 55, Y: y})
				h.Frame()
				if original.Peek() != 200 || replacement.Peek() != 250 || tool.Peek() != 300 {
					t.Fatalf("retired press failed to restore drag-start width: original=%v (want 200), replacement=%v, tool=%v", original.Peek(), replacement.Peek(), tool.Peek())
				}
				h.Advance(time.Second)
				scale.Set(0.75)
				h.Frame()
				rail, ok = h.AccessByRole(ui.RoleSplitter, "")
				if !ok {
					t.Fatal("divider did not return")
				}
				x, y = rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
				delta := float32(20)
				if layout == "split" {
					delta = -delta
				}
				active := original
				if useReplacement.Peek() {
					active = replacement
				}
				want := active.Peek() + delta
				h.Press(ui.Point{X: x, Y: y}, 0)
				h.MoveTo(ui.Point{X: x + 15, Y: y})
				h.Release(ui.Point{X: x + 15, Y: -10})
				h.MoveTo(ui.Point{X: x + 30, Y: y})
				if math.Abs(float64(active.Peek()-want)) > 0.01 {
					t.Fatalf("scaled fresh drag and outside release: width=%v, want %v", active.Peek(), want)
				}
			})
		}
	}
}

func TestSplitExtremeCompressionStaysInBounds(t *testing.T) {
	for _, layout := range []string{"split", "shell"} {
		t.Run(layout, func(t *testing.T) {
			widthKey := ui.NewSignal(uint32(math.Float32bits(900)))
			navigation := ui.NewSignal(float32(200))
			tool := ui.NewSignal(float32(300))
			h := testkit.New(t, func() {
				pane := func(name string) func() {
					return func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label(name) }
				}
				ui.DynamicOn(widthKey.Get, func(bits uint32) {
					w := math.Float32frombits(bits)
					// Positive or non-finite widths pass through Options.Width;
					// zero/negative widths test container-constrained zero-width fallback.
					var explicitW float32
					hostW := float32(900)
					if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) || w > 0 {
						explicitW = w
					} else {
						hostW = 0
					}
					ui.Box().Style(s.Width(hostW), s.Height(s.Fill)).Children(func() {
						switch layout {
						case "split":
							split.SplitLayout(split.Options{
								Width:     explicitW,
								SideWidth: navigation,
							}, pane("B"), pane("A")).Style(s.Height(s.Fill))
						case "shell":
							split.ShellLayout(split.ShellLayoutOptions{
								Width:           explicitW,
								NavigationWidth: navigation,
								ToolWidth:       tool,
							}, split.ShellLayoutSlots{
								Navigation: pane("A"), Conversation: pane("B"), Tool: pane("C"),
							}).Style(s.Height(s.Fill))
						}
					})
				})
			}, testkit.WithSize(900, 400), testkit.WithMode(theme.AppearanceLight))

			for _, w := range []float32{75, 1, 0, -5, float32(math.NaN()), float32(math.Inf(1)), math.MaxFloat32} {
				widthKey.Set(math.Float32bits(w))
				h.Frame()
				h.Frame()
				bound := max(0, w)
				if math.IsNaN(float64(w)) {
					bound = 0
				} else if w > 900 {
					bound = 900
				}
				for _, label := range []string{"A", "B", "C"} {
					if r, ok := h.Find(label); ok && !(r.X >= 0 && r.W >= 0 && r.X+r.W <= bound+0.01) {
						t.Errorf("width=%v: pane %s escaped host: %+v", w, label, r)
					}
				}
			}
			widthKey.Set(math.Float32bits(900))
			h.Frame()
			h.Frame()
			if navigation.Peek() != 200 || tool.Peek() != 300 {
				t.Fatalf("compression overwrote saved preferences: %v, %v", navigation.Peek(), tool.Peek())
			}
			if r, ok := h.Find("B"); !ok || r.W <= 0 {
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
			width := ui.NewSignal(tc.saved)
			h := testkit.New(t, func() {
				split.SplitLayout(split.Options{
					Width:     600,
					SideWidth: width,
				}, nil, nil).Style(s.Height(s.Fill))
			}, testkit.WithSize(600, 300), testkit.WithMode(theme.AppearanceLight))

			rail, ok := h.AccessByRole(ui.RoleSplitter, "")
			wantX := 600 - float32(tc.shown) - 1
			seamX := rail.Bounds.X + (rail.Bounds.W-1)/2
			if !ok || seamX != wantX {
				t.Fatalf("divider did not agree with the visible pane edge: %+v (seamX=%v), want X=%v", rail.Bounds, seamX, wantX)
			}
			if math.Float32bits(width.Peek()) != math.Float32bits(tc.saved) {
				t.Fatalf("render overwrote the caller's saved width: %v", width.Peek())
			}
			h.Key(0, ui.KeyTab)
			key, delta := ui.KeyLeft, float32(10)
			if tc.shown > 40 {
				key, delta = ui.KeyRight, -10
			}
			h.Key(0, key)
			if want := float32(tc.shown) + delta; width.Peek() != want {
				t.Fatalf("keyboard could not replace the invalid saved width: got %v, want %v", width.Peek(), want)
			}
		})
	}
}

func TestUnknownSplitModeAndWorkbenchPaneMatchBaseline(t *testing.T) {
	t.Run("SplitMode(255)", func(t *testing.T) {
		sideW := ui.NewSignal(float32(200))
		var mainEl, sideEl ui.Element
		h := testkit.New(t, func() {
			split.SplitLayout(split.Options{
				Width:     600,
				SideWidth: sideW,
				Mode:      func() split.SplitMode { return split.SplitMode(255) },
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("main-pane").Ref(&mainEl)
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("side-pane").Ref(&sideEl)
			}).Style(s.Height(s.Fill))
		}, testkit.WithSize(600, 300), testkit.WithMode(theme.AppearanceLight))
		h.Frame()

		if _, ok := h.AccessByRole(ui.RoleSplitter, ""); ok {
			t.Fatal("SplitMode(255) unexpectedly mounted an active divider")
		}
		mainB, sideB := mainEl.Bounds(), sideEl.Bounds()
		if !(math.Abs(float64(mainB.W-300)) <= 1 && math.Abs(float64(sideB.W-300)) <= 1) {
			t.Fatalf("SplitMode(255) panes did not grow equally: main=%+v side=%+v", mainB, sideB)
		}
	})

	t.Run("WorkbenchPane(255)/ShellLayout", func(t *testing.T) {
		navW := ui.NewSignal(float32(220))
		toolW := ui.NewSignal(float32(300))
		h := testkit.New(t, func() {
			split.ShellLayout(split.ShellLayoutOptions{
				Width:           1000,
				NavigationWidth: navW,
				ToolWidth:       toolW,
				Pane:            func() split.WorkbenchPane { return split.WorkbenchPane(255) },
			}, split.ShellLayoutSlots{
				NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("shell-A1") },
				Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("shell-A2") },
				Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("shell-B1") },
				Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("shell-C1") },
				ToolSwitch:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("shell-C2") },
			}).Style(s.Height(s.Fill))
		}, testkit.WithSize(1000, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.Frame()

		if _, ok := h.AccessByRole(ui.RoleSplitter, ""); ok {
			t.Fatal("ShellLayout WorkbenchPane(255) unexpectedly mounted a divider")
		}
		for _, hidden := range []string{"shell-A2", "shell-B1", "shell-C1"} {
			if _, ok := h.AccessNamed(hidden); ok {
				t.Fatalf("ShellLayout WorkbenchPane(255) left %s visible", hidden)
			}
		}
		for _, visible := range []string{"shell-A1", "shell-C2"} {
			if _, ok := h.AccessNamed(visible); !ok {
				t.Fatalf("ShellLayout WorkbenchPane(255) hid %s", visible)
			}
		}
	})
}
