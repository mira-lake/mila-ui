package statusbar_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func samplePlotRegion(tt *testkit.Harness, bounds ui.Rect, relX0, relX1 float32) []byte {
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
	var insp statusbar.Inspection
	segs := []statusbar.Segment{
		{ID: "s0", Label: "10:00", Status: statusbar.Operational},
		{ID: "s1", Label: "10:10", Status: statusbar.Operational},
		{ID: "s2", Label: "10:20", Status: statusbar.Outage},
		{ID: "s3", Label: "10:30", Status: statusbar.Outage},
	}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(20)).Children(func() {
			statusbar.Bar(segs, statusbar.Options{
				Label:      prop.Str("Spotlight"),
				Inspection: &insp,
			}).Key("bar")
		})
	}, testkit.WithSize(440, 120))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("settled bar without spotlight must not have pending frames")
	}

	plot, ok := tt.AccessByRole(ui.RoleGroup, "Spotlight")
	if !ok {
		t.Fatal("missing Spotlight plot")
	}
	baseLeft := samplePlotRegion(tt, plot.Bounds, 0.05, 0.45)
	baseRight := samplePlotRegion(tt, plot.Bounds, 0.55, 0.95)

	// Trigger legend spotlight on Outage: t0 frame must immediately schedule animation.
	insp.SetPinned(statusbar.Outage)
	tt.Frame()
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("spotlight activation must schedule animation frame on t0")
	}

	// Advance full DurationFast with pure-paint budget: non-matching dim, matching bright, then idle.
	tt.AssertBudget("spotlight activation pure paint", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero,
	}, func() {
		tt.Advance(theme.DurationFast + 50*time.Millisecond)
		tt.Frame()
	})
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("spotlight activation must stop scheduling frames after DurationFast (req=%t timers=%d)", tt.FrameRequested(), tt.Timers())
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
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("spotlight fade-out must schedule animation frame on t0")
	}
	tt.AssertBudget("spotlight fade-out pure paint", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero,
	}, func() {
		tt.Advance(theme.DurationFast + 50*time.Millisecond)
		tt.Frame()
	})
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("spotlight fade-out must stop scheduling frames after DurationFast (req=%t timers=%d)", tt.FrameRequested(), tt.Timers())
	}
	restoredLeft := samplePlotRegion(tt, plot.Bounds, 0.05, 0.45)
	if !bytes.Equal(baseLeft, restoredLeft) {
		t.Fatal("non-matching segments did not restore to baseline after fade-out")
	}
}

func TestBarGeometryUpdatesOnCountRTLResizeAndHeight(t *testing.T) {
	makeSegs := func(n int) []statusbar.Segment {
		out := make([]statusbar.Segment, n)
		for i := range n {
			out[i] = statusbar.Segment{
				ID:          "seg-" + string(rune('a'+i)),
				Label:       "Slot " + string(rune('0'+i)),
				Status:      statusbar.Operational,
				Description: "Desc " + string(rune('0'+i)),
			}
		}
		return out
	}

	type barLayoutCfg struct {
		style  statusbar.Style
		height float32
	}
	segsSig := ui.NewSignalFunc(makeSegs(5), nil)
	layoutSig := ui.NewSignal(barLayoutCfg{style: statusbar.StyleStrip, height: 0})
	reduced := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20)).Children(func() {
				ui.DynamicOn(layoutSig.Get, func(cfg barLayoutCfg) {
					statusbar.Bar(segsSig, statusbar.Options{
						Label:  prop.Str("GeomBar"),
						Style:  cfg.style,
						Height: cfg.height,
					})
				})
			})
		})
	}, testkit.WithSize(400, 200))
	tt.SetLocale("en")
	tt.SetDirection(ui.LeftToRight)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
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

	// 1. Grow segments 5 -> 10, focus bar (lands on index 9) and check tooltip anchor X.
	segsSig.Set(makeSegs(10))
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()
	plot := findGeomPlot()
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "Desc 9") {
		t.Fatalf("expected tooltip on segment 9 after 5->10 growth; ok=%v name=%q", ok, tip.Name)
	}
	if tip.Bounds.W < 136 || tip.Bounds.W >= 260 {
		t.Fatalf("short tooltip did not fit its content: %v", tip.Bounds)
	}
	tipCenterX := tip.Bounds.X + tip.Bounds.W/2
	plotMidX := plot.Bounds.X + plot.Bounds.W/2
	if tip.Bounds.X < plot.Bounds.X || tip.Bounds.X+tip.Bounds.W > plot.Bounds.X+plot.Bounds.W+.5 || tip.Bounds.Y < plot.Bounds.Y+plot.Bounds.H+theme.SpaceInline-.5 {
		t.Fatalf("tooltip outside plot column or above bar: plot=%v tooltip=%v", plot.Bounds, tip.Bounds)
	}
	if tipCenterX <= plotMidX {
		t.Fatalf("tooltip for segment 9 anchored too far left: tipCenterX=%.1f plotMidX=%.1f", tipCenterX, plotMidX)
	}

	// Dismiss keyboard focus before hover tests.
	tt.Key(0, ui.KeyEscape)
	tt.ClickOutside(plot.Bounds)
	tt.Frame()

	// 2. Flip LTR -> RTL with the same segment count: hovering the left end must hit segment 9.
	tt.SetDirection(ui.RightToLeft)
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.05, Y: plot.Bounds.Y + plot.Bounds.H*0.5})
	tt.Frame()
	tip, ok = tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "Desc 9") {
		t.Fatalf("expected RTL left edge to hit segment 9 immediately; ok=%v name=%q", ok, tip.Name)
	}

	// 3. Resize container wider while keeping LTR: hovering near new right edge hits segment 9.
	tt.SetDirection(ui.LeftToRight)
	tt.Resize(580, 200)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	plot = findGeomPlot()
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.95, Y: plot.Bounds.Y + plot.Bounds.H*0.5})
	tt.Frame()
	tip, ok = tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "Desc 9") {
		t.Fatalf("expected resized right edge to hit segment 9; ok=%v name=%q", ok, tip.Name)
	}

	// 4. Change style/height via DynamicOn: plot height updates and hover inspects accurately.
	oldH := plot.Bounds.H
	layoutSig.Set(barLayoutCfg{style: statusbar.StyleBlock, height: 44})
	tt.Frame()
	plot = findGeomPlot()
	if math.Abs(float64(plot.Bounds.H-oldH)) < 10 {
		t.Fatalf("expected height change to update plot bounds: old=%.1f new=%.1f", oldH, plot.Bounds.H)
	}
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.05, Y: plot.Bounds.Y + plot.Bounds.H*0.5})
	tt.Frame()
	tip, ok = tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "Desc 0") {
		t.Fatalf("expected hover after height change to hit segment 0; ok=%v name=%q", ok, tip.Name)
	}
}

