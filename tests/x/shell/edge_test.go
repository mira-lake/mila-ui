package shell_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/shell"
)

func TestShellDividerRetiresCaptureWhenOwnerChanges(t *testing.T) {
	for _, change := range []string{"window", "hidden", "disabled", "late-disabled", "binding"} {
		t.Run(change, func(t *testing.T) {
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
						shell.Layout(shell.Options{
							Width:           900,
							NavigationWidth: sig,
							ToolWidth:       tool,
						}, shell.Slots{}).Style(s.Height(s.Fill))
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
			active := original
			if useReplacement.Peek() {
				active = replacement
			}
			want := active.Peek() + 20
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

func TestShellExtremeCompressionStaysInBounds(t *testing.T) {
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
				shell.Layout(shell.Options{
					Width:           explicitW,
					NavigationWidth: navigation,
					ToolWidth:       tool,
				}, shell.Slots{
					Navigation: pane("A"), Conversation: pane("B"), Tool: pane("C"),
				}).Style(s.Height(s.Fill))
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
}

func TestUnknownPaneMatchesBaseline(t *testing.T) {
	navW := ui.NewSignal(float32(220))
	toolW := ui.NewSignal(float32(300))
	h := testkit.New(t, func() {
		shell.Layout(shell.Options{
			Width:           1000,
			NavigationWidth: navW,
			ToolWidth:       toolW,
			Pane:            func() shell.Pane { return shell.Pane(255) },
		}, shell.Slots{
			NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("shell-A1") },
			Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("shell-A2") },
			Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("shell-B1") },
			Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("shell-C1") },
			ToolSwitch:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("shell-C2") },
		}).Style(s.Height(s.Fill))
	}, testkit.WithSize(1000, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()

	if _, ok := h.AccessByRole(ui.RoleSplitter, ""); ok {
		t.Fatal("shell.Layout Pane(255) unexpectedly mounted a divider")
	}
	for _, hidden := range []string{"shell-A2", "shell-B1", "shell-C1"} {
		if _, ok := h.AccessNamed(hidden); ok {
			t.Fatalf("shell.Layout Pane(255) left %s visible", hidden)
		}
	}
	for _, visible := range []string{"shell-A1", "shell-C2"} {
		if _, ok := h.AccessNamed(visible); !ok {
			t.Fatalf("shell.Layout Pane(255) hid %s", visible)
		}
	}
}
