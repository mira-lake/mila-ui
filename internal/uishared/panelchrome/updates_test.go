package panelchrome_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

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

func TestRefreshAndControlEditInOneEvent(t *testing.T) {
	for _, order := range []string{"control first", "refresh first"} {
		for _, external := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/host=%t", order, external), func(t *testing.T) {
				ui.TakeTurn(t)
				var p panelchrome.Updates
				field := "initial"
				var value *ui.Signal[string]
				var flag bool
				var selected *ui.Signal[bool]
				changes := 0
				tt := ui.NewTester(func() {
					value = p.BindString(&field, func() { changes++ })
					selected = p.BindBool(&flag)
					edit := func() { value.Set("draft"); selected.Set(true) }
					ui.Button("Update").OnClick(func() {
						if order == "control first" {
							edit()
						}
						if external {
							field = "host"
						}
						p.Refresh()
						if order == "refresh first" {
							edit()
						}
					})
				}, 160, 100)
				defer tt.Close()
				if err := tt.Click("Update"); err != nil {
					t.Fatal(err)
				}
				want, n := "draft", 1
				if external {
					want, n = "host", 0
				}
				if value.Peek() != want || field != want || changes != n {
					t.Errorf("signal=%q field=%q changes=%d, want %q and %d changes", value.Peek(), field, changes, want, n)
				}
				if !selected.Peek() || !flag {
					t.Error("refresh discarded an unrelated boolean edit")
				}
				field = "next"
				flag = false
				p.Refresh()
				tt.Frame()
				if value.Peek() != "next" || selected.Peek() || changes != n {
					t.Error("external refresh failed or triggered notification")
				}
				internaltest.AssertClean(t, tt)
			})
		}
	}
}

func TestPromoteSheenUsesLocalDirection(t *testing.T) {
	ui.TakeTurn(t)
	var btn ui.Element
	render := func(window, local ui.Direction, at time.Duration) []byte {
		tt := ui.NewTesterWith(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			scope := ui.Box().Direction(local).Style(s.Size(48), s.Align(s.Center), s.Justify(s.Center))
			scope.Children(func() {
				btn = panelchrome.RenderPromoteTabIconButton("promote", func() string { return "Promote" }, nil, true, func() {})
			})
		}, 48, 48, ui.TesterOptions{Now: time.Unix(0, int64(at))})
		defer tt.Close()
		tt.SetDirection(window)
		tt.Frame()
		tt.Frame()
		if btn.Bounds().W <= 0 {
			t.Fatal("button not laid out")
		}
		internaltest.AssertClean(t, tt)
		return tt.Image().Pix
	}
	for _, at := range []time.Duration{170 * time.Millisecond, 460 * time.Millisecond} {
		ltr := render(ui.LeftToRight, ui.LeftToRight, at)
		rtl := render(ui.RightToLeft, ui.RightToLeft, at)
		if bytes.Equal(ltr, rtl) {
			t.Fatal("test did not sample the moving highlight")
		}
		if !bytes.Equal(ltr, render(ui.RightToLeft, ui.LeftToRight, at)) || !bytes.Equal(rtl, render(ui.LeftToRight, ui.RightToLeft, at)) {
			t.Errorf("highlight followed window at %v", at)
		}
	}
}