func TestBarNonIntegerDPRBuildDrawGeometryConsistency(t *testing.T) {
	makeSegs := func(n int) []statusbar.Segment {
		out := make([]statusbar.Segment, n)
		for i := range n {
			out[i] = statusbar.Segment{
				ID:          "s-" + string(rune('a'+i)),
				Label:       "P" + string(rune('0'+i)),
				Status:      statusbar.Operational,
				Description: "Slot " + string(rune('0'+i)),
			}
		}
		return out
	}

	const scale = float32(1.5)
	segsSig := ui.NewSignalFunc(makeSegs(5), nil)
	reduced := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20, 20, 20, 20.5)).Children(func() {
				statusbar.Bar(segsSig, statusbar.Options{
					Label: prop.Str("DPRBar"),
				}).Key("bar")
			})
		})
	}, testkit.WithSize(361, 160))
	tt.SetLocale("en")
	tt.SetScale(scale)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Frame()

	findPlot := func() ui.AccessInfo {
		t.Helper()
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, "DPRBar") {
				return node
			}
		}
		t.Fatal("missing DPRBar plot")
		return ui.AccessInfo{}
	}
	plot := findPlot()

	n := 10
	left := float32(math.Ceil(float64(plot.Bounds.X * scale)))
	right := float32(math.Floor(float64((plot.Bounds.X + plot.Bounds.W) * scale)))
	totalPx := right - left
	gapPx := float32(math.Round(float64(theme.SpaceHairline * scale)))
	barW := (totalPx - float32(n-1)*gapPx) / float32(n) / scale
	gap := gapPx / scale
	step := barW + gap
	originX := left/scale - plot.Bounds.X

	wantSlot := 6
	slotCenterLocal := originX + float32(wantSlot)*step + barW/2
	probeLocalX := originX + float32(wantSlot)*step + barW*0.15
	tt.MoveTo(ui.Point{X: plot.Bounds.X + probeLocalX, Y: plot.Bounds.Y + plot.Bounds.H*0.5})
	tt.Frame()

	segsSig.Set(makeSegs(n))
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("1.5x DPR bar must settle cleanly after same-frame segment count change")
	}

	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "Slot 6") {
		t.Fatalf("expected 1.5x DPR stationary pointer to hit Slot 6 after 5->10 change; ok=%v name=%q", ok, tip.Name)
	}
	wantWindowX := plot.Bounds.X + slotCenterLocal
	tipCenterX := tip.Bounds.X + tip.Bounds.W/2
	if math.Abs(float64(tipCenterX-wantWindowX)) > float64(step) {
		t.Fatalf("1.5x DPR tooltip center=%.1f drifted from painted Slot 6 center=%.1f (step=%.1f)", tipCenterX, wantWindowX, step)
	}
}

