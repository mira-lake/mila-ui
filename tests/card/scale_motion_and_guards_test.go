package card_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolGroupHonorsScopedReduceMotion(t *testing.T) {
	state := card.NewToolGroupState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				card.ToolGroup(state, card.ToolGroupOptions{
					Header: card.ToolCallOptions{
						Name:    prop.Str("Explore"),
						Summary: prop.Str("2 calls"),
						Status:  prop.Str("Done"),
					},
					Rows: func() {
						ui.Text("Child row 1")
						ui.Text("Child row 2")
					},
				})
			})
		})
	}, testkit.WithSize(420, 240))
	tt := h.Tester
	tt.Frame()
	if !tt.HasText("Child row 1") {
		t.Fatal("group did not start expanded")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 || tt.HasText("Child row 1") {
		t.Fatalf("Header.ReduceMotion collapse did not snap immediately: req=%v timers=%d visible=%v", tt.FrameRequested(), tt.Timers(), tt.HasText("Child row 1"))
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 || !tt.HasText("Child row 1") {
		t.Fatalf("Header.ReduceMotion expand did not snap immediately: req=%v timers=%d visible=%v", tt.FrameRequested(), tt.Timers(), tt.HasText("Child row 1"))
	}
}

func TestExpandableCardVisualScaleClosingClipUsesLayoutBounds(t *testing.T) {
	for _, scale := range []float32{1.5, 0.5} {
		t.Run(fmt.Sprintf("scale=%.1f", scale), func(t *testing.T) {
			open := ui.NewSignal(true)
			var cardEl ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
					ui.Column().Style(s.Width(240), s.Scale(scale)).Children(func() {
						cardEl = card.ExpandableCard(open, card.ExpandableCardOptions{
							Title: prop.Str("Scaled section"),
						}, func() {
							ui.Box().Style(s.Width(s.Fill), s.Height(120))
						})
					})
				})
			}, testkit.WithSize(480, 480))
			tt := h.Tester
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			openH := cardEl.LayoutBounds().H
			if openH < 120 {
				t.Fatalf("unexpected open layout height: %v", openH)
			}

			open.Set(false)
			tt.Frame()
			for step := range 5 {
				tt.Advance(30 * time.Millisecond)
				if curH := cardEl.LayoutBounds().H; curH > openH+1 {
					t.Fatalf("closing frame %d exceeded open layout height under scale %.1f: got %.2f, open %.2f", step, scale, curH, openH)
				}
			}
			tt.Advance(time.Second)
			closedH := cardEl.LayoutBounds().H
			if closedH >= openH-80 || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("scaled card failed to close and settle: closedH=%.2f openH=%.2f req=%v timers=%d", closedH, openH, tt.FrameRequested(), tt.Timers())
			}

			open.Set(true)
			tt.Frame()
			for step := range 5 {
				tt.Advance(30 * time.Millisecond)
				if curH := cardEl.LayoutBounds().H; curH > openH+1 {
					t.Fatalf("opening frame %d exceeded open layout height under scale %.1f: got %.2f, open %.2f", step, scale, curH, openH)
				}
			}
			tt.Advance(time.Second)
			if curH := cardEl.LayoutBounds().H; math.Abs(float64(curH-openH)) > 1 || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("reopened scaled card height=%.2f want %.2f (req=%v timers=%d)", curH, openH, tt.FrameRequested(), tt.Timers())
			}
		})
	}
}

func TestToolCallNonFiniteNameWidthAndIconTint(t *testing.T) {
	badVals := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -16}
	for _, bad := range badVals {
		var callEl, groupEl ui.Element
		groupState := card.NewToolGroupState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				callEl = card.ToolCall(nil, card.ToolCallOptions{
					Name:      prop.Str("Read"),
					NameWidth: bad,
					Summary:   prop.Str("main.go"),
					Status:    prop.Str("Done"),
				})
				groupEl = card.ToolGroup(groupState, card.ToolGroupOptions{
					Header: card.ToolCallOptions{
						Name:      prop.Str("Explore"),
						NameWidth: bad,
						Summary:   prop.Str("3 calls"),
						Status:    prop.Str("Done"),
					},
					Rows: func() { ui.Text("Row") },
				})
			})
		}, testkit.WithSize(460, 260), testkit.WithReduceMotion(true))
		h.Frame()
		_ = h.Image()
		for name, r := range map[string]ui.Rect{"call": callEl.Bounds(), "group": groupEl.Bounds()} {
			if math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 ||
				math.IsNaN(float64(r.H)) || math.IsInf(float64(r.H), 0) || r.H <= 0 {
				t.Fatalf("%s NameWidth=%v produced invalid bounds %+v", name, bad, r)
			}
		}
		for _, text := range []string{"Read", "Explore"} {
			r, ok := h.Find(text)
			if !ok || math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 {
				t.Fatalf("NameWidth=%v lost label %q: ok=%v rect=%+v", bad, text, ok, r)
			}
		}
	}

	tok := theme.TokensPtrFor(theme.Theme(false))
	if got := card.ToolIconTint(tok, card.ToolIconThink, theme.TintAmount(float32(math.NaN()))); got != tok.Text.Tertiary {
		t.Fatalf("ToolIconTint(NaN) = %v, want tertiary ink %v", got, tok.Text.Tertiary)
	}
	if got := card.ToolIconTint(tok, card.ToolIconThink, theme.TintAmount(float32(math.Inf(-1)))); got != tok.Text.Tertiary {
		t.Fatalf("ToolIconTint(-Inf) = %v, want tertiary ink %v", got, tok.Text.Tertiary)
	}
	if got, want := card.ToolIconTint(tok, card.ToolIconThink, theme.TintAmount(float32(math.Inf(1)))), card.ToolIconTint(tok, card.ToolIconThink, theme.TintAmount(1)); got != want {
		t.Fatalf("ToolIconTint(+Inf) = %v, want %v", got, want)
	}
	if got, want := card.ToolIconTint(nil, card.ToolIconThink, theme.TintAmount(1)), card.ToolIconTint(theme.TokensPtrFor(nil), card.ToolIconThink, theme.TintAmount(1)); got != want {
		t.Fatalf("ToolIconTint(nil) = %v, want %v", got, want)
	}
}
