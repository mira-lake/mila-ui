package meter_test

import (
	"image/color"
	"strconv"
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

func TestUsageMeterSplitCachesIsolateThemeAndThreshold(t *testing.T) {
	warnAt := ui.NewSignal(0.9)
	unit := ui.NewSignal("GB")
	segCalls := 0
	segs := []meter.UsageSegment{
		{ID: "a", Label: "Alpha", Value: 25},
		{ID: "b", Label: "Beta", Value: 35},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
			meter.UsageMeter(60.0, 100.0, meter.UsageMeterOptions{
				Label:  prop.Str("Memory"),
				Unit:   unit.Get,
				WarnAt: warnAt.Get,
				Segments: func() []meter.UsageSegment {
					segCalls++
					return segs
				},
			})
		})
	}, testkit.WithSize(360, 220), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	segCalls = 0

	h.SetMode(theme.AppearanceDark)
	h.Frame()
	warnAt.Set(0.5)
	h.Frame()
	unit.Set("GiB")
	h.Frame()
	if segCalls != 0 {
		t.Fatalf("theme, WarnAt, or Unit changes re-invoked Segments callback %d times, want 0", segCalls)
	}
}

func TestCapacityBarComparisonAndCompositionMirrorInRTL(t *testing.T) {
	red := s.RGB(220, 40, 40)
	blue := s.RGB(40, 100, 220)
	ref := 25.0
	proj := 75.0
	var compTrack ui.Element
	h := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Width(300), s.Padding(12), s.Gap(12)).Children(func() {
			meter.CapacityBar(40.0, 100.0, meter.CapacityBarOptions{
				Label:      prop.Str("Bar"),
				Color:      func() s.Color { return red },
				Reference:  func() *float64 { return &ref },
				Projection: func() *float64 { return &proj },
			})
			meter.CapacityBar(40.0, 100.0, meter.CapacityBarOptions{
				Label:      prop.Str("Cmp"),
				Comparison: true,
				Color:      func() s.Color { return red },
				Reference:  func() *float64 { return &ref },
				Projection: func() *float64 { return &proj },
			})
			compTrack = meter.CompositionTrack(100.0, []meter.CompositionPart{
				{Amount: 40, Color: red},
				{Amount: 20, Color: blue},
			}, meter.CompositionOptions{Fallback: prop.Str("Invalid")})
		})
	}, testkit.WithSize(360, 240), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	img := h.Image()
	tok := theme.Resolve(theme.AppearanceLight, false)

	// CapacityBar: 40% observed fill should be on the physical RIGHT (85%), empty on the LEFT (10%),
	// projection around 40% (which is 60% from right), and 25% reference mark at 75% from left.
	bar := h.MustAccessByRole(ui.RoleMeter, "Bar · 40.0%")
	by := int(bar.Bounds.Y + bar.Bounds.H/2)
	rightObs := img.RGBAAt(int(bar.Bounds.X+bar.Bounds.W*.85), by)
	leftEmpty := img.RGBAAt(int(bar.Bounds.X+bar.Bounds.W*.10), by)
	midProj := img.RGBAAt(int(bar.Bounds.X+bar.Bounds.W*.40), by)
	if meterColorDist(rightObs, red) > 4 {
		t.Fatalf("RTL CapacityBar observed fill missing on physical right: got %v want %v", rightObs, red)
	}
	if meterColorDist(leftEmpty, red) < 40 || leftEmpty == midProj {
		t.Fatalf("RTL CapacityBar left side should be empty and distinct from projection: left=%v proj=%v", leftEmpty, midProj)
	}
	if midProj == rightObs || midProj == leftEmpty {
		t.Fatalf("RTL CapacityBar projection missing at 40%% from left: proj=%v obs=%v empty=%v", midProj, rightObs, leftEmpty)
	}
	hasMarkAt := func(bounds ui.Rect, y int, frac float32) bool {
		cx := int(bounds.X + bounds.W*frac)
		for dx := -2; dx <= 2; dx++ {
			if meterColorDist(img.RGBAAt(cx+dx, y), tok.Text.Primary) < 30 {
				return true
			}
		}
		return false
	}
	if !hasMarkAt(bar.Bounds, int(bar.Bounds.Y+3), 0.75) {
		t.Fatalf("RTL CapacityBar 25%% reference mark missing at 75%% from physical left")
	}

	// Comparison: 40% observed on RIGHT (85%), projection on [25%, 60%] (40%), open on LEFT (10%), 25% ref at 75%.
	cmp := h.MustAccessByRole(ui.RoleImage, "Cmp · 40")
	cy := int(cmp.Bounds.Y + cmp.Bounds.H/2)
	cmpRight := img.RGBAAt(int(cmp.Bounds.X+cmp.Bounds.W*.85), cy)
	cmpLeft := img.RGBAAt(int(cmp.Bounds.X+cmp.Bounds.W*.10), cy)
	if meterColorDist(cmpRight, red) > 4 {
		t.Fatalf("RTL Comparison observed fill missing on physical right: got %v want %v", cmpRight, red)
	}
	if cmpLeft == cmpRight {
		t.Fatalf("RTL Comparison left edge should be open background, got %v", cmpLeft)
	}
	if !hasMarkAt(cmp.Bounds, int(cmp.Bounds.Y+3), 0.75) {
		t.Fatalf("RTL Comparison 25%% reference mark missing at 75%% from physical left")
	}

	// CompositionTrack: first 40% red segment should be flush to physical RIGHT.
	cb := compTrack.Bounds()
	compRight := img.RGBAAt(int(cb.X+cb.W*.85), int(cb.Y+cb.H/2))
	if meterColorDist(compRight, red) > 4 {
		t.Fatalf("RTL CompositionTrack first segment missing on physical right: got %v want %v", compRight, red)
	}
}

