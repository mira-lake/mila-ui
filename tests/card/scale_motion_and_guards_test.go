package card_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolGroupHonorsHeaderReduceMotion(t *testing.T) {
	var state card.ToolGroupState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			card.ToolGroup(c, &state, card.ToolGroupOptions{
				Header: card.ToolCallOptions{
					Name:         "Explore",
					Summary:      "2 calls",
					Status:       "Done",
					ReduceMotion: true,
				},
				Rows: func() {
					ui.Text(c, "Child row 1")
					ui.Text(c, "Child row 2")
				},
			})
		})
	}, 420, 240)
	tt.Frame()
	if !tt.HasText("Child row 1") {
		t.Fatal("group did not start expanded")
	}
	// Toggle via keyboard so pointer hover over the header's tooltips does not
	// schedule an unrelated tooltip delay timer.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if tt.FramePending() || tt.HasText("Child row 1") {
		t.Fatalf("Header.ReduceMotion collapse did not snap immediately: pending=%v visible=%v", tt.FramePending(), tt.HasText("Child row 1"))
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if tt.FramePending() || !tt.HasText("Child row 1") {
		t.Fatalf("Header.ReduceMotion expand did not snap immediately: pending=%v visible=%v", tt.FramePending(), tt.HasText("Child row 1"))
	}
}

func TestExpandableCardVisualScaleClosingClipUsesLayoutBounds(t *testing.T) {
	for _, scale := range []float32{1.5, 0.5} {
		t.Run(fmt.Sprintf("scale=%.1f", scale), func(t *testing.T) {
			open := true
			var cardLayout ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(40).Children(func() {
					ui.Column(c).Width(240).Scale(scale, scale).Children(func() {
						el := card.ExpandableCard(c, &open, card.ExpandableCardOptions{
							Title: "Scaled section",
						}, func() {
							ui.Box(c).FillWidth().Height(120)
						})
						cardLayout = el.LayoutBounds()
					})
				})
			}, 480, 480)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			openH := cardLayout.H
			if openH < 120 {
				t.Fatalf("unexpected open layout height: %v", openH)
			}

			// Start closing and sample intermediate frames. Under Scale(1.5, 1.5),
			// using transformed Bounds().H would jump clip height to ~1.5x openH.
			open = false
			tt.Frame()
			for step := range 5 {
				tt.Advance(30 * time.Millisecond)
				if cardLayout.H > openH+1 {
					t.Fatalf("closing frame %d exceeded open layout height under scale %.1f: got %.2f, open %.2f", step, scale, cardLayout.H, openH)
				}
			}
			tt.Advance(time.Second)
			closedH := cardLayout.H
			if closedH >= openH-80 || tt.FramePending() {
				t.Fatalf("scaled card failed to close and settle: closedH=%.2f openH=%.2f pending=%v", closedH, openH, tt.FramePending())
			}

			// Re-open and ensure layout height stays bounded by openH throughout
			// and settles back cleanly to openH.
			open = true
			tt.Frame()
			for step := range 5 {
				tt.Advance(30 * time.Millisecond)
				if cardLayout.H > openH+1 {
					t.Fatalf("opening frame %d exceeded open layout height under scale %.1f: got %.2f, open %.2f", step, scale, cardLayout.H, openH)
				}
			}
			tt.Advance(time.Second)
			if math.Abs(float64(cardLayout.H-openH)) > 1 || tt.FramePending() {
				t.Fatalf("reopened scaled card height=%.2f want %.2f (pending=%v)", cardLayout.H, openH, tt.FramePending())
			}
		})
	}
}

func TestToolCallNonFiniteNameWidthAndIconTint(t *testing.T) {
	badVals := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -16}
	for _, bad := range badVals {
		var callBounds, groupBounds ui.Rect
		var groupState card.ToolGroupState
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
				callBounds = card.ToolCall(c.Key("call"), nil, card.ToolCallOptions{
					Name:         "Read",
					NameWidth:    bad,
					Summary:      "main.go",
					Status:       "Done",
					ReduceMotion: true,
				}).Bounds()
				groupBounds = card.ToolGroup(c.Key("group"), &groupState, card.ToolGroupOptions{
					Header: card.ToolCallOptions{
						Name:         "Explore",
						NameWidth:    bad,
						Summary:      "3 calls",
						Status:       "Done",
						ReduceMotion: true,
					},
					Rows: func() { ui.Text(c, "Row") },
				}).Bounds()
			})
		}, 460, 260)
		tt.Frame()
		_ = tt.Image()
		for name, r := range map[string]ui.Rect{"call": callBounds, "group": groupBounds} {
			if math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 ||
				math.IsNaN(float64(r.H)) || math.IsInf(float64(r.H), 0) || r.H <= 0 {
				t.Fatalf("%s NameWidth=%v produced invalid bounds %+v", name, bad, r)
			}
		}
		for _, text := range []string{"Read", "Explore"} {
			r, ok := tt.Find(text)
			if !ok || math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 {
				t.Fatalf("NameWidth=%v lost label %q: ok=%v rect=%+v", bad, text, ok, r)
			}
		}
	}

	light := theme.Theme(false)
	ui.NewTester(func(c *ui.Context) {
		c.SetTheme(light)
		if got := card.ToolIconTint(c, card.ToolIconThink, theme.TintAmount(float32(math.NaN()))); got != theme.TokensOf(c).Text.Tertiary {
			t.Fatalf("ToolIconTint(NaN) = %v, want zero color", got)
		}
		if got := card.ToolIconTint(c, card.ToolIconThink, theme.TintAmount(float32(math.Inf(-1)))); got != theme.TokensOf(c).Text.Tertiary {
			t.Fatalf("ToolIconTint(-Inf) = %v, want zero color", got)
		}
		if got, want := card.ToolIconTint(c, card.ToolIconThink, theme.TintAmount(float32(math.Inf(1)))), card.ToolIconColor(light, card.ToolIconThink); got != want {
			t.Fatalf("ToolIconTint(+Inf) = %v, want %v", got, want)
		}
	}, 40, 40)
}