func TestBarMountBindRebindUnmountAndSameFrameRemount(t *testing.T) {
	segs := sampleBarSegments()
	reducedTrue := ui.NewSignal(true)

	// 1. Rebinding Inspection from inspA to inspB via outer DynamicOn releases inspA highlight and transfers
	// bar hover to inspB cleanly.
	var inspA, inspB statusbar.Inspection
	curInspSig := ui.NewSignal(&inspA)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reducedTrue, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(90, 20, 20, 20), s.Gap(10)).Children(func() {
				ui.DynamicOn(curInspSig.Get, func(insp *statusbar.Inspection) {
					statusbar.Bar(segs, statusbar.Options{
						Label:      prop.Str("RebindBar"),
						Inspection: insp,
					}).Key("bar")
				})
				ui.Box().Style(s.Height(140), s.NoShrink(true))
				statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
					Inspection: &inspA,
				}).Key("legA")
				statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
					Inspection: &inspB,
				}).Key("legB")
			})
		})
	}, testkit.WithSize(520, 480))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()

	plot, ok := tt.AccessByRole(ui.RoleGroup, "RebindBar")
	if !ok {
		t.Fatal("missing RebindBar")
	}
	var outagePills []ui.AccessInfo
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleToggleButton && node.Name == "Outage" {
			outagePills = append(outagePills, node)
		}
	}
	if len(outagePills) != 2 {
		t.Fatalf("expected 2 Outage legend pills (legA and legB), got %d", len(outagePills))
	}
	legAPill, legBPill := outagePills[0], outagePills[1]
	baseLegA := samplePlotRegion(tt, legAPill.Bounds, 0, 1)
	baseLegB := samplePlotRegion(tt, legBPill.Bounds, 0, 1)

	// Hover slot 2 (Outage): legA highlights, legB stays at baseline.
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.5, Y: plot.Bounds.Y + plot.Bounds.H*0.5})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "Upstream timeout") {
		t.Fatalf("expected Outage tooltip while hovering RebindBar; ok=%v name=%q", ok, tip.Name)
	}
	if bytes.Equal(baseLegA, samplePlotRegion(tt, legAPill.Bounds, 0, 1)) {
		t.Fatal("expected legA Outage pill to illuminate while hovering RebindBar bound to inspA")
	}
	if !bytes.Equal(baseLegB, samplePlotRegion(tt, legBPill.Bounds, 0, 1)) {
		t.Fatal("expected legB Outage pill to stay unhighlighted while RebindBar is bound to inspA")
	}

	// Switch bar to inspB via DynamicOn: legA clears immediately, hovering remounted bar illuminates legB.
	curInspSig.Set(&inspB)
	tt.Frame()
	if !bytes.Equal(baseLegA, samplePlotRegion(tt, legAPill.Bounds, 0, 1)) {
		t.Fatal("rebinding RebindBar away from inspA must clear legA Outage highlight")
	}
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.5, Y: plot.Bounds.Y + plot.Bounds.H*0.5})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "Upstream timeout") {
		t.Fatalf("rebinding Inspection must allow Outage tooltip; ok=%v name=%q", ok, tip.Name)
	}
	if bytes.Equal(baseLegB, samplePlotRegion(tt, legBPill.Bounds, 0, 1)) {
		t.Fatal("rebinding RebindBar to inspB must illuminate legB Outage pill")
	}

	// Confirm inspB now controls spotlight on RebindBar while inspA no longer affects it.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	barBaseLeft := samplePlotRegion(tt, plot.Bounds, 0.02, 0.18)
	inspA.SetPinned(statusbar.Outage)
	tt.Frame()
	if !bytes.Equal(barBaseLeft, samplePlotRegion(tt, plot.Bounds, 0.02, 0.18)) {
		t.Fatal("old inspA pin must not spotlight RebindBar after rebinding to inspB")
	}
	inspB.SetPinned(statusbar.Outage)
	tt.Frame()
	if bytes.Equal(barBaseLeft, samplePlotRegion(tt, plot.Bounds, 0.02, 0.18)) {
		t.Fatal("new inspB pin must spotlight RebindBar after rebinding")
	}

	// 2. Unmounting Legend while hovered immediately restores connected Bar.
	for _, reduced := range []bool{true, false} {
		var legInsp statusbar.Inspection
		showLegendSig := ui.NewSignal(true)
		redSig := ui.NewSignal(reduced)
		legTT := testkit.New(t, func() {
			theme.WithReducedMotion(redSig, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(10)).Children(func() {
					statusbar.Bar(segs, statusbar.Options{
						Label:      prop.Str("ConnectedBar"),
						Inspection: &legInsp,
					}).Key("connected-bar")
					ui.Show(showLegendSig, func() {
						statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
							Inspection: &legInsp,
						}).Key("dyn-legend")
					})
				})
			})
		}, testkit.WithSize(520, 200))
		legTT.SetLocale("en")
		legTT.MoveTo(ui.Point{X: 2, Y: 2})
		legTT.Frame()

		cPlot, _ := legTT.AccessByRole(ui.RoleGroup, "ConnectedBar")
		baseLeft := samplePlotRegion(legTT, cPlot.Bounds, 0.02, 0.18)

		outageBtn, ok := legTT.AccessByRole(ui.RoleToggleButton, "Outage")
		if !ok {
			t.Fatal("missing Outage legend button")
		}
		legTT.MoveTo(ui.Point{X: outageBtn.Bounds.X + outageBtn.Bounds.W/2, Y: outageBtn.Bounds.Y + outageBtn.Bounds.H/2})
		legTT.Frame()
		if !reduced {
			legTT.Advance(theme.DurationFast + 50*time.Millisecond)
			legTT.Frame()
		}
		if legInsp.ActiveStatus() != statusbar.Outage {
			t.Fatalf("reduced=%v: expected legend hover to spotlight outage, got %q", reduced, legInsp.ActiveStatus())
		}
		dimLeft := samplePlotRegion(legTT, cPlot.Bounds, 0.02, 0.18)
		if bytes.Equal(baseLeft, dimLeft) {
			t.Fatalf("reduced=%v: expected connected bar operational slot to dim while legend Outage hovered", reduced)
		}

		// Unmount legend: cleanup releases owner immediately.
		showLegendSig.Set(false)
		legTT.Frame()
		if legInsp.ActiveStatus() != "" {
			t.Fatalf("reduced=%v: unmounting Legend must release spotlight immediately, got %q", reduced, legInsp.ActiveStatus())
		}
		if !reduced {
			if !legTT.FrameRequested() && legTT.Timers() == 0 {
				t.Fatal("unmounting hovered Legend with motion enabled must schedule fade-out frame")
			}
			legTT.Advance(theme.DurationFast + 50*time.Millisecond)
			legTT.Frame()
			if legTT.FrameRequested() || legTT.Timers() != 0 {
				t.Fatal("fade-out after Legend unmount must settle without pending frames")
			}
		}
		cPlotAfter, _ := legTT.AccessByRole(ui.RoleGroup, "ConnectedBar")
		restoredLeft := samplePlotRegion(legTT, cPlotAfter.Bounds, 0.02, 0.18)
		if !bytes.Equal(baseLeft, restoredLeft) {
			t.Fatalf("reduced=%v: connected bar did not restore full intensity after legend unmount", reduced)
		}
	}

	// 3. Two Bars sharing one Inspection + same-frame remount under fresh key.
	var sharedInsp statusbar.Inspection
	showBar1Sig := ui.NewSignal(true)
	barKeySig := ui.NewSignal("slot-a")
	sharedTT := testkit.New(t, func() {
		theme.WithReducedMotion(reducedTrue, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(10)).Children(func() {
				statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
					Inspection: &sharedInsp,
				}).Key("shared-legend")
				ui.Show(showBar1Sig, func() {
					ui.DynamicOn(barKeySig.Get, func(k string) {
						statusbar.Bar(segs, statusbar.Options{
							Label:      prop.Str("BarOne"),
							Inspection: &sharedInsp,
						}).Key(k)
					})
				})
				statusbar.Bar(segs, statusbar.Options{
					Label:      prop.Str("BarTwo"),
					Inspection: &sharedInsp,
				}).Key("bar-two")
			})
		})
	}, testkit.WithSize(520, 240))
	sharedTT.SetLocale("en")
	sharedTT.MoveTo(ui.Point{X: 2, Y: 2})
	sharedTT.Frame()

	b1, ok := sharedTT.AccessByRole(ui.RoleGroup, "BarOne")
	if !ok {
		t.Fatal("missing BarOne")
	}
	sharedTT.MoveTo(ui.Point{X: b1.Bounds.X + b1.Bounds.W*0.5, Y: b1.Bounds.Y + b1.Bounds.H*0.5})
	sharedTT.Frame()
	if _, ok := sharedTT.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected tooltip on BarOne")
	}

	// Unmount BarOne while hovered.
	showBar1Sig.Set(false)
	sharedTT.Frame()

	// Sibling BarTwo must remain independently interactive.
	sharedTT.MoveTo(ui.Point{X: 2, Y: 2})
	sharedTT.Advance(250 * time.Millisecond)
	sharedTT.Frame()
	b2, ok := sharedTT.AccessByRole(ui.RoleGroup, "BarTwo")
	if !ok {
		t.Fatal("missing BarTwo")
	}
	sharedTT.MoveTo(ui.Point{X: b2.Bounds.X + b2.Bounds.W*0.5, Y: b2.Bounds.Y + b2.Bounds.H*0.5})
	sharedTT.Frame()
	if _, ok := sharedTT.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("sibling BarTwo must remain interactive after BarOne unmount")
	}

	// 4. Same-frame remount under a fresh key.
	collectTooltips := func(tester *testkit.Harness) []string {
		var out []string
		for _, node := range tester.AccessAll() {
			if node.Role == ui.RoleTooltip {
				out = append(out, node.Name)
			}
		}
		return out
	}
	sharedTT.MoveTo(ui.Point{X: 2, Y: 2})
	sharedTT.Advance(250 * time.Millisecond)
	sharedTT.Frame()
	barKeySig.Set("slot-b")
	showBar1Sig.Set(true)
	sharedTT.Frame()
	b1Remount, ok := sharedTT.AccessByRole(ui.RoleGroup, "BarOne")
	if !ok {
		t.Fatal("missing BarOne after mount under slot-b")
	}
	sharedTT.MoveTo(ui.Point{X: b1Remount.Bounds.X + b1Remount.Bounds.W*0.5, Y: b1Remount.Bounds.Y + b1Remount.Bounds.H*0.5})
	sharedTT.Frame()
	if tips := collectTooltips(sharedTT); len(tips) != 1 || !strings.Contains(tips[0], "Upstream timeout") {
		t.Fatalf("expected single Outage tooltip on BarOne before same-frame remount; tips=%v", tips)
	}
	barKeySig.Set("slot-c")
	sharedTT.Frame()
	// Re-hover remounted bar (new element identity) to verify clean mount.
	sharedTT.MoveTo(ui.Point{X: b1Remount.Bounds.X + b1Remount.Bounds.W*0.5, Y: b1Remount.Bounds.Y + b1Remount.Bounds.H*0.5})
	sharedTT.Frame()
	if tips := collectTooltips(sharedTT); len(tips) != 1 || !strings.Contains(tips[0], "Upstream timeout") {
		t.Fatalf("expected single Outage tooltip on BarOne after same-frame remount; tips=%v", tips)
	}
}

