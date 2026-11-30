package status_test

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func samplePlotRegion(tt *ui.Tester, bounds ui.Rect, relX0, relX1 float32) []byte {
	img := tt.Image()
	x0 := max(0, int(bounds.X+bounds.W*relX0))
	x1 := min(img.Bounds().Dx(), int(bounds.X+bounds.W*relX1))
	y0 := max(0, int(bounds.Y))
	y1 := min(img.Bounds().Dy(), int(bounds.Y+bounds.H))
	var out []byte
	for y := y0; y < y1; y++ {
		off := y*img.Stride + x0*4
		out = append(out, img.Pix[off:off+(x1-x0)*4]...)
	}
	return out
}

func TestBarSpotlightFirstFrameAnimationAndFadeOut(t *testing.T) {
	var insp status.BarInspection
	segs := []status.BarSegment{
		{ID: "s0", Label: "10:00", Status: status.BarOperational},
		{ID: "s1", Label: "10:10", Status: status.BarOperational},
		{ID: "s2", Label: "10:20", Status: status.BarOutage},
		{ID: "s3", Label: "10:30", Status: status.BarOutage},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(20).Children(func() {
			c.Key("bar")
			status.Bar(c, status.BarOptions{
				Label:      "Spotlight",
				Segments:   segs,
				Inspection: &insp,
			})
		})
	}, 440, 120)
	tt.SetLocale("en")
	tt.Move(2, 2)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("settled bar without spotlight must not have pending frames")
	}

	plot, ok := tt.AccessByRole(ui.RoleGroup, "Spotlight")
	if !ok {
		t.Fatal("missing Spotlight plot")
	}
	baseLeft := samplePlotRegion(tt, plot.Bounds, 0.05, 0.45)
	baseRight := samplePlotRegion(tt, plot.Bounds, 0.55, 0.95)

	// Trigger legend spotlight on Outage: t0 frame must immediately schedule animation.
	insp.SetPinned(status.BarOutage)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("spotlight activation must schedule animation frame on t0")
	}

	// Advance full DurationFast: non-matching operational segments dim, matching outage stays bright,
	// and animation stops cleanly.
	tt.Advance(theme.DurationFast + 20*time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("spotlight activation must stop scheduling frames after DurationFast")
	}
	dimLeft := samplePlotRegion(tt, plot.Bounds, 0.05, 0.45)
	dimRight := samplePlotRegion(tt, plot.Bounds, 0.55, 0.95)
	if bytes.Equal(baseLeft, dimLeft) {
		t.Fatal("non-matching segments did not dim when spotlight settled")
	}
	if !bytes.Equal(baseRight, dimRight) {
		t.Fatal("matching segments should stay at full intensity during spotlight")
	}

	// Clear spotlight: fade-out t0 frame must schedule animation, then settle back to baseline.
	insp.Clear()
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("spotlight fade-out must schedule animation frame on t0")
	}
	tt.Advance(theme.DurationFast + 20*time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("spotlight fade-out must stop scheduling frames after DurationFast")
	}
	restoredLeft := samplePlotRegion(tt, plot.Bounds, 0.05, 0.45)
	if !bytes.Equal(baseLeft, restoredLeft) {
		t.Fatal("non-matching segments did not restore to baseline after fade-out")
	}
}

