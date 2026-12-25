package meter_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/meter"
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

func TestContextWindowCategoriesChevronInRTL(t *testing.T) {
	renderChevron := func(dir ui.Direction) []byte {
		v := windowSnapshot(false)
		v.Threshold = 0
		st := meter.NewContextCapacityState(v)
		st.SetWindowExpanded(true)
		st.SetCategoriesExpanded(false)
		h := testkit.New(t, func() {
			ui.Column().Direction(dir).Style(s.Width(320), s.Padding(8)).Children(func() {
				meter.ContextWindow(st, meter.ContextWindowOptions{})
			})
		}, testkit.WithSize(360, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		trig, ok := h.AccessByRole(ui.RoleDisclosure, "Context categories")
		if !ok {
			t.Fatalf("missing Context categories disclosure in dir=%v; access=%v", dir, h.AccessAll())
		}
		if trig.Expanded {
			t.Fatalf("dir=%v categories disclosure stayed expanded", dir)
		}
		b := trig.Bounds
		x0 := int(b.X + b.W - 12)
		if dir == ui.RightToLeft {
			x0 = int(b.X)
		}
		y0 := int(b.Y + (b.H-12)/2)
		img := h.Image()
		out := make([]byte, 12*12)
		minV, maxV := byte(255), byte(0)
		for dy := range 12 {
			for dx := range 12 {
				p := img.RGBAAt(x0+dx, y0+dy)
				v := uint8((int(p.R) + int(p.G) + int(p.B)) / 3)
				out[dy*12+dx] = v
				if v < minV {
					minV = v
				}
				if v > maxV {
					maxV = v
				}
			}
		}
		if maxV-minV < 15 {
			t.Fatalf("dir=%v chevron crop at (%d,%d) has no visible glyph (min=%d max=%d bounds=%+v)", dir, x0, y0, minV, maxV, b)
		}
		return out
	}

	ltr := renderChevron(ui.LeftToRight)
	rtl := renderChevron(ui.RightToLeft)
	sameDiff, mirrorDiff := 0, 0
	for y := range 12 {
		for x := range 12 {
			a := int(ltr[y*12+x])
			bSame := int(rtl[y*12+x])
			bMir := int(rtl[y*12+(11-x)])
			if a > bSame {
				sameDiff += a - bSame
			} else {
				sameDiff += bSame - a
			}
			if a > bMir {
				mirrorDiff += a - bMir
			} else {
				mirrorDiff += bMir - a
			}
		}
	}
	t.Logf("chevron diffs: sameDiff=%d mirrorDiff=%d", sameDiff, mirrorDiff)
	if mirrorDiff >= sameDiff/2 {
		t.Fatalf("Categories chevron in RTL is not horizontally mirrored (mirrorDiff=%d, sameDiff=%d)", mirrorDiff, sameDiff)
	}
}

func TestContextCapacityTrackKeepsNodesOnUnrelatedUpdates(t *testing.T) {
	t.Run("UnrelatedSnapshotFieldUpdate", func(t *testing.T) {
		pctSig := ui.NewSignal("40%")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
				meter.ContextCapacityTrack(func() meter.ContextSnapshot {
					return meter.ContextSnapshot{
						Used:    meter.ContextAmount{Known: true, Amount: 40000},
						Window:  meter.ContextAmount{Known: true, Amount: 100000},
						Percent: pctSig.Get(),
					}
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		before := h.Stats()
		pctSig.Set("40.0%")
		h.Frame()
		after := h.Stats()
		if made := after.Made - before.Made; made != 0 {
			t.Fatalf("ContextCapacityTrack rebuilt %d nodes on unrelated Percent update (want 0)", made)
		}
	})

	t.Run("UnknownTrackThemeSwitch", func(t *testing.T) {
		optsSig := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		h := testkit.New(t, func() {
			theme.WithOptions(optsSig, func() {
				ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
					meter.ContextCapacityTrack(func() meter.ContextSnapshot {
						return meter.ContextSnapshot{}
					})
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		before := h.Stats()
		optsSig.Set(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		h.Frame()
		after := h.Stats()
		if made := after.Made - before.Made; made != 0 {
			t.Fatalf("ContextCapacityTrack unknown track rebuilt %d nodes on theme switch (want 0)", made)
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
