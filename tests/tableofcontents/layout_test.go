package tableofcontents_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
)

func TestActiveRowRemainsVisibleAfterDirectoryResize(t *testing.T) {
	var state tableofcontents.State
	height := ui.NewSignal(float32(340))
	items := make([]tableofcontents.Item, 20)
	for i := range items {
		items[i] = tableofcontents.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Chapter %d", i), Level: 1, Position: float32(i * 100)}
	}
	reading := tableofcontents.Reading{Y: 1900, Max: 1900, Height: 100}
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ctx.DisableAnimations()
		tableofcontents.Navigation(&state, items, reading, tableofcontents.Options{
			Label: prop.Str("Directory"),
		}).Style(s.Dynamic(func() s.Attr {
			return s.Height(height.Get())
		}))
	}, testkit.WithSize(280, 420), testkit.WithReduceMotion(true))
	assertVisible := func() {
		t.Helper()
		directory, ok := h.AccessByRole(ui.RoleNavigation, "Directory")
		if !ok {
			t.Fatal("directory landmark missing")
		}
		bounds := directory.Bounds
		row, ok := h.Find("Chapter 19")
		if !ok || row.H <= 0 || row.Y < bounds.Y || row.Y+row.H > bounds.Y+bounds.H-4 {
			t.Fatalf("active row %v outside directory %v", row, bounds)
		}
	}
	assertVisible()
	ctx.DisableAnimations()
	height.Set(120)
	h.Frame()
	h.Advance(time.Second)
	assertVisible()
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("resize did not settle: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}

func TestNonfiniteHeightUsesDefaultViewport(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Heading")
	heightSig := ui.NewSignal(float32(0))
	h := testkit.New(t, func() {
		ui.DynamicOn(heightSig.Get, func(ht float32) {
			tableofcontents.Navigation(&state, items, tableofcontents.Reading{}, tableofcontents.Options{
				Height: ht,
			})
		})
	}, testkit.WithSize(300, 700))
	for _, height := range []float64{0, math.Inf(1), math.NaN(), math.Inf(-1)} {
		heightSig.Set(float32(height))
		h.Frame()
		if h.Animating() {
			t.Errorf("height %g: unexpected animation on remount", height)
		}
		h.Frame()
		scroll, ok := h.AccessByRole(ui.RoleScroll, "")
		if !ok || scroll.Bounds.H != 360 || h.FrameRequested() || h.Timers() != 0 {
			t.Errorf("height %g: scroll bounds %v, pending=%v, timers=%d", height, scroll.Bounds, h.FrameRequested(), h.Timers())
		}
	}
}

func TestScrollableNavigationFadesClippedEdges(t *testing.T) {
	items := chapters("Section")
	for _, ac := range testkit.StandardAppearances() {
		t.Run(ac.Name, func(t *testing.T) {
			var state tableofcontents.State
			t.Cleanup(state.Reset)
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(220), s.Padding(12)).Children(func() {
					tableofcontents.Navigation(&state, items, tableofcontents.Reading{Y: 0, Max: 1900, Height: 188}, tableofcontents.Options{
						Label:  prop.Str("On this page"),
						Height: 188,
					})
				})
			}, testkit.WithSize(260, 280), testkit.WithAppearanceOptions(ac.Opts), testkit.WithReduceMotion(true), testkit.WithAlwaysShowScrollbars())
			h.SettleFrames(4)

			scroll, ok := h.AccessByRole(ui.RoleScroll, "")
			if !ok {
				t.Fatal("missing directory ScrollView")
			}
			tok := h.Tokens().Peek()
			bg := testkit.ColorFromStyle(tok.Surface.Canvas)
			vp := scroll.Bounds

			// Measure contrast across the label/rail column at top edge, middle band, and bottom edge.
			// Height 188 intersects the text baseline of row 7 (PaddingTop 6 + 6*28 + 14 = 188).
			topEdge := ui.Rect{X: vp.X, Y: vp.Y, W: vp.W - 12, H: 3}
			midBand := ui.Rect{X: vp.X, Y: vp.Y + vp.H*0.5 - 12, W: vp.W - 12, H: 24}
			botEdge := ui.Rect{X: vp.X, Y: vp.Y + vp.H - 3, W: vp.W - 12, H: 3}

			// At top (y=0): bottom edge overflows through text and must fade toward canvas.
			imgTop := h.Image()
			midC := testkit.PeakContrast(imgTop, h.PixelRect(midBand), bg)
			botEdgeAtTop := testkit.PeakContrast(imgTop, h.PixelRect(botEdge), bg)
			if midC < 3.0 {
				t.Fatalf("%s middle band contrast unexpectedly low: %.2f", ac.Name, midC)
			}
			if botEdgeAtTop > 1.5 {
				t.Fatalf("%s bottom edge at scroll top was hard-clipped without fade: botEdgeContrast=%.2f midContrast=%.2f",
					ac.Name, botEdgeAtTop, midC)
			}

			// Scroll into middle so text crosses both top and bottom edges: both must fade.
			h.Scroll(vp.Center(), 0, 128)
			h.SettleFrames(4)
			imgMid := h.Image()
			topEdgeAtMid := testkit.PeakContrast(imgMid, h.PixelRect(topEdge), bg)
			botEdgeAtMid := testkit.PeakContrast(imgMid, h.PixelRect(botEdge), bg)
			if topEdgeAtMid > 1.5 || botEdgeAtMid > 1.5 {
				t.Fatalf("%s mid-scroll edges not faded: top=%.2f bot=%.2f", ac.Name, topEdgeAtMid, botEdgeAtMid)
			}

			// Scroll to bottom: top edge still fades while final heading stays legible.
			h.Scroll(vp.Center(), 0, 1200)
			h.SettleFrames(4)
			imgBot := h.Image()
			topEdgeAtBot := testkit.PeakContrast(imgBot, h.PixelRect(topEdge), bg)
			lastRow, ok := h.Find(items[len(items)-1].Label)
			if !ok {
				t.Fatal("missing final heading after scrolling to bottom")
			}
			lastRowC := testkit.PeakContrast(imgBot, h.PixelRect(lastRow), bg)
			if topEdgeAtBot > 1.5 {
				t.Fatalf("%s top edge at scroll bottom not faded: top=%.2f", ac.Name, topEdgeAtBot)
			}
			if lastRowC < 3.0 {
				t.Fatalf("%s final heading at scroll bottom unexpectedly faded: contrast=%.2f", ac.Name, lastRowC)
			}
			if h.FrameRequested() || h.Timers() != 0 {
				t.Fatalf("%s scrollable navigation did not settle: pending=%v timers=%d", ac.Name, h.FrameRequested(), h.Timers())
			}
		})
	}
}