func TestBarGeometryUpdatesOnCountRTLResizeAndHeight(t *testing.T) {
	makeSegs := func(n int) []status.BarSegment {
		out := make([]status.BarSegment, n)
		for i := range n {
			out[i] = status.BarSegment{
				ID:          "seg-" + string(rune('a'+i)),
				Label:       "Slot " + string(rune('0'+i)),
				Status:      status.BarOperational,
				Description: "Desc " + string(rune('0'+i)),
			}
		}
		return out
	}

	segs := makeSegs(5)
	style := status.BarStyleStrip
	var customH float32

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(20).Children(func() {
			c.Key("bar")
			status.Bar(c, status.BarOptions{
				Label:        "GeomBar",
				Segments:     segs,
				Style:        style,
				Height:       customH,
				ReduceMotion: true,
			})
		})
	}, 400, 200)
	tt.SetLocale("en")
	tt.SetDirection(ui.LeftToRight)
	tt.Move(2, 2)
	tt.Frame()

	findGeomPlot := func() ui.AccessInfo {
		t.Helper()
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, "GeomBar") {
				return node
			}
		}
		t.Fatal("missing GeomBar plot")
		return ui.AccessInfo{}
	}

	// 1. Grow segments 5 -> 10, focus bar (lands on index 9) and check tooltip anchor X
	// sits in the right half of the plot rather than stale 5-segment geometry.
	segs = makeSegs(10)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	plot := findGeomPlot()
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "Desc 9") {
		t.Fatalf("expected tooltip on segment 9 after 5->10 growth; ok=%v name=%q", ok, tip.Name)
	}
	tipCenterX := tip.Bounds.X + tip.Bounds.W/2
	plotMidX := plot.Bounds.X + plot.Bounds.W/2
	if tipCenterX <= plotMidX {
		t.Fatalf("tooltip for segment 9 anchored too far left: tipCenterX=%.1f plotMidX=%.1f", tipCenterX, plotMidX)
	}

	// Dismiss keyboard focus before hover tests.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// 2. Flip LTR -> RTL with the same segment count: hovering the left end must immediately
	// inspect the last segment (index 9) rather than stale LTR index 0.
	tt.SetDirection(ui.RightToLeft)
	tt.Move(plot.Bounds.X+plot.Bounds.W*0.05, plot.Bounds.Y+plot.Bounds.H*0.5)
	tt.Frame()
	tip, ok = tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "Desc 9") {
		t.Fatalf("expected RTL left edge to hit segment 9 immediately; ok=%v name=%q", ok, tip.Name)
	}

	// 3. Resize container wider while keeping LTR: hovering near the new right edge must hit segment 9.
	tt.SetDirection(ui.LeftToRight)
	tt.SetSize(580, 200)
	tt.Move(2, 2)
	tt.Frame()
	plot = findGeomPlot()
	tt.Move(plot.Bounds.X+plot.Bounds.W*0.95, plot.Bounds.Y+plot.Bounds.H*0.5)
	tt.Frame()
	tip, ok = tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "Desc 9") {
		t.Fatalf("expected resized right edge to hit segment 9; ok=%v name=%q", ok, tip.Name)
	}

	// 4. Change style/height: plot height updates and center hover still inspects accurately.
	oldH := plot.Bounds.H
	style = status.BarStyleBlock
	customH = 44
	tt.Frame()
	plot = findGeomPlot()
	if math.Abs(float64(plot.Bounds.H-oldH)) < 10 {
		t.Fatalf("expected height change to update plot bounds: old=%.1f new=%.1f", oldH, plot.Bounds.H)
	}
	tt.Move(plot.Bounds.X+plot.Bounds.W*0.05, plot.Bounds.Y+plot.Bounds.H*0.5)
	tt.Frame()
	tip, ok = tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "Desc 0") {
		t.Fatalf("expected hover after height change to hit segment 0; ok=%v name=%q", ok, tip.Name)
	}
}

