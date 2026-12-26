package meter_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUsageMeterOverageMarkAndSegmentGapInRTL(t *testing.T) {
	t.Run("OverageReferenceMarkFlippedInRTL", func(t *testing.T) {
		h := testkit.New(t, func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Width(300), s.Padding(12)).Children(func() {
				meter.UsageMeter(150.0, 100.0, meter.UsageMeterOptions{
					Label: prop.Str("Quota"),
					Segments: func() []meter.UsageSegment {
						return []meter.UsageSegment{{ID: "a", Label: "A", Value: 150, Color: s.RGB(220, 40, 40)}}
					},
				})
			})
		}, testkit.WithSize(360, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		var meterBounds ui.Rect
		for _, n := range h.AccessAll() {
			if n.Role == ui.RoleMeter && n.Bounds.W > 100 {
				meterBounds = n.Bounds
				break
			}
		}
		if meterBounds.W <= 0 {
			t.Fatalf("missing RoleMeter bounds; access=%v", h.AccessAll())
		}

		img := h.Image()
		tok := theme.Resolve(theme.AppearanceLight, false)
		markInk := tok.Text.Primary
		hasMarkNear := func(cx int) bool {
			midY := int(meterBounds.Y + meterBounds.H/2)
			for dx := -3; dx <= 3; dx++ {
				p := img.RGBAAt(cx+dx, midY)
				if meterColorDist(p, markInk) < 40 {
					return true
				}
			}
			return false
		}

		// In RTL with used=150 and limit=100, the 100% limit sits 2/3 from the
		// right edge, i.e. 1/3 from the physical left edge.
		rtlMarkX := int(meterBounds.X + meterBounds.W/3)
		ltrMarkX := int(meterBounds.X + meterBounds.W*2/3)
		if !hasMarkNear(rtlMarkX) {
			t.Fatalf("RTL overage reference mark missing at expected 1/3 x=%d (bounds=%+v)", rtlMarkX, meterBounds)
		}
		if hasMarkNear(ltrMarkX) {
			t.Fatalf("RTL overage reference mark wrongly painted at LTR 2/3 x=%d (bounds=%+v)", ltrMarkX, meterBounds)
		}
	})

	t.Run("TwoSegmentsGapAndFlushRightEdgeInRTL", func(t *testing.T) {
		seg0 := s.RGB(220, 40, 40)
		seg1 := s.RGB(40, 170, 60)
		h := testkit.New(t, func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Width(300), s.Padding(12)).Children(func() {
				meter.UsageMeter(100.0, 100.0, meter.UsageMeterOptions{
					Label: prop.Str("Split"),
					Segments: func() []meter.UsageSegment {
						return []meter.UsageSegment{
							{ID: "first", Label: "First", Value: 50, Color: seg0},
							{ID: "second", Label: "Second", Value: 50, Color: seg1},
						}
					},
				})
			})
		}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		var meterBounds ui.Rect
		for _, n := range h.AccessAll() {
			if n.Role == ui.RoleMeter && n.Bounds.W > 100 {
				meterBounds = n.Bounds
				break
			}
		}
		if meterBounds.W <= 0 {
			t.Fatal("missing RoleMeter bounds")
		}
		img := h.Image()
		midY := int(meterBounds.Y + meterBounds.H/2)
		rightEdge := img.RGBAAt(int(meterBounds.X+meterBounds.W)-1, midY)
		if meterColorDist(rightEdge, seg0) > 60 {
			t.Fatalf("RTL first segment not flush to right edge: got %v, want near %v (bounds=%+v)", rightEdge, seg0, meterBounds)
		}
		// Gap between seg0 (right half) and seg1 (left half) must exist at the midpoint seam.
		midX := int(meterBounds.X + meterBounds.W/2)
		gapFound := false
		for dx := -2; dx <= 2; dx++ {
			p := img.RGBAAt(midX+dx, midY)
			if meterColorDist(p, seg0) > 60 && meterColorDist(p, seg1) > 60 {
				gapFound = true
				break
			}
		}
		if !gapFound {
			t.Fatalf("RTL missing inter-segment gap near midpoint x=%d (bounds=%+v)", midX, meterBounds)
		}
	})
}

func TestUsageMeterIdenticalUpdateSkipsRebinding(t *testing.T) {
	ver := ui.NewSignal(0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
			meter.UsageMeter(
				func() float64 { _ = ver.Get(); return 60 },
				func() float64 { _ = ver.Get(); return 100 },
				meter.UsageMeterOptions{
					Label: prop.Str("Memory"),
					Unit:  prop.Str("GB"),
					Segments: func() []meter.UsageSegment {
						_ = ver.Get()
						return []meter.UsageSegment{
							{ID: "a", Label: "Cache", Value: 25},
							{ID: "b", Label: "Heap", Value: 35},
						}
					},
				},
			)
		})
	}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	before := h.Stats()
	ver.Set(1)
	h.Frame()
	after := h.Stats()
	if bindings := after.Bindings - before.Bindings; bindings > 4 {
		t.Fatalf("identical UsageMeter update woke %d bindings (want <= 4)", bindings)
	}
}

func meterColorDist(a color.RGBA, b s.Color) int {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B)
}