func TestUsageMeterHeadlineStaysWithinBoundsForLongUnitAndLargeValue(t *testing.T) {
	const unit = "requests per minute quota"
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(220)).Children(func() {
			meter.UsageMeter(1e9, 2e9, meter.UsageMeterOptions{
				Label: prop.Str("API"),
				Unit:  prop.Str(unit),
			})
		})
	}, testkit.WithSize(400, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	uBox, okU := h.Find(unit)
	capBox, okC := h.Find("of 2000000.0k " + unit + " · 50.0% used")
	if !okU || !okC {
		t.Fatalf("missing unit or caption: okU=%v okC=%v texts=%v", okU, okC, h.Texts())
	}
	if uBox.H > 24 {
		t.Fatalf("long unit wrapped onto multiple lines: %+v", uBox)
	}
	if uBox.X+uBox.W > 221 || capBox.X+capBox.W > 221 || capBox.W < 10 {
		t.Fatalf("headline overflowed or crushed caption in 220-DIP container: unit=%+v caption=%+v", uBox, capBox)
	}
}

func BenchmarkUsageMeterIdenticalUpdate(b *testing.B) {
	ver := ui.NewSignal(0)
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			meter.UsageMeter(
				func() float64 { _ = ver.Get(); return 60 },
				func() float64 { _ = ver.Get(); return 100 },
				meter.UsageMeterOptions{
					Label: prop.Str("Memory"),
					Unit:  prop.Str("GB"),
					Segments: func() []meter.UsageSegment {
						_ = ver.Get()
						return []meter.UsageSegment{
							{ID: "a", Label: "A", Value: 10},
							{ID: "b", Label: "B", Value: 10},
							{ID: "c", Label: "C", Value: 10},
							{ID: "d", Label: "D", Value: 10},
							{ID: "e", Label: "E", Value: 10},
							{ID: "f", Label: "F", Value: 10},
						}
					},
				},
			)
		})
	}, testkit.WithSize(400, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()
	b.ReportAllocs()
	var i int
	for b.Loop() {
		i++
		ver.Set(i)
		h.Frame()
	}
}