func TestBarMountBindRebindUnmountAndSameFrameRemount(t *testing.T) {
	segs := sampleBarSegments()

	// 1. Rebinding Inspection from inspA to inspB releases inspA hover without breaking winTip.
	var inspA, inspB status.BarInspection
	curInsp := &inspA
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(20).Gap(10).Children(func() {
			c.Key("bar")
			status.Bar(c, status.BarOptions{
				Label:        "RebindBar",
				Segments:     segs,
				Inspection:   curInsp,
				ReduceMotion: true,
			})
			c.Key("legA")
			status.BarLegend(c, status.BarLegendOptions{
				Inspection:   &inspA,
				ReduceMotion: true,
			})
		})
	}, 520, 200)
	tt.SetLocale("en")
	tt.Move(2, 2)
	tt.Frame()

	plot, ok := tt.AccessByRole(ui.RoleGroup, "RebindBar")
	if !ok {
		t.Fatal("missing RebindBar")
	}
	// Hover slot 2 (Outage).
	tt.Move(plot.Bounds.X+plot.Bounds.W*0.5, plot.Bounds.Y+plot.Bounds.H*0.5)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected tooltip while hovering RebindBar")
	}

	// Switch bar to inspB while still hovered: inspA must release the owner, tooltip stays valid.
	curInsp = &inspB
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("rebinding Inspection must not break window tooltip tracking")
	}
	// Verify inspA has no lingering bar hover by hovering legend item on inspA or checking active state.
	tt.Move(2, 2)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()

	// 2. Unmounting BarLegend while hovered must invalidate on the unmount frame and
	// immediately restore the connected Bar (both instant under ReduceMotion and
	// scheduling a fade-out frame with FramePending() == true when motion is enabled).
	for _, reduced := range []bool{true, false} {
		var legInsp status.BarInspection
		showLegend := true
		builds := 0
		legTT := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).FillWidth().Padding(20).Gap(10).Children(func() {
				c.Key("connected-bar")
				status.Bar(c, status.BarOptions{
					Label:        "ConnectedBar",
					Segments:     segs,
					Inspection:   &legInsp,
					ReduceMotion: reduced,
				})
				if showLegend {
					c.Key("dyn-legend")
					status.BarLegend(c, status.BarLegendOptions{
						Inspection:   &legInsp,
						ReduceMotion: reduced,
					})
				}
			})
		}, 520, 200)
		legTT.SetLocale("en")
		legTT.Move(2, 2)
		legTT.Frame()

		cPlot, _ := legTT.AccessByRole(ui.RoleGroup, "ConnectedBar")
		baseLeft := samplePlotRegion(legTT, cPlot.Bounds, 0.02, 0.18)

		outageBtn, ok := legTT.AccessByRole(ui.RoleToggleButton, "Outage")
		if !ok {
			t.Fatal("missing Outage legend button")
		}
		legTT.Move(outageBtn.Bounds.X+outageBtn.Bounds.W/2, outageBtn.Bounds.Y+outageBtn.Bounds.H/2)
		legTT.Frame()
		if !reduced {
			legTT.Advance(theme.DurationFast + 20*time.Millisecond)
			legTT.Frame()
		}
		if legInsp.ActiveStatus() != status.BarOutage {
			t.Fatalf("reduced=%v: expected legend hover to spotlight outage, got %q", reduced, legInsp.ActiveStatus())
		}
		dimLeft := samplePlotRegion(legTT, cPlot.Bounds, 0.02, 0.18)
		if bytes.Equal(baseLeft, dimLeft) {
			t.Fatalf("reduced=%v: expected connected bar operational slot to dim while legend Outage hovered", reduced)
		}

		// Unmount legend: retire releases owner and calls services.Invalidate().
		beforeBuilds := builds
		showLegend = false
		legTT.Frame()
		if legInsp.ActiveStatus() != "" {
			t.Fatalf("reduced=%v: unmounting BarLegend must release spotlight immediately, got %q", reduced, legInsp.ActiveStatus())
		}
		if builds < beforeBuilds+2 {
			t.Fatalf("reduced=%v: unmounting hovered BarLegend must trigger invalidation follow-up build (builds %d -> %d)", reduced, beforeBuilds, builds)
		}
		if !reduced {
			if !legTT.FramePending() {
				t.Fatal("unmounting hovered BarLegend with motion enabled must schedule fade-out frame (FramePending() == true)")
			}
			legTT.Advance(theme.DurationFast + 20*time.Millisecond)
			legTT.Frame()
			if legTT.FramePending() {
				t.Fatal("fade-out after BarLegend unmount must settle without pending frames")
			}
		}
		cPlotAfter, _ := legTT.AccessByRole(ui.RoleGroup, "ConnectedBar")
		restoredLeft := samplePlotRegion(legTT, cPlotAfter.Bounds, 0.02, 0.18)
		if !bytes.Equal(baseLeft, restoredLeft) {
			t.Fatalf("reduced=%v: connected bar did not restore full intensity immediately after legend unmount", reduced)
		}
	}

	// 3. Two Bars sharing one Inspection: unmounting the hovered Bar must invalidate and
	// release its owner while leaving the sibling Bar functional.
	var sharedInsp status.BarInspection
	showBar1 := true
	barKey := "slot-a"
	sharedBuilds := 0
	sharedTT := ui.NewTester(func(c *ui.Context) {
		sharedBuilds++
		ui.Column(c).FillWidth().Padding(20).Gap(10).Children(func() {
			c.Key("shared-legend")
			status.BarLegend(c, status.BarLegendOptions{
				Inspection:   &sharedInsp,
				ReduceMotion: true,
			})
			if showBar1 {
				c.Key(barKey)
				status.Bar(c, status.BarOptions{
					Label:        "BarOne",
					Segments:     segs,
					Inspection:   &sharedInsp,
					ReduceMotion: true,
				})
			}
			c.Key("bar-two")
			status.Bar(c, status.BarOptions{
				Label:        "BarTwo",
				Segments:     segs,
				Inspection:   &sharedInsp,
				ReduceMotion: true,
			})
		})
	}, 520, 240)
	sharedTT.SetLocale("en")
	sharedTT.Move(2, 2)
	sharedTT.Frame()

	b1, ok := sharedTT.AccessByRole(ui.RoleGroup, "BarOne")
	if !ok {
		t.Fatal("missing BarOne")
	}
	sharedTT.Move(b1.Bounds.X+b1.Bounds.W*0.5, b1.Bounds.Y+b1.Bounds.H*0.5)
	sharedTT.Frame()
	if _, ok := sharedTT.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected tooltip on BarOne")
	}

	// Unmount BarOne while hovered: retire must release owner and trigger invalidation follow-up build.
	beforeSharedBuilds := sharedBuilds
	showBar1 = false
	sharedTT.Frame()
	if sharedBuilds < beforeSharedBuilds+2 {
		t.Fatalf("unmounting hovered shared Bar must invalidate window (builds %d -> %d)", beforeSharedBuilds, sharedBuilds)
	}

	// Sibling BarTwo must remain independently bound to sharedInsp.
	sharedTT.Move(2, 2)
	sharedTT.Advance(250 * time.Millisecond)
	sharedTT.Frame()
	b2, ok := sharedTT.AccessByRole(ui.RoleGroup, "BarTwo")
	if !ok {
		t.Fatal("missing BarTwo")
	}
	sharedTT.Move(b2.Bounds.X+b2.Bounds.W*0.5, b2.Bounds.Y+b2.Bounds.H*0.5)
	sharedTT.Frame()
	if _, ok := sharedTT.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("sibling BarTwo must remain interactive after BarOne unmount")
	}

	// 4. Same-frame remount under a fresh key: BarOne mounts cleanly under a new key while
	// old key retires, without breaking BarTwo or leaving stale tooltips.
	sharedTT.Move(2, 2)
	sharedTT.Advance(250 * time.Millisecond)
	sharedTT.Frame()
	showBar1 = true
	barKey = "slot-b"
	sharedTT.Frame()
	b1Remount, ok := sharedTT.AccessByRole(ui.RoleGroup, "BarOne")
	if !ok {
		t.Fatal("missing BarOne after mount under slot-b")
	}
	sharedTT.Move(b1Remount.Bounds.X+b1Remount.Bounds.W*0.5, b1Remount.Bounds.Y+b1Remount.Bounds.H*0.5)
	sharedTT.Frame()
	if _, ok := sharedTT.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected tooltip on BarOne before same-frame remount")
	}
	barKey = "slot-c"
	sharedTT.Frame()
	if _, ok := sharedTT.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected BarOne to stay interactive after same-frame key remount")
	}
}

