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
		scroll, ok := h.AccessByRole(ui.RoleScroll, "")
		if !ok || scroll.Bounds.H != 360 || h.FrameRequested() || h.Timers() != 0 {
			t.Errorf("height %g: scroll bounds %v, pending=%v, timers=%d", height, scroll.Bounds, h.FrameRequested(), h.Timers())
		}
	}
}