func BenchmarkUsageMeterThemeSwitch(b *testing.B) {
	segs := []meter.UsageSegment{
		{ID: "a", Label: "A", Value: 10},
		{ID: "b", Label: "B", Value: 10},
		{ID: "c", Label: "C", Value: 10},
		{ID: "d", Label: "D", Value: 10},
		{ID: "e", Label: "E", Value: 10},
		{ID: "f", Label: "F", Value: 10},
	}
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			meter.UsageMeter(60.0, 100.0, meter.UsageMeterOptions{
				Label:    prop.Str("Memory"),
				Unit:     prop.Str("GB"),
				Segments: func() []meter.UsageSegment { return segs },
			})
		})
	}, testkit.WithSize(400, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()
	b.ReportAllocs()
	modes := [2]theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceLight}
	var i int
	for b.Loop() {
		h.SetMode(modes[i&1])
		h.Frame()
		i++
	}
}

func BenchmarkUsageMeterWarnAtUpdate(b *testing.B) {
	warnAt := ui.NewSignal(0.9)
	segs := []meter.UsageSegment{
		{ID: "a", Label: "A", Value: 10},
		{ID: "b", Label: "B", Value: 10},
		{ID: "c", Label: "C", Value: 10},
		{ID: "d", Label: "D", Value: 10},
		{ID: "e", Label: "E", Value: 10},
		{ID: "f", Label: "F", Value: 10},
	}
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			meter.UsageMeter(60.0, 100.0, meter.UsageMeterOptions{
				Label:    prop.Str("Memory"),
				Unit:     prop.Str("GB"),
				WarnAt:   warnAt.Get,
				Segments: func() []meter.UsageSegment { return segs },
			})
		})
	}, testkit.WithSize(400, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()
	b.ReportAllocs()
	thresholds := [2]float64{0.5, 0.9}
	var i int
	for b.Loop() {
		warnAt.Set(thresholds[i&1])
		h.Frame()
		i++
	}
}

func BenchmarkUsageMeterLimitUpdate1000Segments(b *testing.B) {
	const count = 1000
	segs := make([]meter.UsageSegment, count)
	for i := range segs {
		segs[i] = meter.UsageSegment{
			ID:    "cat-" + strconv.Itoa(i),
			Label: "Cat " + strconv.Itoa(i),
			Value: 1,
		}
	}
	limit := ui.NewSignal(1200.0)
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			meter.UsageMeter(1000.0, limit.Get, meter.UsageMeterOptions{
				Label:    prop.Str("Quota"),
				Unit:     prop.Str("GB"),
				Segments: func() []meter.UsageSegment { return segs },
			})
		})
	}, testkit.WithSize(400, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()
	limits := [2]float64{1500.0, 1200.0}
	b.ReportAllocs()
	b.ResetTimer()
	var i int
	for b.Loop() {
		limit.Set(limits[i&1])
		h.Frame()
		i++
	}
}

func TestUsageMeterLocaleSwitchPreservesPinnedInspection(t *testing.T) {
	segs := []meter.UsageSegment{
		{ID: "docs", Label: "Documents", Value: 4},
		{ID: "cache", Label: "Cache", Value: 2},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
			meter.UsageMeter(6.0, 10.0, meter.UsageMeterOptions{
				Label:    prop.Str("Storage"),
				Unit:     prop.Str("GB"),
				Segments: func() []meter.UsageSegment { return segs },
			})
		})
	}, testkit.WithSize(360, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	// Pin "Documents" via legend button and confirm headline switches to category caption.
	if err := h.Click("Documents, 4.0 GB"); err != nil {
		t.Fatalf("click legend to pin: %v", err)
	}
	h.Frame()
	if !h.HasText("Documents · 40.0% of allowance") {
		t.Fatalf("pinned category headline missing: %v", h.Texts())
	}
	if !h.HasText("Free") {
		t.Fatalf("expected English synthetic Free label: %v", h.Texts())
	}

	// Switch locale to zh-Hans: synthetic Free updates while pinned Documents stays pinned.
	h.SetLocale("zh-Hans")
	h.Frame()
	if !h.HasText("剩余额度") {
		t.Fatalf("expected Chinese synthetic free label after locale switch: %v", h.Texts())
	}
	if !h.HasText("Documents · 占额度 40.0%") {
		t.Fatalf("locale switch lost or moved pinned inspection: %v", h.Texts())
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