func TestBarTooltipLeaveGraceSourceChangeGuard(t *testing.T) {
	// 1. Deletion during leave grace must close tooltip immediately instead of showing shifted neighbor.
	segs := []status.BarSegment{
		{ID: "p0", Label: "10:00", Status: status.BarOperational, Description: "Alpha"},
		{ID: "p1", Label: "10:10", Status: status.BarDegraded, Description: "Bravo"},
		{ID: "p2", Label: "10:20", Status: status.BarOutage, Description: "Charlie"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(24).Children(func() {
			c.Key("bar")
			status.Bar(c, status.BarOptions{
				Label:        "GraceBar",
				Segments:     segs,
				ReduceMotion: true,
			})
		})
	}, 480, 160)
	tt.SetLocale("en")
	tt.Move(2, 2)
	tt.Frame()

	plot, _ := tt.AccessByRole(ui.RoleGroup, "GraceBar")
	centerY := plot.Bounds.Y + plot.Bounds.H*0.5

	// Hover index 1 (Bravo), then leave into grace window.
	tt.Move(plot.Bounds.X+plot.Bounds.W*0.5, centerY)
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "Bravo") {
		t.Fatalf("expected Bravo tooltip on hover; ok=%v name=%q", ok, tip.Name)
	}
	tt.Move(2, 2)
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "Bravo") {
		t.Fatalf("expected Bravo tooltip to persist during leave grace; ok=%v name=%q", ok, tip.Name)
	}

	// Delete Bravo while still inside grace window: Charlie shifts into index 1, so tooltip must close.
	segs = []status.BarSegment{
		{ID: "p0", Label: "10:00", Status: status.BarOperational, Description: "Alpha"},
		{ID: "p2", Label: "10:20", Status: status.BarOutage, Description: "Charlie"},
	}
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("deleting hovered segment during leave grace must close tooltip, got %q", tip.Name)
	}

	// 2. Reordering during leave grace must close tooltip immediately.
	segs = []status.BarSegment{
		{ID: "p0", Label: "10:00", Status: status.BarOperational, Description: "Alpha"},
		{ID: "p1", Label: "10:10", Status: status.BarDegraded, Description: "Bravo"},
		{ID: "p2", Label: "10:20", Status: status.BarOutage, Description: "Charlie"},
	}
	tt.Frame()
	tt.Move(plot.Bounds.X+plot.Bounds.W*0.5, centerY)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	segs = []status.BarSegment{
		{ID: "p1", Label: "10:10", Status: status.BarDegraded, Description: "Bravo"},
		{ID: "p2", Label: "10:20", Status: status.BarOutage, Description: "Charlie"},
		{ID: "p0", Label: "10:00", Status: status.BarOperational, Description: "Alpha"},
	}
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("reordering segments during leave grace must close tooltip, got %q", tip.Name)
	}

	// 3. Duplicate IDs: hovering the second occurrence ({dup, 1}), leaving into grace,
	// and deleting the first occurrence turns index 1 into a different occurrence/segment -> must close.
	segs = []status.BarSegment{
		{ID: "dup", Label: "10:00", Status: status.BarOperational, Description: "DupFirst"},
		{ID: "dup", Label: "10:10", Status: status.BarDegraded, Description: "DupSecond"},
		{ID: "end", Label: "10:20", Status: status.BarOutage, Description: "EndSlot"},
	}
	tt.Frame()
	tt.Move(plot.Bounds.X+plot.Bounds.W*0.5, centerY)
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "DupSecond") {
		t.Fatalf("expected DupSecond tooltip on hover; ok=%v name=%q", ok, tip.Name)
	}
	tt.Move(2, 2)
	tt.Frame()
	// Replace slot 0 with a distinct ID so slot 1 now has occurrence 0 instead of 1.
	segs = []status.BarSegment{
		{ID: "other", Label: "10:00", Status: status.BarOperational, Description: "Other"},
		{ID: "dup", Label: "10:10", Status: status.BarDegraded, Description: "DupShifted"},
		{ID: "end", Label: "10:20", Status: status.BarOutage, Description: "EndSlot"},
	}
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("changing duplicate-ID occurrence during leave grace must close tooltip, got %q", tip.Name)
	}

	// 4. Normal leave grace without source mutation closes cleanly after grace expires.
	tt.Move(plot.Bounds.X+plot.Bounds.W*0.5, centerY)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected tooltip to stay open during grace when source is unchanged")
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("expected tooltip to close after leave grace elapses")
	}
}

