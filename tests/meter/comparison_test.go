package meter_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestComparisonPaintsOnlyTheDifference(t *testing.T) {
	value := ui.NewSignal(50.0)
	scale := ui.NewSignal(200.0)
	projected := ui.NewSignal(150.0)
	observed := ui.NewSignal(true)
	text := ui.NewSignal("50 GB used, 150 GB forecast")
	h := testkit.New(t, func() {
		meter.CapacityBar(value.Get, scale.Get, meter.CapacityBarOptions{
			Comparison: true, Label: prop.Str("Storage"), Text: text.Get,
			Unknown: func() bool { return !observed.Get() },
			Projection: func() *float64 {
				v := projected.Get()
				return &v
			},
		})
	}, testkit.WithSize(400, 64))
	node, ok := h.AccessByRole(ui.RoleImage, "Storage · 50 GB used, 150 GB forecast")
	if !ok || node.Bounds.W != 400 {
		t.Fatalf("expected a comparison in the supplied units, got %+v", node)
	}
	y := int(node.Bounds.Y + node.Bounds.H/2)
	img := h.Image()
	ink, paper := img.RGBAAt(20, y), img.RGBAAt(370, y)
	if ink == paper || img.RGBAAt(97, y) != ink || img.RGBAAt(302, y) != paper {
		t.Fatal("expected solid fill to 25% and an open background past 75%")
	}
	if img.RGBAAt(320, y) == paper && img.RGBAAt(319, y) == paper {
		t.Fatal("interval tick is missing from the open part of the scale")
	}
	var striped bool
	for x := 105; x < 145; x++ {
		px := img.RGBAAt(x, y)
		if px == paper || px == ink {
			t.Fatalf("missing projection at %d", x)
		}
		striped = striped || px != img.RGBAAt(105, y)
	}
	if !striped {
		t.Fatal("projected increase has no texture")
	}
	text.Set("")
	projected.Set(25)
	h.Frame()
	img = h.Image()
	if img.RGBAAt(50, y) == ink || img.RGBAAt(65, y) != ink || img.RGBAAt(115, y) != paper {
		t.Fatal("an exceeded projection must leave a mark inside the observed bar")
	}
	for _, v := range []float64{-1, math.Inf(1), math.NaN()} {
		projected.Set(v)
		h.Frame()
		img = h.Image()
		if img.RGBAAt(50, y) != ink || img.RGBAAt(115, y) != paper {
			t.Fatalf("invalid projection %v painted", v)
		}
	}
	observed.Set(false)
	projected.Set(150)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleImage, "Storage · —"); !ok || h.Image().RGBAAt(20, y) == ink || h.Image().RGBAAt(20, y) == paper {
		t.Fatal("missing observation should retain an independent forecast")
	}
	observed.Set(true)
	value.Set(0)
	scale.Set(0)
	h.Frame()
	if h.Image().RGBAAt(20, y) != paper {
		t.Fatal("invalid scale should clear the forecast")
	}
	scale.Set(200)
	projected.Set(0)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleImage, "Storage · 0"); !ok || h.Image().RGBAAt(20, y) != paper {
		t.Fatal("zero observation should retain its value without any fill")
	}
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatal("idle comparison scheduled work")
	}
}

func TestCompactComparisonReactsToScaleAndReference(t *testing.T) {
	limit := ui.NewSignal(100.0)
	ref := ui.NewSignal(10.0)
	h := testkit.New(t, func() {
		meter.CapacityBar(50, limit.Get, meter.CapacityBarOptions{
			Comparison: true, Size: meter.CapacityBarCompact,
			Reference: func() *float64 {
				v := ref.Get()
				return &v
			},
		})
	}, testkit.WithSize(400, 64))
	n, ok := h.AccessByRole(ui.RoleImage, "50")
	if !ok || n.Bounds.H != 14 {
		t.Fatalf("expected compact comparison, got %+v", n)
	}
	y := int(n.Bounds.Y + n.Bounds.H/2)
	img := h.Image()
	ink, paper := img.RGBAAt(20, y), img.RGBAAt(380, y)
	if ink == paper || img.RGBAAt(40, y) == ink || img.RGBAAt(180, y) != ink {
		t.Fatal("expected reference at 10 and fill to 50 on the initial scale")
	}
	limit.Set(200)
	ref.Set(30)
	h.Frame()
	img = h.Image()
	if img.RGBAAt(40, y) != ink || img.RGBAAt(60, y) == ink || img.RGBAAt(180, y) != paper {
		t.Fatal("scale change did not move the fill and reference together")
	}
	ref.Set(-1)
	h.Frame()
	if h.Image().RGBAAt(60, y) != ink {
		t.Fatal("invalid reference should clear the previous mark")
	}
}

func BenchmarkComparisonProjectionUpdate(b *testing.B) {
	proj := ui.NewSignal(150.0)
	h := testkit.New(b, func() {
		meter.CapacityBar(40.0, 200.0, meter.CapacityBarOptions{
			Comparison: true,
			Label:      prop.Str("Storage"),
			Projection: func() *float64 {
				v := proj.Get()
				return &v
			},
		})
	}, testkit.WithSize(960, 64))
	h.Frame()
	b.ReportAllocs()
	var i int
	for b.Loop() {
		proj.Set(100 + float64(i%80))
		h.Frame()
		i++
	}
}