func TestBarTooltipLeaveGraceSourceChangeGuard(t *testing.T) {
	// 1. Deletion during leave grace must close tooltip immediately instead of showing shifted neighbor.
	segsSig := ui.NewSignalFunc([]statusbar.Segment{
		{ID: "p0", Label: "10:00", Status: statusbar.Operational, Description: "Alpha"},
		{ID: "p1", Label: "10:10", Status: statusbar.Degraded, Description: "Bravo"},
		{ID: "p2", Label: "10:20", Status: statusbar.Outage, Description: "Charlie"},
	}, nil)
	reduced := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
				statusbar.Bar(segsSig, statusbar.Options{
					Label: prop.Str("GraceBar"),
				}).Key("bar")
			})
		})
	}, testkit.WithSize(480, 160))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()

	plot, _ := tt.AccessByRole(ui.RoleGroup, "GraceBar")
	centerY := plot.Bounds.Y + plot.Bounds.H*0.5

	// Hover index 1 (Bravo), then leave into grace window.
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.5, Y: centerY})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "Bravo") {
		t.Fatalf("expected Bravo tooltip on hover; ok=%v name=%q", ok, tip.Name)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "Bravo") {
		t.Fatalf("expected Bravo tooltip to persist during leave grace; ok=%v name=%q", ok, tip.Name)
	}

	// Delete Bravo while still inside grace window.
	segsSig.Set([]statusbar.Segment{
		{ID: "p0", Label: "10:00", Status: statusbar.Operational, Description: "Alpha"},
		{ID: "p2", Label: "10:20", Status: statusbar.Outage, Description: "Charlie"},
	})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("deleting hovered segment during leave grace must close tooltip, got %q", tip.Name)
	}

	// 2. Reordering during leave grace must close tooltip immediately.
	segsSig.Set([]statusbar.Segment{
		{ID: "p0", Label: "10:00", Status: statusbar.Operational, Description: "Alpha"},
		{ID: "p1", Label: "10:10", Status: statusbar.Degraded, Description: "Bravo"},
		{ID: "p2", Label: "10:20", Status: statusbar.Outage, Description: "Charlie"},
	})
	tt.Frame()
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.5, Y: centerY})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	segsSig.Set([]statusbar.Segment{
		{ID: "p1", Label: "10:10", Status: statusbar.Degraded, Description: "Bravo"},
		{ID: "p2", Label: "10:20", Status: statusbar.Outage, Description: "Charlie"},
		{ID: "p0", Label: "10:00", Status: statusbar.Operational, Description: "Alpha"},
	})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("reordering segments during leave grace must close tooltip, got %q", tip.Name)
	}

	// 3. Duplicate IDs: changing occurrence during leave grace must close.
	segsSig.Set([]statusbar.Segment{
		{ID: "dup", Label: "10:00", Status: statusbar.Operational, Description: "DupFirst"},
		{ID: "dup", Label: "10:10", Status: statusbar.Degraded, Description: "DupSecond"},
		{ID: "end", Label: "10:20", Status: statusbar.Outage, Description: "EndSlot"},
	})
	tt.Frame()
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.5, Y: centerY})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "DupSecond") {
		t.Fatalf("expected DupSecond tooltip on hover; ok=%v name=%q", ok, tip.Name)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	segsSig.Set([]statusbar.Segment{
		{ID: "other", Label: "10:00", Status: statusbar.Operational, Description: "Other"},
		{ID: "dup", Label: "10:10", Status: statusbar.Degraded, Description: "DupShifted"},
		{ID: "end", Label: "10:20", Status: statusbar.Outage, Description: "EndSlot"},
	})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("changing duplicate-ID occurrence during leave grace must close tooltip, got %q", tip.Name)
	}

	// 3b. Duplicate IDs swapped in place during leave grace must close.
	segsSig.Set([]statusbar.Segment{
		{ID: "dup", Label: "10:00", Status: statusbar.Operational, Description: "DupA"},
		{ID: "dup", Label: "10:10", Status: statusbar.Degraded, Description: "DupB"},
		{ID: "end", Label: "10:20", Status: statusbar.Outage, Description: "EndSlot"},
	})
	tt.Frame()
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.5, Y: centerY})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "DupB") {
		t.Fatalf("expected DupB tooltip on hover; ok=%v name=%q", ok, tip.Name)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	segsSig.Set([]statusbar.Segment{
		{ID: "dup", Label: "10:10", Status: statusbar.Degraded, Description: "DupB"},
		{ID: "dup", Label: "10:00", Status: statusbar.Operational, Description: "DupA"},
		{ID: "end", Label: "10:20", Status: statusbar.Outage, Description: "EndSlot"},
	})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("swapping duplicate-ID segments in place during leave grace must close tooltip, got %q", tip.Name)
	}

	// 3c. Empty IDs swapped in place during leave grace must close.
	segsSig.Set([]statusbar.Segment{
		{ID: "", Label: "10:00", Status: statusbar.Operational, Description: "EmptyA"},
		{ID: "", Label: "10:10", Status: statusbar.Degraded, Description: "EmptyB"},
		{ID: "", Label: "10:20", Status: statusbar.Outage, Description: "EmptyC"},
	})
	tt.Frame()
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.5, Y: centerY})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "EmptyB") {
		t.Fatalf("expected EmptyB tooltip on hover; ok=%v name=%q", ok, tip.Name)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	segsSig.Set([]statusbar.Segment{
		{ID: "", Label: "10:10", Status: statusbar.Degraded, Description: "EmptyB"},
		{ID: "", Label: "10:00", Status: statusbar.Operational, Description: "EmptyA"},
		{ID: "", Label: "10:20", Status: statusbar.Outage, Description: "EmptyC"},
	})
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("swapping empty-ID segments in place during leave grace must close tooltip, got %q", tip.Name)
	}

	// 3d. Unique non-empty ID refreshed in place (including mutating caller backing slice!) during leave grace keeps updated tooltip.
	uSegs := []statusbar.Segment{
		{ID: "u0", Label: "10:00", Status: statusbar.Operational, Description: "U0"},
		{ID: "u1", Label: "10:10", Status: statusbar.Degraded, Description: "BeforeRefresh"},
		{ID: "u2", Label: "10:20", Status: statusbar.Outage, Description: "U2"},
	}
	segsSig.Set(uSegs)
	tt.Frame()
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.5, Y: centerY})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	uSegs[1].Description = "AfterRefresh"
	segsSig.Set(uSegs)
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "AfterRefresh") {
		t.Fatalf("refreshing unique-ID segment in place during leave grace should keep updated tooltip; ok=%v name=%q", ok, tip.Name)
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()

	// 4. Normal leave grace without source mutation closes cleanly after grace expires.
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.5, Y: centerY})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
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
	segsSig := ui.NewSignalFunc([]statusbar.Segment{
		{ID: "a", Status: statusbar.Operational},
		{ID: "b", Status: "unrecognized-custom"},
		{ID: "c", Status: statusbar.Outage},
	}, nil)
	reduced := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
				statusbar.Bar(segsSig, statusbar.Options{
					Label:      prop.Str("CountBar"),
					ShowLegend: true,
					ShowCounts: true,
				}).Key("bar")
			})
		})
	}, testkit.WithSize(560, 160))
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

	segsSig.Set([]statusbar.Segment{
		{ID: "a", Status: statusbar.Operational},
		{ID: "b", Status: statusbar.Operational},
	})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Operational 2"); !ok {
		t.Fatalf("expected Operational 2 after update; texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Outage 0"); !ok {
		t.Fatalf("expected Outage 0 after update; texts=%v", tt.Texts())
	}
}

