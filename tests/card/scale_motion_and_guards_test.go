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
)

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
