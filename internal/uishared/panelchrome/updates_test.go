package panelchrome_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaneWidthNonFiniteStart(t *testing.T) {
	for name, initial := range map[string]float32{
		"NaN":  float32(math.NaN()),
		"+Inf": float32(math.Inf(1)),
		"-Inf": float32(math.Inf(-1)),
	} {
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			width := initial
			var p panelchrome.Updates
			var preview *ui.Signal[float32]
			var commit func(float32)
			h := ui.NewTester(func() {
				preview, commit = p.PaneWidth(&width)
			}, 300, 100)
			defer h.Close()
			preview.Set(245)
			h.Frame()
			if width != 245 {
				t.Errorf("preview width=%v want 245", width)
			}
			p.Refresh()
			h.Frame()
			if math.Float32bits(width) != math.Float32bits(initial) || math.Float32bits(preview.Peek()) != math.Float32bits(initial) {
				t.Fatalf("cancel width=%v preview=%v", width, preview.Peek())
			}
			preview.Set(260)
			h.Frame()
			commit(260)
			p.Refresh()
			h.Frame()
			if width != 260 || preview.Peek() != 260 {
				t.Fatalf("commit width=%v preview=%v", width, preview.Peek())
			}
			internaltest.AssertClean(t, h)
		})
	}
}

func TestPromoteButtonPressAndIdle(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(true)
	clicks := 0
	var btn ui.Element
	h := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			label := func() string { return "Promote" }
			btn = panelchrome.RenderPromoteTabIconButton("promote", label, label, true, func() { clicks++ })
		})
	}, 300, 100)
	defer h.Close()
	h.Frame()
	h.Frame()
	if h.FrameRequested() || h.Timers() != 0 {
		t.Errorf("disabled: requested=%t timers=%d", h.FrameRequested(), h.Timers())
	}
	disabled.Set(false)
	h.Frame()
	pt := btn.Bounds().Center()
	h.Press(pt, 0)
	disabled.Set(true)
	h.Frame()
	h.Frame()
	disabled.Set(false)
	h.Frame()
	h.Release(pt)
	h.Press(pt, 0)
	h.PressButton(pt, 1, 1)
	h.ReleaseButton(pt, 1)
	h.Release(pt)
	if clicks != 0 {
		t.Fatalf("interrupted clicks=%d", clicks)
	}
	h.ClickAt(pt)
	if clicks != 1 {
		t.Fatalf("normal clicks=%d", clicks)
	}
	internaltest.AssertClean(t, h)
}

func TestPromoteButtonOptionalTooltip(t *testing.T) {
	for name, sheen := range map[string]bool{"plain": false, "sheen": true} {
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			label := ui.NewSignal("Promote")
			tip := ui.NewSignal("")
			clicks := 0
			h := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Row().Children(func() {
					panelchrome.RenderPromoteTabIconButton("plain", label.Get, nil, sheen, func() { clicks++ })
					panelchrome.RenderPromoteTabIconButton("live", func() string { return "Open" }, tip.Get, sheen, func() { clicks++ })
				})
			}, 300, 100)
			defer h.Close()
			check := func(name, want string) {
				t.Helper()
				info, ok := h.AccessByRole(ui.RoleButton, name)
				if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 || info.Description != want {
					t.Fatalf("button %q found=%t bounds=%v tooltip=%q, want %q", name, ok, info.Bounds, info.Description, want)
				}
				h.ClickAt(info.Bounds.Center())
			}
			check("Promote", "")
			check("Open", "")
			label.Set("Promote tab")
			tip.Set("Open in tab")
			h.Frame()
			check("Promote tab", "")
			check("Open", "Open in tab")
			tip.Set("")
			h.Frame()
			check("Open", "")
			if clicks != 5 {
				t.Fatalf("clicks=%d, want 5", clicks)
			}
			internaltest.AssertClean(t, h)
		})
	}
}