func TestBarLegendSpotlightDimmedItemsRemainLegible(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			opts := theme.AppearanceOptions{Mode: mode}
			tok := theme.ResolveOptions(opts, false)
			var insp statusbar.Inspection
			insp.SetPinned(statusbar.Outage)
			counts := map[statusbar.StatusID]int{
				statusbar.Operational: 621,
				statusbar.Degraded:    4,
				statusbar.Outage:      2,
				statusbar.Maintenance: 2,
				statusbar.Unknown:     1,
			}
			reduced := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					ui.Column().Style(s.Size(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
						statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
							Counts:     func() map[statusbar.StatusID]int { return counts },
							ShowCounts: true,
							Inspection: &insp,
						})
					})
				})
			}, testkit.WithSize(640, 120), testkit.WithAppearanceOptions(opts))
			tt.SetLocale("en")
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()

			opPill, ok := tt.AccessByRole(ui.RoleToggleButton, "Operational 621")
			if !ok {
				t.Fatal("missing unfocused Operational legend item")
			}
			outagePill, ok := tt.AccessByRole(ui.RoleToggleButton, "Outage 2")
			if !ok {
				t.Fatal("missing pinned Outage legend item")
			}
			img := tt.Image()
			peakTextContrast := func(b ui.Rect, bg s.Color) float64 {
				best := 1.0
				for y := int(b.Y + 2); y < int(b.Y+b.H-2); y++ {
					for x := int(b.X + 16); x < int(b.X+b.W-4); x++ {
						px := img.RGBAAt(x, y)
						best = max(best, theme.ContrastRatio(s.RGB(px.R, px.G, px.B), bg))
					}
				}
				return best
			}
			dimmedPeak := peakTextContrast(opPill.Bounds, tok.Surface.Canvas)
			activeBg := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			activePeak := peakTextContrast(outagePill.Bounds, activeBg)
			if dimmedPeak < theme.ContrastNonText {
				t.Errorf("%s: unfocused spotlight legend text contrast %.2f < %.2f", mode, dimmedPeak, theme.ContrastNonText)
			}
			if dimmedPeak >= activePeak {
				t.Errorf("%s: unfocused legend text contrast %.2f should remain quieter than active pill %.2f", mode, dimmedPeak, activePeak)
			}
		})
	}
}