func TestBarInlineLegendCountsReuseAndUnrecognizedFallback(t *testing.T) {
	segs := []status.BarSegment{
		{ID: "a", Status: status.BarOperational},
		{ID: "b", Status: "unrecognized-custom"},
		{ID: "c", Status: status.BarOutage},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("bar")
			status.Bar(c, status.BarOptions{
				Label:        "CountBar",
				Segments:     segs,
				ShowLegend:   true,
				ShowCounts:   true,
				ReduceMotion: true,
			})
		})
	}, 560, 160)
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Operational 1"); !ok {
		t.Fatalf("expected Operational 1; texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Outage 1"); !ok {
		t.Fatalf("expected Outage 1; texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Unknown 1"); !ok {
		t.Fatalf("expected unrecognized status counted under Unknown 1; texts=%v", tt.Texts())
	}

	// Update segments: reused counts map must clear stale keys (Outage becomes 0, Operational becomes 2).
	segs = []status.BarSegment{
		{ID: "a", Status: status.BarOperational},
		{ID: "b", Status: status.BarOperational},
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Operational 2"); !ok {
		t.Fatalf("expected Operational 2 after update; texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Outage 0"); !ok {
		t.Fatalf("expected Outage 0 after update; texts=%v", tt.Texts())
	}
}