func TestBarTooltipFlipsClearOfPlot(t *testing.T) {
	reduced := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(0, 20, 8), s.Justify(s.End)).Children(func() {
				statusbar.Bar([]statusbar.Segment{{ID: "latest", Label: "Today", Status: statusbar.Operational}}, statusbar.Options{
					Label: prop.Str("History"),
				})
			})
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(400, 200))
	plot, ok := tt.AccessByRole(ui.RoleGroup, "History")
	if !ok {
		t.Fatal("missing plot")
	}
	tt.MoveTo(ui.Point{X: plot.Bounds.X + 5, Y: plot.Bounds.Y + plot.Bounds.H/2})
	tt.Frame()
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Bounds.Y+tip.Bounds.H > plot.Bounds.Y-theme.SpaceInline+.5 {
		t.Fatalf("tooltip did not clear upper plot edge: plot=%v tooltip=%v", plot.Bounds, tip.Bounds)
	}
}

func TestBarTooltipNarrowWidthZeroIdleFrames(t *testing.T) {
	reduced := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(8), s.Justify(s.Center)).Children(func() {
				statusbar.Bar([]statusbar.Segment{{
					ID:     "latest",
					Label:  "VeryLongUnbrokenSegmentTitleThatExceedsNarrowPlotWidth",
					Status: statusbar.Operational,
				}}, statusbar.Options{
					Label: prop.Str("NarrowHistory"),
				})
			})
		})
	}, testkit.WithSize(110, 180))
	tt.SetLocale("en")
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "NarrowHistory")
	if !ok {
		t.Fatal("missing narrow plot")
	}
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W/2, Y: plot.Bounds.Y + plot.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("missing narrow bar tooltip")
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("narrow bar tooltip kept scheduling frames while idle (req=%t timers=%d)", tt.FrameRequested(), tt.Timers())
	}
}

func TestBarDisabledSegmentsRetainDistinctStatusColorsAndContrast(t *testing.T) {
	rgbaToStyle := func(c color.RGBA) s.Color { return s.RGB(c.R, c.G, c.B) }
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				disabled := ui.NewSignal(false)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
						statusbar.Bar([]statusbar.Segment{
							{ID: "ok", Label: "Healthy", Status: statusbar.Operational},
							{ID: "err", Label: "Incident", Status: statusbar.Outage},
						}, statusbar.Options{
							Label: prop.Str("ServiceHealth"),
						}).Disabled(disabled)
					})
				}, testkit.WithSize(280, 100), testkit.WithMode(mode), testkit.WithHighContrast(hc), testkit.WithReduceMotion(true))

				plot, ok := tt.AccessByRole(ui.RoleGroup, "ServiceHealth")
				if !ok {
					t.Fatal("missing ServiceHealth plot")
				}
				sampleSeg := func(frac float32) color.RGBA {
					return tt.Image().RGBAAt(int(plot.Bounds.X+plot.Bounds.W*frac), int(plot.Bounds.Y+plot.Bounds.H*0.5))
				}

				enOk := sampleSeg(0.25)
				enErr := sampleSeg(0.75)

				disabled.Set(true)
				tt.Frame()

				disOk := sampleSeg(0.25)
				disErr := sampleSeg(0.75)
				canvasBg := rgbaToStyle(tt.Image().RGBAAt(2, 2))
				tok := tt.Tokens().Peek()
				baseBg := tok.Surface.Base

				// Disabled segments must remain visibly distinct from enabled and from each other.
				if disOk == enOk || disErr == enErr {
					t.Fatalf("disabled segments did not mute: ok %v->%v err %v->%v", enOk, disOk, enErr, disErr)
				}
				if dist := testkit.ColorDist(disOk, disErr); dist < 15 {
					t.Fatalf("disabled Operational (%v) and Outage (%v) collapsed together (dist=%d)", disOk, disErr, dist)
				}

				// Both disabled segment colors must satisfy >= 3:1 non-text contrast against Canvas and Base.
				for name, px := range map[string]color.RGBA{"operational": disOk, "outage": disErr} {
					col := rgbaToStyle(px)
					if cr := theme.ContrastRatio(col, canvasBg); cr < theme.ContrastNonText {
						t.Fatalf("disabled %s segment %v contrast vs canvas %v = %.2f < %.2f", name, col, canvasBg, cr, theme.ContrastNonText)
					}
					if cr := theme.ContrastRatio(col, baseBg); cr < theme.ContrastNonText {
						t.Fatalf("disabled %s segment %v contrast vs base %v = %.2f < %.2f", name, col, baseBg, cr, theme.ContrastNonText)
					}
				}
			})
		}
	}
}

func assertComparable[T comparable]() {}

func rectsOverlap(a, b ui.Rect) bool {
	return a.W > 0 && a.H > 0 && b.W > 0 && b.H > 0 &&
		a.X < b.X+b.W && b.X < a.X+a.W &&
		a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func TestBarTooltipAvoidsConnectedLegendAndRespectsViewportEdges(t *testing.T) {
	assertComparable[statusbar.Inspection]()
	segs := []statusbar.Segment{
		{ID: "d0", Label: "09-01", Status: statusbar.Operational},
		{ID: "d1", Label: "09-02", Status: statusbar.Degraded, Description: "Elevated latency across edge proxies"},
		{ID: "d2", Label: "10-02", Status: statusbar.Unknown, Description: "Telemetry probe heartbeat missing for this window"},
		{ID: "d3", Label: "11-04", Status: statusbar.Outage, Description: "Primary API upstream timeout"},
		{ID: "d4", Label: "11-30", Status: statusbar.Operational},
	}
	counts := statusbar.CountSegments(segs, nil)
	hoverAt := func(t *testing.T, tt *testkit.Harness, label string, frac float32, settle bool) (ui.AccessInfo, ui.AccessInfo) {
		t.Helper()
		var plot ui.AccessInfo
		found := false
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, label) {
				plot, found = node, true
				break
			}
		}
		if !found {
			t.Fatalf("missing plot %q", label)
		}
		tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*frac, Y: plot.Bounds.Y + plot.Bounds.H*0.5})
		if settle {
			tt.Advance(250 * time.Millisecond)
		} else {
			tt.Frame()
		}
		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok {
			t.Fatalf("missing tooltip for %q", label)
		}
		return plot, tip
	}

	t.Run("built-in-legend-below", func(t *testing.T) {
		var insp statusbar.Inspection
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(120, 24, 24, 24)).Children(func() {
				statusbar.Bar(segs, statusbar.Options{
					Label: prop.Str("Gateway"), StartLabel: prop.Str("90d ago"), EndLabel: prop.Str("Today"),
					ShowLegend: true, ShowCounts: true, Inspection: &insp,
				}).Key("bar")
			})
		}, testkit.WithSize(640, 380))
		tt.SetLocale("en")
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		legend, _ := tt.AccessByRole(ui.RoleGroup, "Status legend")

		for _, tc := range []struct {
			frac float32
			want string
		}{{0.1, "09-01"}, {0.5, "Telemetry probe heartbeat"}} {
			plot, tip := hoverAt(t, tt, "Gateway", tc.frac, true)
			if !strings.Contains(tip.Name, tc.want) || rectsOverlap(tip.Bounds, legend.Bounds) || tip.Bounds.Y+tip.Bounds.H > plot.Bounds.Y+0.5 {
				t.Fatalf("want %q above plot %+v clearing legend %+v, got %q %+v", tc.want, plot.Bounds, legend.Bounds, tip.Name, tip.Bounds)
			}
		}
		tt.MustClick("Outage 1")
		tt.Frame()
		if insp.Pinned() != statusbar.Outage {
			t.Fatalf("expected Outage pin, got %q", insp.Pinned())
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Advance(300 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("tooltip remained open after leave")
		}
	})

	t.Run("external-legend-and-position-shift", func(t *testing.T) {
		var insp statusbar.Inspection
		show := ui.NewSignal(false)
		spacerH := ui.NewSignal(float32(100))
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(120, 24, 24, 24)).Children(func() {
				statusbar.Bar(segs, statusbar.Options{Label: prop.Str("ShiftBar"), Inspection: &insp}).Key("bar")
				ui.Box().Style(s.Dynamic(func() s.Attr { return s.Height(spacerH.Get()) }))
				ui.Show(show, func() {
					statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
						Counts: func() map[statusbar.StatusID]int { return counts }, ShowCounts: true, Inspection: &insp,
					}).Key("ext-legend")
				})
			})
		}, testkit.WithSize(640, 380), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()

		plot, tip := hoverAt(t, tt, "ShiftBar", 0.5, false)
		if tip.Bounds.Y < plot.Bounds.Y+plot.Bounds.H {
			t.Fatal("unobstructed tooltip should open below the plot")
		}
		show.Set(true)
		tt.Frame()
		tt.Frame()
		tip, mounted := tt.AccessByRole(ui.RoleTooltip, "")
		if !mounted || tip.Bounds.Y+tip.Bounds.H > plot.Bounds.Y {
			t.Fatalf("expected initial tooltip opposite the legend: tip=%+v plot=%+v", tip.Bounds, plot.Bounds)
		}
		// Compress only the spacer above the legend (bar, pointer, legend size, and visibility unchanged).
		initial := tip.Bounds
		spacerH.Set(4)
		tt.Frame()
		legend, found := tt.AccessByRole(ui.RoleGroup, "Status legend")
		if !found || legend.Bounds.Y != plot.Bounds.Y+plot.Bounds.H+4 {
			t.Fatalf("legend did not move next to plot: %+v", legend.Bounds)
		}
		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok || tip.Bounds != initial || rectsOverlap(tip.Bounds, legend.Bounds) || tip.Bounds.Y+tip.Bounds.H > plot.Bounds.Y+0.5 {
			t.Fatalf("tooltip %+v overlapped repositioned legend %+v (plot=%+v)", tip.Bounds, legend.Bounds, plot.Bounds)
		}
		show.Set(false)
		tt.Frame()
		tt.Frame()
		if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Bounds.Y < plot.Bounds.Y+plot.Bounds.H {
			t.Fatalf("removed legend still affected the readout: %+v", tip.Bounds)
		}
	})

	t.Run("viewport-edges-and-legend-above", func(t *testing.T) {
		// Near top edge: flips below to avoid clipping over bar.
		topTT := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 24, 24, 24)).Children(func() {
				statusbar.Bar(segs, statusbar.Options{Label: prop.Str("TopEdgeBar"), ShowLegend: true}).Key("bar")
			})
		}, testkit.WithSize(640, 260), testkit.WithReduceMotion(true))
		topTT.SetLocale("en")
		topTT.MoveTo(ui.Point{X: 2, Y: 2})
		topTT.Frame()
		if plot, tip := hoverAt(t, topTT, "TopEdgeBar", 0.5, false); tip.Bounds.Y < plot.Bounds.Y+plot.Bounds.H || tip.Bounds.Y+tip.Bounds.H > 260.5 {
			t.Fatalf("near top edge tooltip %+v invalid vs plot %+v", tip.Bounds, plot.Bounds)
		}

		// Both sides constrained: stays inside viewport.
		tightTT := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16, 20, 8, 20)).Children(func() {
				statusbar.Bar(segs, statusbar.Options{Label: prop.Str("TightBar"), ShowLegend: true}).Key("bar")
			})
		}, testkit.WithSize(420, 88), testkit.WithReduceMotion(true))
		tightTT.SetLocale("en")
		tightTT.MoveTo(ui.Point{X: 2, Y: 2})
		tightTT.Frame()
		if _, tip := hoverAt(t, tightTT, "TightBar", 0.1, false); tip.Bounds.Y < 0 || tip.Bounds.Y+tip.Bounds.H > 88.5 {
			t.Fatalf("tight viewport tooltip %+v escaped [0, 88]", tip.Bounds)
		}

		// Shared legend above bar: keeps tooltip below.
		var insp statusbar.Inspection
		aboveTT := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
				statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
					Counts: func() map[statusbar.StatusID]int { return counts }, ShowCounts: true, Inspection: &insp,
				}).Key("top-legend")
				statusbar.Bar(segs, statusbar.Options{Label: prop.Str("BelowLegendBar"), Inspection: &insp}).Key("bar")
			})
		}, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))
		aboveTT.SetLocale("en")
		aboveTT.MoveTo(ui.Point{X: 2, Y: 2})
		aboveTT.Frame()
		legend, _ := aboveTT.AccessByRole(ui.RoleGroup, "Status legend")
		if plot, tip := hoverAt(t, aboveTT, "BelowLegendBar", 0.5, false); rectsOverlap(tip.Bounds, legend.Bounds) || tip.Bounds.Y < plot.Bounds.Y+plot.Bounds.H {
			t.Fatalf("tooltip %+v did not stay below plot %+v vs top legend %+v", tip.Bounds, plot.Bounds, legend.Bounds)
		}
	})
}
